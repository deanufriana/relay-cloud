<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { Menu, X } from "@lucide/vue";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { brand } from "@/config/brand";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const mounted = ref(false);
onMounted(() => {
  mounted.value = true;
});
const isLoggedIn = computed(() => mounted.value && auth.isAuthenticated && auth.canAccessConsole);

const mobileMenuOpen = ref(false);

const navLinks = [
  { label: "Fitur", to: "/#features" },
  { label: "Harga", to: "/pricing" },
  { label: "Unduh", to: "/download" },
  { label: "Bantuan", to: "/help" },
];
</script>

<template>
  <div class="min-h-screen flex flex-col bg-background text-foreground">
    <header
      class="sticky top-0 z-40 h-16 border-b border-border/60 bg-background/85 backdrop-blur-md"
    >
      <div class="mx-auto flex h-full max-w-6xl items-center justify-between gap-4 px-4 md:px-6">
        <RouterLink
          to="/"
          class="shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
        >
          <BrandLogo />
        </RouterLink>

        <nav aria-label="Navigasi utama" class="hidden md:flex items-center gap-6">
          <RouterLink
            v-for="link in navLinks"
            :key="link.to"
            :to="link.to"
            class="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
          >
            {{ link.label }}
          </RouterLink>
        </nav>

        <div class="flex items-center gap-2">
          <ThemeToggle />
          <template v-if="isLoggedIn">
            <RouterLink :to="auth.defaultAppRoute">
              <Button size="sm" class="h-10 md:h-9 px-3.5 md:px-4"> Buka Console </Button>
            </RouterLink>
          </template>
          <template v-else>
            <RouterLink
              to="/login"
              class="hidden sm:inline-flex items-center px-3 h-9 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
            >
              Masuk
            </RouterLink>
            <RouterLink to="/signup">
              <Button size="sm" class="h-10 md:h-9 px-3.5 md:px-4">
                <span class="hidden sm:inline">Coba Gratis 30 Hari</span>
                <span class="sm:hidden">Coba</span>
              </Button>
            </RouterLink>
          </template>
          <button
            type="button"
            class="inline-flex md:hidden h-11 w-11 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground"
            :aria-label="mobileMenuOpen ? 'Tutup menu' : 'Buka menu'"
            @click="mobileMenuOpen = !mobileMenuOpen"
          >
            <X v-if="mobileMenuOpen" class="h-5 w-5" />
            <Menu v-else class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Mobile menu drawer -->
      <div
        v-if="mobileMenuOpen"
        class="md:hidden border-b border-border bg-background px-4 py-4 space-y-2"
      >
        <RouterLink
          v-for="link in navLinks"
          :key="link.to"
          :to="link.to"
          class="flex h-11 items-center rounded-sm px-3 text-sm font-medium text-foreground hover:bg-muted"
          @click="mobileMenuOpen = false"
        >
          {{ link.label }}
        </RouterLink>
        <RouterLink
          :to="isLoggedIn ? auth.defaultAppRoute : '/login'"
          class="flex h-11 items-center rounded-sm px-3 text-sm font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
          @click="mobileMenuOpen = false"
        >
          {{ isLoggedIn ? "Buka Console" : "Masuk Owner Console" }}
        </RouterLink>
      </div>
    </header>

    <main class="flex-1">
      <slot />
    </main>

    <footer class="border-t border-border bg-surface-subtle">
      <div class="mx-auto max-w-6xl px-4 py-12 md:px-6 md:py-16">
        <div class="grid grid-cols-2 gap-8 md:grid-cols-4">
          <div class="col-span-2 md:col-span-1 space-y-3">
            <BrandLogo />
            <p class="text-sm text-muted-foreground max-w-xs">
              {{ brand.tagline }}
            </p>
          </div>

          <div class="space-y-3">
            <h3 class="text-xs font-semibold uppercase tracking-wider text-foreground">Produk</h3>
            <ul class="space-y-2 text-sm text-muted-foreground">
              <li><RouterLink to="/#features" class="hover:text-foreground">Fitur</RouterLink></li>
              <li>
                <RouterLink to="/pricing" class="hover:text-foreground"
                  >Harga &amp; Paket</RouterLink
                >
              </li>
              <li>
                <RouterLink to="/download" class="hover:text-foreground">Unduh Desktop</RouterLink>
              </li>
              <li>
                <RouterLink to="/signup" class="hover:text-foreground"
                  >Coba Gratis 30 Hari</RouterLink
                >
              </li>
            </ul>
          </div>

          <div class="space-y-3">
            <h3 class="text-xs font-semibold uppercase tracking-wider text-foreground">
              Sumber Daya
            </h3>
            <ul class="space-y-2 text-sm text-muted-foreground">
              <li>
                <RouterLink to="/help" class="hover:text-foreground">Bantuan &amp; FAQ</RouterLink>
              </li>
              <li>
                <RouterLink to="/pricing#comparison" class="hover:text-foreground"
                  >Offline vs Online</RouterLink
                >
              </li>
              <li>
                <RouterLink
                  :to="isLoggedIn ? auth.defaultAppRoute : '/login'"
                  class="hover:text-foreground"
                >
                  Owner Console
                </RouterLink>
              </li>
            </ul>
          </div>

          <div class="space-y-3">
            <h3 class="text-xs font-semibold uppercase tracking-wider text-foreground">Dukungan</h3>
            <ul class="space-y-2 text-sm text-muted-foreground">
              <li>
                <a
                  :href="brand.supportWhatsapp"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="hover:text-foreground"
                >
                  WhatsApp Sales
                </a>
              </li>
              <li>
                <a :href="`mailto:${brand.supportEmail}`" class="hover:text-foreground">
                  {{ brand.supportEmail }}
                </a>
              </li>
            </ul>
          </div>
        </div>

        <div
          class="mt-10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 border-t border-border pt-6 text-xs text-muted-foreground"
        >
          <p>&copy; {{ brand.copyrightYear }} {{ brand.name }}. Hak cipta dilindungi.</p>
          <p>Tetap Jalan Tanpa Internet · Sinkron Cloud Multi-Cabang</p>
        </div>
      </div>
    </footer>
  </div>
</template>
