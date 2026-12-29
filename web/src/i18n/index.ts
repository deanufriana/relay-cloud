import { createI18n } from "vue-i18n";
import id from "./locales/id";
import en from "./locales/en";

export type AppLocale = "id" | "en";

const LOCALE_STORAGE_KEY = "tunaique.locale";

const LOCALIZED_PUBLIC_PATHS = new Set([
  "/",
  "/pricing",
  "/download",
  "/signup",
  "/help",
  "/login",
]);

function isValidLocale(value: unknown): value is AppLocale {
  return value === "id" || value === "en";
}

export function stripLocalePrefix(path: string): string {
  if (path === "/en" || path === "/en/") return "/";
  if (path.startsWith("/en/")) return path.slice(3);
  return path;
}

export function isLocalizedPublicPath(path: string): boolean {
  const clean = stripLocalePrefix(path.split(/[?#]/, 1)[0] || "/");
  const normalized = clean.length > 1 ? clean.replace(/\/+$/, "") : clean;
  return LOCALIZED_PUBLIC_PATHS.has(normalized);
}

/**
 * Formats an internal public path for the given locale while preserving
 * query strings and hashes. Non-public paths (e.g. `/app/*`) pass through unchanged.
 */
export function localizePath(rawPath: string, locale: AppLocale): string {
  const match = rawPath.match(/^([^?#]*)(.*)$/);
  const pathname = match?.[1] || "/";
  const suffix = match?.[2] || "";

  if (!isLocalizedPublicPath(pathname)) {
    return rawPath;
  }

  const base = stripLocalePrefix(pathname);
  const normalized = base.length > 1 ? base.replace(/\/+$/, "") : base;

  if (locale === "en") {
    return (normalized === "/" ? "/en" : `/en${normalized}`) + suffix;
  }
  return normalized + suffix;
}

export function resolveInitialLocale(): AppLocale {
  if (typeof window === "undefined") {
    return "id";
  }

  try {
    const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    if (isValidLocale(stored)) return stored;
  } catch {
    // Ignore storage access errors in private/restricted browsing contexts.
  }

  if (typeof navigator !== "undefined") {
    const candidates =
      Array.isArray(navigator.languages) && navigator.languages.length > 0
        ? navigator.languages
        : navigator.language
          ? [navigator.language]
          : [];
    for (const lang of candidates) {
      if (/^en\b/i.test(lang)) return "en";
      if (/^id\b/i.test(lang)) return "id";
    }
  }

  return "id";
}

export function createAppI18n(initialLocale: AppLocale = "id") {
  return createI18n({
    legacy: false,
    locale: initialLocale,
    fallbackLocale: "id",
    messages: {
      id,
      en,
    },
  });
}

export function persistLocale(locale: AppLocale): void {
  if (typeof window !== "undefined") {
    try {
      window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
    } catch {
      // Ignore storage access errors.
    }
  }
  syncHtmlLang(locale);
}

export function syncHtmlLang(locale: AppLocale): void {
  if (typeof document !== "undefined") {
    document.documentElement.lang = locale;
  }
}
