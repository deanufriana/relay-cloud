<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute } from "vue-router";
import { CheckCircle2, Loader2, Minus, Plus, Search, ShoppingBag, X } from "@lucide/vue";
import { ApiError, rawRequest } from "@/lib/api";

interface MenuCategory {
  id: string;
  name: string;
}

interface MenuProduct {
  id: string;
  categoryId: string | null;
  code: string;
  name: string;
  sellPrice: number;
  imageUrl: string;
  description: string;
  stock: number;
}

interface PublicMenu {
  storeName: string;
  storeLogo: string;
  currency: string;
  tableLabel: string;
  categories: MenuCategory[];
  products: MenuProduct[];
}

interface SubmittedOrder {
  id: string;
  orderNo: string;
  status: string;
  tableLabel: string;
  customerName: string;
  note: string;
  subtotal: number;
  items: { id: string; productName: string; price: number; qty: number; note: string }[];
}

interface CartItem {
  product: MenuProduct;
  qty: number;
  note: string;
}

const route = useRoute();
const token = computed(() => String(route.params.token ?? ""));
const storeSlug = computed(() => String(route.params.slug ?? ""));
const isBrowseOnly = computed(() => !token.value && Boolean(storeSlug.value));

const loading = ref(true);
const error = ref("");
const menu = ref<PublicMenu | null>(null);
const selectedCategory = ref<string>("all");
const searchQuery = ref("");

const cart = ref<CartItem[]>([]);
const cartOpen = ref(false);
const customerName = ref("");
const orderNote = ref("");
const submitting = ref(false);
const submitError = ref("");
const submitted = ref<SubmittedOrder | null>(null);

let pollTimer: number | null = null;

function formatPrice(amount: number): string {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: menu.value?.currency || "IDR",
    maximumFractionDigits: 0,
  }).format(amount);
}

const filteredProducts = computed(() => {
  if (!menu.value) return [];
  const q = searchQuery.value.trim().toLowerCase();
  return menu.value.products.filter((p) => {
    const matchesCat = selectedCategory.value === "all" || p.categoryId === selectedCategory.value;
    const matchesSearch =
      !q || p.name.toLowerCase().includes(q) || p.description.toLowerCase().includes(q);
    return matchesCat && matchesSearch;
  });
});

const cartCount = computed(() => cart.value.reduce((sum, item) => sum + item.qty, 0));
const cartSubtotal = computed(() =>
  cart.value.reduce((sum, item) => sum + item.product.sellPrice * item.qty, 0),
);

function qtyOf(productId: string): number {
  return cart.value.find((item) => item.product.id === productId)?.qty ?? 0;
}

function addItem(product: MenuProduct) {
  const existing = cart.value.find((item) => item.product.id === product.id);
  if (existing) {
    existing.qty += 1;
  } else {
    cart.value.push({ product, qty: 1, note: "" });
  }
}

function decrementItem(productId: string) {
  const idx = cart.value.findIndex((item) => item.product.id === productId);
  if (idx === -1) return;
  const item = cart.value[idx];
  if (!item) return;
  if (item.qty <= 1) {
    cart.value.splice(idx, 1);
  } else {
    item.qty -= 1;
  }
}

const statusLabel = computed(() => {
  const s = submitted.value?.status;
  if (s === "pending") return "Menunggu konfirmasi kasir";
  if (s === "confirmed") return "Pesanan dikonfirmasi & diproses";
  if (s === "ready") return "Pesanan siap disajikan";
  if (s === "paid") return "Selesai & sudah dibayar";
  if (s === "cancelled") return "Pesanan dibatalkan";
  return s ?? "";
});

async function loadMenu() {
  loading.value = true;
  error.value = "";
  try {
    const endpoint = isBrowseOnly.value
      ? `/public/stores/by-slug/${encodeURIComponent(storeSlug.value)}/menu`
      : `/public/tables/${encodeURIComponent(token.value)}/menu`;
    menu.value = await rawRequest<PublicMenu>(endpoint, { skipAuth: true });
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) {
      error.value = "QR meja tidak ditemukan atau sedang tidak aktif.";
    } else if (err instanceof ApiError) {
      error.value = err.message || "Menu tidak tersedia saat ini.";
    } else {
      error.value = "Tidak dapat terhubung ke server. Coba lagi.";
    }
  } finally {
    loading.value = false;
  }
}

async function pollOrderStatus() {
  if (!submitted.value) return;
  if (submitted.value.status === "paid" || submitted.value.status === "cancelled") {
    stopPolling();
    return;
  }
  try {
    submitted.value = await rawRequest<SubmittedOrder>(`/public/orders/${submitted.value.id}`, {
      skipAuth: true,
    });
  } catch {
    // Ignore transient polling failures on mobile networks.
  }
}

function startPolling() {
  stopPolling();
  pollTimer = window.setInterval(pollOrderStatus, 7000);
}

function stopPolling() {
  if (pollTimer !== null) {
    window.clearInterval(pollTimer);
    pollTimer = null;
  }
}

async function submitOrder() {
  if (cart.value.length === 0 || submitting.value) return;
  submitting.value = true;
  submitError.value = "";
  try {
    submitted.value = await rawRequest<SubmittedOrder>(
      `/public/tables/${encodeURIComponent(token.value)}/orders`,
      {
        method: "POST",
        skipAuth: true,
        body: {
          customerName: customerName.value.trim(),
          note: orderNote.value.trim(),
          items: cart.value.map((item) => ({
            productId: item.product.id,
            qty: item.qty,
            note: item.note.trim(),
          })),
        },
      },
    );
    cart.value = [];
    cartOpen.value = false;
    orderNote.value = "";
    startPolling();
  } catch (err) {
    submitError.value =
      err instanceof ApiError ? err.message : "Koneksi bermasalah. Pesanan belum terkirim.";
  } finally {
    submitting.value = false;
  }
}

function orderAgain() {
  stopPolling();
  submitted.value = null;
}

onMounted(loadMenu);
onUnmounted(stopPolling);
</script>

<template>
  <div class="min-h-screen bg-zinc-50 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
    <!-- Loading -->
    <div v-if="loading" class="flex min-h-screen items-center justify-center p-6">
      <Loader2 class="h-6 w-6 animate-spin text-emerald-600" />
    </div>

    <!-- Error -->
    <div v-else-if="error" class="flex min-h-screen items-center justify-center p-6">
      <div
        class="w-full max-w-sm rounded-2xl border border-zinc-200 bg-white p-6 text-center shadow-sm dark:border-zinc-800 dark:bg-zinc-900"
      >
        <p class="text-base font-semibold">Menu Tidak Tersedia</p>
        <p class="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{{ error }}</p>
      </div>
    </div>

    <!-- Order Submitted Confirmation -->
    <div v-else-if="submitted" class="mx-auto flex min-h-screen max-w-md flex-col p-5">
      <div
        class="mt-6 rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm dark:border-zinc-800 dark:bg-zinc-900"
      >
        <div class="flex flex-col items-center text-center">
          <CheckCircle2 class="h-12 w-12 text-emerald-600" />
          <h1 class="mt-3 text-xl font-bold">Pesanan Terkirim!</h1>
          <p class="mt-1 text-sm text-zinc-600 dark:text-zinc-400">
            {{ submitted.tableLabel }} · {{ submitted.orderNo }}
          </p>
          <span
            class="mt-3 inline-flex rounded-full bg-emerald-50 px-3 py-1 text-xs font-medium text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300"
          >
            {{ statusLabel }}
          </span>
        </div>

        <div class="mt-6 space-y-2 border-t border-zinc-100 pt-4 dark:border-zinc-800">
          <div
            v-for="item in submitted.items"
            :key="item.id"
            class="flex items-start justify-between gap-3 text-sm"
          >
            <div>
              <p class="font-medium">{{ item.qty }}× {{ item.productName }}</p>
              <p v-if="item.note" class="text-xs text-zinc-500">{{ item.note }}</p>
            </div>
            <span class="shrink-0 tabular-nums">{{ formatPrice(item.price * item.qty) }}</span>
          </div>
        </div>

        <div
          class="mt-4 flex items-center justify-between border-t border-zinc-100 pt-4 font-semibold dark:border-zinc-800"
        >
          <span>Estimasi Total</span>
          <span class="tabular-nums">{{ formatPrice(submitted.subtotal) }}</span>
        </div>

        <p class="mt-3 text-center text-xs text-zinc-500">
          Pembayaran dilakukan di kasir setelah pesanan dikonfirmasi.
        </p>

        <button
          type="button"
          class="mt-6 w-full rounded-xl bg-zinc-900 px-4 py-3 text-sm font-semibold text-white dark:bg-zinc-100 dark:text-zinc-900"
          @click="orderAgain"
        >
          Pesan Lagi
        </button>
      </div>
    </div>

    <!-- Menu View -->
    <div v-else-if="menu" class="mx-auto min-h-screen max-w-md pb-28">
      <header
        class="sticky top-0 z-10 border-b border-zinc-200 bg-white/95 px-4 py-3 backdrop-blur dark:border-zinc-800 dark:bg-zinc-900/95"
      >
        <div class="flex items-center justify-between gap-3">
          <div class="min-w-0">
            <h1 class="truncate text-base font-bold">{{ menu.storeName }}</h1>
            <p class="text-xs font-medium text-emerald-700 dark:text-emerald-400">
              {{ menu.tableLabel }}
            </p>
          </div>
          <span
            class="shrink-0 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/60 dark:text-emerald-300"
          >
            Pesan dari Meja
          </span>
        </div>

        <div class="relative mt-3">
          <Search class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-zinc-400" />
          <input
            v-model="searchQuery"
            type="search"
            placeholder="Cari menu..."
            class="w-full rounded-xl border border-zinc-200 bg-zinc-50 py-2 pr-3 pl-9 text-sm outline-none focus:border-emerald-500 dark:border-zinc-700 dark:bg-zinc-800"
          />
        </div>

        <div class="mt-2.5 flex gap-2 overflow-x-auto pb-1">
          <button
            type="button"
            class="shrink-0 rounded-full px-3 py-1 text-xs font-medium transition"
            :class="
              selectedCategory === 'all'
                ? 'bg-emerald-600 text-white'
                : 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300'
            "
            @click="selectedCategory = 'all'"
          >
            Semua
          </button>
          <button
            v-for="cat in menu.categories"
            :key="cat.id"
            type="button"
            class="shrink-0 rounded-full px-3 py-1 text-xs font-medium transition"
            :class="
              selectedCategory === cat.id
                ? 'bg-emerald-600 text-white'
                : 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300'
            "
            @click="selectedCategory = cat.id"
          >
            {{ cat.name }}
          </button>
        </div>
      </header>

      <main class="space-y-2.5 p-4">
        <div
          v-if="filteredProducts.length === 0"
          class="rounded-2xl border border-dashed border-zinc-300 p-8 text-center text-sm text-zinc-500 dark:border-zinc-700"
        >
          Menu tidak ditemukan.
        </div>

        <div
          v-for="prod in filteredProducts"
          :key="prod.id"
          class="flex items-center justify-between gap-3 rounded-2xl border border-zinc-200 bg-white p-3 shadow-xs dark:border-zinc-800 dark:bg-zinc-900"
        >
          <div class="flex min-w-0 items-center gap-3">
            <img
              v-if="prod.imageUrl"
              :src="prod.imageUrl"
              :alt="prod.name"
              class="h-16 w-16 shrink-0 rounded-xl object-cover"
            />
            <div class="min-w-0">
              <p class="truncate text-sm font-semibold">{{ prod.name }}</p>
              <p v-if="prod.description" class="line-clamp-2 text-xs text-zinc-500">
                {{ prod.description }}
              </p>
              <p class="mt-1 text-sm font-bold text-emerald-700 tabular-nums dark:text-emerald-400">
                {{ formatPrice(prod.sellPrice) }}
              </p>
            </div>
          </div>

          <div class="shrink-0">
            <span v-if="isBrowseOnly" class="text-xs text-zinc-400">Lihat Menu</span>
            <button
              v-else-if="qtyOf(prod.id) === 0"
              type="button"
              class="inline-flex h-9 items-center gap-1 rounded-xl bg-emerald-600 px-3 text-xs font-semibold text-white hover:bg-emerald-700"
              @click="addItem(prod)"
            >
              <Plus class="h-3.5 w-3.5" />
              Tambah
            </button>
            <div v-else class="flex items-center gap-2">
              <button
                type="button"
                class="flex h-8 w-8 items-center justify-center rounded-lg border border-zinc-300 dark:border-zinc-700"
                @click="decrementItem(prod.id)"
              >
                <Minus class="h-3.5 w-3.5" />
              </button>
              <span class="w-5 text-center text-sm font-semibold tabular-nums">{{
                qtyOf(prod.id)
              }}</span>
              <button
                type="button"
                class="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-600 text-white"
                @click="addItem(prod)"
              >
                <Plus class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </div>
      </main>

      <footer class="px-4 pt-2 pb-6 text-center text-xs text-zinc-400">
        Powered by
        <a
          href="https://tunaique.app"
          target="_blank"
          rel="noopener noreferrer"
          class="font-semibold text-emerald-600 hover:underline dark:text-emerald-400"
        >
          Tunaique
        </a>
      </footer>

      <!-- Floating Cart Bar -->
      <div v-if="cartCount > 0 && !cartOpen" class="fixed inset-x-0 bottom-0 mx-auto max-w-md p-4">
        <button
          type="button"
          class="flex w-full items-center justify-between rounded-2xl bg-emerald-600 px-5 py-3.5 text-white shadow-lg hover:bg-emerald-700"
          @click="cartOpen = true"
        >
          <span class="flex items-center gap-2 text-sm font-semibold">
            <ShoppingBag class="h-4 w-4" />
            {{ cartCount }} item
          </span>
          <span class="text-sm font-bold tabular-nums">{{ formatPrice(cartSubtotal) }}</span>
        </button>
      </div>

      <!-- Cart Drawer -->
      <div
        v-if="cartOpen"
        class="fixed inset-0 z-20 flex items-end justify-center bg-black/50 p-0 sm:items-center sm:p-4"
      >
        <div
          class="max-h-[85vh] w-full max-w-md overflow-y-auto rounded-t-3xl bg-white p-5 sm:rounded-3xl dark:bg-zinc-900"
        >
          <div class="flex items-center justify-between">
            <h2 class="text-base font-bold">Ringkasan Pesanan · {{ menu.tableLabel }}</h2>
            <button
              type="button"
              class="rounded-lg p-1.5 hover:bg-zinc-100 dark:hover:bg-zinc-800"
              @click="cartOpen = false"
            >
              <X class="h-5 w-5" />
            </button>
          </div>

          <div class="mt-4 space-y-3">
            <div
              v-for="item in cart"
              :key="item.product.id"
              class="rounded-xl border border-zinc-200 p-3 dark:border-zinc-800"
            >
              <div class="flex items-center justify-between gap-2">
                <div>
                  <p class="text-sm font-semibold">{{ item.product.name }}</p>
                  <p class="text-xs text-zinc-500 tabular-nums">
                    {{ formatPrice(item.product.sellPrice) }}
                  </p>
                </div>
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    class="flex h-7 w-7 items-center justify-center rounded-lg border border-zinc-300 dark:border-zinc-700"
                    @click="decrementItem(item.product.id)"
                  >
                    <Minus class="h-3.5 w-3.5" />
                  </button>
                  <span class="w-5 text-center text-sm font-semibold tabular-nums">{{
                    item.qty
                  }}</span>
                  <button
                    type="button"
                    class="flex h-7 w-7 items-center justify-center rounded-lg bg-emerald-600 text-white"
                    @click="addItem(item.product)"
                  >
                    <Plus class="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
              <input
                v-model="item.note"
                type="text"
                placeholder="Catatan item (opsional, mis. less sugar)"
                class="mt-2 w-full rounded-lg border border-zinc-200 px-2.5 py-1.5 text-xs outline-none focus:border-emerald-500 dark:border-zinc-700 dark:bg-zinc-800"
              />
            </div>
          </div>

          <div class="mt-4 space-y-2.5">
            <input
              v-model="customerName"
              type="text"
              placeholder="Nama Anda (opsional)"
              class="w-full rounded-xl border border-zinc-200 px-3 py-2 text-sm outline-none focus:border-emerald-500 dark:border-zinc-700 dark:bg-zinc-800"
            />
            <textarea
              v-model="orderNote"
              rows="2"
              placeholder="Catatan pesanan (opsional)"
              class="w-full rounded-xl border border-zinc-200 px-3 py-2 text-sm outline-none focus:border-emerald-500 dark:border-zinc-700 dark:bg-zinc-800"
            />
          </div>

          <div
            v-if="submitError"
            class="mt-3 rounded-xl bg-red-50 px-3 py-2 text-xs text-red-700 dark:bg-red-950/50 dark:text-red-300"
          >
            {{ submitError }}
          </div>

          <div
            class="mt-4 flex items-center justify-between border-t border-zinc-100 pt-3 text-sm font-bold dark:border-zinc-800"
          >
            <span>Estimasi Subtotal</span>
            <span class="tabular-nums">{{ formatPrice(cartSubtotal) }}</span>
          </div>

          <button
            type="button"
            :disabled="submitting"
            class="mt-4 flex w-full items-center justify-center gap-2 rounded-xl bg-emerald-600 px-4 py-3 text-sm font-semibold text-white hover:bg-emerald-700 disabled:opacity-60"
            @click="submitOrder"
          >
            <Loader2 v-if="submitting" class="h-4 w-4 animate-spin" />
            <span>{{ submitting ? "Mengirim..." : "Kirim Pesanan" }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
