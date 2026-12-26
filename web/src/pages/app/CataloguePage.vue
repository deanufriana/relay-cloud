<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Pencil, Plus, Ruler, Tags, Trash2 } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Input from "@/components/ui/Input.vue";
import Dialog from "@/components/ui/Dialog.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import type { CategoryDTO, Envelope, UnitDTO } from "@/lib/types";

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
    error.value = err instanceof ApiError ? err.message : "Gagal memuat katalog.";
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
    formError.value = "Nama wajib diisi.";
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
      toast.success(tab.value === "categories" ? "Kategori diperbarui." : "Satuan diperbarui.");
    } else {
      await auth.api(base, {
        method: "POST",
        body: { name },
      });
      toast.success(tab.value === "categories" ? "Kategori ditambahkan." : "Satuan ditambahkan.");
    }
    modalOpen.value = false;
    await loadData();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : "Gagal menyimpan data.";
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
    toast.success("Data berhasil dihapus.");
    deleteTarget.value = null;
    await loadData();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : "Gagal menghapus data.");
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
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Kategori &amp; Satuan</h1>
        <p class="text-sm text-muted-foreground">
          Kelompokkan produk agar pencarian dan laporan inventaris lebih rapi.
        </p>
      </div>
      <Button v-if="canWrite" class="gap-1.5" @click="openCreate">
        <Plus class="h-4 w-4" />
        {{ tab === "categories" ? "Tambah Kategori" : "Tambah Satuan" }}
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
        Kategori ({{ categories.length }})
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
        Satuan ({{ units.length }})
      </button>
    </div>

    <div
      v-if="error"
      role="alert"
      class="rounded-sm border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
    >
      {{ error }}
    </div>

    <div class="rounded-lg border border-border bg-card overflow-hidden">
      <table class="w-full text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-left text-xs uppercase text-muted-foreground"
        >
          <tr>
            <th class="px-4 py-3 font-medium">Nama</th>
            <th v-if="tab === 'categories'" class="px-4 py-3 font-medium">Slug</th>
            <th v-if="canWrite" class="px-4 py-3 font-medium text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-if="loading">
            <td :colspan="canWrite ? 3 : 2" class="px-4 py-8 text-center text-muted-foreground">
              Memuat data...
            </td>
          </tr>
          <template v-else-if="tab === 'categories'">
            <tr v-if="categories.length === 0">
              <td :colspan="canWrite ? 3 : 2" class="p-0">
                <EmptyState
                  compact
                  :icon="Tags"
                  title="Belum ada kategori"
                  description="Buat kategori untuk mengelompokkan produk di kasir dan laporan."
                >
                  <Button v-if="canWrite" size="sm" @click="openCreate">
                    <Plus class="size-3.5" />
                    Tambah Kategori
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
                  title="Belum ada satuan"
                  description="Tambahkan satuan seperti pcs, kg, atau dus untuk produk Anda."
                >
                  <Button v-if="canWrite" size="sm" @click="openCreate">
                    <Plus class="size-3.5" />
                    Tambah Satuan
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
            ? 'Edit Kategori'
            : 'Edit Satuan'
          : tab === 'categories'
            ? 'Tambah Kategori'
            : 'Tambah Satuan'
      "
      @update:open="modalOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="saveItem">
        <div
          v-if="formError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ formError }}
        </div>
        <div class="space-y-1.5">
          <label for="cat-unit-name" class="text-xs font-medium text-foreground">Nama</label>
          <Input id="cat-unit-name" v-model="itemName" required placeholder="Contoh: Kopi / Pcs" />
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" @click="modalOpen = false">Batal</Button>
          <Button type="submit" :disabled="saving">
            {{ saving ? "Menyimpan..." : "Simpan" }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Delete Confirm -->
    <Dialog
      :open="Boolean(deleteTarget)"
      title="Hapus Data"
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
