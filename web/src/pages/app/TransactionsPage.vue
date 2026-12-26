<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { Download, Eye, Printer, ReceiptText, Search } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { formatDateTime, formatIDR } from "@/lib/utils";
import type { Envelope, TransactionDTO } from "@/lib/types";

const auth = useAuthStore();
const toast = useToastStore();

const transactions = ref<TransactionDTO[]>([]);
const loading = ref(false);
const error = ref("");
const search = ref("");
const statusFilter = ref("");

const isAdmin = computed(() => auth.hasMinRole("admin"));

// Detail modal
const detailOpen = ref(false);
const selectedTxn = ref<TransactionDTO | null>(null);
const receiptHtml = ref("");
const actionLoading = ref(false);

// Void / Refund
const voidOpen = ref(false);
const voidReason = ref("");
const refundOpen = ref(false);
const refundReason = ref("");
const refundQtyMap = reactive<Record<string, number>>({});

async function loadTransactions() {
  loading.value = true;
  error.value = "";
  const qs = new URLSearchParams();
  if (search.value.trim()) qs.set("search", search.value.trim());
  if (statusFilter.value) qs.set("status", statusFilter.value);
  try {
    const res = await auth.api<Envelope<TransactionDTO>>(`/transactions?${qs.toString()}`);
    transactions.value = res.data ?? [];
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "Gagal memuat daftar transaksi.";
  } finally {
    loading.value = false;
  }
}

async function openDetail(row: TransactionDTO) {
  detailOpen.value = true;
  selectedTxn.value = row;
  receiptHtml.value = "";
  try {
    const [detail, html] = await Promise.all([
      auth.api<TransactionDTO>(`/transactions/${row.id}`),
      auth.api<string>(`/transactions/${row.id}/receipt?format=html`).catch(() => ""),
    ]);
    selectedTxn.value = detail;
    receiptHtml.value = html;
  } catch {
    // keep summary row
  }
}

function printReceipt() {
  if (!receiptHtml.value || typeof window === "undefined") return;
  const win = window.open("", "_blank", "width=380,height=640");
  if (!win) {
    toast.error("Izinkan pop-up browser untuk mencetak struk.");
    return;
  }
  win.document.write(receiptHtml.value);
  win.document.close();
  win.focus();
  win.print();
}

function openRefund() {
  if (!selectedTxn.value) return;
  refundReason.value = "";
  for (const key of Object.keys(refundQtyMap)) delete refundQtyMap[key];
  for (const item of selectedTxn.value.items ?? []) {
    refundQtyMap[item.id] = 0;
  }
  refundOpen.value = true;
}

async function submitVoid() {
  if (!selectedTxn.value) return;
  actionLoading.value = true;
  try {
    const updated = await auth.api<TransactionDTO>(`/transactions/${selectedTxn.value.id}/void`, {
      method: "POST",
      body: { reason: voidReason.value.trim() || "Void transaksi" },
    });
    selectedTxn.value = updated;
    voidOpen.value = false;
    voidReason.value = "";
    toast.success(`Transaksi ${updated.invoiceNo} berhasil di-void.`);
    await loadTransactions();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal void transaksi.");
  } finally {
    actionLoading.value = false;
  }
}

async function submitRefund() {
  if (!selectedTxn.value) return;
  if (!refundReason.value.trim()) {
    toast.error("Alasan refund wajib diisi.");
    return;
  }
  const items = Object.entries(refundQtyMap)
    .filter(([, qty]) => qty > 0)
    .map(([itemId, qty]) => ({ itemId, qty }));
  actionLoading.value = true;
  try {
    const updated = await auth.api<TransactionDTO>(`/transactions/${selectedTxn.value.id}/refund`, {
      method: "POST",
      body: {
        reason: refundReason.value.trim(),
        ...(items.length > 0 ? { items } : {}),
      },
    });
    selectedTxn.value = updated;
    refundOpen.value = false;
    toast.success(`Refund untuk ${updated.invoiceNo} berhasil diproses.`);
    await loadTransactions();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal memproses refund.");
  } finally {
    actionLoading.value = false;
  }
}

async function exportCsv() {
  try {
    const csv = await auth.api<string>("/transactions/export");
    if (typeof window === "undefined") return;
    const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `transaksi-${new Date().toISOString().slice(0, 10)}.csv`;
    a.click();
    URL.revokeObjectURL(url);
    toast.success("Data transaksi berhasil diekspor.");
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal mengekspor transaksi.");
  }
}

watch(() => [auth.activeStoreId, statusFilter.value], loadTransactions, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Riwayat Transaksi</h1>
        <p class="text-sm text-muted-foreground">
          Lihat detail penjualan, cetak ulang struk, atau kelola void dan refund.
        </p>
      </div>
      <Button v-if="isAdmin" variant="outline" class="gap-1.5" @click="exportCsv">
        <Download class="h-4 w-4" />
        Export CSV
      </Button>
    </div>

    <!-- Filters -->
    <div class="flex flex-col sm:flex-row gap-3">
      <div class="relative flex-1 max-w-md">
        <Search
          class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          v-model="search"
          placeholder="Cari nomor invoice atau kasir..."
          class="pl-9"
          @keydown.enter.prevent="loadTransactions"
        />
      </div>
      <Select v-model="statusFilter" aria-label="Filter status">
        <option value="">Semua Status</option>
        <option value="completed">Selesai</option>
        <option value="partially_refunded">Refund Sebagian</option>
        <option value="refunded">Refund</option>
        <option value="voided">Void</option>
      </Select>
      <Button variant="outline" @click="loadTransactions">Cari</Button>
    </div>

    <div
      v-if="error"
      role="alert"
      class="rounded-sm border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
    >
      {{ error }}
    </div>

    <div class="rounded-lg border border-border bg-card overflow-x-auto">
      <table class="w-full text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-left text-xs uppercase text-muted-foreground"
        >
          <tr>
            <th class="px-4 py-3 font-medium">Invoice</th>
            <th class="px-4 py-3 font-medium">Waktu</th>
            <th class="px-4 py-3 font-medium">Kasir</th>
            <th class="px-4 py-3 font-medium">Metode</th>
            <th class="px-4 py-3 font-medium text-right">Total</th>
            <th class="px-4 py-3 font-medium">Status</th>
            <th class="px-4 py-3 font-medium text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-if="loading">
            <td colspan="7" class="px-4 py-8 text-center text-muted-foreground">
              Memuat transaksi...
            </td>
          </tr>
          <tr v-else-if="transactions.length === 0">
            <td colspan="7" class="p-0">
              <EmptyState
                v-if="search.trim() || statusFilter"
                :icon="Search"
                title="Tidak ada transaksi yang cocok"
                description="Ubah kata kunci pencarian atau reset filter status untuk melihat transaksi lain."
              >
                <Button
                  variant="outline"
                  size="sm"
                  @click="
                    search = '';
                    statusFilter = '';
                    loadTransactions();
                  "
                >
                  Reset Filter
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="ReceiptText"
                title="Belum ada transaksi"
                description="Transaksi dari kasir desktop akan muncul di sini setelah tersinkronisasi."
              />
            </td>
          </tr>
          <tr v-for="t in transactions" :key="t.id" class="hover:bg-muted/30">
            <td class="px-4 py-3 font-mono font-medium text-foreground">{{ t.invoiceNo }}</td>
            <td class="px-4 py-3 text-muted-foreground whitespace-nowrap">
              {{ formatDateTime(t.createdAt) }}
            </td>
            <td class="px-4 py-3 text-foreground">{{ t.cashierName }}</td>
            <td class="px-4 py-3 uppercase text-xs font-mono text-muted-foreground">
              {{ t.paymentMethod }}
            </td>
            <td class="px-4 py-3 text-right font-mono font-semibold text-foreground">
              {{ formatIDR(t.total) }}
            </td>
            <td class="px-4 py-3">
              <StatusBadge :status="t.status" />
            </td>
            <td class="px-4 py-3 text-right">
              <Button variant="ghost" size="sm" class="gap-1" @click="openDetail(t)">
                <Eye class="h-3.5 w-3.5" />
                Detail
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Detail Modal -->
    <Dialog
      :open="detailOpen"
      :title="selectedTxn ? `Transaksi ${selectedTxn.invoiceNo}` : 'Detail Transaksi'"
      class="max-w-2xl"
      @update:open="detailOpen = $event"
    >
      <div v-if="selectedTxn" class="space-y-4 text-sm">
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-sm bg-muted/40 p-3">
          <div>
            <p class="text-xs text-muted-foreground">Kasir · Metode</p>
            <p class="font-medium text-foreground">
              {{ selectedTxn.cashierName }} ·
              <span class="uppercase">{{ selectedTxn.paymentMethod }}</span>
            </p>
          </div>
          <StatusBadge :status="selectedTxn.status" />
        </div>

        <table class="w-full text-xs border border-border rounded-sm overflow-hidden">
          <thead class="bg-muted/40 text-left text-muted-foreground">
            <tr>
              <th class="px-3 py-2">Item</th>
              <th class="px-3 py-2 text-right">Qty</th>
              <th class="px-3 py-2 text-right">Harga</th>
              <th class="px-3 py-2 text-right">Subtotal</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="item in selectedTxn.items ?? []" :key="item.id">
              <td class="px-3 py-2">
                {{ item.productName }}
                <span v-if="item.refundedQty > 0" class="ml-1 text-amber-600">
                  (refund {{ item.refundedQty }})
                </span>
              </td>
              <td class="px-3 py-2 text-right font-mono">{{ item.qty }}</td>
              <td class="px-3 py-2 text-right font-mono">{{ formatIDR(item.price) }}</td>
              <td class="px-3 py-2 text-right font-mono">{{ formatIDR(item.lineTotal) }}</td>
            </tr>
          </tbody>
        </table>

        <div class="space-y-1 text-xs ml-auto max-w-xs">
          <div class="flex justify-between text-muted-foreground">
            <span>Subtotal</span>
            <span class="font-mono">{{ formatIDR(selectedTxn.subtotal) }}</span>
          </div>
          <div v-if="selectedTxn.discountAmount > 0" class="flex justify-between text-emerald-700">
            <span>Diskon</span>
            <span class="font-mono">-{{ formatIDR(selectedTxn.discountAmount) }}</span>
          </div>
          <div v-if="selectedTxn.taxAmount > 0" class="flex justify-between text-muted-foreground">
            <span>Pajak</span>
            <span class="font-mono">{{ formatIDR(selectedTxn.taxAmount) }}</span>
          </div>
          <div
            v-if="selectedTxn.roundingDiscount > 0"
            class="flex justify-between text-emerald-700"
          >
            <span>Pembulatan</span>
            <span class="font-mono">-{{ formatIDR(selectedTxn.roundingDiscount) }}</span>
          </div>
          <div
            class="flex justify-between text-sm font-bold text-foreground border-t border-border pt-1.5"
          >
            <span>Total</span>
            <span class="font-mono">{{ formatIDR(selectedTxn.total) }}</span>
          </div>
        </div>

        <div
          v-if="selectedTxn.adjustments?.length"
          class="rounded-sm border border-border p-3 space-y-1.5"
        >
          <p class="text-xs font-semibold uppercase text-muted-foreground">Riwayat Penyesuaian</p>
          <div
            v-for="adj in selectedTxn.adjustments"
            :key="adj.id"
            class="flex items-center justify-between text-xs"
          >
            <span>
              <strong class="uppercase">{{ adj.type }}</strong> — {{ adj.reason || "—" }}
              <span class="text-muted-foreground">({{ adj.actor || adj.atBusinessDate }})</span>
            </span>
            <span class="font-mono text-destructive">{{ formatIDR(adj.amount) }}</span>
          </div>
        </div>

        <div class="flex flex-wrap justify-end gap-2 border-t border-border pt-3">
          <Button v-if="receiptHtml" variant="outline" class="gap-1.5" @click="printReceipt">
            <Printer class="h-4 w-4" /> Cetak Struk
          </Button>
          <template
            v-if="
              isAdmin &&
              (selectedTxn.status === 'completed' || selectedTxn.status === 'partially_refunded')
            "
          >
            <Button variant="outline" @click="openRefund">Refund</Button>
            <Button
              v-if="selectedTxn.status === 'completed'"
              variant="destructive"
              @click="voidOpen = true"
            >
              Void
            </Button>
          </template>
        </div>
      </div>
    </Dialog>

    <!-- Void Dialog -->
    <Dialog :open="voidOpen" title="Void Transaksi" @update:open="voidOpen = $event">
      <form class="space-y-4" @submit.prevent="submitVoid">
        <p class="text-sm text-muted-foreground">
          Void akan membatalkan transaksi ini dan mengembalikan stok produk ke inventaris.
        </p>
        <div class="space-y-1.5">
          <label for="void-reason" class="text-xs font-medium text-foreground">Alasan Void</label>
          <Input
            id="void-reason"
            v-model="voidReason"
            required
            placeholder="Contoh: Salah input pesanan"
          />
        </div>
        <div class="flex justify-end gap-2">
          <Button type="button" variant="outline" @click="voidOpen = false">Batal</Button>
          <Button type="submit" variant="destructive" :disabled="actionLoading">
            {{ actionLoading ? "Memproses..." : "Konfirmasi Void" }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Refund Dialog -->
    <Dialog :open="refundOpen" title="Refund Transaksi" @update:open="refundOpen = $event">
      <form class="space-y-4" @submit.prevent="submitRefund">
        <p class="text-xs text-muted-foreground">
          Biarkan semua qty 0 untuk <strong>refund penuh</strong>, atau isi jumlah item tertentu
          untuk refund sebagian.
        </p>
        <ul
          v-if="selectedTxn?.items?.length"
          class="divide-y divide-border rounded-sm border border-border"
        >
          <li
            v-for="item in selectedTxn.items"
            :key="item.id"
            class="flex items-center justify-between gap-3 px-3 py-2 text-xs"
          >
            <div>
              <p class="font-medium text-foreground">{{ item.productName }}</p>
              <p class="text-muted-foreground">
                Sisa bisa refund: {{ item.qty - item.refundedQty }}
              </p>
            </div>
            <Input
              v-model.number="refundQtyMap[item.id]"
              type="number"
              min="0"
              :max="item.qty - item.refundedQty"
              class="h-8 w-20 text-right font-mono"
            />
          </li>
        </ul>
        <div class="space-y-1.5">
          <label for="refund-reason" class="text-xs font-medium text-foreground"
            >Alasan Refund</label
          >
          <Input
            id="refund-reason"
            v-model="refundReason"
            required
            placeholder="Contoh: Produk rusak"
          />
        </div>
        <div class="flex justify-end gap-2">
          <Button type="button" variant="outline" @click="refundOpen = false">Batal</Button>
          <Button type="submit" :disabled="actionLoading">
            {{ actionLoading ? "Memproses..." : "Proses Refund" }}
          </Button>
        </div>
      </form>
    </Dialog>
  </div>
</template>
