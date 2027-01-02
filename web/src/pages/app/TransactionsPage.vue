<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Download, Eye, Loader2, Printer, ReceiptText, Search } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import { Card } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import { Skeleton } from "@/components/ui/skeleton";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAuthStore } from "@/stores/auth";
import { useSwrCacheStore } from "@/stores/swrCache";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { formatDateTime, formatIDR } from "@/lib/utils";
import type { Envelope, TransactionDTO } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const cache = useSwrCacheStore();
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
  const qs = new URLSearchParams();
  if (search.value.trim()) qs.set("search", search.value.trim());
  if (statusFilter.value) qs.set("status", statusFilter.value);
  const cacheKey = `transactions:${auth.activeStoreId ?? "none"}:${qs.toString()}`;
  cache.apply<TransactionDTO[]>(cacheKey, loading, (snap) => {
    transactions.value = snap;
  });
  error.value = "";
  try {
    const res = await auth.api<Envelope<TransactionDTO>>(`/transactions?${qs.toString()}`);
    transactions.value = res.data ?? [];
    cache.set(cacheKey, transactions.value);
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.transactions.loadError");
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
      auth.api<string>(`/transactions/${row.id}/receipt?format=html`).catch((err) => {
        toast.error(err instanceof ApiError ? err.message : t("owner.transactions.loadError"));
        return "";
      }),
    ]);
    selectedTxn.value = detail;
    receiptHtml.value = html;
  } catch {
    // keep summary row
  }
}

function printReceipt() {
  if (!receiptHtml.value || typeof window === "undefined") return;
  const win = window.open("", "_blank", "width=900,height=700");
  if (!win) {
    toast.error(t("owner.transactions.popupBlockedError"));
    return;
  }
  win.document.write(receiptHtml.value);
  win.document.close();
  win.focus();
  setTimeout(() => win.print(), 150);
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
      body: { reason: voidReason.value.trim() || t("owner.transactions.void.defaultReason") },
    });
    selectedTxn.value = updated;
    voidOpen.value = false;
    voidReason.value = "";
    toast.success(t("owner.transactions.void.success", { invoice: updated.invoiceNo }));
    await loadTransactions();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.transactions.void.error"));
  } finally {
    actionLoading.value = false;
  }
}

async function submitRefund() {
  if (!selectedTxn.value) return;
  if (!refundReason.value.trim()) {
    toast.error(t("owner.transactions.refund.reasonRequired"));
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
    toast.success(t("owner.transactions.refund.success", { invoice: updated.invoiceNo }));
    await loadTransactions();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.transactions.refund.error"));
  } finally {
    actionLoading.value = false;
  }
}

const exporting = ref(false);

async function exportExcel() {
  if (exporting.value) return;
  exporting.value = true;
  try {
    const blob = await auth.api<Blob>("/transactions/export", { responseType: "blob" });
    if (typeof window === "undefined") return;
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `transaksi-${new Date().toISOString().slice(0, 10)}.xlsx`;
    a.click();
    URL.revokeObjectURL(url);
    toast.success(t("owner.transactions.exportSuccess"));
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.transactions.exportError"));
  } finally {
    exporting.value = false;
  }
}

let searchTimer: ReturnType<typeof setTimeout> | null = null;
watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    void loadTransactions();
  }, 300);
});

watch(() => [auth.activeStoreId, statusFilter.value], loadTransactions, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <PageHeader :title="t('owner.transactions.title')" :subtitle="t('owner.transactions.subtitle')">
      <template #actions>
        <Button
          v-if="isAdmin"
          variant="outline"
          class="gap-1.5"
          :disabled="exporting"
          @click="exportExcel"
        >
          <Loader2 v-if="exporting" class="h-4 w-4 animate-spin" />
          <Download v-else class="h-4 w-4" />
          {{ t("owner.transactions.exportExcel") }}
        </Button>
      </template>
    </PageHeader>

    <!-- Filters -->
    <div class="flex flex-col sm:flex-row gap-3">
      <div class="flex-1 max-w-md">
        <Input
          v-model="search"
          :placeholder="t('owner.transactions.searchPlaceholder')"
          @keydown.enter.prevent="loadTransactions"
        >
          <template #prefix>
            <Search class="size-4" />
          </template>
        </Input>
      </div>
      <Select v-model="statusFilter" :aria-label="t('owner.transactions.statusFilterAria')">
        <option value="">{{ t("owner.transactions.statusAll") }}</option>
        <option value="completed">{{ t("owner.transactions.statusCompleted") }}</option>
        <option value="partially_refunded">
          {{ t("owner.transactions.statusPartiallyRefunded") }}
        </option>
        <option value="refunded">{{ t("owner.transactions.statusRefunded") }}</option>
        <option value="voided">{{ t("owner.transactions.statusVoided") }}</option>
      </Select>
    </div>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <Card class="overflow-x-auto">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{{ t("owner.transactions.table.invoice") }}</TableHead>
            <TableHead>{{ t("owner.transactions.table.time") }}</TableHead>
            <TableHead>{{ t("owner.transactions.table.cashier") }}</TableHead>
            <TableHead>{{ t("owner.transactions.table.method") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.transactions.table.total") }}</TableHead>
            <TableHead>{{ t("owner.transactions.table.status") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.transactions.table.actions") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="loading">
            <TableRow v-for="n in 4" :key="n">
              <TableCell colspan="7">
                <Skeleton class="h-5 w-full" />
              </TableCell>
            </TableRow>
          </template>
          <TableRow v-else-if="transactions.length === 0">
            <TableCell colspan="7" class="p-0">
              <EmptyState
                v-if="search.trim() || statusFilter"
                :icon="Search"
                :title="t('owner.transactions.emptyFilteredTitle')"
                :description="t('owner.transactions.emptyFilteredDescription')"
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
                  {{ t("owner.transactions.resetFilter") }}
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="ReceiptText"
                :title="t('owner.transactions.emptyTitle')"
                :description="t('owner.transactions.emptyDescription')"
              />
            </TableCell>
          </TableRow>
          <TableRow v-for="txn in transactions" :key="txn.id">
            <TableCell class="font-mono font-medium text-foreground">{{ txn.invoiceNo }}</TableCell>
            <TableCell class="text-muted-foreground whitespace-nowrap">
              {{ formatDateTime(txn.createdAt) }}
            </TableCell>
            <TableCell class="text-foreground">{{ txn.cashierName }}</TableCell>
            <TableCell class="uppercase text-xs font-mono text-muted-foreground">
              {{ txn.paymentMethod }}
            </TableCell>
            <TableCell class="text-right font-mono font-semibold text-foreground">
              {{ formatIDR(txn.total) }}
            </TableCell>
            <TableCell>
              <StatusBadge :status="txn.status" />
            </TableCell>
            <TableCell class="text-right">
              <Button variant="ghost" size="sm" class="gap-1" @click="openDetail(txn)">
                <Eye class="h-3.5 w-3.5" />
                {{ t("owner.transactions.table.detail") }}
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>

    <!-- Detail Modal -->
    <Dialog
      :open="detailOpen"
      :title="
        selectedTxn
          ? t('owner.transactions.detail.titleWithInvoice', { invoice: selectedTxn.invoiceNo })
          : t('owner.transactions.detail.titleFallback')
      "
      class="max-w-2xl"
      @update:open="detailOpen = $event"
    >
      <div v-if="selectedTxn" class="space-y-4 text-sm">
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-sm bg-muted/40 p-3">
          <div>
            <p class="text-xs text-muted-foreground">
              {{ t("owner.transactions.detail.cashierMethod") }}
            </p>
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
              <th class="px-3 py-2">{{ t("owner.transactions.detail.item") }}</th>
              <th class="px-3 py-2 text-right">{{ t("owner.transactions.detail.qty") }}</th>
              <th class="px-3 py-2 text-right">{{ t("owner.transactions.detail.price") }}</th>
              <th class="px-3 py-2 text-right">{{ t("owner.transactions.detail.subtotal") }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="item in selectedTxn.items ?? []" :key="item.id">
              <td class="px-3 py-2">
                {{ item.productName }}
                <span v-if="item.refundedQty > 0" class="ml-1 text-amber-600">
                  {{ t("owner.transactions.detail.refundCount", { qty: item.refundedQty }) }}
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
            <span>{{ t("owner.transactions.detail.subtotal") }}</span>
            <span class="font-mono">{{ formatIDR(selectedTxn.subtotal) }}</span>
          </div>
          <div v-if="selectedTxn.discountAmount > 0" class="flex justify-between text-emerald-700">
            <span>{{ t("owner.transactions.detail.discount") }}</span>
            <span class="font-mono">-{{ formatIDR(selectedTxn.discountAmount) }}</span>
          </div>
          <div v-if="selectedTxn.taxAmount > 0" class="flex justify-between text-muted-foreground">
            <span>{{ t("owner.transactions.detail.tax") }}</span>
            <span class="font-mono">{{ formatIDR(selectedTxn.taxAmount) }}</span>
          </div>
          <div
            v-if="selectedTxn.roundingDiscount > 0"
            class="flex justify-between text-emerald-700"
          >
            <span>{{ t("owner.transactions.detail.rounding") }}</span>
            <span class="font-mono">-{{ formatIDR(selectedTxn.roundingDiscount) }}</span>
          </div>
          <div
            class="flex justify-between text-sm font-bold text-foreground border-t border-dashed border-border pt-1.5"
          >
            <span>{{ t("owner.transactions.detail.total") }}</span>
            <span class="font-mono">{{ formatIDR(selectedTxn.total) }}</span>
          </div>
        </div>

        <div
          v-if="selectedTxn.adjustments?.length"
          class="rounded-sm border border-border p-3 space-y-1.5"
        >
          <p class="text-xs font-semibold uppercase text-muted-foreground">
            {{ t("owner.transactions.detail.adjustmentsTitle") }}
          </p>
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
            <Printer class="h-4 w-4" /> {{ t("owner.transactions.detail.printReceipt") }}
          </Button>
          <template
            v-if="
              isAdmin &&
              (selectedTxn.status === 'completed' || selectedTxn.status === 'partially_refunded')
            "
          >
            <Button variant="outline" @click="openRefund">
              {{ t("owner.transactions.detail.refund") }}
            </Button>
            <Button
              v-if="selectedTxn.status === 'completed'"
              variant="destructive"
              @click="voidOpen = true"
            >
              {{ t("owner.transactions.detail.void") }}
            </Button>
          </template>
        </div>
      </div>
    </Dialog>

    <!-- Void Dialog -->
    <Dialog
      :open="voidOpen"
      :title="t('owner.transactions.void.title')"
      @update:open="voidOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="submitVoid">
        <p class="text-sm text-muted-foreground">
          {{ t("owner.transactions.void.description") }}
        </p>
        <Field v-slot="{ id }" :label="t('owner.transactions.void.reasonLabel')">
          <Input
            :id="id"
            v-model="voidReason"
            required
            :placeholder="t('owner.transactions.void.reasonPlaceholder')"
          />
        </Field>
        <div class="flex justify-end gap-2">
          <Button type="button" variant="outline" @click="voidOpen = false">
            {{ t("owner.transactions.void.cancel") }}
          </Button>
          <Button type="submit" variant="destructive" :disabled="actionLoading">
            {{
              actionLoading
                ? t("owner.transactions.void.processing")
                : t("owner.transactions.void.confirm")
            }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Refund Dialog -->
    <Dialog
      :open="refundOpen"
      :title="t('owner.transactions.refund.title')"
      @update:open="refundOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="submitRefund">
        <p class="text-xs text-muted-foreground">
          {{ t("owner.transactions.refund.descriptionPrefix") }}
          <strong>{{ t("owner.transactions.refund.descriptionBold") }}</strong
          >{{ t("owner.transactions.refund.descriptionSuffix") }}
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
                {{
                  t("owner.transactions.refund.remainingRefundable", {
                    qty: item.qty - item.refundedQty,
                  })
                }}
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
        <Field v-slot="{ id }" :label="t('owner.transactions.refund.reasonLabel')">
          <Input
            :id="id"
            v-model="refundReason"
            required
            :placeholder="t('owner.transactions.refund.reasonPlaceholder')"
          />
        </Field>
        <div class="flex justify-end gap-2">
          <Button type="button" variant="outline" @click="refundOpen = false">
            {{ t("owner.transactions.refund.cancel") }}
          </Button>
          <Button type="submit" :disabled="actionLoading">
            {{
              actionLoading
                ? t("owner.transactions.refund.processing")
                : t("owner.transactions.refund.submit")
            }}
          </Button>
        </div>
      </form>
    </Dialog>
  </div>
</template>
