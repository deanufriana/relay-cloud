<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import { Building2, KeyRound, ScrollText, LogOut } from "@lucide/vue";
import { useI18n } from "vue-i18n";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { useOpsAuthStore } from "@/stores/opsAuth";

const { t } = useI18n();
const opsAuth = useOpsAuthStore();
const route = useRoute();
const router = useRouter();

const navItems = computed(() => [
  { label: t("common.opsNav.tenants"), to: "/internal/ops/tenants", icon: Building2 },
  { label: t("common.opsNav.licenses"), to: "/internal/ops/licenses", icon: KeyRound },
  { label: t("common.opsNav.audit"), to: "/internal/ops/audit", icon: ScrollText },
]);

async function onLogout() {
  await opsAuth.logout();
  await router.replace("/");
}
</script>

<template>
  <div class="min-h-screen flex flex-col bg-background text-foreground">
    <!-- Persistent Internal Warning Strip -->
    <div
      class="flex h-8 items-center justify-between gap-4 bg-foreground px-4 text-xs text-background"
    >
      <span class="font-mono font-semibold tracking-wider">{{
        t("common.opsNav.internalBadge")
      }}</span>
      <div class="flex items-center gap-3">
        <span class="hidden sm:inline font-mono opacity-80">{{ opsAuth.user?.email }}</span>
        <button
          type="button"
          class="inline-flex items-center gap-1 font-medium hover:underline"
          @click="onLogout"
        >
          <LogOut class="h-3 w-3" />
          {{ t("common.actions.logout") }}
        </button>
      </div>
    </div>

    <div class="flex flex-1 min-h-0">
      <aside class="hidden md:flex w-56 shrink-0 flex-col border-r border-border bg-card">
        <nav class="flex-1 p-3 space-y-1">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            :class="[
              'flex items-center gap-2.5 rounded-sm px-3 py-2 text-sm font-medium transition-colors',
              route.path === item.to
                ? 'bg-muted text-foreground'
                : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground',
            ]"
          >
            <component :is="item.icon" class="h-4 w-4 shrink-0" />
            {{ item.label }}
          </RouterLink>
        </nav>
        <div class="border-t border-border p-3 flex items-center justify-end gap-1">
          <LocaleToggle />
          <ThemeToggle />
        </div>
      </aside>

      <main class="flex-1 min-w-0 px-4 md:px-6 lg:px-8 py-6">
        <div class="mx-auto max-w-7xl">
          <RouterView />
        </div>
      </main>
    </div>
  </div>
</template>
