<script setup lang="ts">
import { reactive, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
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
      globalError.value = "Gagal daftar dengan Google. Periksa koneksi Anda.";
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
      globalError.value = "Gagal menghubungi server. Coba beberapa saat lagi.";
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
      <h2 class="text-lg font-semibold text-foreground">Toko Anda siap digunakan!</h2>
      <p class="text-sm text-muted-foreground">
        Akun owner
        <span class="font-medium text-foreground">{{ created.user.fullName }}</span>
        telah berhasil dibuat dengan masa uji coba 30 hari. Anda dapat mengatur nama toko setelah
        masuk ke dashboard.
      </p>
    </div>
    <div class="flex flex-col gap-2.5 sm:flex-row">
      <Button
        class="flex-1"
        size="lg"
        @click="emit('switch-to-login', created.user.email || form.username)"
      >
        Masuk Sekarang
      </Button>
      <RouterLink to="/download" class="flex-1">
        <Button variant="outline" class="w-full" size="lg">
          <Download class="h-4 w-4" />
          Unduh Kasir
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
        label="Nama Owner *"
        :error="fieldErrors['owner.fullName']"
        class="sm:col-span-2"
      >
        <Input
          :id="id"
          v-model="form.fullName"
          :aria-invalid="invalid"
          :aria-describedby="describedBy"
          placeholder="Budi Santoso"
          required
          autofocus
          autocomplete="name"
        />
      </Field>

      <Field
        v-slot="{ id, invalid, describedBy }"
        label="Username *"
        :error="fieldErrors['owner.username']"
      >
        <Input
          :id="id"
          v-model="form.username"
          :aria-invalid="invalid"
          :aria-describedby="describedBy"
          placeholder="budisantoso"
          required
          autocomplete="username"
        />
      </Field>

      <Field
        v-slot="{ id, invalid, describedBy }"
        label="Email *"
        :error="fieldErrors['owner.email']"
      >
        <Input
          :id="id"
          v-model="form.email"
          :aria-invalid="invalid"
          :aria-describedby="describedBy"
          type="email"
          placeholder="budi@toko.id"
          required
          autocomplete="email"
        />
      </Field>

      <Field label="Password *" :error="fieldErrors['owner.password']" class="sm:col-span-2">
        <template #default="{ id, invalid, describedBy }">
          <PasswordInput
            :id="id"
            v-model="form.password"
            :aria-invalid="invalid"
            :aria-describedby="describedBy"
            placeholder="Minimal 8 karakter"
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
                ? "✓ Panjang password sudah memenuhi minimal 8 karakter"
                : `${form.password.length}/8 karakter`
            }}
          </p>
        </template>
      </Field>

      <Field v-slot="{ id }" label="No. WhatsApp" class="sm:col-span-2">
        <Input :id="id" v-model="form.whatsapp" type="tel" placeholder="0812xxxxxxxx" />
      </Field>

      <Field v-slot="{ id }" label="Kota">
        <Input :id="id" v-model="form.city" placeholder="Jakarta Selatan" />
      </Field>

      <Field v-slot="{ id }" label="Provinsi">
        <Input :id="id" v-model="form.province" placeholder="DKI Jakarta" />
      </Field>
    </div>

    <Button type="submit" size="lg" class="w-full" :disabled="submitting">
      <Loader2 v-if="submitting" class="size-4 animate-spin" aria-hidden="true" />
      {{ submitting ? "Membuat toko..." : "Aktifkan Uji Coba 30 Hari" }}
    </Button>

    <GoogleAuthButton mode="signup" :disabled="submitting" @credential="onGoogleCredential" />

    <p class="text-center text-xs text-muted-foreground">
      Sudah punya akun?
      <Button variant="link" size="inline" @click="emit('switch-to-login')">
        Masuk ke Owner Console
      </Button>
    </p>
  </form>
</template>
