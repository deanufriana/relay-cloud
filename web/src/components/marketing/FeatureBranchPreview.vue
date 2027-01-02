<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { Store } from "@lucide/vue";
import { Card, CardContent } from "@/components/ui/card";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";

const { t } = useI18n();

const branchPeriod = ref<"today" | "7d" | "all">("today");
const branchPeriodModel = computed<string>({
  get: () => branchPeriod.value,
  set: (val) => {
    if (val === "today" || val === "7d" || val === "all") branchPeriod.value = val;
  },
});

const branchStats = computed(() => {
  if (branchPeriod.value === "7d") {
    return [
      {
        label: t("marketing.home.features.branch1"),
        revenue: t("marketing.home.features.branch7d1"),
        pct: 92,
      },
      {
        label: t("marketing.home.features.branch2"),
        revenue: t("marketing.home.features.branch7d2"),
        pct: 79,
      },
    ];
  }
  if (branchPeriod.value === "all") {
    return [
      {
        label: t("marketing.home.features.branch1"),
        revenue: t("marketing.home.features.branchAll1"),
        pct: 96,
      },
      {
        label: t("marketing.home.features.branch2"),
        revenue: t("marketing.home.features.branchAll2"),
        pct: 81,
      },
    ];
  }
  return [
    {
      label: t("marketing.home.features.branch1"),
      revenue: t("marketing.home.features.branchToday1"),
      pct: 88,
    },
    {
      label: t("marketing.home.features.branch2"),
      revenue: t("marketing.home.features.branchToday2"),
      pct: 76,
    },
  ];
});
</script>

<template>
  <Card v-reveal="140" class="md:col-span-3 lg:col-span-4">
    <CardContent class="flex h-full flex-col justify-between gap-4">
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <Store class="h-5 w-5 text-primary" />
          <ToggleGroup v-model="branchPeriodModel" type="single" class="bg-muted/60">
            <ToggleGroupItem value="today" class="px-2 py-0.5 text-[11px]">
              {{ t("marketing.home.features.branchPeriodToday") }}
            </ToggleGroupItem>
            <ToggleGroupItem value="7d" class="px-2 py-0.5 text-[11px]">
              {{ t("marketing.home.features.branchPeriod7d") }}
            </ToggleGroupItem>
            <ToggleGroupItem value="all" class="px-2 py-0.5 text-[11px]">
              {{ t("marketing.home.features.branchPeriodAll") }}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>
        <h3 class="text-base font-semibold text-foreground">
          {{ t("marketing.home.features.multiBranchTitle") }}
        </h3>
        <p class="text-sm text-muted-foreground">
          {{ t("marketing.home.features.multiBranchDesc") }}
        </p>
      </div>
      <div class="space-y-2.5 rounded-sm border border-border bg-muted/30 p-3 text-xs">
        <div v-for="(branch, idx) in branchStats" :key="branch.label" class="space-y-1">
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{{ branch.label }}</span>
            <span class="font-mono font-medium tabular-nums text-foreground">
              {{ branch.revenue }}
            </span>
          </div>
          <div class="h-1.5 w-full rounded-full bg-border/60 overflow-hidden">
            <div
              :class="[
                'h-full rounded-full transition-all duration-300 ease-out',
                idx === 0 ? 'bg-primary' : 'bg-primary/65',
              ]"
              :style="{ width: `${branch.pct}%` }"
            />
          </div>
        </div>
      </div>
    </CardContent>
  </Card>
</template>
