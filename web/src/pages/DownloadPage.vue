<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { Download, Monitor, Laptop, Smartphone, AlertCircle } from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import InstallationGuide from "@/components/marketing/InstallationGuide.vue";
import { brand } from "@/config/brand";
import { isMockMode } from "@/lib/api";
import { fetchLatestReleaseManifest } from "@/lib/releases";
import type { UpdateManifest } from "@/lib/types";
import { formatDateTime } from "@/lib/utils";

const { t } = useI18n();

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
  const result = await fetchLatestReleaseManifest({
    updatesManifestUrl: brand.updatesManifestUrl,
    githubReleasesRepo: brand.githubReleasesRepo,
  });
  if (!result) {
    unavailable.value = true;
  } else {
    manifest.value = result;
  }
  loading.value = false;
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
      subtitle: t("marketing.download.windowsSubtitle"),
      icon: Monitor,
      url: findUrl(["windows", "win32", "x86_64-pc-windows"]),
    },
    {
      id: "macos",
      name: "macOS",
      subtitle: t("marketing.download.macosSubtitle"),
      icon: Laptop,
      url: findUrl(["darwin", "macos", "apple"]),
      comingSoon: false,
    },
    {
      id: "android",
      name: "Android",
      subtitle: t("marketing.download.androidSubtitle"),
      icon: Smartphone,
      url: null,
      comingSoon: true,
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
            {{ t("marketing.download.title") }}
          </h1>
          <p class="mt-3 text-muted-foreground">
            {{ t("marketing.download.subtitle") }}
          </p>
          <p
            v-if="manifest?.version"
            class="mt-4 inline-flex items-center gap-2 rounded-full bg-primary-soft px-3 py-1 text-xs font-mono font-medium text-primary"
          >
            {{ t("marketing.download.latestVersion", { version: manifest.version }) }}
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
            {{ t("marketing.download.unavailable") }}
          </p>
        </div>

        <div class="mt-10 mx-auto max-w-3xl grid grid-cols-1 gap-4 md:grid-cols-3">
          <div
            v-for="platform in platforms"
            :key="platform.id"
            :class="[
              'rounded-xl border p-6 flex flex-col justify-between gap-6 shadow-xs',
              platform.comingSoon
                ? 'border-dashed border-border bg-surface-subtle/60'
                : 'border-border bg-card',
            ]"
          >
            <div class="space-y-3">
              <div class="flex items-center justify-between gap-2">
                <div
                  class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
                >
                  <component :is="platform.icon" class="h-5 w-5" />
                </div>
                <span
                  v-if="platform.comingSoon"
                  class="rounded-full border border-border bg-background px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground"
                >
                  {{ t("marketing.download.comingSoonBadge") }}
                </span>
              </div>
              <div>
                <h2 class="text-lg font-semibold text-foreground">{{ platform.name }}</h2>
                <p class="text-xs text-muted-foreground">{{ platform.subtitle }}</p>
                <p
                  v-if="platform.comingSoon"
                  class="mt-2 text-xs leading-relaxed text-muted-foreground"
                >
                  {{ t("marketing.download.androidNote") }}
                </p>
              </div>
            </div>

            <Button v-if="platform.comingSoon" variant="outline" class="w-full" disabled>
              {{ t("marketing.download.comingSoonBtn") }}
            </Button>
            <a v-else-if="platform.url && !loading" :href="platform.url" class="block">
              <Button class="w-full">
                <Download class="h-4 w-4" />
                {{ t("marketing.download.downloadBtn", { platform: platform.name }) }}
              </Button>
            </a>
            <a v-else :href="`mailto:${brand.supportEmail}`" class="block">
              <Button variant="outline" class="w-full" :disabled="loading">
                {{
                  loading
                    ? t("marketing.download.checkingRelease")
                    : t("marketing.download.requestInstaller")
                }}
              </Button>
            </a>
          </div>
        </div>

        <p class="mt-5 text-center text-xs text-muted-foreground">
          {{ t("marketing.download.troubleOpening") }}
          <a
            href="#panduan-instalasi"
            class="font-medium text-primary underline-offset-4 hover:underline"
            >{{ t("marketing.download.viewGuide") }}</a
          >
        </p>

        <InstallationGuide />
      </div>
    </section>
  </MarketingLayout>
</template>
