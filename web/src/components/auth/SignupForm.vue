<script setup lang="ts">
import { reactive, ref } from "vue";
import { RouterLink } from "vue-router";
import { AlertCircle, CheckCircle2, Download, Loader2 } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { ApiError, publicApi } from "@/lib/api";
import type { AuthResult, RegisterRequest } from "@/lib/types";

const emit = defineEmits<{
  "switch-to-login": [handle?: string];
}>();

const form = reactive({
  fullName: "",
  username: "",
  email: "",
  password: "",
  whatsapp: "",
  storeName: "",
  city: "",
  province: "",
});

const submitting = ref(false);
const globalError = ref("");
const fieldErrors = ref<Record<string, string>>({});
const created = ref<AuthResult | null>(null);

async function onSubmit() {
  globalError.value = "";
  fieldErrors.value = {};
  submitting.value = true;

  const payload: RegisterRequest = {
    store: {
      name: form.storeName.trim(),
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
        <span class="font-medium text-foreground">{{ created.user.fullName }}</span> dan toko
        <span class="font-medium text-foreground">{{ created.stores[0]?.name }}</span>
        telah berhasil dibuat dengan masa uji coba 30 hari.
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
    <div
      v-if="globalError"
      role="alert"
      class="flex items-start gap-2 rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2.5 text-sm text-destructive"
    >
      <AlertCircle class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <span>{{ globalError }}</span>
    </div>

    <div class="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
      <div class="space-y-1 sm:col-span-2">
        <label for="fullName" class="text-xs font-medium text-foreground">Nama Owner *</label>
        <Input
          id="fullName"
          v-model="form.fullName"
          placeholder="Budi Santoso"
          required
          autofocus
          autocomplete="name"
        />
        <p v-if="fieldErrors['owner.fullName']" class="text-xs text-destructive">
          {{ fieldErrors["owner.fullName"] }}
        </p>
      </div>

      <div class="space-y-1">
        <label for="username" class="text-xs font-medium text-foreground">Username *</label>
        <Input
          id="username"
          v-model="form.username"
          placeholder="budisantoso"
          required
          autocomplete="username"
        />
        <p v-if="fieldErrors['owner.username']" class="text-xs text-destructive">
          {{ fieldErrors["owner.username"] }}
        </p>
      </div>

      <div class="space-y-1">
        <label for="email" class="text-xs font-medium text-foreground">Email *</label>
        <Input
          id="email"
          v-model="form.email"
          type="email"
          placeholder="budi@toko.id"
          required
          autocomplete="email"
        />
        <p v-if="fieldErrors['owner.email']" class="text-xs text-destructive">
          {{ fieldErrors["owner.email"] }}
        </p>
      </div>

      <div class="space-y-1 sm:col-span-2">
        <label for="signup-password" class="text-xs font-medium text-foreground">Password *</label>
        <PasswordInput
          id="signup-password"
          v-model="form.password"
          placeholder="Minimal 8 karakter"
          required
          autocomplete="new-password"
        />
        <p
          v-if="form.password.length > 0"
          :class="[
            'text-[11px]',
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
        <p v-if="fieldErrors['owner.password']" class="text-xs text-destructive">
          {{ fieldErrors["owner.password"] }}
        </p>
      </div>

      <div class="space-y-1">
        <label for="storeName" class="text-xs font-medium text-foreground">Nama Toko *</label>
        <Input id="storeName" v-model="form.storeName" placeholder="Kopi Nusantara" required />
        <p v-if="fieldErrors['store.name']" class="text-xs text-destructive">
          {{ fieldErrors["store.name"] }}
        </p>
      </div>

      <div class="space-y-1">
        <label for="whatsapp" class="text-xs font-medium text-foreground">No. WhatsApp</label>
        <Input id="whatsapp" v-model="form.whatsapp" type="tel" placeholder="0812xxxxxxxx" />
      </div>

      <div class="space-y-1">
        <label for="city" class="text-xs font-medium text-foreground">Kota</label>
        <Input id="city" v-model="form.city" placeholder="Jakarta Selatan" />
      </div>

      <div class="space-y-1">
        <label for="province" class="text-xs font-medium text-foreground">Provinsi</label>
        <Input id="province" v-model="form.province" placeholder="DKI Jakarta" />
      </div>
    </div>

    <Button type="submit" size="lg" class="w-full" :disabled="submitting">
      <Loader2 v-if="submitting" class="size-4 animate-spin" aria-hidden="true" />
      {{ submitting ? "Membuat toko..." : "Aktifkan Uji Coba 30 Hari" }}
    </Button>

    <p class="text-center text-xs text-muted-foreground">
      Sudah punya akun?
      <button
        type="button"
        class="font-medium text-primary hover:underline"
        @click="emit('switch-to-login')"
      >
        Masuk ke Owner Console
      </button>
    </p>
  </form>
</template>
