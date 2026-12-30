import { nextTick } from "vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import type { NavigationFailure, RouteLocationNormalized, Router } from "vue-router";
import {
  __resetAnalyticsForTest,
  acceptAnalyticsConsent,
  CONSENT_STORAGE_KEY,
  declineAnalyticsConsent,
  initAnalytics,
} from "@/lib/analytics";

type AfterEachHook = (
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  failure?: NavigationFailure | void,
) => unknown;

function createFakeRouter() {
  let hook: AfterEachHook | undefined;
  const router = {
    afterEach(fn: AfterEachHook) {
      hook = fn;
      return () => {};
    },
  } as unknown as Router;
  return {
    router,
    navigate(path: string, title?: string, failure?: NavigationFailure) {
      const to = {
        path,
        fullPath: path,
        meta: title ? { title } : {},
      } as RouteLocationNormalized;
      hook?.(to, to, failure);
    },
  };
}

describe("initAnalytics", () => {
  const appended: Array<{ async?: boolean; src?: string }> = [];
  const store = new Map<string, string>();

  beforeEach(() => {
    __resetAnalyticsForTest();
    appended.length = 0;
    store.clear();
    vi.stubGlobal("window", {
      location: { href: "https://tunaique.app/pricing" },
      localStorage: {
        getItem: (key: string) => store.get(key) ?? null,
        setItem: (key: string, value: string) => store.set(key, value),
      },
    });
    vi.stubGlobal("document", {
      createElement: () => ({}),
      head: {
        appendChild: (el: { async?: boolean; src?: string }) => {
          appended.push(el);
          return el;
        },
      },
    });
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.unstubAllGlobals();
  });

  it("does nothing when VITE_GA_MEASUREMENT_ID is empty", () => {
    vi.stubEnv("VITE_GA_MEASUREMENT_ID", "");
    store.set(CONSENT_STORAGE_KEY, "accepted");
    const { router } = createFakeRouter();

    initAnalytics(router);

    expect(appended).toHaveLength(0);
    expect(window.gtag).toBeUndefined();
  });

  it("waits for consent before loading gtag", () => {
    vi.stubEnv("VITE_GA_MEASUREMENT_ID", "G-TEST123456");
    const { router } = createFakeRouter();

    initAnalytics(router);
    expect(appended).toHaveLength(0);

    declineAnalyticsConsent();
    expect(store.get(CONSENT_STORAGE_KEY)).toBe("declined");
    expect(appended).toHaveLength(0);

    acceptAnalyticsConsent();
    expect(store.get(CONSENT_STORAGE_KEY)).toBe("accepted");
    expect(appended).toHaveLength(1);
  });

  it("loads gtag and reports normal page views while skipping /internal and failures", async () => {
    vi.stubEnv("VITE_GA_MEASUREMENT_ID", "G-TEST123456");
    store.set(CONSENT_STORAGE_KEY, "accepted");
    const { router, navigate } = createFakeRouter();

    initAnalytics(router);

    expect(appended).toHaveLength(1);
    expect(appended[0]?.src).toBe("https://www.googletagmanager.com/gtag/js?id=G-TEST123456");

    navigate("/pricing", "Harga & Paket");
    navigate("/internal/ops/tenants", "Tenants & Stores");
    navigate("/download", "Unduh Aplikasi Kasir", { type: 4 } as NavigationFailure);
    await nextTick();

    const events = window.dataLayer.map((args) => Array.from(args as ArrayLike<unknown>));
    const pageViews = events.filter((e) => e[0] === "event" && e[1] === "page_view");
    expect(pageViews).toHaveLength(1);
    expect(pageViews[0]?.[2]).toEqual({
      page_title: "Harga & Paket — Tunaique",
      page_location: "https://tunaique.app/pricing",
      page_path: "/pricing",
      page_locale: "id",
    });
  });
});
