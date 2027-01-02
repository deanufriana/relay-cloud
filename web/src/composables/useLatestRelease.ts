import { computed, onMounted, ref } from "vue";
import { brand } from "@/config/brand";
import { isMockMode } from "@/lib/api";
import { fetchLatestReleaseManifest } from "@/lib/releases";
import type { UpdateManifest } from "@/lib/types";

export type PlatformId = "windows" | "macos" | "android";

const manifest = ref<UpdateManifest | null>(null);
const loading = ref(true);
const unavailable = ref(false);
let fetchPromise: Promise<void> | null = null;

export function detectVisitorOs(): PlatformId | null {
  if (typeof navigator === "undefined") return null;
  const ua = (navigator.userAgent || "").toLowerCase();
  if (ua.includes("android")) return "android";
  if (ua.includes("win")) return "windows";
  if (ua.includes("mac") && !ua.includes("iphone") && !ua.includes("ipad")) return "macos";
  return null;
}

function findUrl(entries: Record<string, { url?: string }>, needles: string[]): string | null {
  for (const [key, val] of Object.entries(entries)) {
    if (needles.some((n) => key.toLowerCase().includes(n)) && val?.url) {
      return val.url;
    }
  }
  return null;
}

export function loadLatestRelease(): Promise<void> {
  if (typeof window === "undefined") return Promise.resolve();
  if (fetchPromise) return fetchPromise;

  loading.value = true;
  unavailable.value = false;

  fetchPromise = (async () => {
    try {
      if (isMockMode) {
        const { mockUpdateManifest } = await import("@/lib/mockApi");
        manifest.value = mockUpdateManifest;
        return;
      }
      const result = await fetchLatestReleaseManifest({
        updatesManifestUrl: brand.updatesManifestUrl,
        githubReleasesRepo: brand.githubReleasesRepo,
      });
      if (!result) {
        unavailable.value = true;
        fetchPromise = null;
      } else {
        manifest.value = result;
      }
    } catch {
      unavailable.value = true;
      fetchPromise = null;
    } finally {
      loading.value = false;
    }
  })();

  return fetchPromise;
}

export function useLatestRelease() {
  const detectedOs = ref<PlatformId | null>(null);

  onMounted(() => {
    detectedOs.value = detectVisitorOs();
    void loadLatestRelease();
  });

  const platformUrls = computed<Record<PlatformId, string | null>>(() => {
    const entries = manifest.value?.platforms ?? {};
    return {
      windows: findUrl(entries, ["windows", "win32", "x86_64-pc-windows"]),
      macos: findUrl(entries, ["darwin", "macos", "apple"]),
      android: findUrl(entries, ["android", "apk"]),
    };
  });

  return {
    manifest,
    loading,
    unavailable,
    detectedOs,
    platformUrls,
  };
}
