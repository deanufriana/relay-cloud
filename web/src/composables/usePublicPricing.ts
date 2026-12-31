import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { rawRequest } from "@/lib/api";
import { formatIDR } from "@/lib/utils";

export interface PublicPricing {
  baseMonthlyIdr: number;
  tier2SeatIdr: number;
  tier3SeatIdr: number;
  annualMonths: number;
}

const DEFAULT_PRICING: PublicPricing = {
  baseMonthlyIdr: 99_000,
  tier2SeatIdr: 59_000,
  tier3SeatIdr: 39_000,
  annualMonths: 10,
};

export function calcMonthlyTotal(p: PublicPricing, extraSeats: number): number {
  let total = p.baseMonthlyIdr;
  if (extraSeats >= 1) total += p.tier2SeatIdr;
  if (extraSeats >= 2) total += (extraSeats - 1) * p.tier3SeatIdr;
  return total;
}

const pricing = ref<PublicPricing>({ ...DEFAULT_PRICING });
let fetchPromise: Promise<void> | null = null;

function isValidPricing(data: unknown): data is PublicPricing {
  if (!data || typeof data !== "object") return false;
  const p = data as Record<string, unknown>;
  const keys: (keyof PublicPricing)[] = [
    "baseMonthlyIdr",
    "tier2SeatIdr",
    "tier3SeatIdr",
    "annualMonths",
  ];
  return keys.every(
    (k) => typeof p[k] === "number" && Number.isFinite(p[k]) && (p[k] as number) > 0,
  );
}

export function loadPublicPricing(): Promise<void> {
  if (typeof window === "undefined") return Promise.resolve();
  if (fetchPromise) return fetchPromise;
  fetchPromise = rawRequest<PublicPricing>("/public/pricing", { skipAuth: true })
    .then((data) => {
      if (isValidPricing(data)) {
        pricing.value = data;
      }
    })
    .catch(() => {
      // Keep default pricing if offline or API unreachable; allow retry on next mount.
      fetchPromise = null;
    });
  return fetchPromise;
}

export function usePublicPricing() {
  const { locale } = useI18n();

  onMounted(() => {
    void loadPublicPricing();
  });

  const isEn = computed(() => locale.value === "en");

  const monthlyUnit = computed(() => (isEn.value ? "/ mo" : "/ bln"));
  const annualUnit = computed(() => (isEn.value ? "/ yr" : "/ thn"));
  const savePrefix = computed(() => (isEn.value ? "Save" : "Hemat"));

  const starterMonthlyIdr = computed(() => calcMonthlyTotal(pricing.value, 0));
  const starterAnnualIdr = computed(() => starterMonthlyIdr.value * pricing.value.annualMonths);

  // 5 terminals = 2 base + 3 extra (1 tier-2 + 2 tier-3)
  const branchMonthlyIdr = computed(() => calcMonthlyTotal(pricing.value, 3));
  const branchAnnualIdr = computed(() => branchMonthlyIdr.value * pricing.value.annualMonths);

  const starterMonthlyLabel = computed(
    () => `${formatIDR(starterMonthlyIdr.value)} ${monthlyUnit.value}`,
  );
  const starterAnnualLabel = computed(
    () => `${formatIDR(starterAnnualIdr.value)} ${annualUnit.value}`,
  );
  const starterAnnualSavingsLabel = computed(() => {
    const saved = starterMonthlyIdr.value * 12 - starterAnnualIdr.value;
    return saved > 0 ? `${savePrefix.value} ${formatIDR(saved)} ${annualUnit.value}` : "";
  });

  const branchMonthlyLabel = computed(
    () => `${formatIDR(branchMonthlyIdr.value)} ${monthlyUnit.value}`,
  );
  const branchAnnualLabel = computed(
    () => `${formatIDR(branchAnnualIdr.value)} ${annualUnit.value}`,
  );
  const branchAnnualSavingsLabel = computed(() => {
    const saved = branchMonthlyIdr.value * 12 - branchAnnualIdr.value;
    return saved > 0 ? `${savePrefix.value} ${formatIDR(saved)} ${annualUnit.value}` : "";
  });

  const extraSeatAddonLabel = computed(() =>
    isEn.value
      ? `3rd: +${formatIDR(pricing.value.tier2SeatIdr)} · 4th+: +${formatIDR(pricing.value.tier3SeatIdr)} / mo`
      : `Ke-3: +${formatIDR(pricing.value.tier2SeatIdr)} · Ke-4+: +${formatIDR(pricing.value.tier3SeatIdr)} / bln`,
  );

  return {
    pricing,
    starterMonthlyLabel,
    starterAnnualLabel,
    starterAnnualSavingsLabel,
    branchMonthlyLabel,
    branchAnnualLabel,
    branchAnnualSavingsLabel,
    extraSeatAddonLabel,
  };
}
