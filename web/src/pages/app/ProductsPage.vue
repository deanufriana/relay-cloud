<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { Download, Pencil, Plus } from "lucide-vue-next";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import Dialog from "@/components/ui/Dialog.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError, isMockMode } from "@/lib/api";
import { brand } from "@/config/brand";
import { formatIDR, formatNumber } from "@/lib/utils";
import type { Envelope, ProductDTO } from "@/lib/types";

const auth = useAuthStore();
const toast = useToastStore();
const products = ref<ProductDTO[]>([]);
const search = ref("");
const selectedCategory = ref("Semua");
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
  categoryName: "",
  sellPrice: "0",
  buyPrice: "",
  openingStock: "0",
});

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
    const matchCategory =
      selectedCategory.value === "Semua" || p.categoryName === selectedCategory.value;
    const matchSearch =
      !q ||
      p.name.toLowerCase().includes(q) ||
      (p.code ?? "").toLowerCase().includes(q) ||
      (p.barcode ?? "").toLowerCase().includes(q);
    return matchCategory && matchSearch;
  });
});

const canEditHpp = computed(() => auth.activeRole === "owner" || auth.activeRole === "admin");

function openCreate() {
  editingId.value = null;
  form.name = "";
  form.code = "";
  form.barcode = "";
  form.categoryName = "";
  form.sellPrice = "0";
  form.buyPrice = "";
  form.openingStock = "0";
  formError.value = "";
  modalOpen.value = true;
}

function openEdit(product: ProductDTO) {
  editingId.value = product.id;
  form.name = product.name;
  form.code = product.code ?? "";
  form.barcode = product.barcode ?? "";
  form.categoryName = product.categoryName ?? "";
  form.sellPrice = String(product.sellPrice);
  form.buyPrice = product.buyPrice !== undefined ? String(product.buyPrice) : "";
  form.openingStock = String(product.stock);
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
    categoryName: form.categoryName.trim() || undefined,
    sellPrice: Number(form.sellPrice || 0),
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

async function loadProducts() {
  loading.value = true;
  error.value = "";
  try {
    const res = await auth.api<Envelope<ProductDTO>>("/products?perPage=100");
    products.value = res.data ?? [];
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

  const storeId = auth.activeStore?.id ?? auth.manageableStores[0]?.id;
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
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Produk &amp; Harga</h1>
        <p class="text-sm text-muted-foreground">
          Katalog terpusat yang tersinkron ke seluruh terminal online cabang ini.
        </p>
      </div>
      <div class="flex items-center gap-2">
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
      <div class="max-w-sm w-full">
        <Input v-model="search" placeholder="Cari nama produk, kode, atau barcode..." />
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
      <table class="w-full min-w-180 text-left text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground"
        >
          <tr>
            <th class="px-5 py-3">Produk</th>
            <th class="px-5 py-3">Kode / Barcode</th>
            <th class="px-5 py-3 text-right">Harga Jual</th>
            <th class="px-5 py-3 text-right">HPP Modal</th>
            <th class="px-5 py-3 text-right">Stok</th>
            <th class="px-5 py-3 text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <template v-if="loading">
            <tr v-for="n in 3" :key="n">
              <td colspan="6" class="px-5 py-3.5">
                <div class="h-5 w-full animate-pulse rounded-sm bg-muted/60" />
              </td>
            </tr>
          </template>
          <tr v-else-if="filteredProducts.length === 0">
            <td colspan="6" class="px-5 py-10 text-center space-y-3">
              <p class="text-sm text-muted-foreground">
                {{
                  search || selectedCategory !== "Semua"
                    ? "Tidak ada produk yang cocok dengan filter."
                    : "Belum ada produk ditemukan."
                }}
              </p>
              <Button
                v-if="search || selectedCategory !== 'Semua'"
                variant="outline"
                size="sm"
                @click="
                  search = '';
                  selectedCategory = 'Semua';
                "
              >
                Reset Filter
              </Button>
              <Button v-else size="sm" @click="openCreate">
                <Plus class="h-3.5 w-3.5" />
                Tambah Produk Pertama
              </Button>
            </td>
          </tr>
          <tr v-for="p in filteredProducts" :key="p.id">
            <td class="px-5 py-3.5">
              <p class="font-medium text-foreground">{{ p.name }}</p>
              <p v-if="p.categoryName" class="text-xs text-muted-foreground">
                {{ p.categoryName }}
              </p>
            </td>
            <td class="px-5 py-3.5 font-mono text-xs text-muted-foreground">
              {{ p.code || p.barcode || "—" }}
            </td>
            <td class="px-5 py-3.5 text-right font-mono tabular-nums text-foreground">
              {{ formatIDR(p.sellPrice) }}
            </td>
            <td class="px-5 py-3.5 text-right font-mono tabular-nums text-muted-foreground">
              {{ p.buyPrice !== undefined ? formatIDR(p.buyPrice) : "—" }}
            </td>
            <td class="px-5 py-3.5 text-right font-mono tabular-nums text-foreground">
              {{ formatNumber(p.stock) }}
            </td>
            <td class="px-5 py-3.5 text-right">
              <Button variant="ghost" size="sm" @click="openEdit(p)">
                <Pencil class="h-3.5 w-3.5" />
                Edit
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
        <div class="space-y-1.5">
          <label for="prod-category" class="text-xs font-medium">Kategori</label>
          <Input id="prod-category" v-model="form.categoryName" placeholder="Kopi" />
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
        <div v-if="!editingId" class="space-y-1.5 max-w-xs">
          <label for="prod-stock" class="text-xs font-medium">Stok Awal</label>
          <Input
            id="prod-stock"
            v-model="form.openingStock"
            type="number"
            min="0"
            class="font-mono"
          />
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="modalOpen = false">Batal</Button>
          <Button type="submit" :disabled="saving">
            {{ saving ? "Menyimpan..." : editingId ? "Simpan Perubahan" : "Tambah Produk" }}
          </Button>
        </div>
      </form>
    </Dialog>
  </div>
</template>
