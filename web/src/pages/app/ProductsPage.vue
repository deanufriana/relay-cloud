<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import {
  ArrowLeftRight,
  Download,
  History,
  ImagePlus,
  Package,
  Pencil,
  Plus,
  Search,
  Trash2,
  Upload,
} from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError, isMockMode, resolveMediaUrl } from "@/lib/api";
import { compressImageFile } from "@/lib/compressImage";
import { brand } from "@/config/brand";
import { formatDateTime, formatIDR, formatNumber } from "@/lib/utils";
import type {
  CategoryDTO,
  Envelope,
  ImportReportDTO,
  ProductDTO,
  StockMovementDTO,
  UnitDTO,
} from "@/lib/types";

const auth = useAuthStore();
const toast = useToastStore();
const products = ref<ProductDTO[]>([]);
const categoriesList = ref<CategoryDTO[]>([]);
const unitsList = ref<UnitDTO[]>([]);
const search = ref("");
const selectedCategory = ref("Semua");
const lowStockOnly = ref(false);
const loading = ref(false);
const error = ref("");

// Create / Edit modal
const modalOpen = ref(false);
const editingId = ref<string | null>(null);
const saving = ref(false);
const formError = ref("");

const form = reactive({
  name: "",
  code: "",
  barcode: "",
  categoryId: "",
  unitId: "",
  sellPrice: "0",
  buyPrice: "",
  openingStock: "0",
  minStock: "0",
  description: "",
});

// Stock Adjust modal
const adjustOpen = ref(false);
const adjustTarget = ref<ProductDTO | null>(null);
const adjustType = ref<"adjustment" | "opname">("adjustment");
const adjustValue = ref("0");
const adjustNote = ref("");
const adjustSaving = ref(false);
const adjustError = ref("");

// Movements modal
const movementsOpen = ref(false);
const movementsTarget = ref<ProductDTO | null>(null);
const movements = ref<StockMovementDTO[]>([]);
const movementsLoading = ref(false);

// Import modal
const importOpen = ref(false);
const importFile = ref<File | null>(null);
const importBusy = ref(false);
const importReport = ref<ImportReportDTO | null>(null);
const importError = ref("");

// Delete confirm
const deleteTarget = ref<ProductDTO | null>(null);
const deleting = ref(false);

const categories = computed(() => {
  const unique = new Set<string>();
  for (const p of products.value) {
    if (p.categoryName) unique.add(p.categoryName);
  }
  return ["Semua", ...Array.from(unique).sort((a, b) => a.localeCompare(b))];
});

const filteredProducts = computed(() => {
  const q = search.value.trim().toLowerCase();
  return products.value.filter((p) => {
    const matchLow = !lowStockOnly.value || p.stock <= (p.minStock ?? 0);
    const matchCategory =
      selectedCategory.value === "Semua" || p.categoryName === selectedCategory.value;
    const matchSearch =
      !q ||
      p.name.toLowerCase().includes(q) ||
      (p.code ?? "").toLowerCase().includes(q) ||
      (p.barcode ?? "").toLowerCase().includes(q);
    return matchLow && matchCategory && matchSearch;
  });
});

const isAdmin = computed(() => auth.hasMinRole("admin"));
const canEditHpp = isAdmin;

function openCreate() {
  editingId.value = null;
  form.name = "";
  form.code = "";
  form.barcode = "";
  form.categoryId = "";
  form.unitId = "";
  form.sellPrice = "0";
  form.buyPrice = "";
  form.openingStock = "0";
  form.minStock = "0";
  form.description = "";
  formError.value = "";
  modalOpen.value = true;
}

function openEdit(product: ProductDTO) {
  editingId.value = product.id;
  form.name = product.name;
  form.code = product.code ?? "";
  form.barcode = product.barcode ?? "";
  form.categoryId = product.categoryId ?? "";
  form.unitId = product.unitId ?? "";
  form.sellPrice = String(product.sellPrice);
  form.buyPrice = product.buyPrice !== undefined ? String(product.buyPrice) : "";
  form.openingStock = String(product.stock);
  form.minStock = String(product.minStock ?? 0);
  form.description = product.description ?? "";
  formError.value = "";
  modalOpen.value = true;
}

async function saveProduct() {
  saving.value = true;
  formError.value = "";
  const payload: Record<string, unknown> = {
    name: form.name.trim(),
    code: form.code.trim() || undefined,
    barcode: form.barcode.trim() || undefined,
    categoryId: form.categoryId || undefined,
    unitId: form.unitId || undefined,
    sellPrice: Number(form.sellPrice || 0),
    minStock: Number(form.minStock || 0),
    description: form.description.trim() || undefined,
  };
  if (canEditHpp.value && form.buyPrice !== "") {
    payload.buyPrice = Number(form.buyPrice);
  }
  if (!editingId.value) {
    payload.openingStock = Number(form.openingStock || 0);
  }

  try {
    if (editingId.value) {
      await auth.api(`/products/${editingId.value}`, {
        method: "PATCH",
        body: payload,
      });
    } else {
      await auth.api("/products", {
        method: "POST",
        body: payload,
      });
    }
    modalOpen.value = false;
    toast.success(editingId.value ? "Perubahan produk disimpan." : "Produk baru ditambahkan.");
    await loadProducts();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : "Gagal menyimpan produk.";
  } finally {
    saving.value = false;
  }
}

function openAdjust(product: ProductDTO) {
  adjustTarget.value = product;
  adjustType.value = "adjustment";
  adjustValue.value = "0";
  adjustNote.value = "";
  adjustError.value = "";
  adjustOpen.value = true;
}

async function submitAdjust() {
  if (!adjustTarget.value) return;
  const note = adjustNote.value.trim();
  if (!note) {
    adjustError.value = "Catatan penyesuaian stok wajib diisi.";
    return;
  }
  const num = Math.round(Number(adjustValue.value));
  adjustSaving.value = true;
  adjustError.value = "";
  const body =
    adjustType.value === "opname"
      ? { type: "opname", targetQty: num, note }
      : { type: "adjustment", delta: num, note };
  try {
    await auth.api(`/products/${adjustTarget.value.id}/stock-adjust`, {
      method: "POST",
      body,
    });
    adjustOpen.value = false;
    toast.success("Stok berhasil diperbarui.");
    await loadProducts();
  } catch (err) {
    adjustError.value = err instanceof ApiError ? err.message : "Gagal menyesuaikan stok.";
  } finally {
    adjustSaving.value = false;
  }
}

async function openMovements(product: ProductDTO) {
  movementsTarget.value = product;
  movementsOpen.value = true;
  movementsLoading.value = true;
  movements.value = [];
  try {
    const res = await auth.api<Envelope<StockMovementDTO>>(`/products/${product.id}/movements`);
    movements.value = res.data ?? [];
  } catch {
    movements.value = [];
  } finally {
    movementsLoading.value = false;
  }
}

async function uploadImage(product: ProductDTO, event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  const compressed = await compressImageFile(file);
  const fd = new FormData();
  fd.append("file", compressed);
  try {
    await auth.api(`/products/${product.id}/image`, { method: "POST", body: fd });
    toast.success("Gambar produk diperbarui.");
    await loadProducts();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal mengunggah gambar.");
  }
}

async function confirmDelete() {
  if (!deleteTarget.value) return;
  deleting.value = true;
  try {
    await auth.api(`/products/${deleteTarget.value.id}`, { method: "DELETE" });
    deleteTarget.value = null;
    toast.success("Produk berhasil dihapus.");
    await loadProducts();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal menghapus produk.");
  } finally {
    deleting.value = false;
  }
}

async function downloadImportTemplate() {
  try {
    const csv = await auth.api<string>("/products/import-template");
    triggerDownload(new Blob([csv], { type: "text/csv;charset=utf-8;" }), "products-template.csv");
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal mengunduh template.");
  }
}

function onImportFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  importFile.value = input.files?.[0] ?? null;
}

async function submitImport() {
  if (!importFile.value && !isMockMode) {
    importError.value = "Pilih file CSV/XLSX terlebih dahulu.";
    return;
  }
  importBusy.value = true;
  importError.value = "";
  importReport.value = null;
  try {
    const fd = new FormData();
    if (importFile.value) fd.append("file", importFile.value);
    const report = await auth.api<ImportReportDTO>("/products/import", {
      method: "POST",
      body: fd,
    });
    importReport.value = report;
    toast.success(`Import selesai: ${report.created} dibuat, ${report.updated} diperbarui.`);
    await loadProducts();
  } catch (err) {
    importError.value = err instanceof ApiError ? err.message : "Gagal mengimpor produk.";
  } finally {
    importBusy.value = false;
  }
}

async function loadProducts() {
  loading.value = true;
  error.value = "";
  try {
    const [prodRes, catRes, unitRes] = await Promise.all([
      auth.api<Envelope<ProductDTO>>("/products?perPage=100"),
      auth.api<Envelope<CategoryDTO>>("/categories").catch(() => ({ data: [] })),
      auth.api<Envelope<UnitDTO>>("/units").catch(() => ({ data: [] })),
    ]);
    products.value = prodRes.data ?? [];
    categoriesList.value = catRes.data ?? [];
    unitsList.value = unitRes.data ?? [];
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "Gagal memuat katalog produk.";
  } finally {
    loading.value = false;
  }
}

function triggerDownload(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

async function exportCatalog() {
  if (isMockMode) {
    const header = "Code,Barcode,Name,Category,SellPrice,BuyPrice,Stock\n";
    const rows = products.value
      .map((p) =>
        [
          p.code ?? "",
          p.barcode ?? "",
          `"${p.name.replace(/"/g, '""')}"`,
          p.categoryName ?? "",
          p.sellPrice,
          p.buyPrice ?? "",
          p.stock,
        ].join(","),
      )
      .join("\n");
    triggerDownload(
      new Blob([header + rows], { type: "text/csv;charset=utf-8;" }),
      "products-export.csv",
    );
    toast.success("Katalog CSV berhasil diunduh.");
    return;
  }

  const storeId = auth.activeStore?.id ?? auth.accessibleStores[0]?.id;
  const doFetch = () =>
    fetch(`${brand.apiBase}/products/export`, {
      headers: {
        Authorization: `Bearer ${auth.accessToken ?? ""}`,
        ...(storeId ? { "X-Store-Id": storeId } : {}),
      },
    });

  try {
    let res = await doFetch();
    if (res.status === 401 && (await auth.refresh())) {
      res = await doFetch();
    }
    if (!res.ok) throw new Error("Gagal mengekspor katalog.");
    triggerDownload(await res.blob(), "products-export.xlsx");
    toast.success("Katalog Excel berhasil diunduh.");
  } catch (err) {
    error.value = err instanceof Error ? err.message : "Gagal mengekspor katalog.";
  }
}

watch(() => auth.activeStoreId, loadProducts, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Produk &amp; Stok</h1>
        <p class="text-sm text-muted-foreground">
          Katalog terpusat, penyesuaian stok, riwayat pergerakan, dan gambar produk.
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button
          v-if="isAdmin"
          variant="outline"
          @click="
            importReport = null;
            importError = '';
            importOpen = true;
          "
        >
          <Upload class="h-4 w-4" />
          Impor
        </Button>
        <Button variant="outline" @click="exportCatalog">
          <Download class="h-4 w-4" />
          Ekspor
        </Button>
        <Button @click="openCreate">
          <Plus class="h-4 w-4" />
          Tambah Produk
        </Button>
      </div>
    </div>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex flex-wrap items-center gap-2 flex-1">
        <div class="max-w-sm w-full">
          <Input v-model="search" placeholder="Cari nama produk, kode, atau barcode..." />
        </div>
        <button
          type="button"
          :class="[
            'h-10 rounded-sm border px-3 text-xs font-medium transition-colors',
            lowStockOnly
              ? 'border-amber-500 bg-amber-500/15 text-amber-700'
              : 'border-border bg-card text-muted-foreground hover:text-foreground',
          ]"
          @click="lowStockOnly = !lowStockOnly"
        >
          Stok Menipis
        </button>
      </div>

      <!-- Category Tab Filter -->
      <div class="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="Filter kategori">
        <button
          v-for="cat in categories"
          :key="cat"
          type="button"
          role="tab"
          :aria-selected="selectedCategory === cat"
          :class="[
            'rounded-full px-3 py-1 text-xs font-medium transition-colors',
            selectedCategory === cat
              ? 'bg-primary text-primary-foreground'
              : 'bg-muted text-muted-foreground hover:text-foreground',
          ]"
          @click="selectedCategory = cat"
        >
          {{ cat }}
        </button>
      </div>
    </div>

    <div
      v-if="error"
      role="alert"
      class="rounded-sm border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
    >
      {{ error }}
    </div>

    <div class="overflow-x-auto rounded-lg border border-border bg-card shadow-2xs">
      <table class="w-full min-w-200 text-left text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground"
        >
          <tr>
            <th class="px-5 py-3">Produk</th>
            <th class="px-5 py-3">Kode / Barcode</th>
            <th class="px-5 py-3 text-right">Harga Jual</th>
            <th v-if="canEditHpp" class="px-5 py-3 text-right">HPP Modal</th>
            <th class="px-5 py-3 text-right">Stok</th>
            <th class="px-5 py-3 text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <template v-if="loading">
            <tr v-for="n in 3" :key="n">
              <td :colspan="canEditHpp ? 6 : 5" class="px-5 py-3.5">
                <div class="h-5 w-full animate-pulse rounded-sm bg-muted/60" />
              </td>
            </tr>
          </template>
          <tr v-else-if="filteredProducts.length === 0">
            <td :colspan="canEditHpp ? 6 : 5" class="p-0">
              <EmptyState
                v-if="search || selectedCategory !== 'Semua' || lowStockOnly"
                :icon="Search"
                title="Tidak ada produk yang cocok"
                description="Ubah kata kunci pencarian atau reset filter untuk melihat semua produk."
              >
                <Button
                  variant="outline"
                  size="sm"
                  @click="
                    search = '';
                    selectedCategory = 'Semua';
                    lowStockOnly = false;
                  "
                >
                  Reset Filter
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="Package"
                title="Belum ada produk di katalog"
                description="Tambahkan produk pertama agar kasir bisa mulai bertransaksi."
              >
                <Button size="sm" @click="openCreate">
                  <Plus class="size-3.5" />
                  Tambah Produk Pertama
                </Button>
              </EmptyState>
            </td>
          </tr>
          <tr v-for="p in filteredProducts" :key="p.id">
            <td class="px-5 py-3.5">
              <div class="flex items-center gap-3">
                <img
                  v-if="p.imageUrl"
                  :src="resolveMediaUrl(p.imageUrl)"
                  :alt="p.name"
                  class="h-9 w-9 rounded-sm border border-border object-cover shrink-0"
                />
                <div>
                  <p class="font-medium text-foreground">{{ p.name }}</p>
                  <p class="text-xs text-muted-foreground flex items-center gap-1.5">
                    <span v-if="p.categoryName">{{ p.categoryName }}</span>
                    <span v-if="p.unitName">· {{ p.unitName }}</span>
                    <StatusBadge
                      v-if="p.stock <= (p.minStock ?? 0)"
                      status="low_stock"
                      class="px-1.5 py-0 text-[10px]"
                    />
                  </p>
                </div>
              </div>
            </td>
            <td class="px-5 py-3.5 font-mono text-xs text-muted-foreground">
              {{ p.code || p.barcode || "—" }}
            </td>
            <td class="px-5 py-3.5 text-right font-mono tabular-nums text-foreground">
              {{ formatIDR(p.sellPrice) }}
            </td>
            <td
              v-if="canEditHpp"
              class="px-5 py-3.5 text-right font-mono tabular-nums text-muted-foreground"
            >
              {{ p.buyPrice !== undefined ? formatIDR(p.buyPrice) : "—" }}
            </td>
            <td class="px-5 py-3.5 text-right font-mono tabular-nums text-foreground">
              {{ formatNumber(p.stock) }}
            </td>
            <td class="px-5 py-3.5 text-right whitespace-nowrap space-x-0.5">
              <Button variant="ghost" size="sm" title="Sesuaikan Stok" @click="openAdjust(p)">
                <ArrowLeftRight class="h-3.5 w-3.5" />
              </Button>
              <Button variant="ghost" size="sm" title="Riwayat Stok" @click="openMovements(p)">
                <History class="h-3.5 w-3.5" />
              </Button>
              <label
                class="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground align-middle"
                title="Unggah Gambar"
              >
                <ImagePlus class="h-3.5 w-3.5" />
                <input
                  type="file"
                  accept="image/*"
                  class="hidden"
                  @change="uploadImage(p, $event)"
                />
              </label>
              <Button variant="ghost" size="sm" title="Edit" @click="openEdit(p)">
                <Pencil class="h-3.5 w-3.5" />
              </Button>
              <Button
                v-if="isAdmin"
                variant="ghost"
                size="sm"
                title="Hapus"
                class="text-destructive hover:text-destructive"
                @click="deleteTarget = p"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create / Edit Product Dialog -->
    <Dialog
      v-model:open="modalOpen"
      :title="editingId ? 'Edit Produk' : 'Tambah Produk Baru'"
      description="Stok dikelola terpisah lewat penyesuaian stok untuk menjaga integritas pembukuan."
    >
      <form class="space-y-4" @submit.prevent="saveProduct">
        <div
          v-if="formError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ formError }}
        </div>
        <div class="space-y-1.5">
          <label for="prod-name" class="text-xs font-medium">Nama Produk *</label>
          <Input id="prod-name" v-model="form.name" required placeholder="Es Kopi Susu" />
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label for="prod-code" class="text-xs font-medium">Kode / SKU</label>
            <Input id="prod-code" v-model="form.code" placeholder="KOP-001" class="font-mono" />
          </div>
          <div class="space-y-1.5">
            <label for="prod-barcode" class="text-xs font-medium">Barcode</label>
            <Input
              id="prod-barcode"
              v-model="form.barcode"
              placeholder="899123456001"
              class="font-mono"
            />
          </div>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label for="prod-cat" class="text-xs font-medium">Kategori</label>
            <Select id="prod-cat" v-model="form.categoryId" class="w-full">
              <option value="">Tanpa kategori</option>
              <option v-for="c in categoriesList" :key="c.id" :value="c.id">{{ c.name }}</option>
            </Select>
          </div>
          <div class="space-y-1.5">
            <label for="prod-unit" class="text-xs font-medium">Satuan</label>
            <Select id="prod-unit" v-model="form.unitId" class="w-full">
              <option value="">Tanpa satuan</option>
              <option v-for="u in unitsList" :key="u.id" :value="u.id">{{ u.name }}</option>
            </Select>
          </div>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label for="prod-price" class="text-xs font-medium">Harga Jual (Rp) *</label>
            <Input
              id="prod-price"
              v-model="form.sellPrice"
              type="number"
              min="0"
              required
              class="font-mono"
            />
          </div>
          <div v-if="canEditHpp" class="space-y-1.5">
            <label for="prod-cost" class="text-xs font-medium">HPP Modal (Rp)</label>
            <Input id="prod-cost" v-model="form.buyPrice" type="number" min="0" class="font-mono" />
          </div>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div v-if="!editingId" class="space-y-1.5">
            <label for="prod-stock" class="text-xs font-medium">Stok Awal</label>
            <Input
              id="prod-stock"
              v-model="form.openingStock"
              type="number"
              min="0"
              class="font-mono"
            />
          </div>
          <div class="space-y-1.5">
            <label for="prod-min-stock" class="text-xs font-medium">Batas Stok Menipis</label>
            <Input
              id="prod-min-stock"
              v-model="form.minStock"
              type="number"
              min="0"
              class="font-mono"
            />
          </div>
        </div>
        <div class="space-y-1.5">
          <label for="prod-desc" class="text-xs font-medium">Deskripsi</label>
          <Input
            id="prod-desc"
            v-model="form.description"
            placeholder="Catatan produk (opsional)"
          />
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" @click="modalOpen = false">Batal</Button>
          <Button type="submit" :disabled="saving">
            {{ saving ? "Menyimpan..." : editingId ? "Simpan Perubahan" : "Tambah Produk" }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Stock Adjust Dialog -->
    <Dialog
      v-model:open="adjustOpen"
      :title="`Sesuaikan Stok: ${adjustTarget?.name ?? ''}`"
      :description="`Stok saat ini: ${formatNumber(adjustTarget?.stock ?? 0)}`"
    >
      <form class="space-y-4" @submit.prevent="submitAdjust">
        <div
          v-if="adjustError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ adjustError }}
        </div>
        <div class="space-y-1.5">
          <label for="adj-type" class="text-xs font-medium">Jenis Penyesuaian</label>
          <Select id="adj-type" v-model="adjustType" class="w-full">
            <option value="adjustment">Selisih (+/- Adjustment)</option>
            <option value="opname">Stok Opname (Target Jumlah Akhir)</option>
          </Select>
        </div>
        <div class="space-y-1.5">
          <label for="adj-val" class="text-xs font-medium">
            {{ adjustType === "opname" ? "Jumlah Stok Akhir" : "Perubahan (+/-)" }}
          </label>
          <Input id="adj-val" v-model="adjustValue" type="number" required class="font-mono" />
        </div>
        <div class="space-y-1.5">
          <label for="adj-note" class="text-xs font-medium">Catatan / Alasan *</label>
          <Input
            id="adj-note"
            v-model="adjustNote"
            required
            placeholder="Contoh: Barang masuk supplier / stok rusak"
          />
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" @click="adjustOpen = false">Batal</Button>
          <Button type="submit" :disabled="adjustSaving">
            {{ adjustSaving ? "Menyimpan..." : "Simpan Penyesuaian" }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Movements History Dialog -->
    <Dialog
      v-model:open="movementsOpen"
      :title="`Riwayat Stok: ${movementsTarget?.name ?? ''}`"
      class="max-w-xl"
    >
      <div v-if="movementsLoading" class="py-6 text-center text-sm text-muted-foreground">
        Memuat riwayat...
      </div>
      <EmptyState
        v-else-if="movements.length === 0"
        compact
        :icon="History"
        title="Belum ada pergerakan stok"
        description="Riwayat penyesuaian stok dan penjualan produk akan muncul di sini."
      />
      <ul v-else class="divide-y divide-border text-xs">
        <li
          v-for="mv in movements"
          :key="mv.id"
          class="flex items-center justify-between gap-3 py-2.5"
        >
          <div>
            <p class="font-medium text-foreground uppercase">
              {{ mv.type }}
              <span class="font-normal normal-case text-muted-foreground"
                >— {{ mv.note || "—" }}</span
              >
            </p>
            <p class="text-[11px] text-muted-foreground">{{ formatDateTime(mv.createdAt) }}</p>
          </div>
          <div class="text-right font-mono shrink-0">
            <p
              :class="
                mv.qtyDelta >= 0
                  ? 'text-emerald-700 font-semibold'
                  : 'text-destructive font-semibold'
              "
            >
              {{ mv.qtyDelta >= 0 ? `+${mv.qtyDelta}` : mv.qtyDelta }}
            </p>
            <p class="text-[11px] text-muted-foreground">Sisa {{ mv.stockAfter }}</p>
          </div>
        </li>
      </ul>
    </Dialog>

    <!-- Import Dialog -->
    <Dialog v-model:open="importOpen" title="Impor Produk Massal">
      <div class="space-y-4 text-sm">
        <p class="text-xs text-muted-foreground">
          Unggah file CSV/XLSX sesuai format template untuk menambah atau memperbarui banyak produk
          sekaligus.
        </p>
        <Button variant="outline" size="sm" @click="downloadImportTemplate">
          <Download class="h-3.5 w-3.5" />
          Unduh Template CSV
        </Button>
        <input
          type="file"
          accept=".csv,.xlsx"
          class="block w-full text-xs"
          @change="onImportFileChange"
        />
        <div
          v-if="importError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
        >
          {{ importError }}
        </div>
        <div
          v-if="importReport"
          class="rounded-sm border border-border bg-muted/40 p-3 text-xs space-y-2"
        >
          <p class="font-semibold text-foreground">
            Hasil: {{ importReport.created }} dibuat · {{ importReport.updated }} diperbarui ·
            {{ importReport.failed }} gagal
          </p>
          <ul v-if="importReport.errors?.length" class="list-disc pl-4 text-destructive">
            <li v-for="e in importReport.errors" :key="e.row">
              Baris {{ e.row }} ({{ e.field || "umum" }}): {{ e.message }}
            </li>
          </ul>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="importOpen = false">Tutup</Button>
          <Button :disabled="importBusy" @click="submitImport">
            {{ importBusy ? "Mengimpor..." : "Mulai Impor" }}
          </Button>
        </div>
      </div>
    </Dialog>

    <!-- Delete Confirm -->
    <Dialog
      :open="Boolean(deleteTarget)"
      title="Hapus Produk"
      :description="`Yakin ingin menghapus '${deleteTarget?.name ?? ''}'?`"
      @update:open="if (!$event) deleteTarget = null;"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="deleteTarget = null">Batal</Button>
        <Button type="button" variant="destructive" :disabled="deleting" @click="confirmDelete">
          {{ deleting ? "Menghapus..." : "Hapus" }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
