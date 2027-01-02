<script setup lang="ts">
import { computed, inject, ref, watch, type Ref } from "vue";
import { useI18n } from "vue-i18n";
import { BarChart3, CreditCard, Laptop, Package, TrendingUp, Users } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import { Card, CardContent } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useAuthStore } from "@/stores/auth";
import { useSwrCacheStore } from "@/stores/swrCache";
import { formatIDR, formatNumber } from "@/lib/utils";
import type {
  Envelope,
  ReportCashierPerfDTO,
  ReportInventoryAlertsDTO,
  ReportInventoryValueDTO,
  ReportPaymentBreakdownDTO,
  ReportProfitDTO,
} from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const cache = useSwrCacheStore();
const periodDays = inject<Ref<1 | 7 | 30>>("ownerPeriodDays", ref(7));

const periodOptions = computed(
  () =>
    [
      { days: "1", label: t("common.period.today") },
      { days: "7", label: t("common.period.days7") },
      { days: "30", label: t("common.period.days30") },
    ] as const,
);

const periodModel = computed({
  get: () => String(periodDays.value),
  set: (val: unknown) => {
    const n = Number(val);
    if (n === 1 || n === 7 || n === 30) periodDays.value = n;
  },
});

const tab = ref<"sales" | "profit" | "team" | "inventory">("sales");
const loading = ref(false);
const error = ref("");

const tabItems = computed(() => [
  { key: "sales" as const, label: t("owner.reports.tabs.sales"), icon: BarChart3 },
  { key: "profit" as const, label: t("owner.reports.tabs.profit"), icon: TrendingUp },
  { key: "team" as const, label: t("owner.reports.tabs.team"), icon: Users },
  { key: "inventory" as const, label: t("owner.reports.tabs.inventory"), icon: Package },
]);

const trendPoints = ref<Array<{ label: string; total: number }>>([]);
const paymentRows = ref<Array<{ method: string; count: number; total: number }>>([]);
const topProducts = ref<Array<{ name: string; qty: number; revenue: number }>>([]);
const profit = ref<ReportProfitDTO | null>(null);
const cashiers = ref<ReportCashierPerfDTO[]>([]);
const devices = ref<Array<{ name: string; count: number; total: number }>>([]);
const invValue = ref<ReportInventoryValueDTO | null>(null);
const invAlerts = ref<ReportInventoryAlertsDTO | null>(null);

const paymentTotal = computed(() => paymentRows.value.reduce((sum, r) => sum + r.total, 0));
const trendMax = computed(() => Math.max(...trendPoints.value.map((p) => p.total), 1));

function paymentShare(total: number): number {
  if (paymentTotal.value <= 0) return 0;
  return Math.round((total / paymentTotal.value) * 100);
}

function trendBarHeight(total: number): string {
  if (total <= 0) return "4%";
  return `${Math.max(8, Math.round((total / trendMax.value) * 100))}%`;
}

function dateRangeParams(days: number) {
  const to = new Date();
  const from = new Date();
  from.setDate(to.getDate() - (days - 1));
  const fmt = (d: Date) => d.toISOString().slice(0, 10);
  return `from=${fmt(from)}&to=${fmt(to)}`;
}

async function loadReports() {
  const cacheKey = `reports:${auth.activeStoreId ?? "none"}:${periodDays.value}`;
  type ReportsSnapshot = {
    trendPoints: typeof trendPoints.value;
    paymentRows: typeof paymentRows.value;
    topProducts: typeof topProducts.value;
    profit: typeof profit.value;
    cashiers: typeof cashiers.value;
    devices: typeof devices.value;
    invValue: typeof invValue.value;
    invAlerts: typeof invAlerts.value;
  };
  cache.apply<ReportsSnapshot>(cacheKey, loading, (snap) => {
    trendPoints.value = snap.trendPoints;
    paymentRows.value = snap.paymentRows;
    topProducts.value = snap.topProducts;
    profit.value = snap.profit;
    cashiers.value = snap.cashiers;
    devices.value = snap.devices;
    invValue.value = snap.invValue;
    invAlerts.value = snap.invAlerts;
  });
  error.value = "";
  const range = dateRangeParams(periodDays.value);
  const trendDays = periodDays.value === 1 ? 7 : periodDays.value;
  let failedCount = 0;
  const track = <T>(promise: Promise<T>, fallback: T): Promise<T> =>
    promise.catch(() => {
      failedCount += 1;
      return fallback;
    });

  try {
    const [trendRes, payRes, topRes, profRes, cashRes, devRes, valRes, alertRes] =
      await Promise.all([
        track(
          auth.api<{ data?: Array<Record<string, unknown>> }>(
            `/reports/sales-trend?days=${trendDays}`,
          ),
          { data: [] },
        ),
        track(
          auth.api<ReportPaymentBreakdownDTO>(`/reports/payment-breakdown?${range}`),
          {} as ReportPaymentBreakdownDTO,
        ),
        track(
          auth.api<{ data?: Array<Record<string, unknown>> }>(
            `/reports/top-products?${range}&limit=10`,
          ),
          { data: [] },
        ),
        track(auth.api<ReportProfitDTO>(`/reports/profit?${range}`), null),
        track(auth.api<Envelope<ReportCashierPerfDTO>>(`/reports/cashier-performance?${range}`), {
          data: [],
        }),
        track(
          auth.api<{ data?: Array<Record<string, unknown>> }>(
            `/reports/device-performance?${range}`,
          ),
          { data: [] },
        ),
        track(auth.api<ReportInventoryValueDTO>("/reports/inventory-value"), null),
        track(auth.api<ReportInventoryAlertsDTO>("/reports/inventory-alerts"), null),
      ]);

    if (failedCount === 8) {
      error.value = t("owner.reports.profit.emptyDescription");
    }

    trendPoints.value = (trendRes.data ?? []).map((p) => ({
      label: String(p.date ?? "").slice(5),
      total: Number(p.revenue ?? 0),
    }));

    const rawMethods = payRes.data ?? [];
    paymentRows.value = rawMethods.map((m) => ({
      method: String(m.method ?? "—"),
      count: Number(m.transactionCount ?? 0),
      total: Number((m as { amount?: number }).amount ?? 0),
    }));

    topProducts.value = (topRes.data ?? []).map((p) => ({
      name: String(p.name ?? t("owner.reports.defaultProduct")),
      qty: Number(p.qtySold ?? 0),
      revenue: Number(p.revenue ?? 0),
    }));

    profit.value = profRes;
    cashiers.value = cashRes.data ?? [];
    devices.value = (devRes.data ?? []).map((d) => ({
      name: String(d.deviceName ?? t("owner.reports.defaultTerminal")),
      count: Number(d.transactionCount ?? 0),
      total: Number(d.revenue ?? 0),
    }));
    invValue.value = valRes;
    invAlerts.value = alertRes;
    if (failedCount < 8) {
      cache.set<ReportsSnapshot>(cacheKey, {
        trendPoints: trendPoints.value,
        paymentRows: paymentRows.value,
        topProducts: topProducts.value,
        profit: profit.value,
        cashiers: cashiers.value,
        devices: devices.value,
        invValue: invValue.value,
        invAlerts: invAlerts.value,
      });
    }
  } finally {
    loading.value = false;
  }
}

watch(() => [auth.activeStoreId, periodDays.value], loadReports, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <PageHeader
      :title="t('owner.reports.title')"
      :subtitle="t('owner.reports.subtitle', { days: periodDays })"
    >
      <template #actions>
        <ToggleGroup v-model="periodModel" type="single">
          <ToggleGroupItem v-for="opt in periodOptions" :key="opt.days" :value="opt.days">
            {{ opt.label }}
          </ToggleGroupItem>
        </ToggleGroup>
      </template>
    </PageHeader>

    <Tabs v-model="tab">
      <TabsList>
        <TabsTrigger v-for="item in tabItems" :key="item.key" :value="item.key">
          <component :is="item.icon" />
          {{ item.label }}
        </TabsTrigger>
      </TabsList>
    </Tabs>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <!-- Skeleton Loading -->
    <template v-if="loading">
      <div
        v-if="tab === 'profit' || tab === 'inventory'"
        class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4"
      >
        <Card v-for="n in 4" :key="n">
          <CardContent class="space-y-3">
            <Skeleton class="h-3 w-24" />
            <Skeleton class="h-7 w-32" />
          </CardContent>
        </Card>
      </div>
      <div v-else class="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card v-for="n in 2" :key="n">
          <CardContent class="space-y-3">
            <Skeleton class="h-5 w-36" />
            <Skeleton class="h-9 w-full" />
            <Skeleton class="h-9 w-full" />
            <Skeleton class="h-9 w-full" />
          </CardContent>
        </Card>
      </div>
    </template>

    <!-- Sales & Payment -->
    <div v-else-if="tab === 'sales'" class="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <Card>
        <CardContent class="space-y-4">
          <h2 class="font-semibold text-foreground">
            {{ t("owner.reports.sales.paymentMethodsTitle") }}
          </h2>
          <EmptyState
            v-if="paymentRows.length === 0"
            compact
            :icon="CreditCard"
            :title="t('owner.reports.sales.emptyPaymentTitle')"
            :description="t('owner.reports.sales.emptyPaymentDescription')"
          />
          <ul v-else class="space-y-3 text-sm">
            <li v-for="row in paymentRows" :key="row.method" class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <div class="min-w-0">
                  <span class="font-medium uppercase text-foreground">{{ row.method }}</span>
                  <span class="ml-2 text-xs text-muted-foreground">
                    {{
                      t("owner.reports.sales.transactionCount", { count: formatNumber(row.count) })
                    }}
                  </span>
                </div>
                <div class="shrink-0 text-right font-mono">
                  <span class="font-semibold text-foreground">{{ formatIDR(row.total) }}</span>
                  <span class="ml-1.5 text-xs text-muted-foreground">
                    {{ paymentShare(row.total) }}%
                  </span>
                </div>
              </div>
              <div class="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                <div
                  class="h-full rounded-full bg-primary transition-all"
                  :style="{ width: `${paymentShare(row.total)}%` }"
                />
              </div>
            </li>
          </ul>
        </CardContent>
      </Card>

      <Card>
        <CardContent class="space-y-4">
          <h2 class="font-semibold text-foreground">
            {{ t("owner.reports.sales.topProductsTitle") }}
          </h2>
          <EmptyState
            v-if="topProducts.length === 0"
            compact
            :icon="Package"
            :title="t('owner.reports.sales.emptyTopTitle')"
            :description="t('owner.reports.sales.emptyTopDescription')"
          />
          <ul v-else class="divide-y divide-border text-sm">
            <li
              v-for="p in topProducts"
              :key="p.name"
              class="flex items-center justify-between py-2.5"
            >
              <div>
                <p class="font-medium text-foreground">{{ p.name }}</p>
                <p class="text-xs text-muted-foreground">
                  {{ t("owner.reports.sales.soldCount", { qty: formatNumber(p.qty) }) }}
                </p>
              </div>
              <span class="font-mono font-semibold text-foreground">{{
                formatIDR(p.revenue)
              }}</span>
            </li>
          </ul>
        </CardContent>
      </Card>

      <Card class="lg:col-span-2">
        <CardContent class="space-y-4">
          <h2 class="font-semibold text-foreground">
            {{ t("owner.reports.sales.dailyTrendTitle") }}
          </h2>
          <EmptyState
            v-if="trendPoints.length === 0"
            compact
            :icon="BarChart3"
            :title="t('owner.reports.sales.emptyPaymentTitle')"
            :description="t('owner.reports.sales.emptyPaymentDescription')"
          />
          <div v-else class="overflow-x-auto">
            <div class="flex h-44 min-w-fit items-end gap-1.5 pt-2">
              <div
                v-for="pt in trendPoints"
                :key="pt.label"
                class="group flex h-full min-w-9 flex-1 flex-col items-center justify-end gap-1.5"
                :title="`${pt.label}: ${formatIDR(pt.total)}`"
              >
                <div class="flex w-full flex-1 items-end">
                  <div
                    class="w-full rounded-t-sm bg-primary/80 transition-colors group-hover:bg-primary"
                    :style="{ height: trendBarHeight(pt.total) }"
                  />
                </div>
                <span class="text-[10px] font-mono text-muted-foreground">
                  {{ pt.label }}
                </span>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- Profit -->
    <div v-else-if="tab === 'profit'" class="space-y-4">
      <EmptyState
        v-if="!profit"
        variant="canvas"
        :icon="BarChart3"
        :title="t('owner.reports.profit.emptyTitle')"
        :description="t('owner.reports.profit.emptyDescription')"
      />
      <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.profit.netRevenue") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-foreground">
              {{ formatIDR(profit.revenue) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.profit.cogs") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-foreground">
              {{ formatIDR(profit.cogs) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.profit.grossProfit") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-emerald-700 dark:text-emerald-400">
              {{ formatIDR(profit.grossProfit) }}
            </p>
            <p v-if="profit.marginPercent !== undefined" class="text-xs text-muted-foreground mt-1">
              {{ t("owner.reports.profit.margin", { pct: profit.marginPercent }) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.profit.netProfit") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-primary">
              {{ formatIDR(profit.netProfit) }}
            </p>
            <p class="text-xs text-muted-foreground mt-1">
              {{ t("owner.reports.profit.expenses", { value: formatIDR(profit.expenses) }) }}
            </p>
          </CardContent>
        </Card>
      </div>
    </div>

    <!-- Team & Devices -->
    <div v-else-if="tab === 'team'" class="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <Card>
        <CardContent class="space-y-4">
          <h2 class="font-semibold text-foreground">{{ t("owner.reports.team.cashierTitle") }}</h2>
          <EmptyState
            v-if="cashiers.length === 0"
            compact
            :icon="Users"
            :title="t('owner.reports.team.emptyCashierTitle')"
            :description="t('owner.reports.team.emptyCashierDescription')"
          />
          <Table v-else>
            <TableHeader>
              <TableRow>
                <TableHead>{{ t("owner.reports.team.colCashier") }}</TableHead>
                <TableHead class="text-right">{{ t("owner.reports.team.colTrx") }}</TableHead>
                <TableHead class="text-right">{{ t("owner.reports.team.colRevenue") }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="c in cashiers" :key="c.userId ?? c.name">
                <TableCell class="font-medium text-foreground">{{ c.name }}</TableCell>
                <TableCell class="text-right font-mono text-muted-foreground">
                  {{ formatNumber(c.transactionCount) }}
                </TableCell>
                <TableCell class="text-right font-mono font-semibold text-foreground">
                  {{ formatIDR(c.revenue) }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Card>
        <CardContent class="space-y-4">
          <h2 class="font-semibold text-foreground">{{ t("owner.reports.team.deviceTitle") }}</h2>
          <EmptyState
            v-if="devices.length === 0"
            compact
            :icon="Laptop"
            :title="t('owner.reports.team.emptyDeviceTitle')"
            :description="t('owner.reports.team.emptyDeviceDescription')"
          />
          <Table v-else>
            <TableHeader>
              <TableRow>
                <TableHead>{{ t("owner.reports.team.colTerminal") }}</TableHead>
                <TableHead class="text-right">{{ t("owner.reports.team.colTrx") }}</TableHead>
                <TableHead class="text-right">{{ t("owner.reports.team.colRevenue") }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="d in devices" :key="d.name">
                <TableCell class="font-medium text-foreground">{{ d.name }}</TableCell>
                <TableCell class="text-right font-mono text-muted-foreground">
                  {{ formatNumber(d.count) }}
                </TableCell>
                <TableCell class="text-right font-mono font-semibold text-foreground">
                  {{ formatIDR(d.total) }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>

    <!-- Inventory -->
    <div v-else class="space-y-6">
      <div v-if="invValue" class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.inventory.totalSkus") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-foreground">
              {{ formatNumber(invValue.totalItems) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.inventory.totalUnits") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-foreground">
              {{ formatNumber(invValue.totalUnits) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.inventory.costValue") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-foreground">
              {{ formatIDR(invValue.totalValueAtCost) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.inventory.retailValue") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-primary">
              {{ formatIDR(invValue.totalValueAtRetail) }}
            </p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardContent class="space-y-3">
          <h2 class="font-semibold text-foreground">
            {{ t("owner.reports.inventory.alertsTitle") }}
          </h2>
          <p
            v-if="!invAlerts?.lowStock?.length && !invAlerts?.outOfStock?.length"
            class="text-sm text-muted-foreground"
          >
            {{ t("owner.reports.inventory.allSafe") }}
          </p>
          <ul v-else class="divide-y divide-border text-sm">
            <li
              v-for="p in [...(invAlerts?.outOfStock ?? []), ...(invAlerts?.lowStock ?? [])]"
              :key="p.id"
              class="flex items-center justify-between py-2"
            >
              <span class="font-medium text-foreground">{{ p.name }}</span>
              <span
                class="font-mono text-xs font-semibold"
                :class="p.stock <= 0 ? 'text-destructive' : 'text-amber-600 dark:text-amber-400'"
              >
                {{
                  t("owner.reports.inventory.remainingMin", {
                    stock: formatNumber(p.stock),
                    min: formatNumber(p.minStock ?? 0),
                  })
                }}
              </span>
            </li>
          </ul>
        </CardContent>
      </Card>
    </div>
  </div>
</template>
