<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  Copy,
  Download,
  ExternalLink,
  Loader2,
  Plus,
  QrCode,
  RefreshCw,
  Trash2,
} from "@lucide/vue";
import { downloadQrCardPng, printQrSheet } from "@/lib/qrCard";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import { Card, CardContent } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Skeleton } from "@/components/ui/skeleton";
import Dialog from "@/components/ui/Dialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import Switch from "@/components/ui/Switch.vue";
import { ApiError } from "@/lib/api";
import { brand } from "@/config/brand";
import { useAuthStore } from "@/stores/auth";
import { useSwrCacheStore } from "@/stores/swrCache";
import { useToastStore } from "@/stores/toast";

interface DiningTable {
  id: string;
  storeId: string;
  label: string;
  qrToken: string;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

interface LicenseSummary {
  plan?: "trial" | "standard";
  mode: "online" | "offline";
  state: string;
}

const { t } = useI18n();
const auth = useAuthStore();
const cache = useSwrCacheStore();
const toast = useToastStore();

const loading = ref(true);
const error = ref("");
const isOnlineMode = ref(true);
const featureEnabled = ref(false);
const storeSlug = ref("");
const slugDraft = ref("");
const slugError = ref("");
const savingSlug = ref(false);
const enablingFeature = ref(false);
const tables = ref<DiningTable[]>([]);
const busyId = ref<string | null>(null);
const selectedIds = ref<Set<string>>(new Set());
const printingQr = ref(false);

const createOpen = ref(false);
const newLabel = ref("");
const creating = ref(false);
const formError = ref("");

const deleteTarget = ref<DiningTable | null>(null);
const regenerateTarget = ref<DiningTable | null>(null);

const selectedTables = computed(() =>
  tables.value.filter((item) => selectedIds.value.has(item.id)),
);
const qrTargets = computed(() =>
  selectedTables.value.length > 0 ? selectedTables.value : tables.value,
);

function toggleSelectTable(id: string, checked: boolean | "indeterminate") {
  const next = new Set(selectedIds.value);
  if (checked === true) next.add(id);
  else next.delete(id);
  selectedIds.value = next;
}

const menuBaseOrigin = computed(() => {
  const slug = storeSlug.value.trim().toLowerCase();
  if (typeof window === "undefined") {
    return slug ? `https://${slug}.${brand.domain}` : `https://${brand.domain}`;
  }
  const host = window.location.hostname.toLowerCase();
  if (slug && (host === brand.domain || host.endsWith(`.${brand.domain}`))) {
    return `https://${slug}.${brand.domain}`;
  }
  return window.location.origin;
});

function menuUrl(token: string): string {
  return `${menuBaseOrigin.value}/m/${token}`;
}

async function load() {
  const cacheKey = `tables:${auth.activeStoreId ?? "none"}`;
  type TablesSnapshot = {
    isOnlineMode: boolean;
    featureEnabled: boolean;
    storeSlug: string;
    tables: DiningTable[];
  };
  const cached = cache.apply<TablesSnapshot>(cacheKey, loading, (snap) => {
    isOnlineMode.value = snap.isOnlineMode;
    featureEnabled.value = snap.featureEnabled;
    storeSlug.value = snap.storeSlug;
    slugDraft.value = snap.storeSlug;
    tables.value = snap.tables;
  });
  const hydratedSlug = cached ? cached.storeSlug : null;
  error.value = "";
  try {
    const lic = await auth.api<LicenseSummary>("/license/summary");
    const allowed = lic.state === "active" && (lic.mode === "online" || lic.plan === "trial");
    if (!allowed) {
      isOnlineMode.value = false;
      tables.value = [];
      cache.set<TablesSnapshot>(cacheKey, {
        isOnlineMode: false,
        featureEnabled: false,
        storeSlug: "",
        tables: [],
      });
      return;
    }
    isOnlineMode.value = true;
    selectedIds.value = new Set();
    const [settings, rows] = await Promise.all([
      auth.api<{ tableOrdering?: { enabled: boolean; slug: string } }>("/settings"),
      auth.api<DiningTable[]>("/tables"),
    ]);
    featureEnabled.value = settings.tableOrdering?.enabled ?? false;
    storeSlug.value = settings.tableOrdering?.slug ?? "";
    if (hydratedSlug === null || slugDraft.value === hydratedSlug) {
      slugDraft.value = storeSlug.value;
    }
    tables.value = rows ?? [];
    cache.set<TablesSnapshot>(cacheKey, {
      isOnlineMode: true,
      featureEnabled: featureEnabled.value,
      storeSlug: storeSlug.value,
      tables: tables.value,
    });
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.loadError");
  } finally {
    loading.value = false;
  }
}

async function saveSlug() {
  const next = slugDraft.value.trim().toLowerCase();
  savingSlug.value = true;
  slugError.value = "";
  try {
    await auth.api("/settings", {
      method: "PATCH",
      body: { storeSlug: next },
    });
    storeSlug.value = next;
    slugDraft.value = next;
    toast.success(t("owner.tables.slugSaved"));
  } catch (err) {
    slugError.value = err instanceof ApiError ? err.message : t("owner.tables.enableError");
  } finally {
    savingSlug.value = false;
  }
}

async function toggleFeature() {
  enablingFeature.value = true;
  error.value = "";
  const next = !featureEnabled.value;
  try {
    await auth.api("/settings", {
      method: "PATCH",
      body: { tableOrderingEnabled: next },
    });
    featureEnabled.value = next;
    toast.success(next ? t("owner.tables.enableSuccess") : t("owner.tables.inactive"));
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.enableError");
  } finally {
    enablingFeature.value = false;
  }
}

function openCreate() {
  newLabel.value = "";
  formError.value = "";
  createOpen.value = true;
}

async function createTable() {
  const label = newLabel.value.trim();
  if (!label || creating.value) return;
  creating.value = true;
  formError.value = "";
  try {
    const created = await auth.api<DiningTable>("/tables", {
      method: "POST",
      body: { label },
    });
    tables.value = [...tables.value, created];
    createOpen.value = false;
    newLabel.value = "";
    toast.success(t("owner.tables.createSuccess", { label: created.label }));
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : t("owner.tables.createError");
  } finally {
    creating.value = false;
  }
}

async function toggleActive(table: DiningTable) {
  busyId.value = table.id;
  try {
    const updated = await auth.api<DiningTable>(`/tables/${table.id}`, {
      method: "PATCH",
      body: { isActive: !table.isActive },
    });
    tables.value = tables.value.map((item) => (item.id === table.id ? updated : item));
    toast.success(
      `${updated.label} — ${updated.isActive ? t("owner.tables.active") : t("owner.tables.inactive")}`,
    );
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.tables.toggleError"));
  } finally {
    busyId.value = null;
  }
}

async function confirmRegenerateQR() {
  const table = regenerateTarget.value;
  if (!table) return;
  busyId.value = table.id;
  try {
    const updated = await auth.api<DiningTable>(`/tables/${table.id}/regenerate-qr`, {
      method: "POST",
    });
    tables.value = tables.value.map((item) => (item.id === table.id ? updated : item));
    regenerateTarget.value = null;
    toast.success(t("owner.tables.regenerateSuccess", { label: table.label }));
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.regenerateError");
  } finally {
    busyId.value = null;
  }
}

async function confirmRemoveTable() {
  const table = deleteTarget.value;
  if (!table) return;
  busyId.value = table.id;
  try {
    await auth.api(`/tables/${table.id}`, { method: "DELETE" });
    tables.value = tables.value.filter((item) => item.id !== table.id);
    if (selectedIds.value.has(table.id)) {
      const next = new Set(selectedIds.value);
      next.delete(table.id);
      selectedIds.value = next;
    }
    deleteTarget.value = null;
    toast.success(t("owner.tables.deleteSuccess", { label: table.label }));
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.deleteError");
  } finally {
    busyId.value = null;
  }
}

async function downloadQrCard(table: DiningTable) {
  try {
    await downloadQrCardPng({
      value: menuUrl(table.qrToken),
      filename: table.label,
      title: auth.activeStore?.name || "Tunaique",
      footerTitle: table.label,
      footerSubtitle: t("owner.tables.scanToOrder"),
      branding: true,
    });
  } catch {
    toast.error(t("owner.tables.downloadError"));
  }
}

async function handlePrintQr() {
  if (qrTargets.value.length === 0) return;
  printingQr.value = true;
  try {
    const opened = await printQrSheet(
      auth.activeStore?.name || "Tunaique",
      qrTargets.value.map((table) => ({
        code: menuUrl(table.qrToken),
        name: table.label,
        footer: t("owner.tables.scanToOrder"),
      })),
    );
    if (!opened) toast.error(t("owner.products.qrSheet.popupBlocked"));
  } catch {
    toast.error(t("owner.tables.downloadError"));
  } finally {
    printingQr.value = false;
  }
}

async function copyUrl(table: DiningTable) {
  try {
    await navigator.clipboard.writeText(menuUrl(table.qrToken));
    toast.success(t("owner.tables.copySuccess"));
  } catch {
    toast.error(t("owner.tables.copyError"));
  }
}

watch(() => auth.activeStoreId, load, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <PageHeader :title="t('owner.tables.title')" :subtitle="t('owner.tables.subtitle')">
      <template #title-extra>
        <div v-if="!loading && isOnlineMode" class="flex items-center gap-2">
          <Switch
            :model-value="featureEnabled"
            :disabled="enablingFeature"
            :aria-label="t('owner.tables.title')"
            @update:model-value="toggleFeature"
          />
          <span class="text-xs font-medium text-muted-foreground">
            {{ featureEnabled ? t("owner.tables.active") : t("owner.tables.inactive") }}
          </span>
        </div>
      </template>
      <template v-if="!loading && isOnlineMode" #actions>
        <Button
          v-if="tables.length > 0"
          variant="outline"
          class="gap-1.5"
          :disabled="printingQr"
          @click="handlePrintQr"
        >
          <Loader2 v-if="printingQr" class="h-4 w-4 animate-spin" />
          <QrCode v-else class="h-4 w-4" />
          {{ t("owner.tables.printQr") }}
          <span v-if="selectedTables.length > 0" class="font-mono text-xs">
            ({{ selectedTables.length }})
          </span>
        </Button>
        <Button class="gap-1.5" @click="openCreate">
          <Plus class="h-4 w-4" />
          {{ t("owner.tables.addTable") }}
        </Button>
      </template>
    </PageHeader>

    <Alert v-if="error" variant="destructive">{{ error }}</Alert>

    <div v-if="loading" class="space-y-6">
      <div class="flex items-center gap-2">
        <Skeleton class="h-10 w-full max-w-sm" />
        <Skeleton class="h-10 w-20" />
      </div>
      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <Card v-for="n in 3" :key="n">
          <CardContent class="space-y-4">
            <div class="flex items-center justify-between gap-3">
              <div class="flex items-center gap-2.5 flex-1">
                <Skeleton class="size-4 shrink-0" />
                <Skeleton class="h-5 w-28" />
              </div>
              <Skeleton class="h-5 w-9 rounded-full shrink-0" />
            </div>
            <Skeleton class="h-4 w-3/4" />
            <div class="flex items-center justify-between gap-2 pt-1">
              <Skeleton class="h-8 w-28" />
              <div class="flex items-center gap-1">
                <Skeleton class="size-8" />
                <Skeleton class="size-8" />
                <Skeleton class="size-8" />
                <Skeleton class="size-8" />
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>

    <Alert v-else-if="!isOnlineMode" variant="warning">
      {{ t("owner.tables.offlineNotice") }}
    </Alert>

    <template v-else>
      <div class="space-y-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <div
            class="flex h-10 w-full max-w-sm items-center overflow-hidden rounded-sm border border-input bg-background focus-within:ring-2 focus-within:ring-ring"
          >
            <input
              v-model="slugDraft"
              type="text"
              maxlength="32"
              :placeholder="t('owner.settings.tableOrderingSection.slugPlaceholder')"
              :aria-label="t('owner.settings.tableOrderingSection.slugLabel')"
              class="h-full min-w-0 flex-1 bg-transparent px-3 font-mono text-sm text-foreground outline-none placeholder:text-muted-foreground"
              @input="slugError = ''"
              @keydown.enter.prevent="saveSlug"
            />
            <span
              class="flex h-full shrink-0 items-center border-l border-border bg-muted px-3 font-mono text-xs text-muted-foreground"
            >
              .{{ brand.domain }}
            </span>
          </div>
          <Button
            variant="outline"
            :disabled="savingSlug || slugDraft.trim().toLowerCase() === storeSlug"
            @click="saveSlug"
          >
            {{ savingSlug ? t("owner.tables.form.saving") : t("owner.tables.form.save") }}
          </Button>
        </div>
        <p v-if="slugError" class="text-xs text-destructive">{{ slugError }}</p>
      </div>

      <EmptyState
        v-if="tables.length === 0"
        :icon="QrCode"
        :title="t('owner.tables.emptyTitle')"
        :description="t('owner.tables.emptyDescription')"
      />

      <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <Card
          v-for="table in tables"
          :key="table.id"
          :class="['min-w-0 overflow-hidden', !table.isActive ? 'opacity-60' : undefined]"
        >
          <CardContent class="flex h-full min-w-0 flex-col justify-between">
            <div class="min-w-0">
              <div class="flex items-start justify-between gap-2">
                <div class="flex items-center gap-2.5 min-w-0">
                  <Checkbox
                    :model-value="selectedIds.has(table.id)"
                    :aria-label="table.label"
                    @update:model-value="toggleSelectTable(table.id, $event)"
                  />
                  <h2 class="truncate text-base font-semibold text-foreground">
                    {{ table.label }}
                  </h2>
                </div>
                <Switch
                  :model-value="table.isActive"
                  :disabled="busyId === table.id"
                  :aria-label="table.label"
                  @update:model-value="toggleActive(table)"
                />
              </div>
              <p
                class="mt-2 truncate font-mono text-xs text-muted-foreground"
                :title="menuUrl(table.qrToken)"
              >
                {{ menuUrl(table.qrToken) }}
              </p>
            </div>

            <div class="mt-4 flex flex-wrap items-center justify-between gap-2">
              <Button size="sm" class="gap-1.5" @click="downloadQrCard(table)">
                <Download class="h-3.5 w-3.5" />
                {{ t("owner.tables.downloadQr") }}
              </Button>
              <div class="flex items-center gap-0.5">
                <Button
                  size="sm"
                  variant="ghost"
                  :title="t('owner.tables.copyLink')"
                  @click="copyUrl(table)"
                >
                  <Copy class="h-3.5 w-3.5" />
                </Button>
                <Button as-child size="sm" variant="ghost" :title="t('owner.tables.openMenu')">
                  <a :href="menuUrl(table.qrToken)" target="_blank" rel="noopener noreferrer">
                    <ExternalLink class="h-3.5 w-3.5" />
                  </a>
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  :title="t('owner.tables.regenerateQr')"
                  :disabled="busyId === table.id"
                  @click="regenerateTarget = table"
                >
                  <RefreshCw class="h-3.5 w-3.5" />
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  :title="t('owner.tables.confirmDelete.confirm')"
                  :disabled="busyId === table.id"
                  class="text-destructive hover:text-destructive"
                  @click="deleteTarget = table"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </template>

    <Dialog
      :open="createOpen"
      :title="t('owner.tables.form.title')"
      @update:open="createOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="createTable">
        <Alert v-if="formError" variant="destructive">
          {{ formError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('owner.tables.form.nameLabel')">
          <Input
            :id="id"
            v-model="newLabel"
            required
            maxlength="64"
            :placeholder="t('owner.tables.form.namePlaceholder')"
          />
        </Field>
        <div class="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" @click="createOpen = false">
            {{ t("owner.tables.form.cancel") }}
          </Button>
          <Button type="submit" :disabled="creating || !newLabel.trim()">
            {{ creating ? t("owner.tables.form.saving") : t("owner.tables.form.save") }}
          </Button>
        </div>
      </form>
    </Dialog>

    <Dialog
      :open="Boolean(regenerateTarget)"
      :title="t('owner.tables.confirmRegenerate.title')"
      :description="
        t('owner.tables.confirmRegenerate.description', {
          label: regenerateTarget?.label ?? '',
        })
      "
      @update:open="if (!$event) regenerateTarget = null;"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="regenerateTarget = null">
          {{ t("owner.tables.form.cancel") }}
        </Button>
        <Button
          type="button"
          :disabled="busyId === regenerateTarget?.id"
          @click="confirmRegenerateQR"
        >
          {{ t("owner.tables.confirmRegenerate.confirm") }}
        </Button>
      </div>
    </Dialog>

    <Dialog
      :open="Boolean(deleteTarget)"
      :title="t('owner.tables.confirmDelete.title')"
      :description="
        t('owner.tables.confirmDelete.description', {
          label: deleteTarget?.label ?? '',
        })
      "
      @update:open="if (!$event) deleteTarget = null;"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="deleteTarget = null">
          {{ t("owner.tables.form.cancel") }}
        </Button>
        <Button
          type="button"
          variant="destructive"
          :disabled="busyId === deleteTarget?.id"
          @click="confirmRemoveTable"
        >
          {{ t("owner.tables.confirmDelete.confirm") }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
