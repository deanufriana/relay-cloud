import type { RouteRecordRaw } from "vue-router";
import { defaultDescription } from "@/config/brand";
import HomePage from "@/pages/HomePage.vue";
import PricingPage from "@/pages/PricingPage.vue";
import DownloadPage from "@/pages/DownloadPage.vue";
import LoginPage from "@/pages/LoginPage.vue";
import ForgotPasswordPage from "@/pages/ForgotPasswordPage.vue";
import ResetPasswordPage from "@/pages/ResetPasswordPage.vue";
import VerifyEmailPage from "@/pages/VerifyEmailPage.vue";
import HelpPage from "@/pages/HelpPage.vue";
import PrivacyPolicyPage from "@/pages/PrivacyPolicyPage.vue";
import TermsOfServicePage from "@/pages/TermsOfServicePage.vue";
import DeleteAccountPage from "@/pages/DeleteAccountPage.vue";
import NotFoundPage from "@/pages/NotFoundPage.vue";

const publicMarketingRoutes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "home",
    component: HomePage,
    beforeEnter: () => {
      if (typeof window !== "undefined") {
        const host = window.location.hostname.toLowerCase();
        const apex = "tunaique.app";
        if (host.endsWith(`.${apex}`)) {
          const sub = host.slice(0, -(apex.length + 1));
          if (sub && sub !== "www" && !sub.includes(".")) {
            return { name: "public-store-menu", params: { slug: sub }, replace: true };
          }
        }
      }
      return true;
    },
    meta: {
      locale: "id",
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
      locale: "id",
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
      locale: "id",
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
      locale: "id",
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
      locale: "id",
      title: "Bantuan & FAQ",
      description:
        "Pertanyaan umum seputar Tunaique: dukungan printer thermal 58/80mm, barcode scanner USB, upgrade Offline ke Online, dan keamanan data toko.",
      robots: "index, follow",
    },
  },
  {
    path: "/privacy",
    name: "privacy",
    component: PrivacyPolicyPage,
    meta: {
      locale: "id",
      title: "Kebijakan Privasi",
      description:
        "Kebijakan Privasi Tunaique: informasi yang dikumpulkan, penggunaan data, keamanan, retensi, dan hak penghapusan akun.",
      robots: "index, follow",
    },
  },
  {
    path: "/terms",
    name: "terms",
    component: TermsOfServicePage,
    meta: {
      locale: "id",
      title: "Syarat & Ketentuan",
      description: "Syarat & Ketentuan penggunaan layanan aplikasi kasir dan web console Tunaique.",
      robots: "index, follow",
    },
  },
  {
    path: "/delete-account",
    name: "delete-account",
    component: DeleteAccountPage,
    meta: {
      locale: "id",
      title: "Hapus Akun & Data",
      description:
        "Ajukan penghapusan permanen akun Tunaique beserta data cloud terkait dengan mudah dan transparan.",
      robots: "index, follow",
    },
  },
  {
    path: "/login",
    name: "login",
    component: LoginPage,
    meta: { locale: "id", title: "Masuk ke Tunaique", robots: "noindex, nofollow" },
  },
  {
    path: "/forgot-password",
    name: "forgot-password",
    component: ForgotPasswordPage,
    meta: { locale: "id", title: "Lupa Password", robots: "noindex, nofollow" },
  },
  {
    path: "/reset-password",
    name: "reset-password",
    component: ResetPasswordPage,
    meta: { locale: "id", title: "Reset Password", robots: "noindex, nofollow" },
  },
  {
    path: "/verify-email",
    name: "verify-email",
    component: VerifyEmailPage,
    meta: { locale: "id", title: "Verifikasi Email", robots: "noindex, nofollow" },
  },
];

const englishPublicRoutes: RouteRecordRaw[] = publicMarketingRoutes.map((route) => ({
  ...route,
  path: route.path === "/" ? "/en" : `/en${route.path}`,
  name: `${String(route.name)}-en`,
  meta: {
    ...route.meta,
    locale: "en",
  },
}));

export const routes: RouteRecordRaw[] = [
  // Public SEO-indexed marketing routes (ID at root, EN under /en/*)
  ...publicMarketingRoutes,
  ...englishPublicRoutes,

  // Public QR table menu (online mode only; unauthenticated)
  {
    path: "/m/:token",
    name: "public-table-menu",
    component: () => import("@/pages/PublicMenuPage.vue"),
    meta: { title: "Menu Meja", robots: "noindex, nofollow" },
  },
  // Public store menu by custom subdomain slug (Feature 2)
  {
    path: "/store/:slug",
    name: "public-store-menu",
    component: () => import("@/pages/PublicMenuPage.vue"),
    meta: { title: "Menu Toko", robots: "index, follow" },
  },

  // Tunaique Web Console (admin, owner)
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
          title: "Ringkasan",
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
          title: "Produk",
          requiresOwnerAuth: true,
          minRole: "admin",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "tables",
        name: "app-tables",
        component: () => import("@/pages/app/TablesPage.vue"),
        meta: {
          title: "Meja",
          requiresOwnerAuth: true,
          minRole: "admin",
          robots: "noindex, nofollow",
        },
      },
      {
        path: "expenses",
        name: "app-expenses",
        component: () => import("@/pages/app/ExpensesPage.vue"),
        meta: {
          title: "Pengeluaran",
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
          title: "Staf",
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
          title: "Pengaturan",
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
          title: "Cabang",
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
          title: "Akun",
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
