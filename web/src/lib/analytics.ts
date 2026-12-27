import type { Router } from "vue-router";
import { formatPageTitle } from "@/config/brand";

declare global {
  interface Window {
    dataLayer: unknown[];
    gtag?: (...args: unknown[]) => void;
  }
}

// Loads GA4 only when VITE_GA_MEASUREMENT_ID is set at build time.
export function initAnalytics(router: Router) {
  const measurementId = import.meta.env.VITE_GA_MEASUREMENT_ID;
  if (!measurementId) return;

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
    // Never report internal ops routes to analytics.
    if (to.path.startsWith("/internal")) return;
    window.gtag?.("event", "page_view", {
      page_title: formatPageTitle(to.meta.title),
      page_location: window.location.href,
      page_path: to.fullPath,
    });
  });
}
