<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Languages } from "@lucide/vue";
import { useI18n } from "vue-i18n";
import { localizePath, persistLocale, type AppLocale } from "@/i18n";
import { trackEvent } from "@/lib/analytics";

const route = useRoute();
const router = useRouter();
const { locale, t } = useI18n();

const current = computed<AppLocale>(() => (locale.value === "en" ? "en" : "id"));
const nextLocale = computed<AppLocale>(() => (current.value === "id" ? "en" : "id"));

function onToggle() {
  const from = current.value;
  const next = nextLocale.value;
  locale.value = next;
  persistLocale(next);
  trackEvent("locale_switch", { from, to: next, path: route.path });
  if (route.meta.locale === "id" || route.meta.locale === "en") {
    const targetPath = localizePath(route.path, next);
    if (targetPath !== route.path) {
      void router.push({ path: targetPath, query: route.query, hash: route.hash });
    }
  }
}
</script>

<template>
  <button
    type="button"
    :aria-label="t('common.switchLanguage')"
    :title="t('common.switchLanguage')"
    class="inline-flex h-10 md:h-9 items-center gap-1.5 rounded-sm px-2.5 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    @click="onToggle"
  >
    <Languages class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
    <span class="font-mono uppercase">{{ current }}</span>
  </button>
</template>
