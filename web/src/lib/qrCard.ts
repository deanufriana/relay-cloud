import { encode, renderSVG } from "uqr";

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

  const qr = encode(options.value, { ecc: "M", border: 4 });
  const qrX = (width - qrSize) / 2;
  const qrY = options.subtitle ? 124 : 112;
  const cellSize = qrSize / qr.size;
  ctx.fillStyle = "#09090b";
  for (let row = 0; row < qr.size; row += 1) {
    for (let col = 0; col < qr.size; col += 1) {
      if (qr.data[row]?.[col]) {
        const x = Math.floor(qrX + col * cellSize);
        const y = Math.floor(qrY + row * cellSize);
        const w = Math.ceil(qrX + (col + 1) * cellSize) - x;
        const h = Math.ceil(qrY + (row + 1) * cellSize) - y;
        ctx.fillRect(x, y, w, h);
      }
    }
  }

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

export interface QrPrintItem {
  code: string;
  name: string;
  price?: string;
  footer?: string;
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

/** Opens a print-ready A4 sheet of product QR cards. Returns false if the popup was blocked. */
export async function printQrSheet(storeName: string, items: QrPrintItem[]): Promise<boolean> {
  const images = items.map((item) => {
    const svg = renderSVG(item.code, {
      ecc: "M",
      border: 4,
      blackColor: "#09090b",
      whiteColor: "#ffffff",
    });
    return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
  });

  const win = window.open("", "_blank", "width=900,height=700");
  if (!win) return false;

  const safeStore = escapeHtml(storeName);
  const cardsHtml = items
    .map((item, i) => {
      const name = escapeHtml(item.name);
      const priceHtml = item.price ? `<div class="price">${escapeHtml(item.price)}</div>` : "";
      const footer = escapeHtml(item.footer ?? item.code);
      return `
        <div class="card">
          <div class="name">${name}</div>
          ${priceHtml}
          <img src="${images[i]}" alt="${name}" />
          <div class="code">${footer}</div>
        </div>
      `;
    })
    .join("");

  win.document.open();
  win.document.write(
    `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${safeStore} - QR Products</title>
  <style>
    @page { size: A4; margin: 12mm; }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: Inter, system-ui, -apple-system, sans-serif;
      color: #09090b;
      background: #fff;
    }
    .header {
      display: flex;
      justify-content: space-between;
      align-items: baseline;
      margin-bottom: 12px;
      padding-bottom: 8px;
      border-bottom: 1px solid #e4e4e7;
    }
    .header h1 { font-size: 16px; margin: 0; }
    .header span { font-size: 12px; color: #71717a; }
    .grid {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 10px;
    }
    .card {
      border: 1px dashed #a1a1aa;
      border-radius: 8px;
      padding: 12px 10px;
      text-align: center;
      break-inside: avoid;
      page-break-inside: avoid;
    }
    .name {
      font-size: 13px;
      font-weight: 700;
      line-height: 1.25;
      min-height: 2.5em;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }
    .price {
      font-size: 12px;
      font-weight: 600;
      color: #059669;
      margin-top: 2px;
    }
    .card img {
      width: 128px;
      height: 128px;
      display: block;
      margin: 8px auto;
    }
    .code {
      font-family: ui-monospace, SFMono-Regular, monospace;
      font-size: 11px;
      color: #52525b;
      word-break: break-all;
    }
  </style>
</head>
<body>
  <div class="header">
    <h1>${safeStore}</h1>
    <span>${items.length} QR</span>
  </div>
  <div class="grid">${cardsHtml}</div>
  <script>
    window.addEventListener("load", function () {
      setTimeout(function () { window.print(); }, 150);
    });
  </` +
      `script>
</body>
</html>`,
  );
  win.document.close();
  return true;
}
