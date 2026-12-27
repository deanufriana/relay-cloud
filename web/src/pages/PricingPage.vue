<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink } from "vue-router";
import { Check, Info } from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { comparisonRows, offlinePlans, onlinePlans } from "@/config/pricing";
import { brand } from "@/config/brand";

const billingCycle = ref<"monthly" | "annual">("monthly");
const allPlans = computed(() => [...offlinePlans, ...onlinePlans]);

const carouselRef = ref<HTMLElement | null>(null);
const activeSlide = ref(0);

function splitPrice(label: string): { amount: string; unit: string } {
  const idx = label.indexOf(" / ");
  if (idx === -1) return { amount: label, unit: "sekali bayar" };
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
            Harga transparan untuk setiap tahap bisnis Anda.
          </h1>
          <p class="mt-4 text-base text-muted-foreground">
            Mulai dari Beli Putus Offline untuk satu toko, atau aktifkan Cloud Online untuk
            sinkronisasi multi-cabang.
          </p>

          <!-- Billing Cycle Toggle -->
          <div class="mt-8 flex justify-center">
            <div
              class="inline-flex items-center rounded-sm border border-border bg-muted/60 p-1"
              role="group"
              aria-label="Siklus tagihan Cloud"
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
                Bulanan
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
                <span>Tahunan</span>
                <span
                  class="rounded-full bg-emerald-600 px-2 py-0.5 text-[11px] font-semibold text-white"
                >
                  Hemat 2 bln
                </span>
              </button>
            </div>
          </div>
        </div>

        <!-- Plans: horizontal snap carousel on mobile, 3-column grid on desktop -->
        <div
          ref="carouselRef"
          class="mt-8 -mx-4 flex snap-x snap-mandatory gap-4 overflow-x-auto px-4 py-2 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden lg:mx-0 lg:grid lg:grid-cols-3 lg:gap-6 lg:overflow-visible lg:px-0 lg:py-0"
          @scroll.passive="onCarouselScroll"
        >
          <div
            v-for="plan in allPlans"
            :key="plan.id"
            :class="[
              'flex w-[85vw] max-w-sm shrink-0 snap-center flex-col rounded-2xl p-6 lg:w-auto lg:max-w-none lg:shrink xl:p-7',
              plan.highlighted
                ? 'border-2 border-primary bg-surface-elevated shadow-lg'
                : 'border border-border bg-card shadow-xs',
            ]"
          >
            <!-- 1. Header -->
            <div class="flex flex-wrap items-center justify-between gap-2">
              <StatusBadge
                :status="plan.mode === 'offline' ? 'perpetual' : 'active'"
                :label="plan.mode === 'offline' ? 'Perpetual Offline' : 'Cloud Online'"
              />
              <span
                v-if="plan.badge"
                :class="[
                  'rounded-full px-2.5 py-0.5 text-[11px] font-semibold whitespace-nowrap',
                  plan.highlighted
                    ? 'bg-primary text-primary-foreground'
                    : 'bg-muted text-muted-foreground',
                ]"
              >
                {{ plan.badge }}
              </span>
            </div>

            <h2 class="mt-4 text-xl font-bold text-foreground">
              {{ plan.name }}
            </h2>
            <p class="mt-1.5 min-h-[2.5rem] text-sm text-muted-foreground">
              {{ plan.description }}
            </p>

            <!-- 2. Price -->
            <div class="mt-5 min-h-[4.25rem]">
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
                Tahunan {{ plan.annualPriceLabel }} · {{ plan.annualSavingsLabel }}
              </p>
              <p v-else class="mt-1.5 text-xs text-muted-foreground">
                {{ plan.billingNote }}
              </p>
            </div>

            <!-- 3. CTA -->
            <RouterLink :to="plan.ctaTo" class="mt-6 block">
              <Button :variant="plan.highlighted ? 'default' : 'outline'" class="w-full" size="lg">
                {{ plan.ctaLabel }}
              </Button>
            </RouterLink>

            <!-- 4. Quota Strip -->
            <div
              class="mt-6 rounded-lg border border-border/60 bg-muted/40 p-3 text-xs space-y-1.5"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-muted-foreground">Termasuk</span>
                <span class="font-semibold text-foreground text-right">{{ plan.seats }}</span>
              </div>
              <div v-if="plan.addonPriceLabel" class="flex items-center justify-between gap-2">
                <span class="text-muted-foreground">Tambahan</span>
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
        <div class="mt-4 flex items-center justify-center gap-2 lg:hidden">
          <button
            v-for="(plan, idx) in allPlans"
            :key="plan.id"
            type="button"
            :aria-label="`Lihat paket ${plan.name}`"
            :aria-current="activeSlide === idx ? 'true' : undefined"
            :class="[
              'h-2 rounded-full transition-all',
              activeSlide === idx ? 'w-6 bg-foreground' : 'w-2 bg-border hover:bg-muted-foreground',
            ]"
            @click="scrollToSlide(idx)"
          />
        </div>
        <p class="mt-2 text-center text-xs text-muted-foreground lg:hidden">
          Geser untuk melihat semua paket
        </p>

        <!-- Custom Request / Discount Note -->
        <p class="mt-6 text-center text-sm text-muted-foreground">
          Perpanjangan opsional dukungan Beli Putus Rp 450.000 / thn setelah tahun pertama. Butuh
          paket khusus atau diskon? Hubungi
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
          class="mt-10 mx-auto max-w-4xl rounded-xl border border-primary/20 bg-primary-soft p-5 flex items-start gap-3"
        >
          <Info class="h-5 w-5 shrink-0 text-primary mt-0.5" />
          <p class="text-sm leading-relaxed text-foreground">
            <strong>Mulai dari Beli Putus Offline sekarang.</strong> Upgrade ke Online kapan pun
            toko Anda siap ekspansi tanpa instal ulang aplikasi. Data penjualan lama tetap tersimpan
            aman secara lokal tanpa mengganggu nomor urut faktur cloud.
          </p>
        </div>

        <!-- Comparison Table -->
        <div id="comparison" class="mt-16">
          <h2 class="text-2xl font-semibold tracking-tight text-foreground mb-6">
            Perbandingan Lengkap: Offline (Beli Putus) vs Online (Langganan)
          </h2>
          <div class="overflow-x-auto rounded-xl border border-border bg-card">
            <table class="w-full min-w-160 text-left text-sm">
              <thead
                class="border-b border-border bg-muted/50 text-xs uppercase tracking-wider text-muted-foreground"
              >
                <tr>
                  <th class="px-5 py-3.5 font-semibold">Aspek</th>
                  <th class="px-5 py-3.5 font-semibold">Offline (Beli Putus)</th>
                  <th class="px-5 py-3.5 font-semibold">Online (Langganan)</th>
                  <th class="px-5 py-3.5 font-semibold">Manfaat</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border">
                <tr v-for="row in comparisonRows" :key="row.aspect">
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
