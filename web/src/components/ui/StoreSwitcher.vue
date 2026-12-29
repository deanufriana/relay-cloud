<script setup lang="ts">
import {
  SelectContent,
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  SelectPortal,
  SelectRoot,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
  SelectViewport,
} from "reka-ui";
import { Check, ChevronsUpDown, Layers, Store } from "@lucide/vue";
import { useI18n } from "vue-i18n";

const { t } = useI18n();

const props = defineProps<{
  modelValue: string;
  stores: Array<{ id: string; name: string; role: string }>;
  showAllOption?: boolean;
  allCount?: number;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

function onUpdate(val: unknown) {
  if (typeof val === "string") emit("update:modelValue", val);
}
</script>

<template>
  <SelectRoot :model-value="props.modelValue" @update:model-value="onUpdate">
    <SelectTrigger
      :aria-label="t('common.storeSwitcher.label')"
      class="inline-flex h-9 max-w-56 min-w-40 items-center justify-between gap-2 rounded-sm border border-border bg-background px-2.5 text-sm font-medium text-foreground shadow-2xs transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span class="flex items-center gap-2 min-w-0">
        <Layers
          v-if="props.modelValue === 'all'"
          aria-hidden="true"
          class="size-3.5 shrink-0 text-muted-foreground"
        />
        <Store v-else aria-hidden="true" class="size-3.5 shrink-0 text-muted-foreground" />
        <SelectValue class="truncate" />
      </span>
      <ChevronsUpDown aria-hidden="true" class="size-3.5 shrink-0 text-muted-foreground" />
    </SelectTrigger>

    <SelectPortal>
      <SelectContent
        position="popper"
        :side-offset="6"
        align="start"
        class="z-50 min-w-60 overflow-hidden rounded-lg border border-border bg-card p-1 text-card-foreground shadow-lg"
      >
        <SelectViewport>
          <template v-if="props.showAllOption">
            <SelectItem
              value="all"
              class="relative flex cursor-pointer select-none items-center justify-between gap-3 rounded-sm py-2 pl-2.5 pr-8 text-sm outline-none data-[highlighted]:bg-muted data-[highlighted]:text-foreground"
            >
              <SelectItemText>
                {{
                  t("common.storeSwitcher.allBranches", {
                    count: props.allCount ?? props.stores.length,
                  })
                }}
              </SelectItemText>
              <SelectItemIndicator class="absolute right-2.5 inline-flex items-center">
                <Check class="size-3.5 text-primary" />
              </SelectItemIndicator>
            </SelectItem>
            <SelectSeparator class="my-1 h-px bg-border" />
          </template>

          <SelectItem
            v-for="store in props.stores"
            :key="store.id"
            :value="store.id"
            class="relative flex cursor-pointer select-none items-center justify-between gap-3 rounded-sm py-2 pl-2.5 pr-8 text-sm outline-none data-highlighted:bg-muted data-highlighted:text-foreground"
          >
            <SelectItemText class="truncate">{{
              store.name.trim() || t("common.storeSwitcher.unnamedStore")
            }}</SelectItemText>
            <span class="text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
              {{ store.role }}
            </span>
            <SelectItemIndicator class="absolute right-2.5 inline-flex items-center">
              <Check class="size-3.5 text-primary" />
            </SelectItemIndicator>
          </SelectItem>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>
