<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Download, Loader2, Printer, QrCode } from "@lucide/vue";
import QRCode from "qrcode";
import { downloadQrCardPng } from "@/lib/qrCard";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import Dialog from "@/components/ui/Dialog.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { formatIDR } from "@/lib/utils";
import type { ProductDTO } from "@/lib/types";

const props = defineProps<{
  open: boolean;
  products: readonly ProductDTO[];
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
}>();

const { t } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();

const generating = ref(false);
const qrImages = ref<Record<string, string>>({});
const selectedIds = ref<Set<string>>(new Set());

function scanCode(product: ProductDTO): string {
  return (product.barcode || product.code || "").trim();
}

const readyProducts = computed(() => props.products.filter((p) => scanCode(p) !== ""));
const missingCodeCount = computed(() => props.products.length - readyProducts.value.length);

const selectedProducts = computed(() =>
  readyProducts.value.filter((p) => selectedIds.value.has(p.id)),
);

const allSelected = computed(
  () => readyProducts.value.length > 0 && selectedIds.value.size === readyProducts.value.length,
);

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function toggleSelectAll() {
  if (allSelected.value) {
    selectedIds.value = new Set();
  } else {
    selectedIds.value = new Set(readyProducts.value.map((p) => p.id));
  }
}

function toggleItem(id: string) {
  const next = new Set(selectedIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  selectedIds.value = next;
}

async function generateQrImages() {
  generating.value = true;
  const next: Record<string, string> = {};
  try {
    await Promise.all(
      readyProducts.value.map(async (product) => {
        const code = scanCode(product);
        next[product.id] = await QRCode.toDataURL(code, {
          width: 240,
          margin: 1,
          errorCorrectionLevel: "M",
          color: { dark: "#09090b", light: "#ffffff" },
        });
      }),
    );
    qrImages.value = next;
  } catch {
    toast.error(t("owner.products.qrSheet.generateError"));
  } finally {
    generating.value = false;
  }
}

watch(
  () => props.open,
  async (open) => {
    if (!open) return;
    selectedIds.value = new Set(readyProducts.value.map((p) => p.id));
    await generateQrImages();
  },
);

async function downloadCard(product: ProductDTO) {
  const code = scanCode(product);
  if (!code) return;
  try {
    await downloadQrCardPng({
      value: code,
      filename: product.name,
      title: product.name,
      subtitle: formatIDR(product.sellPrice),
      footerTitle: code,
      footerSubtitle: auth.activeStore?.name || "Tunaique",
      footerMono: true,
    });
  } catch {
    toast.error(t("owner.products.qrSheet.generateError"));
  }
}

function printSheet() {
  const items = selectedProducts.value;
  if (items.length === 0) return;

  const win = window.open("", "_blank", "width=900,height=700");
  if (!win) {
    toast.error(t("owner.products.qrSheet.popupBlocked"));
    return;
  }

  const storeName = escapeHtml(auth.activeStore?.name || "Tunaique");
  const cardsHtml = items
    .map((p) => {
      const src = qrImages.value[p.id] ?? "";
      const code = escapeHtml(scanCode(p));
      const name = escapeHtml(p.name);
      const price = escapeHtml(formatIDR(p.sellPrice));
      return `
        <div class="card">
          <div class="name">${name}</div>
          <div class="price">${price}</div>
          <img src="${src}" alt="${name}" />
          <div class="code">${code}</div>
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
  <title>${storeName} - QR Products</title>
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
    @media print {
      .no-print { display: none; }
    }
  </style>
</head>
<body>
  <div class="header">
    <h1>${storeName}</h1>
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
}
</script>

<template>
  <Dialog
    :open="props.open"
    :title="t('owner.products.qrSheet.title')"
    :description="t('owner.products.qrSheet.description')"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-4">
      <Alert v-if="missingCodeCount > 0" variant="warning">
        {{ t("owner.products.qrSheet.missingCodeNotice", { count: missingCodeCount }) }}
      </Alert>

      <div
        v-if="generating"
        class="flex items-center justify-center gap-2 py-12 text-sm text-muted-foreground"
      >
        <Loader2 class="h-4 w-4 animate-spin" />
        {{ t("owner.products.qrSheet.generating") }}
      </div>

      <div
        v-else-if="readyProducts.length === 0"
        class="rounded-lg border border-dashed border-border p-8 text-center text-sm text-muted-foreground"
      >
        <QrCode class="mx-auto mb-2 h-8 w-8 text-muted-foreground/70" />
        <p>{{ t("owner.products.qrSheet.empty") }}</p>
      </div>

      <template v-else>
        <div
          class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground"
        >
          <label class="inline-flex cursor-pointer items-center gap-2 font-medium text-foreground">
            <input
              type="checkbox"
              class="h-4 w-4 rounded border-border accent-primary"
              :checked="allSelected"
              @change="toggleSelectAll"
            />
            {{
              t("owner.products.qrSheet.selectAll", {
                selected: selectedProducts.length,
                total: readyProducts.length,
              })
            }}
          </label>
          <span class="font-mono">A4 · 3 / row</span>
        </div>

        <div class="grid max-h-[52vh] grid-cols-2 gap-3 overflow-y-auto pr-1 sm:grid-cols-3">
          <div
            v-for="product in readyProducts"
            :key="product.id"
            :class="[
              'group relative flex flex-col items-center rounded-lg border p-3 text-center transition-colors',
              selectedIds.has(product.id)
                ? 'border-primary/60 bg-primary/5'
                : 'border-border bg-card opacity-70',
            ]"
          >
            <input
              type="checkbox"
              class="absolute left-2 top-2 h-4 w-4 cursor-pointer rounded border-border accent-primary"
              :checked="selectedIds.has(product.id)"
              :aria-label="product.name"
              @change="toggleItem(product.id)"
            />
            <button
              type="button"
              class="absolute right-1.5 top-1.5 rounded-sm p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
              :title="t('owner.products.qrSheet.downloadCard')"
              @click="downloadCard(product)"
            >
              <Download class="h-3.5 w-3.5" />
            </button>

            <img
              v-if="qrImages[product.id]"
              :src="qrImages[product.id]"
              :alt="product.name"
              class="mt-4 h-28 w-28 rounded-sm border border-border bg-white p-1"
            />
            <p class="mt-2 line-clamp-2 text-xs font-semibold text-foreground">
              {{ product.name }}
            </p>
            <p class="text-[11px] font-semibold text-emerald-700">
              {{ formatIDR(product.sellPrice) }}
            </p>
            <p class="mt-0.5 truncate max-w-full font-mono text-[10px] text-muted-foreground">
              {{ scanCode(product) }}
            </p>
          </div>
        </div>
      </template>

      <div class="flex justify-end gap-2 border-t border-border pt-3">
        <Button variant="outline" @click="emit('update:open', false)">
          {{ t("owner.products.form.cancel") }}
        </Button>
        <Button :disabled="selectedProducts.length === 0 || generating" @click="printSheet">
          <Printer class="h-4 w-4" />
          {{ t("owner.products.qrSheet.print", { count: selectedProducts.length }) }}
        </Button>
      </div>
    </div>
  </Dialog>
</template>
