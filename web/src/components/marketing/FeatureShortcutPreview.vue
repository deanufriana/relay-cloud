<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { Keyboard } from "@lucide/vue";
import { Card, CardContent } from "@/components/ui/card";

const { t } = useI18n();

const activeShortcut = ref<"f2" | "camera" | "f8" | "esc">("f2");
const shortcutItems = computed(() => [
  {
    key: "f2" as const,
    label: t("marketing.home.features.keySearch"),
    hint: t("marketing.home.features.shortcutHintF2"),
  },
  {
    key: "camera" as const,
    label: t("marketing.home.features.keyCamera"),
    hint: t("marketing.home.features.shortcutHintCamera"),
  },
  {
    key: "f8" as const,
    label: t("marketing.home.features.keyPay"),
    hint: t("marketing.home.features.shortcutHintF8"),
  },
  {
    key: "esc" as const,
    label: t("marketing.home.features.keyClear"),
    hint: t("marketing.home.features.shortcutHintEsc"),
  },
]);
const activeShortcutHint = computed(
  () => shortcutItems.value.find((s) => s.key === activeShortcut.value)?.hint ?? "",
);
</script>

<template>
  <Card v-reveal class="md:col-span-6 lg:col-span-4">
    <CardContent class="flex h-full flex-col justify-between gap-4">
      <div class="space-y-2">
        <Keyboard class="h-5 w-5 text-primary" />
        <h3 class="text-base font-semibold text-foreground">
          {{ t("marketing.home.features.keyboardTitle") }}
        </h3>
        <p class="text-sm text-muted-foreground">
          {{ t("marketing.home.features.keyboardDesc") }}
        </p>
      </div>
      <div class="space-y-2.5">
        <div class="flex flex-wrap gap-1.5 text-xs font-mono">
          <button
            v-for="item in shortcutItems"
            :key="item.key"
            type="button"
            :aria-pressed="activeShortcut === item.key"
            :class="[
              'rounded-sm border px-2 py-1 transition-colors',
              item.key === 'camera' && 'font-sans font-medium',
              activeShortcut === item.key
                ? 'border-primary bg-primary text-primary-foreground'
                : 'border-border bg-muted/60 text-foreground hover:border-primary/40',
            ]"
            @click="activeShortcut = item.key"
          >
            {{ item.label }}
          </button>
        </div>
        <p
          class="rounded-sm border border-border bg-muted/30 px-2.5 py-2 text-xs text-muted-foreground"
        >
          {{ activeShortcutHint }}
        </p>
      </div>
    </CardContent>
  </Card>
</template>
