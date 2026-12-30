<script setup lang="ts">
import { reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Save } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import type { SettingsView } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();

const loading = ref(false);
const saving = ref(false);
const error = ref("");
const invoicePreview = ref("");

const form = reactive({
  name: "",
  address: "",
  phone: "",
  whatsapp: "",
  npwp: "",
  timezone: "Asia/Jakarta",
  invoiceFormat: "INV-{YYYY}{MM}-{SEQ}",
  invoiceSeqWidth: 4,
  taxRate: "0",
  priceRounding: 0,
  maxDiscount: "",
  discountType: "percent",
  autoPrint: true,
  footerNote: "",
  paperSize: "58mm",
  margin: 2,
  maxOfflineDays: 7,
  staleAfterHours: 24,
  onExceed: "warn",
  tableOrderingEnabled: false,
  storeSlug: "",
});

function hydrate(s: SettingsView) {
  form.name = s.store.name;
  form.address = s.store.address;
  form.phone = s.store.phone;
  form.whatsapp = s.store.whatsapp;
  form.npwp = s.store.npwp;
  form.timezone = s.store.timezone;
  form.invoiceFormat = s.store.invoiceFormat;
  form.invoiceSeqWidth = s.store.invoiceSeqWidth;
  form.taxRate = s.tax.taxRate;
  form.priceRounding = s.tax.priceRounding;
  form.maxDiscount = s.tax.maxDiscount !== null ? String(s.tax.maxDiscount) : "";
  form.discountType = s.tax.discountType || "percent";
  form.autoPrint = s.receipt.autoPrint;
  form.footerNote = s.receipt.footerNote;
  form.paperSize = s.printer.paperSize || "58mm";
  form.margin = s.printer.margin;
  form.maxOfflineDays = s.offline.maxOfflineDays;
  form.staleAfterHours = s.offline.staleAfterHours;
  form.onExceed = s.offline.onExceed || "warn";
  form.tableOrderingEnabled = s.tableOrdering?.enabled ?? false;
  form.storeSlug = s.tableOrdering?.slug ?? "";
}

async function loadSettings() {
  loading.value = true;
  error.value = "";
  try {
    const res = await auth.api<SettingsView>("/settings");
    hydrate(res);
    await refreshPreview();
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.settings.loadError");
  } finally {
    loading.value = false;
  }
}

async function refreshPreview() {
  const storeId = auth.activeStore?.id ?? auth.accessibleStores[0]?.id;
  if (!storeId) return;
  try {
    const res = await auth.api<{ preview?: string }>(`/stores/${storeId}/invoice-format/preview`, {
      method: "POST",
      body: {
        invoiceFormat: form.invoiceFormat,
        invoiceSeqWidth: Number(form.invoiceSeqWidth || 4),
      },
    });
    invoicePreview.value = res.preview ?? "";
  } catch {
    invoicePreview.value = "";
  }
}

async function saveSettings() {
  saving.value = true;
  error.value = "";
  try {
    const updated = await auth.api<SettingsView>("/settings", {
      method: "PATCH",
      body: {
        name: form.name.trim(),
        address: form.address.trim(),
        phone: form.phone.trim(),
        whatsapp: form.whatsapp.trim(),
        npwp: form.npwp.trim(),
        timezone: form.timezone,
        invoiceFormat: form.invoiceFormat.trim(),
        invoiceSeqWidth: Number(form.invoiceSeqWidth || 4),
        taxRate: form.taxRate.trim() || "0",
        priceRounding: Number(form.priceRounding || 0),
        maxDiscount: form.maxDiscount === "" ? null : Number(form.maxDiscount),
        discountType: form.discountType,
        autoPrint: form.autoPrint,
        footerNote: form.footerNote,
        paperSize: form.paperSize,
        margin: Number(form.margin || 0),
        maxOfflineDays: Number(form.maxOfflineDays || 7),
        staleAfterHours: Number(form.staleAfterHours || 24),
        onExceed: form.onExceed,
        tableOrderingEnabled: form.tableOrderingEnabled,
        storeSlug: form.storeSlug.trim().toLowerCase(),
      },
    });
    hydrate(updated);
    const activeStoreId = auth.activeStore?.id ?? auth.accessibleStores[0]?.id;
    if (activeStoreId) {
      auth.updateStore(activeStoreId, {
        name: updated.store.name,
        timezone: updated.store.timezone,
      });
    }
    toast.success(t("owner.settings.saveSuccess"));
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.settings.saveError");
  } finally {
    saving.value = false;
  }
}

watch(() => auth.activeStoreId, loadSettings, { immediate: true });
</script>

<template>
  <form class="space-y-6 max-w-4xl" @submit.prevent="saveSettings">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("owner.settings.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("owner.settings.subtitle") }}
        </p>
      </div>
      <Button type="submit" class="gap-1.5" :disabled="saving || loading">
        <Save class="h-4 w-4" />
        {{ saving ? t("owner.settings.saving") : t("owner.settings.save") }}
      </Button>
    </div>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <!-- Store & Invoice -->
    <section class="rounded-lg border border-border bg-card shadow-2xs p-6 space-y-4">
      <h2 class="font-semibold text-foreground border-b border-border pb-3">
        {{ t("owner.settings.storeSection.title") }}
      </h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <Field v-slot="{ id }" :label="t('owner.settings.storeSection.nameLabel')">
          <Input :id="id" v-model="form.name" required />
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.storeSection.timezoneLabel')">
          <Select :id="id" v-model="form.timezone" class="w-full">
            <option value="Asia/Jakarta">{{ t("owner.settings.storeSection.tzWib") }}</option>
            <option value="Asia/Makassar">{{ t("owner.settings.storeSection.tzWita") }}</option>
            <option value="Asia/Jayapura">{{ t("owner.settings.storeSection.tzWit") }}</option>
          </Select>
        </Field>
        <Field
          v-slot="{ id }"
          :label="t('owner.settings.storeSection.addressLabel')"
          class="sm:col-span-2"
        >
          <Input :id="id" v-model="form.address" />
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.storeSection.phoneLabel')">
          <Input :id="id" v-model="form.phone" />
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.storeSection.npwpLabel')">
          <Input :id="id" v-model="form.npwp" />
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.storeSection.invoiceFormatLabel')">
          <Input :id="id" v-model="form.invoiceFormat" @blur="refreshPreview" />
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.storeSection.invoiceSeqWidthLabel')">
          <Input
            :id="id"
            v-model.number="form.invoiceSeqWidth"
            type="number"
            min="2"
            max="8"
            @blur="refreshPreview"
          />
        </Field>
      </div>
      <div class="flex items-center justify-between rounded-sm bg-muted/40 px-3 py-2 text-xs">
        <span class="text-muted-foreground">
          {{ t("owner.settings.storeSection.previewLabel") }}
          <strong class="font-mono text-foreground">{{ invoicePreview || "—" }}</strong>
        </span>
        <Button variant="link" size="inline" @click="refreshPreview">
          {{ t("owner.settings.storeSection.refreshPreview") }}
        </Button>
      </div>
    </section>

    <!-- Tax & Rounding -->
    <section class="rounded-lg border border-border bg-card shadow-2xs p-6 space-y-4">
      <h2 class="font-semibold text-foreground border-b border-border pb-3">
        {{ t("owner.settings.taxSection.title") }}
      </h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <Field v-slot="{ id }" :label="t('owner.settings.taxSection.taxRateLabel')">
          <Input :id="id" v-model="form.taxRate" placeholder="0.1100" class="font-mono" />
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.taxSection.roundingLabel')">
          <Select :id="id" v-model.number="form.priceRounding" class="w-full">
            <option :value="0">{{ t("owner.settings.taxSection.roundingNone") }}</option>
            <option :value="10">{{ t("owner.settings.taxSection.rounding10") }}</option>
            <option :value="50">{{ t("owner.settings.taxSection.rounding50") }}</option>
            <option :value="100">{{ t("owner.settings.taxSection.rounding100") }}</option>
            <option :value="1000">{{ t("owner.settings.taxSection.rounding1000") }}</option>
          </Select>
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.taxSection.discountTypeLabel')">
          <Select :id="id" v-model="form.discountType" class="w-full">
            <option value="percent">{{ t("owner.settings.taxSection.discountPercent") }}</option>
            <option value="fixed">{{ t("owner.settings.taxSection.discountFixed") }}</option>
          </Select>
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.taxSection.maxDiscountLabel')">
          <Input
            :id="id"
            v-model="form.maxDiscount"
            type="number"
            min="0"
            :placeholder="t('owner.settings.taxSection.maxDiscountPlaceholder')"
          />
        </Field>
      </div>
    </section>

    <!-- Receipt & Printer -->
    <section class="rounded-lg border border-border bg-card shadow-2xs p-6 space-y-4">
      <h2 class="font-semibold text-foreground border-b border-border pb-3">
        {{ t("owner.settings.receiptSection.title") }}
      </h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <Field v-slot="{ id }" :label="t('owner.settings.receiptSection.paperSizeLabel')">
          <Select :id="id" v-model="form.paperSize" class="w-full">
            <option value="58mm">58mm</option>
            <option value="80mm">80mm</option>
          </Select>
        </Field>
        <Field v-slot="{ id }" :label="t('owner.settings.receiptSection.marginLabel')">
          <Input :id="id" v-model.number="form.margin" type="number" min="0" max="20" />
        </Field>
        <Field
          v-slot="{ id }"
          :label="t('owner.settings.receiptSection.footerNoteLabel')"
          class="sm:col-span-2"
        >
          <Input :id="id" v-model="form.footerNote" />
        </Field>
        <label class="flex items-center gap-2 text-sm text-foreground sm:col-span-2">
          <input
            v-model="form.autoPrint"
            type="checkbox"
            class="h-4 w-4 rounded-sm border-border"
          />
          {{ t("owner.settings.receiptSection.autoPrintLabel") }}
        </label>
      </div>
    </section>

    <!-- QR Table Ordering & Custom Subdomain (Online Mode) -->
    <section class="rounded-lg border border-border bg-card shadow-2xs p-6 space-y-4">
      <div class="border-b border-border pb-3">
        <h2 class="font-semibold text-foreground">
          {{ t("owner.settings.tableOrderingSection.title") }}
        </h2>
        <p class="mt-0.5 text-xs text-muted-foreground">
          {{ t("owner.settings.tableOrderingSection.subtitle") }}
        </p>
      </div>

      <label class="flex items-start gap-2.5 text-sm text-foreground">
        <input
          v-model="form.tableOrderingEnabled"
          type="checkbox"
          class="mt-0.5 h-4 w-4 rounded-sm border-border"
        />
        <span>
          <span class="font-medium">{{
            t("owner.settings.tableOrderingSection.enableLabel")
          }}</span>
          <span class="block text-xs text-muted-foreground">
            {{ t("owner.settings.tableOrderingSection.enableHint") }}
          </span>
        </span>
      </label>

      <Field
        v-slot="{ id }"
        :label="t('owner.settings.tableOrderingSection.slugLabel')"
        :hint="t('owner.settings.tableOrderingSection.slugHint')"
      >
        <div class="flex items-center gap-2">
          <Input
            :id="id"
            v-model="form.storeSlug"
            :placeholder="t('owner.settings.tableOrderingSection.slugPlaceholder')"
            maxlength="32"
            class="max-w-xs"
          />
          <span class="text-sm text-muted-foreground">.tunaique.app</span>
        </div>
        <p v-if="form.storeSlug.trim()" class="mt-1 font-mono text-xs text-primary">
          https://{{ form.storeSlug.trim().toLowerCase() }}.tunaique.app
        </p>
      </Field>
    </section>
  </form>
</template>
