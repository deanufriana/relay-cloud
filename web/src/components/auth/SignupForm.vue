<script setup lang="ts">
import { reactive, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { CheckCircle2, Download, Loader2 } from "@lucide/vue";
import GoogleAuthButton from "@/components/auth/GoogleAuthButton.vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { ApiError, publicApi } from "@/lib/api";
import { useAuthStore } from "@/stores/auth";
import type { AuthResult, RegisterRequest } from "@/lib/types";

const emit = defineEmits<{
  "switch-to-login": [handle?: string];
}>();

const { t } = useI18n();
const router = useRouter();
const auth = useAuthStore();

const form = reactive({
  fullName: "",
  username: "",
  email: "",
  password: "",
  whatsapp: "",
  city: "",
  province: "",
});

const submitting = ref(false);
const globalError = ref("");
const fieldErrors = ref<Record<string, string>>({});
const created = ref<AuthResult | null>(null);

async function onGoogleCredential(idToken: string) {
  globalError.value = "";
  fieldErrors.value = {};
  submitting.value = true;
  try {
    await auth.loginWithGoogle(idToken);
    if (auth.accessibleStores.length === 1) {
      auth.selectStore(auth.accessibleStores[0].id);
      await router.replace(auth.defaultAppRoute);
      return;
    }
    emit("switch-to-login", auth.user?.email || undefined);
  } catch (err) {
    if (err instanceof ApiError) {
      globalError.value = err.message;
    } else {
      globalError.value = t("auth.signup.errorGoogle");
    }
  } finally {
    submitting.value = false;
  }
}

async function onSubmit() {
  globalError.value = "";
  fieldErrors.value = {};
  submitting.value = true;

  const payload: RegisterRequest = {
    store: {
      whatsapp: form.whatsapp.trim() || undefined,
      city: form.city.trim() || undefined,
      province: form.province.trim() || undefined,
      timezone: "Asia/Jakarta",
    },
    owner: {
      fullName: form.fullName.trim(),
      username: form.username.trim(),
      email: form.email.trim(),
      password: form.password,
    },
  };

  try {
    created.value = await publicApi<AuthResult>("/auth/register", {
      method: "POST",
      body: payload,
      idempotent: true,
    });
  } catch (err) {
    if (err instanceof ApiError) {
      globalError.value = err.message;
      fieldErrors.value = err.fieldErrorMap();
    } else {
      globalError.value = t("auth.signup.errorGeneric");
    }
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div v-if="created" class="space-y-5 rounded-xl border border-border bg-card p-6 shadow-xs">
    <div
      class="inline-flex h-11 w-11 items-center justify-center rounded-full bg-emerald-700 text-white"
    >
      <CheckCircle2 class="h-6 w-6" />
    </div>
    <div class="space-y-1">
      <h2 class="text-lg font-semibold text-foreground">{{ t("auth.signup.successTitle") }}</h2>
      <i18n-t keypath="auth.signup.successBody" tag="p" class="text-sm text-muted-foreground">
        <template #name>
          <span class="font-medium text-foreground">{{ created.user.fullName }}</span>
        </template>
      </i18n-t>
    </div>
    <div class="flex flex-col gap-2.5 sm:flex-row">
      <Button
        class="flex-1"
        size="lg"
        @click="emit('switch-to-login', created.user.email || form.username)"
      >
        {{ t("auth.signup.signInNow") }}
      </Button>
      <RouterLink to="/download" class="flex-1">
        <Button variant="outline" class="w-full" size="lg">
          <Download class="h-4 w-4" />
          {{ t("auth.signup.downloadPos") }}
        </Button>
      </RouterLink>
    </div>
  </div>

  <form v-else class="space-y-4" @submit.prevent="onSubmit">
    <Alert v-if="globalError" variant="destructive">
      {{ globalError }}
    </Alert>

    <div class="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
      <Field
        v-slot="{ id, invalid, describedBy }"
        :label="t('auth.signup.fullNameLabel')"
        :error="fieldErrors['owner.fullName']"
        class="sm:col-span-2"
      >
        <Input
          :id="id"
          v-model="form.fullName"
          :aria-invalid="invalid"
          :aria-describedby="describedBy"
          :placeholder="t('auth.signup.fullNamePlaceholder')"
          required
          autofocus
          autocomplete="name"
        />
      </Field>

      <Field
        v-slot="{ id, invalid, describedBy }"
        :label="t('auth.signup.usernameLabel')"
        :error="fieldErrors['owner.username']"
      >
        <Input
          :id="id"
          v-model="form.username"
          :aria-invalid="invalid"
          :aria-describedby="describedBy"
          :placeholder="t('auth.signup.usernamePlaceholder')"
          required
          autocomplete="username"
        />
      </Field>

      <Field
        v-slot="{ id, invalid, describedBy }"
        :label="t('auth.signup.emailLabel')"
        :error="fieldErrors['owner.email']"
      >
        <Input
          :id="id"
          v-model="form.email"
          :aria-invalid="invalid"
          :aria-describedby="describedBy"
          type="email"
          :placeholder="t('auth.signup.emailPlaceholder')"
          required
          autocomplete="email"
        />
      </Field>

      <Field
        :label="t('auth.signup.passwordLabel')"
        :error="fieldErrors['owner.password']"
        class="sm:col-span-2"
      >
        <template #default="{ id, invalid, describedBy }">
          <PasswordInput
            :id="id"
            v-model="form.password"
            :aria-invalid="invalid"
            :aria-describedby="describedBy"
            :placeholder="t('auth.signup.passwordPlaceholder')"
            required
            autocomplete="new-password"
          />
        </template>
        <template v-if="form.password.length > 0" #hint>
          <p
            :class="[
              'text-xs',
              form.password.length >= 8
                ? 'text-emerald-700 dark:text-emerald-400'
                : 'text-muted-foreground',
            ]"
          >
            {{
              form.password.length >= 8
                ? t("auth.signup.passwordValid")
                : t("auth.signup.passwordCount", { count: form.password.length })
            }}
          </p>
        </template>
      </Field>

      <Field v-slot="{ id }" :label="t('auth.signup.whatsappLabel')" class="sm:col-span-2">
        <Input
          :id="id"
          v-model="form.whatsapp"
          type="tel"
          :placeholder="t('auth.signup.whatsappPlaceholder')"
        />
      </Field>

      <Field v-slot="{ id }" :label="t('auth.signup.cityLabel')">
        <Input :id="id" v-model="form.city" :placeholder="t('auth.signup.cityPlaceholder')" />
      </Field>

      <Field v-slot="{ id }" :label="t('auth.signup.provinceLabel')">
        <Input
          :id="id"
          v-model="form.province"
          :placeholder="t('auth.signup.provincePlaceholder')"
        />
      </Field>
    </div>

    <Button type="submit" size="lg" class="w-full" :disabled="submitting">
      <Loader2 v-if="submitting" class="size-4 animate-spin" aria-hidden="true" />
      {{ submitting ? t("auth.signup.submitting") : t("auth.signup.submit") }}
    </Button>

    <GoogleAuthButton mode="signup" :disabled="submitting" @credential="onGoogleCredential" />

    <p class="text-center text-xs text-muted-foreground">
      {{ t("auth.signup.haveAccountPrompt") }}
      <Button variant="link" size="inline" @click="emit('switch-to-login')">
        {{ t("auth.signup.signInOwnerConsole") }}
      </Button>
    </p>
  </form>
</template>
