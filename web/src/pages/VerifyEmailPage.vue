<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { ArrowLeft, CheckCircle2, Loader2, XCircle } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { localizePath, type AppLocale } from "@/i18n";
import { ApiError, rawRequest } from "@/lib/api";

const { locale, t } = useI18n();
const route = useRoute();
const activeLocale = computed<AppLocale>(() => (locale.value === "en" ? "en" : "id"));
const lp = (path: string) => localizePath(path, activeLocale.value);

const token = computed(() =>
  typeof route.query.token === "string" ? route.query.token.trim() : "",
);
const state = ref<"loading" | "success" | "error">("loading");
const errorMessage = ref("");

onMounted(async () => {
  if (!token.value) {
    state.value = "error";
    errorMessage.value = t("auth.verify.errorMissingToken");
    return;
  }
  try {
    await rawRequest("/auth/verify-email", {
      method: "POST",
      body: { token: token.value },
    });
    state.value = "success";
  } catch (err) {
    state.value = "error";
    errorMessage.value = err instanceof ApiError ? err.message : t("auth.verify.errorGeneric");
  }
});
</script>

<template>
  <main
    class="flex min-h-screen flex-col justify-between bg-background px-6 py-6 text-foreground sm:px-10"
  >
    <div class="flex items-center justify-between gap-4">
      <RouterLink
        :to="lp('/')"
        class="rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <BrandLogo />
      </RouterLink>
      <div class="flex items-center gap-1">
        <LocaleToggle />
        <ThemeToggle />
      </div>
    </div>

    <div class="mx-auto my-auto w-full max-w-sm space-y-5 py-8">
      <div
        v-if="state === 'loading'"
        class="flex flex-col items-center gap-3 rounded-md border border-border bg-card p-6 text-center"
      >
        <Loader2 class="size-8 animate-spin text-primary" aria-hidden="true" />
        <p class="text-sm text-muted-foreground">{{ t("auth.verify.verifying") }}</p>
      </div>

      <div
        v-else-if="state === 'success'"
        class="space-y-4 rounded-md border border-border bg-card p-6 text-center"
      >
        <CheckCircle2
          class="mx-auto size-10 text-emerald-600 dark:text-emerald-400"
          aria-hidden="true"
        />
        <div class="space-y-1">
          <h1 class="text-xl font-semibold tracking-tight text-foreground">
            {{ t("auth.verify.successTitle") }}
          </h1>
          <p class="text-sm text-muted-foreground">
            {{ t("auth.verify.successBody") }}
          </p>
        </div>
        <Button as-child size="lg" class="w-full">
          <RouterLink :to="lp('/login')">
            {{ t("auth.verify.signInNow") }}
          </RouterLink>
        </Button>
      </div>

      <div v-else class="space-y-4">
        <div class="flex flex-col items-center gap-2 text-center">
          <XCircle class="size-10 text-destructive" aria-hidden="true" />
          <h1 class="text-xl font-semibold tracking-tight text-foreground">
            {{ t("auth.verify.errorTitle") }}
          </h1>
        </div>
        <Alert variant="destructive">
          {{ errorMessage }}
        </Alert>
        <Button as-child variant="outline" size="lg" class="w-full">
          <RouterLink :to="lp('/login')">
            <ArrowLeft class="mr-1.5 h-3.5 w-3.5" />
            {{ t("auth.verify.backToLogin") }}
          </RouterLink>
        </Button>
      </div>
    </div>

    <div class="h-4" />
  </main>
</template>
