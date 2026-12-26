<script setup lang="ts">
import { computed, provide, ref, watch } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  BarChart3,
  LayoutDashboard,
  LogOut,
  Menu,
  Package,
  ReceiptText,
  Settings,
  ShoppingCart,
  Store,
  Tags,
  UserCircle,
  Users,
  X,
} from "@lucide/vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { useAuthStore } from "@/stores/auth";
import type { Role } from "@/lib/types";

const auth = useAuthStore();
const router = useRouter();
const route = useRoute();

const mobileSidebarOpen = ref(false);
const periodDays = ref<1 | 7 | 30>(7);
provide("ownerPeriodDays", periodDays);

interface NavItem {
  label: string;
  to: string;
  icon: typeof LayoutDashboard;
  minRole: Role;
}

const allNavItems: NavItem[] = [
  { label: "Kasir / POS", to: "/app/pos", icon: ShoppingCart, minRole: "kasir" },
  { label: "Transaksi", to: "/app/transactions", icon: ReceiptText, minRole: "kasir" },
  { label: "Overview", to: "/app/overview", icon: LayoutDashboard, minRole: "kasir" },
  { label: "Produk & Stok", to: "/app/products", icon: Package, minRole: "kasir" },
  { label: "Kategori & Satuan", to: "/app/catalogue", icon: Tags, minRole: "kasir" },
  { label: "Laporan", to: "/app/reports", icon: BarChart3, minRole: "admin" },
  { label: "Staff & Roles", to: "/app/staff", icon: Users, minRole: "admin" },
  { label: "Pengaturan Toko", to: "/app/settings", icon: Settings, minRole: "admin" },
  { label: "Cabang & Lisensi", to: "/app/branches", icon: Store, minRole: "admin" },
  { label: "Akun Saya", to: "/app/account", icon: UserCircle, minRole: "kasir" },
];

const navItems = computed(() => allNavItems.filter((item) => auth.hasMinRole(item.minRole)));
const showPeriodSelector = computed(
  () => route.name === "app-overview" || route.name === "app-reports",
);

watch(
  () => [auth.activeStoreId, auth.activeRole],
  () => {
    const minRole = route.meta.minRole as Role | undefined;
    if (minRole && !auth.hasMinRole(minRole)) {
      router.replace(auth.defaultAppRoute);
    }
  },
);

function onStoreChange(event: Event) {
  const val = (event.target as HTMLSelectElement).value;
  auth.selectStore(val);
}

async function onLogout() {
  await auth.logout();
  await router.replace("/login");
}
</script>

<template>
  <div class="min-h-screen flex bg-background text-foreground">
    <!-- Desktop Sidebar -->
    <aside class="hidden lg:flex w-60 shrink-0 flex-col border-r border-border bg-card">
      <div class="flex h-14 items-center px-5 border-b border-border">
        <RouterLink to="/app/overview">
          <BrandLogo />
        </RouterLink>
      </div>

      <nav class="flex-1 p-3 space-y-1">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          :class="[
            'flex items-center gap-2.5 rounded-sm px-3 py-2 text-sm font-medium transition-colors',
            route.path === item.to
              ? 'bg-primary-soft text-primary'
              : 'text-muted-foreground hover:bg-muted hover:text-foreground',
          ]"
        >
          <component :is="item.icon" class="h-4 w-4 shrink-0" />
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="border-t border-border p-3">
        <RouterLink
          to="/"
          class="flex items-center gap-2 rounded-sm px-3 py-2 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
        >
          <ArrowLeft class="h-3.5 w-3.5" />
          Kembali ke Web
        </RouterLink>
      </div>
    </aside>

    <!-- Mobile Sidebar Drawer -->
    <div v-if="mobileSidebarOpen" class="fixed inset-0 z-50 lg:hidden flex">
      <div class="fixed inset-0 bg-black/40" @click="mobileSidebarOpen = false" />
      <aside class="relative z-10 flex w-64 flex-col bg-card border-r border-border">
        <div class="flex h-14 items-center justify-between px-4 border-b border-border">
          <BrandLogo />
          <button
            type="button"
            aria-label="Tutup menu"
            class="inline-flex h-9 w-9 items-center justify-center rounded-sm hover:bg-muted"
            @click="mobileSidebarOpen = false"
          >
            <X class="h-4 w-4" />
          </button>
        </div>
        <nav class="flex-1 p-3 space-y-1">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            :class="[
              'flex h-11 items-center gap-2.5 rounded-sm px-3 text-sm font-medium',
              route.path === item.to
                ? 'bg-primary-soft text-primary'
                : 'text-muted-foreground hover:bg-muted hover:text-foreground',
            ]"
            @click="mobileSidebarOpen = false"
          >
            <component :is="item.icon" class="h-4 w-4 shrink-0" />
            {{ item.label }}
          </RouterLink>
        </nav>
      </aside>
    </div>

    <!-- Main Content -->
    <div class="flex-1 flex flex-col min-w-0">
      <header
        class="sticky top-0 z-30 flex h-14 items-center justify-between gap-3 border-b border-border bg-card/95 backdrop-blur-xs px-4 md:px-6"
      >
        <div class="flex items-center gap-2.5 min-w-0">
          <button
            type="button"
            aria-label="Buka menu"
            class="inline-flex lg:hidden h-10 w-10 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted"
            @click="mobileSidebarOpen = true"
          >
            <Menu class="h-5 w-5" />
          </button>

          <!-- Multi-Store Switcher -->
          <select
            aria-label="Pilih cabang"
            :value="auth.activeStoreId ?? 'all'"
            class="h-9 max-w-52 rounded-sm border border-border bg-background px-2.5 text-sm font-medium text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            @change="onStoreChange"
          >
            <option v-if="auth.manageableStores.length > 1" value="all">
              Semua Cabang ({{ auth.manageableStores.length }})
            </option>
            <option v-for="store in auth.accessibleStores" :key="store.id" :value="store.id">
              {{ store.name }}
            </option>
          </select>

          <!-- Period Selector -->
          <div
            v-if="showPeriodSelector"
            class="hidden sm:inline-flex items-center rounded-sm border border-border bg-muted/40 p-0.5 text-xs"
          >
            <button
              v-for="opt in [
                { days: 1, label: 'Hari ini' },
                { days: 7, label: '7 hari' },
                { days: 30, label: '30 hari' },
              ] as const"
              :key="opt.days"
              type="button"
              :aria-pressed="periodDays === opt.days"
              :class="[
                'rounded-sm px-2.5 py-1 font-medium transition-colors',
                periodDays === opt.days
                  ? 'bg-background text-foreground shadow-2xs'
                  : 'text-muted-foreground hover:text-foreground',
              ]"
              @click="periodDays = opt.days"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <ThemeToggle />
          <div class="hidden md:flex flex-col items-end leading-tight">
            <span class="text-xs font-medium text-foreground">{{ auth.user?.fullName }}</span>
            <span class="text-[11px] text-muted-foreground uppercase">{{
              auth.activeRole ?? "owner"
            }}</span>
          </div>
          <button
            type="button"
            title="Keluar"
            aria-label="Keluar"
            class="inline-flex h-9 w-9 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-destructive transition-colors"
            @click="onLogout"
          >
            <LogOut class="h-4 w-4" />
          </button>
        </div>
      </header>

      <!-- Mobile Period Selector -->
      <div
        v-if="showPeriodSelector"
        class="flex sm:hidden items-center justify-between gap-2 border-b border-border bg-card px-4 py-2"
      >
        <div
          class="grid w-full grid-cols-3 rounded-sm border border-border bg-muted/40 p-0.5 text-xs"
        >
          <button
            v-for="opt in [
              { days: 1, label: 'Hari ini' },
              { days: 7, label: '7 hari' },
              { days: 30, label: '30 hari' },
            ] as const"
            :key="opt.days"
            type="button"
            :aria-pressed="periodDays === opt.days"
            :class="[
              'rounded-sm py-1.5 font-medium transition-colors',
              periodDays === opt.days
                ? 'bg-background text-foreground shadow-2xs'
                : 'text-muted-foreground hover:text-foreground',
            ]"
            @click="periodDays = opt.days"
          >
            {{ opt.label }}
          </button>
        </div>
      </div>

      <main class="flex-1 mx-auto w-full max-w-7xl px-4 md:px-6 lg:px-8 py-6">
        <RouterView />
      </main>
    </div>
  </div>
</template>
