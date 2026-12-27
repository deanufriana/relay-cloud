import type { RouteRecordRaw } from "vue-router";
import { defaultDescription } from "@/config/brand";
import HomePage from "@/pages/HomePage.vue";
import PricingPage from "@/pages/PricingPage.vue";
import DownloadPage from "@/pages/DownloadPage.vue";
import LoginPage from "@/pages/LoginPage.vue";
import HelpPage from "@/pages/HelpPage.vue";
import NotFoundPage from "@/pages/NotFoundPage.vue";

export const routes: RouteRecordRaw[] = [
  // Public SEO-indexed marketing routes
  {
    path: "/",
    name: "home",
    component: HomePage,
    meta: {
      title: "Kasir Modern Tanpa Hambatan",
      description: defaultDescription,
      robots: "index, follow",
    },
  },
  {
    path: "/pricing",
    name: "pricing",
    component: PricingPage,
    meta: {
      title: "Harga & Paket",
      description:
        "Bandingkan paket Tunaique Beli Putus Offline dan langganan Cloud Multi-Cabang. Harga transparan, uji coba gratis 30 hari, tanpa kartu kredit.",
      robots: "index, follow",
    },
  },
  {
    path: "/download",
    name: "download",
    component: DownloadPage,
    meta: {
      title: "Unduh Aplikasi Kasir",
      description:
        "Unduh aplikasi kasir Tunaique untuk Windows dan macOS. Coba gratis 30 hari, tetap jalan offline, mendukung printer thermal dan barcode scanner USB.",
      robots: "index, follow",
    },
  },
  {
    path: "/signup",
    name: "signup",
    component: LoginPage,
    meta: {
      title: "Coba Gratis 30 Hari",
      description:
        "Coba Tunaique gratis 30 hari. Daftar akun owner untuk mengelola toko, stok, laporan, dan cabang dari web console.",
      robots: "index, follow",
    },
  },
  {
    path: "/help",
    name: "help",
    component: HelpPage,
    meta: {
      title: "Bantuan & FAQ",
      description:
        "Pertanyaan umum seputar Tunaique: dukungan printer thermal 58/80mm, barcode scanner USB, upgrade Offline ke Online, dan keamanan data toko.",
      robots: "index, follow",
    },
  },

  // Tunaique Web Console (admin, owner)
  {
    path: "/login",
    name: "login",
    component: LoginPage,
    meta: { title: "Masuk ke Tunaique", robots: "noindex, nofollow" },
  },
  {
    path: "/app",
    redirect: "/app/overview",
    component: () => import("@/layouts/OwnerLayout.vue"),
    meta: { requiresOwnerAuth: true, robots: "noindex, nofollow" },
    children: [
      {
        path: "transactions",
        name: "app-transactions",
        component: () => import("@/pages/app/TransactionsPage.vue"),
        meta: {
          title: "Transaksi",
          requiresOwnerAuth: true,
          minRole: "admin",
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
          minRole: "admin",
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
          minRole: "admin",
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
          minRole: "admin",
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
          minRole: "admin",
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
