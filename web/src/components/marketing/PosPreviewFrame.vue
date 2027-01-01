<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useI18n } from "vue-i18n";
import { BellRing, Cloud, WifiOff, Plus, Minus, Trash2, Printer, X } from "@lucide/vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { formatIDR } from "@/lib/utils";

const { t } = useI18n();

interface SampleProduct {
  id: string;
  shortcut: string;
  name: string;
  price: number;
}

const catalog: SampleProduct[] = [
  { id: "1", shortcut: "K", name: "Es Kopi Susu", price: 25000 },
  { id: "2", shortcut: "C", name: "Butter Croissant", price: 35000 },
  { id: "3", shortcut: "M", name: "Matcha Latte", price: 32000 },
  { id: "4", shortcut: "A", name: "Americano Iced", price: 22000 },
];

const mode = ref<"online" | "offline">("online");
const mobileTab = ref<"catalog" | "cart" | "tender">("catalog");
const cart = ref<Record<string, number>>({ "1": 2, "2": 1 });
const tendered = ref(100000);
const showReceipt = ref(false);
const qrAlertAdded = ref(false);
const qrPulse = ref(false);
const offlineQueueCount = ref(0);
const justSyncedCount = ref(0);
let syncNoticeTimer: ReturnType<typeof setTimeout> | undefined;
let qrPulseTimer: ReturnType<typeof setTimeout> | undefined;

function switchMode(next: "online" | "offline") {
  if (next === mode.value) return;
  if (next === "online" && offlineQueueCount.value > 0) {
    justSyncedCount.value = offlineQueueCount.value;
    offlineQueueCount.value = 0;
    if (syncNoticeTimer) clearTimeout(syncNoticeTimer);
    syncNoticeTimer = setTimeout(() => {
      justSyncedCount.value = 0;
    }, 4000);
  }
  mode.value = next;
}

onBeforeUnmount(() => {
  if (syncNoticeTimer) clearTimeout(syncNoticeTimer);
  if (qrPulseTimer) clearTimeout(qrPulseTimer);
});

function acceptSampleQrOrder() {
  if (qrAlertAdded.value) return;
  addItem("3");
  addItem("4");
  qrAlertAdded.value = true;
}

function receiveQrOrder(items: { posId: string; qty: number }[]) {
  if (items.length === 0) return;
  switchMode("online");
  for (const item of items) {
    cart.value[item.posId] = (cart.value[item.posId] ?? 0) + item.qty;
  }
  if (tendered.value < total.value) {
    tendered.value = total.value;
  }
  showReceipt.value = false;
  qrAlertAdded.value = true;
  qrPulse.value = true;
  if (qrPulseTimer) clearTimeout(qrPulseTimer);
  qrPulseTimer = setTimeout(() => {
    qrPulse.value = false;
  }, 2400);
}

defineExpose({ receiveQrOrder });

const cartItems = computed(() =>
  catalog
    .filter((item) => (cart.value[item.id] ?? 0) > 0)
    .map((item) => ({
      ...item,
      qty: cart.value[item.id],
      lineTotal: item.price * cart.value[item.id],
    })),
);

const total = computed(() => cartItems.value.reduce((sum, item) => sum + item.lineTotal, 0));
const change = computed(() => Math.max(0, tendered.value - total.value));
const invoiceNo = computed(() =>
  mode.value === "offline" ? "OFF-T01-20261226-0001" : "INV-T01-20261226-0042",
);

function addItem(id: string) {
  cart.value[id] = (cart.value[id] ?? 0) + 1;
  if (tendered.value < total.value) {
    tendered.value = total.value;
  }
}

function decItem(id: string) {
  const next = (cart.value[id] ?? 0) - 1;
  if (next <= 0) {
    delete cart.value[id];
  } else {
    cart.value[id] = next;
  }
}

function clearCart() {
  cart.value = {};
  showReceipt.value = false;
  qrAlertAdded.value = false;
}

function simulatePay() {
  if (total.value === 0) return;
  if (tendered.value < total.value) {
    tendered.value = total.value;
  }
  if (mode.value === "offline") {
    offlineQueueCount.value += 1;
  }
  showReceipt.value = true;
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === "F8") {
    event.preventDefault();
    simulatePay();
  } else if (event.key === "Escape") {
    if (showReceipt.value) {
      showReceipt.value = false;
    } else {
      clearCart();
    }
  }
}
</script>

<template>
  <div
    tabindex="0"
    :aria-label="t('marketing.posPreview.ariaLabel')"
    class="relative rounded-2xl border border-border-subtle bg-surface-elevated shadow-lg overflow-hidden focus:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    @keydown="onKeydown"
  >
    <!-- Window Chrome -->
    <div
      class="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-muted/40 px-4 py-2.5"
    >
      <div class="flex items-center gap-3">
        <div class="flex items-center gap-1.5" aria-hidden="true">
          <span class="h-2.5 w-2.5 rounded-full bg-border-subtle" />
          <span class="h-2.5 w-2.5 rounded-full bg-border-subtle" />
          <span class="h-2.5 w-2.5 rounded-full bg-border-subtle" />
        </div>
        <span class="text-xs font-medium text-muted-foreground font-mono">
          {{ t("marketing.posPreview.windowTitle") }}
        </span>
      </div>

      <!-- Live Online/Offline Switch & QR Alert -->
      <div class="flex items-center gap-2">
        <button
          v-if="mode === 'online'"
          type="button"
          :disabled="qrAlertAdded"
          :aria-label="t('marketing.posPreview.qrAlertAria')"
          :class="[
            'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium transition-colors',
            qrPulse && 'ring-2 ring-primary/40 animate-pulse',
            qrAlertAdded
              ? 'cursor-default border-emerald-600/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
              : 'border-primary/30 bg-primary-soft text-primary hover:bg-primary/15',
          ]"
          @click="acceptSampleQrOrder"
        >
          <BellRing class="h-3 w-3 shrink-0" aria-hidden="true" />
          <span class="hidden sm:inline">{{
            qrAlertAdded
              ? t("marketing.posPreview.qrAlertAdded")
              : t("marketing.posPreview.qrAlert")
          }}</span>
          <span class="sm:hidden">QR +1</span>
        </button>

        <div
          class="inline-flex items-center rounded-sm border border-border bg-background p-0.5 text-xs"
        >
          <button
            type="button"
            :aria-pressed="mode === 'online'"
            :class="[
              'inline-flex items-center gap-1.5 rounded-sm px-2.5 py-1 font-medium transition-colors',
              mode === 'online'
                ? 'bg-emerald-700 text-white'
                : 'text-muted-foreground hover:text-foreground',
            ]"
            @click="switchMode('online')"
          >
            <Cloud class="h-3.5 w-3.5" />
            {{ t("marketing.posPreview.onlineSync") }}
          </button>
          <button
            type="button"
            :aria-pressed="mode === 'offline'"
            :class="[
              'inline-flex items-center gap-1.5 rounded-sm px-2.5 py-1 font-medium transition-colors',
              mode === 'offline'
                ? 'bg-foreground text-background'
                : 'text-muted-foreground hover:text-foreground',
            ]"
            @click="switchMode('offline')"
          >
            <WifiOff class="h-3.5 w-3.5" />
            {{ t("marketing.posPreview.offlineMode") }}
          </button>
        </div>
      </div>
    </div>

    <!-- Mobile Tab Switcher -->
    <div class="flex md:hidden border-b border-border bg-muted/20 text-xs font-medium">
      <button
        type="button"
        :class="[
          'flex-1 py-2.5',
          mobileTab === 'catalog'
            ? 'border-b-2 border-primary text-foreground'
            : 'text-muted-foreground',
        ]"
        @click="mobileTab = 'catalog'"
      >
        {{ t("marketing.posPreview.tabCatalog") }}
      </button>
      <button
        type="button"
        :class="[
          'flex-1 py-2.5',
          mobileTab === 'cart'
            ? 'border-b-2 border-primary text-foreground'
            : 'text-muted-foreground',
        ]"
        @click="mobileTab = 'cart'"
      >
        {{ t("marketing.posPreview.tabCart", { count: cartItems.length }) }}
      </button>
      <button
        type="button"
        :class="[
          'flex-1 py-2.5',
          mobileTab === 'tender'
            ? 'border-b-2 border-primary text-foreground'
            : 'text-muted-foreground',
        ]"
        @click="mobileTab = 'tender'"
      >
        {{ t("marketing.posPreview.tabTender") }}
      </button>
    </div>

    <!-- 3-Column Workstation Preview -->
    <div
      class="relative grid grid-cols-1 md:grid-cols-12 divide-y md:divide-y-0 md:divide-x divide-border min-h-72 text-left"
    >
      <!-- Column 1: Catalog -->
      <div :class="['md:col-span-5 p-4 space-y-2.5', mobileTab !== 'catalog' && 'hidden md:block']">
        <div class="flex items-center justify-between text-xs text-muted-foreground">
          <span class="font-medium uppercase tracking-wider">{{
            t("marketing.posPreview.catalogTitle")
          }}</span>
          <span class="rounded-sm bg-muted px-1.5 py-0.5 font-mono text-[11px]">{{
            t("marketing.posPreview.searchHint")
          }}</span>
        </div>
        <div class="space-y-1.5">
          <button
            v-for="item in catalog"
            :key="item.id"
            type="button"
            class="flex w-full items-center justify-between rounded-sm border border-border bg-background px-3 py-2.5 text-left hover:border-primary/50 hover:bg-muted/40 transition-colors"
            @click="addItem(item.id)"
          >
            <span class="flex items-center gap-2.5 min-w-0">
              <span
                class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm bg-muted font-mono text-[11px] font-semibold text-foreground"
              >
                {{ item.shortcut }}
              </span>
              <span class="truncate text-sm font-medium text-foreground">{{ item.name }}</span>
            </span>
            <span class="font-mono text-xs tabular-nums text-muted-foreground">
              {{ formatIDR(item.price) }}
            </span>
          </button>
        </div>
      </div>

      <!-- Column 2: Active Cart -->
      <div
        :class="[
          'md:col-span-4 p-4 flex flex-col gap-2.5',
          mobileTab !== 'cart' && 'hidden md:flex',
        ]"
      >
        <div class="flex items-center justify-between text-xs text-muted-foreground">
          <span class="font-medium uppercase tracking-wider">{{
            t("marketing.posPreview.cartTitle")
          }}</span>
          <button
            v-if="cartItems.length > 0"
            type="button"
            class="inline-flex items-center gap-1 text-[11px] hover:text-destructive transition-colors"
            @click="clearCart"
          >
            <Trash2 class="h-3 w-3" />
            Esc
          </button>
        </div>

        <div
          v-if="cartItems.length === 0"
          class="flex-1 flex items-center justify-center rounded-sm border border-dashed border-border p-4 text-xs text-muted-foreground"
        >
          {{ t("marketing.posPreview.emptyCart") }}
        </div>

        <div v-else class="flex-1 space-y-2">
          <div
            v-for="item in cartItems"
            :key="item.id"
            class="flex items-center justify-between gap-2 rounded-sm bg-muted/40 px-2.5 py-2"
          >
            <div class="min-w-0">
              <p class="truncate text-xs font-medium text-foreground">
                {{ item.name }}
              </p>
              <p class="font-mono text-[11px] tabular-nums text-muted-foreground">
                {{ formatIDR(item.lineTotal) }}
              </p>
            </div>
            <div class="inline-flex items-center gap-1 shrink-0">
              <button
                type="button"
                :aria-label="t('marketing.posPreview.decreaseAria')"
                class="inline-flex h-6 w-6 items-center justify-center rounded-sm bg-background border border-border hover:bg-muted"
                @click="decItem(item.id)"
              >
                <Minus class="h-3 w-3" />
              </button>
              <span class="w-5 text-center font-mono text-xs tabular-nums">{{ item.qty }}</span>
              <button
                type="button"
                :aria-label="t('marketing.posPreview.increaseAria')"
                class="inline-flex h-6 w-6 items-center justify-center rounded-sm bg-background border border-border hover:bg-muted"
                @click="addItem(item.id)"
              >
                <Plus class="h-3 w-3" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Column 3: Tender -->
      <div
        :class="[
          'md:col-span-3 p-4 flex flex-col justify-between gap-3 bg-muted/20',
          mobileTab !== 'tender' && 'hidden md:flex',
        ]"
      >
        <div class="space-y-3">
          <div>
            <p class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
              {{ t("marketing.posPreview.totalLabel") }}
            </p>
            <p class="mt-0.5 font-mono text-xl font-bold tabular-nums text-foreground">
              {{ formatIDR(total) }}
            </p>
          </div>
          <div class="grid grid-cols-3 gap-1.5">
            <button
              type="button"
              class="rounded-sm border border-border bg-background py-1.5 text-[11px] font-medium hover:bg-muted"
              @click="tendered = total"
            >
              {{ t("marketing.posPreview.exactBtn") }}
            </button>
            <button
              type="button"
              class="rounded-sm border border-border bg-background py-1.5 font-mono text-[11px] hover:bg-muted"
              @click="tendered = 50000"
            >
              {{ t("marketing.posPreview.btn50k") }}
            </button>
            <button
              type="button"
              class="rounded-sm border border-border bg-background py-1.5 font-mono text-[11px] hover:bg-muted"
              @click="tendered = 100000"
            >
              {{ t("marketing.posPreview.btn100k") }}
            </button>
          </div>
          <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span>{{ t("marketing.posPreview.changeLabel") }}</span>
            <span class="font-mono tabular-nums font-medium text-foreground">
              {{ formatIDR(change) }}
            </span>
          </div>
        </div>

        <button
          type="button"
          :disabled="total === 0"
          class="w-full rounded-sm bg-primary px-3 py-2.5 text-xs font-semibold text-primary-foreground hover:bg-primary/90 disabled:opacity-50 transition-colors"
          @click="simulatePay"
        >
          {{ t("marketing.posPreview.payBtn") }}
        </button>
      </div>

      <!-- Mini Thermal Receipt Overlay -->
      <div
        v-if="showReceipt"
        class="absolute inset-0 z-10 flex items-center justify-center bg-background/80 backdrop-blur-xs p-4"
      >
        <div
          class="w-full max-w-xs rounded-sm border border-border bg-card p-4 shadow-xl space-y-3"
        >
          <div class="flex items-center justify-between border-b border-dashed border-border pb-2">
            <span class="inline-flex items-center gap-1.5 text-xs font-semibold text-foreground">
              <Printer class="h-3.5 w-3.5 text-primary" />
              {{ t("marketing.posPreview.receiptHeader") }}
            </span>
            <button
              type="button"
              :aria-label="t('marketing.posPreview.closeReceiptAria')"
              class="inline-flex h-6 w-6 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted"
              @click="showReceipt = false"
            >
              <X class="h-3.5 w-3.5" />
            </button>
          </div>

          <div class="receipt-mono space-y-1 text-[11px] text-foreground">
            <p class="font-bold text-center">TUNAIQUE DEMO STORE</p>
            <p class="text-center text-muted-foreground">{{ invoiceNo }}</p>
            <p class="border-t border-dashed border-border pt-2" />
            <div v-for="item in cartItems" :key="item.id" class="flex justify-between gap-2">
              <span class="truncate">{{ item.name }} x{{ item.qty }}</span>
              <span class="tabular-nums">{{ item.lineTotal.toLocaleString("id-ID") }}</span>
            </div>
            <p class="border-t border-dashed border-border pt-2" />
            <div class="flex justify-between font-bold">
              <span>{{ t("marketing.posPreview.receiptTotal") }}</span>
              <span class="tabular-nums">{{ formatIDR(total) }}</span>
            </div>
            <div class="flex justify-between text-muted-foreground">
              <span>{{ t("marketing.posPreview.receiptPaid") }}</span>
              <span class="tabular-nums">{{ formatIDR(tendered) }}</span>
            </div>
            <div class="flex justify-between text-muted-foreground">
              <span>{{ t("marketing.posPreview.receiptChange") }}</span>
              <span class="tabular-nums">{{ formatIDR(change) }}</span>
            </div>
          </div>

          <div class="flex items-center justify-between pt-1">
            <StatusBadge
              :status="mode === 'online' ? 'synced' : 'local'"
              :label="
                mode === 'online'
                  ? t('marketing.posPreview.statusSynced')
                  : t('marketing.posPreview.statusLocal')
              "
            />
            <button
              type="button"
              class="text-xs font-medium text-primary hover:underline"
              @click="showReceipt = false"
            >
              {{ t("marketing.posPreview.closeBtn") }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom StatusStrip -->
    <div
      :class="[
        'flex flex-wrap items-center justify-between gap-2 px-4 py-2 text-xs font-medium transition-colors',
        mode === 'online' ? 'bg-emerald-700 text-white' : 'bg-foreground text-background',
      ]"
    >
      <span class="inline-flex items-center gap-2">
        <StatusBadge
          :status="mode === 'online' ? 'synced' : 'local'"
          :class="mode === 'online' ? 'bg-white/20 text-white' : 'bg-background/20 text-background'"
        />
        <span>
          <template v-if="mode === 'online'">
            {{
              justSyncedCount > 0
                ? t("marketing.posPreview.footerJustSynced", { count: justSyncedCount })
                : t("marketing.posPreview.footerOnline")
            }}
          </template>
          <template v-else>
            {{
              offlineQueueCount > 0
                ? t("marketing.posPreview.footerOfflineQueued", { count: offlineQueueCount })
                : t("marketing.posPreview.footerOffline", { invoice: invoiceNo })
            }}
          </template>
        </span>
      </span>
      <span class="font-mono text-[11px] opacity-90">{{
        t("marketing.posPreview.sqliteBadge")
      }}</span>
    </div>
  </div>
</template>
