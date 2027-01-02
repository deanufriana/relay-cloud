<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { CreditCard, ExternalLink, Loader2, Minus, Plus, RefreshCw } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import type { LicenseStatusDTO } from "@/lib/types";
import { ApiError } from "@/lib/api";
import { type BillingConfig, loadSnapScript } from "@/lib/midtrans";
import { formatDateTime, formatIDR } from "@/lib/utils";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

interface BillingOrder {
  id: string;
  orderCode: string;
  storeId: string;
  planCode: "starter" | "branch";
  cycle: "monthly" | "annual";
  months: number;
  deviceSeats: number;
  amountIdr: number;
  status: "pending" | "paid" | "expired" | "failed" | "refunded";
  provider: string;
  paymentType?: string;
  snapToken?: string;
  paymentUrl?: string;
  isSeatAddon?: boolean;
  paidAt?: string;
  expiresAt?: string;
  createdAt: string;
}

declare global {
  interface Window {
    snap?: {
      pay: (
        token: string,
        callbacks?: {
          onSuccess?: () => void;
          onPending?: () => void;
          onError?: () => void;
          onClose?: () => void;
        },
      ) => void;
    };
  }
}

const emit = defineEmits<{ paid: [] }>();

const { t } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();

const isOwner = computed(() => auth.hasMinRole("owner"));
const isAllBranches = computed(
  () => auth.activeStoreId === "all" && auth.manageableStores.length > 1,
);
const config = ref<BillingConfig | null>(null);
const license = ref<LicenseStatusDTO | null>(null);
const orders = ref<BillingOrder[]>([]);
const loading = ref(false);
const busy = ref(false);
const errorMsg = ref("");

const cycle = ref<"monthly" | "annual">("annual");
const extraSeats = ref<number>(0);
const addSeats = ref<number>(1);
const busyAction = ref<"renew" | "addon" | null>(null);

const hasActiveOnlineLicense = computed(() => {
  const lic = license.value;
  if (!lic || lic.mode !== "online" || lic.perpetual || (lic.deviceSeats ?? 0) <= 0) return false;
  if (!lic.expiresAt) return false;
  return new Date(lic.expiresAt).getTime() > Date.now();
});
const addonRemainingMonths = computed(() => {
  const exp = license.value?.expiresAt;
  if (!exp) return 1;
  const remainingMs = new Date(exp).getTime() - Date.now();
  const remainingDays = Math.max(1, Math.ceil(remainingMs / (24 * 60 * 60 * 1000)));
  return Math.max(1, Math.floor((remainingDays + 30) / 31));
});
const addonBillableMonths = computed(() => {
  const c = config.value;
  if (!c) return 1;
  const m = addonRemainingMonths.value;
  return Math.floor(m / 12) * c.annualMonths + Math.min(m % 12, c.annualMonths);
});
const currentSeats = computed(() => Math.max(2, license.value?.deviceSeats ?? 2));
const currentExtraSeats = computed(() => Math.max(0, currentSeats.value - 2));

const cycleModel = computed<string>({
  get: () => cycle.value,
  set: (val) => {
    if (val === "monthly" || val === "annual") cycle.value = val;
  },
});

const extraSeatsModel = computed<string>({
  get: () => String(extraSeats.value),
  set: (val) => {
    const n = Math.floor(Number(val) || 0);
    extraSeats.value = Math.max(0, Math.min(50, n));
  },
});

const addSeatsModel = computed<string>({
  get: () => String(addSeats.value),
  set: (val) => {
    const n = Math.floor(Number(val) || 1);
    addSeats.value = Math.max(1, Math.min(50, n));
  },
});

const safeExtraSeats = computed(() => {
  const n = Math.floor(Number(extraSeats.value) || 0);
  return Math.max(0, Math.min(50, n));
});

const safeAddSeats = computed(() => {
  const n = Math.floor(Number(addSeats.value) || 1);
  return Math.max(1, Math.min(50, n));
});

const multiplier = computed(() => {
  const c = config.value;
  if (!c) return 1;
  return cycle.value === "annual" ? c.annualMonths : 1;
});

const basePrice = computed(() =>
  config.value ? config.value.baseMonthlyIdr * multiplier.value : 0,
);
const tier2Price = computed(() =>
  config.value ? config.value.tier2SeatIdr * multiplier.value : 0,
);
const tier3Price = computed(() =>
  config.value ? config.value.tier3SeatIdr * multiplier.value : 0,
);

function monthlyForExtra(extra: number): number {
  const c = config.value;
  if (!c) return 0;
  let total = c.baseMonthlyIdr;
  if (extra >= 1) total += c.tier2SeatIdr;
  if (extra >= 2) total += (extra - 1) * c.tier3SeatIdr;
  return total;
}

const renewTotalIdr = computed(() => {
  if (!config.value) return 0;
  return monthlyForExtra(currentExtraSeats.value) * multiplier.value;
});

const addonTotalIdr = computed(() => {
  if (!config.value) return 0;
  const delta =
    monthlyForExtra(currentExtraSeats.value + safeAddSeats.value) -
    monthlyForExtra(currentExtraSeats.value);
  return delta * addonBillableMonths.value;
});

const nextSeatPrice = computed(() => {
  if (!config.value) return 0;
  return monthlyForExtra(currentExtraSeats.value + 1) - monthlyForExtra(currentExtraSeats.value);
});

const totalIdr = computed(() => {
  if (!config.value) return 0;
  return monthlyForExtra(safeExtraSeats.value) * multiplier.value;
});

const totalSeats = computed(() => 2 + safeExtraSeats.value);

function adjustExtraSeats(delta: number) {
  extraSeats.value = Math.max(0, Math.min(50, safeExtraSeats.value + delta));
}

function adjustAddSeats(delta: number) {
  addSeats.value = Math.max(1, Math.min(50, safeAddSeats.value + delta));
}

function isOrderExpired(order: BillingOrder): boolean {
  if (order.status === "expired") return true;
  if (order.status !== "pending" || !order.expiresAt) return false;
  return new Date(order.expiresAt).getTime() <= Date.now();
}

function displayOrderStatus(order: BillingOrder) {
  if (order.status === "paid") return "active";
  if (isOrderExpired(order)) return "expired";
  return order.status;
}

const ORDER_SYNC_COOLDOWN_MS = 60_000;
const lastOrderSyncAt = new Map<string, number>();

async function syncPendingOrders(list: BillingOrder[], storeId: string, force = false) {
  if (!config.value?.enabled) return;
  const now = Date.now();
  const pending = list.filter((o) => {
    if (o.status !== "pending") return false;
    if (force) return true;
    const last = lastOrderSyncAt.get(o.orderCode) ?? 0;
    return now - last >= ORDER_SYNC_COOLDOWN_MS;
  });
  if (pending.length === 0) return;
  for (const o of pending) {
    lastOrderSyncAt.set(o.orderCode, now);
  }
  const results = await Promise.allSettled(
    pending.map((o) =>
      auth.api<BillingOrder>(`/billing/orders/${encodeURIComponent(o.orderCode)}/sync`, {
        method: "POST",
      }),
    ),
  );
  if (auth.activeStoreId !== storeId) return;
  let changed = false;
  for (const res of results) {
    if (res.status !== "fulfilled" || !res.value) continue;
    const idx = orders.value.findIndex((o) => o.orderCode === res.value.orderCode);
    if (idx !== -1 && orders.value[idx].status !== res.value.status) {
      orders.value[idx] = res.value;
      if (res.value.status === "paid") changed = true;
    }
  }
  if (changed) emit("paid");
}

async function loadBilling(syncPending = true, forceSync = false) {
  const storeId = auth.activeStoreId;
  if (!storeId) return;
  loading.value = true;
  errorMsg.value = "";
  try {
    const [cfg, list, lic] = await Promise.all([
      auth.api<BillingConfig>("/billing/config").catch(() => null),
      auth.api<{ items: BillingOrder[] }>("/billing/orders?limit=10").catch(() => ({ items: [] })),
      auth.api<LicenseStatusDTO>("/license/summary").catch(() => null),
    ]);
    if (auth.activeStoreId !== storeId) return;
    config.value = cfg;
    orders.value = list.items ?? [];
    license.value = lic;
    if (lic?.mode === "online" && (lic.deviceSeats ?? 0) > 2) {
      extraSeats.value = Math.max(0, Math.min(50, (lic.deviceSeats ?? 0) - 2));
    }
    if (syncPending) {
      void syncPendingOrders(orders.value, storeId, forceSync);
    }
  } finally {
    if (auth.activeStoreId === storeId) {
      loading.value = false;
    }
  }
}

async function pollUntilPaid(orderCode: string) {
  for (let attempt = 0; attempt < 4; attempt++) {
    await new Promise((resolve) => setTimeout(resolve, 2000));
    const synced = await auth
      .api<BillingOrder>(`/billing/orders/${encodeURIComponent(orderCode)}/sync`, {
        method: "POST",
      })
      .catch(() => null);
    await loadBilling(false);
    if (
      synced?.status === "paid" ||
      orders.value.some((o) => o.orderCode === orderCode && o.status === "paid")
    ) {
      emit("paid");
      return;
    }
  }
  emit("paid");
}

async function openPayment(order: BillingOrder) {
  if (order.snapToken && config.value?.clientKey) {
    const loaded = await loadSnapScript(config.value.clientKey, config.value.isProduction);
    if (loaded && window.snap) {
      window.snap.pay(order.snapToken, {
        onSuccess: async () => {
          toast.success(t("owner.settings.billing.paymentSuccess"));
          await pollUntilPaid(order.orderCode);
        },
        onPending: async () => {
          toast.success(t("owner.settings.billing.paymentPending"));
          await loadBilling();
        },
        onError: async () => {
          toast.error(t("owner.settings.billing.paymentError"));
          await loadBilling();
        },
        onClose: async () => {
          await loadBilling();
        },
      });
      return;
    }
  }
  if (order.paymentUrl) {
    window.open(order.paymentUrl, "_blank", "noopener,noreferrer");
  }
}

async function startCheckout(action: "renew" | "addon") {
  if (isAllBranches.value) return;
  busy.value = true;
  busyAction.value = action;
  errorMsg.value = "";
  try {
    const isAddon = action === "addon" && hasActiveOnlineLicense.value;
    const renewExtra = hasActiveOnlineLicense.value
      ? currentExtraSeats.value
      : safeExtraSeats.value;
    const order = await auth.api<BillingOrder>("/billing/checkout", {
      method: "POST",
      body: {
        planCode: "starter",
        cycle: cycle.value,
        extraSeats: isAddon ? safeAddSeats.value : renewExtra,
        isSeatAddon: isAddon,
      },
    });
    await loadBilling();
    await openPayment(order);
  } catch (err) {
    errorMsg.value =
      err instanceof ApiError ? err.message : t("owner.settings.billing.checkoutError");
  } finally {
    busy.value = false;
    busyAction.value = null;
  }
}

watch(
  () => auth.activeStoreId,
  () => void loadBilling(),
  { immediate: true },
);
</script>

<template>
  <Card>
    <CardHeader class="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex flex-col gap-1">
        <CardTitle>{{ t("owner.settings.billing.title") }}</CardTitle>
        <CardDescription>{{ t("owner.settings.billing.subtitle") }}</CardDescription>
      </div>
      <Button
        variant="ghost"
        size="sm"
        class="gap-1.5 self-start sm:self-center sm:-mr-2.5 text-muted-foreground hover:text-foreground shrink-0"
        :disabled="loading"
        @click="loadBilling(true, true)"
      >
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': loading }" />
        {{ t("owner.settings.billing.refresh") }}
      </Button>
    </CardHeader>
    <Separator />

    <CardContent class="flex flex-col gap-5">
      <Alert v-if="errorMsg" variant="destructive">{{ errorMsg }}</Alert>

      <p v-if="config && !config.enabled" class="text-sm text-muted-foreground">
        {{ t("owner.settings.billing.disabledNotice") }}
      </p>

      <div v-else-if="isOwner && config" class="flex flex-col gap-5">
        <ToggleGroup v-model="cycleModel" type="single">
          <ToggleGroupItem value="monthly">
            {{ t("owner.settings.billing.cycleMonthly") }}
          </ToggleGroupItem>
          <ToggleGroupItem value="annual">
            {{ t("owner.settings.billing.cycleAnnual") }} ·
            {{ t("owner.settings.billing.saveTwoMonths") }}
          </ToggleGroupItem>
        </ToggleGroup>

        <!-- Active online license: 2 clear direct actions (no "Online Starter" box) -->
        <div
          v-if="hasActiveOnlineLicense"
          class="divide-y divide-border rounded-sm border border-border"
        >
          <!-- Row 1: Extend subscription -->
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-4">
            <div class="space-y-0.5">
              <p class="text-sm font-semibold text-foreground">
                {{ t("owner.settings.billing.extendTitle") }}
              </p>
              <p class="text-xs text-muted-foreground">
                {{ t("owner.settings.billing.extendDesc", { seats: currentSeats }) }}
              </p>
            </div>
            <div class="flex items-center gap-3 self-start sm:self-center shrink-0">
              <span class="font-mono text-sm font-bold tabular-nums text-foreground">
                {{ formatIDR(renewTotalIdr)
                }}<span class="text-xs font-normal text-muted-foreground">{{
                  cycle === "annual"
                    ? t("owner.settings.billing.perYear")
                    : t("owner.settings.billing.perMonth")
                }}</span>
              </span>
              <Button
                size="sm"
                :disabled="busy || isAllBranches"
                class="gap-1.5"
                @click="startCheckout('renew')"
              >
                <Loader2 v-if="busy && busyAction === 'renew'" class="size-3.5 animate-spin" />
                <CreditCard v-else class="size-3.5" />
                {{ t("owner.settings.billing.extendButton") }}
              </Button>
            </div>
          </div>

          <!-- Row 2: Add terminals only -->
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-4">
            <div class="space-y-0.5">
              <p class="text-sm font-semibold text-foreground">
                {{ t("owner.settings.billing.addSeatsRowTitle") }}
              </p>
              <p class="text-xs text-muted-foreground font-mono tabular-nums">
                {{
                  t("owner.settings.billing.addSeatsRowDesc", {
                    current: currentSeats,
                    price: formatIDR(nextSeatPrice),
                    months: addonRemainingMonths,
                  })
                }}
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-3 self-start sm:self-center shrink-0">
              <div class="inline-flex items-center gap-1.5">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="size-8 px-0"
                  :disabled="safeAddSeats <= 1"
                  @click="adjustAddSeats(-1)"
                >
                  <Minus class="size-3.5" />
                </Button>
                <Input
                  v-model="addSeatsModel"
                  variant="default"
                  type="number"
                  min="1"
                  max="50"
                  class="h-8 w-14 md:h-8 px-2 text-center font-mono tabular-nums"
                />
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="size-8 px-0"
                  :disabled="safeAddSeats >= 50"
                  @click="adjustAddSeats(1)"
                >
                  <Plus class="size-3.5" />
                </Button>
              </div>
              <span class="font-mono text-sm font-bold tabular-nums text-foreground">
                {{ formatIDR(addonTotalIdr) }}
              </span>
              <Button
                size="sm"
                variant="outline"
                :disabled="busy || isAllBranches"
                class="gap-1.5"
                @click="startCheckout('addon')"
              >
                <Loader2 v-if="busy && busyAction === 'addon'" class="size-3.5 animate-spin" />
                <Plus v-else class="size-3.5" />
                {{ t("owner.settings.billing.addSeatsButton") }}
              </Button>
            </div>
          </div>
        </div>

        <!-- Not active yet (offline / expired): Activate Cloud Online -->
        <template v-else>
          <div
            class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-sm border border-border bg-muted/30 p-4"
          >
            <div class="flex flex-col gap-1">
              <span class="text-sm font-semibold text-foreground">
                {{ t("owner.settings.billing.activateTitle") }}
              </span>
              <p class="text-xs text-muted-foreground">
                {{ t("owner.settings.billing.activateDesc") }}
              </p>
            </div>
            <div class="flex flex-col sm:items-end gap-0.5 shrink-0">
              <span class="font-mono text-sm font-semibold tabular-nums text-foreground">
                {{ formatIDR(basePrice)
                }}<span class="text-xs font-normal text-muted-foreground">{{
                  cycle === "annual"
                    ? t("owner.settings.billing.perYear")
                    : t("owner.settings.billing.perMonth")
                }}</span>
              </span>
              <span class="text-xs text-muted-foreground">
                {{ t("owner.settings.billing.starterSeats") }}
              </span>
            </div>
          </div>

          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-foreground">
                {{ t("owner.settings.billing.extraSeatsLabel") }}
              </p>
              <p class="text-xs text-muted-foreground font-mono tabular-nums">
                {{
                  t("owner.settings.billing.extraSeatsTierHint", {
                    tier2: formatIDR(tier2Price),
                    tier3: formatIDR(tier3Price),
                  })
                }}
              </p>
            </div>
            <div class="inline-flex items-center gap-1.5">
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="size-8 px-0"
                :disabled="safeExtraSeats <= 0"
                @click="adjustExtraSeats(-1)"
              >
                <Minus class="size-3.5" />
              </Button>
              <Input
                v-model="extraSeatsModel"
                variant="default"
                type="number"
                min="0"
                max="50"
                class="h-8 w-14 md:h-8 px-2 text-center font-mono tabular-nums"
              />
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="size-8 px-0"
                :disabled="safeExtraSeats >= 50"
                @click="adjustExtraSeats(1)"
              >
                <Plus class="size-3.5" />
              </Button>
            </div>
          </div>

          <Separator />

          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div class="text-sm">
              <span class="text-muted-foreground">
                {{ t("owner.settings.billing.totalLabel", { seats: totalSeats }) }}
              </span>
              <span class="ml-1.5 font-mono text-base font-bold tabular-nums text-foreground">
                {{ formatIDR(totalIdr) }}
              </span>
            </div>
            <Button
              :disabled="busy || isAllBranches"
              class="gap-1.5 self-start sm:self-auto"
              @click="startCheckout('renew')"
            >
              <Loader2 v-if="busy" class="size-4 animate-spin" />
              <CreditCard v-else class="size-4" />
              {{ t("owner.settings.billing.activateButton") }}
            </Button>
          </div>
        </template>

        <p class="text-xs text-muted-foreground">
          {{ t("owner.settings.billing.addBranchNote") }}
          <RouterLink to="/app/branches" class="font-medium text-primary hover:underline">
            {{ t("owner.settings.billing.addBranchLink") }}
          </RouterLink>
        </p>
      </div>
    </CardContent>

    <!-- Billing History (aligned edge-to-edge with card like Overview tables) -->
    <template v-if="orders.length > 0">
      <Separator />
      <p class="px-5 py-3 text-xs font-medium uppercase tracking-wider text-muted-foreground">
        {{ t("owner.settings.billing.historyTitle", { count: orders.length }) }}
      </p>
      <Separator />
      <Table class="text-xs">
        <TableHeader>
          <TableRow class="hover:bg-transparent">
            <TableHead>{{ t("owner.settings.billing.colOrder") }}</TableHead>
            <TableHead>{{ t("owner.settings.billing.colPlan") }}</TableHead>
            <TableHead>{{ t("owner.settings.billing.colTotal") }}</TableHead>
            <TableHead>{{ t("owner.settings.billing.colStatus") }}</TableHead>
            <TableHead>{{ t("owner.settings.billing.colDate") }}</TableHead>
            <TableHead class="text-right">
              {{ t("owner.settings.billing.colAction") }}
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="order in orders" :key="order.id">
            <TableCell class="font-mono text-foreground">
              {{ order.orderCode }}
            </TableCell>
            <TableCell class="uppercase text-foreground">
              {{ order.planCode }} · {{ order.months }}
              {{ t("owner.settings.billing.monthsShort") }} ·
              {{ order.isSeatAddon ? `+${order.deviceSeats}` : order.deviceSeats }}
              {{ t("owner.settings.billing.seatsShort") }}
            </TableCell>
            <TableCell class="font-mono tabular-nums text-foreground">
              {{ formatIDR(order.amountIdr) }}
            </TableCell>
            <TableCell>
              <StatusBadge :status="displayOrderStatus(order)" />
            </TableCell>
            <TableCell class="text-muted-foreground">
              {{ formatDateTime(order.createdAt) }}
            </TableCell>
            <TableCell class="text-right">
              <Button
                v-if="
                  config?.enabled &&
                  order.status === 'pending' &&
                  !isOrderExpired(order) &&
                  (order.snapToken || order.paymentUrl)
                "
                size="sm"
                variant="outline"
                class="h-7 gap-1 px-2 text-xs"
                @click="openPayment(order)"
              >
                <ExternalLink class="size-3" />
                {{ t("owner.settings.billing.resumePayment") }}
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </template>
  </Card>
</template>
