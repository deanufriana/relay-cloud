<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { QrCode } from "@lucide/vue";
import { Card, CardContent } from "@/components/ui/card";
import { formatIDR } from "@/lib/utils";

const { t } = useI18n();

const qrProductItems = computed(() => [
  {
    id: "kopi",
    label: t("marketing.home.features.qrSheetItem1"),
    price: 25000,
    sku: "KOP-001",
  },
  {
    id: "croissant",
    label: t("marketing.home.features.qrSheetItem2"),
    price: 35000,
    sku: "PST-004",
  },
  {
    id: "matcha",
    label: t("marketing.home.features.qrSheetItem3"),
    price: 32000,
    sku: "NCF-002",
  },
  {
    id: "americano",
    label: t("marketing.home.features.qrSheetItem4"),
    price: 22000,
    sku: "KOP-003",
  },
]);

const selectedQrProductId = ref("kopi");
const selectedQrProduct = computed(
  () =>
    qrProductItems.value.find((item) => item.id === selectedQrProductId.value) ??
    qrProductItems.value[0],
);
</script>

<template>
  <Card v-reveal="70" class="md:col-span-3 lg:col-span-4">
    <CardContent class="flex h-full flex-col justify-between gap-4">
      <div class="space-y-2">
        <QrCode class="h-5 w-5 text-primary" />
        <h3 class="text-base font-semibold text-foreground">
          {{ t("marketing.home.features.qrSheetTitle") }}
        </h3>
        <p class="text-sm text-muted-foreground">
          {{ t("marketing.home.features.qrSheetDesc") }}
        </p>
      </div>
      <div class="space-y-2.5">
        <div class="grid grid-cols-2 gap-2 text-[11px]">
          <button
            v-for="item in qrProductItems"
            :key="item.id"
            type="button"
            :aria-pressed="selectedQrProductId === item.id"
            :class="[
              'flex items-center gap-1.5 rounded-sm border px-2 py-1.5 text-left transition-colors',
              selectedQrProductId === item.id
                ? 'border-primary bg-primary-soft/50 text-foreground'
                : 'border-border bg-muted/30 text-muted-foreground hover:border-primary/40 hover:text-foreground',
            ]"
            @click="selectedQrProductId = item.id"
          >
            <QrCode class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
            <span class="truncate font-medium">{{ item.label }}</span>
          </button>
        </div>
        <div
          class="flex items-center justify-between gap-3 rounded-sm border border-dashed border-primary/40 bg-background px-3 py-2"
        >
          <div class="min-w-0">
            <p class="truncate text-xs font-semibold text-foreground">
              {{ selectedQrProduct.label }}
            </p>
            <p class="font-mono text-[11px] tabular-nums text-muted-foreground">
              {{ t("marketing.home.features.qrLabelSku") }} {{ selectedQrProduct.sku }} ·
              {{ formatIDR(selectedQrProduct.price) }}
            </p>
          </div>
          <QrCode class="h-8 w-8 shrink-0 text-foreground" aria-hidden="true" />
        </div>
      </div>
    </CardContent>
  </Card>
</template>
