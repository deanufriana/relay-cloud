import { ViteSSG } from "vite-ssg";
import { createPinia } from "pinia";
import "./assets/main.css";
import App from "./App.vue";
import { routes } from "./router";
import { useAuthStore } from "./stores/auth";
import { useOpsAuthStore } from "./stores/opsAuth";
import { initAnalytics } from "./lib/analytics";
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
    app.use(pinia);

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
            return { name: "login", query: { redirect: to.fullPath } };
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
