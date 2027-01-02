<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { Menu, X } from "@lucide/vue";
import { useI18n } from "vue-i18n";
import BrandLogo from "@/components/ui/BrandLogo.vue";
import Button from "@/components/ui/Button.vue";
import LocaleToggle from "@/components/ui/LocaleToggle.vue";
import ThemeToggle from "@/components/ui/ThemeToggle.vue";
import { brand } from "@/config/brand";
import { localizePath, type AppLocale } from "@/i18n";
import { useAuthStore } from "@/stores/auth";

const { locale, t } = useI18n();
const auth = useAuthStore();
const mounted = ref(false);
const scrolled = ref(false);
const scrollProgress = ref(0);

function updateScroll() {
  const y = window.scrollY;
  scrolled.value = y > 12;
  const max = document.documentElement.scrollHeight - window.innerHeight;
  scrollProgress.value = max > 0 ? Math.min(1, Math.max(0, y / max)) : 0;
}

onMounted(() => {
  mounted.value = true;
  updateScroll();
  window.addEventListener("scroll", updateScroll, { passive: true });
  window.addEventListener("resize", updateScroll, { passive: true });
});

onUnmounted(() => {
  window.removeEventListener("scroll", updateScroll);
  window.removeEventListener("resize", updateScroll);
});
const isLoggedIn = computed(() => mounted.value && auth.isAuthenticated && auth.canAccessConsole);
const activeLocale = computed<AppLocale>(() => (locale.value === "en" ? "en" : "id"));
const lp = (path: string) => localizePath(path, activeLocale.value);

const mobileMenuOpen = ref(false);

const navLinks = computed(() => [
  { label: t("common.nav.features"), to: lp("/#features") },
  { label: t("common.nav.pricing"), to: lp("/pricing") },
  { label: t("common.nav.download"), to: lp("/download") },
  { label: t("common.nav.help"), to: lp("/help") },
]);
</script>

<template>
  <div class="min-h-screen flex flex-col bg-background text-foreground">
    <header
      :class="[
        'sticky top-0 z-40 h-16 border-b backdrop-blur-md transition-[background-color,border-color,box-shadow] duration-200',
        scrolled ? 'border-border bg-background/95 shadow-xs' : 'border-border/60 bg-background/85',
      ]"
    >
      <div
        aria-hidden="true"
        class="pointer-events-none absolute inset-x-0 bottom-0 h-[2px] origin-left bg-primary/80 transition-opacity duration-200"
        :class="scrolled ? 'opacity-100' : 'opacity-0'"
        :style="{ transform: `scaleX(${scrollProgress})` }"
      />
      <div
        class="mx-auto flex h-full max-w-6xl items-center justify-between gap-4 px-4 md:grid md:grid-cols-[1fr_auto_1fr] md:px-6"
      >
        <RouterLink
          :to="lp('/')"
          class="shrink-0 justify-self-start focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
        >
          <BrandLogo />
        </RouterLink>

        <nav
          :aria-label="t('common.nav.mainAria')"
          class="hidden md:flex items-center justify-self-center gap-6"
        >
          <RouterLink
            v-for="link in navLinks"
            :key="link.to"
            :to="link.to"
            class="text-sm font-medium text-muted-foreground hover:text-foreground transition-colors whitespace-nowrap"
          >
            {{ link.label }}
          </RouterLink>
        </nav>

        <div class="flex items-center justify-self-end gap-2">
          <LocaleToggle />
          <ThemeToggle />
          <template v-if="isLoggedIn">
            <RouterLink :to="auth.defaultAppRoute">
              <Button size="sm" class="h-10 md:h-9 px-3.5 md:px-4">
                {{ t("common.nav.openConsole") }}
              </Button>
            </RouterLink>
          </template>
          <template v-else>
            <RouterLink
              :to="lp('/login')"
              class="hidden sm:inline-flex items-center px-3 h-9 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors"
            >
              {{ t("common.nav.login") }}
            </RouterLink>
            <RouterLink :to="lp('/signup')">
              <Button size="sm" class="h-10 md:h-9 px-3.5 md:px-4">
                <span class="hidden sm:inline">{{ t("common.nav.tryFree30Days") }}</span>
                <span class="sm:hidden">{{ t("common.nav.tryShort") }}</span>
              </Button>
            </RouterLink>
          </template>
          <button
            type="button"
            class="inline-flex md:hidden h-11 w-11 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground"
            :aria-label="
              mobileMenuOpen ? t('common.actions.closeMenu') : t('common.actions.openMenu')
            "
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
          :to="isLoggedIn ? auth.defaultAppRoute : lp('/login')"
          class="flex h-11 items-center rounded-sm px-3 text-sm font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
          @click="mobileMenuOpen = false"
        >
          {{ isLoggedIn ? t("common.nav.openConsole") : t("common.nav.loginOwnerConsole") }}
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
            <a
              href="https://produk.co/tunaique?ref=badge"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-block"
            >
              <img
                src="https://produk.co/badge/tunaique.svg?theme=auto"
                alt="Tunaique on Produk.co"
                width="220"
                height="54"
              />
            </a>
          </div>

          <div class="space-y-3">
            <h3 class="text-xs font-semibold uppercase tracking-wider text-foreground">
              {{ t("common.footer.product") }}
            </h3>
            <ul class="space-y-2 text-sm text-muted-foreground">
              <li>
                <RouterLink :to="lp('/#features')" class="hover:text-foreground">{{
                  t("common.footer.features")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink :to="lp('/pricing')" class="hover:text-foreground">{{
                  t("common.footer.pricingPlans")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink :to="lp('/download')" class="hover:text-foreground">{{
                  t("common.footer.downloadDesktop")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink :to="lp('/signup')" class="hover:text-foreground">{{
                  t("common.footer.tryFree30Days")
                }}</RouterLink>
              </li>
            </ul>
          </div>

          <div class="space-y-3">
            <h3 class="text-xs font-semibold uppercase tracking-wider text-foreground">
              {{ t("common.footer.resources") }}
            </h3>
            <ul class="space-y-2 text-sm text-muted-foreground">
              <li>
                <RouterLink :to="lp('/help')" class="hover:text-foreground">{{
                  t("common.footer.helpFaq")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink :to="lp('/pricing#comparison')" class="hover:text-foreground">{{
                  t("common.footer.offlineVsOnline")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink
                  :to="isLoggedIn ? auth.defaultAppRoute : lp('/login')"
                  class="hover:text-foreground"
                >
                  {{ t("common.footer.ownerConsole") }}
                </RouterLink>
              </li>
            </ul>
          </div>

          <div class="space-y-3">
            <h3 class="text-xs font-semibold uppercase tracking-wider text-foreground">
              {{ t("common.footer.support") }}
            </h3>
            <ul class="space-y-2 text-sm text-muted-foreground">
              <li>
                <a :href="`mailto:${brand.supportEmail}`" class="hover:text-foreground">
                  {{ brand.supportEmail }}
                </a>
              </li>
              <li>
                <RouterLink :to="lp('/privacy')" class="hover:text-foreground">{{
                  t("common.footer.privacyPolicy")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink :to="lp('/terms')" class="hover:text-foreground">{{
                  t("common.footer.termsOfService")
                }}</RouterLink>
              </li>
              <li>
                <RouterLink :to="lp('/delete-account')" class="hover:text-foreground">{{
                  t("common.footer.deleteAccount")
                }}</RouterLink>
              </li>
            </ul>
          </div>
        </div>

        <div
          class="mt-10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 border-t border-border pt-6 text-xs text-muted-foreground"
        >
          <p>
            {{
              t("common.footer.copyright", {
                year: brand.copyrightYear,
                name: brand.name,
              })
            }}
          </p>
          <p>{{ t("common.footer.bottomTagline") }}</p>
        </div>
      </div>
    </footer>
  </div>
</template>
