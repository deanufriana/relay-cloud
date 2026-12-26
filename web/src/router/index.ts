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

  // RelayPOS Web Console (kasir, admin, owner)
  {
    path: "/login",
    name: "login",
    component: () => import("@/pages/LoginPage.vue"),
    meta: { title: "Masuk ke RelayPOS", robots: "noindex, nofollow" },
  },
  {
    path: "/app",
    redirect: "/app/overview",
    component: () => import("@/layouts/OwnerLayout.vue"),
    meta: { requiresOwnerAuth: true, robots: "noindex, nofollow" },
    children: [
      {
        path: "pos",
        name: "app-pos",
        component: () => import("@/pages/app/PosPage.vue"),
        meta: {
          title: "Kasir / POS",
          requiresOwnerAuth: true,
          minRole: "kasir",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "transactions",
        name: "app-transactions",
        component: () => import("@/pages/app/TransactionsPage.vue"),
        meta: {
          title: "Transaksi",
          requiresOwnerAuth: true,
          minRole: "kasir",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "overview",
        name: "app-overview",
        component: () => import("@/pages/app/OverviewPage.vue"),
        meta: {
          title: "Overview",
          requiresOwnerAuth: true,
          minRole: "kasir",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "products",
        name: "app-products",
        component: () => import("@/pages/app/ProductsPage.vue"),
        meta: {
          title: "Produk & Stok",
          requiresOwnerAuth: true,
          minRole: "kasir",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "catalogue",
        name: "app-catalogue",
        component: () => import("@/pages/app/CataloguePage.vue"),
        meta: {
          title: "Kategori & Satuan",
          requiresOwnerAuth: true,
          minRole: "kasir",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "reports",
        name: "app-reports",
        component: () => import("@/pages/app/ReportsPage.vue"),
        meta: {
          title: "Laporan",
          requiresOwnerAuth: true,
          minRole: "admin",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "staff",
        name: "app-staff",
        component: () => import("@/pages/app/StaffPage.vue"),
        meta: {
          title: "Staff & Roles",
          requiresOwnerAuth: true,
          minRole: "admin",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "settings",
        name: "app-settings",
        component: () => import("@/pages/app/SettingsPage.vue"),
        meta: {
          title: "Pengaturan Toko",
          requiresOwnerAuth: true,
          minRole: "admin",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "branches",
        name: "app-branches",
        component: () => import("@/pages/app/BranchesPage.vue"),
        meta: {
          title: "Cabang & Lisensi",
          requiresOwnerAuth: true,
          minRole: "admin",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "account",
        name: "app-account",
        component: () => import("@/pages/app/AccountPage.vue"),
        meta: {
          title: "Akun Saya",
          requiresOwnerAuth: true,
          minRole: "kasir",
          robots: "noindex, nofollow",
        },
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
