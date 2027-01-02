<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { Printer } from "@lucide/vue";
import { Card, CardContent } from "@/components/ui/card";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";

const { t } = useI18n();

const receiptSize = ref<"58" | "80">("58");
const receiptSizeModel = computed<string>({
  get: () => receiptSize.value,
  set: (val) => {
    if (val === "58" || val === "80") receiptSize.value = val;
  },
});

const receiptMode = ref<"cloud" | "offline">("cloud");
const receiptModeModel = computed<string>({
  get: () => receiptMode.value,
  set: (val) => {
    if (val === "cloud" || val === "offline") receiptMode.value = val;
  },
});

const receiptPreviewText = computed(() => {
  const width = receiptSize.value === "80" ? 32 : 24;
  const divider = "-".repeat(width);
  const inv = receiptMode.value === "offline" ? "OFF-T01-20261226-0001" : "INV-T01-20261226-0042";
  const line = (label: string, value: string) =>
    `${label}${value.padStart(Math.max(1, width - label.length))}`;
  const rows = [
    "TUNAIQUE STORE",
    inv,
    divider,
    line(t("marketing.home.features.receiptSampleItem1"), "50.000"),
    line(t("marketing.home.features.receiptSampleItem2"), "35.000"),
    divider,
  ];
  if (receiptMode.value === "offline") {
    rows.push(line(t("marketing.home.features.receiptRoundingLabel"), "-300"));
  }
  rows.push(line("TOTAL", receiptMode.value === "offline" ? "84.700" : "85.000"));
  return rows.join("\n");
});
</script>

<template>
  <Card v-reveal="80" class="md:col-span-6 lg:col-span-5">
    <CardContent class="flex h-full flex-col justify-between gap-4">
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <Printer class="h-5 w-5 text-primary" />
          <div class="flex items-center gap-1.5">
            <ToggleGroup v-model="receiptSizeModel" type="single" class="bg-muted/60">
              <ToggleGroupItem value="58" class="px-2 py-0.5 text-[11px]">
                {{ t("marketing.home.features.receiptSize58") }}
              </ToggleGroupItem>
              <ToggleGroupItem value="80" class="px-2 py-0.5 text-[11px]">
                {{ t("marketing.home.features.receiptSize80") }}
              </ToggleGroupItem>
            </ToggleGroup>
            <ToggleGroup v-model="receiptModeModel" type="single" class="bg-muted/60">
              <ToggleGroupItem value="cloud" class="px-2 py-0.5 text-[11px]">
                {{ t("marketing.home.features.receiptModeCloud") }}
              </ToggleGroupItem>
              <ToggleGroupItem value="offline" class="px-2 py-0.5 text-[11px]">
                {{ t("marketing.home.features.receiptModeOffline") }}
              </ToggleGroupItem>
            </ToggleGroup>
          </div>
        </div>
        <h3 class="text-lg font-semibold text-foreground">
          {{ t("marketing.home.features.receiptTitle") }}
        </h3>
        <p class="text-sm text-muted-foreground">
          {{ t("marketing.home.features.receiptDesc") }}
        </p>
      </div>
      <pre
        :class="[
          'receipt-mono mx-auto w-full rounded-sm border border-border bg-muted/40 p-3 text-xs text-foreground overflow-x-auto transition-all duration-200',
          receiptSize === '58' ? 'max-w-[26ch]' : 'max-w-full',
        ]"
        >{{ receiptPreviewText }}</pre>
    </CardContent>
  </Card>
</template>
