<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import {
  ArrowRight,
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
          <PosPreviewFrame />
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
          <div class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4">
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

          <div class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4">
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

    <!-- Asymmetric 6-Card Bento Grid -->
    <section id="features" class="py-16 md:py-24 bg-background">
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
          <!-- Card 1 (7 cols) -->
          <div
            class="md:col-span-6 lg:col-span-7 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-6"
          >
            <div class="space-y-2">
              <Keyboard class="h-5 w-5 text-primary" />
              <h3 class="text-lg font-semibold text-foreground">
                {{ t("marketing.home.features.keyboardTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.keyboardDesc") }}
              </p>
            </div>
            <div class="flex flex-wrap gap-2 text-xs font-mono">
              <span class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5">{{
                t("marketing.home.features.keySearch")
              }}</span>
              <span class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5">{{
                t("marketing.home.features.keyPay")
              }}</span>
              <span class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5">{{
                t("marketing.home.features.keyClear")
              }}</span>
              <span class="rounded-sm border border-border bg-background px-2.5 py-1.5">{{
                t("marketing.home.features.keyExact")
              }}</span>
              <span class="rounded-sm border border-border bg-background px-2.5 py-1.5">{{
                t("marketing.home.features.key50k")
              }}</span>
              <span class="rounded-sm border border-border bg-background px-2.5 py-1.5">{{
                t("marketing.home.features.key100k")
              }}</span>
            </div>
          </div>

          <!-- Card 2 (5 cols) -->
          <div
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

          <!-- Card 3 (4 cols) -->
          <div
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
            <div class="divide-y divide-border rounded-sm border border-border bg-muted/30 text-xs">
              <div class="flex items-center justify-between px-3 py-2">
                <span class="text-muted-foreground">{{
                  t("marketing.home.features.branch1")
                }}</span>
                <span class="font-mono font-medium tabular-nums text-foreground">{{
                  t("marketing.home.features.branch1Revenue")
                }}</span>
              </div>
              <div class="flex items-center justify-between px-3 py-2">
                <span class="text-muted-foreground">{{
                  t("marketing.home.features.branch2")
                }}</span>
                <span class="font-mono font-medium tabular-nums text-foreground">{{
                  t("marketing.home.features.branch2Revenue")
                }}</span>
              </div>
            </div>
          </div>

          <!-- Card 4 (4 cols) -->
          <div
            class="md:col-span-3 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <ShieldCheck class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                {{ t("marketing.home.features.securityTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.securityDesc") }}
              </p>
            </div>
            <div class="flex flex-wrap gap-1.5 text-xs font-medium">
              <span
                class="rounded-full border border-border bg-muted/50 px-2.5 py-0.5 text-foreground"
              >
                {{ t("marketing.home.features.badgePin") }}
              </span>
              <span
                class="rounded-full border border-border bg-muted/50 px-2.5 py-0.5 text-foreground"
              >
                {{ t("marketing.home.features.badgeFloorPrice") }}
              </span>
              <span
                class="rounded-full border border-border bg-muted/50 px-2.5 py-0.5 text-foreground"
              >
                {{ t("marketing.home.features.badgeHiddenCost") }}
              </span>
            </div>
          </div>

          <!-- Card 5 (4 cols) -->
          <div
            class="md:col-span-6 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <DatabaseBackup class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                {{ t("marketing.home.features.ownershipTitle") }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ t("marketing.home.features.ownershipDesc") }}
              </p>
            </div>
            <div>
              <span
                class="inline-flex items-center gap-1.5 rounded-sm border border-border bg-muted/40 px-2.5 py-1.5 font-mono text-xs text-foreground"
              >
                backup-toko.json
                <span class="font-sans text-muted-foreground">{{
                  t("marketing.home.features.oneClick")
                }}</span>
              </span>
            </div>
          </div>

          <!-- QR Table Ordering Card (12 cols, Online Mode) -->
          <div
            class="md:col-span-6 lg:col-span-12 rounded-xl border border-primary/25 bg-primary-soft/40 p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
          >
            <div class="flex items-start sm:items-center gap-3">
              <div
                class="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-sm bg-primary text-primary-foreground"
              >
                <QrCode class="h-5 w-5" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.qrOrderTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.qrOrderDesc") }}
                </p>
              </div>
            </div>
            <StatusBadge
              status="active"
              :label="t('marketing.home.features.qrOrderBadge')"
              class="shrink-0 self-start sm:self-center"
            />
          </div>

          <!-- Card 6 (12 cols) -->
          <div
            class="md:col-span-6 lg:col-span-12 rounded-xl border border-border bg-surface-subtle p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
          >
            <div class="flex items-start sm:items-center gap-3">
              <div
                class="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-sm bg-primary-soft text-primary"
              >
                <Zap class="h-5 w-5" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-foreground">
                  {{ t("marketing.home.features.hardwareTitle") }}
                </h3>
                <p class="text-sm text-muted-foreground">
                  {{ t("marketing.home.features.hardwareDesc") }}
                </p>
              </div>
            </div>
            <RouterLink :to="lp('/download')" class="shrink-0">
              <Button variant="outline">
                <Download class="h-4 w-4" />
                {{ t("marketing.home.features.downloadInstaller") }}
              </Button>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- Comparison: Tunaique vs Kasir Cloud Biasa -->
    <section class="border-t border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-5xl px-4 md:px-6 space-y-8">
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
    <section id="pricing" class="border-y border-border bg-background py-16 md:py-24">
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
            class="flex flex-col justify-between gap-6 rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs"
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
            class="flex flex-col justify-between gap-6 rounded-2xl border border-border-subtle bg-surface-elevated p-6 md:p-8 shadow-lg"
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
    <section class="py-16 md:py-24 bg-surface-subtle">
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
    <section class="border-t border-border bg-background py-16 md:py-20">
      <div class="mx-auto max-w-4xl px-4 md:px-6">
        <div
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
