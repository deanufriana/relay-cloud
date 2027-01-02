<script setup lang="ts">
import { computed, inject, ref, watch, type Ref } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import {
  AlertTriangle,
  ArrowRight,
  Banknote,
  BarChart3,
  Monitor,
  Package,
  ReceiptText,
  TrendingUp,
} from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useAuthStore } from "@/stores/auth";
import { useSwrCacheStore } from "@/stores/swrCache";
import { formatIDR, formatIDRCompact, formatNumber } from "@/lib/utils";

const { t } = useI18n();
const auth = useAuthStore();
const cache = useSwrCacheStore();
const periodDays = inject<Ref<1 | 7 | 30>>("ownerPeriodDays", ref(7));

const periodModel = computed<string>({
  get: () => String(periodDays.value),
  set: (val) => {
    if (val === "1" || val === "7" || val === "30") {
      periodDays.value = Number(val) as 1 | 7 | 30;
    }
  },
});

const loading = ref(false);
const error = ref("");
const hoveredIndex = ref<number | null>(null);

const kpi = ref({
  revenue: 0,
  transactions: 0,
  grossProfit: 0,
  activeTerminals: 0,
});

const trendPoints = ref<Array<{ label: string; total: number }>>([]);
const deviceRows = ref<Array<{ name: string; transactions: number; revenue: number }>>([]);
const topProducts = ref<Array<{ name: string; qty: number; revenue: number }>>([]);
const branchRows = ref<
  Array<{
    storeId: string;
    storeName: string;
    revenue: number;
    transactionCount: number;
    cogs: number;
    grossProfit: number;
  }>
>([]);

const isMultiStore = computed(
  () => auth.activeStoreId === "all" && auth.manageableStores.length > 1,
);
const isAdmin = computed(() => auth.hasMinRole("admin"));
const maxTrend = computed(() => Math.max(1, ...trendPoints.value.map((p) => p.total)));
const avgOrderValue = computed(() =>
  kpi.value.transactions > 0 ? Math.round(kpi.value.revenue / kpi.value.transactions) : 0,
);
const grossMarginPct = computed(() =>
  kpi.value.revenue > 0 ? Math.round((kpi.value.grossProfit / kpi.value.revenue) * 100) : 0,
);
const periodOptions = computed(
  () =>
    [
      { days: "1", label: t("common.period.today") },
      { days: "7", label: t("common.period.days7") },
      { days: "30", label: t("common.period.days30") },
    ] as const,
);
const periodLabel = computed(() =>
  periodDays.value === 1
    ? t("owner.overview.periodToday")
    : t("owner.overview.periodLastDays", { days: periodDays.value }),
);
const lowStockProducts = ref<Array<{ id: string; name: string; stock: number; minStock?: number }>>(
  [],
);

function dateRangeParams(days: number) {
  const to = new Date();
  const from = new Date();
  from.setDate(to.getDate() - (days - 1));
  const fmt = (d: Date) => d.toISOString().slice(0, 10);
  return `from=${fmt(from)}&to=${fmt(to)}`;
}

async function loadData() {
  const storeKey = auth.activeStoreId ?? "none";
  const cacheKey = `overview:${storeKey}:${periodDays.value}`;
  type OverviewSnapshot = {
    kpi: typeof kpi.value;
    lowStockProducts: typeof lowStockProducts.value;
    trendPoints: typeof trendPoints.value;
    branchRows: typeof branchRows.value;
    deviceRows: typeof deviceRows.value;
    topProducts: typeof topProducts.value;
  };
  cache.apply<OverviewSnapshot>(cacheKey, loading, (snap) => {
    kpi.value = snap.kpi;
    lowStockProducts.value = snap.lowStockProducts;
    trendPoints.value = snap.trendPoints;
    branchRows.value = snap.branchRows;
    deviceRows.value = snap.deviceRows;
    topProducts.value = snap.topProducts;
  });
  error.value = "";
  hoveredIndex.value = null;
  const range = dateRangeParams(periodDays.value);

  try {
    if (isMultiStore.value) {
      const [dashRes, trendRes] = await Promise.all([
        auth
          .api<Record<string, unknown>>(`/reports/multi-store/dashboard?${range}`)
          .catch((): Record<string, unknown> => ({})),
        auth
          .api<Record<string, unknown>>(`/reports/multi-store/sales-trend?${range}`)
          .catch((): Record<string, unknown> => ({})),
      ]);
      const stores = Array.isArray(dashRes.stores)
        ? (dashRes.stores as Array<Record<string, unknown>>)
        : [];
      branchRows.value = stores.map((s) => ({
        storeId: String(s.storeId ?? ""),
        storeName: String(s.storeName ?? "—"),
        revenue: Number(s.revenue ?? 0),
        transactionCount: Number(s.transactionCount ?? 0),
        cogs: Number(s.cogs ?? 0),
        grossProfit: Number(s.grossProfit ?? 0),
      }));
      kpi.value = {
        revenue: Number(dashRes.total ?? 0),
        transactions: stores.reduce((sum, s) => sum + Number(s.transactionCount ?? 0), 0),
        grossProfit: stores.reduce((sum, s) => sum + Number(s.grossProfit ?? 0), 0),
        activeTerminals: Number(dashRes.storeCount ?? 0),
      };
      const rawPoints = Array.isArray(trendRes.timeline) ? trendRes.timeline : [];
      trendPoints.value = rawPoints.map((p: Record<string, unknown>) => ({
        label: String(p.date ?? "").slice(5),
        total: Number(p.revenue ?? 0),
      }));
      deviceRows.value = [];
      topProducts.value = [];
    } else {
      const [dashRes, trendRes, devRes, prodRes, devicesList, lowRes] = await Promise.all([
        auth
          .api<Record<string, unknown>>("/reports/dashboard")
          .catch((): Record<string, unknown> => ({})),
        auth
          .api<{ data?: Array<Record<string, unknown>> }>(
            `/reports/sales-trend?days=${periodDays.value === 1 ? 7 : periodDays.value}`,
          )
          .catch(() => ({ data: [] })),
        isAdmin.value
          ? auth
              .api<{ data?: Array<Record<string, unknown>> }>(
                `/reports/device-performance?${range}`,
              )
              .catch(() => ({ data: [] }))
          : Promise.resolve({ data: [] }),
        auth
          .api<{ data?: Array<Record<string, unknown>> }>(`/reports/top-products?${range}&limit=5`)
          .catch(() => ({ data: [] })),
        isAdmin.value
          ? auth.api<{ data?: unknown[] }>("/sync/devices").catch(() => ({ data: [] }))
          : Promise.resolve({ data: [] }),
        auth
          .api<{ data?: Array<{ id: string; name: string; stock: number; minStock?: number }> }>(
            "/products/low-stock",
          )
          .catch(() => ({ data: [] })),
      ]);

      const summaryCards = (dashRes.summaryCards ?? {}) as Record<string, unknown>;
      kpi.value = {
        revenue: Number(dashRes.revenue ?? 0),
        transactions: Number(summaryCards.todaySalesCount ?? 0),
        grossProfit: Number(dashRes.grossProfit ?? 0),
        activeTerminals: Array.isArray(devicesList.data) ? devicesList.data.length : 0,
      };
      lowStockProducts.value = lowRes.data ?? [];

      trendPoints.value = (trendRes.data ?? []).map((p) => ({
        label: String(p.date ?? "").slice(5),
        total: Number(p.revenue ?? 0),
      }));

      deviceRows.value = (devRes.data ?? []).map((d) => ({
        name: String(d.deviceName ?? t("owner.overview.defaultTerminal")),
        transactions: Number(d.transactionCount ?? 0),
        revenue: Number(d.revenue ?? 0),
      }));

      topProducts.value = (prodRes.data ?? []).map((p) => ({
        name: String(p.name ?? t("owner.overview.defaultProduct")),
        qty: Number(p.qtySold ?? 0),
        revenue: Number(p.revenue ?? 0),
      }));
    }
    cache.set<OverviewSnapshot>(cacheKey, {
      kpi: kpi.value,
      lowStockProducts: lowStockProducts.value,
      trendPoints: trendPoints.value,
      branchRows: branchRows.value,
      deviceRows: deviceRows.value,
      topProducts: topProducts.value,
    });
  } catch (err) {
    error.value = err instanceof Error ? err.message : t("owner.overview.loadError");
  } finally {
    loading.value = false;
  }
}

watch([() => auth.activeStoreId, periodDays], loadData, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <PageHeader
      :title="
        isMultiStore
          ? t('owner.overview.titleAllBranches')
          : (auth.activeStore?.name ?? t('owner.overview.titleFallback'))
      "
      :subtitle="t('owner.overview.subtitle')"
    >
      <template #actions>
        <ToggleGroup v-model="periodModel" type="single">
          <ToggleGroupItem v-for="opt in periodOptions" :key="opt.days" :value="opt.days">
            {{ opt.label }}
          </ToggleGroupItem>
        </ToggleGroup>
      </template>
    </PageHeader>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <!-- 4-Card KPI Strip -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <Card>
        <CardContent>
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{ t("owner.overview.kpi.revenue") }}
            </p>
            <Banknote aria-hidden="true" class="size-4 text-muted-foreground/70" />
          </div>
          <Skeleton v-if="loading" class="mt-3 h-7 w-32" />
          <template v-else>
            <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
              {{ formatIDR(kpi.revenue) }}
            </p>
            <p class="mt-1 text-xs text-muted-foreground">{{ periodLabel }}</p>
          </template>
        </CardContent>
      </Card>

      <Card>
        <CardContent>
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{ t("owner.overview.kpi.transactions") }}
            </p>
            <ReceiptText aria-hidden="true" class="size-4 text-muted-foreground/70" />
          </div>
          <Skeleton v-if="loading" class="mt-3 h-7 w-16" />
          <template v-else>
            <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
              {{ formatNumber(kpi.transactions) }}
            </p>
            <p class="mt-1 text-xs text-muted-foreground font-mono tabular-nums">
              {{ t("owner.overview.kpi.avgOrderValue", { value: formatIDR(avgOrderValue) }) }}
            </p>
          </template>
        </CardContent>
      </Card>

      <Card v-if="isAdmin">
        <CardContent>
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{ t("owner.overview.kpi.grossProfit") }}
            </p>
            <TrendingUp aria-hidden="true" class="size-4 text-muted-foreground/70" />
          </div>
          <Skeleton v-if="loading" class="mt-3 h-7 w-28" />
          <template v-else>
            <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
              {{ formatIDR(kpi.grossProfit) }}
            </p>
            <p class="mt-1 text-xs text-muted-foreground font-mono tabular-nums">
              {{ t("owner.overview.kpi.margin", { pct: grossMarginPct }) }}
            </p>
          </template>
        </CardContent>
      </Card>

      <Card v-if="isAdmin">
        <CardContent>
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{
                isMultiStore
                  ? t("owner.overview.kpi.branchesOrTerminals")
                  : t("owner.overview.kpi.registeredTerminals")
              }}
            </p>
            <Monitor aria-hidden="true" class="size-4 text-muted-foreground/70" />
          </div>
          <Skeleton v-if="loading" class="mt-3 h-7 w-12" />
          <template v-else>
            <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
              {{ formatNumber(kpi.activeTerminals) }}
            </p>
            <p class="mt-1 text-xs text-muted-foreground">
              {{
                isMultiStore
                  ? t("owner.overview.kpi.totalActiveDevices")
                  : t("owner.overview.kpi.registeredDevices")
              }}
            </p>
          </template>
        </CardContent>
      </Card>

      <Card v-if="!isAdmin">
        <CardContent>
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{ t("owner.overview.kpi.lowStockProducts") }}
            </p>
            <AlertTriangle aria-hidden="true" class="size-4 text-amber-500" />
          </div>
          <Skeleton v-if="loading" class="mt-3 h-7 w-12" />
          <template v-else>
            <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-amber-600">
              {{ formatNumber(lowStockProducts.length) }}
            </p>
            <p class="mt-1 text-xs text-muted-foreground">
              {{
                lowStockProducts.length > 0
                  ? t("owner.overview.kpi.restockSoon")
                  : t("owner.overview.kpi.allStockSafe")
              }}
            </p>
          </template>
        </CardContent>
      </Card>
    </div>

    <!-- Interactive Sales Trend Chart -->
    <Card>
      <CardHeader class="flex-row items-center justify-between gap-3">
        <CardTitle>{{ t("owner.overview.chart.title") }}</CardTitle>
        <span
          v-if="hoveredIndex !== null && trendPoints[hoveredIndex]"
          class="font-mono text-xs font-medium tabular-nums text-primary"
        >
          {{ trendPoints[hoveredIndex].label }} · {{ formatIDR(trendPoints[hoveredIndex].total) }}
        </span>
        <span v-else class="text-xs text-muted-foreground font-mono">
          {{ t("owner.overview.periodDaysShort", { days: periodDays }) }}
        </span>
      </CardHeader>
      <CardContent>
        <Skeleton v-if="loading" class="h-48 w-full" />
        <EmptyState
          v-else-if="trendPoints.length === 0"
          :icon="BarChart3"
          :title="t('owner.overview.chart.emptyTitle')"
          :description="t('owner.overview.chart.emptyDescription')"
        />
        <div v-else class="relative h-48 pt-6">
          <div
            class="pointer-events-none absolute inset-x-0 top-6 bottom-6 flex flex-col justify-between"
            aria-hidden="true"
          >
            <div class="flex items-center gap-2 border-t border-dashed border-border/80">
              <span class="font-mono text-xs text-muted-foreground bg-card pr-1 -mt-2">
                {{ formatIDRCompact(maxTrend) }}
              </span>
            </div>
            <div class="flex items-center gap-2 border-t border-dashed border-border/60">
              <span class="font-mono text-xs text-muted-foreground bg-card pr-1 -mt-2">
                {{ formatIDRCompact(maxTrend / 2) }}
              </span>
            </div>
            <div class="border-t border-border" />
          </div>

          <div class="relative z-10 flex items-end gap-2 h-full pl-14 overflow-x-auto">
            <button
              v-for="(point, idx) in trendPoints"
              :key="point.label"
              type="button"
              class="group flex-1 min-w-8 flex flex-col items-center justify-end gap-1.5 h-full rounded-sm px-0.5 transition-colors hover:bg-muted/30 focus:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              @mouseenter="hoveredIndex = idx"
              @mouseleave="hoveredIndex = null"
              @focus="hoveredIndex = idx"
              @blur="hoveredIndex = null"
            >
              <div class="relative w-full flex-1 flex items-end">
                <span
                  v-if="hoveredIndex === idx"
                  class="pointer-events-none absolute -top-7 left-1/2 -translate-x-1/2 whitespace-nowrap rounded-sm bg-foreground px-2 py-0.5 font-mono text-xs font-medium text-background shadow-sm"
                >
                  {{ formatIDR(point.total) }}
                </span>
                <div
                  :class="[
                    'w-full rounded-t-sm transition-colors',
                    hoveredIndex === idx ? 'bg-primary' : 'bg-primary/75 group-hover:bg-primary',
                  ]"
                  :style="{ height: `${Math.max(4, Math.round((point.total / maxTrend) * 100))}%` }"
                />
              </div>
              <span class="h-4 text-xs font-mono text-muted-foreground whitespace-nowrap">
                {{ point.label }}
              </span>
            </button>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- Multi-store Branch Breakdown -->
    <Card v-if="isMultiStore && branchRows.length > 0" class="overflow-hidden">
      <CardHeader>
        <CardTitle>{{ t("owner.branches.title") }}</CardTitle>
      </CardHeader>
      <Separator />
      <Table>
        <TableHeader>
          <TableRow class="hover:bg-transparent">
            <TableHead>{{ t("owner.staff.table.branch") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.overview.devices.colTrx") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.overview.devices.colRevenue") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.overview.kpi.grossProfit") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="row in branchRows" :key="row.storeId || row.storeName">
            <TableCell class="font-medium text-foreground">{{ row.storeName }}</TableCell>
            <TableCell class="text-right font-mono tabular-nums text-muted-foreground">
              {{ formatNumber(row.transactionCount) }}
            </TableCell>
            <TableCell class="text-right font-mono tabular-nums text-foreground">
              {{ formatIDR(row.revenue) }}
            </TableCell>
            <TableCell class="text-right font-mono tabular-nums text-primary">
              {{ formatIDR(row.grossProfit) }}
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>

    <!-- Breakdown Tables -->
    <div v-if="!isMultiStore" class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <Card v-if="isAdmin" class="overflow-hidden">
        <CardHeader>
          <CardTitle>{{ t("owner.overview.devices.title") }}</CardTitle>
        </CardHeader>
        <Separator />
        <Table>
          <TableHeader>
            <TableRow class="hover:bg-transparent">
              <TableHead>{{ t("owner.overview.devices.colTerminal") }}</TableHead>
              <TableHead class="text-right">{{ t("owner.overview.devices.colTrx") }}</TableHead>
              <TableHead class="text-right">{{ t("owner.overview.devices.colRevenue") }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="deviceRows.length === 0" class="hover:bg-transparent">
              <TableCell colspan="3" class="p-0">
                <EmptyState
                  compact
                  :icon="Monitor"
                  :title="t('owner.overview.devices.emptyTitle')"
                  :description="t('owner.overview.devices.emptyDescription')"
                />
              </TableCell>
            </TableRow>
            <TableRow v-for="row in deviceRows" :key="row.name">
              <TableCell class="font-medium text-foreground">{{ row.name }}</TableCell>
              <TableCell class="text-right font-mono tabular-nums text-muted-foreground">
                {{ formatNumber(row.transactions) }}
              </TableCell>
              <TableCell class="text-right font-mono tabular-nums text-foreground">
                {{ formatIDR(row.revenue) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </Card>

      <Card v-else class="overflow-hidden">
        <CardHeader>
          <CardTitle>{{ t("owner.overview.lowStock.title") }}</CardTitle>
        </CardHeader>
        <Separator />
        <Table>
          <TableHeader>
            <TableRow class="hover:bg-transparent">
              <TableHead>{{ t("owner.overview.lowStock.colProduct") }}</TableHead>
              <TableHead class="text-right">
                {{ t("owner.overview.lowStock.colRemaining") }}
              </TableHead>
              <TableHead class="text-right">{{ t("owner.overview.lowStock.colMin") }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="lowStockProducts.length === 0" class="hover:bg-transparent">
              <TableCell colspan="3" class="p-0">
                <EmptyState
                  compact
                  tone="positive"
                  :icon="Package"
                  :title="t('owner.overview.lowStock.emptyTitle')"
                  :description="t('owner.overview.lowStock.emptyDescription')"
                />
              </TableCell>
            </TableRow>
            <TableRow v-for="item in lowStockProducts" :key="item.id">
              <TableCell class="font-medium text-foreground">{{ item.name }}</TableCell>
              <TableCell class="text-right font-mono tabular-nums text-amber-600 font-semibold">
                {{ formatNumber(item.stock) }}
              </TableCell>
              <TableCell class="text-right font-mono tabular-nums text-muted-foreground">
                {{ formatNumber(item.minStock ?? 0) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </Card>

      <Card class="overflow-hidden">
        <CardHeader>
          <CardTitle>{{ t("owner.overview.topProducts.title") }}</CardTitle>
        </CardHeader>
        <Separator />
        <Table>
          <TableHeader>
            <TableRow class="hover:bg-transparent">
              <TableHead>{{ t("owner.overview.topProducts.colProduct") }}</TableHead>
              <TableHead class="text-right">
                {{ t("owner.overview.topProducts.colSold") }}
              </TableHead>
              <TableHead class="text-right">
                {{ t("owner.overview.topProducts.colRevenue") }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="topProducts.length === 0" class="hover:bg-transparent">
              <TableCell colspan="3" class="p-0">
                <EmptyState
                  compact
                  :icon="Package"
                  :title="t('owner.overview.topProducts.emptyTitle')"
                  :description="t('owner.overview.topProducts.emptyDescription')"
                />
              </TableCell>
            </TableRow>
            <TableRow v-for="row in topProducts" :key="row.name">
              <TableCell class="font-medium text-foreground">{{ row.name }}</TableCell>
              <TableCell class="text-right font-mono tabular-nums text-muted-foreground">
                {{ formatNumber(row.qty) }}
              </TableCell>
              <TableCell class="text-right font-mono tabular-nums text-foreground">
                {{ formatIDR(row.revenue) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </Card>
    </div>

    <!-- Low Stock Alerts for Admin/Owner -->
    <Card v-if="!isMultiStore && isAdmin && lowStockProducts.length > 0" class="overflow-hidden">
      <CardHeader class="flex-row items-center justify-between gap-3">
        <CardTitle>
          {{ t("owner.overview.lowStock.title") }} ({{ lowStockProducts.length }})
        </CardTitle>
        <RouterLink
          to="/app/products"
          class="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground hover:text-foreground transition-colors"
        >
          {{ t("owner.overview.lowStock.viewAll") }}
          <ArrowRight class="size-3" />
        </RouterLink>
      </CardHeader>
      <Separator />
      <Table>
        <TableHeader>
          <TableRow class="hover:bg-transparent">
            <TableHead>{{ t("owner.overview.lowStock.colProduct") }}</TableHead>
            <TableHead class="text-right">
              {{ t("owner.overview.lowStock.colRemaining") }}
            </TableHead>
            <TableHead class="text-right">{{ t("owner.overview.lowStock.colMin") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="item in lowStockProducts.slice(0, 5)" :key="item.id">
            <TableCell class="font-medium text-foreground">{{ item.name }}</TableCell>
            <TableCell class="text-right font-mono tabular-nums text-amber-600 font-semibold">
              {{ formatNumber(item.stock) }}
            </TableCell>
            <TableCell class="text-right font-mono tabular-nums text-muted-foreground">
              {{ formatNumber(item.minStock ?? 0) }}
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>
  </div>
</template>
