<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { Lock } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import { Card, CardContent } from "@/components/ui/card";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { Separator } from "@/components/ui/separator";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { useOpsAuthStore } from "@/stores/opsAuth";
import { isMockMode } from "@/lib/api";
import { loadGoogleIdentity } from "@/lib/google";

const { locale, t } = useI18n();
const router = useRouter();
const opsAuth = useOpsAuthStore();

const handle = ref("");
const password = ref("");
const loading = ref(false);
const error = ref("");
const googleClientId = ref("");
const googleButtonEl = ref<HTMLElement | null>(null);

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    const ok = await opsAuth.login(handle.value.trim(), password.value);
    if (!ok) {
      error.value = t("ops.login.errorInvalid");
      return;
    }
    await router.replace("/internal/ops/tenants");
  } finally {
    loading.value = false;
  }
}

async function onGoogleCredential(idToken: string) {
  error.value = "";
  loading.value = true;
  try {
    const ok = await opsAuth.loginWithGoogle(idToken);
    if (!ok) {
      error.value = t("ops.login.errorGoogleDenied");
      return;
    }
    await router.replace("/internal/ops/tenants");
  } finally {
    loading.value = false;
  }
}

async function renderGoogleButton() {
  if (isMockMode || !googleClientId.value || !googleButtonEl.value) return;

  try {
    const accounts = await loadGoogleIdentity();
    accounts.id.initialize({
      client_id: googleClientId.value,
      callback: (res) => {
        if (res.credential) {
          void onGoogleCredential(res.credential);
        }
      },
    });
    googleButtonEl.value.innerHTML = "";
    accounts.id.renderButton(googleButtonEl.value, {
      theme: "outline",
      size: "large",
      text: "continue_with",
      shape: "rectangular",
      width: Math.min(320, googleButtonEl.value.clientWidth || 320),
      locale: locale.value === "en" ? "en" : "id",
    });
  } catch {
    googleClientId.value = "";
  }
}

watch(locale, () => {
  void renderGoogleButton();
});

onMounted(async () => {
  if (isMockMode) return;
  const cfg = await opsAuth.fetchAuthConfig();
  const envClientId = (import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined)?.trim() ?? "";
  const clientId = cfg.googleClientId || envClientId;
  if (!clientId) return;

  googleClientId.value = clientId;
  await nextTick();
  await renderGoogleButton();
});
</script>

<template>
  <main class="relative min-h-screen flex items-center justify-center bg-background px-4 py-12">
    <div class="absolute right-4 top-4 flex items-center gap-1">
      <LocaleToggle />
      <ThemeToggle />
    </div>
    <Card class="w-full max-w-sm">
      <CardContent class="space-y-6">
        <div class="flex flex-col items-center text-center gap-2">
          <div
            class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-foreground text-background"
          >
            <Lock class="h-4 w-4" />
          </div>
          <h1 class="text-lg font-semibold tracking-tight text-foreground">
            {{ t("ops.login.title") }}
          </h1>
        </div>

        <form class="space-y-4" @submit.prevent="onSubmit">
          <Alert v-if="error" variant="destructive">
            {{ error }}
          </Alert>

          <Field v-slot="{ id }" :label="t('ops.login.handleLabel')">
            <Input :id="id" v-model="handle" required autocomplete="username" />
          </Field>

          <Field v-slot="{ id }" :label="t('ops.login.passwordLabel')">
            <PasswordInput :id="id" v-model="password" required autocomplete="current-password" />
          </Field>

          <p class="text-xs text-muted-foreground">
            {{ t("ops.login.mfaHint") }}
          </p>

          <Button type="submit" class="w-full" :disabled="loading">
            {{ loading ? t("ops.login.submitting") : t("ops.login.submit") }}
          </Button>

          <div v-if="googleClientId" class="flex flex-col gap-3">
            <div class="relative flex items-center gap-3 text-xs text-muted-foreground">
              <Separator class="flex-1" />
              <span>{{ t("ops.login.or") }}</span>
              <Separator class="flex-1" />
            </div>
            <div ref="googleButtonEl" class="flex w-full justify-center" />
          </div>

          <div
            v-if="isMockMode"
            class="rounded-sm border border-dashed border-border bg-muted/40 p-2.5 text-xs text-muted-foreground font-mono"
          >
            {{ t("ops.login.mockHint") }}
          </div>
        </form>
      </CardContent>
    </Card>
  </main>
</template>
