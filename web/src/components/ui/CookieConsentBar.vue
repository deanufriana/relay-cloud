<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import Button from "@/components/ui/Button.vue";
import { localizePath } from "@/i18n";
import {
  acceptAnalyticsConsent,
  declineAnalyticsConsent,
  getAnalyticsConsent,
  hasAnalyticsConfigured,
} from "@/lib/analytics";

const { locale, t } = useI18n();
const route = useRoute();

const visible = ref(false);
const lp = (path: string) => localizePath(path, locale.value === "en" ? "en" : "id");
const isHiddenRoute = computed(() => route.path.startsWith("/internal"));

onMounted(() => {
  if (!hasAnalyticsConfigured()) return;
  if (getAnalyticsConsent() === null) {
    visible.value = true;
  }
});

function accept() {
  acceptAnalyticsConsent();
  visible.value = false;
}

function decline() {
  declineAnalyticsConsent();
  visible.value = false;
}
</script>

<template>
  <Transition
    enter-active-class="transition-all duration-250 ease-out"
    enter-from-class="opacity-0 translate-y-3"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition-all duration-150 ease-in"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 translate-y-2"
  >
    <aside
      v-if="visible && !isHiddenRoute"
      role="dialog"
      aria-live="polite"
      :aria-label="t('common.cookieConsent.ariaLabel')"
      class="fixed inset-x-4 bottom-4 z-50 mx-auto max-w-md rounded-xl border border-border bg-card p-4 shadow-lg sm:left-auto sm:right-5 sm:mx-0"
    >
      <p class="text-xs leading-relaxed text-muted-foreground">
        {{ t("common.cookieConsent.message") }}
        <RouterLink
          :to="lp('/privacy')"
          class="font-medium text-foreground underline underline-offset-2 hover:text-primary"
        >
          {{ t("common.cookieConsent.privacyLink") }}
        </RouterLink>
      </p>
      <div class="mt-3 flex items-center justify-end gap-2">
        <Button variant="outline" size="sm" @click="decline">
          {{ t("common.cookieConsent.decline") }}
        </Button>
        <Button size="sm" @click="accept">
          {{ t("common.cookieConsent.accept") }}
        </Button>
      </div>
    </aside>
  </Transition>
</template>
