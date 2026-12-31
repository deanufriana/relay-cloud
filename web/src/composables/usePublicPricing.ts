import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { rawRequest } from "@/lib/api";
import { formatIDR } from "@/lib/utils";

export interface PublicPricing {
  starterMonthlyIdr: number;
  starterAnnualIdr: number;
  extraSeatMonthIdr: number;
  extraSeatYearIdr: number;
  branchMonthlyIdr: number;
  branchAnnualIdr: number;
}

const DEFAULT_PRICING: PublicPricing = {
  starterMonthlyIdr: 99_000,
  starterAnnualIdr: 990_000,
  extraSeatMonthIdr: 59_000,
  extraSeatYearIdr: 590_000,
  branchMonthlyIdr: 249_000,
  branchAnnualIdr: 2_490_000,
};

const pricing = ref<PublicPricing>({ ...DEFAULT_PRICING });
let fetchPromise: Promise<void> | null = null;

function isValidPricing(data: unknown): data is PublicPricing {
  if (!data || typeof data !== "object") return false;
  const p = data as Record<string, unknown>;
  const keys: (keyof PublicPricing)[] = [
    "starterMonthlyIdr",
    "starterAnnualIdr",
    "extraSeatMonthIdr",
    "extraSeatYearIdr",
    "branchMonthlyIdr",
    "branchAnnualIdr",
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
  const extraSeatSuffix = computed(() => (isEn.value ? "/ extra terminal" : "/ terminal tambahan"));

  const starterMonthlyLabel = computed(
    () => `${formatIDR(pricing.value.starterMonthlyIdr)} ${monthlyUnit.value}`,
  );
  const starterAnnualLabel = computed(
    () => `${formatIDR(pricing.value.starterAnnualIdr)} ${annualUnit.value}`,
  );
  const starterAnnualSavingsLabel = computed(() => {
    const saved = pricing.value.starterMonthlyIdr * 12 - pricing.value.starterAnnualIdr;
    return saved > 0 ? `${savePrefix.value} ${formatIDR(saved)} ${annualUnit.value}` : "";
  });

  const branchMonthlyLabel = computed(
    () => `${formatIDR(pricing.value.branchMonthlyIdr)} ${monthlyUnit.value}`,
  );
  const branchAnnualLabel = computed(
    () => `${formatIDR(pricing.value.branchAnnualIdr)} ${annualUnit.value}`,
  );
  const branchAnnualSavingsLabel = computed(() => {
    const saved = pricing.value.branchMonthlyIdr * 12 - pricing.value.branchAnnualIdr;
    return saved > 0 ? `${savePrefix.value} ${formatIDR(saved)} ${annualUnit.value}` : "";
  });

  const extraSeatAddonLabel = computed(
    () => `+${formatIDR(pricing.value.extraSeatMonthIdr)} ${extraSeatSuffix.value}`,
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
