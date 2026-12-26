<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { ArrowLeft, Store } from "@lucide/vue";
import LoginForm from "@/components/auth/LoginForm.vue";
import SignupForm from "@/components/auth/SignupForm.vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";

const route = useRoute();
const router = useRouter();

const mode = computed<"login" | "signup">(() => (route.path === "/signup" ? "signup" : "login"));
const prefillHandle = ref("");
const showingPicker = ref(false);

const previewBranches = [
  { name: "Cabang Sudirman", meta: "2 terminal aktif", amount: "Rp 8.420.000" },
  { name: "Cabang Kemang", meta: "1 terminal aktif", amount: "Rp 5.830.000" },
] as const;

const heading = computed(() => {
  if (mode.value === "signup") return "Coba Gratis 30 Hari";
  return showingPicker.value ? "Pilih Toko" : "Masuk ke RelayPOS";
});

const subtitle = computed(() => {
  if (mode.value === "signup") {
    return "Buat akun owner dan toko pertama Anda. Tanpa kartu kredit.";
  }
  return showingPicker.value
    ? "Pilih cabang yang ingin Anda operasikan atau lihat ringkasan semua cabang."
    : "Pantau omzet, kelola stok, dan atur toko langsung dari browser.";
});

function switchMode(next: "login" | "signup", handle?: string) {
  if (handle) {
    prefillHandle.value = handle;
  }
  if (next === "signup") {
    showingPicker.value = false;
  }
  const target = next === "signup" ? "/signup" : "/login";
  if (route.path !== target) {
    void router.replace({ path: target, query: next === "login" ? route.query : undefined });
  }
}
</script>

<template>
  <main class="grid min-h-screen bg-background text-foreground lg:grid-cols-12">
    <!-- Left Column: Unified Auth Shell -->
    <section class="flex flex-col justify-between px-6 py-6 sm:px-10 lg:col-span-5 lg:px-12">
      <div class="flex items-center justify-between gap-4">
        <RouterLink
          to="/"
          class="rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <BrandLogo />
        </RouterLink>
        <ThemeToggle />
      </div>

      <div
        :class="[
          'mx-auto my-auto w-full py-8 space-y-5',
          mode === 'signup' ? 'max-w-md' : 'max-w-sm',
        ]"
      >
        <!-- Mode Switcher -->
        <div
          v-if="!showingPicker"
          role="tablist"
          aria-label="Pilih masuk atau daftar"
          class="grid grid-cols-2 rounded-sm border border-border bg-muted/40 p-0.5 text-xs font-medium"
        >
          <button
            type="button"
            role="tab"
            :aria-selected="mode === 'login'"
            :class="[
              'rounded-sm py-1.5 transition-colors',
              mode === 'login'
                ? 'bg-background text-foreground shadow-2xs'
                : 'text-muted-foreground hover:text-foreground',
            ]"
            @click="switchMode('login')"
          >
            Masuk
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="mode === 'signup'"
            :class="[
              'rounded-sm py-1.5 transition-colors',
              mode === 'signup'
                ? 'bg-background text-foreground shadow-2xs'
                : 'text-muted-foreground hover:text-foreground',
            ]"
            @click="switchMode('signup')"
          >
            Daftar
          </button>
        </div>

        <div class="space-y-1.5">
          <h1 class="text-2xl font-semibold tracking-tight text-foreground">{{ heading }}</h1>
          <p class="text-sm text-muted-foreground">{{ subtitle }}</p>
        </div>

        <LoginForm
          v-if="mode === 'login'"
          :initial-handle="prefillHandle"
          @switch-to-signup="switchMode('signup')"
          @picker-change="showingPicker = $event"
        />
        <SignupForm v-else @switch-to-login="(h) => switchMode('login', h)" />
      </div>

      <div class="flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1.5 transition-colors hover:text-foreground"
        >
          <ArrowLeft class="h-3.5 w-3.5" />
          Kembali ke beranda
        </RouterLink>
        <span>Tanpa kartu kredit</span>
      </div>
    </section>

    <!-- Right Column: Owner Console Showcase -->
    <aside
      class="relative hidden flex-col justify-between overflow-hidden border-l border-border bg-surface-subtle p-12 lg:col-span-7 lg:flex"
    >
      <div
        aria-hidden="true"
        class="pointer-events-none absolute inset-0 bg-[radial-gradient(var(--border)_1px,transparent_1px)] bg-[size:22px_22px] [mask-image:radial-gradient(ellipse_80%_75%_at_50%_50%,black_45%,transparent_100%)]"
      />

      <p
        class="relative z-10 font-mono text-xs font-medium uppercase tracking-wider text-muted-foreground"
      >
        Owner Web Console
      </p>

      <div
        class="relative z-10 mx-auto w-full max-w-lg space-y-5 rounded-2xl border border-border-subtle bg-surface-elevated p-6 shadow-lg"
      >
        <div class="flex items-center justify-between gap-3">
          <div class="min-w-0">
            <p class="truncate text-sm font-semibold text-foreground">Kopi Senja</p>
            <p class="text-xs text-muted-foreground">Ringkasan Semua Cabang</p>
          </div>
          <StatusBadge status="synced" />
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div class="space-y-1 rounded-lg border border-border bg-background p-3">
            <p class="text-[11px] text-muted-foreground">Omzet Hari Ini</p>
            <p class="font-mono text-base font-bold tabular-nums text-foreground">Rp 14,2 jt</p>
          </div>
          <div class="space-y-1 rounded-lg border border-border bg-background p-3">
            <p class="text-[11px] text-muted-foreground">Transaksi</p>
            <p class="font-mono text-base font-bold tabular-nums text-foreground">312</p>
          </div>
          <div class="space-y-1 rounded-lg border border-border bg-background p-3">
            <p class="text-[11px] text-muted-foreground">Terminal</p>
            <p class="font-mono text-base font-bold tabular-nums text-foreground">3/3 Aktif</p>
          </div>
        </div>

        <div class="divide-y divide-border rounded-lg border border-border bg-background">
          <div
            v-for="branch in previewBranches"
            :key="branch.name"
            class="flex items-center justify-between gap-3 px-4 py-3"
          >
            <div class="flex min-w-0 items-center gap-2.5">
              <Store class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-foreground">{{ branch.name }}</p>
                <p class="text-[11px] text-muted-foreground">{{ branch.meta }}</p>
              </div>
            </div>
            <span class="font-mono text-sm font-semibold tabular-nums text-foreground">
              {{ branch.amount }}
            </span>
          </div>
        </div>
      </div>

      <p class="relative z-10 text-xs text-muted-foreground">
        Laporan omzet real-time · Kontrol akses staf · Kelola semua cabang
      </p>
    </aside>
  </main>
</template>
