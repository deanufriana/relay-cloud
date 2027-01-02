<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { Minus, Plus } from "@lucide/vue";
import { Card, CardContent } from "@/components/ui/card";
import { calcMonthlyTotal, type PublicPricing } from "@/composables/usePublicPricing";
import { formatIDR } from "@/lib/utils";

const props = defineProps<{
  pricing: PublicPricing;
}>();

const { locale, t } = useI18n();

const estBranches = ref(1);
const estTerminals = ref(2);
const estMonthlyIdr = computed(() => {
  const extraSeats = Math.max(0, estTerminals.value - 2);
  return calcMonthlyTotal(props.pricing, extraSeats) * estBranches.value;
});
const estAnnualIdr = computed(() => estMonthlyIdr.value * props.pricing.annualMonths);
const estAnnualMonthlyEqIdr = computed(() => Math.round(estAnnualIdr.value / 12));
</script>

<template>
  <Card v-reveal class="mt-6">
    <CardContent class="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
      <div class="space-y-1">
        <p class="text-sm font-semibold text-foreground">
          {{ t("marketing.home.pricing.estimatorTitle") }}
        </p>
        <p class="text-xs text-muted-foreground">
          {{ t("marketing.home.pricing.estimatorOfflineNote") }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-4">
        <div class="flex items-center gap-2 text-xs">
          <span class="text-muted-foreground">{{
            t("marketing.home.pricing.estimatorBranches")
          }}</span>
          <div class="inline-flex items-center rounded-sm border border-border bg-background">
            <button
              type="button"
              :aria-label="`${t('marketing.posPreview.decreaseAria')} ${t('marketing.home.pricing.estimatorBranches')}`"
              class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
              :disabled="estBranches <= 1"
              @click="estBranches = Math.max(1, estBranches - 1)"
            >
              <Minus class="h-3 w-3" />
            </button>
            <span class="w-7 text-center font-mono font-semibold tabular-nums">
              {{ estBranches }}
            </span>
            <button
              type="button"
              :aria-label="`${t('marketing.posPreview.increaseAria')} ${t('marketing.home.pricing.estimatorBranches')}`"
              class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
              :disabled="estBranches >= 10"
              @click="estBranches = Math.min(10, estBranches + 1)"
            >
              <Plus class="h-3 w-3" />
            </button>
          </div>
        </div>

        <div class="flex items-center gap-2 text-xs">
          <span class="text-muted-foreground">{{
            t("marketing.home.pricing.estimatorTerminals")
          }}</span>
          <div class="inline-flex items-center rounded-sm border border-border bg-background">
            <button
              type="button"
              :aria-label="`${t('marketing.posPreview.decreaseAria')} ${t('marketing.home.pricing.estimatorTerminals')}`"
              class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
              :disabled="estTerminals <= 1"
              @click="estTerminals = Math.max(1, estTerminals - 1)"
            >
              <Minus class="h-3 w-3" />
            </button>
            <span class="w-7 text-center font-mono font-semibold tabular-nums">
              {{ estTerminals }}
            </span>
            <button
              type="button"
              :aria-label="`${t('marketing.posPreview.increaseAria')} ${t('marketing.home.pricing.estimatorTerminals')}`"
              class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
              :disabled="estTerminals >= 10"
              @click="estTerminals = Math.min(10, estTerminals + 1)"
            >
              <Plus class="h-3 w-3" />
            </button>
          </div>
        </div>
      </div>

      <div
        class="flex flex-wrap items-baseline gap-4 border-t border-border pt-4 lg:border-t-0 lg:border-l lg:pl-6 lg:pt-0"
      >
        <div>
          <p class="text-[11px] uppercase tracking-wider text-muted-foreground">
            {{ t("marketing.home.pricing.estimatorMonthly") }}
          </p>
          <p class="font-mono text-lg font-bold tabular-nums text-foreground">
            {{ formatIDR(estMonthlyIdr) }}
          </p>
        </div>
        <div>
          <p class="text-[11px] uppercase tracking-wider text-muted-foreground">
            {{ t("marketing.home.pricing.estimatorAnnual") }}
          </p>
          <p
            class="font-mono text-sm font-semibold tabular-nums text-emerald-700 dark:text-emerald-400"
          >
            {{ formatIDR(estAnnualIdr) }}
            <span class="font-sans text-[11px] font-normal text-muted-foreground">
              ({{ formatIDR(estAnnualMonthlyEqIdr) }}{{ locale === "en" ? "/mo" : "/bln" }})
            </span>
          </p>
        </div>
      </div>
    </CardContent>
  </Card>
</template>
