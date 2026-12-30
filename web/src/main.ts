import { ViteSSG } from "vite-ssg";
import { createPinia } from "pinia";
import { createAppI18n, syncHtmlLang } from "./i18n";
import "./assets/main.css";
import App from "./App.vue";
import { routes } from "./router";
import { useAuthStore } from "./stores/auth";
import { useOpsAuthStore } from "./stores/opsAuth";
import { initAnalytics } from "./lib/analytics";
import { vReveal } from "./directives/reveal";
import type { Role } from "./lib/types";

export const createApp = ViteSSG(
  App,
  {
    routes,
    scrollBehavior(to, _from, savedPosition) {
      if (savedPosition) return savedPosition;
      if (to.hash) return { el: to.hash, behavior: "smooth" };
      return { top: 0 };
    },
  },
  ({ app, router, isClient }) => {
    const pinia = createPinia();
    // Create a fresh i18n instance per app so concurrent vite-ssg route renders stay isolated.
    const i18n = createAppI18n("id");
    app.use(pinia);
    app.use(i18n);
    app.directive("reveal", vReveal);

    // Keep i18n locale in sync with route prefix for both vite-ssg and client navigation.
    router.beforeEach((to) => {
      const routeLocale = to.meta.locale;
      if (routeLocale === "id" || routeLocale === "en") {
        i18n.global.locale.value = routeLocale;
        if (isClient) {
          syncHtmlLang(routeLocale);
        }
      }
      return true;
    });

    if (isClient) {
      initAnalytics(router);

      router.beforeEach((to) => {
        if (to.matched.some((r) => r.meta.requiresOpsAuth)) {
          const opsAuth = useOpsAuthStore(pinia);
          if (!opsAuth.isAuthenticated) {
            // Return generic public 404 rather than redirecting to discoverable ops login URL.
            return {
              name: "not-found",
              params: { pathMatch: to.path.split("/").filter(Boolean) },
              query: to.query,
              hash: to.hash,
            };
          }
        }

        if (to.matched.some((r) => r.meta.requiresOwnerAuth)) {
          const auth = useAuthStore(pinia);
          if (!auth.isAuthenticated || !auth.canAccessConsole) {
            const loginName = i18n.global.locale.value === "en" ? "login-en" : "login";
            return { name: loginName, query: { redirect: to.fullPath } };
          }
          const minRole = to.meta.minRole as Role | undefined;
          if (minRole && !auth.hasMinRole(minRole)) {
            return { path: auth.defaultAppRoute };
          }
        }

        return true;
      });
    }
  },
);
