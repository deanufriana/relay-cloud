<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { Download, Monitor, Laptop, Terminal, AlertCircle } from "lucide-vue-next";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import { brand } from "@/config/brand";
import { isMockMode } from "@/lib/api";
import type { UpdateManifest } from "@/lib/types";
import { formatDateTime } from "@/lib/utils";

const loading = ref(true);
const manifest = ref<UpdateManifest | null>(null);
const unavailable = ref(false);

onMounted(async () => {
  if (isMockMode) {
    const { mockUpdateManifest } = await import("@/lib/mockApi");
    manifest.value = mockUpdateManifest;
    loading.value = false;
    return;
  }
  try {
    const res = await fetch(brand.updatesManifestUrl, { headers: { Accept: "application/json" } });
    if (!res.ok) {
      unavailable.value = true;
      return;
    }
    manifest.value = (await res.json()) as UpdateManifest;
  } catch {
    unavailable.value = true;
  } finally {
    loading.value = false;
  }
});

const platforms = computed(() => {
  const entries = manifest.value?.platforms ?? {};
  const findUrl = (needles: string[]) => {
    for (const [key, val] of Object.entries(entries)) {
      if (needles.some((n) => key.toLowerCase().includes(n)) && val?.url) {
        return val.url;
      }
    }
    return null;
  };

  return [
    {
      id: "windows",
      name: "Windows",
      subtitle: "Windows 10 / 11 (64-bit)",
      icon: Monitor,
      url: findUrl(["windows", "win32", "x86_64-pc-windows"]),
    },
    {
      id: "macos",
      name: "macOS",
      subtitle: "Apple Silicon & Intel",
      icon: Laptop,
      url: findUrl(["darwin", "macos", "apple"]),
    },
    {
      id: "linux",
      name: "Linux",
      subtitle: "AppImage / DEB (64-bit)",
      icon: Terminal,
      url: findUrl(["linux", "appimage"]),
    },
  ];
});
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-4xl px-4 md:px-6">
        <div class="text-center max-w-2xl mx-auto">
          <h1 class="text-3xl md:text-4xl font-bold tracking-tight text-foreground">
            Unduh RelayPOS Desktop
          </h1>
          <p class="mt-3 text-muted-foreground">
            Aplikasi kasir native berkecepatan tinggi dengan SQLite lokal, pintasan keyboard, dan
            dukungan printer thermal 58/80mm.
          </p>
          <p
            v-if="manifest?.version"
            class="mt-4 inline-flex items-center gap-2 rounded-full bg-primary-soft px-3 py-1 text-xs font-mono font-medium text-primary"
          >
            Versi terbaru: v{{ manifest.version }}
            <span v-if="manifest.pub_date" class="text-muted-foreground">
              · {{ formatDateTime(manifest.pub_date) }}
            </span>
          </p>
        </div>

        <div
          v-if="unavailable"
          class="mt-8 rounded-xl border border-border bg-surface-subtle p-4 flex items-start gap-3 text-sm text-muted-foreground"
        >
          <AlertCircle class="h-5 w-5 shrink-0 text-amber-600 mt-0.5" />
          <p>
            Manifest rilis otomatis (<span class="font-mono text-xs">/updates/latest.json</span>)
            belum dikonfigurasi di server ini. Hubungi tim dukungan kami untuk tautan installer
            terbaru.
          </p>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-3">
          <div
            v-for="platform in platforms"
            :key="platform.id"
            class="rounded-xl border border-border bg-card p-6 flex flex-col justify-between gap-6 shadow-xs"
          >
            <div class="space-y-3">
              <div
                class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
              >
                <component :is="platform.icon" class="h-5 w-5" />
              </div>
              <div>
                <h2 class="text-lg font-semibold text-foreground">{{ platform.name }}</h2>
                <p class="text-xs text-muted-foreground">{{ platform.subtitle }}</p>
              </div>
            </div>

            <a v-if="platform.url && !loading" :href="platform.url" class="block">
              <Button class="w-full">
                <Download class="h-4 w-4" />
                Unduh {{ platform.name }}
              </Button>
            </a>
            <a
              v-else
              :href="brand.supportWhatsapp"
              target="_blank"
              rel="noopener noreferrer"
              class="block"
            >
              <Button variant="outline" class="w-full" :disabled="loading">
                {{ loading ? "Memeriksa rilis..." : "Minta Installer" }}
              </Button>
            </a>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
