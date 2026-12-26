<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Banknote, Minus, Plus, Printer, QrCode, Search, ShoppingCart, Trash2 } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { computeMoneyPreview, formatIDR, formatNumber } from "@/lib/utils";
import type { CategoryDTO, Envelope, ProductDTO, SettingsView, TransactionDTO } from "@/lib/types";

interface CartItem {
  product: ProductDTO;
  qty: number;
}

const auth = useAuthStore();
const toast = useToastStore();

const products = ref<ProductDTO[]>([]);
const categories = ref<CategoryDTO[]>([]);
const settings = ref<SettingsView | null>(null);
const loading = ref(false);
const search = ref("");
const selectedCategoryId = ref<string>("all");

const cart = ref<CartItem[]>([]);
const discountType = ref<"" | "percent" | "fixed">("");
const discountValue = ref<string>("0");
const paymentMethod = ref<"cash" | "qris">("cash");
const paidAmountInput = ref<string>("");
const note = ref("");
const submitting = ref(false);
const checkoutError = ref("");

// Receipt modal
const receiptOpen = ref(false);
const lastTxn = ref<TransactionDTO | null>(null);
const receiptHtml = ref("");

const filteredProducts = computed(() => {
  const q = search.value.trim().toLowerCase();
  return products.value.filter((p) => {
    const matchCat =
      selectedCategoryId.value === "all" || p.categoryId === selectedCategoryId.value;
    const matchQ =
      !q ||
      p.name.toLowerCase().includes(q) ||
      (p.code ?? "").toLowerCase().includes(q) ||
      (p.barcode ?? "").toLowerCase().includes(q);
    return matchCat && matchQ;
  });
});

const subtotal = computed(() =>
  cart.value.reduce((acc, item) => acc + item.product.sellPrice * item.qty, 0),
);

const preview = computed(() =>
  computeMoneyPreview(subtotal.value, {
    discountType: discountType.value,
    discountValue: Number(discountValue.value || 0),
    taxRate: settings.value?.tax.taxRate ?? "0",
    priceRounding: settings.value?.tax.priceRounding ?? 0,
  }),
);

const paidAmount = computed(() => {
  if (paymentMethod.value === "qris") return preview.value.total;
  const parsed = Number(paidAmountInput.value);
  return Number.isFinite(parsed) && parsed > 0 ? Math.round(parsed) : 0;
});

const changeAmount = computed(() => Math.max(0, paidAmount.value - preview.value.total));
const canCheckout = computed(() => {
  if (cart.value.length === 0 || submitting.value) return false;
  if (paymentMethod.value === "cash") return paidAmount.value >= preview.value.total;
  return true;
});

async function loadData() {
  loading.value = true;
  try {
    const [prodRes, catRes, setRes] = await Promise.all([
      auth.api<Envelope<ProductDTO>>("/products?perPage=200"),
      auth.api<Envelope<CategoryDTO>>("/categories").catch(() => ({ data: [] })),
      auth.api<SettingsView>("/settings").catch(() => null),
    ]);
    products.value = prodRes.data ?? [];
    categories.value = catRes.data ?? [];
    settings.value = setRes;
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal memuat data kasir.");
  } finally {
    loading.value = false;
  }
}

function addToCart(product: ProductDTO) {
  if (product.stock <= 0) {
    toast.error(`Stok ${product.name} habis.`);
    return;
  }
  const existing = cart.value.find((i) => i.product.id === product.id);
  if (existing) {
    if (existing.qty >= product.stock) {
      toast.error(`Maksimal stok tersedia: ${product.stock}.`);
      return;
    }
    existing.qty += 1;
  } else {
    cart.value.push({ product, qty: 1 });
  }
}

function updateQty(productId: string, delta: number) {
  const item = cart.value.find((i) => i.product.id === productId);
  if (!item) return;
  const next = item.qty + delta;
  if (next <= 0) {
    cart.value = cart.value.filter((i) => i.product.id !== productId);
    return;
  }
  if (next > item.product.stock) {
    toast.error(`Maksimal stok tersedia: ${item.product.stock}.`);
    return;
  }
  item.qty = next;
}

function removeItem(productId: string) {
  cart.value = cart.value.filter((i) => i.product.id !== productId);
}

function clearCart() {
  cart.value = [];
  discountType.value = "";
  discountValue.value = "0";
  paidAmountInput.value = "";
  note.value = "";
  checkoutError.value = "";
}

async function onSearchEnter() {
  const code = search.value.trim();
  if (!code) return;
  const exact = products.value.find((p) => p.barcode === code || p.code === code);
  if (exact) {
    addToCart(exact);
    search.value = "";
    return;
  }
  try {
    const found = await auth.api<ProductDTO>(
      `/products/lookup?barcode=${encodeURIComponent(code)}`,
    );
    if (found?.id) {
      addToCart(found);
      search.value = "";
    }
  } catch {
    if (filteredProducts.value.length === 1) {
      addToCart(filteredProducts.value[0]);
      search.value = "";
    }
  }
}

function setQuickCash(amount: number) {
  paymentMethod.value = "cash";
  paidAmountInput.value = String(amount);
}

async function submitCheckout() {
  if (!canCheckout.value) return;
  submitting.value = true;
  checkoutError.value = "";
  try {
    const txn = await auth.api<TransactionDTO>("/transactions/checkout", {
      method: "POST",
      body: {
        items: cart.value.map((i) => ({ productId: i.product.id, qty: i.qty })),
        discountType: discountType.value,
        discountValue: discountType.value ? Math.round(Number(discountValue.value || 0)) : 0,
        paymentMethod: paymentMethod.value,
        paidAmount: paidAmount.value,
        note: note.value.trim() || undefined,
      },
    });
    lastTxn.value = txn;
    receiptHtml.value = await auth
      .api<string>(`/transactions/${txn.id}/receipt?format=html`)
      .catch(() => "");
    receiptOpen.value = true;
    clearCart();
    toast.success(`Transaksi ${txn.invoiceNo} berhasil.`);
    await loadData();
  } catch (err) {
    checkoutError.value = err instanceof ApiError ? err.message : "Gagal memproses transaksi.";
  } finally {
    submitting.value = false;
  }
}

function printReceipt() {
  if (!receiptHtml.value || typeof window === "undefined") return;
  const win = window.open("", "_blank", "width=380,height=640");
  if (!win) {
    toast.error("Izinkan pop-up browser untuk mencetak struk.");
    return;
  }
  win.document.write(receiptHtml.value);
  win.document.close();
  win.focus();
  win.print();
}

watch(() => auth.activeStoreId, loadData, { immediate: true });
</script>

<template>
  <div class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_380px]">
    <!-- Left: Product Browser -->
    <div class="space-y-4 min-w-0">
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-foreground">Kasir / POS</h1>
          <p class="text-sm text-muted-foreground">
            Ketuk produk atau scan barcode lalu tekan Enter untuk memasukkan ke keranjang.
          </p>
        </div>
      </div>

      <div class="relative">
        <Search
          class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          v-model="search"
          placeholder="Cari nama, kode SKU, atau scan barcode lalu Enter..."
          class="pl-9"
          @keydown.enter.prevent="onSearchEnter"
        />
      </div>

      <!-- Category chips -->
      <div class="flex gap-2 overflow-x-auto pb-1">
        <button
          type="button"
          :class="[
            'shrink-0 rounded-full px-3.5 py-1.5 text-xs font-medium border transition-colors',
            selectedCategoryId === 'all'
              ? 'border-primary bg-primary text-primary-foreground'
              : 'border-border bg-card text-muted-foreground hover:text-foreground',
          ]"
          @click="selectedCategoryId = 'all'"
        >
          Semua
        </button>
        <button
          v-for="cat in categories"
          :key="cat.id"
          type="button"
          :class="[
            'shrink-0 rounded-full px-3.5 py-1.5 text-xs font-medium border transition-colors',
            selectedCategoryId === cat.id
              ? 'border-primary bg-primary text-primary-foreground'
              : 'border-border bg-card text-muted-foreground hover:text-foreground',
          ]"
          @click="selectedCategoryId = cat.id"
        >
          {{ cat.name }}
        </button>
      </div>

      <!-- Product Grid -->
      <div
        v-if="loading"
        class="rounded-lg border border-border bg-card p-10 text-center text-sm text-muted-foreground"
      >
        Memuat katalog produk...
      </div>
      <div
        v-else-if="filteredProducts.length === 0"
        class="rounded-lg border border-border bg-card p-10 text-center text-sm text-muted-foreground"
      >
        Produk tidak ditemukan.
      </div>
      <div v-else class="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
        <button
          v-for="p in filteredProducts"
          :key="p.id"
          type="button"
          :disabled="p.stock <= 0"
          class="group flex flex-col justify-between rounded-lg border border-border bg-card p-3.5 text-left transition-all hover:border-primary/60 hover:shadow-xs disabled:opacity-50 disabled:cursor-not-allowed"
          @click="addToCart(p)"
        >
          <div class="space-y-2">
            <div class="flex items-start justify-between gap-2">
              <div
                v-if="p.imageUrl"
                class="h-10 w-10 overflow-hidden rounded-sm border border-border shrink-0"
              >
                <img :src="p.imageUrl" :alt="p.name" class="h-full w-full object-cover" />
              </div>
              <span class="text-[11px] font-mono text-muted-foreground truncate">
                {{ p.code || "SKU" }}
              </span>
            </div>
            <p class="text-sm font-semibold text-foreground leading-snug line-clamp-2">
              {{ p.name }}
            </p>
          </div>
          <div class="mt-3 pt-2 border-t border-border/60 flex items-end justify-between gap-2">
            <span class="text-sm font-bold font-mono text-primary">{{
              formatIDR(p.sellPrice)
            }}</span>
            <span
              :class="[
                'text-[11px] font-mono',
                p.stock <= (p.minStock ?? 0)
                  ? 'text-amber-600 font-semibold'
                  : 'text-muted-foreground',
              ]"
            >
              Stok {{ formatNumber(p.stock) }}
            </span>
          </div>
        </button>
      </div>
    </div>

    <!-- Right: Cart & Payment -->
    <aside
      class="rounded-xl border border-border bg-card p-4 shadow-2xs flex flex-col gap-4 h-fit lg:sticky lg:top-20"
    >
      <div class="flex items-center justify-between border-b border-border pb-3">
        <div class="flex items-center gap-2">
          <ShoppingCart class="h-4 w-4 text-primary" />
          <h2 class="font-semibold text-foreground">
            Keranjang ({{ cart.reduce((a, b) => a + b.qty, 0) }})
          </h2>
        </div>
        <button
          v-if="cart.length > 0"
          type="button"
          class="text-xs text-muted-foreground hover:text-destructive"
          @click="clearCart"
        >
          Kosongkan
        </button>
      </div>

      <div v-if="cart.length === 0" class="py-8 text-center text-sm text-muted-foreground">
        Belum ada item dipilih.
      </div>
      <ul v-else class="divide-y divide-border max-h-64 overflow-y-auto pr-1">
        <li
          v-for="item in cart"
          :key="item.product.id"
          class="py-2.5 flex items-center justify-between gap-2"
        >
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-medium text-foreground">{{ item.product.name }}</p>
            <p class="text-xs font-mono text-muted-foreground">
              {{ formatIDR(item.product.sellPrice) }}
            </p>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-sm border border-border hover:bg-muted"
              @click="updateQty(item.product.id, -1)"
            >
              <Minus class="h-3.5 w-3.5" />
            </button>
            <span class="w-7 text-center text-xs font-mono font-semibold">{{ item.qty }}</span>
            <button
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-sm border border-border hover:bg-muted"
              @click="updateQty(item.product.id, 1)"
            >
              <Plus class="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-sm text-muted-foreground hover:text-destructive"
              @click="removeItem(item.product.id)"
            >
              <Trash2 class="h-3.5 w-3.5" />
            </button>
          </div>
        </li>
      </ul>

      <!-- Discount & Note -->
      <div class="grid grid-cols-2 gap-2 border-t border-border pt-3">
        <select
          v-model="discountType"
          aria-label="Tipe diskon"
          class="h-9 rounded-sm border border-border bg-background px-2 text-xs text-foreground"
        >
          <option value="">Tanpa Diskon</option>
          <option value="percent">Diskon (%)</option>
          <option value="fixed">Diskon (Rp)</option>
        </select>
        <Input
          v-model="discountValue"
          type="number"
          min="0"
          :disabled="!discountType"
          placeholder="Nilai"
          class="h-9 text-xs font-mono"
        />
      </div>
      <Input v-model="note" placeholder="Catatan pesanan (opsional)" class="h-9 text-xs" />

      <!-- Totals -->
      <div class="space-y-1.5 border-t border-border pt-3 text-xs">
        <div class="flex justify-between text-muted-foreground">
          <span>Subtotal</span>
          <span class="font-mono">{{ formatIDR(preview.subtotal) }}</span>
        </div>
        <div v-if="preview.discountAmount > 0" class="flex justify-between text-emerald-700">
          <span>Diskon</span>
          <span class="font-mono">-{{ formatIDR(preview.discountAmount) }}</span>
        </div>
        <div v-if="preview.taxAmount > 0" class="flex justify-between text-muted-foreground">
          <span>Pajak ({{ settings?.tax.taxRate ?? "0" }})</span>
          <span class="font-mono">{{ formatIDR(preview.taxAmount) }}</span>
        </div>
        <div v-if="preview.roundingDiscount > 0" class="flex justify-between text-emerald-700">
          <span>Diskon Pembulatan</span>
          <span class="font-mono">-{{ formatIDR(preview.roundingDiscount) }}</span>
        </div>
        <div
          class="flex justify-between text-base font-bold text-foreground pt-2 border-t border-border"
        >
          <span>Total</span>
          <span class="font-mono">{{ formatIDR(preview.total) }}</span>
        </div>
      </div>

      <!-- Payment Method -->
      <div class="space-y-2.5 border-t border-border pt-3">
        <div class="grid grid-cols-2 gap-2">
          <button
            type="button"
            :class="[
              'flex items-center justify-center gap-1.5 rounded-sm border py-2 text-xs font-semibold transition-colors',
              paymentMethod === 'cash'
                ? 'border-primary bg-primary-soft text-primary'
                : 'border-border text-muted-foreground hover:text-foreground',
            ]"
            @click="paymentMethod = 'cash'"
          >
            <Banknote class="h-4 w-4" /> Tunai
          </button>
          <button
            type="button"
            :class="[
              'flex items-center justify-center gap-1.5 rounded-sm border py-2 text-xs font-semibold transition-colors',
              paymentMethod === 'qris'
                ? 'border-primary bg-primary-soft text-primary'
                : 'border-border text-muted-foreground hover:text-foreground',
            ]"
            @click="paymentMethod = 'qris'"
          >
            <QrCode class="h-4 w-4" /> QRIS
          </button>
        </div>

        <div v-if="paymentMethod === 'cash'" class="space-y-2">
          <Input
            v-model="paidAmountInput"
            type="number"
            min="0"
            placeholder="Nominal uang diterima (Rp)"
            class="font-mono"
          />
          <div class="grid grid-cols-3 gap-1.5">
            <button
              type="button"
              class="rounded-sm border border-border bg-muted/40 py-1 text-[11px] font-medium hover:bg-muted"
              @click="setQuickCash(preview.total)"
            >
              Uang Pas
            </button>
            <button
              type="button"
              class="rounded-sm border border-border bg-muted/40 py-1 text-[11px] font-medium hover:bg-muted"
              @click="setQuickCash(50000)"
            >
              Rp 50rb
            </button>
            <button
              type="button"
              class="rounded-sm border border-border bg-muted/40 py-1 text-[11px] font-medium hover:bg-muted"
              @click="setQuickCash(100000)"
            >
              Rp 100rb
            </button>
          </div>
          <div class="flex justify-between text-xs">
            <span class="text-muted-foreground">Kembalian</span>
            <span class="font-mono font-semibold text-foreground">{{
              formatIDR(changeAmount)
            }}</span>
          </div>
        </div>
      </div>

      <div
        v-if="checkoutError"
        role="alert"
        class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
      >
        {{ checkoutError }}
      </div>

      <Button size="lg" class="w-full" :disabled="!canCheckout" @click="submitCheckout">
        {{ submitting ? "Memproses..." : "Bayar & Cetak Struk" }}
      </Button>
    </aside>

    <!-- Post-Checkout Receipt Dialog -->
    <Dialog
      :open="receiptOpen"
      title="Transaksi Berhasil"
      :description="lastTxn ? `Invoice ${lastTxn.invoiceNo}` : undefined"
      @update:open="receiptOpen = $event"
    >
      <div v-if="lastTxn" class="space-y-4">
        <div class="flex items-center justify-between rounded-sm bg-muted/40 px-4 py-3 text-sm">
          <div>
            <p class="text-xs text-muted-foreground">Total Dibayar</p>
            <p class="text-lg font-bold font-mono text-foreground">
              {{ formatIDR(lastTxn.total) }}
            </p>
          </div>
          <StatusBadge :status="lastTxn.status" />
        </div>

        <iframe
          v-if="receiptHtml"
          title="Pratinjau Struk"
          :srcdoc="receiptHtml"
          class="h-72 w-full rounded-sm border border-border bg-white"
        />

        <div class="flex justify-end gap-2">
          <Button v-if="receiptHtml" variant="outline" class="gap-1.5" @click="printReceipt">
            <Printer class="h-4 w-4" />
            Cetak Struk
          </Button>
          <Button @click="receiptOpen = false">Transaksi Baru</Button>
        </div>
      </div>
    </Dialog>
  </div>
</template>
