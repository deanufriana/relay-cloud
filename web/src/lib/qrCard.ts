import QRCode from "qrcode";

export interface QrCardOptions {
  /** Data encoded inside the QR code (URL, barcode, or SKU). */
  value: string;
  /** File basename without extension (slugified automatically). */
  filename: string;
  /** Header text above the QR code. */
  title: string;
  /** Optional secondary line under the title (e.g. formatted price). */
  subtitle?: string;
  /** Primary label under the QR code (e.g. table name or product code). */
  footerTitle: string;
  /** Optional helper line under footerTitle (e.g. "Scan to view menu & order"). */
  footerSubtitle?: string;
  /** Use monospace font for footerTitle (best for product SKU/barcode). */
  footerMono?: boolean;
  /** Show subtle "Powered by Tunaique" mark in bottom-right corner. */
  branding?: boolean;
}

function slugify(raw: string, fallback: string): string {
  const s = raw
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
  return s || fallback;
}

/** Renders a clean white print-ready QR card onto a canvas and triggers a PNG download. */
export async function downloadQrCardPng(options: QrCardOptions): Promise<void> {
  const width = 600;
  const height = 740;
  const qrSize = 440;

  const qrCanvas = document.createElement("canvas");
  await QRCode.toCanvas(qrCanvas, options.value, {
    width: qrSize,
    margin: 1,
    errorCorrectionLevel: "M",
    color: { dark: "#09090b", light: "#ffffff" },
  });

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;

  ctx.fillStyle = "#ffffff";
  ctx.fillRect(0, 0, width, height);

  ctx.strokeStyle = "#e4e4e7";
  ctx.lineWidth = 4;
  ctx.strokeRect(20, 20, width - 40, height - 40);

  ctx.textAlign = "center";
  ctx.fillStyle = "#18181b";
  ctx.font = "700 28px Inter, system-ui, sans-serif";
  const title = options.title.length > 28 ? `${options.title.slice(0, 27)}…` : options.title;
  ctx.fillText(title, width / 2, options.subtitle ? 68 : 80);

  if (options.subtitle) {
    ctx.fillStyle = "#059669";
    ctx.font = "600 24px Inter, system-ui, sans-serif";
    ctx.fillText(options.subtitle, width / 2, 102);
  }

  const qrX = (width - qrSize) / 2;
  const qrY = options.subtitle ? 124 : 112;
  ctx.drawImage(qrCanvas, qrX, qrY, qrSize, qrSize);

  ctx.fillStyle = options.footerMono ? "#52525b" : "#09090b";
  ctx.font = options.footerMono
    ? "500 22px ui-monospace, SFMono-Regular, monospace"
    : "700 42px Inter, system-ui, sans-serif";
  ctx.fillText(options.footerTitle, width / 2, 622);

  if (options.footerSubtitle) {
    ctx.fillStyle = "#71717a";
    ctx.font = "400 21px Inter, system-ui, sans-serif";
    ctx.fillText(options.footerSubtitle, width / 2, 666);
  }

  if (options.branding) {
    ctx.fillStyle = "#a1a1aa";
    ctx.textAlign = "right";
    ctx.font = "500 13px Inter, system-ui, sans-serif";
    ctx.fillText("Powered by ", width - 98, height - 34);
    ctx.fillStyle = "#059669";
    ctx.font = "700 13px Inter, system-ui, sans-serif";
    ctx.fillText("Tunaique", width - 38, height - 34);
  }

  const link = document.createElement("a");
  link.download = `qr-${slugify(options.filename, "card")}.png`;
  link.href = canvas.toDataURL("image/png");
  link.click();
}
