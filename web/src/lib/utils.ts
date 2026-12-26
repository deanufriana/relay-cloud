import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";
import type { Role } from "@/lib/types";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export const roleRank: Record<Role, number> = {
  kasir: 1,
  admin: 2,
  owner: 3,
};

export function roleAtLeast(role: Role | null | undefined, min: Role): boolean {
  if (!role) return false;
  return (roleRank[role] ?? 0) >= (roleRank[min] ?? 0);
}

/**
 * Half-up integer division matching internal/pkg/money:
 * computes round_half_up(num / den) for non-negative integers without floats.
 */
function mulDivHalfUp(amount: number, num: number, den: number): number {
  if (den <= 0 || amount <= 0 || num <= 0) return 0;
  const prod = amount * num;
  return Math.floor((prod + Math.floor(den / 2)) / den);
}

/**
 * Parses an exact decimal rate string (e.g. "0.1100", "0.11", "0") into integer basis points
 * (scale = 10_000) without floating-point arithmetic.
 */
export function parseRateToBP(raw: string | undefined | null): number {
  if (!raw) return 0;
  const trimmed = raw.trim();
  if (!trimmed || trimmed === "0") return 0;
  const [intPart = "0", fracPart = ""] = trimmed.split(".");
  const cleanInt = intPart.replace(/\D/g, "") || "0";
  const cleanFrac = fracPart.replace(/\D/g, "").padEnd(4, "0").slice(0, 4);
  return Number.parseInt(cleanInt, 10) * 10_000 + Number.parseInt(cleanFrac, 10);
}

export interface MoneyPreview {
  subtotal: number;
  discountAmount: number;
  taxAmount: number;
  roundingDiscount: number;
  total: number;
}

/**
 * Pure integer rupiah preview satisfying:
 * total == subtotal - discountAmount + taxAmount - roundingDiscount
 */
export function computeMoneyPreview(
  subtotalInput: number,
  opts: {
    discountType?: string;
    discountValue?: number;
    taxRate?: string;
    priceRounding?: number;
  } = {},
): MoneyPreview {
  const subtotal = Math.max(0, Math.round(Number.isFinite(subtotalInput) ? subtotalInput : 0));
  const rawDiscVal = Math.max(0, Math.round(opts.discountValue ?? 0));

  let discountAmount = 0;
  if (opts.discountType === "percent" && rawDiscVal > 0) {
    const pct = Math.min(100, rawDiscVal);
    discountAmount = mulDivHalfUp(subtotal, pct, 100);
  } else if (opts.discountType === "fixed" && rawDiscVal > 0) {
    discountAmount = Math.min(subtotal, rawDiscVal);
  }

  const taxableBase = Math.max(0, subtotal - discountAmount);
  const taxBP = parseRateToBP(opts.taxRate);
  const taxAmount = taxBP > 0 ? mulDivHalfUp(taxableBase, taxBP, 10_000) : 0;

  const preRoundTotal = taxableBase + taxAmount;
  const step = Math.max(0, Math.round(opts.priceRounding ?? 0));
  const roundingDiscount = step > 1 ? preRoundTotal % step : 0;
  const total = preRoundTotal - roundingDiscount;

  return {
    subtotal,
    discountAmount,
    taxAmount,
    roundingDiscount,
    total,
  };
}

export function formatIDR(amount: number): string {
  const safe = Number.isFinite(amount) ? Math.round(amount) : 0;
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(safe);
}

/**
 * Formats a rupiah figure compactly for chart axes (e.g. "Rp 14,2jt", "Rp 500rb").
 */
export function formatIDRCompact(amount: number): string {
  const safe = Number.isFinite(amount) ? Math.max(0, amount) : 0;
  const trim = (val: number) => val.toFixed(1).replace(/\.0$/, "").replace(".", ",");
  if (safe >= 1_000_000_000) return `Rp ${trim(safe / 1_000_000_000)}M`;
  if (safe >= 1_000_000) return `Rp ${trim(safe / 1_000_000)}jt`;
  if (safe >= 1_000) return `Rp ${trim(safe / 1_000)}rb`;
  return `Rp ${Math.round(safe)}`;
}

export function formatNumber(amount: number): string {
  const safe = Number.isFinite(amount) ? amount : 0;
  return new Intl.NumberFormat("id-ID").format(safe);
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return "—";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "—";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

export function generateIdempotencyKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2, 12)}`;
}
