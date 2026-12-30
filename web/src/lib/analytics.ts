import { nextTick } from "vue";
import type { Router } from "vue-router";
import { formatPageTitle } from "@/config/brand";

declare global {
  interface Window {
    dataLayer: unknown[];
    gtag?: (...args: unknown[]) => void;
  }
}

export type AnalyticsConsent = "accepted" | "declined" | null;

export const CONSENT_STORAGE_KEY = "tunaique_cookie_consent";

let activeRouter: Router | null = null;
let loaded = false;

export function getAnalyticsConsent(): AnalyticsConsent {
  if (typeof window === "undefined") return null;
  try {
    const value = window.localStorage?.getItem(CONSENT_STORAGE_KEY);
    return value === "accepted" || value === "declined" ? value : null;
  } catch {
    return null;
  }
}

export function setAnalyticsConsent(value: Exclude<AnalyticsConsent, null>): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage?.setItem(CONSENT_STORAGE_KEY, value);
  } catch {
    // Ignore storage errors (private browsing, quota, etc.).
  }
}

export function hasAnalyticsConfigured(): boolean {
  return Boolean(import.meta.env.VITE_GA_MEASUREMENT_ID);
}

export function trackEvent(name: string, params?: Record<string, string | number | boolean>): void {
  if (typeof window === "undefined") return;
  window.gtag?.("event", name, params);
}

function reportPageView(to: { path: string; fullPath: string; meta: Record<string, unknown> }) {
  if (to.path.startsWith("/internal")) return;
  const pageLocale =
    to.meta.locale === "en" || to.meta.locale === "id"
      ? to.meta.locale
      : document.documentElement?.lang || "id";

  // Wait one tick so @unhead/vue finishes updating document.title for the new route/locale.
  void nextTick(() => {
    trackEvent("page_view", {
      page_title: document.title || formatPageTitle(to.meta.title as string | undefined),
      page_location: window.location.href,
      page_path: to.fullPath,
      page_locale: pageLocale,
    });
  });
}

function loadGtag(router: Router) {
  const measurementId = import.meta.env.VITE_GA_MEASUREMENT_ID;
  if (!measurementId || loaded) return;
  loaded = true;

  window.dataLayer = window.dataLayer || [];
  window.gtag = function gtag() {
    // The gtag snippet expects the Arguments object in dataLayer.
    window.dataLayer.push(arguments);
  };
  window.gtag("js", new Date());
  window.gtag("config", measurementId, { send_page_view: false });

  const script = document.createElement("script");
  script.async = true;
  script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(measurementId)}`;
  document.head.appendChild(script);

  router.afterEach((to, _from, failure) => {
    if (failure) return;
    reportPageView(to);
  });
}

// Loads GA4 only when VITE_GA_MEASUREMENT_ID is set AND the user has accepted cookies.
export function initAnalytics(router: Router) {
  activeRouter = router;
  if (!hasAnalyticsConfigured()) return;
  if (getAnalyticsConsent() === "accepted") {
    loadGtag(router);
  }
}

export function acceptAnalyticsConsent() {
  setAnalyticsConsent("accepted");
  if (!hasAnalyticsConfigured() || !activeRouter) return;
  const wasLoaded = loaded;
  loadGtag(activeRouter);
  if (!wasLoaded && activeRouter.currentRoute?.value) {
    reportPageView(activeRouter.currentRoute.value);
  }
}

export function declineAnalyticsConsent() {
  setAnalyticsConsent("declined");
}

// Test helper to reset module-level loader flag between unit tests.
export function __resetAnalyticsForTest() {
  activeRouter = null;
  loaded = false;
}
