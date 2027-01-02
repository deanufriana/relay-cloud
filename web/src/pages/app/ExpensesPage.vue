<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Loader2, Pencil, Plus, Receipt, Search, Trash2 } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import { Card } from "@/components/ui/card";
import Dialog from "@/components/ui/Dialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import Select from "@/components/ui/Select.vue";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ApiError } from "@/lib/api";
import { formatIDR } from "@/lib/utils";
import type { Envelope, ExpenseCategoryDTO, ExpenseDTO, ExpensePaidFrom } from "@/lib/types";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const { t } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();

const loading = ref(true);
const error = ref("");
const items = ref<ExpenseDTO[]>([]);
const categories = ref<ExpenseCategoryDTO[]>([]);
const page = ref(1);
const totalPages = ref(1);
const total = ref(0);

const search = ref("");
const categoryFilter = ref("");
const fromDate = ref("");
const toDate = ref("");

const formOpen = ref(false);
const editing = ref<ExpenseDTO | null>(null);
const saving = ref(false);
const formError = ref("");

const formCategoryId = ref("");
const formDescription = ref("");
const formAmount = ref<string | number>("");
const formSpentOn = ref(todayISO());
const formPaidFrom = ref<ExpensePaidFrom>("cash");

const deleteTarget = ref<ExpenseDTO | null>(null);
const deleting = ref(false);

const paidFromOptions: ExpensePaidFrom[] = ["cash", "qris", "transfer", "external"];

function todayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, "0");
  const d = String(now.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

const pageTotal = computed(() => items.value.reduce((acc, item) => acc + item.amount, 0));

const hasActiveFilter = computed(() =>
  Boolean(search.value.trim() || categoryFilter.value || fromDate.value || toDate.value),
);

function paidFromLabel(v: ExpensePaidFrom): string {
  return t(`owner.expenses.paidFrom.${v}`);
}

async function loadCategories() {
  if (!auth.activeStoreId) return;
  try {
    const res = await auth.api<ExpenseCategoryDTO[] | { data: ExpenseCategoryDTO[] }>(
      "/expense-categories",
    );
    categories.value = Array.isArray(res) ? res : (res.data ?? []);
  } catch {
    categories.value = [];
  }
}

async function loadExpenses() {
  if (!auth.activeStoreId) return;
  loading.value = true;
  error.value = "";
  try {
    const params = new URLSearchParams();
    params.set("page", String(page.value));
    params.set("perPage", "20");
    if (search.value.trim()) params.set("search", search.value.trim());
    if (categoryFilter.value) params.set("categoryId", categoryFilter.value);
    if (fromDate.value) params.set("from", fromDate.value);
    if (toDate.value) params.set("to", toDate.value);

    const res = await auth.api<Envelope<ExpenseDTO>>(`/expenses?${params.toString()}`);
    items.value = res.data ?? [];
    total.value = res.meta?.total ?? items.value.length;
    totalPages.value = Math.max(1, res.meta?.totalPages ?? 1);
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.expenses.loadError");
  } finally {
    loading.value = false;
  }
}

let suppressingFilterWatch = false;

function resetFilters() {
  if (searchTimer) {
    clearTimeout(searchTimer);
    searchTimer = null;
  }
  suppressingFilterWatch = true;
  search.value = "";
  categoryFilter.value = "";
  fromDate.value = "";
  toDate.value = "";
  page.value = 1;
  void nextTick(() => {
    suppressingFilterWatch = false;
  });
  void loadExpenses();
}

function onSearchEnter() {
  if (searchTimer) {
    clearTimeout(searchTimer);
    searchTimer = null;
  }
  page.value = 1;
  void loadExpenses();
}

function openCreate() {
  editing.value = null;
  formCategoryId.value = "";
  formDescription.value = "";
  formAmount.value = "";
  formSpentOn.value = todayISO();
  formPaidFrom.value = "cash";
  formError.value = "";
  formOpen.value = true;
}

function openEdit(item: ExpenseDTO) {
  editing.value = item;
  formCategoryId.value = item.categoryId ?? "";
  formDescription.value = item.description;
  formAmount.value = String(item.amount);
  formSpentOn.value = item.spentOn;
  formPaidFrom.value = item.paidFrom;
  formError.value = "";
  formOpen.value = true;
}

async function onSubmit() {
  const description = formDescription.value.trim();
  const amount = Number.parseInt(String(formAmount.value ?? "").replace(/\D/g, ""), 10);
  if (!description) {
    formError.value = t("owner.expenses.form.descriptionRequired");
    return;
  }
  if (!Number.isFinite(amount) || amount <= 0) {
    formError.value = t("owner.expenses.form.amountRequired");
    return;
  }
  if (!formSpentOn.value) {
    formError.value = t("owner.expenses.form.dateRequired");
    return;
  }

  saving.value = true;
  formError.value = "";
  const body = {
    categoryId: formCategoryId.value || undefined,
    description,
    amount,
    spentOn: formSpentOn.value,
    paidFrom: formPaidFrom.value,
  };
  try {
    if (editing.value) {
      await auth.api(`/expenses/${editing.value.id}`, {
        method: "PATCH",
        body,
      });
      toast.success(t("owner.expenses.toast.updated"));
    } else {
      await auth.api("/expenses", {
        method: "POST",
        body,
      });
      toast.success(t("owner.expenses.toast.created"));
    }
    formOpen.value = false;
    await loadExpenses();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : t("owner.expenses.form.saveError");
  } finally {
    saving.value = false;
  }
}

async function confirmDelete() {
  if (!deleteTarget.value) return;
  deleting.value = true;
  try {
    await auth.api(`/expenses/${deleteTarget.value.id}`, { method: "DELETE" });
    toast.success(t("owner.expenses.toast.deleted"));
    deleteTarget.value = null;
    await loadExpenses();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.expenses.toast.deleteError"));
  } finally {
    deleting.value = false;
  }
}

function goPage(next: number) {
  if (next < 1 || next > totalPages.value) return;
  page.value = next;
  void loadExpenses();
}

let searchTimer: ReturnType<typeof setTimeout> | null = null;
watch(search, () => {
  if (suppressingFilterWatch) return;
  if (searchTimer) clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    page.value = 1;
    void loadExpenses();
  }, 300);
});

watch([categoryFilter, fromDate, toDate], () => {
  if (suppressingFilterWatch) return;
  page.value = 1;
  void loadExpenses();
});

onUnmounted(() => {
  if (searchTimer) clearTimeout(searchTimer);
});

watch(
  () => auth.activeStoreId,
  () => {
    page.value = 1;
    void loadCategories();
    void loadExpenses();
  },
  { immediate: true },
);
</script>

<template>
  <div class="space-y-6">
    <PageHeader :title="t('owner.expenses.title')" :subtitle="t('owner.expenses.subtitle')">
      <template #actions>
        <Button @click="openCreate">
          <Plus class="h-4 w-4" />
          {{ t("owner.expenses.addButton") }}
        </Button>
      </template>
    </PageHeader>

    <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
      <div class="flex-1 sm:max-w-sm">
        <Input
          v-model="search"
          :placeholder="t('owner.expenses.searchPlaceholder')"
          @keydown.enter.prevent="onSearchEnter"
        >
          <template #prefix>
            <Search class="size-4" />
          </template>
        </Input>
      </div>
      <Select v-model="categoryFilter" :aria-label="t('owner.expenses.allCategories')">
        <option value="">{{ t("owner.expenses.allCategories") }}</option>
        <option v-for="cat in categories" :key="cat.id" :value="cat.id">
          {{ cat.name }}
        </option>
      </Select>
      <div class="flex items-center gap-2">
        <Input v-model="fromDate" type="date" :aria-label="t('owner.expenses.fromDate')" />
        <Input v-model="toDate" type="date" :aria-label="t('owner.expenses.toDate')" />
      </div>
      <Button v-if="hasActiveFilter" variant="ghost" size="sm" @click="resetFilters">
        {{ t("owner.expenses.resetFilter") }}
      </Button>
    </div>

    <div v-if="!loading && items.length > 0" class="text-sm text-muted-foreground">
      {{ t("owner.expenses.summary", { count: total, amount: formatIDR(pageTotal) }) }}
    </div>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <Card class="overflow-x-auto">
      <Table class="min-w-190">
        <TableHeader>
          <TableRow>
            <TableHead>{{ t("owner.expenses.table.date") }}</TableHead>
            <TableHead>{{ t("owner.expenses.table.category") }}</TableHead>
            <TableHead>{{ t("owner.expenses.table.description") }}</TableHead>
            <TableHead>{{ t("owner.expenses.table.paidFrom") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.expenses.table.amount") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.expenses.table.actions") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="loading">
            <TableRow v-for="n in 4" :key="n">
              <TableCell colspan="6">
                <Skeleton class="h-5 w-full" />
              </TableCell>
            </TableRow>
          </template>
          <TableRow v-else-if="items.length === 0">
            <TableCell colspan="6" class="p-0">
              <EmptyState
                v-if="hasActiveFilter"
                :icon="Search"
                :title="t('owner.expenses.emptyFilteredTitle')"
                :description="t('owner.expenses.emptyFilteredDescription')"
              >
                <Button variant="outline" size="sm" @click="resetFilters">
                  {{ t("owner.expenses.resetFilter") }}
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="Receipt"
                :title="t('owner.expenses.emptyTitle')"
                :description="t('owner.expenses.emptyDescription')"
              >
                <Button size="sm" @click="openCreate">
                  <Plus class="size-3.5" />
                  {{ t("owner.expenses.addButton") }}
                </Button>
              </EmptyState>
            </TableCell>
          </TableRow>
          <TableRow v-for="item in items" v-else :key="item.id">
            <TableCell class="whitespace-nowrap font-mono text-xs text-muted-foreground">
              {{ item.spentOn }}
            </TableCell>
            <TableCell>
              <Badge variant="secondary">{{ item.categoryName }}</Badge>
            </TableCell>
            <TableCell>
              <div class="font-medium">{{ item.description }}</div>
              <div v-if="item.createdByName" class="text-xs text-muted-foreground">
                {{ item.createdByName }}
              </div>
            </TableCell>
            <TableCell>
              <Badge variant="outline">{{ paidFromLabel(item.paidFrom) }}</Badge>
            </TableCell>
            <TableCell class="whitespace-nowrap text-right font-mono font-medium">
              {{ formatIDR(item.amount) }}
            </TableCell>
            <TableCell class="text-right">
              <div class="inline-flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="icon"
                  :aria-label="t('owner.expenses.editAria')"
                  @click="openEdit(item)"
                >
                  <Pencil class="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  :aria-label="t('owner.expenses.deleteAria')"
                  @click="deleteTarget = item"
                >
                  <Trash2 class="size-4 text-destructive" />
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <div
        v-if="!loading && totalPages > 1"
        class="flex items-center justify-between border-t border-border px-4 py-3 text-sm"
      >
        <span class="text-muted-foreground">
          {{ t("owner.expenses.pagination", { page, totalPages }) }}
        </span>
        <div class="flex items-center gap-2">
          <Button variant="outline" size="sm" :disabled="page <= 1" @click="goPage(page - 1)">
            {{ t("owner.expenses.prev") }}
          </Button>
          <Button
            variant="outline"
            size="sm"
            :disabled="page >= totalPages"
            @click="goPage(page + 1)"
          >
            {{ t("owner.expenses.next") }}
          </Button>
        </div>
      </div>
    </Card>

    <Dialog
      :open="formOpen"
      :title="editing ? t('owner.expenses.form.editTitle') : t('owner.expenses.form.createTitle')"
      :description="t('owner.expenses.form.subtitle')"
      @update:open="formOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="onSubmit">
        <Alert v-if="formError" variant="destructive">
          {{ formError }}
        </Alert>

        <Field :label="t('owner.expenses.form.descriptionLabel')">
          <Input
            v-model="formDescription"
            :placeholder="t('owner.expenses.form.descriptionPlaceholder')"
            required
          />
        </Field>

        <div class="grid gap-4 sm:grid-cols-2">
          <Field :label="t('owner.expenses.form.amountLabel')">
            <Input
              v-model="formAmount"
              type="number"
              min="1"
              step="1"
              :placeholder="t('owner.expenses.form.amountPlaceholder')"
              required
            />
          </Field>

          <Field :label="t('owner.expenses.form.dateLabel')">
            <Input v-model="formSpentOn" type="date" required />
          </Field>
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <Field :label="t('owner.expenses.form.categoryLabel')">
            <Select v-model="formCategoryId" class="w-full">
              <option value="">{{ t("owner.expenses.form.categoryDefault") }}</option>
              <option v-for="cat in categories" :key="cat.id" :value="cat.id">
                {{ cat.name }}
              </option>
            </Select>
          </Field>

          <Field :label="t('owner.expenses.form.paidFromLabel')">
            <Select v-model="formPaidFrom" class="w-full">
              <option v-for="opt in paidFromOptions" :key="opt" :value="opt">
                {{ paidFromLabel(opt) }}
              </option>
            </Select>
          </Field>
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" :disabled="saving" @click="formOpen = false">
            {{ t("owner.expenses.form.cancel") }}
          </Button>
          <Button type="submit" :disabled="saving">
            <Loader2 v-if="saving" class="size-4 animate-spin" />
            {{ saving ? t("owner.expenses.form.saving") : t("owner.expenses.form.save") }}
          </Button>
        </div>
      </form>
    </Dialog>

    <Dialog
      :open="Boolean(deleteTarget)"
      :title="t('owner.expenses.delete.title')"
      :description="
        t('owner.expenses.delete.description', { name: deleteTarget?.description ?? '' })
      "
      @update:open="if (!$event) deleteTarget = null;"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button variant="outline" :disabled="deleting" @click="deleteTarget = null">
          {{ t("owner.expenses.form.cancel") }}
        </Button>
        <Button variant="destructive" :disabled="deleting" @click="confirmDelete">
          <Loader2 v-if="deleting" class="size-4 animate-spin" />
          {{ t("owner.expenses.delete.confirm") }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
