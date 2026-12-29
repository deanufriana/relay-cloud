<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import Button from "@/components/ui/Button.vue";
import { isMockMode } from "@/lib/api";
import { loadGoogleIdentity } from "@/lib/google";
import { useAuthStore } from "@/stores/auth";

const props = withDefaults(
  defineProps<{
    mode?: "login" | "signup";
    disabled?: boolean;
  }>(),
  {
    mode: "login",
    disabled: false,
  },
);

const emit = defineEmits<{
  credential: [idToken: string];
}>();

const { locale, t } = useI18n();
const auth = useAuthStore();
const clientId = ref("");
const buttonEl = ref<HTMLElement | null>(null);

async function renderGoogleButton() {
  if (isMockMode || !clientId.value || !buttonEl.value) return;

  try {
    const accounts = await loadGoogleIdentity();
    accounts.id.initialize({
      client_id: clientId.value,
      callback: (res) => {
        if (res.credential) {
          emit("credential", res.credential);
        }
      },
    });
    const isDark = document.documentElement.classList.contains("dark");
    buttonEl.value.innerHTML = "";
    accounts.id.renderButton(buttonEl.value, {
      theme: isDark ? "filled_black" : "outline",
      size: "large",
      text: props.mode === "signup" ? "signup_with" : "continue_with",
      shape: "rectangular",
      width: Math.min(360, buttonEl.value.clientWidth || 320),
      locale: locale.value === "en" ? "en" : "id",
    });
  } catch {
    // Keep standard email/password auth usable if Google's script is blocked or offline.
    clientId.value = "";
  }
}

watch(locale, () => {
  void renderGoogleButton();
});

onMounted(async () => {
  if (isMockMode) {
    clientId.value = "mock-google-client-id";
    return;
  }
  const cfg = await auth.fetchAuthConfig();
  const envClientId = (import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined)?.trim() ?? "";
  const resolved = cfg.googleClientId || envClientId;
  if (!resolved) return;

  clientId.value = resolved;
  await nextTick();
  await renderGoogleButton();
});
</script>

<template>
  <div v-if="clientId" class="flex flex-col gap-3">
    <div class="relative flex items-center gap-3 text-xs text-muted-foreground">
      <div class="h-px flex-1 bg-border" />
      <span>{{ t("auth.google.or") }}</span>
      <div class="h-px flex-1 bg-border" />
    </div>
    <Button
      v-if="isMockMode"
      type="button"
      variant="outline"
      size="lg"
      class="w-full"
      :disabled="disabled"
      @click="emit('credential', 'mock-google-id-token')"
    >
      {{ mode === "signup" ? t("auth.google.mockSignup") : t("auth.google.mockLogin") }}
    </Button>
    <div v-else ref="buttonEl" class="flex w-full justify-center" style="color-scheme: light" />
  </div>
</template>
