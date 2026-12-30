<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Pencil, Plus, Ruler, Tags, Trash2 } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Dialog from "@/components/ui/Dialog.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import type { CategoryDTO, Envelope, UnitDTO } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();

const tab = ref<"categories" | "units">("categories");
const categories = ref<CategoryDTO[]>([]);
const units = ref<UnitDTO[]>([]);
const loading = ref(false);
const error = ref("");

const canWrite = computed(() => auth.hasMinRole("admin"));

// Create / Edit dialog
const modalOpen = ref(false);
const editingId = ref<string | null>(null);
const itemName = ref("");
const saving = ref(false);
const formError = ref("");

// Delete confirm
const deleteTarget = ref<{ id: string; name: string } | null>(null);
const deleting = ref(false);

async function loadData() {
  loading.value = true;
  error.value = "";
  try {
    const [catRes, unitRes] = await Promise.all([
      auth.api<Envelope<CategoryDTO>>("/categories"),
      auth.api<Envelope<UnitDTO>>("/units"),
    ]);
    categories.value = catRes.data ?? [];
    units.value = unitRes.data ?? [];
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.catalogue.loadError");
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  editingId.value = null;
  itemName.value = "";
  formError.value = "";
  modalOpen.value = true;
}

function openEdit(id: string, name: string) {
  editingId.value = id;
  itemName.value = name;
  formError.value = "";
  modalOpen.value = true;
}

async function saveItem() {
  const name = itemName.value.trim();
  if (!name) {
    formError.value = t("owner.catalogue.form.nameRequired");
    return;
  }
  saving.value = true;
  formError.value = "";
  const base = tab.value === "categories" ? "/categories" : "/units";
  try {
    if (editingId.value) {
      await auth.api(`${base}/${editingId.value}`, {
        method: "PATCH",
        body: { name },
      });
      toast.success(
        tab.value === "categories"
          ? t("owner.catalogue.form.categoryUpdated")
          : t("owner.catalogue.form.unitUpdated"),
      );
    } else {
      await auth.api(base, {
        method: "POST",
        body: { name },
      });
      toast.success(
        tab.value === "categories"
          ? t("owner.catalogue.form.categoryAdded")
          : t("owner.catalogue.form.unitAdded"),
      );
    }
    modalOpen.value = false;
    await loadData();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : t("owner.catalogue.form.saveError");
  } finally {
    saving.value = false;
  }
}

async function confirmDelete() {
  if (!deleteTarget.value) return;
  deleting.value = true;
  const base = tab.value === "categories" ? "/categories" : "/units";
  try {
    await auth.api(`${base}/${deleteTarget.value.id}`, { method: "DELETE" });
    toast.success(t("owner.catalogue.delete.success"));
    deleteTarget.value = null;
    await loadData();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.catalogue.delete.error"));
  } finally {
    deleting.value = false;
  }
}

watch(() => auth.activeStoreId, loadData, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("owner.catalogue.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("owner.catalogue.subtitle") }}
        </p>
      </div>
      <Button v-if="canWrite" class="gap-1.5" @click="openCreate">
        <Plus class="h-4 w-4" />
        {{ tab === "categories" ? t("owner.catalogue.addCategory") : t("owner.catalogue.addUnit") }}
      </Button>
    </div>

    <div class="inline-flex rounded-sm border border-border bg-muted/40 p-1 text-sm">
      <button
        type="button"
        :class="[
          'rounded-sm px-4 py-1.5 font-medium transition-colors',
          tab === 'categories'
            ? 'bg-background text-foreground shadow-2xs'
            : 'text-muted-foreground hover:text-foreground',
        ]"
        @click="tab = 'categories'"
      >
        {{ t("owner.catalogue.tabCategories", { count: categories.length }) }}
      </button>
      <button
        type="button"
        :class="[
          'rounded-sm px-4 py-1.5 font-medium transition-colors',
          tab === 'units'
            ? 'bg-background text-foreground shadow-2xs'
            : 'text-muted-foreground hover:text-foreground',
        ]"
        @click="tab = 'units'"
      >
        {{ t("owner.catalogue.tabUnits", { count: units.length }) }}
      </button>
    </div>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <div class="rounded-lg border border-border bg-card shadow-2xs overflow-hidden">
      <table class="w-full text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-left text-xs uppercase text-muted-foreground"
        >
          <tr>
            <th class="px-4 py-3 font-medium">{{ t("owner.catalogue.table.name") }}</th>
            <th v-if="tab === 'categories'" class="px-4 py-3 font-medium">
              {{ t("owner.catalogue.table.slug") }}
            </th>
            <th v-if="canWrite" class="px-4 py-3 font-medium text-right">
              {{ t("owner.catalogue.table.actions") }}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-if="loading">
            <td :colspan="canWrite ? 3 : 2" class="px-4 py-8 text-center text-muted-foreground">
              {{ t("owner.catalogue.loading") }}
            </td>
          </tr>
          <template v-else-if="tab === 'categories'">
            <tr v-if="categories.length === 0">
              <td :colspan="canWrite ? 3 : 2" class="p-0">
                <EmptyState
                  compact
                  :icon="Tags"
                  :title="t('owner.catalogue.emptyCategoriesTitle')"
                  :description="t('owner.catalogue.emptyCategoriesDescription')"
                >
                  <Button v-if="canWrite" size="sm" @click="openCreate">
                    <Plus class="size-3.5" />
                    {{ t("owner.catalogue.addCategory") }}
                  </Button>
                </EmptyState>
              </td>
            </tr>
            <tr v-for="cat in categories" :key="cat.id" class="hover:bg-muted/30">
              <td class="px-4 py-3 font-medium text-foreground">{{ cat.name }}</td>
              <td class="px-4 py-3 font-mono text-xs text-muted-foreground">{{ cat.slug }}</td>
              <td v-if="canWrite" class="px-4 py-3 text-right whitespace-nowrap space-x-1">
                <Button variant="ghost" size="sm" @click="openEdit(cat.id, cat.name)">
                  <Pencil class="h-3.5 w-3.5" />
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  class="text-destructive hover:text-destructive"
                  @click="deleteTarget = { id: cat.id, name: cat.name }"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </Button>
              </td>
            </tr>
          </template>
          <template v-else>
            <tr v-if="units.length === 0">
              <td :colspan="canWrite ? 2 : 1" class="p-0">
                <EmptyState
                  compact
                  :icon="Ruler"
                  :title="t('owner.catalogue.emptyUnitsTitle')"
                  :description="t('owner.catalogue.emptyUnitsDescription')"
                >
                  <Button v-if="canWrite" size="sm" @click="openCreate">
                    <Plus class="size-3.5" />
                    {{ t("owner.catalogue.addUnit") }}
                  </Button>
                </EmptyState>
              </td>
            </tr>
            <tr v-for="unit in units" :key="unit.id" class="hover:bg-muted/30">
              <td class="px-4 py-3 font-medium text-foreground">{{ unit.name }}</td>
              <td v-if="canWrite" class="px-4 py-3 text-right whitespace-nowrap space-x-1">
                <Button variant="ghost" size="sm" @click="openEdit(unit.id, unit.name)">
                  <Pencil class="h-3.5 w-3.5" />
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  class="text-destructive hover:text-destructive"
                  @click="deleteTarget = { id: unit.id, name: unit.name }"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </Button>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>

    <!-- Create / Edit Modal -->
    <Dialog
      :open="modalOpen"
      :title="
        editingId
          ? tab === 'categories'
            ? t('owner.catalogue.form.editCategoryTitle')
            : t('owner.catalogue.form.editUnitTitle')
          : tab === 'categories'
            ? t('owner.catalogue.form.addCategoryTitle')
            : t('owner.catalogue.form.addUnitTitle')
      "
      @update:open="modalOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="saveItem">
        <Alert v-if="formError" variant="destructive">
          {{ formError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('owner.catalogue.form.nameLabel')">
          <Input
            :id="id"
            v-model="itemName"
            required
            :placeholder="t('owner.catalogue.form.namePlaceholder')"
          />
        </Field>
        <div class="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" @click="modalOpen = false">
            {{ t("owner.catalogue.form.cancel") }}
          </Button>
          <Button type="submit" :disabled="saving">
            {{ saving ? t("owner.catalogue.form.saving") : t("owner.catalogue.form.save") }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Delete Confirm -->
    <Dialog
      :open="Boolean(deleteTarget)"
      :title="t('owner.catalogue.delete.title')"
      :description="t('owner.catalogue.delete.description', { name: deleteTarget?.name ?? '' })"
      @update:open="if (!$event) deleteTarget = null;"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="deleteTarget = null">
          {{ t("owner.catalogue.delete.cancel") }}
        </Button>
        <Button type="button" variant="destructive" :disabled="deleting" @click="confirmDelete">
          {{
            deleting ? t("owner.catalogue.delete.deleting") : t("owner.catalogue.delete.confirm")
          }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
