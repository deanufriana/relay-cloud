<script setup lang="ts">
import { computed, inject, ref, watch, type Ref } from "vue";
import {
  AlertTriangle,
  Banknote,
  BarChart3,
  Monitor,
  Package,
  ReceiptText,
  TrendingUp,
} from "@lucide/vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import { useAuthStore } from "@/stores/auth";
import { formatIDR, formatIDRCompact, formatNumber } from "@/lib/utils";

const auth = useAuthStore();
const periodDays = inject<Ref<1 | 7 | 30>>("ownerPeriodDays", ref(7));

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
const periodLabel = computed(() =>
  periodDays.value === 1 ? "Hari ini" : `${periodDays.value} hari terakhir`,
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

function asNumber(obj: Record<string, unknown>, keys: string[]): number {
  for (const key of keys) {
    const val = obj[key];
    if (typeof val === "number" && Number.isFinite(val)) return val;
  }
  return 0;
}

async function loadData() {
  loading.value = true;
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
      kpi.value = {
        revenue: asNumber(dashRes, ["totalRevenue", "totalSales", "revenue", "grossSales"]),
        transactions: asNumber(dashRes, ["totalTransactions", "transactionCount", "count"]),
        grossProfit: asNumber(dashRes, ["grossProfit", "totalProfit", "profit"]),
        activeTerminals: asNumber(dashRes, ["activeDevices", "activeTerminals", "storeCount"]),
      };
      const rawPoints = Array.isArray(trendRes.data)
        ? trendRes.data
        : Array.isArray(trendRes.points)
          ? trendRes.points
          : [];
      trendPoints.value = rawPoints.map((p: Record<string, unknown>) => ({
        label: String(p.date ?? p.businessDate ?? p.label ?? ""),
        total: asNumber(p, ["total", "revenue", "sales", "netSales"]),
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

      const today = (dashRes.today ?? dashRes.summary ?? dashRes) as Record<string, unknown>;
      kpi.value = {
        revenue: asNumber(today, ["totalRevenue", "netSales", "totalSales", "revenue"]),
        transactions: asNumber(today, ["transactionCount", "totalTransactions", "count"]),
        grossProfit: asNumber(today, ["grossProfit", "profit", "totalProfit"]),
        activeTerminals: Array.isArray(devicesList.data) ? devicesList.data.length : 0,
      };
      lowStockProducts.value = lowRes.data ?? [];

      trendPoints.value = (trendRes.data ?? []).map((p) => ({
        label: String(p.date ?? p.businessDate ?? "").slice(5),
        total: asNumber(p, ["total", "revenue", "netSales", "sales"]),
      }));

      deviceRows.value = (devRes.data ?? []).map((d) => ({
        name: String(d.deviceName ?? d.name ?? d.deviceId ?? "Terminal"),
        transactions: asNumber(d, ["transactionCount", "transactions", "count"]),
        revenue: asNumber(d, ["totalRevenue", "netSales", "revenue", "total"]),
      }));

      topProducts.value = (prodRes.data ?? []).map((p) => ({
        name: String(p.productName ?? p.name ?? "Produk"),
        qty: asNumber(p, ["qtySold", "quantity", "qty", "totalQty"]),
        revenue: asNumber(p, ["revenue", "totalRevenue", "total"]),
      }));
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : "Gagal memuat ringkasan.";
  } finally {
    loading.value = false;
  }
}

watch([() => auth.activeStoreId, periodDays], loadData, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">
        {{ isMultiStore ? "Ringkasan Semua Cabang" : (auth.activeStore?.name ?? "Overview") }}
      </h1>
      <p class="text-sm text-muted-foreground">
        Pantau performa penjualan, kontribusi terminal, dan produk terlaris.
      </p>
    </div>

    <div
      v-if="error"
      role="alert"
      class="rounded-sm border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
    >
      {{ error }}
    </div>

    <!-- 4-Card KPI Strip with Skeleton Loaders -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div class="rounded-lg border border-border bg-card p-5 shadow-2xs">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">Omzet</p>
          <Banknote aria-hidden="true" class="size-4 text-muted-foreground/70" />
        </div>
        <div v-if="loading" class="mt-3 h-7 w-32 animate-pulse rounded-sm bg-muted" />
        <template v-else>
          <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
            {{ formatIDR(kpi.revenue) }}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">{{ periodLabel }}</p>
        </template>
      </div>
      <div class="rounded-lg border border-border bg-card p-5 shadow-2xs">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Transaksi
          </p>
          <ReceiptText aria-hidden="true" class="size-4 text-muted-foreground/70" />
        </div>
        <div v-if="loading" class="mt-3 h-7 w-16 animate-pulse rounded-sm bg-muted" />
        <template v-else>
          <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
            {{ formatNumber(kpi.transactions) }}
          </p>
          <p class="mt-1 text-xs text-muted-foreground font-mono tabular-nums">
            Rata-rata {{ formatIDR(avgOrderValue) }}
          </p>
        </template>
      </div>
      <div v-if="isAdmin" class="rounded-lg border border-border bg-card p-5 shadow-2xs">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Laba Kotor (HPP)
          </p>
          <TrendingUp aria-hidden="true" class="size-4 text-muted-foreground/70" />
        </div>
        <div v-if="loading" class="mt-3 h-7 w-28 animate-pulse rounded-sm bg-muted" />
        <template v-else>
          <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
            {{ formatIDR(kpi.grossProfit) }}
          </p>
          <p class="mt-1 text-xs text-muted-foreground font-mono tabular-nums">
            Margin {{ grossMarginPct }}%
          </p>
        </template>
      </div>
      <div v-if="isAdmin" class="rounded-lg border border-border bg-card p-5 shadow-2xs">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            {{ isMultiStore ? "Cabang / Terminal" : "Terminal Terdaftar" }}
          </p>
          <Monitor aria-hidden="true" class="size-4 text-muted-foreground/70" />
        </div>
        <div v-if="loading" class="mt-3 h-7 w-12 animate-pulse rounded-sm bg-muted" />
        <template v-else>
          <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-foreground">
            {{ formatNumber(kpi.activeTerminals) }}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">
            {{ isMultiStore ? "Total perangkat aktif" : "Perangkat terdaftar" }}
          </p>
        </template>
      </div>
      <div v-if="!isAdmin" class="rounded-lg border border-border bg-card p-5 shadow-2xs">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Produk Stok Menipis
          </p>
          <AlertTriangle aria-hidden="true" class="size-4 text-amber-500" />
        </div>
        <div v-if="loading" class="mt-3 h-7 w-12 animate-pulse rounded-sm bg-muted" />
        <template v-else>
          <p class="mt-2 font-mono text-2xl font-bold tabular-nums text-amber-600">
            {{ formatNumber(lowStockProducts.length) }}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">
            {{ lowStockProducts.length > 0 ? "Perlu restock segera" : "Semua stok aman" }}
          </p>
        </template>
      </div>
    </div>

    <!-- Interactive Sales Trend Chart -->
    <div class="rounded-lg border border-border bg-card p-5 shadow-2xs space-y-4">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-sm font-semibold text-foreground">Tren Penjualan</h2>
        <span
          v-if="hoveredIndex !== null && trendPoints[hoveredIndex]"
          class="font-mono text-xs font-medium tabular-nums text-primary"
        >
          {{ trendPoints[hoveredIndex].label }} · {{ formatIDR(trendPoints[hoveredIndex].total) }}
        </span>
        <span v-else class="text-xs text-muted-foreground font-mono">{{ periodDays }} hari</span>
      </div>

      <div v-if="loading" class="h-48 animate-pulse rounded-sm bg-muted/50" />
      <EmptyState
        v-else-if="trendPoints.length === 0"
        :icon="BarChart3"
        title="Belum ada data penjualan"
        description="Transaksi pada periode yang dipilih akan tampil di grafik ini."
      />
      <div v-else class="relative h-48 pt-6">
        <!-- Subtle horizontal gridlines -->
        <div
          class="pointer-events-none absolute inset-x-0 top-6 bottom-6 flex flex-col justify-between"
          aria-hidden="true"
        >
          <div class="flex items-center gap-2 border-t border-dashed border-border/80">
            <span class="font-mono text-[10px] text-muted-foreground bg-card pr-1 -mt-2">
              {{ formatIDRCompact(maxTrend) }}
            </span>
          </div>
          <div class="flex items-center gap-2 border-t border-dashed border-border/60">
            <span class="font-mono text-[10px] text-muted-foreground bg-card pr-1 -mt-2">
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
                class="pointer-events-none absolute -top-7 left-1/2 -translate-x-1/2 whitespace-nowrap rounded-sm bg-foreground px-2 py-0.5 font-mono text-[10px] font-medium text-background shadow-sm"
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
            <span class="h-4 text-[10px] font-mono text-muted-foreground whitespace-nowrap">
              {{ point.label }}
            </span>
          </button>
        </div>
      </div>
    </div>

    <!-- Breakdown Tables -->
    <div v-if="!isMultiStore" class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <!-- Per-Device Breakdown (Admin+) / Low-Stock Alerts (Kasir) -->
      <div
        v-if="isAdmin"
        class="rounded-lg border border-border bg-card shadow-2xs overflow-hidden"
      >
        <div class="border-b border-border px-5 py-3.5">
          <h2 class="text-sm font-semibold text-foreground">Pendapatan per Terminal</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground">
              <tr>
                <th class="px-5 py-2.5">Terminal</th>
                <th class="px-5 py-2.5 text-right">Trx</th>
                <th class="px-5 py-2.5 text-right">Omzet</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-if="deviceRows.length === 0">
                <td colspan="3">
                  <EmptyState
                    compact
                    :icon="Monitor"
                    title="Belum ada data terminal"
                    description="Pendapatan per terminal akan muncul setelah ada transaksi."
                  />
                </td>
              </tr>
              <tr
                v-for="row in deviceRows"
                :key="row.name"
                class="transition-colors hover:bg-muted/40"
              >
                <td class="px-5 py-3 font-medium text-foreground">{{ row.name }}</td>
                <td class="px-5 py-3 text-right font-mono tabular-nums text-muted-foreground">
                  {{ formatNumber(row.transactions) }}
                </td>
                <td class="px-5 py-3 text-right font-mono tabular-nums text-foreground">
                  {{ formatIDR(row.revenue) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-else class="rounded-lg border border-border bg-card shadow-2xs overflow-hidden">
        <div class="border-b border-border px-5 py-3.5">
          <h2 class="text-sm font-semibold text-foreground">Peringatan Stok Menipis</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground">
              <tr>
                <th class="px-5 py-2.5">Produk</th>
                <th class="px-5 py-2.5 text-right">Sisa</th>
                <th class="px-5 py-2.5 text-right">Min</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-if="lowStockProducts.length === 0">
                <td colspan="3">
                  <EmptyState
                    compact
                    tone="positive"
                    :icon="Package"
                    title="Semua stok aman"
                    description="Tidak ada produk di bawah batas stok minimum."
                  />
                </td>
              </tr>
              <tr
                v-for="item in lowStockProducts"
                :key="item.id"
                class="transition-colors hover:bg-muted/40"
              >
                <td class="px-5 py-3 font-medium text-foreground">{{ item.name }}</td>
                <td
                  class="px-5 py-3 text-right font-mono tabular-nums text-amber-600 font-semibold"
                >
                  {{ formatNumber(item.stock) }}
                </td>
                <td class="px-5 py-3 text-right font-mono tabular-nums text-muted-foreground">
                  {{ formatNumber(item.minStock ?? 0) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Top Products -->
      <div class="rounded-lg border border-border bg-card shadow-2xs overflow-hidden">
        <div class="border-b border-border px-5 py-3.5">
          <h2 class="text-sm font-semibold text-foreground">Produk Terlaris</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground">
              <tr>
                <th class="px-5 py-2.5">Produk</th>
                <th class="px-5 py-2.5 text-right">Terjual</th>
                <th class="px-5 py-2.5 text-right">Omzet</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-if="topProducts.length === 0">
                <td colspan="3">
                  <EmptyState
                    compact
                    :icon="Package"
                    title="Belum ada produk terjual"
                    description="Produk terlaris pada periode ini akan muncul di sini."
                  />
                </td>
              </tr>
              <tr
                v-for="row in topProducts"
                :key="row.name"
                class="transition-colors hover:bg-muted/40"
              >
                <td class="px-5 py-3 font-medium text-foreground">{{ row.name }}</td>
                <td class="px-5 py-3 text-right font-mono tabular-nums text-muted-foreground">
                  {{ formatNumber(row.qty) }}
                </td>
                <td class="px-5 py-3 text-right font-mono tabular-nums text-foreground">
                  {{ formatIDR(row.revenue) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>
