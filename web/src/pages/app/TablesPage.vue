<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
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
import { downloadQrCardPng } from "@/lib/qrCard";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import { Card, CardContent } from "@/components/ui/card";
import Dialog from "@/components/ui/Dialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Switch from "@/components/ui/Switch.vue";
import { ApiError } from "@/lib/api";
import { brand } from "@/config/brand";
import { useAuthStore } from "@/stores/auth";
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
const toast = useToastStore();

const loading = ref(true);
const error = ref("");
const isOnlineMode = ref(true);
const featureEnabled = ref(false);
const storeSlug = ref("");
const enablingFeature = ref(false);
const tables = ref<DiningTable[]>([]);
const busyId = ref<string | null>(null);

const createOpen = ref(false);
const newLabel = ref("");
const creating = ref(false);
const formError = ref("");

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
  loading.value = true;
  error.value = "";
  try {
    const lic = await auth.api<LicenseSummary>("/license/summary");
    const allowed = lic.state === "active" && (lic.mode === "online" || lic.plan === "trial");
    if (!allowed) {
      isOnlineMode.value = false;
      tables.value = [];
      return;
    }
    isOnlineMode.value = true;
    const settings = await auth.api<{ tableOrdering?: { enabled: boolean; slug: string } }>(
      "/settings",
    );
    featureEnabled.value = settings.tableOrdering?.enabled ?? false;
    storeSlug.value = settings.tableOrdering?.slug ?? "";
    const rows = await auth.api<DiningTable[]>("/tables");
    tables.value = rows ?? [];
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.loadError");
  } finally {
    loading.value = false;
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
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.toggleError");
  } finally {
    busyId.value = null;
  }
}

async function regenerateQR(table: DiningTable) {
  busyId.value = table.id;
  try {
    const updated = await auth.api<DiningTable>(`/tables/${table.id}/regenerate-qr`, {
      method: "POST",
    });
    tables.value = tables.value.map((item) => (item.id === table.id ? updated : item));
    toast.success(t("owner.tables.regenerateSuccess", { label: table.label }));
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.tables.regenerateError");
  } finally {
    busyId.value = null;
  }
}

async function removeTable(table: DiningTable) {
  busyId.value = table.id;
  try {
    await auth.api(`/tables/${table.id}`, { method: "DELETE" });
    tables.value = tables.value.filter((item) => item.id !== table.id);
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
    toast.error(t("owner.tables.regenerateError"));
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

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <div class="flex items-center gap-3">
          <h1 class="text-2xl font-semibold tracking-tight text-foreground">
            {{ t("owner.tables.title") }}
          </h1>
          <Switch
            v-if="!loading && isOnlineMode"
            :model-value="featureEnabled"
            :disabled="enablingFeature"
            :aria-label="t('owner.tables.title')"
            @update:model-value="toggleFeature"
          />
        </div>
        <p class="text-sm text-muted-foreground">
          {{ t("owner.tables.subtitle") }}
        </p>
      </div>
      <Button v-if="!loading && isOnlineMode" class="gap-1.5" @click="openCreate">
        <Plus class="h-4 w-4" />
        {{ t("owner.tables.addTable") }}
      </Button>
    </div>

    <Alert v-if="error" variant="destructive">{{ error }}</Alert>

    <div v-if="loading" class="flex items-center gap-2 text-sm text-muted-foreground">
      <Loader2 class="h-4 w-4 animate-spin" />
      <span>{{ t("owner.tables.loading") }}</span>
    </div>

    <Alert v-else-if="!isOnlineMode" variant="warning">
      {{ t("owner.tables.offlineNotice") }}
    </Alert>

    <template v-else>
      <EmptyState
        v-if="tables.length === 0"
        :icon="QrCode"
        :title="t('owner.tables.emptyTitle')"
        :description="t('owner.tables.emptyDescription')"
      />

      <div v-else class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <Card v-for="table in tables" :key="table.id">
          <CardContent class="flex h-full flex-col justify-between">
            <div>
              <div class="flex items-start justify-between gap-2">
                <h2 class="text-base font-semibold text-foreground">{{ table.label }}</h2>
                <Switch
                  :model-value="table.isActive"
                  :disabled="busyId === table.id"
                  :aria-label="table.label"
                  @update:model-value="toggleActive(table)"
                />
              </div>
              <p class="mt-2 truncate font-mono text-xs text-muted-foreground">
                {{ menuUrl(table.qrToken) }}
              </p>
            </div>

            <div class="mt-4 flex flex-wrap gap-2">
              <Button size="sm" class="gap-1.5" @click="downloadQrCard(table)">
                <Download class="h-3.5 w-3.5" />
                {{ t("owner.tables.downloadQr") }}
              </Button>
              <Button size="sm" variant="outline" class="gap-1.5" @click="copyUrl(table)">
                <Copy class="h-3.5 w-3.5" />
                {{ t("owner.tables.copyLink") }}
              </Button>
              <Button as-child size="sm" variant="outline" class="gap-1.5">
                <a :href="menuUrl(table.qrToken)" target="_blank" rel="noopener noreferrer">
                  <ExternalLink class="h-3.5 w-3.5" />
                  {{ t("owner.tables.openMenu") }}
                </a>
              </Button>
              <Button
                size="sm"
                variant="outline"
                class="gap-1.5"
                :disabled="busyId === table.id"
                @click="regenerateQR(table)"
              >
                <RefreshCw class="h-3.5 w-3.5" />
                {{ t("owner.tables.regenerateQr") }}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                :disabled="busyId === table.id"
                @click="removeTable(table)"
              >
                <Trash2 class="h-3.5 w-3.5 text-destructive" />
              </Button>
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
  </div>
</template>
