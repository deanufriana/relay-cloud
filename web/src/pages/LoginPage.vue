<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { ArrowLeft, Building2, Store } from "@lucide/vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { useAuthStore } from "@/stores/auth";
import { ApiError, isMockMode } from "@/lib/api";

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();

const handle = ref("");
const password = ref("");
const loading = ref(false);
const error = ref("");
const showPicker = ref(false);

function redirectTarget() {
  const raw = route.query.redirect;
  if (typeof raw === "string" && raw.startsWith("/app")) {
    const adminOnly = ["/app/reports", "/app/staff", "/app/settings", "/app/branches"];
    if (!auth.hasMinRole("admin") && adminOnly.some((p) => raw.startsWith(p))) {
      return auth.defaultAppRoute;
    }
    return raw;
  }
  return auth.defaultAppRoute;
}

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    await auth.login(handle.value.trim(), password.value);
    const eligible = auth.accessibleStores;

    if (eligible.length === 0) {
      await auth.logout();
      error.value = "Akun ini belum terhubung ke toko aktif mana pun. Hubungi pemilik toko Anda.";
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
</script>

<template>
  <main class="min-h-screen flex flex-col items-center justify-center bg-background px-4 py-12">
    <div class="w-full max-w-md rounded-xl border border-border bg-card p-8 shadow-sm space-y-6">
      <div class="flex flex-col items-center text-center gap-2">
        <BrandLogo />
        <h1 class="text-xl font-semibold tracking-tight text-foreground mt-1">
          {{ showPicker ? "Pilih Toko" : "Masuk ke RelayPOS" }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{
            showPicker
              ? "Pilih cabang yang ingin Anda operasikan atau lihat ringkasan semua cabang."
              : "Operasikan kasir, pantau omzet, kelola stok, dan atur toko langsung dari browser."
          }}
        </p>
      </div>

      <!-- Step 2: Store Picker -->
      <div v-if="showPicker" class="space-y-2.5">
        <button
          v-if="auth.manageableStores.length > 1"
          type="button"
          class="flex w-full items-center gap-3 rounded-sm border border-primary/30 bg-primary-soft p-3.5 text-left hover:bg-primary-soft/80 transition-colors"
          @click="pickStore('all')"
        >
          <Building2 class="h-5 w-5 text-primary shrink-0" />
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
          class="flex w-full items-center justify-between gap-3 rounded-sm border border-border bg-background p-3.5 text-left hover:border-primary/50 hover:bg-muted/40 transition-colors"
          @click="pickStore(store.id)"
        >
          <span class="flex items-center gap-3 min-w-0">
            <Store class="h-4 w-4 text-muted-foreground shrink-0" />
            <span class="truncate text-sm font-medium text-foreground">{{ store.name }}</span>
          </span>
          <span
            class="rounded-full bg-muted px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground uppercase"
          >
            {{ store.role }}
          </span>
        </button>

        <button
          type="button"
          class="mt-2 w-full text-center text-xs text-muted-foreground hover:text-foreground"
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
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2.5 text-sm text-destructive"
        >
          {{ error }}
        </div>

        <div class="space-y-1.5">
          <label for="handle" class="text-xs font-medium text-foreground"
            >Username atau Email</label
          >
          <Input
            id="handle"
            v-model="handle"
            placeholder="owner@toko.id"
            required
            autocomplete="username"
          />
        </div>

        <div class="space-y-1.5">
          <label for="password" class="text-xs font-medium text-foreground">Password</label>
          <PasswordInput
            id="password"
            v-model="password"
            placeholder="Masukkan password"
            required
            autocomplete="current-password"
          />
        </div>

        <Button type="submit" size="lg" class="w-full" :disabled="loading">
          {{ loading ? "Memverifikasi..." : "Masuk" }}
        </Button>

        <div
          v-if="isMockMode"
          class="rounded-sm border border-dashed border-border bg-muted/40 p-3 text-[11px] text-muted-foreground space-y-1"
        >
          <p class="font-semibold text-foreground">Mode Mock Aktif (password bebas):</p>
          <p class="font-mono">owner@relaypos.id → owner, 2 cabang</p>
          <p class="font-mono">single@relaypos.id → owner, 1 cabang</p>
          <p class="font-mono">siti@relaypos.id → admin, 1 cabang</p>
          <p class="font-mono">kasir@relaypos.id → kasir, POS &amp; transaksi</p>
        </div>
      </form>

      <div class="border-t border-border pt-4 text-center">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft class="h-3.5 w-3.5" />
          Kembali ke beranda
        </RouterLink>
      </div>
    </div>
  </main>
</template>
