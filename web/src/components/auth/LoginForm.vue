<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { Building2, Loader2, Lock, Store, User } from "@lucide/vue";
import GoogleAuthButton from "@/components/auth/GoogleAuthButton.vue";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { useAuthStore } from "@/stores/auth";
import { ApiError, isMockMode } from "@/lib/api";

const props = defineProps<{
  initialHandle?: string;
}>();

const emit = defineEmits<{
  "switch-to-signup": [];
  "picker-change": [show: boolean];
}>();

const { t } = useI18n();
const router = useRouter();
const route = useRoute();
const auth = useAuthStore();

const handle = ref(props.initialHandle ?? "");
const password = ref("");
const loading = ref(false);
const error = ref("");
const showPicker = ref(false);
const capsLock = ref(false);

watch(
  () => props.initialHandle,
  (val) => {
    if (val) {
      handle.value = val;
    }
  },
);

watch(showPicker, (val) => {
  emit("picker-change", val);
});

const mockAccounts = computed(() => [
  { email: "owner@tunaique.app", label: t("auth.login.mockOwnerTwoBranches") },
  { email: "single@tunaique.app", label: t("auth.login.mockOwnerOneBranch") },
  { email: "siti@tunaique.app", label: t("auth.login.mockAdminOneBranch") },
  { email: "kasir@tunaique.app", label: t("auth.login.mockCashierDenied") },
]);

function redirectTarget() {
  const raw = route.query.redirect;
  if (typeof raw === "string" && raw.startsWith("/app")) {
    return raw;
  }
  return auth.defaultAppRoute;
}

function updateCapsLock(event: KeyboardEvent) {
  capsLock.value = event.getModifierState?.("CapsLock") ?? false;
}

async function finishLogin() {
  const eligible = auth.accessibleStores;

  if (eligible.length === 0) {
    const hasKasirOnly = auth.stores.length > 0;
    await auth.logout();
    error.value = hasKasirOnly ? t("auth.login.errorKasirOnly") : t("auth.login.errorNoStore");
    return;
  }

  if (eligible.length === 1) {
    auth.selectStore(eligible[0].id);
    await router.replace(redirectTarget());
    return;
  }

  showPicker.value = true;
}

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    await auth.login(handle.value.trim(), password.value);
    await finishLogin();
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = t("auth.login.errorGeneric");
    }
  } finally {
    loading.value = false;
  }
}

async function onGoogleCredential(idToken: string) {
  error.value = "";
  loading.value = true;
  try {
    await auth.loginWithGoogle(idToken);
    await finishLogin();
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = t("auth.login.errorGoogle");
    }
  } finally {
    loading.value = false;
  }
}

async function pickStore(storeId: string) {
  auth.selectStore(storeId);
  await router.replace(redirectTarget());
}

function fillMock(email: string) {
  handle.value = email;
  password.value = "password";
}
</script>

<template>
  <Transition
    mode="out-in"
    enter-active-class="motion-safe:transition motion-safe:duration-200 motion-safe:ease-out"
    enter-from-class="opacity-0 translate-y-1"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="motion-safe:transition motion-safe:duration-150 motion-safe:ease-in"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 -translate-y-1"
  >
    <!-- Step 2: Store Picker -->
    <div v-if="showPicker" key="picker" class="flex flex-col gap-2.5">
      <button
        v-if="auth.manageableStores.length > 1"
        type="button"
        class="flex w-full items-center gap-3 rounded-sm border border-primary/30 bg-primary-soft p-3.5 text-left transition-colors hover:bg-primary-soft/80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        @click="pickStore('all')"
      >
        <Building2 class="size-5 shrink-0 text-primary" aria-hidden="true" />
        <div class="min-w-0">
          <p class="text-sm font-semibold text-foreground">
            {{ t("auth.login.allBranchesTitle") }}
          </p>
          <p class="text-xs text-muted-foreground">
            {{ t("auth.login.allBranchesCount", { count: auth.manageableStores.length }) }}
          </p>
        </div>
      </button>

      <button
        v-for="store in auth.accessibleStores"
        :key="store.id"
        type="button"
        class="flex w-full items-center justify-between gap-3 rounded-sm border border-border bg-card p-3.5 text-left transition-colors hover:border-primary/50 hover:bg-muted/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        @click="pickStore(store.id)"
      >
        <span class="flex min-w-0 items-center gap-3">
          <Store class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <span class="truncate text-sm font-medium text-foreground">{{ store.name }}</span>
        </span>
        <Badge variant="muted" class="uppercase">{{ store.role }}</Badge>
      </button>

      <Button
        variant="subtle"
        size="inline"
        class="mt-2 w-full"
        @click="
          showPicker = false;
          auth.logout();
        "
      >
        {{ t("auth.login.useAnotherAccount") }}
      </Button>
    </div>

    <!-- Step 1: Login Form -->
    <form v-else key="form" class="flex flex-col gap-4" @submit.prevent="onSubmit">
      <Alert v-if="error" variant="destructive">
        {{ error }}
      </Alert>

      <Field v-slot="{ id }" :label="t('auth.login.handleLabel')">
        <Input
          :id="id"
          v-model="handle"
          :placeholder="t('auth.login.handlePlaceholder')"
          required
          autofocus
          autocomplete="username"
        >
          <template #prefix>
            <User class="size-4" />
          </template>
        </Input>
      </Field>

      <Field
        :label="t('auth.login.passwordLabel')"
        @keydown="updateCapsLock"
        @keyup="updateCapsLock"
      >
        <template #default="{ id }">
          <PasswordInput
            :id="id"
            v-model="password"
            :placeholder="t('auth.login.passwordPlaceholder')"
            required
            autocomplete="current-password"
          >
            <template #prefix>
              <Lock class="size-4" />
            </template>
          </PasswordInput>
        </template>
        <template v-if="capsLock" #hint>
          <p class="text-xs font-medium text-amber-600 dark:text-amber-400">
            {{ t("auth.login.capsLockOn") }}
          </p>
        </template>
      </Field>

      <Button type="submit" size="lg" class="w-full" :disabled="loading">
        <Loader2 v-if="loading" class="size-4 animate-spin" aria-hidden="true" />
        {{ loading ? t("auth.login.submitting") : t("auth.login.submit") }}
      </Button>

      <GoogleAuthButton mode="login" :disabled="loading" @credential="onGoogleCredential" />

      <div
        v-if="isMockMode"
        class="flex flex-col gap-2 rounded-sm border border-dashed border-border bg-muted/40 p-3 text-xs text-muted-foreground"
      >
        <p class="font-semibold text-foreground">{{ t("auth.login.mockModeTitle") }}</p>
        <div class="flex flex-wrap gap-1.5">
          <Button
            v-for="acct in mockAccounts"
            :key="acct.email"
            size="sm"
            :variant="handle === acct.email ? 'secondary' : 'outline'"
            :class="
              handle === acct.email
                ? 'border border-primary/50 bg-primary-soft text-foreground'
                : 'bg-background'
            "
            @click="fillMock(acct.email)"
          >
            <span class="font-mono">{{ acct.email }}</span>
            <span class="font-sans text-muted-foreground">({{ acct.label }})</span>
          </Button>
        </div>
      </div>

      <p class="text-center text-xs text-muted-foreground">
        {{ t("auth.login.noStorePrompt") }}
        <Button variant="link" size="inline" @click="emit('switch-to-signup')">
          {{ t("auth.login.tryFreeCta") }}
        </Button>
      </p>
    </form>
  </Transition>
</template>
