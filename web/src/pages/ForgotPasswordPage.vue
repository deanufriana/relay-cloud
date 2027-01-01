<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { ArrowLeft, Loader2, Mail } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { localizePath, type AppLocale } from "@/i18n";
import { ApiError, isMockMode, rawRequest } from "@/lib/api";

const COOLDOWN_SECONDS = 60;
const COOLDOWN_KEY = "tunaique:forgot_cooldown_until";

const { locale, t } = useI18n();
const activeLocale = computed<AppLocale>(() => (locale.value === "en" ? "en" : "id"));
const lp = (path: string) => localizePath(path, activeLocale.value);

const email = ref("");
const loading = ref(false);
const error = ref("");
const success = ref("");
const mockResetLink = ref("");
const remainingSeconds = ref(0);
let timer: number | null = null;

function syncCooldown() {
  if (typeof window === "undefined") return;
  const raw = window.localStorage.getItem(COOLDOWN_KEY);
  const until = raw ? Number(raw) : 0;
  const secs = Math.max(0, Math.ceil((until - Date.now()) / 1000));
  remainingSeconds.value = secs;
  if (secs <= 0) {
    window.localStorage.removeItem(COOLDOWN_KEY);
    if (timer !== null) {
      window.clearInterval(timer);
      timer = null;
    }
  }
}

function startCooldown(seconds = COOLDOWN_SECONDS) {
  if (typeof window === "undefined") return;
  window.localStorage.setItem(COOLDOWN_KEY, String(Date.now() + seconds * 1000));
  syncCooldown();
  if (timer !== null) {
    window.clearInterval(timer);
  }
  timer = window.setInterval(syncCooldown, 1000);
}

onMounted(() => {
  syncCooldown();
  if (remainingSeconds.value > 0) {
    timer = window.setInterval(syncCooldown, 1000);
  }
});

onUnmounted(() => {
  if (timer !== null) {
    window.clearInterval(timer);
    timer = null;
  }
});

async function onSubmit() {
  if (remainingSeconds.value > 0 || loading.value) return;
  error.value = "";
  success.value = "";
  mockResetLink.value = "";
  loading.value = true;
  try {
    const res = await rawRequest<{ message?: string; resetLink?: string }>(
      "/auth/forgot-password",
      {
        method: "POST",
        body: {
          email: email.value.trim(),
          locale: activeLocale.value,
        },
      },
    );
    success.value = res?.message || t("auth.forgot.successFallback");
    if (isMockMode && res?.resetLink) {
      mockResetLink.value = res.resetLink;
    }
    startCooldown();
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
      if (err.status === 429) {
        startCooldown();
      }
    } else {
      error.value = t("auth.forgot.errorGeneric");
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
      <div class="space-y-1.5">
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("auth.forgot.heading") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("auth.forgot.subtitle") }}
        </p>
      </div>

      <form class="flex flex-col gap-4" @submit.prevent="onSubmit">
        <Alert v-if="error" variant="destructive">
          {{ error }}
        </Alert>

        <Alert v-if="success" variant="info">
          {{ success }}
        </Alert>

        <div
          v-if="isMockMode && mockResetLink"
          class="flex flex-col gap-1.5 rounded-sm border border-dashed border-border bg-muted/40 p-3 text-xs text-muted-foreground"
        >
          <p class="font-semibold text-foreground">{{ t("auth.forgot.mockLinkTitle") }}</p>
          <RouterLink
            :to="mockResetLink"
            class="break-all font-mono text-primary underline-offset-4 hover:underline"
          >
            {{ mockResetLink }}
          </RouterLink>
        </div>

        <Field v-slot="{ id }" :label="t('auth.forgot.emailLabel')">
          <Input
            :id="id"
            v-model="email"
            type="email"
            :placeholder="t('auth.forgot.emailPlaceholder')"
            required
            autofocus
            autocomplete="email"
          >
            <template #prefix>
              <Mail class="size-4" />
            </template>
          </Input>
        </Field>

        <Button type="submit" size="lg" class="w-full" :disabled="loading || remainingSeconds > 0">
          <Loader2 v-if="loading" class="size-4 animate-spin" aria-hidden="true" />
          <template v-if="loading">
            {{ t("auth.forgot.submitting") }}
          </template>
          <template v-else-if="remainingSeconds > 0">
            {{ t("auth.forgot.resendCooldown", { seconds: remainingSeconds }) }}
          </template>
          <template v-else>
            {{ t("auth.forgot.submit") }}
          </template>
        </Button>

        <p v-if="remainingSeconds > 0" class="text-center text-xs text-muted-foreground">
          {{ t("auth.forgot.cooldownHint") }}
        </p>
      </form>

      <div class="text-center text-xs">
        <RouterLink
          :to="lp('/login')"
          class="inline-flex items-center gap-1.5 text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft class="h-3.5 w-3.5" />
          {{ t("auth.forgot.backToLogin") }}
        </RouterLink>
      </div>
    </div>

    <div class="h-4" />
  </main>
</template>
