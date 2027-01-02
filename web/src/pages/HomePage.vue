<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import {
  ArrowRight,
  BellRing,
  Check,
  Cloud,
  DatabaseBackup,
  Download,
  HardDrive,
  Keyboard,
  Laptop,
  Mail,
  Minus,
  Monitor,
  Plus,
  Printer,
  QrCode,
  ShieldCheck,
  Smartphone,
  Store,
  X,
  Zap,
} from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import PosPreviewFrame from "@/components/marketing/PosPreviewFrame.vue";
import QrMenuPreviewDialog from "@/components/marketing/QrMenuPreviewDialog.vue";
import Button from "@/components/ui/Button.vue";
import Badge from "@/components/ui/Badge.vue";
import { Card, CardContent } from "@/components/ui/card";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import Accordion, { type FaqItem } from "@/components/ui/Accordion.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { brand } from "@/config/brand";
import { isMockMode } from "@/lib/api";
import { fetchLatestReleaseManifest } from "@/lib/releases";
import type { UpdateManifest } from "@/lib/types";
import { calcMonthlyTotal, usePublicPricing } from "@/composables/usePublicPricing";
import { localizePath } from "@/i18n";
import { formatIDR } from "@/lib/utils";

const { locale, t } = useI18n();
const {
  pricing,
  branchMonthlyLabel,
  branchAnnualLabel,
  branchAnnualSavingsLabel,
  extraSeatAddonLabel,
} = usePublicPricing();
const lp = (path: string) => localizePath(path, locale.value === "en" ? "en" : "id");
const posDemoRef = useTemplateRef<InstanceType<typeof PosPreviewFrame>>("posDemo");
const securityRole = ref<"cashier" | "owner">("cashier");
const qrPreviewOpen = ref(false);
const activeQrStep = ref<1 | 2 | 3>(1);
const releaseManifest = ref<UpdateManifest | null>(null);

onMounted(async () => {
  if (isMockMode) {
    const { mockUpdateManifest } = await import("@/lib/mockApi");
    releaseManifest.value = mockUpdateManifest;
    return;
  }
  releaseManifest.value = await fetchLatestReleaseManifest({
    updatesManifestUrl: brand.updatesManifestUrl,
    githubReleasesRepo: brand.githubReleasesRepo,
  });
});

const heroDownloads = computed(() => {
  const entries = releaseManifest.value?.platforms ?? {};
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
      id: "android",
      label: t("marketing.home.hero.downloadAndroidLabel"),
      icon: Smartphone,
      url: findUrl(["android", "apk"]),
    },
    {
      id: "windows",
      label: t("marketing.home.hero.downloadWindowsLabel"),
      icon: Monitor,
      url: findUrl(["windows", "win32", "x86_64-pc-windows"]),
    },
    {
      id: "macos",
      label: t("marketing.home.hero.downloadMacosLabel"),
      icon: Laptop,
      url: findUrl(["darwin", "macos", "apple"]),
    },
  ];
});

// Receipt preview toggle (#1)
const receiptSize = ref<"58" | "80">("58");
const receiptSizeModel = computed<string>({
  get: () => receiptSize.value,
  set: (val) => {
    if (val === "58" || val === "80") receiptSize.value = val;
  },
});
const receiptMode = ref<"cloud" | "offline">("cloud");
const receiptModeModel = computed<string>({
  get: () => receiptMode.value,
  set: (val) => {
    if (val === "cloud" || val === "offline") receiptMode.value = val;
  },
});

const receiptPreviewText = computed(() => {
  const width = receiptSize.value === "80" ? 32 : 24;
  const divider = "-".repeat(width);
  const inv = receiptMode.value === "offline" ? "OFF-T01-20261226-0001" : "INV-T01-20261226-0042";
  const line = (label: string, value: string) =>
    `${label}${value.padStart(Math.max(1, width - label.length))}`;
  const rows = [
    "TUNAIQUE STORE",
    inv,
    divider,
    line(t("marketing.home.features.receiptSampleItem1"), "50.000"),
    line(t("marketing.home.features.receiptSampleItem2"), "35.000"),
    divider,
  ];
  if (receiptMode.value === "offline") {
    rows.push(line(t("marketing.home.features.receiptRoundingLabel"), "-300"));
  }
  rows.push(line("TOTAL", receiptMode.value === "offline" ? "84.700" : "85.000"));
  return rows.join("\n");
});

// Keyboard shortcut preview (#2)
const activeShortcut = ref<"f2" | "camera" | "f8" | "esc">("f2");
const shortcutItems = computed(() => [
  {
    key: "f2" as const,
    label: t("marketing.home.features.keySearch"),
    hint: t("marketing.home.features.shortcutHintF2"),
  },
  {
    key: "camera" as const,
    label: t("marketing.home.features.keyCamera"),
    hint: t("marketing.home.features.shortcutHintCamera"),
  },
  {
    key: "f8" as const,
    label: t("marketing.home.features.keyPay"),
    hint: t("marketing.home.features.shortcutHintF8"),
  },
  {
    key: "esc" as const,
    label: t("marketing.home.features.keyClear"),
    hint: t("marketing.home.features.shortcutHintEsc"),
  },
]);
const activeShortcutHint = computed(
  () => shortcutItems.value.find((s) => s.key === activeShortcut.value)?.hint ?? "",
);

// QR product label preview (#4)
const qrProductItems = computed(() => [
  {
    id: "kopi",
    label: t("marketing.home.features.qrSheetItem1"),
    price: 25000,
    sku: "KOP-001",
  },
  {
    id: "croissant",
    label: t("marketing.home.features.qrSheetItem2"),
    price: 35000,
    sku: "PST-004",
  },
  {
    id: "matcha",
    label: t("marketing.home.features.qrSheetItem3"),
    price: 32000,
    sku: "NCF-002",
  },
  {
    id: "americano",
    label: t("marketing.home.features.qrSheetItem4"),
    price: 22000,
    sku: "KOP-003",
  },
]);
const selectedQrProductId = ref("kopi");
const selectedQrProduct = computed(
  () =>
    qrProductItems.value.find((item) => item.id === selectedQrProductId.value) ??
    qrProductItems.value[0],
);

// Multi-branch period switcher (#3)
const branchPeriod = ref<"today" | "7d" | "all">("today");
const branchPeriodModel = computed<string>({
  get: () => branchPeriod.value,
  set: (val) => {
    if (val === "today" || val === "7d" || val === "all") branchPeriod.value = val;
  },
});
const branchStats = computed(() => {
  if (branchPeriod.value === "7d") {
    return [
      {
        label: t("marketing.home.features.branch1"),
        revenue: t("marketing.home.features.branch7d1"),
        pct: 92,
      },
      {
        label: t("marketing.home.features.branch2"),
        revenue: t("marketing.home.features.branch7d2"),
        pct: 79,
      },
    ];
  }
  if (branchPeriod.value === "all") {
    return [
      {
        label: t("marketing.home.features.branch1"),
        revenue: t("marketing.home.features.branchAll1"),
        pct: 96,
      },
      {
        label: t("marketing.home.features.branch2"),
        revenue: t("marketing.home.features.branchAll2"),
        pct: 81,
      },
    ];
  }
  return [
    {
      label: t("marketing.home.features.branch1"),
      revenue: t("marketing.home.features.branchToday1"),
      pct: 88,
    },
    {
      label: t("marketing.home.features.branch2"),
      revenue: t("marketing.home.features.branchToday2"),
      pct: 76,
    },
  ];
});

// Pricing estimator (#5)
const estBranches = ref(1);
const estTerminals = ref(2);
const estMonthlyIdr = computed(() => {
  const extraSeats = Math.max(0, estTerminals.value - 2);
  return calcMonthlyTotal(pricing.value, extraSeats) * estBranches.value;
});
const estAnnualIdr = computed(() => estMonthlyIdr.value * pricing.value.annualMonths);
const estAnnualMonthlyEqIdr = computed(() => Math.round(estAnnualIdr.value / 12));

// Connect QR demo -> Hero POS (#6)
function handleQrOrderSent(items: { posId: string; qty: number }[]) {
  posDemoRef.value?.receiveQrOrder(items);
}

function scrollToPosDemo() {
  if (typeof document === "undefined") return;
  document.getElementById("pos-demo")?.scrollIntoView({ behavior: "smooth", block: "center" });
}
const securityRoleModel = computed<string>({
  get: () => securityRole.value,
  set: (val) => {
    if (val === "cashier" || val === "owner") securityRole.value = val;
  },
});

const vsCloudRows = computed(() => [
  {
    key: "internetDown",
    situation: t("marketing.home.comparison.rows.internetDown.situation"),
    other: t("marketing.home.comparison.rows.internetDown.other"),
    tunaique: t("marketing.home.comparison.rows.internetDown.tunaique"),
  },
  {
    key: "lateRenewal",
    situation: t("marketing.home.comparison.rows.lateRenewal.situation"),
    other: t("marketing.home.comparison.rows.lateRenewal.other"),
    tunaique: t("marketing.home.comparison.rows.lateRenewal.tunaique"),
  },
  {
    key: "singleStore",
    situation: t("marketing.home.comparison.rows.singleStore.situation"),
    other: t("marketing.home.comparison.rows.singleStore.other"),
    tunaique: t("marketing.home.comparison.rows.singleStore.tunaique"),
  },
  {
    key: "costLeak",
    situation: t("marketing.home.comparison.rows.costLeak.situation"),
    other: t("marketing.home.comparison.rows.costLeak.other"),
    tunaique: t("marketing.home.comparison.rows.costLeak.tunaique"),
  },
  {
    key: "dataExport",
    situation: t("marketing.home.comparison.rows.dataExport.situation"),
    other: t("marketing.home.comparison.rows.dataExport.other"),
    tunaique: t("marketing.home.comparison.rows.dataExport.tunaique"),
  },
]);

const offlinePreviewFeatures = computed(() => [
  t("marketing.pricing.plans.freeOffline.features.f1"),
  t("marketing.pricing.plans.freeOffline.features.f2"),
  t("marketing.pricing.plans.freeOffline.features.f3"),
  t("marketing.pricing.plans.freeOffline.features.f4"),
]);

const onlinePreviewFeatures = computed(() => [
  t("marketing.pricing.plans.onlineBranch.features.f1"),
  t("marketing.pricing.plans.onlineBranch.features.f2"),
  t("marketing.pricing.plans.onlineBranch.features.f3"),
  t("marketing.pricing.plans.onlineBranch.features.f4"),
]);

const previewFaq = computed<FaqItem[]>(() => [
  {
    id: "qr-table-order",
    question: t("marketing.home.faq.items.qrTableOrder.question"),
    answer: t("marketing.home.faq.items.qrTableOrder.answer"),
  },
  {
    id: "offline-upgrade",
    question: t("marketing.home.faq.items.offlineUpgrade.question"),
    answer: t("marketing.home.faq.items.offlineUpgrade.answer"),
  },
  {
    id: "expired-floor",
    question: t("marketing.home.faq.items.expiredFloor.question"),
    answer: t("marketing.home.faq.items.expiredFloor.answer"),
  },
  {
    id: "hardware",
    question: t("marketing.home.faq.items.hardware.question"),
    answer: t("marketing.home.faq.items.hardware.answer"),
  },
]);
</script>

<template>
  <MarketingLayout>
    <!-- Hero -->
    <section class="relative overflow-hidden bg-background pt-12 pb-16 md:pt-20 md:pb-24">
      <div
        aria-hidden="true"
        class="pointer-events-none absolute inset-0 bg-[radial-gradient(var(--border)_1px,transparent_1px)] bg-size-[22px_22px] mask-[radial-gradient(ellipse_80%_75%_at_50%_30%,black_55%,transparent_100%)]"
      />
      <div class="relative mx-auto max-w-6xl px-4 md:px-6 text-center">
        <Badge
          variant="outline"
          class="mx-auto mb-5 gap-2 bg-card px-3.5 py-1 text-muted-foreground shadow-2xs"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-700" aria-hidden="true" />
          {{ t("marketing.home.hero.badge") }}
        </Badge>
        <h1
          class="mx-auto max-w-3xl text-balance text-4xl font-bold tracking-[-0.03em] leading-[1.06] text-foreground sm:text-5xl lg:text-6xl"
        >
          {{ t("marketing.home.hero.title") }}
        </h1>
        <p
          class="mx-auto mt-5 max-w-2xl text-base md:text-lg leading-relaxed text-muted-foreground"
        >
          {{ t("marketing.home.hero.subtitle") }}
        </p>

        <div class="mt-8 flex flex-col sm:flex-row items-center justify-center gap-3">
          <RouterLink :to="lp('/signup')" class="w-full sm:w-auto">
            <Button size="lg" class="w-full sm:w-auto px-6">
              {{ t("marketing.home.hero.ctaPrimary") }}
              <ArrowRight class="h-4 w-4" />
            </Button>
          </RouterLink>
          <RouterLink :to="lp('/pricing')" class="w-full sm:w-auto">
            <Button variant="outline" size="lg" class="w-full sm:w-auto px-6">
              {{ t("marketing.home.hero.ctaSecondary") }}
            </Button>
          </RouterLink>
        </div>

        <p class="mt-3 text-xs text-muted-foreground">
          {{ t("marketing.home.hero.trustLine") }}
        </p>

        <p class="mt-5 text-xs font-medium tracking-wide text-muted-foreground">
          {{ t("marketing.home.hero.platformsLine") }}
        </p>

        <div class="mt-10 md:mt-14 mx-auto max-w-7xl">
          <p
            class="mb-3 inline-flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-xs text-muted-foreground"
          >
            <span class="inline-flex items-center gap-1.5 font-medium text-foreground">
              <span class="size-1.5 rounded-full bg-primary" aria-hidden="true" />
              {{ t("marketing.home.hero.demoBadge") }}
            </span>
            <span aria-hidden="true">·</span>
            <span>
              {{ t("marketing.home.hero.demoHintBefore") }}
              <kbd
                class="inline-flex items-center justify-center rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs leading-none text-foreground align-middle"
                >F8</kbd
              >
              {{ t("marketing.home.hero.demoHintAfter") }}
            </span>
          </p>
          <div id="pos-demo" class="hero-demo-scroll">
            <PosPreviewFrame ref="posDemo" />
          </div>
        </div>

        <!-- Beta Download Strip: Android APK + Desktop -->
        <Card class="mx-auto mt-10 max-w-3xl text-left">
          <CardContent class="space-y-4">
            <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <div class="space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-base font-semibold text-foreground">
                    {{ t("marketing.home.hero.betaDownloadTitle") }}
                  </h2>
                  <Badge
                    variant="outline"
                    class="border-amber-500/40 bg-amber-500/10 text-[11px] font-medium text-amber-700 dark:text-amber-400"
                  >
                    {{ t("marketing.home.hero.betaBadge") }}
                  </Badge>
                  <span
                    v-if="releaseManifest?.version"
                    class="font-mono text-xs text-muted-foreground"
                  >
                    v{{ releaseManifest.version }}
                  </span>
                </div>
                <p class="text-xs text-muted-foreground">
                  {{ t("marketing.home.hero.betaDownloadSubtitle") }}
                </p>
              </div>
              <RouterLink
                :to="lp('/download')"
                class="shrink-0 text-xs font-medium text-primary underline-offset-4 hover:underline"
              >
                {{ t("marketing.home.hero.allDownloadsLink") }}
              </RouterLink>
            </div>

            <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
              <template v-for="item in heroDownloads" :key="item.id">
                <a v-if="item.url" :href="item.url" class="block">
                  <Button
                    :variant="item.id === 'android' ? 'default' : 'outline'"
                    class="w-full justify-between"
                  >
                    <span class="inline-flex items-center gap-2">
                      <component :is="item.icon" class="h-4 w-4 shrink-0" aria-hidden="true" />
                      {{ item.label }}
                    </span>
                    <Download class="h-3.5 w-3.5 shrink-0 opacity-80" aria-hidden="true" />
                  </Button>
                </a>
                <RouterLink v-else :to="lp('/download')" class="block">
                  <Button
                    :variant="item.id === 'android' ? 'default' : 'outline'"
                    class="w-full justify-between"
                  >
                    <span class="inline-flex items-center gap-2">
                      <component :is="item.icon" class="h-4 w-4 shrink-0" aria-hidden="true" />
                      {{ item.label }}
                    </span>
                    <Download class="h-3.5 w-3.5 shrink-0 opacity-80" aria-hidden="true" />
                  </Button>
                </RouterLink>
              </template>
            </div>

            <p class="text-[11px] text-muted-foreground">
              {{ t("marketing.home.hero.betaNotice") }}
            </p>
          </CardContent>
        </Card>
      </div>
    </section>

    <!-- Split Editorial Band: Anti-Sandera & Seamless Upgrade -->
    <section class="border-y border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
          >
            {{ t("marketing.home.split.title") }}
          </h2>
          <p class="mt-3 text-muted-foreground">
            {{ t("marketing.home.split.subtitle") }}
          </p>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2">
          <Card v-reveal>
            <CardContent class="space-y-4">
              <div class="flex items-center justify-between gap-3">
                <div
                  class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
                >
                  <HardDrive class="h-5 w-5" />
                </div>
                <StatusBadge status="local" />
              </div>
              <h3 class="text-xl font-semibold tracking-tight text-foreground">
                {{ t("marketing.home.split.offlineTitle") }}
              </h3>
              <p class="text-sm leading-relaxed text-muted-foreground">
                {{ t("marketing.home.split.offlineDesc") }}
              </p>
            </CardContent>
          </Card>

          <Card v-reveal="90">
            <CardContent class="space-y-4">
              <div class="flex items-center justify-between gap-3">
                <div
                  class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-primary-soft text-primary"
                >
                  <Cloud class="h-5 w-5" />
                </div>
                <StatusBadge status="synced" />
              </div>
              <h3 class="text-xl font-semibold tracking-tight text-foreground">
                {{ t("marketing.home.split.cloudTitle") }}
              </h3>
              <p class="text-sm leading-relaxed text-muted-foreground">
                {{ t("marketing.home.split.cloudDesc") }}
              </p>
            </CardContent>
          </Card>
        </div>
      </div>
    </section>

    <!-- QR Table Ordering Spotlight (Cloud / Online Mode) -->
    <section class="border-b border-border bg-background py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="flex flex-col md:flex-row md:items-end justify-between gap-4">
          <div class="max-w-2xl space-y-3">
            <StatusBadge status="active" :label="t('marketing.home.qrSpotlight.badge')" />
            <h2
              class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
            >
              {{ t("marketing.home.qrSpotlight.title") }}
            </h2>
            <p class="text-muted-foreground">
              {{ t("marketing.home.qrSpotlight.subtitle") }}
            </p>
          </div>
          <Button
            variant="outline"
            class="shrink-0 self-start md:self-auto"
            @click="qrPreviewOpen = true"
          >
            <Smartphone class="h-4 w-4" />
            {{ t("marketing.home.qrSpotlight.previewCta") }}
          </Button>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-3">
          <!-- Step 1 -->
          <Card
            v-reveal
            role="button"
            tabindex="0"
            :aria-pressed="activeQrStep === 1"
            :class="[
              'cursor-pointer transition-all',
              activeQrStep === 1
                ? 'border-primary ring-2 ring-primary/20 bg-primary-soft/25'
                : 'hover:border-primary/40',
            ]"
            @click="activeQrStep = 1"
            @keydown.enter.space.prevent="activeQrStep = 1"
          >
            <CardContent class="flex h-full flex-col justify-between gap-5">
              <div class="space-y-2.5">
                <div class="flex items-center justify-between">
                  <span class="font-mono text-xs font-medium text-primary">
                    {{ t("marketing.home.qrSpotlight.step1Label") }}
                  </span>
                  <QrCode class="h-4 w-4 text-primary" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.qrSpotlight.step1Title") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.qrSpotlight.step1Desc") }}
                </p>
              </div>
              <div
                class="rounded-sm border border-dashed border-border bg-muted/40 px-3 py-2 font-mono text-xs text-muted-foreground truncate"
              >
                {{ t("marketing.home.qrSpotlight.step1MockUrl") }}
              </div>
            </CardContent>
          </Card>

          <!-- Step 2 -->
          <Card
            v-reveal="100"
            role="button"
            tabindex="0"
            :aria-pressed="activeQrStep === 2"
            :class="[
              'cursor-pointer transition-all',
              activeQrStep === 2
                ? 'border-primary ring-2 ring-primary/20 bg-primary-soft/25'
                : 'hover:border-primary/40',
            ]"
            @click="activeQrStep = 2"
            @keydown.enter.space.prevent="activeQrStep = 2"
          >
            <CardContent class="flex h-full flex-col justify-between gap-5">
              <div class="space-y-2.5">
                <div class="flex items-center justify-between">
                  <span class="font-mono text-xs font-medium text-primary">
                    {{ t("marketing.home.qrSpotlight.step2Label") }}
                  </span>
                  <Smartphone class="h-4 w-4 text-primary" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.qrSpotlight.step2Title") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.qrSpotlight.step2Desc") }}
                </p>
              </div>
              <div
                class="rounded-sm border border-border bg-muted/40 px-3 py-2 flex items-center justify-between gap-2 text-xs"
              >
                <span class="font-medium text-foreground truncate">{{
                  t("marketing.home.qrSpotlight.step2MockItem")
                }}</span>
                <span class="shrink-0 text-[11px] text-muted-foreground">{{
                  t("marketing.home.qrSpotlight.step2MockStatus")
                }}</span>
              </div>
            </CardContent>
          </Card>

          <!-- Step 3 -->
          <Card
            v-reveal="200"
            role="button"
            tabindex="0"
            :aria-pressed="activeQrStep === 3"
            :class="[
              'cursor-pointer transition-all',
              activeQrStep === 3
                ? 'border-primary ring-2 ring-primary/20 bg-primary-soft/45'
                : 'border-primary/25 bg-primary-soft/20 hover:border-primary/50',
            ]"
            @click="activeQrStep = 3"
            @keydown.enter.space.prevent="activeQrStep = 3"
          >
            <CardContent class="flex h-full flex-col justify-between gap-5">
              <div class="space-y-2.5">
                <div class="flex items-center justify-between">
                  <span class="font-mono text-xs font-medium text-primary">
                    {{ t("marketing.home.qrSpotlight.step3Label") }}
                  </span>
                  <BellRing class="h-4 w-4 text-primary" aria-hidden="true" />
                </div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.qrSpotlight.step3Title") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.qrSpotlight.step3Desc") }}
                </p>
              </div>
              <div
                class="rounded-sm border border-primary/20 bg-background px-3 py-2 flex items-center justify-between gap-2 text-xs"
              >
                <Badge
                  class="gap-1.5 bg-primary px-2 text-[11px] font-semibold text-primary-foreground"
                >
                  <BellRing class="h-3 w-3" aria-hidden="true" />
                  {{ t("marketing.home.qrSpotlight.step3MockBadge") }}
                </Badge>
                <span class="text-[11px] font-medium text-muted-foreground truncate">{{
                  t("marketing.home.qrSpotlight.step3MockAction")
                }}</span>
              </div>
            </CardContent>
          </Card>
        </div>

        <div class="mt-4 h-1 w-full overflow-hidden rounded-full bg-border/60" aria-hidden="true">
          <div
            class="h-full rounded-full bg-primary transition-all duration-300 ease-out"
            :style="{ width: `${(activeQrStep / 3) * 100}%` }"
          />
        </div>

        <p class="mt-4 text-xs text-muted-foreground">
          {{ t("marketing.home.qrSpotlight.note") }}
        </p>
      </div>
    </section>

    <!-- Asymmetric Bento Grid -->
    <section id="features" class="py-16 md:py-24 bg-surface-subtle">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
          >
            {{ t("marketing.home.features.title") }}
          </h2>
          <p class="mt-3 text-muted-foreground">
            {{ t("marketing.home.features.subtitle") }}
          </p>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-6 lg:grid-cols-12">
          <!-- Row 1, Card 1 (7 cols): Security & Margins with interactive Kasir/Owner toggle -->
          <Card v-reveal class="md:col-span-6 lg:col-span-7 border-primary/25">
            <CardContent class="flex h-full flex-col justify-between gap-5">
              <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4">
                <div class="space-y-2">
                  <ShieldCheck class="h-5 w-5 text-primary" />
                  <h3 class="text-lg font-semibold text-foreground">
                    {{ t("marketing.home.features.securityTitle") }}
                  </h3>
                  <p class="text-sm text-muted-foreground max-w-md">
                    {{ t("marketing.home.features.securityDesc") }}
                  </p>
                </div>
                <ToggleGroup
                  v-model="securityRoleModel"
                  type="single"
                  class="shrink-0 self-start bg-muted/60"
                >
                  <ToggleGroupItem value="cashier" class="py-1">
                    {{ t("marketing.home.features.roleCashier") }}
                  </ToggleGroupItem>
                  <ToggleGroupItem
                    value="owner"
                    class="py-1 data-[state=on]:bg-primary data-[state=on]:text-primary-foreground"
                  >
                    {{ t("marketing.home.features.roleOwner") }}
                  </ToggleGroupItem>
                </ToggleGroup>
              </div>

              <Transition
                mode="out-in"
                enter-active-class="transition-all duration-200 ease-out"
                enter-from-class="opacity-0 translate-y-1"
                enter-to-class="opacity-100 translate-y-0"
                leave-active-class="transition-all duration-150 ease-in"
                leave-from-class="opacity-100 translate-y-0"
                leave-to-class="opacity-0 -translate-y-1"
              >
                <div
                  :key="securityRole"
                  class="divide-y divide-border rounded-lg border border-border bg-muted/30 text-xs"
                >
                  <div class="flex items-center justify-between px-3.5 py-2.5">
                    <span class="text-muted-foreground">
                      {{ t("marketing.home.features.roleCogsLabel") }} ·
                      {{ t("marketing.home.features.roleSampleProduct") }}
                    </span>
                    <span
                      :class="[
                        'font-mono font-semibold',
                        securityRole === 'cashier'
                          ? 'text-muted-foreground tracking-wider'
                          : 'text-emerald-700 dark:text-emerald-400',
                      ]"
                    >
                      {{
                        securityRole === "cashier"
                          ? `•••••• ${t("marketing.home.features.roleCogsHidden")}`
                          : t("marketing.home.features.roleCogsVisible")
                      }}
                    </span>
                  </div>
                  <div class="flex items-center justify-between px-3.5 py-2.5">
                    <span class="text-muted-foreground">
                      {{ t("marketing.home.features.roleVoidLabel") }}
                    </span>
                    <span
                      :class="[
                        'font-medium',
                        securityRole === 'cashier'
                          ? 'text-amber-700 dark:text-amber-400'
                          : 'text-foreground',
                      ]"
                    >
                      {{
                        securityRole === "cashier"
                          ? t("marketing.home.features.roleVoidCashier")
                          : t("marketing.home.features.roleVoidOwner")
                      }}
                    </span>
                  </div>
                  <div class="flex items-center justify-between px-3.5 py-2.5">
                    <span class="text-muted-foreground">
                      {{ t("marketing.home.features.roleFloorLabel") }}
                    </span>
                    <span
                      :class="[
                        'font-medium',
                        securityRole === 'cashier'
                          ? 'text-foreground'
                          : 'text-emerald-700 dark:text-emerald-400',
                      ]"
                    >
                      {{
                        securityRole === "cashier"
                          ? t("marketing.home.features.roleFloorCashier")
                          : t("marketing.home.features.roleFloorOwner")
                      }}
                    </span>
                  </div>
                </div>
              </Transition>
            </CardContent>
          </Card>

          <!-- Row 1, Card 2 (5 cols): Thermal Receipts -->
          <Card v-reveal="80" class="md:col-span-6 lg:col-span-5">
            <CardContent class="flex h-full flex-col justify-between gap-4">
              <div class="space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <Printer class="h-5 w-5 text-primary" />
                  <div class="flex items-center gap-1.5">
                    <ToggleGroup v-model="receiptSizeModel" type="single" class="bg-muted/60">
                      <ToggleGroupItem value="58" class="px-2 py-0.5 text-[11px]">
                        {{ t("marketing.home.features.receiptSize58") }}
                      </ToggleGroupItem>
                      <ToggleGroupItem value="80" class="px-2 py-0.5 text-[11px]">
                        {{ t("marketing.home.features.receiptSize80") }}
                      </ToggleGroupItem>
                    </ToggleGroup>
                    <ToggleGroup v-model="receiptModeModel" type="single" class="bg-muted/60">
                      <ToggleGroupItem value="cloud" class="px-2 py-0.5 text-[11px]">
                        {{ t("marketing.home.features.receiptModeCloud") }}
                      </ToggleGroupItem>
                      <ToggleGroupItem value="offline" class="px-2 py-0.5 text-[11px]">
                        {{ t("marketing.home.features.receiptModeOffline") }}
                      </ToggleGroupItem>
                    </ToggleGroup>
                  </div>
                </div>
                <h3 class="text-lg font-semibold text-foreground">
                  {{ t("marketing.home.features.receiptTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.receiptDesc") }}
                </p>
              </div>
              <pre
                :class="[
                  'receipt-mono mx-auto w-full rounded-sm border border-border bg-muted/40 p-3 text-xs text-foreground overflow-x-auto transition-all duration-200',
                  receiptSize === '58' ? 'max-w-[26ch]' : 'max-w-full',
                ]"
                >{{ receiptPreviewText }}</pre>
            </CardContent>
          </Card>

          <!-- Row 2, Card 3 (4 cols): Keyboard & Camera Barcode -->
          <Card v-reveal class="md:col-span-6 lg:col-span-4">
            <CardContent class="flex h-full flex-col justify-between gap-4">
              <div class="space-y-2">
                <Keyboard class="h-5 w-5 text-primary" />
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.keyboardTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.keyboardDesc") }}
                </p>
              </div>
              <div class="space-y-2.5">
                <div class="flex flex-wrap gap-1.5 text-xs font-mono">
                  <button
                    v-for="item in shortcutItems"
                    :key="item.key"
                    type="button"
                    :aria-pressed="activeShortcut === item.key"
                    :class="[
                      'rounded-sm border px-2 py-1 transition-colors',
                      item.key === 'camera' && 'font-sans font-medium',
                      activeShortcut === item.key
                        ? 'border-primary bg-primary text-primary-foreground'
                        : 'border-border bg-muted/60 text-foreground hover:border-primary/40',
                    ]"
                    @click="activeShortcut = item.key"
                  >
                    {{ item.label }}
                  </button>
                </div>
                <p
                  class="rounded-sm border border-border bg-muted/30 px-2.5 py-2 text-xs text-muted-foreground"
                >
                  {{ activeShortcutHint }}
                </p>
              </div>
            </CardContent>
          </Card>

          <!-- Row 2, Card 4 (4 cols): Printable Product QR Sheets -->
          <Card v-reveal="70" class="md:col-span-3 lg:col-span-4">
            <CardContent class="flex h-full flex-col justify-between gap-4">
              <div class="space-y-2">
                <QrCode class="h-5 w-5 text-primary" />
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.qrSheetTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.qrSheetDesc") }}
                </p>
              </div>
              <div class="space-y-2.5">
                <div class="grid grid-cols-2 gap-2 text-[11px]">
                  <button
                    v-for="item in qrProductItems"
                    :key="item.id"
                    type="button"
                    :aria-pressed="selectedQrProductId === item.id"
                    :class="[
                      'flex items-center gap-1.5 rounded-sm border px-2 py-1.5 text-left transition-colors',
                      selectedQrProductId === item.id
                        ? 'border-primary bg-primary-soft/50 text-foreground'
                        : 'border-border bg-muted/30 text-muted-foreground hover:border-primary/40 hover:text-foreground',
                    ]"
                    @click="selectedQrProductId = item.id"
                  >
                    <QrCode class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                    <span class="truncate font-medium">{{ item.label }}</span>
                  </button>
                </div>
                <div
                  class="flex items-center justify-between gap-3 rounded-sm border border-dashed border-primary/40 bg-background px-3 py-2"
                >
                  <div class="min-w-0">
                    <p class="truncate text-xs font-semibold text-foreground">
                      {{ selectedQrProduct.label }}
                    </p>
                    <p class="font-mono text-[11px] tabular-nums text-muted-foreground">
                      {{ t("marketing.home.features.qrLabelSku") }} {{ selectedQrProduct.sku }} ·
                      {{ formatIDR(selectedQrProduct.price) }}
                    </p>
                  </div>
                  <QrCode class="h-8 w-8 shrink-0 text-foreground" aria-hidden="true" />
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Row 2, Card 5 (4 cols): Multi-Branch with visual bars -->
          <Card v-reveal="140" class="md:col-span-3 lg:col-span-4">
            <CardContent class="flex h-full flex-col justify-between gap-4">
              <div class="space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <Store class="h-5 w-5 text-primary" />
                  <ToggleGroup v-model="branchPeriodModel" type="single" class="bg-muted/60">
                    <ToggleGroupItem value="today" class="px-2 py-0.5 text-[11px]">
                      {{ t("marketing.home.features.branchPeriodToday") }}
                    </ToggleGroupItem>
                    <ToggleGroupItem value="7d" class="px-2 py-0.5 text-[11px]">
                      {{ t("marketing.home.features.branchPeriod7d") }}
                    </ToggleGroupItem>
                    <ToggleGroupItem value="all" class="px-2 py-0.5 text-[11px]">
                      {{ t("marketing.home.features.branchPeriodAll") }}
                    </ToggleGroupItem>
                  </ToggleGroup>
                </div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.multiBranchTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.multiBranchDesc") }}
                </p>
              </div>
              <div class="space-y-2.5 rounded-sm border border-border bg-muted/30 p-3 text-xs">
                <div v-for="(branch, idx) in branchStats" :key="branch.label" class="space-y-1">
                  <div class="flex items-center justify-between">
                    <span class="text-muted-foreground">{{ branch.label }}</span>
                    <span class="font-mono font-medium tabular-nums text-foreground">
                      {{ branch.revenue }}
                    </span>
                  </div>
                  <div class="h-1.5 w-full rounded-full bg-border/60 overflow-hidden">
                    <div
                      :class="[
                        'h-full rounded-full transition-all duration-300 ease-out',
                        idx === 0 ? 'bg-primary' : 'bg-primary/65',
                      ]"
                      :style="{ width: `${branch.pct}%` }"
                    />
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Row 3: Unified bottom strip (Data Ownership + Hardware/Android) -->
          <Card
            v-reveal
            class="md:col-span-6 lg:col-span-12 grid grid-cols-1 lg:grid-cols-12 divide-y lg:divide-y-0 lg:divide-x divide-border overflow-hidden"
          >
            <div class="lg:col-span-5 p-6 flex flex-col justify-between gap-4">
              <div class="space-y-2">
                <DatabaseBackup class="h-5 w-5 text-primary" />
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.ownershipTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.ownershipDesc") }}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="inline-flex items-center gap-1.5 rounded-sm border border-border bg-muted/40 px-2.5 py-1.5 font-mono text-xs text-foreground"
                >
                  backup-toko.json
                  <span class="font-sans text-muted-foreground">{{
                    t("marketing.home.features.oneClick")
                  }}</span>
                </span>
                <Badge variant="outline" class="bg-muted/50 py-1">
                  {{ t("marketing.home.features.badgePrivacy") }}
                </Badge>
              </div>
            </div>

            <div class="lg:col-span-7 p-6 flex flex-col justify-between gap-4">
              <div class="space-y-2">
                <div class="flex flex-wrap items-center gap-2">
                  <div
                    class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm bg-primary-soft text-primary"
                  >
                    <Zap class="h-4 w-4" />
                  </div>
                  <Badge
                    variant="outline"
                    class="gap-1 border-dashed bg-muted/50 text-[11px] text-muted-foreground"
                  >
                    <Smartphone class="h-3 w-3" aria-hidden="true" />
                    {{ t("marketing.home.features.androidBadge") }}
                  </Badge>
                </div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.hardwareTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.hardwareDesc") }}
                </p>
              </div>
              <div class="pt-1">
                <RouterLink :to="lp('/download')" class="inline-flex">
                  <Button variant="outline">
                    <Download class="h-4 w-4" />
                    {{ t("marketing.home.features.downloadInstaller") }}
                  </Button>
                </RouterLink>
              </div>
            </div>
          </Card>
        </div>
      </div>
    </section>

    <!-- Comparison: Tunaique vs Kasir Cloud Biasa -->
    <section class="border-t border-border bg-background py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6 space-y-8">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
          >
            {{ t("marketing.home.comparison.title") }}
          </h2>
          <p class="mt-2 text-muted-foreground">
            {{ t("marketing.home.comparison.subtitle") }}
          </p>
        </div>

        <!-- Mobile stacked cards -->
        <div class="space-y-3 sm:hidden">
          <Card v-for="row in vsCloudRows" :key="row.key">
            <CardContent class="space-y-2.5 text-sm">
              <p class="font-semibold text-foreground">{{ row.situation }}</p>
              <div class="space-y-1.5 text-xs">
                <p class="flex items-start gap-2 text-muted-foreground">
                  <X class="mt-0.5 size-3.5 shrink-0 text-muted-foreground/70" aria-hidden="true" />
                  <span
                    ><strong class="font-medium">{{
                      t("marketing.home.comparison.colOtherShort")
                    }}</strong>
                    {{ row.other }}</span
                  >
                </p>
                <p class="flex items-start gap-2 font-medium text-foreground">
                  <Check
                    class="mt-0.5 size-3.5 shrink-0 text-emerald-700 dark:text-emerald-400"
                    aria-hidden="true"
                  />
                  <span
                    ><strong class="font-semibold">{{
                      t("marketing.home.comparison.colTunaiqueShort")
                    }}</strong>
                    {{ row.tunaique }}</span
                  >
                </p>
              </div>
            </CardContent>
          </Card>
        </div>

        <!-- Tablet & Desktop table -->
        <Card v-reveal class="hidden sm:block overflow-hidden">
          <Table class="min-w-160 border-collapse">
            <TableHeader>
              <TableRow class="border-b border-border hover:bg-transparent">
                <TableHead class="py-3.5 font-semibold">
                  {{ t("marketing.home.comparison.colSituation") }}
                </TableHead>
                <TableHead class="py-3.5 font-semibold">
                  {{ t("marketing.home.comparison.colOther") }}
                </TableHead>
                <TableHead class="py-3.5 font-semibold text-primary dark:text-foreground">
                  {{ t("marketing.home.comparison.colTunaique") }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="row in vsCloudRows" :key="row.key" class="hover:bg-transparent">
                <TableCell class="py-4 font-medium text-foreground">
                  {{ row.situation }}
                </TableCell>
                <TableCell class="py-4 text-muted-foreground">
                  <span class="inline-flex items-center gap-2">
                    <X class="size-4 shrink-0 text-muted-foreground/70" aria-hidden="true" />
                    {{ row.other }}
                  </span>
                </TableCell>
                <TableCell class="py-4 font-medium text-foreground">
                  <span class="inline-flex items-center gap-2">
                    <Check
                      class="size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    {{ row.tunaique }}
                  </span>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </Card>
      </div>
    </section>

    <!-- Pricing Preview Band -->
    <section id="pricing" class="border-y border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="flex flex-col md:flex-row md:items-end justify-between gap-4">
          <div>
            <h2 class="text-3xl font-semibold tracking-tight text-foreground md:text-4xl">
              {{ t("marketing.home.pricing.title") }}
            </h2>
            <p class="mt-2 text-muted-foreground">
              {{ t("marketing.home.pricing.subtitle") }}
            </p>
          </div>
          <RouterLink :to="lp('/pricing')">
            <Button variant="outline">
              {{ t("marketing.home.pricing.compareAll") }}
              <ArrowRight class="h-4 w-4" />
            </Button>
          </RouterLink>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2">
          <Card v-reveal>
            <CardContent class="flex h-full flex-col justify-between gap-6">
              <div class="space-y-4">
                <StatusBadge status="perpetual" :label="t('marketing.home.pricing.offlineBadge')" />
                <h3 class="text-2xl font-bold text-foreground">
                  {{ t("marketing.pricing.plans.freeOffline.name") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.pricing.plans.freeOffline.description") }}
                </p>
                <div>
                  <p class="font-mono text-lg font-semibold text-foreground">
                    {{ t("marketing.pricing.plans.freeOffline.priceLabel") }}
                  </p>
                </div>
                <ul class="space-y-2 pt-2 text-sm text-muted-foreground">
                  <li
                    v-for="feat in offlinePreviewFeatures"
                    :key="feat"
                    class="flex items-start gap-2"
                  >
                    <Check
                      class="mt-0.5 size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    <span>{{ feat }}</span>
                  </li>
                </ul>
              </div>
              <RouterLink :to="lp('/pricing')" class="w-full sm:w-auto">
                <Button variant="outline" class="w-full sm:w-auto">{{
                  t("marketing.home.pricing.viewDetails")
                }}</Button>
              </RouterLink>
            </CardContent>
          </Card>

          <Card v-reveal="90" class="border-2 border-primary bg-surface-elevated">
            <CardContent class="flex h-full flex-col justify-between gap-6">
              <div class="space-y-4">
                <StatusBadge status="active" :label="t('marketing.home.pricing.onlineBadge')" />
                <h3 class="text-2xl font-bold text-foreground">
                  {{ t("marketing.pricing.plans.onlineBranch.name") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.pricing.plans.onlineBranch.description") }}
                </p>
                <div>
                  <p class="font-mono text-lg font-semibold text-foreground">
                    {{ branchMonthlyLabel }}
                  </p>
                  <p class="mt-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-400">
                    {{ t("marketing.home.pricing.annualPrefix") }}
                    {{ branchAnnualLabel }}
                    <template v-if="branchAnnualSavingsLabel">
                      · {{ branchAnnualSavingsLabel }}
                    </template>
                  </p>
                  <p class="mt-0.5 text-xs font-medium text-primary dark:text-foreground">
                    {{ extraSeatAddonLabel }}
                  </p>
                </div>
                <ul class="space-y-2 pt-2 text-sm text-muted-foreground">
                  <li
                    v-for="feat in onlinePreviewFeatures"
                    :key="feat"
                    class="flex items-start gap-2"
                  >
                    <Check
                      class="mt-0.5 size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    <span>{{ feat }}</span>
                  </li>
                </ul>
              </div>
              <RouterLink :to="lp('/signup')" class="w-full sm:w-auto">
                <Button class="w-full sm:w-auto">{{ t("marketing.home.pricing.ctaTrial") }}</Button>
              </RouterLink>
            </CardContent>
          </Card>
        </div>

        <!-- Interactive Branch & Terminal Cost Estimator -->
        <Card v-reveal class="mt-6">
          <CardContent class="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
            <div class="space-y-1">
              <p class="text-sm font-semibold text-foreground">
                {{ t("marketing.home.pricing.estimatorTitle") }}
              </p>
              <p class="text-xs text-muted-foreground">
                {{ t("marketing.home.pricing.estimatorOfflineNote") }}
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-4">
              <div class="flex items-center gap-2 text-xs">
                <span class="text-muted-foreground">{{
                  t("marketing.home.pricing.estimatorBranches")
                }}</span>
                <div class="inline-flex items-center rounded-sm border border-border bg-background">
                  <button
                    type="button"
                    :aria-label="`${t('marketing.posPreview.decreaseAria')} ${t('marketing.home.pricing.estimatorBranches')}`"
                    class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
                    :disabled="estBranches <= 1"
                    @click="estBranches = Math.max(1, estBranches - 1)"
                  >
                    <Minus class="h-3 w-3" />
                  </button>
                  <span class="w-7 text-center font-mono font-semibold tabular-nums">
                    {{ estBranches }}
                  </span>
                  <button
                    type="button"
                    :aria-label="`${t('marketing.posPreview.increaseAria')} ${t('marketing.home.pricing.estimatorBranches')}`"
                    class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
                    :disabled="estBranches >= 10"
                    @click="estBranches = Math.min(10, estBranches + 1)"
                  >
                    <Plus class="h-3 w-3" />
                  </button>
                </div>
              </div>

              <div class="flex items-center gap-2 text-xs">
                <span class="text-muted-foreground">{{
                  t("marketing.home.pricing.estimatorTerminals")
                }}</span>
                <div class="inline-flex items-center rounded-sm border border-border bg-background">
                  <button
                    type="button"
                    :aria-label="`${t('marketing.posPreview.decreaseAria')} ${t('marketing.home.pricing.estimatorTerminals')}`"
                    class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
                    :disabled="estTerminals <= 1"
                    @click="estTerminals = Math.max(1, estTerminals - 1)"
                  >
                    <Minus class="h-3 w-3" />
                  </button>
                  <span class="w-7 text-center font-mono font-semibold tabular-nums">
                    {{ estTerminals }}
                  </span>
                  <button
                    type="button"
                    :aria-label="`${t('marketing.posPreview.increaseAria')} ${t('marketing.home.pricing.estimatorTerminals')}`"
                    class="inline-flex h-7 w-7 items-center justify-center hover:bg-muted disabled:opacity-40"
                    :disabled="estTerminals >= 10"
                    @click="estTerminals = Math.min(10, estTerminals + 1)"
                  >
                    <Plus class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>

            <div
              class="flex flex-wrap items-baseline gap-4 border-t border-border pt-4 lg:border-t-0 lg:border-l lg:pl-6 lg:pt-0"
            >
              <div>
                <p class="text-[11px] uppercase tracking-wider text-muted-foreground">
                  {{ t("marketing.home.pricing.estimatorMonthly") }}
                </p>
                <p class="font-mono text-lg font-bold tabular-nums text-foreground">
                  {{ formatIDR(estMonthlyIdr) }}
                </p>
              </div>
              <div>
                <p class="text-[11px] uppercase tracking-wider text-muted-foreground">
                  {{ t("marketing.home.pricing.estimatorAnnual") }}
                </p>
                <p
                  class="font-mono text-sm font-semibold tabular-nums text-emerald-700 dark:text-emerald-400"
                >
                  {{ formatIDR(estAnnualIdr) }}
                  <span class="font-sans text-[11px] font-normal text-muted-foreground">
                    ({{ formatIDR(estAnnualMonthlyEqIdr) }}{{ locale === "en" ? "/mo" : "/bln" }})
                  </span>
                </p>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </section>

    <!-- FAQ Teaser -->
    <section class="py-16 md:py-24 bg-background">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-8">
        <div class="text-center space-y-2">
          <h2 class="text-2xl md:text-3xl font-semibold tracking-tight text-foreground">
            {{ t("marketing.home.faq.title") }}
          </h2>
          <p class="text-sm text-muted-foreground">
            {{ t("marketing.home.faq.subtitlePrefix") }}
            <RouterLink
              :to="lp('/help')"
              class="text-primary dark:text-foreground hover:underline font-medium"
              >{{ t("marketing.home.faq.linkText") }}</RouterLink>.
          </p>
        </div>

        <Accordion :items="previewFaq" />
      </div>
    </section>

    <!-- Closing CTA Band -->
    <section class="border-t border-border bg-surface-subtle py-16 md:py-20">
      <div class="mx-auto max-w-4xl px-4 md:px-6">
        <Card v-reveal>
          <CardContent class="py-10 md:px-12 md:py-12 text-center space-y-5">
            <h2
              class="text-balance text-2xl font-semibold tracking-tight text-foreground md:text-3xl"
            >
              {{ t("marketing.home.cta.title") }}
            </h2>
            <p class="mx-auto max-w-xl text-sm md:text-base text-muted-foreground">
              {{ t("marketing.home.cta.subtitle") }}
            </p>
            <div class="flex flex-col sm:flex-row items-center justify-center gap-3 pt-1">
              <RouterLink :to="lp('/signup')" class="w-full sm:w-auto">
                <Button size="lg" class="w-full sm:w-auto px-6">
                  {{ t("marketing.home.cta.primary") }}
                  <ArrowRight class="h-4 w-4" />
                </Button>
              </RouterLink>
              <a :href="`mailto:${brand.supportEmail}`" class="w-full sm:w-auto">
                <Button variant="outline" size="lg" class="w-full sm:w-auto px-6">
                  <Mail class="h-4 w-4" />
                  {{ t("marketing.home.cta.secondary") }}
                </Button>
              </a>
            </div>
          </CardContent>
        </Card>
      </div>
    </section>

    <QrMenuPreviewDialog
      v-model:open="qrPreviewOpen"
      @order-sent="handleQrOrderSent"
      @view-in-pos="scrollToPosDemo"
    />
  </MarketingLayout>
</template>
