<script setup lang="ts">
import { computed, ref } from "vue";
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
  Mail,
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
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import Accordion, { type FaqItem } from "@/components/ui/Accordion.vue";
import { brand } from "@/config/brand";
import { localizePath } from "@/i18n";

const { locale, t } = useI18n();
const lp = (path: string) => localizePath(path, locale.value === "en" ? "en" : "id");
const securityRole = ref<"cashier" | "owner">("cashier");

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
        <p
          class="mx-auto mb-5 inline-flex items-center gap-2 rounded-full border border-border bg-card px-3.5 py-1 text-xs font-medium text-muted-foreground shadow-2xs"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-700" aria-hidden="true" />
          {{ t("marketing.home.hero.badge") }}
        </p>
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
          <div class="hero-demo-scroll">
            <PosPreviewFrame />
          </div>
        </div>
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
          <div
            v-reveal
            class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4"
          >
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
          </div>

          <div
            v-reveal="90"
            class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4"
          >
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
          </div>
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
        </div>

        <div class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-3">
          <!-- Step 1 -->
          <div
            v-reveal
            class="rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-5"
          >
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
          </div>

          <!-- Step 2 -->
          <div
            v-reveal="100"
            class="rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-5"
          >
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
          </div>

          <!-- Step 3 -->
          <div
            v-reveal="200"
            class="rounded-xl border border-primary/25 bg-primary-soft/40 p-6 shadow-xs flex flex-col justify-between gap-5"
          >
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
              <span
                class="inline-flex items-center gap-1.5 rounded-full bg-primary px-2 py-0.5 text-[11px] font-semibold text-primary-foreground"
              >
                <BellRing class="h-3 w-3" aria-hidden="true" />
                {{ t("marketing.home.qrSpotlight.step3MockBadge") }}
              </span>
              <span class="text-[11px] font-medium text-muted-foreground truncate">{{
                t("marketing.home.qrSpotlight.step3MockAction")
              }}</span>
            </div>
          </div>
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
          <div
            v-reveal
            class="md:col-span-6 lg:col-span-7 rounded-xl border border-primary/25 bg-card p-6 shadow-xs flex flex-col justify-between gap-5"
          >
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
              <div
                class="inline-flex shrink-0 self-start items-center rounded-sm border border-border bg-muted/60 p-0.5 text-xs"
                role="group"
              >
                <button
                  type="button"
                  :aria-pressed="securityRole === 'cashier'"
                  :class="[
                    'rounded-sm px-3 py-1 font-medium transition-colors',
                    securityRole === 'cashier'
                      ? 'bg-background text-foreground shadow-xs'
                      : 'text-muted-foreground hover:text-foreground',
                  ]"
                  @click="securityRole = 'cashier'"
                >
                  {{ t("marketing.home.features.roleCashier") }}
                </button>
                <button
                  type="button"
                  :aria-pressed="securityRole === 'owner'"
                  :class="[
                    'rounded-sm px-3 py-1 font-medium transition-colors',
                    securityRole === 'owner'
                      ? 'bg-primary text-primary-foreground shadow-xs'
                      : 'text-muted-foreground hover:text-foreground',
                  ]"
                  @click="securityRole = 'owner'"
                >
                  {{ t("marketing.home.features.roleOwner") }}
                </button>
              </div>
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
          </div>

          <!-- Row 1, Card 2 (5 cols): Thermal Receipts -->
          <div
            v-reveal="80"
            class="md:col-span-6 lg:col-span-5 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <Printer class="h-5 w-5 text-primary" />
              <h3 class="text-lg font-semibold text-foreground">
                {{ t("marketing.home.features.receiptTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.receiptDesc") }}
              </p>
            </div>
            <pre
              class="receipt-mono rounded-sm border border-border bg-muted/40 p-3 text-xs text-foreground overflow-x-auto"
            >
TUNAIQUE STORE
INV-T01-20261226-0042
----------------------
{{ t("marketing.home.features.receiptSampleItem1").padEnd(16) }}50.000
{{ t("marketing.home.features.receiptSampleItem2").padEnd(16) }}35.000
----------------------
TOTAL           85.000</pre>
          </div>

          <!-- Row 2, Card 3 (4 cols): Keyboard & Camera Barcode -->
          <div
            v-reveal
            class="md:col-span-6 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-5"
          >
            <div class="space-y-2">
              <Keyboard class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                {{ t("marketing.home.features.keyboardTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.keyboardDesc") }}
              </p>
            </div>
            <div class="flex flex-wrap gap-1.5 text-xs font-mono">
              <span class="rounded-sm border border-border bg-muted/60 px-2 py-1">{{
                t("marketing.home.features.keySearch")
              }}</span>
              <span
                class="rounded-sm border border-primary/25 bg-primary-soft/60 px-2 py-1 font-sans font-medium text-primary"
                >{{ t("marketing.home.features.keyCamera") }}</span
              >
              <span class="rounded-sm border border-border bg-muted/60 px-2 py-1">{{
                t("marketing.home.features.keyPay")
              }}</span>
              <span class="rounded-sm border border-border bg-muted/60 px-2 py-1">{{
                t("marketing.home.features.keyClear")
              }}</span>
            </div>
          </div>

          <!-- Row 2, Card 4 (4 cols): Printable Product QR Sheets -->
          <div
            v-reveal="70"
            class="md:col-span-3 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <QrCode class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                {{ t("marketing.home.features.qrSheetTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.qrSheetDesc") }}
              </p>
            </div>
            <div class="grid grid-cols-2 gap-2 text-[11px]">
              <div
                v-for="label in [
                  t('marketing.home.features.qrSheetItem1'),
                  t('marketing.home.features.qrSheetItem2'),
                  t('marketing.home.features.qrSheetItem3'),
                  t('marketing.home.features.qrSheetItem4'),
                ]"
                :key="label"
                class="flex items-center gap-1.5 rounded-sm border border-border bg-muted/30 px-2 py-1.5"
              >
                <QrCode class="h-3.5 w-3.5 shrink-0 text-foreground" aria-hidden="true" />
                <span class="truncate font-medium text-foreground">{{ label }}</span>
              </div>
            </div>
          </div>

          <!-- Row 2, Card 5 (4 cols): Multi-Branch with visual bars -->
          <div
            v-reveal="140"
            class="md:col-span-3 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <Store class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                {{ t("marketing.home.features.multiBranchTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.multiBranchDesc") }}
              </p>
            </div>
            <div class="space-y-2.5 rounded-sm border border-border bg-muted/30 p-3 text-xs">
              <div class="space-y-1">
                <div class="flex items-center justify-between">
                  <span class="text-muted-foreground">{{
                    t("marketing.home.features.branch1")
                  }}</span>
                  <span class="font-mono font-medium tabular-nums text-foreground">{{
                    t("marketing.home.features.branch1Revenue")
                  }}</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-border/60 overflow-hidden">
                  <div class="h-full w-[88%] rounded-full bg-primary" />
                </div>
              </div>
              <div class="space-y-1">
                <div class="flex items-center justify-between">
                  <span class="text-muted-foreground">{{
                    t("marketing.home.features.branch2")
                  }}</span>
                  <span class="font-mono font-medium tabular-nums text-foreground">{{
                    t("marketing.home.features.branch2Revenue")
                  }}</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-border/60 overflow-hidden">
                  <div class="h-full w-[76%] rounded-full bg-primary/65" />
                </div>
              </div>
            </div>
          </div>

          <!-- Row 3: Unified bottom strip (Data Ownership + Hardware/Android) -->
          <div
            v-reveal
            class="md:col-span-6 lg:col-span-12 grid grid-cols-1 lg:grid-cols-12 divide-y lg:divide-y-0 lg:divide-x divide-border rounded-xl border border-border bg-card shadow-xs overflow-hidden"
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
                <span
                  class="rounded-full border border-border bg-muted/50 px-2.5 py-1 text-xs font-medium text-foreground"
                >
                  {{ t("marketing.home.features.badgePrivacy") }}
                </span>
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
                  <span
                    class="inline-flex items-center gap-1 rounded-full border border-dashed border-border bg-muted/50 px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground"
                  >
                    <Smartphone class="h-3 w-3" aria-hidden="true" />
                    {{ t("marketing.home.features.androidBadge") }}
                  </span>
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
          </div>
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
          <div
            v-for="row in vsCloudRows"
            :key="row.key"
            class="rounded-xl border border-border bg-card p-4 shadow-xs space-y-2.5 text-sm"
          >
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
          </div>
        </div>

        <!-- Tablet & Desktop table -->
        <div
          v-reveal
          class="hidden sm:block overflow-x-auto rounded-xl border border-border bg-card shadow-xs"
        >
          <table class="w-full min-w-160 border-collapse text-left text-sm">
            <thead>
              <tr class="border-b border-border bg-muted/40">
                <th
                  class="px-5 py-3.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground"
                >
                  {{ t("marketing.home.comparison.colSituation") }}
                </th>
                <th
                  class="px-5 py-3.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground"
                >
                  {{ t("marketing.home.comparison.colOther") }}
                </th>
                <th
                  class="px-5 py-3.5 text-xs font-semibold uppercase tracking-wider text-primary dark:text-foreground"
                >
                  {{ t("marketing.home.comparison.colTunaique") }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="row in vsCloudRows" :key="row.key">
                <td class="px-5 py-4 font-medium text-foreground">
                  {{ row.situation }}
                </td>
                <td class="px-5 py-4 text-muted-foreground">
                  <span class="inline-flex items-center gap-2">
                    <X class="size-4 shrink-0 text-muted-foreground/70" aria-hidden="true" />
                    {{ row.other }}
                  </span>
                </td>
                <td class="px-5 py-4 font-medium text-foreground">
                  <span class="inline-flex items-center gap-2">
                    <Check
                      class="size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    {{ row.tunaique }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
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
          <div
            v-reveal
            class="flex flex-col justify-between gap-6 rounded-2xl border border-border bg-card p-6 md:p-8 shadow-xs"
          >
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
          </div>

          <div
            v-reveal="90"
            class="flex flex-col justify-between gap-6 rounded-2xl border-2 border-primary bg-surface-elevated p-6 md:p-8 shadow-lg"
          >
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
                  {{ t("marketing.pricing.plans.onlineBranch.priceLabel") }}
                </p>
                <p class="mt-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-400">
                  {{ t("marketing.home.pricing.annualPrefix") }}
                  {{ t("marketing.pricing.plans.onlineBranch.annualPriceLabel") }} ·
                  {{ t("marketing.pricing.plans.onlineBranch.annualSavingsLabel") }}
                </p>
                <p class="mt-0.5 text-xs font-medium text-primary dark:text-foreground">
                  {{ t("marketing.pricing.plans.onlineBranch.addonPriceLabel") }}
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
          </div>
        </div>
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
        <div
          v-reveal
          class="rounded-2xl border border-border bg-card px-6 py-10 md:px-12 md:py-12 text-center shadow-xs space-y-5"
        >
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
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
