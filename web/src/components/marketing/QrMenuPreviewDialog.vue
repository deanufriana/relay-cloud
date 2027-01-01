<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { CheckCircle2, Minus, Plus, RotateCcw, ShoppingBag, UtensilsCrossed } from "@lucide/vue";
import Dialog from "@/components/ui/Dialog.vue";
import Button from "@/components/ui/Button.vue";
import Badge from "@/components/ui/Badge.vue";
import { formatIDR } from "@/lib/utils";

const open = defineModel<boolean>("open", { default: false });

const emit = defineEmits<{
  orderSent: [items: { posId: string; qty: number }[]];
  viewInPos: [];
}>();

const { t } = useI18n();

interface MenuItem {
  id: string;
  posId: string;
  name: string;
  category: string;
  price: number;
}

const menuItems = computed<MenuItem[]>(() => [
  {
    id: "kopi-susu",
    posId: "1",
    name: "Es Kopi Susu Gula Aren",
    category: t("marketing.home.qrPreview.catCoffee"),
    price: 25000,
  },
  {
    id: "matcha",
    posId: "3",
    name: "Matcha Latte Iced",
    category: t("marketing.home.qrPreview.catNonCoffee"),
    price: 32000,
  },
  {
    id: "croissant",
    posId: "2",
    name: "Butter Croissant",
    category: t("marketing.home.qrPreview.catPastry"),
    price: 35000,
  },
  {
    id: "americano",
    posId: "4",
    name: "Americano Iced",
    category: t("marketing.home.qrPreview.catCoffee"),
    price: 22000,
  },
]);

const cart = ref<Record<string, number>>({ "kopi-susu": 2 });
const submitted = ref(false);

const itemCount = computed(() => Object.values(cart.value).reduce((sum, qty) => sum + qty, 0));
const total = computed(() =>
  menuItems.value.reduce((sum, item) => sum + (cart.value[item.id] ?? 0) * item.price, 0),
);

function add(id: string) {
  cart.value[id] = (cart.value[id] ?? 0) + 1;
}

function dec(id: string) {
  const next = (cart.value[id] ?? 0) - 1;
  if (next <= 0) {
    delete cart.value[id];
  } else {
    cart.value[id] = next;
  }
}

function submitOrder() {
  if (itemCount.value === 0) return;
  const payload = menuItems.value
    .filter((item) => (cart.value[item.id] ?? 0) > 0)
    .map((item) => ({ posId: item.posId, qty: cart.value[item.id] }));
  emit("orderSent", payload);
  submitted.value = true;
}

function goToPosDemo() {
  open.value = false;
  emit("viewInPos");
}

function resetDemo() {
  submitted.value = false;
  cart.value = { "kopi-susu": 2 };
}

watch(open, (isOpen) => {
  if (!isOpen) {
    submitted.value = false;
  }
});
</script>

<template>
  <Dialog
    v-model:open="open"
    :title="t('marketing.home.qrPreview.title')"
    :description="t('marketing.home.qrPreview.description')"
    class="overscroll-contain p-5 md:max-w-md"
  >
    <!-- Simulated mobile browser frame -->
    <div class="overflow-hidden rounded-xl border border-border bg-background shadow-sm">
      <!-- Store header -->
      <div
        class="flex items-center justify-between gap-3 border-b border-border bg-muted/40 px-4 py-3"
      >
        <div class="flex items-center gap-2.5 min-w-0">
          <div
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm bg-primary-soft text-primary"
          >
            <UtensilsCrossed class="h-4 w-4" aria-hidden="true" />
          </div>
          <div class="min-w-0">
            <p class="truncate text-sm font-semibold text-foreground">Kopi Senja</p>
            <p class="truncate font-mono text-[11px] text-muted-foreground">
              kopi-senja.tunaique.app/t/4
            </p>
          </div>
        </div>
        <Badge variant="outline" class="shrink-0 text-[11px]">
          {{ t("marketing.home.qrPreview.tableBadge") }}
        </Badge>
      </div>

      <!-- Submitted state -->
      <div v-if="submitted" class="p-6 text-center space-y-4">
        <div
          class="mx-auto inline-flex h-12 w-12 items-center justify-center rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
        >
          <CheckCircle2 class="h-6 w-6" aria-hidden="true" />
        </div>
        <div class="space-y-1.5">
          <p class="text-base font-semibold text-foreground">
            {{ t("marketing.home.qrPreview.successTitle") }}
          </p>
          <p class="text-xs leading-relaxed text-muted-foreground">
            {{ t("marketing.home.qrPreview.successDesc") }}
          </p>
        </div>
        <div
          class="rounded-sm border border-border bg-muted/30 px-3.5 py-2.5 text-xs flex items-center justify-between"
        >
          <span class="text-muted-foreground">{{
            t("marketing.home.qrPreview.summaryLabel", { count: itemCount })
          }}</span>
          <span class="font-mono font-semibold tabular-nums text-foreground">
            {{ formatIDR(total) }}
          </span>
        </div>
        <div class="flex flex-col gap-2">
          <Button size="sm" class="w-full" @click="goToPosDemo">
            {{ t("marketing.home.qrPreview.viewInPosBtn") }}
          </Button>
          <Button variant="outline" size="sm" class="w-full" @click="resetDemo">
            <RotateCcw class="h-3.5 w-3.5" />
            {{ t("marketing.home.qrPreview.tryAgain") }}
          </Button>
        </div>
      </div>

      <!-- Menu list state -->
      <template v-else>
        <div class="divide-y divide-border">
          <div
            v-for="item in menuItems"
            :key="item.id"
            class="flex items-center justify-between gap-3 px-4 py-2.5"
          >
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-foreground">{{ item.name }}</p>
              <p class="text-xs text-muted-foreground">
                {{ item.category }} ·
                <span class="font-mono tabular-nums text-foreground">
                  {{ formatIDR(item.price) }}
                </span>
              </p>
            </div>

            <div v-if="(cart[item.id] ?? 0) > 0" class="inline-flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                :aria-label="t('marketing.posPreview.decreaseAria')"
                class="inline-flex h-7 w-7 items-center justify-center rounded-sm border border-border bg-card hover:bg-muted"
                @click="dec(item.id)"
              >
                <Minus class="h-3.5 w-3.5" />
              </button>
              <span class="w-5 text-center font-mono text-xs font-medium tabular-nums">
                {{ cart[item.id] }}
              </span>
              <button
                type="button"
                :aria-label="t('marketing.posPreview.increaseAria')"
                class="inline-flex h-7 w-7 items-center justify-center rounded-sm border border-border bg-card hover:bg-muted"
                @click="add(item.id)"
              >
                <Plus class="h-3.5 w-3.5" />
              </button>
            </div>

            <Button
              v-else
              variant="outline"
              size="sm"
              class="shrink-0 h-7 px-2.5 text-xs"
              @click="add(item.id)"
            >
              <Plus class="h-3 w-3" />
              {{ t("marketing.home.qrPreview.addBtn") }}
            </Button>
          </div>
        </div>

        <!-- Sticky order bar -->
        <div class="border-t border-border bg-muted/30 p-3.5">
          <Button class="w-full justify-between" :disabled="itemCount === 0" @click="submitOrder">
            <span class="inline-flex items-center gap-2">
              <ShoppingBag class="h-4 w-4" aria-hidden="true" />
              {{ t("marketing.home.qrPreview.sendOrderBtn", { count: itemCount }) }}
            </span>
            <span class="font-mono tabular-nums">{{ formatIDR(total) }}</span>
          </Button>
        </div>
      </template>
    </div>

    <p class="mt-3 text-center text-xs text-muted-foreground">
      {{ t("marketing.home.qrPreview.demoNote") }}
    </p>
  </Dialog>
</template>
