<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { AlertCircle, Building2, Loader2, Lock, Store, User } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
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

const mockAccounts = [
  { email: "owner@tunaique.app", label: "owner · 2 cabang" },
  { email: "single@tunaique.app", label: "owner · 1 cabang" },
  { email: "siti@tunaique.app", label: "admin · 1 cabang" },
  { email: "kasir@tunaique.app", label: "kasir · ditolak (khusus desktop)" },
] as const;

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

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    await auth.login(handle.value.trim(), password.value);
    const eligible = auth.accessibleStores;

    if (eligible.length === 0) {
      const hasKasirOnly = auth.stores.length > 0;
      await auth.logout();
      error.value = hasKasirOnly
        ? "Portal web hanya untuk Admin dan Owner. Akun kasir silakan masuk melalui aplikasi desktop Tunaique."
        : "Akun ini belum terhubung ke toko aktif mana pun. Hubungi pemilik toko Anda.";
      return;
    }

    if (eligible.length === 1) {
      auth.selectStore(eligible[0].id);
      await router.replace(redirectTarget());
      return;
    }

    showPicker.value = true;
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = "Gagal masuk. Periksa koneksi Anda.";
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
  <!-- Step 2: Store Picker -->
  <div v-if="showPicker" class="space-y-2.5">
    <button
      v-if="auth.manageableStores.length > 1"
      type="button"
      class="flex w-full items-center gap-3 rounded-sm border border-primary/30 bg-primary-soft p-3.5 text-left transition-colors hover:bg-primary-soft/80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      @click="pickStore('all')"
    >
      <Building2 class="h-5 w-5 shrink-0 text-primary" />
      <div class="min-w-0">
        <p class="text-sm font-semibold text-foreground">Ringkasan Semua Cabang</p>
        <p class="text-xs text-muted-foreground">
          {{ auth.manageableStores.length }} toko terdaftar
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
        <Store class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span class="truncate text-sm font-medium text-foreground">{{ store.name }}</span>
      </span>
      <span
        class="rounded-full bg-muted px-2.5 py-0.5 text-[11px] font-medium uppercase text-muted-foreground"
      >
        {{ store.role }}
      </span>
    </button>

    <button
      type="button"
      class="mt-2 w-full text-center text-xs text-muted-foreground transition-colors hover:text-foreground"
      @click="
        showPicker = false;
        auth.logout();
      "
    >
      Gunakan akun lain
    </button>
  </div>

  <!-- Step 1: Login Form -->
  <form v-else class="space-y-4" @submit.prevent="onSubmit">
    <div
      v-if="error"
      role="alert"
      class="flex items-start gap-2 rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2.5 text-sm text-destructive"
    >
      <AlertCircle class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <span>{{ error }}</span>
    </div>

    <div class="space-y-1.5">
      <label for="handle" class="text-xs font-medium text-foreground">Username atau Email</label>
      <div class="relative">
        <User
          class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          aria-hidden="true"
        />
        <Input
          id="handle"
          v-model="handle"
          placeholder="owner@toko.id"
          class="pl-9"
          required
          autofocus
          autocomplete="username"
        />
      </div>
    </div>

    <div class="space-y-1.5" @keydown="updateCapsLock" @keyup="updateCapsLock">
      <label for="password" class="text-xs font-medium text-foreground">Password</label>
      <div class="relative">
        <Lock
          class="pointer-events-none absolute left-3 top-1/2 z-10 size-4 -translate-y-1/2 text-muted-foreground"
          aria-hidden="true"
        />
        <PasswordInput
          id="password"
          v-model="password"
          placeholder="Masukkan password"
          class="pl-9"
          required
          autocomplete="current-password"
        />
      </div>
      <p v-if="capsLock" class="text-[11px] font-medium text-amber-600 dark:text-amber-400">
        Caps Lock aktif
      </p>
    </div>

    <Button type="submit" size="lg" class="w-full" :disabled="loading">
      <Loader2 v-if="loading" class="size-4 animate-spin" aria-hidden="true" />
      {{ loading ? "Memverifikasi..." : "Masuk" }}
    </Button>

    <div
      v-if="isMockMode"
      class="space-y-2 rounded-sm border border-dashed border-border bg-muted/40 p-3 text-[11px] text-muted-foreground"
    >
      <p class="font-semibold text-foreground">Mode Mock Aktif (klik untuk isi otomatis):</p>
      <div class="flex flex-wrap gap-1.5">
        <button
          v-for="acct in mockAccounts"
          :key="acct.email"
          type="button"
          class="rounded-sm border border-border bg-background px-2 py-1 text-left font-mono text-[11px] text-foreground transition-colors hover:bg-muted"
          @click="fillMock(acct.email)"
        >
          <span>{{ acct.email }}</span>
          <span class="ml-1 font-sans text-muted-foreground">({{ acct.label }})</span>
        </button>
      </div>
    </div>

    <p class="text-center text-xs text-muted-foreground">
      Belum punya toko?
      <button
        type="button"
        class="font-medium text-primary hover:underline"
        @click="emit('switch-to-signup')"
      >
        Coba gratis 30 hari
      </button>
    </p>
  </form>
</template>
