export interface BillingConfig {
  enabled: boolean;
  clientKey?: string;
  isProduction: boolean;
  baseMonthlyIdr: number;
  tier2SeatIdr: number;
  tier3SeatIdr: number;
  annualMonths: number;
}

export async function loadSnapScript(clientKey: string, isProduction: boolean): Promise<boolean> {
  if (window.snap) return true;
  if (!clientKey) return false;
  const src = isProduction
    ? "https://app.midtrans.com/snap/snap.js"
    : "https://app.sandbox.midtrans.com/snap/snap.js";
  const existing = document.querySelector<HTMLScriptElement>(`script[src="${src}"]`);
  if (existing) {
    return new Promise((resolve) => {
      existing.addEventListener("load", () => resolve(Boolean(window.snap)), { once: true });
      existing.addEventListener("error", () => resolve(false), { once: true });
    });
  }
  return new Promise((resolve) => {
    const script = document.createElement("script");
    script.src = src;
    script.setAttribute("data-client-key", clientKey);
    script.async = true;
    script.onload = () => resolve(Boolean(window.snap));
    script.onerror = () => resolve(false);
    document.head.appendChild(script);
  });
}
