<script setup lang="ts">
import { computed, inject, ref, watch, type Ref } from "vue";
import { useI18n } from "vue-i18n";
import { BarChart3, CreditCard, Laptop, Package, Users } from "@lucide/vue";
import { Card, CardContent } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useAuthStore } from "@/stores/auth";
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
const periodDays = inject<Ref<1 | 7 | 30>>("ownerPeriodDays", ref(7));

const tab = ref<"sales" | "profit" | "team" | "inventory">("sales");
const loading = ref(false);

const tabItems = computed(() => [
  { key: "sales" as const, label: t("owner.reports.tabs.sales") },
  { key: "profit" as const, label: t("owner.reports.tabs.profit") },
  { key: "team" as const, label: t("owner.reports.tabs.team") },
  { key: "inventory" as const, label: t("owner.reports.tabs.inventory") },
]);

const trendPoints = ref<Array<{ label: string; total: number }>>([]);
const paymentRows = ref<Array<{ method: string; count: number; total: number }>>([]);
const topProducts = ref<Array<{ name: string; qty: number; revenue: number }>>([]);
const profit = ref<ReportProfitDTO | null>(null);
const cashiers = ref<ReportCashierPerfDTO[]>([]);
const devices = ref<Array<{ name: string; count: number; total: number }>>([]);
const invValue = ref<ReportInventoryValueDTO | null>(null);
const invAlerts = ref<ReportInventoryAlertsDTO | null>(null);

function dateRangeParams(days: number) {
  const to = new Date();
  const from = new Date();
  from.setDate(to.getDate() - (days - 1));
  const fmt = (d: Date) => d.toISOString().slice(0, 10);
  return `from=${fmt(from)}&to=${fmt(to)}`;
}

async function loadReports() {
  loading.value = true;
  const range = dateRangeParams(periodDays.value);
  const trendDays = periodDays.value === 1 ? 7 : periodDays.value;
  try {
    const [trendRes, payRes, topRes, profRes, cashRes, devRes, valRes, alertRes] =
      await Promise.all([
        auth
          .api<{ data?: Array<Record<string, unknown>> }>(`/reports/sales-trend?days=${trendDays}`)
          .catch(() => ({ data: [] })),
        auth
          .api<ReportPaymentBreakdownDTO>(`/reports/payment-breakdown?${range}`)
          .catch((): ReportPaymentBreakdownDTO => ({})),
        auth
          .api<{ data?: Array<Record<string, unknown>> }>(`/reports/top-products?${range}&limit=10`)
          .catch(() => ({ data: [] })),
        auth.api<ReportProfitDTO>(`/reports/profit?${range}`).catch(() => null),
        auth
          .api<Envelope<ReportCashierPerfDTO>>(`/reports/cashier-performance?${range}`)
          .catch(() => ({ data: [] })),
        auth
          .api<{ data?: Array<Record<string, unknown>> }>(`/reports/device-performance?${range}`)
          .catch(() => ({ data: [] })),
        auth.api<ReportInventoryValueDTO>("/reports/inventory-value").catch(() => null),
        auth.api<ReportInventoryAlertsDTO>("/reports/inventory-alerts").catch(() => null),
      ]);

    trendPoints.value = (trendRes.data ?? []).map((p) => ({
      label: String(p.date ?? p.businessDate ?? "").slice(5),
      total: Number(p.total ?? p.revenue ?? 0),
    }));

    const rawMethods = payRes.methods ?? payRes.data ?? [];
    paymentRows.value = rawMethods.map((m) => ({
      method: String(m.method ?? (m as { paymentMethod?: string }).paymentMethod ?? "—"),
      count: Number(m.transactionCount ?? (m as { count?: number }).count ?? 0),
      total: Number(m.total ?? (m as { amount?: number }).amount ?? 0),
    }));

    topProducts.value = (topRes.data ?? []).map((p) => ({
      name: String(p.productName ?? p.name ?? t("owner.reports.defaultProduct")),
      qty: Number(p.qtySold ?? p.qty ?? 0),
      revenue: Number(p.revenue ?? p.total ?? 0),
    }));

    profit.value = profRes;
    cashiers.value = cashRes.data ?? [];
    devices.value = (devRes.data ?? []).map((d) => ({
      name: String(d.deviceName ?? d.name ?? t("owner.reports.defaultTerminal")),
      count: Number(d.transactionCount ?? d.count ?? 0),
      total: Number(d.totalRevenue ?? d.total ?? 0),
    }));
    invValue.value = valRes;
    invAlerts.value = alertRes;
  } finally {
    loading.value = false;
  }
}

watch(() => [auth.activeStoreId, periodDays.value], loadReports, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">
        {{ t("owner.reports.title") }}
      </h1>
      <p class="text-sm text-muted-foreground">
        {{ t("owner.reports.subtitle", { days: periodDays }) }}
      </p>
    </div>

    <Tabs v-model="tab">
      <TabsList>
        <TabsTrigger v-for="item in tabItems" :key="item.key" :value="item.key">
          {{ item.label }}
        </TabsTrigger>
      </TabsList>
    </Tabs>

    <Card v-if="loading">
      <CardContent class="py-10 text-center text-sm text-muted-foreground">
        {{ t("owner.reports.loading") }}
      </CardContent>
    </Card>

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
          <ul v-else class="divide-y divide-border text-sm">
            <li
              v-for="row in paymentRows"
              :key="row.method"
              class="flex items-center justify-between py-2.5"
            >
              <div>
                <p class="font-medium uppercase text-foreground">{{ row.method }}</p>
                <p class="text-xs text-muted-foreground">
                  {{
                    t("owner.reports.sales.transactionCount", { count: formatNumber(row.count) })
                  }}
                </p>
              </div>
              <span class="font-mono font-semibold text-foreground">{{
                formatIDR(row.total)
              }}</span>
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
          <div class="grid grid-cols-2 gap-2 sm:grid-cols-4 md:grid-cols-7">
            <div
              v-for="pt in trendPoints"
              :key="pt.label"
              class="rounded-sm border border-border bg-muted/30 p-3 text-center"
            >
              <p class="text-xs font-mono text-muted-foreground">{{ pt.label }}</p>
              <p class="mt-1 text-xs font-mono font-semibold text-foreground">
                {{ formatIDR(pt.total) }}
              </p>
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
              <TableRow v-for="c in cashiers" :key="c.cashierName">
                <TableCell class="font-medium text-foreground">{{ c.cashierName }}</TableCell>
                <TableCell class="text-right font-mono text-muted-foreground">
                  {{ formatNumber(c.transactionCount) }}
                </TableCell>
                <TableCell class="text-right font-mono font-semibold text-foreground">
                  {{ formatIDR(c.totalRevenue) }}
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
              {{ formatNumber(invValue.totalSkus) }}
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
              {{ formatIDR(invValue.costValue) }}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <p class="text-xs uppercase text-muted-foreground">
              {{ t("owner.reports.inventory.retailValue") }}
            </p>
            <p class="mt-2 text-2xl font-bold font-mono text-primary">
              {{ formatIDR(invValue.retailValue) }}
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
              <span class="font-mono text-xs text-amber-600 dark:text-amber-400 font-semibold">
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
