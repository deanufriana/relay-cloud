<script setup lang="ts">
import { computed, provide, ref, watch } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  BarChart3,
  LayoutDashboard,
  Loader2,
  LogOut,
  Menu,
  Package,
  QrCode,
  ReceiptText,
  Settings,
  Store,
  Tags,
  UserCircle,
  Users,
  X,
} from "@lucide/vue";
import { useI18n } from "vue-i18n";
import Alert from "@/components/ui/Alert.vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import StoreSwitcher from "@/components/ui/StoreSwitcher.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { ApiError } from "@/lib/api";
import { useAuthStore } from "@/stores/auth";
import type { Role } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const router = useRouter();
const route = useRoute();

const mobileSidebarOpen = ref(false);
const periodDays = ref<1 | 7 | 30>(7);
provide("ownerPeriodDays", periodDays);

const setupStoreName = ref("");
const setupUsername = ref("");
const setupWhatsapp = ref("");
const setupSaving = ref(false);
const setupError = ref("");

watch(
  () => [auth.needsStoreSetup, auth.user?.username] as const,
  ([needs, username]) => {
    if (needs && !setupUsername.value && username) {
      setupUsername.value = username;
    }
  },
  { immediate: true },
);

async function onSaveStoreSetup() {
  const store = auth.activeStore;
  const user = auth.user;
  const trimmedName = setupStoreName.value.trim();
  const trimmedUsername = setupUsername.value.trim().toLowerCase();
  if (!store || !user) return;
  if (!trimmedName) {
    setupError.value = t("common.storeSetup.errors.storeNameRequired");
    return;
  }
  if (!trimmedUsername) {
    setupError.value = t("common.storeSetup.errors.usernameRequired");
    return;
  }
  setupError.value = "";
  setupSaving.value = true;
  try {
    // Update username first so validation/uniqueness errors keep the setup step open.
    if (trimmedUsername !== user.username) {
      await auth.api(`/users/${user.id}`, {
        method: "PATCH",
        body: { username: trimmedUsername },
      });
      auth.updateUser({ username: trimmedUsername });
    }
    await auth.api("/settings", {
      method: "PATCH",
      body: {
        name: trimmedName,
        whatsapp: setupWhatsapp.value.trim() || undefined,
      },
    });
    auth.updateStore(store.id, { name: trimmedName });
    setupStoreName.value = "";
    setupUsername.value = "";
    setupWhatsapp.value = "";
  } catch (err) {
    setupError.value =
      err instanceof ApiError ? err.message : t("common.storeSetup.errors.saveFailed");
  } finally {
    setupSaving.value = false;
  }
}

interface NavItem {
  label: string;
  to: string;
  icon: typeof LayoutDashboard;
  minRole: Role;
}

interface NavGroup {
  label: string;
  items: NavItem[];
}

const navGroups = computed<NavGroup[]>(() => [
  {
    label: t("common.ownerNav.groups.operations"),
    items: [
      {
        label: t("common.ownerNav.items.transactions"),
        to: "/app/transactions",
        icon: ReceiptText,
        minRole: "admin",
      },
      {
        label: t("common.ownerNav.items.overview"),
        to: "/app/overview",
        icon: LayoutDashboard,
        minRole: "admin",
      },
    ],
  },
  {
    label: t("common.ownerNav.groups.catalogue"),
    items: [
      {
        label: t("common.ownerNav.items.products"),
        to: "/app/products",
        icon: Package,
        minRole: "admin",
      },
      {
        label: t("common.ownerNav.items.tables"),
        to: "/app/tables",
        icon: QrCode,
        minRole: "admin",
      },
      {
        label: t("common.ownerNav.items.catalogue"),
        to: "/app/catalogue",
        icon: Tags,
        minRole: "admin",
      },
    ],
  },
  {
    label: t("common.ownerNav.groups.business"),
    items: [
      {
        label: t("common.ownerNav.items.reports"),
        to: "/app/reports",
        icon: BarChart3,
        minRole: "admin",
      },
      {
        label: t("common.ownerNav.items.staff"),
        to: "/app/staff",
        icon: Users,
        minRole: "admin",
      },
      {
        label: t("common.ownerNav.items.settings"),
        to: "/app/settings",
        icon: Settings,
        minRole: "admin",
      },
      {
        label: t("common.ownerNav.items.branches"),
        to: "/app/branches",
        icon: Store,
        minRole: "admin",
      },
    ],
  },
  {
    label: t("common.ownerNav.groups.account"),
    items: [
      {
        label: t("common.ownerNav.items.account"),
        to: "/app/account",
        icon: UserCircle,
        minRole: "admin",
      },
    ],
  },
]);

const visibleNavGroups = computed(() =>
  navGroups.value
    .map((group) => ({
      label: group.label,
      items: group.items.filter((item) => auth.hasMinRole(item.minRole)),
    }))
    .filter((group) => group.items.length > 0),
);

const periodOptions = computed(
  () =>
    [
      { days: 1 as const, label: t("common.period.today") },
      { days: 7 as const, label: t("common.period.days7") },
      { days: 30 as const, label: t("common.period.days30") },
    ] as const,
);

const avatarBroken = ref(false);
const userAvatarUrl = computed(() => {
  const url = auth.user?.avatarUrl?.trim();
  return url && !avatarBroken.value ? url : "";
});
watch(
  () => auth.user?.avatarUrl,
  () => {
    avatarBroken.value = false;
  },
);
const userInitials = computed(() => {
  const name = auth.user?.fullName?.trim();
  if (!name) return "RP";
  const parts = name.split(/\s+/);
  return parts
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? "")
    .join("");
});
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

async function onLogout() {
  await auth.logout();
  await router.replace("/login");
}
</script>

<template>
  <div class="min-h-screen flex bg-background text-foreground">
    <!-- Desktop Sidebar -->
    <aside
      class="hidden lg:flex sticky top-0 h-screen w-60 shrink-0 flex-col border-r border-border bg-card"
    >
      <div class="flex h-14 items-center px-5 border-b border-border">
        <RouterLink to="/app/overview">
          <BrandLogo />
        </RouterLink>
      </div>

      <nav class="pos-scroll flex-1 overflow-y-auto p-3 space-y-4">
        <div v-for="group in visibleNavGroups" :key="group.label" class="space-y-0.5">
          <p
            class="px-3 pb-1 text-xs font-medium uppercase tracking-wider text-muted-foreground/70"
          >
            {{ group.label }}
          </p>
          <RouterLink
            v-for="item in group.items"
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
        </div>
      </nav>

      <div class="border-t border-border p-3 space-y-2">
        <div class="flex items-center gap-2.5 rounded-sm bg-muted/40 px-2.5 py-2">
          <div
            class="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-sm bg-primary-soft text-xs font-semibold text-primary"
          >
            <img
              v-if="userAvatarUrl"
              :src="userAvatarUrl"
              :alt="auth.user?.fullName || t('common.ownerNav.avatarAlt')"
              referrerpolicy="no-referrer"
              class="size-full object-cover"
              @error="avatarBroken = true"
            />
            <span v-else>{{ userInitials }}</span>
          </div>
          <div class="min-w-0 flex-1 leading-tight">
            <p class="truncate text-xs font-medium text-foreground">{{ auth.user?.fullName }}</p>
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{ auth.activeRole ?? "owner" }}
            </p>
          </div>
          <button
            type="button"
            :title="t('common.actions.logout')"
            :aria-label="t('common.actions.logout')"
            class="inline-flex size-7 shrink-0 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-destructive transition-colors"
            @click="onLogout"
          >
            <LogOut class="size-3.5" />
          </button>
        </div>
        <RouterLink
          to="/"
          class="flex items-center gap-2 rounded-sm px-3 py-1.5 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground transition-colors"
        >
          <ArrowLeft class="h-3.5 w-3.5" />
          {{ t("common.actions.backToWeb") }}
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
            :aria-label="t('common.actions.closeMenu')"
            class="inline-flex h-9 w-9 items-center justify-center rounded-sm hover:bg-muted"
            @click="mobileSidebarOpen = false"
          >
            <X class="h-4 w-4" />
          </button>
        </div>
        <nav class="pos-scroll flex-1 overflow-y-auto p-3 space-y-4">
          <div v-for="group in visibleNavGroups" :key="group.label" class="space-y-0.5">
            <p
              class="px-3 pb-1 text-xs font-medium uppercase tracking-wider text-muted-foreground/70"
            >
              {{ group.label }}
            </p>
            <RouterLink
              v-for="item in group.items"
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
          </div>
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
            :aria-label="t('common.actions.openMenu')"
            class="inline-flex lg:hidden h-10 w-10 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted"
            @click="mobileSidebarOpen = true"
          >
            <Menu class="h-5 w-5" />
          </button>

          <!-- Multi-Store Switcher -->
          <StoreSwitcher
            :model-value="auth.activeStoreId ?? 'all'"
            :stores="auth.accessibleStores"
            :show-all-option="auth.manageableStores.length > 1"
            :all-count="auth.manageableStores.length"
            @update:model-value="auth.selectStore"
          />

          <!-- Period Selector -->
          <div
            v-if="showPeriodSelector"
            class="hidden sm:inline-flex items-center rounded-sm border border-border bg-muted/40 p-0.5 text-xs"
          >
            <button
              v-for="opt in periodOptions"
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
          <LocaleToggle />
          <ThemeToggle />
          <button
            type="button"
            :title="t('common.actions.logout')"
            :aria-label="t('common.actions.logout')"
            class="inline-flex lg:hidden h-9 w-9 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-destructive transition-colors"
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
            v-for="opt in periodOptions"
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
        <div
          v-if="auth.needsStoreSetup"
          class="mx-auto max-w-lg rounded-xl border border-border bg-card p-6 shadow-xs space-y-5"
        >
          <div class="flex items-start gap-3">
            <div
              class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary"
            >
              <Store class="size-5" aria-hidden="true" />
            </div>
            <div class="space-y-1">
              <h1 class="text-lg font-semibold text-foreground">
                {{ t("common.storeSetup.title") }}
              </h1>
              <p class="text-sm text-muted-foreground">
                {{ t("common.storeSetup.description") }}
              </p>
            </div>
          </div>

          <Alert v-if="setupError" variant="destructive">{{ setupError }}</Alert>

          <form class="space-y-4" @submit.prevent="onSaveStoreSetup">
            <Field v-slot="{ id }" :label="t('common.storeSetup.storeNameLabel')">
              <Input
                :id="id"
                v-model="setupStoreName"
                :placeholder="t('common.storeSetup.storeNamePlaceholder')"
                required
                autofocus
              />
            </Field>
            <Field v-slot="{ id }" :label="t('common.storeSetup.usernameLabel')">
              <Input
                :id="id"
                v-model="setupUsername"
                :placeholder="t('common.storeSetup.usernamePlaceholder')"
                autocomplete="username"
                required
              />
            </Field>
            <Field v-slot="{ id }" :label="t('common.storeSetup.whatsappLabel')">
              <Input
                :id="id"
                v-model="setupWhatsapp"
                type="tel"
                :placeholder="t('common.storeSetup.whatsappPlaceholder')"
              />
            </Field>
            <Button type="submit" size="lg" class="w-full" :disabled="setupSaving">
              <Loader2 v-if="setupSaving" class="size-4 animate-spin" aria-hidden="true" />
              {{ setupSaving ? t("common.actions.saving") : t("common.actions.saveAndStart") }}
            </Button>
          </form>
        </div>
        <RouterView v-else />
      </main>
    </div>
  </div>
</template>
