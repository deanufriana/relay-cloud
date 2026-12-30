<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { Check, Info } from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { brand } from "@/config/brand";
import { localizePath } from "@/i18n";

const { locale, t } = useI18n();

interface LocalizedPlan {
  id: string;
  mode: "offline" | "online";
  name: string;
  badge?: string;
  description: string;
  priceLabel: string;
  addonPriceLabel?: string;
  annualPriceLabel?: string;
  annualSavingsLabel?: string;
  billingNote: string;
  seats: string;
  highlighted?: boolean;
  features: string[];
  ctaLabel: string;
  ctaTo: string;
}

const billingCycle = ref<"monthly" | "annual">("monthly");
const allPlans = computed<LocalizedPlan[]>(() => [
  {
    id: "free-offline",
    mode: "offline",
    name: t("marketing.pricing.plans.freeOffline.name"),
    badge: t("marketing.pricing.plans.freeOffline.badge"),
    description: t("marketing.pricing.plans.freeOffline.description"),
    priceLabel: t("marketing.pricing.plans.freeOffline.priceLabel"),
    billingNote: t("marketing.pricing.plans.freeOffline.billingNote"),
    seats: t("marketing.pricing.plans.freeOffline.seats"),
    features: [
      t("marketing.pricing.plans.freeOffline.features.f1"),
      t("marketing.pricing.plans.freeOffline.features.f2"),
      t("marketing.pricing.plans.freeOffline.features.f3"),
      t("marketing.pricing.plans.freeOffline.features.f4"),
      t("marketing.pricing.plans.freeOffline.features.f5"),
    ],
    ctaLabel: t("marketing.pricing.plans.freeOffline.ctaLabel"),
    ctaTo: "/signup",
  },
  {
    id: "online-starter",
    mode: "online",
    name: t("marketing.pricing.plans.onlineStarter.name"),
    description: t("marketing.pricing.plans.onlineStarter.description"),
    priceLabel: t("marketing.pricing.plans.onlineStarter.priceLabel"),
    annualPriceLabel: t("marketing.pricing.plans.onlineStarter.annualPriceLabel"),
    annualSavingsLabel: t("marketing.pricing.plans.onlineStarter.annualSavingsLabel"),
    addonPriceLabel: t("marketing.pricing.plans.onlineStarter.addonPriceLabel"),
    billingNote: t("marketing.pricing.plans.onlineStarter.billingNote"),
    seats: t("marketing.pricing.plans.onlineStarter.seats"),
    features: [
      t("marketing.pricing.plans.onlineStarter.features.f1"),
      t("marketing.pricing.plans.onlineStarter.features.f2"),
      t("marketing.pricing.plans.onlineStarter.features.f3"),
      t("marketing.pricing.plans.onlineStarter.features.f4"),
    ],
    ctaLabel: t("marketing.pricing.plans.onlineStarter.ctaLabel"),
    ctaTo: "/signup",
  },
  {
    id: "online-branch",
    mode: "online",
    name: t("marketing.pricing.plans.onlineBranch.name"),
    badge: t("marketing.pricing.plans.onlineBranch.badge"),
    description: t("marketing.pricing.plans.onlineBranch.description"),
    priceLabel: t("marketing.pricing.plans.onlineBranch.priceLabel"),
    annualPriceLabel: t("marketing.pricing.plans.onlineBranch.annualPriceLabel"),
    annualSavingsLabel: t("marketing.pricing.plans.onlineBranch.annualSavingsLabel"),
    addonPriceLabel: t("marketing.pricing.plans.onlineBranch.addonPriceLabel"),
    billingNote: t("marketing.pricing.plans.onlineBranch.billingNote"),
    seats: t("marketing.pricing.plans.onlineBranch.seats"),
    highlighted: true,
    features: [
      t("marketing.pricing.plans.onlineBranch.features.f1"),
      t("marketing.pricing.plans.onlineBranch.features.f2"),
      t("marketing.pricing.plans.onlineBranch.features.f3"),
      t("marketing.pricing.plans.onlineBranch.features.f4"),
      t("marketing.pricing.plans.onlineBranch.features.f5"),
    ],
    ctaLabel: t("marketing.pricing.plans.onlineBranch.ctaLabel"),
    ctaTo: "/signup",
  },
]);

const comparisonRows = computed(() => [
  {
    key: "billing",
    aspect: t("marketing.pricing.comparisonRows.billing.aspect"),
    offline: t("marketing.pricing.comparisonRows.billing.offline"),
    online: t("marketing.pricing.comparisonRows.billing.online"),
    benefit: t("marketing.pricing.comparisonRows.billing.benefit"),
  },
  {
    key: "internet",
    aspect: t("marketing.pricing.comparisonRows.internet.aspect"),
    offline: t("marketing.pricing.comparisonRows.internet.offline"),
    online: t("marketing.pricing.comparisonRows.internet.online"),
    benefit: t("marketing.pricing.comparisonRows.internet.benefit"),
  },
  {
    key: "storage",
    aspect: t("marketing.pricing.comparisonRows.storage.aspect"),
    offline: t("marketing.pricing.comparisonRows.storage.offline"),
    online: t("marketing.pricing.comparisonRows.storage.online"),
    benefit: t("marketing.pricing.comparisonRows.storage.benefit"),
  },
  {
    key: "multiDevice",
    aspect: t("marketing.pricing.comparisonRows.multiDevice.aspect"),
    offline: t("marketing.pricing.comparisonRows.multiDevice.offline"),
    online: t("marketing.pricing.comparisonRows.multiDevice.online"),
    benefit: t("marketing.pricing.comparisonRows.multiDevice.benefit"),
  },
  {
    key: "qrOrder",
    aspect: t("marketing.pricing.comparisonRows.qrOrder.aspect"),
    offline: t("marketing.pricing.comparisonRows.qrOrder.offline"),
    online: t("marketing.pricing.comparisonRows.qrOrder.online"),
    benefit: t("marketing.pricing.comparisonRows.qrOrder.benefit"),
  },
  {
    key: "backup",
    aspect: t("marketing.pricing.comparisonRows.backup.aspect"),
    offline: t("marketing.pricing.comparisonRows.backup.offline"),
    online: t("marketing.pricing.comparisonRows.backup.online"),
    benefit: t("marketing.pricing.comparisonRows.backup.benefit"),
  },
  {
    key: "expiry",
    aspect: t("marketing.pricing.comparisonRows.expiry.aspect"),
    offline: t("marketing.pricing.comparisonRows.expiry.offline"),
    online: t("marketing.pricing.comparisonRows.expiry.online"),
    benefit: t("marketing.pricing.comparisonRows.expiry.benefit"),
  },
  {
    key: "costSecurity",
    aspect: t("marketing.pricing.comparisonRows.costSecurity.aspect"),
    offline: t("marketing.pricing.comparisonRows.costSecurity.offline"),
    online: t("marketing.pricing.comparisonRows.costSecurity.online"),
    benefit: t("marketing.pricing.comparisonRows.costSecurity.benefit"),
  },
]);

const carouselRef = ref<HTMLElement | null>(null);
const activeSlide = ref(0);

function splitPrice(label: string): { amount: string; unit: string } {
  const idx = label.indexOf(" / ");
  if (idx === -1) return { amount: label, unit: t("marketing.pricing.oneTimeUnit") };
  return { amount: label.slice(0, idx), unit: label.slice(idx + 1) };
}

function onCarouselScroll() {
  const el = carouselRef.value;
  if (!el || el.clientWidth === 0) return;
  const cards = Array.from(el.children) as HTMLElement[];
  const center = el.scrollLeft + el.clientWidth / 2;
  let closest = 0;
  let minDist = Infinity;
  cards.forEach((card, idx) => {
    const cardCenter = card.offsetLeft + card.offsetWidth / 2;
    const dist = Math.abs(cardCenter - center);
    if (dist < minDist) {
      minDist = dist;
      closest = idx;
    }
  });
  activeSlide.value = closest;
}

function scrollToSlide(idx: number) {
  const el = carouselRef.value;
  if (!el) return;
  const card = el.children[idx] as HTMLElement | undefined;
  if (!card) return;
  el.scrollTo({
    left: card.offsetLeft - (el.clientWidth - card.offsetWidth) / 2,
    behavior: "smooth",
  });
  activeSlide.value = idx;
}
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-7xl px-4 md:px-6">
        <div class="mx-auto max-w-2xl text-center">
          <h1
            class="text-3xl md:text-5xl font-bold tracking-[-0.03em] text-foreground text-balance"
          >
            {{ t("marketing.pricing.title") }}
          </h1>
          <p class="mt-4 text-base text-muted-foreground">
            {{ t("marketing.pricing.subtitle") }}
          </p>

          <!-- Billing Cycle Toggle -->
          <div class="mt-8 flex justify-center">
            <div
              class="inline-flex items-center rounded-sm border border-border bg-muted/60 p-1"
              role="group"
              :aria-label="t('marketing.pricing.cycleAria')"
            >
              <button
                type="button"
                :aria-pressed="billingCycle === 'monthly'"
                :class="[
                  'rounded-sm px-5 py-2 text-sm font-medium transition-colors',
                  billingCycle === 'monthly'
                    ? 'bg-background text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground',
                ]"
                @click="billingCycle = 'monthly'"
              >
                {{ t("marketing.pricing.monthly") }}
              </button>
              <button
                type="button"
                :aria-pressed="billingCycle === 'annual'"
                :class="[
                  'inline-flex items-center gap-2 rounded-sm px-5 py-2 text-sm font-medium transition-colors',
                  billingCycle === 'annual'
                    ? 'bg-background text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground',
                ]"
                @click="billingCycle = 'annual'"
              >
                <span>{{ t("marketing.pricing.annual") }}</span>
                <Badge class="bg-emerald-600 px-2 font-semibold text-white">{{
                  t("marketing.pricing.saveBadge")
                }}</Badge>
              </button>
            </div>
          </div>
        </div>

        <!-- Plans: horizontal snap carousel on mobile, 3-column grid on desktop -->
        <div
          ref="carouselRef"
          class="mt-6 -mx-4 flex snap-x snap-mandatory items-stretch gap-3 overflow-x-auto scroll-smooth px-[7.5vw] py-4 sm:px-[calc(50%-12rem)] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden lg:mx-0 lg:mt-10 lg:grid lg:grid-cols-3 lg:gap-6 lg:overflow-visible lg:px-0 lg:py-0"
          @scroll.passive="onCarouselScroll"
        >
          <div
            v-for="(plan, idx) in allPlans"
            :key="plan.id"
            :class="[
              'flex w-[85vw] max-w-sm shrink-0 snap-center flex-col rounded-2xl p-6 transition-all duration-300 ease-out motion-reduce:transition-none lg:w-auto lg:max-w-none lg:shrink lg:scale-100 lg:opacity-100 xl:p-7',
              activeSlide === idx
                ? 'scale-100 opacity-100'
                : 'scale-[0.95] opacity-75 cursor-pointer lg:cursor-auto',
              plan.highlighted
                ? 'border-2 border-primary bg-surface-elevated shadow-lg'
                : 'border border-border bg-card shadow-xs',
            ]"
            @click="activeSlide !== idx && scrollToSlide(idx)"
          >
            <!-- 1. Header -->
            <div class="flex flex-wrap items-center justify-between gap-2">
              <StatusBadge
                :status="plan.mode === 'offline' ? 'perpetual' : 'active'"
                :label="
                  plan.mode === 'offline'
                    ? t('marketing.pricing.offlineStatusLabel')
                    : t('marketing.pricing.onlineStatusLabel')
                "
              />
              <Badge
                v-if="plan.badge"
                :variant="plan.highlighted ? 'default' : 'muted'"
                :class="
                  plan.highlighted
                    ? 'bg-primary text-primary-foreground font-semibold'
                    : 'font-semibold'
                "
              >
                {{ plan.badge }}
              </Badge>
            </div>

            <h2 class="mt-4 text-xl font-bold text-foreground">
              {{ plan.name }}
            </h2>
            <p class="mt-1.5 min-h-[2.5rem] text-sm text-muted-foreground">
              {{ plan.description }}
            </p>

            <!-- 2. Price -->
            <div class="mt-5 min-h-[4.25rem]">
              <Transition
                mode="out-in"
                enter-active-class="transition-all duration-200 ease-out"
                enter-from-class="opacity-0 translate-y-1"
                enter-to-class="opacity-100 translate-y-0"
                leave-active-class="transition-all duration-150 ease-in"
                leave-from-class="opacity-100 translate-y-0"
                leave-to-class="opacity-0 -translate-y-1"
              >
                <div :key="`${plan.id}-${billingCycle}`">
                  <div class="flex items-baseline gap-1.5">
                    <span
                      class="font-mono text-3xl font-bold tracking-tight tabular-nums whitespace-nowrap text-foreground"
                    >
                      {{
                        splitPrice(
                          billingCycle === "annual" && plan.annualPriceLabel
                            ? plan.annualPriceLabel
                            : plan.priceLabel,
                        ).amount
                      }}
                    </span>
                    <span class="text-xs font-medium text-muted-foreground whitespace-nowrap">
                      {{
                        splitPrice(
                          billingCycle === "annual" && plan.annualPriceLabel
                            ? plan.annualPriceLabel
                            : plan.priceLabel,
                        ).unit
                      }}
                    </span>
                  </div>
                  <p
                    v-if="plan.annualSavingsLabel && billingCycle === 'annual'"
                    class="mt-2 inline-flex items-center rounded-full bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-400"
                  >
                    {{ plan.annualSavingsLabel }}
                  </p>
                  <p
                    v-else-if="plan.annualPriceLabel && plan.annualSavingsLabel"
                    class="mt-1.5 text-xs font-medium text-emerald-700 dark:text-emerald-400"
                  >
                    {{ t("marketing.pricing.annualPrefix") }} {{ plan.annualPriceLabel }} ·
                    {{ plan.annualSavingsLabel }}
                  </p>
                  <p v-else class="mt-1.5 text-xs text-muted-foreground">
                    {{ plan.billingNote }}
                  </p>
                </div>
              </Transition>
            </div>

            <!-- 3. CTA -->
            <RouterLink
              :to="localizePath(plan.ctaTo, locale === 'en' ? 'en' : 'id')"
              class="mt-6 block"
            >
              <Button :variant="plan.highlighted ? 'default' : 'outline'" class="w-full" size="lg">
                {{ plan.ctaLabel }}
              </Button>
            </RouterLink>

            <!-- 4. Quota Strip -->
            <div
              class="mt-6 rounded-lg border border-border/60 bg-muted/40 p-3 text-xs space-y-1.5"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-muted-foreground">{{ t("marketing.pricing.included") }}</span>
                <span class="font-semibold text-foreground text-right">{{ plan.seats }}</span>
              </div>
              <div v-if="plan.addonPriceLabel" class="flex items-center justify-between gap-2">
                <span class="text-muted-foreground">{{ t("marketing.pricing.addon") }}</span>
                <span class="font-medium text-foreground text-right">
                  {{ plan.addonPriceLabel }}
                </span>
              </div>
            </div>

            <!-- 5. Features -->
            <ul class="mt-5 space-y-2.5 text-sm">
              <li v-for="feat in plan.features" :key="feat" class="flex items-start gap-2.5">
                <Check class="mt-0.5 h-4 w-4 shrink-0 text-primary" />
                <span class="text-muted-foreground">{{ feat }}</span>
              </li>
            </ul>
          </div>
        </div>

        <!-- Mobile Carousel Dots -->
        <div class="mt-3 flex items-center justify-center gap-2 lg:hidden">
          <button
            v-for="(plan, idx) in allPlans"
            :key="plan.id"
            type="button"
            :aria-label="t('marketing.pricing.slideAria', { name: plan.name })"
            :aria-current="activeSlide === idx ? 'true' : undefined"
            :class="[
              'h-2 rounded-full transition-all duration-300 ease-out',
              activeSlide === idx ? 'w-6 bg-foreground' : 'w-2 bg-border hover:bg-muted-foreground',
            ]"
            @click="scrollToSlide(idx)"
          />
        </div>
        <p class="mt-2 text-center text-xs text-muted-foreground lg:hidden">
          {{ t("marketing.pricing.swipeHint") }}
        </p>

        <!-- Custom Request / Discount Note -->
        <p class="mt-6 text-center text-sm text-muted-foreground">
          {{ t("marketing.pricing.customNotePrefix") }}
          <a
            :href="`mailto:${brand.supportEmail}`"
            class="font-medium text-primary dark:text-foreground hover:underline"
          >
            {{ brand.supportEmail }}
          </a>
          .
        </p>

        <!-- Upgrade Assurance Callout -->
        <div
          v-reveal
          class="mt-10 mx-auto max-w-4xl rounded-xl border border-primary/20 bg-primary-soft p-5 flex items-start gap-3"
        >
          <Info class="h-5 w-5 shrink-0 text-primary mt-0.5" />
          <p class="text-sm leading-relaxed text-foreground">
            <strong>{{ t("marketing.pricing.assuranceStrong") }}</strong>
            {{ t("marketing.pricing.assuranceBody") }}
          </p>
        </div>

        <!-- Comparison Table -->
        <div id="comparison" class="mt-16">
          <h2 class="text-2xl font-semibold tracking-tight text-foreground mb-6">
            {{ t("marketing.pricing.comparisonTitle") }}
          </h2>
          <div v-reveal class="overflow-x-auto rounded-xl border border-border bg-card">
            <table class="w-full min-w-160 text-left text-sm">
              <thead
                class="border-b border-border bg-muted/50 text-xs uppercase tracking-wider text-muted-foreground"
              >
                <tr>
                  <th class="px-5 py-3.5 font-semibold">
                    {{ t("marketing.pricing.colAspect") }}
                  </th>
                  <th class="px-5 py-3.5 font-semibold">
                    {{ t("marketing.pricing.colOffline") }}
                  </th>
                  <th class="px-5 py-3.5 font-semibold">
                    {{ t("marketing.pricing.colOnline") }}
                  </th>
                  <th class="px-5 py-3.5 font-semibold">
                    {{ t("marketing.pricing.colBenefit") }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border">
                <tr v-for="row in comparisonRows" :key="row.key">
                  <td class="px-5 py-4 font-medium text-foreground">
                    {{ row.aspect }}
                  </td>
                  <td class="px-5 py-4 text-muted-foreground">
                    {{ row.offline }}
                  </td>
                  <td class="px-5 py-4 text-muted-foreground">
                    {{ row.online }}
                  </td>
                  <td class="px-5 py-4 text-muted-foreground">
                    {{ row.benefit }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
