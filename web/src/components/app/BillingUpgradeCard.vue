<script setup lang="ts">
import { computed, ref, watch } from "vue";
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
import { ApiError } from "@/lib/api";
import { formatDateTime, formatIDR } from "@/lib/utils";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

interface BillingConfig {
  enabled: boolean;
  clientKey?: string;
  isProduction: boolean;
  starterMonthlyIdr: number;
  starterAnnualIdr: number;
  extraSeatMonthIdr: number;
  extraSeatYearIdr: number;
  branchMonthlyIdr: number;
  branchAnnualIdr: number;
}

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
  paidAt?: string;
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
const orders = ref<BillingOrder[]>([]);
const loading = ref(false);
const busy = ref(false);
const errorMsg = ref("");

const planCode = ref<"starter" | "branch">("starter");
const cycle = ref<"monthly" | "annual">("annual");
const extraSeats = ref<number>(0);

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

const safeExtraSeats = computed(() => {
  const n = Math.floor(Number(extraSeats.value) || 0);
  return Math.max(0, Math.min(50, n));
});

const starterPrice = computed(() => {
  const c = config.value;
  if (!c) return 0;
  return cycle.value === "annual" ? c.starterAnnualIdr : c.starterMonthlyIdr;
});

const branchPrice = computed(() => {
  const c = config.value;
  if (!c) return 0;
  return cycle.value === "annual" ? c.branchAnnualIdr : c.branchMonthlyIdr;
});

const extraSeatPrice = computed(() => {
  const c = config.value;
  if (!c) return 0;
  return cycle.value === "annual" ? c.extraSeatYearIdr : c.extraSeatMonthIdr;
});

const totalIdr = computed(() => {
  const base = planCode.value === "branch" ? branchPrice.value : starterPrice.value;
  return base + safeExtraSeats.value * extraSeatPrice.value;
});

const totalSeats = computed(() => (planCode.value === "branch" ? 5 : 2) + safeExtraSeats.value);

function adjustExtraSeats(delta: number) {
  extraSeats.value = Math.max(0, Math.min(50, safeExtraSeats.value + delta));
}

async function loadSnapScript(clientKey: string, isProduction: boolean): Promise<boolean> {
  if (window.snap) return true;
  if (!clientKey) return false;
  const src = isProduction
    ? "https://app.midtrans.com/snap/snap.js"
    : "https://app.sandbox.midtrans.com/snap/snap.js";
  const existing = document.querySelector<HTMLScriptElement>(`script[src="${src}"]`);
  if (existing) {
    return new Promise((resolve) => {
      existing.addEventListener("load", () => resolve(Boolean(window.snap)), { once: true });
      existing.addEventListener("error", () => resolve(false), { once: true });
    });
  }
  return new Promise((resolve) => {
    const script = document.createElement("script");
    script.src = src;
    script.setAttribute("data-client-key", clientKey);
    script.async = true;
    script.onload = () => resolve(Boolean(window.snap));
    script.onerror = () => resolve(false);
    document.head.appendChild(script);
  });
}

async function loadBilling() {
  if (!auth.activeStoreId) return;
  loading.value = true;
  errorMsg.value = "";
  try {
    const [cfg, list] = await Promise.all([
      auth.api<BillingConfig>("/billing/config").catch(() => null),
      auth.api<{ items: BillingOrder[] }>("/billing/orders?limit=10").catch(() => ({ items: [] })),
    ]);
    config.value = cfg;
    orders.value = list.items ?? [];
  } finally {
    loading.value = false;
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
    await loadBilling();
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

async function startCheckout() {
  if (isAllBranches.value) return;
  busy.value = true;
  errorMsg.value = "";
  try {
    const order = await auth.api<BillingOrder>("/billing/checkout", {
      method: "POST",
      body: {
        planCode: planCode.value,
        cycle: cycle.value,
        extraSeats: safeExtraSeats.value,
      },
    });
    await loadBilling();
    await openPayment(order);
  } catch (err) {
    errorMsg.value =
      err instanceof ApiError ? err.message : t("owner.settings.billing.checkoutError");
  } finally {
    busy.value = false;
  }
}

watch(() => auth.activeStoreId, loadBilling, { immediate: true });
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
        @click="loadBilling"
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

        <!-- Flat Plan Options -->
        <div
          class="grid grid-cols-1 sm:grid-cols-2 divide-y sm:divide-y-0 sm:divide-x divide-border rounded-sm border border-border"
        >
          <button
            type="button"
            :aria-pressed="planCode === 'starter'"
            :class="[
              'flex flex-col justify-between gap-3 p-4 text-left transition-colors',
              planCode === 'starter' ? 'bg-muted/50' : 'bg-transparent hover:bg-muted/25',
            ]"
            @click="planCode = 'starter'"
          >
            <div class="flex flex-col gap-1">
              <div class="flex items-center gap-2">
                <span
                  :class="[
                    'size-2 rounded-full',
                    planCode === 'starter' ? 'bg-primary' : 'bg-border',
                  ]"
                  aria-hidden="true"
                />
                <span class="text-sm font-semibold text-foreground">
                  {{ t("owner.settings.billing.starterName") }}
                </span>
              </div>
              <p class="pl-4 text-xs text-muted-foreground">
                {{ t("owner.settings.billing.starterDesc") }}
              </p>
            </div>
            <div class="flex items-baseline justify-between gap-2 pl-4">
              <span class="text-xs text-muted-foreground">
                {{ t("owner.settings.billing.starterSeats") }}
              </span>
              <span class="font-mono text-sm font-semibold tabular-nums text-foreground">
                {{ formatIDR(starterPrice)
                }}<span class="text-xs font-normal text-muted-foreground">{{
                  cycle === "annual"
                    ? t("owner.settings.billing.perYear")
                    : t("owner.settings.billing.perMonth")
                }}</span>
              </span>
            </div>
          </button>

          <button
            type="button"
            :aria-pressed="planCode === 'branch'"
            :class="[
              'flex flex-col justify-between gap-3 p-4 text-left transition-colors',
              planCode === 'branch' ? 'bg-muted/50' : 'bg-transparent hover:bg-muted/25',
            ]"
            @click="planCode = 'branch'"
          >
            <div class="flex flex-col gap-1">
              <div class="flex items-center gap-2">
                <span
                  :class="[
                    'size-2 rounded-full',
                    planCode === 'branch' ? 'bg-primary' : 'bg-border',
                  ]"
                  aria-hidden="true"
                />
                <span class="text-sm font-semibold text-foreground">
                  {{ t("owner.settings.billing.branchName") }}
                </span>
              </div>
              <p class="pl-4 text-xs text-muted-foreground">
                {{ t("owner.settings.billing.branchDesc") }}
              </p>
            </div>
            <div class="flex items-baseline justify-between gap-2 pl-4">
              <span class="text-xs text-muted-foreground">
                {{ t("owner.settings.billing.branchSeats") }}
              </span>
              <span class="font-mono text-sm font-semibold tabular-nums text-foreground">
                {{ formatIDR(branchPrice)
                }}<span class="text-xs font-normal text-muted-foreground">{{
                  cycle === "annual"
                    ? t("owner.settings.billing.perYear")
                    : t("owner.settings.billing.perMonth")
                }}</span>
              </span>
            </div>
          </button>
        </div>

        <!-- Extra Terminals Row -->
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <p class="text-sm font-medium text-foreground">
              {{ t("owner.settings.billing.extraSeatsLabel") }}
            </p>
            <p class="text-xs text-muted-foreground font-mono tabular-nums">
              {{ t("owner.settings.billing.extraSeatsHint", { price: formatIDR(extraSeatPrice) }) }}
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

        <!-- Summary & Pay -->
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
            @click="startCheckout"
          >
            <Loader2 v-if="busy" class="size-4 animate-spin" />
            <CreditCard v-else class="size-4" />
            {{ t("owner.settings.billing.payNow") }}
          </Button>
        </div>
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
              {{ t("owner.settings.billing.monthsShort") }} · {{ order.deviceSeats }}
              {{ t("owner.settings.billing.seatsShort") }}
            </TableCell>
            <TableCell class="font-mono tabular-nums text-foreground">
              {{ formatIDR(order.amountIdr) }}
            </TableCell>
            <TableCell>
              <StatusBadge :status="order.status === 'paid' ? 'active' : order.status" />
            </TableCell>
            <TableCell class="text-muted-foreground">
              {{ formatDateTime(order.createdAt) }}
            </TableCell>
            <TableCell class="text-right">
              <Button
                v-if="
                  config?.enabled &&
                  order.status === 'pending' &&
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
