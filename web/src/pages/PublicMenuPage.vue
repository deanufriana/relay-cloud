<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import {
  AlertCircle,
  CheckCircle2,
  Loader2,
  Minus,
  Plus,
  Search,
  ShoppingBag,
  UtensilsCrossed,
} from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import Dialog from "@/components/ui/Dialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import { Skeleton } from "@/components/ui/skeleton";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { brand } from "@/config/brand";
import { ApiError, rawRequest, resolveMediaUrl } from "@/lib/api";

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
  items: {
    id: string;
    productName: string;
    price: number;
    qty: number;
    note: string;
  }[];
}

interface CartItem {
  product: MenuProduct;
  qty: number;
  note: string;
}

const route = useRoute();
const { t } = useI18n();

const token = computed(() => String(route.params.token ?? ""));
const storeSlug = computed(() => String(route.params.slug ?? ""));
const isBrowseOnly = computed(() => !token.value && Boolean(storeSlug.value));

const loading = ref(true);
const error = ref("");
const menu = ref<PublicMenu | null>(null);
const selectedCategory = ref<string>("all");
const searchQuery = ref("");

const failedImageIds = ref<Set<string>>(new Set());
const storeLogoFailed = ref(false);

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

function getInitials(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) return "?";
  return trimmed
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("");
}

function markImageFailed(id: string) {
  if (failedImageIds.value.has(id)) return;
  const next = new Set(failedImageIds.value);
  next.add(id);
  failedImageIds.value = next;
}

function selectCategory(value: unknown) {
  if (typeof value === "string" && value) {
    selectedCategory.value = value;
  }
}

function resetFilters() {
  searchQuery.value = "";
  selectedCategory.value = "all";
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

const hasActiveFilter = computed(
  () => Boolean(searchQuery.value.trim()) || selectedCategory.value !== "all",
);

const cartCount = computed(() => cart.value.reduce((sum, item) => sum + item.qty, 0));
const cartSubtotal = computed(() =>
  cart.value.reduce((sum, item) => sum + item.product.sellPrice * item.qty, 0),
);

const cartDialogTitle = computed(() => {
  const base = t("publicMenu.cart.title");
  return menu.value?.tableLabel ? `${base} · ${menu.value.tableLabel}` : base;
});

function qtyOf(productId: string): number {
  return cart.value.find((item) => item.product.id === productId)?.qty ?? 0;
}

function addItem(product: MenuProduct) {
  if (product.stock <= 0) return;
  const existing = cart.value.find((item) => item.product.id === product.id);
  if (existing) {
    if (existing.qty >= product.stock) return;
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
    if (cart.value.length === 0) {
      cartOpen.value = false;
    }
  } else {
    item.qty -= 1;
  }
}

const statusLabel = computed(() => {
  const s = submitted.value?.status;
  if (s === "pending") return t("publicMenu.submitted.status.pending");
  if (s === "confirmed") return t("publicMenu.submitted.status.confirmed");
  if (s === "ready") return t("publicMenu.submitted.status.ready");
  if (s === "paid") return t("publicMenu.submitted.status.paid");
  if (s === "cancelled") return t("publicMenu.submitted.status.cancelled");
  return s ?? "";
});

const statusBadgeVariant = computed(() => {
  const s = submitted.value?.status;
  if (s === "pending") return "secondary" as const;
  if (s === "confirmed") return "primary" as const;
  if (s === "ready") return "success" as const;
  if (s === "paid") return "default" as const;
  return "outline" as const;
});

const isCancelledStatus = computed(() => submitted.value?.status === "cancelled");

async function loadMenu() {
  stopPolling();
  cart.value = [];
  cartOpen.value = false;
  submitted.value = null;
  submitError.value = "";
  loading.value = true;
  error.value = "";
  failedImageIds.value = new Set();
  storeLogoFailed.value = false;
  try {
    const endpoint = isBrowseOnly.value
      ? `/public/stores/by-slug/${encodeURIComponent(storeSlug.value)}/menu`
      : `/public/tables/${encodeURIComponent(token.value)}/menu`;
    menu.value = await rawRequest<PublicMenu>(endpoint, { skipAuth: true });
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) {
      error.value = isBrowseOnly.value
        ? t("publicMenu.errors.storeNotFound")
        : t("publicMenu.errors.tableNotFound");
    } else if (err instanceof ApiError) {
      error.value = err.message || t("publicMenu.errors.unavailable");
    } else {
      error.value = t("publicMenu.errors.network");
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
      err instanceof ApiError ? err.message : t("publicMenu.errors.submitNetwork");
  } finally {
    submitting.value = false;
  }
}

function orderAgain() {
  stopPolling();
  submitted.value = null;
  void loadMenu();
}

watch([token, storeSlug], loadMenu, { immediate: true });
onUnmounted(stopPolling);
</script>

<template>
  <div class="min-h-screen bg-background text-foreground">
    <!-- Loading Skeleton -->
    <div v-if="loading" class="mx-auto flex min-h-screen max-w-md flex-col">
      <div class="border-b border-border bg-background px-4 py-3">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <Skeleton class="size-9 shrink-0" />
            <div class="flex flex-col gap-1.5">
              <Skeleton class="h-4 w-36" />
              <Skeleton class="h-3 w-20" />
            </div>
          </div>
          <Skeleton class="h-6 w-24 rounded-full" />
        </div>
        <Skeleton class="mt-3 h-10 w-full" />
        <div class="mt-2.5 flex gap-2">
          <Skeleton class="h-8 w-16" />
          <Skeleton class="h-8 w-20" />
          <Skeleton class="h-8 w-24" />
        </div>
      </div>

      <div class="flex flex-col gap-3 p-4">
        <Card v-for="n in 5" :key="n">
          <CardContent class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 flex-1 items-center gap-3">
              <Skeleton class="size-16 shrink-0" />
              <div class="flex flex-1 flex-col gap-2">
                <Skeleton class="h-4 w-3/4" />
                <Skeleton class="h-3 w-1/2" />
                <Skeleton class="h-4 w-20" />
              </div>
            </div>
            <Skeleton class="h-8 w-20 shrink-0" />
          </CardContent>
        </Card>
      </div>
    </div>

    <!-- Error -->
    <div
      v-else-if="error"
      class="mx-auto flex min-h-screen max-w-md items-center justify-center p-4"
    >
      <EmptyState
        variant="canvas"
        tone="destructive"
        :icon="AlertCircle"
        :title="t('publicMenu.errors.title')"
        :description="error"
      >
        <Button variant="outline" size="sm" @click="loadMenu">
          {{ t("publicMenu.errors.retry") }}
        </Button>
      </EmptyState>
    </div>

    <!-- Order Submitted Confirmation -->
    <div v-else-if="submitted" class="mx-auto flex min-h-screen max-w-md flex-col gap-4 p-4">
      <div class="flex items-center justify-end gap-1">
        <LocaleToggle />
        <ThemeToggle />
      </div>

      <Card>
        <CardHeader class="items-center text-center">
          <div
            class="mb-1 flex size-12 items-center justify-center rounded-full bg-primary-soft text-primary"
          >
            <CheckCircle2 class="size-6" aria-hidden="true" />
          </div>
          <CardTitle class="text-lg">
            {{ t("publicMenu.submitted.title") }}
          </CardTitle>
          <p class="font-mono text-xs text-muted-foreground tabular-nums">
            {{ [submitted.tableLabel, submitted.orderNo].filter(Boolean).join(" · ") }}
          </p>
          <div class="pt-1">
            <Badge
              :variant="statusBadgeVariant"
              :class="isCancelledStatus ? 'border-destructive/30 text-destructive' : undefined"
            >
              {{ statusLabel }}
            </Badge>
          </div>
        </CardHeader>

        <CardContent class="flex flex-col gap-4">
          <div class="flex flex-col gap-2.5">
            <div
              v-for="item in submitted.items"
              :key="item.id"
              class="flex items-start justify-between gap-3 text-sm"
            >
              <div class="min-w-0">
                <p class="font-medium text-foreground">
                  <span class="font-mono tabular-nums">{{ item.qty }}×</span>
                  {{ item.productName }}
                </p>
                <p v-if="item.note" class="text-xs text-muted-foreground">
                  {{ item.note }}
                </p>
              </div>
              <span class="shrink-0 font-mono text-sm text-foreground tabular-nums">
                {{ formatPrice(item.price * item.qty) }}
              </span>
            </div>
          </div>

          <div
            class="flex items-center justify-between border-t border-dashed border-border pt-3 text-sm font-semibold"
          >
            <span>{{ t("publicMenu.submitted.estimatedTotal") }}</span>
            <span class="font-mono tabular-nums">{{ formatPrice(submitted.subtotal) }}</span>
          </div>

          <p class="text-center text-xs text-muted-foreground">
            {{ t("publicMenu.submitted.payAtCashier") }}
          </p>
        </CardContent>

        <CardFooter>
          <Button class="w-full" @click="orderAgain">
            {{ t("publicMenu.submitted.orderAgain") }}
          </Button>
        </CardFooter>
      </Card>
    </div>

    <!-- Menu View -->
    <div v-else-if="menu" class="mx-auto flex min-h-screen max-w-md flex-col pb-12">
      <header
        class="sticky top-0 z-10 border-b border-border bg-background/90 px-4 py-3 backdrop-blur-md"
      >
        <div class="flex items-center justify-between gap-3">
          <div class="flex min-w-0 items-center gap-3">
            <div
              class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-sm border border-border bg-muted font-mono text-xs font-semibold text-foreground select-none"
            >
              <img
                v-if="menu.storeLogo && !storeLogoFailed"
                :src="resolveMediaUrl(menu.storeLogo)"
                :alt="menu.storeName"
                class="size-full object-cover"
                @error="storeLogoFailed = true"
              />
              <span v-else aria-hidden="true">{{ getInitials(menu.storeName) }}</span>
            </div>
            <div class="min-w-0">
              <h1 class="truncate text-base font-semibold tracking-tight text-foreground">
                {{ menu.storeName }}
              </h1>
              <p v-if="menu.tableLabel" class="truncate text-xs font-medium text-primary">
                {{ menu.tableLabel }}
              </p>
            </div>
          </div>

          <div class="flex shrink-0 items-center gap-1">
            <Badge :variant="isBrowseOnly ? 'secondary' : 'primary'">
              {{
                isBrowseOnly ? t("publicMenu.badges.browseOnly") : t("publicMenu.badges.tableOrder")
              }}
            </Badge>
            <LocaleToggle />
            <ThemeToggle />
          </div>
        </div>

        <div class="mt-3">
          <Input
            v-model="searchQuery"
            type="search"
            :placeholder="t('publicMenu.searchPlaceholder')"
            :aria-label="t('publicMenu.searchPlaceholder')"
          >
            <template #prefix>
              <Search class="size-4" />
            </template>
          </Input>
        </div>

        <div v-if="menu.categories.length > 0" class="mt-2.5 overflow-x-auto pb-0.5">
          <ToggleGroup
            type="single"
            :model-value="selectedCategory"
            @update:model-value="selectCategory"
          >
            <ToggleGroupItem value="all">
              {{ t("publicMenu.allCategories") }}
            </ToggleGroupItem>
            <ToggleGroupItem v-for="cat in menu.categories" :key="cat.id" :value="cat.id">
              {{ cat.name }}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>
      </header>

      <main class="flex flex-1 flex-col gap-3 p-4">
        <EmptyState
          v-if="filteredProducts.length === 0"
          variant="canvas"
          :icon="UtensilsCrossed"
          :title="t('publicMenu.empty.title')"
          :description="t('publicMenu.empty.description')"
        >
          <Button v-if="hasActiveFilter" variant="outline" size="sm" @click="resetFilters">
            {{ t("publicMenu.empty.reset") }}
          </Button>
        </EmptyState>

        <Card
          v-for="prod in filteredProducts"
          :key="prod.id"
          :class="prod.stock <= 0 ? 'opacity-60' : undefined"
        >
          <CardContent class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-3">
              <div
                class="flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-sm border border-border bg-muted font-mono text-sm font-semibold text-foreground select-none"
              >
                <img
                  v-if="prod.imageUrl && !failedImageIds.has(prod.id)"
                  :src="resolveMediaUrl(prod.imageUrl)"
                  :alt="prod.name"
                  loading="lazy"
                  class="size-full object-cover"
                  @error="markImageFailed(prod.id)"
                />
                <span v-else aria-hidden="true">{{ getInitials(prod.name) }}</span>
              </div>

              <div class="min-w-0">
                <p class="truncate text-sm font-semibold text-foreground">
                  {{ prod.name }}
                </p>
                <p v-if="prod.description" class="line-clamp-2 text-xs text-muted-foreground">
                  {{ prod.description }}
                </p>
                <p class="mt-1 font-mono text-sm font-semibold text-primary tabular-nums">
                  {{ formatPrice(prod.sellPrice) }}
                </p>
              </div>
            </div>

            <div class="shrink-0">
              <Badge v-if="isBrowseOnly" variant="muted">
                {{ t("publicMenu.product.browseOnly") }}
              </Badge>
              <Badge
                v-else-if="prod.stock <= 0"
                variant="outline"
                class="border-destructive/40 text-destructive"
              >
                {{ t("publicMenu.product.outOfStock") }}
              </Badge>
              <Button v-else-if="qtyOf(prod.id) === 0" size="sm" @click="addItem(prod)">
                <Plus class="size-3.5" aria-hidden="true" />
                {{ t("publicMenu.product.add") }}
              </Button>
              <div v-else class="flex items-center gap-1.5">
                <Button
                  variant="outline"
                  size="icon"
                  class="size-9"
                  :aria-label="t('publicMenu.product.decreaseQty')"
                  @click="decrementItem(prod.id)"
                >
                  <Minus class="size-3.5" aria-hidden="true" />
                </Button>
                <span class="w-6 text-center font-mono text-sm font-semibold tabular-nums">
                  {{ qtyOf(prod.id) }}
                </span>
                <Button
                  size="icon"
                  class="size-9"
                  :disabled="qtyOf(prod.id) >= prod.stock"
                  :aria-label="t('publicMenu.product.increaseQty')"
                  @click="addItem(prod)"
                >
                  <Plus class="size-3.5" aria-hidden="true" />
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      </main>

      <footer class="px-4 pt-2 pb-8 text-center text-xs text-muted-foreground">
        {{ t("publicMenu.footer.poweredBy") }}
        <a
          :href="`https://${brand.domain}`"
          target="_blank"
          rel="noopener noreferrer"
          class="font-semibold text-primary hover:underline"
        >
          {{ brand.name }}
        </a>
      </footer>

      <!-- Floating Cart Bar -->
      <div
        v-if="cartCount > 0 && !cartOpen"
        class="fixed inset-x-0 bottom-0 z-10 mx-auto max-w-md border-t border-border bg-background/90 px-4 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))] backdrop-blur-md"
      >
        <Button size="lg" class="w-full justify-between" @click="cartOpen = true">
          <span class="flex items-center gap-2 font-semibold">
            <ShoppingBag class="size-4" aria-hidden="true" />
            {{ t("publicMenu.cart.itemCount", { count: cartCount }, cartCount) }}
          </span>
          <span class="font-mono font-bold tabular-nums">{{ formatPrice(cartSubtotal) }}</span>
        </Button>
      </div>

      <!-- Cart Dialog -->
      <Dialog :open="cartOpen" :title="cartDialogTitle" @update:open="cartOpen = $event">
        <div class="flex flex-col gap-4">
          <div class="flex flex-col gap-3">
            <Card v-for="item in cart" :key="item.product.id">
              <CardContent class="flex flex-col gap-2.5">
                <div class="flex items-center justify-between gap-2">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-semibold text-foreground">
                      {{ item.product.name }}
                    </p>
                    <p class="font-mono text-xs text-muted-foreground tabular-nums">
                      {{ formatPrice(item.product.sellPrice) }}
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <Button
                      variant="outline"
                      size="icon"
                      class="size-9"
                      :aria-label="t('publicMenu.product.decreaseQty')"
                      @click="decrementItem(item.product.id)"
                    >
                      <Minus class="size-3.5" aria-hidden="true" />
                    </Button>
                    <span class="w-6 text-center font-mono text-sm font-semibold tabular-nums">
                      {{ item.qty }}
                    </span>
                    <Button
                      size="icon"
                      class="size-9"
                      :disabled="item.qty >= item.product.stock"
                      :aria-label="t('publicMenu.product.increaseQty')"
                      @click="addItem(item.product)"
                    >
                      <Plus class="size-3.5" aria-hidden="true" />
                    </Button>
                  </div>
                </div>
                <Input
                  v-model="item.note"
                  type="text"
                  :aria-label="t('publicMenu.cart.itemNoteLabel')"
                  :placeholder="t('publicMenu.cart.itemNotePlaceholder')"
                  class="h-9 text-xs"
                />
              </CardContent>
            </Card>
          </div>

          <div class="flex flex-col gap-3">
            <Field v-slot="{ id }" :label="t('publicMenu.cart.customerNameLabel')">
              <Input
                :id="id"
                v-model="customerName"
                type="text"
                :placeholder="t('publicMenu.cart.customerNamePlaceholder')"
              />
            </Field>
            <Field v-slot="{ id }" :label="t('publicMenu.cart.orderNoteLabel')">
              <textarea
                :id="id"
                v-model="orderNote"
                rows="2"
                :placeholder="t('publicMenu.cart.orderNotePlaceholder')"
                class="flex w-full rounded-sm border-none bg-muted/40 px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground/70 transition-colors focus-visible:bg-muted/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
              />
            </Field>
          </div>

          <Alert v-if="submitError" variant="destructive">
            {{ submitError }}
          </Alert>

          <div
            class="flex items-center justify-between border-t border-dashed border-border pt-3 text-sm font-semibold"
          >
            <span>{{ t("publicMenu.cart.estimatedSubtotal") }}</span>
            <span class="font-mono tabular-nums">{{ formatPrice(cartSubtotal) }}</span>
          </div>

          <Button size="lg" class="w-full" :disabled="submitting" @click="submitOrder">
            <Loader2 v-if="submitting" class="size-4 animate-spin" aria-hidden="true" />
            <span>
              {{ submitting ? t("publicMenu.cart.submitting") : t("publicMenu.cart.submit") }}
            </span>
          </Button>
        </div>
      </Dialog>
    </div>
  </div>
</template>
