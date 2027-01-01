<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { ArrowLeft, CheckCircle2, Loader2, Lock } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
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
const newPassword = ref("");
const confirmPassword = ref("");
const loading = ref(false);
const error = ref("");
const done = ref(false);

async function onSubmit() {
  error.value = "";
  if (!token.value) {
    error.value = t("auth.reset.errorMissingToken");
    return;
  }
  if (newPassword.value !== confirmPassword.value) {
    error.value = t("auth.reset.errorMismatch");
    return;
  }
  loading.value = true;
  try {
    await rawRequest("/auth/reset-password", {
      method: "POST",
      body: {
        token: token.value,
        newPassword: newPassword.value,
      },
    });
    done.value = true;
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = t("auth.reset.errorGeneric");
    }
  } finally {
    loading.value = false;
  }
}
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
      <div v-if="done" class="space-y-4 rounded-md border border-border bg-card p-6 text-center">
        <CheckCircle2
          class="mx-auto size-10 text-emerald-600 dark:text-emerald-400"
          aria-hidden="true"
        />
        <div class="space-y-1">
          <h1 class="text-xl font-semibold tracking-tight text-foreground">
            {{ t("auth.reset.successTitle") }}
          </h1>
          <p class="text-sm text-muted-foreground">
            {{ t("auth.reset.successBody") }}
          </p>
        </div>
        <Button as-child size="lg" class="w-full">
          <RouterLink :to="lp('/login')">
            {{ t("auth.reset.signInNow") }}
          </RouterLink>
        </Button>
      </div>

      <template v-else>
        <div class="space-y-1.5">
          <h1 class="text-2xl font-semibold tracking-tight text-foreground">
            {{ t("auth.reset.heading") }}
          </h1>
          <p class="text-sm text-muted-foreground">
            {{ t("auth.reset.subtitle") }}
          </p>
        </div>

        <Alert v-if="!token" variant="destructive">
          {{ t("auth.reset.errorMissingToken") }}
        </Alert>

        <form v-else class="flex flex-col gap-4" @submit.prevent="onSubmit">
          <Alert v-if="error" variant="destructive">
            {{ error }}
          </Alert>

          <Field :label="t('auth.reset.passwordLabel')">
            <template #default="{ id }">
              <PasswordInput
                :id="id"
                v-model="newPassword"
                :placeholder="t('auth.reset.passwordPlaceholder')"
                minlength="8"
                maxlength="72"
                required
                autofocus
                autocomplete="new-password"
              >
                <template #prefix>
                  <Lock class="size-4" />
                </template>
              </PasswordInput>
            </template>
            <template #hint>
              <p
                class="text-xs"
                :class="
                  newPassword.length >= 8
                    ? 'text-emerald-600 dark:text-emerald-400'
                    : 'text-muted-foreground'
                "
              >
                {{
                  newPassword.length >= 8
                    ? t("auth.reset.passwordValid")
                    : t("auth.reset.passwordCount", { count: newPassword.length })
                }}
              </p>
            </template>
          </Field>

          <Field v-slot="{ id }" :label="t('auth.reset.confirmLabel')">
            <PasswordInput
              :id="id"
              v-model="confirmPassword"
              :placeholder="t('auth.reset.confirmPlaceholder')"
              minlength="8"
              maxlength="72"
              required
              autocomplete="new-password"
            >
              <template #prefix>
                <Lock class="size-4" />
              </template>
            </PasswordInput>
          </Field>

          <Button type="submit" size="lg" class="w-full" :disabled="loading">
            <Loader2 v-if="loading" class="size-4 animate-spin" aria-hidden="true" />
            {{ loading ? t("auth.reset.submitting") : t("auth.reset.submit") }}
          </Button>
        </form>

        <div class="flex items-center justify-center gap-4 text-xs">
          <RouterLink
            :to="lp('/forgot-password')"
            class="text-muted-foreground transition-colors hover:text-foreground"
          >
            {{ t("auth.reset.requestNewLink") }}
          </RouterLink>
          <span class="text-border">·</span>
          <RouterLink
            :to="lp('/login')"
            class="inline-flex items-center gap-1.5 text-muted-foreground transition-colors hover:text-foreground"
          >
            <ArrowLeft class="h-3.5 w-3.5" />
            {{ t("auth.reset.backToLogin") }}
          </RouterLink>
        </div>
      </template>
    </div>

    <div class="h-4" />
  </main>
</template>
