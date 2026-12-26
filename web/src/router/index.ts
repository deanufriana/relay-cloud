import type { RouteRecordRaw } from "vue-router";
import HomePage from "@/pages/HomePage.vue";
import PricingPage from "@/pages/PricingPage.vue";
import DownloadPage from "@/pages/DownloadPage.vue";
import SignupPage from "@/pages/SignupPage.vue";
import HelpPage from "@/pages/HelpPage.vue";
import NotFoundPage from "@/pages/NotFoundPage.vue";

export const routes: RouteRecordRaw[] = [
  // Public SEO-indexed marketing routes
  {
    path: "/",
    name: "home",
    component: HomePage,
    meta: { title: "Kasir Modern Offline-First & Cloud", robots: "index, follow" },
  },
  {
    path: "/pricing",
    name: "pricing",
    component: PricingPage,
    meta: { title: "Harga & Paket", robots: "index, follow" },
  },
  {
    path: "/download",
    name: "download",
    component: DownloadPage,
    meta: { title: "Unduh Aplikasi Kasir", robots: "index, follow" },
  },
  {
    path: "/signup",
    name: "signup",
    component: SignupPage,
    meta: { title: "Coba Gratis 30 Hari", robots: "index, follow" },
  },
  {
    path: "/help",
    name: "help",
    component: HelpPage,
    meta: { title: "Bantuan & FAQ", robots: "index, follow" },
  },

  // Owner Web Console
  {
    path: "/login",
    name: "login",
    component: () => import("@/pages/LoginPage.vue"),
    meta: { title: "Masuk Owner Console", robots: "noindex, nofollow" },
  },
  {
    path: "/app",
    redirect: "/app/overview",
    component: () => import("@/layouts/OwnerLayout.vue"),
    meta: { requiresOwnerAuth: true, robots: "noindex, nofollow" },
    children: [
      {
        path: "overview",
        name: "app-overview",
        component: () => import("@/pages/app/OverviewPage.vue"),
        meta: { title: "Overview", requiresOwnerAuth: true, robots: "noindex, nofollow" },
      },
      {
        path: "staff",
        name: "app-staff",
        component: () => import("@/pages/app/StaffPage.vue"),
        meta: { title: "Staff & Roles", requiresOwnerAuth: true, robots: "noindex, nofollow" },
      },
      {
        path: "products",
        name: "app-products",
        component: () => import("@/pages/app/ProductsPage.vue"),
        meta: { title: "Produk & Harga", requiresOwnerAuth: true, robots: "noindex, nofollow" },
      },
      {
        path: "branches",
        name: "app-branches",
        component: () => import("@/pages/app/BranchesPage.vue"),
        meta: { title: "Cabang & Lisensi", requiresOwnerAuth: true, robots: "noindex, nofollow" },
      },
    ],
  },

  // Hidden Super Admin Console (lazy-loaded separate chunk; unauthenticated renders generic 404)
  {
    path: "/internal/ops/login",
    name: "ops-login",
    component: () => import("@/pages/ops/OpsLoginPage.vue"),
    meta: { title: "Operasional Internal", robots: "noindex, nofollow, noarchive" },
  },
  {
    path: "/internal/ops",
    redirect: "/internal/ops/tenants",
    component: () => import("@/layouts/OpsLayout.vue"),
    meta: { requiresOpsAuth: true, robots: "noindex, nofollow, noarchive" },
    children: [
      {
        path: "tenants",
        name: "ops-tenants",
        component: () => import("@/pages/ops/OpsTenantsPage.vue"),
        meta: {
          title: "Tenants & Stores",
          requiresOpsAuth: true,
          robots: "noindex, nofollow, noarchive",
        },
      },
      {
        path: "licenses",
        name: "ops-licenses",
        component: () => import("@/pages/ops/OpsLicensesPage.vue"),
        meta: {
          title: "License Keys",
          requiresOpsAuth: true,
          robots: "noindex, nofollow, noarchive",
        },
      },
      {
        path: "audit",
        name: "ops-audit",
        component: () => import("@/pages/ops/OpsAuditPage.vue"),
        meta: { title: "Audit Log", requiresOpsAuth: true, robots: "noindex, nofollow, noarchive" },
      },
    ],
  },

  // Catch-all 404
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: NotFoundPage,
    meta: { title: "404", robots: "noindex, nofollow" },
  },
];
