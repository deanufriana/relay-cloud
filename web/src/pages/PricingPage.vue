<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink } from "vue-router";
import { Check, Info } from "lucide-vue-next";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { comparisonRows, offlinePlans, onlinePlans } from "@/config/pricing";

const selectedMode = ref<"offline" | "online">("online");
const billingCycle = ref<"monthly" | "annual">("monthly");

const activePlans = computed(() => (selectedMode.value === "offline" ? offlinePlans : onlinePlans));
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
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

          <!-- Mode Toggle -->
          <div class="mt-8 inline-flex rounded-sm border border-border bg-muted/60 p-1">
            <button
              type="button"
              :aria-pressed="selectedMode === 'offline'"
              :class="[
                'rounded-sm px-4 py-2 text-sm font-medium transition-colors',
                selectedMode === 'offline'
                  ? 'bg-background text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground',
              ]"
              @click="selectedMode = 'offline'"
            >
              Beli Putus (Offline)
            </button>
            <button
              type="button"
              :aria-pressed="selectedMode === 'online'"
              :class="[
                'rounded-sm px-4 py-2 text-sm font-medium transition-colors',
                selectedMode === 'online'
                  ? 'bg-background text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground',
              ]"
              @click="selectedMode = 'online'"
            >
              Langganan (Online)
            </button>
          </div>

          <div
            v-if="selectedMode === 'online'"
            class="mt-4 flex items-center justify-center gap-2 text-xs"
          >
            <button
              type="button"
              :class="[
                'rounded-full px-3 py-1 font-medium',
                billingCycle === 'monthly'
                  ? 'bg-primary-soft text-primary'
                  : 'text-muted-foreground hover:text-foreground',
              ]"
              @click="billingCycle = 'monthly'"
            >
              Bulanan
            </button>
            <button
              type="button"
              :class="[
                'rounded-full px-3 py-1 font-medium',
                billingCycle === 'annual'
                  ? 'bg-primary-soft text-primary'
                  : 'text-muted-foreground hover:text-foreground',
              ]"
              @click="billingCycle = 'annual'"
            >
              Tahunan
            </button>
          </div>
        </div>

        <!-- Plans -->
        <div
          :class="[
            'mt-12 grid gap-6',
            activePlans.length === 1
              ? 'max-w-xl mx-auto grid-cols-1'
              : 'grid-cols-1 md:grid-cols-2 max-w-4xl mx-auto',
          ]"
        >
          <div
            v-for="plan in activePlans"
            :key="plan.id"
            :class="[
              'flex flex-col justify-between p-6 md:p-8',
              plan.highlighted
                ? 'rounded-2xl border border-border-subtle bg-surface-elevated shadow-lg'
                : 'rounded-xl border border-border bg-card shadow-xs',
            ]"
          >
            <div>
              <div class="flex items-center justify-between gap-2">
                <StatusBadge
                  :status="plan.mode === 'offline' ? 'perpetual' : 'active'"
                  :label="plan.mode === 'offline' ? 'Perpetual Offline' : 'Cloud Online'"
                />
                <span v-if="plan.badge" class="text-xs font-medium text-primary">
                  {{ plan.badge }}
                </span>
              </div>

              <h2 class="mt-4 text-2xl font-bold text-foreground">{{ plan.name }}</h2>
              <p class="mt-2 text-sm text-muted-foreground">{{ plan.description }}</p>

              <div class="mt-6">
                <p class="font-mono text-3xl font-bold tabular-nums text-foreground">
                  {{
                    billingCycle === "annual" && plan.annualPriceLabel
                      ? plan.annualPriceLabel
                      : plan.priceLabel
                  }}
                </p>
                <p class="mt-1 text-xs text-muted-foreground">{{ plan.billingNote }}</p>
                <p class="mt-2 text-xs font-medium text-foreground">{{ plan.seats }}</p>
              </div>

              <ul class="mt-6 space-y-2.5 text-sm">
                <li v-for="feat in plan.features" :key="feat" class="flex items-start gap-2.5">
                  <Check class="mt-0.5 h-4 w-4 shrink-0 text-primary" />
                  <span class="text-muted-foreground">{{ feat }}</span>
                </li>
              </ul>
            </div>

            <RouterLink :to="plan.ctaTo" class="mt-8 block">
              <Button :variant="plan.highlighted ? 'default' : 'outline'" class="w-full" size="lg">
                {{ plan.ctaLabel }}
              </Button>
            </RouterLink>
          </div>
        </div>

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
                  <td class="px-5 py-4 font-medium text-foreground">{{ row.aspect }}</td>
                  <td class="px-5 py-4 text-muted-foreground">{{ row.offline }}</td>
                  <td class="px-5 py-4 text-muted-foreground">{{ row.online }}</td>
                  <td class="px-5 py-4 text-muted-foreground">{{ row.benefit }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
