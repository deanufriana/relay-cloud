<script setup lang="ts">
import { computed, inject, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { CreditCard, KeyRound, Percent, QrCode, Save, Store } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import Dialog from "@/components/ui/Dialog.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import BillingUpgradeCard from "@/components/app/BillingUpgradeCard.vue";
import { brand } from "@/config/brand";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { formatDateTime } from "@/lib/utils";
import type { LicenseStatusDTO, SettingsView } from "@/lib/types";

type SettingsTab = "general" | "tax" | "ordering" | "billing";
const VALID_TABS: SettingsTab[] = ["general", "tax", "ordering", "billing"];

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();
const refreshShellLicense = inject<(() => Promise<void>) | undefined>(
  "refreshOwnerLicense",
  undefined,
);

const isOwner = computed(() => auth.hasMinRole("owner"));
const isAllBranches = computed(
  () => auth.activeStoreId === "all" && auth.manageableStores.length > 1,
);

const activeTab = computed<SettingsTab>({
  get() {
    const raw = typeof route.query.tab === "string" ? route.query.tab : "general";
    return VALID_TABS.includes(raw as SettingsTab) ? (raw as SettingsTab) : "general";
  },
  set(tab) {
    void router.replace({ query: { ...route.query, tab } });
  },
});

const tabs = computed(() => [
  { id: "general" as const, label: t("owner.settings.tabs.general"), icon: Store },
  { id: "tax" as const, label: t("owner.settings.tabs.tax"), icon: Percent },
  { id: "ordering" as const, label: t("owner.settings.tabs.ordering"), icon: QrCode },
  { id: "billing" as const, label: t("owner.settings.tabs.billing"), icon: CreditCard },
]);

// Store settings state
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

// License state
const licenseStatus = ref<LicenseStatusDTO | null>(null);
const licenseLoading = ref(false);

const redeemOpen = ref(false);
const licenseKey = ref("");
const redeemBusy = ref(false);
const redeemError = ref("");

const revokeOpen = ref(false);
const revokeBusy = ref(false);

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

async function loadLicense() {
  licenseLoading.value = true;
  try {
    licenseStatus.value = await auth.api<LicenseStatusDTO>("/license/summary").catch(() => null);
  } finally {
    licenseLoading.value = false;
  }
}

async function onLicenseChanged() {
  await loadLicense();
  if (refreshShellLicense) {
    await refreshShellLicense();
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
  if (isAllBranches.value) return;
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

async function submitRedeem() {
  if (isAllBranches.value) return;
  const key = licenseKey.value.trim();
  if (!key) {
    redeemError.value = t("owner.branches.redeem.keyRequired");
    return;
  }
  redeemBusy.value = true;
  redeemError.value = "";
  try {
    const updated = await auth.api<LicenseStatusDTO>("/license/redeem", {
      method: "POST",
      body: { key },
    });
    licenseStatus.value = updated;
    redeemOpen.value = false;
    licenseKey.value = "";
    toast.success(t("owner.branches.redeem.success"));
    if (refreshShellLicense) {
      await refreshShellLicense();
    }
  } catch (err) {
    redeemError.value = err instanceof ApiError ? err.message : t("owner.branches.redeem.error");
  } finally {
    redeemBusy.value = false;
  }
}

async function confirmRevoke() {
  if (isAllBranches.value) return;
  revokeBusy.value = true;
  try {
    await auth.api("/license/revoke", { method: "POST" });
    revokeOpen.value = false;
    toast.success(t("owner.branches.revoke.success"));
    await onLicenseChanged();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.branches.revoke.error"));
  } finally {
    revokeBusy.value = false;
  }
}

watch(
  () => auth.activeStoreId,
  () => {
    void loadSettings();
    void loadLicense();
  },
  { immediate: true },
);
</script>

<template>
  <div class="flex flex-col gap-6 max-w-4xl">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("owner.settings.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("owner.settings.subtitle") }}
        </p>
      </div>
      <Button
        v-if="activeTab !== 'billing'"
        type="submit"
        form="store-settings-form"
        class="gap-1.5 self-start sm:self-auto"
        :disabled="saving || loading || isAllBranches"
      >
        <Save class="size-4" />
        {{ saving ? t("owner.settings.saving") : t("owner.settings.save") }}
      </Button>
    </div>

    <Alert v-if="isAllBranches" variant="default">
      {{ t("owner.settings.selectBranchAlert") }}
    </Alert>

    <Tabs v-model="activeTab">
      <TabsList>
        <TabsTrigger v-for="tab in tabs" :key="tab.id" :value="tab.id">
          <component :is="tab.icon" />
          {{ tab.label }}
        </TabsTrigger>
      </TabsList>

      <form
        v-show="activeTab !== 'billing'"
        id="store-settings-form"
        class="flex flex-col gap-6"
        @submit.prevent="saveSettings"
      >
        <Alert v-if="error" variant="destructive">
          {{ error }}
        </Alert>

        <!-- Tab: Profile & Receipt -->
        <TabsContent value="general" class="flex flex-col gap-6">
          <Card>
            <CardHeader>
              <CardTitle>{{ t("owner.settings.storeSection.title") }}</CardTitle>
            </CardHeader>
            <Separator />
            <CardContent class="flex flex-col gap-4">
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Field v-slot="{ id }" :label="t('owner.settings.storeSection.nameLabel')">
                  <Input :id="id" v-model="form.name" required />
                </Field>
                <Field v-slot="{ id }" :label="t('owner.settings.storeSection.timezoneLabel')">
                  <Select :id="id" v-model="form.timezone" class="w-full">
                    <option value="Asia/Jakarta">
                      {{ t("owner.settings.storeSection.tzWib") }}
                    </option>
                    <option value="Asia/Makassar">
                      {{ t("owner.settings.storeSection.tzWita") }}
                    </option>
                    <option value="Asia/Jayapura">
                      {{ t("owner.settings.storeSection.tzWit") }}
                    </option>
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
                <Field
                  v-slot="{ id }"
                  :label="t('owner.settings.storeSection.invoiceSeqWidthLabel')"
                >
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
              <div
                class="flex items-center justify-between rounded-sm bg-muted/40 px-3 py-2 text-xs"
              >
                <span class="text-muted-foreground">
                  {{ t("owner.settings.storeSection.previewLabel") }}
                  <strong class="font-mono text-foreground">{{ invoicePreview || "—" }}</strong>
                </span>
                <Button variant="link" size="inline" @click="refreshPreview">
                  {{ t("owner.settings.storeSection.refreshPreview") }}
                </Button>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>{{ t("owner.settings.receiptSection.title") }}</CardTitle>
            </CardHeader>
            <Separator />
            <CardContent class="grid grid-cols-1 gap-4 sm:grid-cols-2">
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
              <label class="flex items-center gap-2.5 text-sm text-foreground sm:col-span-2">
                <Checkbox v-model="form.autoPrint" />
                {{ t("owner.settings.receiptSection.autoPrintLabel") }}
              </label>
            </CardContent>
          </Card>
        </TabsContent>

        <!-- Tab: Tax & Rounding -->
        <TabsContent value="tax">
          <Card>
            <CardHeader>
              <CardTitle>{{ t("owner.settings.taxSection.title") }}</CardTitle>
            </CardHeader>
            <Separator />
            <CardContent class="grid grid-cols-1 gap-4 sm:grid-cols-2">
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
                  <option value="percent">
                    {{ t("owner.settings.taxSection.discountPercent") }}
                  </option>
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
            </CardContent>
          </Card>
        </TabsContent>

        <!-- Tab: QR Table Ordering -->
        <TabsContent value="ordering">
          <Card>
            <CardHeader>
              <CardTitle>{{ t("owner.settings.tableOrderingSection.title") }}</CardTitle>
              <CardDescription>
                {{ t("owner.settings.tableOrderingSection.subtitle") }}
              </CardDescription>
            </CardHeader>
            <Separator />
            <CardContent class="flex flex-col gap-5">
              <label class="flex items-start gap-2.5 text-sm text-foreground">
                <Checkbox v-model="form.tableOrderingEnabled" class="mt-0.5" />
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
            </CardContent>
          </Card>
        </TabsContent>
      </form>

      <!-- Tab: License & Plan -->
      <TabsContent value="billing" class="flex flex-col gap-6">
        <Card>
          <CardHeader class="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div class="flex flex-col gap-1">
              <div class="flex items-center gap-2 flex-wrap">
                <CardTitle>
                  {{ t("owner.settings.licenseSection.title") }}
                  <span
                    v-if="!isAllBranches && auth.activeStore?.name"
                    class="font-normal text-muted-foreground"
                  >
                    · {{ auth.activeStore.name }}
                  </span>
                </CardTitle>
                <StatusBadge
                  v-if="licenseStatus && !isAllBranches"
                  :status="
                    licenseStatus.perpetual ? 'perpetual' : String(licenseStatus.state ?? 'active')
                  "
                />
              </div>
              <CardDescription>
                {{ t("owner.settings.licenseSection.subtitle") }}
              </CardDescription>
            </div>

            <div class="flex flex-wrap items-center gap-2 shrink-0">
              <Button
                v-if="isOwner"
                variant="outline"
                size="sm"
                class="gap-1.5"
                :disabled="isAllBranches"
                @click="redeemOpen = true"
              >
                <KeyRound class="size-3.5" />
                {{ t("owner.settings.licenseSection.redeemButton") }}
              </Button>
              <a :href="`mailto:${brand.supportEmail}`">
                <Button variant="ghost" size="sm" class="sm:-mr-2.5">
                  {{ t("owner.settings.licenseSection.contactSales") }}
                </Button>
              </a>
            </div>
          </CardHeader>
          <Separator />

          <div v-if="licenseLoading" class="grid grid-cols-1 gap-4 p-5 sm:grid-cols-3">
            <Skeleton class="h-10" />
            <Skeleton class="h-10" />
            <Skeleton class="h-10" />
          </div>

          <div
            v-else-if="licenseStatus"
            class="grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-border"
          >
            <div class="p-5">
              <p class="text-xs text-muted-foreground">
                {{ t("owner.settings.licenseSection.currentPlan") }}
              </p>
              <p class="mt-1 font-semibold uppercase text-sm text-foreground">
                {{ licenseStatus.plan || "—" }} · {{ licenseStatus.mode || "online" }}
              </p>
            </div>
            <div class="p-5">
              <p class="text-xs text-muted-foreground">
                {{ t("owner.settings.licenseSection.deviceQuota") }}
              </p>
              <p class="mt-1 font-mono text-sm font-semibold tabular-nums text-foreground">
                {{ licenseStatus.activeSeats ?? 0 }} / {{ licenseStatus.deviceSeats ?? "—" }}
              </p>
            </div>
            <div class="p-5">
              <p class="text-xs text-muted-foreground">
                {{ t("owner.settings.licenseSection.validUntil") }}
              </p>
              <p class="mt-1 text-sm font-medium text-foreground">
                {{
                  licenseStatus.perpetual
                    ? t("owner.settings.licenseSection.perpetual")
                    : licenseStatus.expiresAt
                      ? formatDateTime(licenseStatus.expiresAt)
                      : "—"
                }}
              </p>
              <p
                v-if="
                  !licenseStatus.perpetual &&
                  typeof licenseStatus.daysRemaining === 'number' &&
                  licenseStatus.daysRemaining >= 0
                "
                class="mt-0.5 font-mono text-xs text-muted-foreground"
              >
                {{
                  t("owner.settings.licenseSection.daysRemaining", {
                    days: licenseStatus.daysRemaining,
                  })
                }}
              </p>
            </div>
          </div>

          <CardFooter
            v-if="!isOwner || (isOwner && licenseStatus && licenseStatus.state !== 'revoked')"
            class="justify-between gap-3"
          >
            <p v-if="!isOwner" class="text-xs text-muted-foreground">
              {{ t("owner.settings.licenseSection.ownerOnlyNote") }}
            </p>
            <span v-else />
            <Button
              v-if="isOwner && licenseStatus && licenseStatus.state !== 'revoked'"
              variant="ghost"
              size="sm"
              class="text-destructive hover:text-destructive"
              :disabled="isAllBranches"
              @click="revokeOpen = true"
            >
              {{ t("owner.settings.licenseSection.revokeButton") }}
            </Button>
          </CardFooter>
        </Card>

        <BillingUpgradeCard @paid="onLicenseChanged" />
      </TabsContent>
    </Tabs>

    <!-- Redeem Dialog -->
    <Dialog
      :open="redeemOpen"
      :title="t('owner.branches.redeem.title')"
      @update:open="redeemOpen = $event"
    >
      <form class="flex flex-col gap-4" @submit.prevent="submitRedeem">
        <p class="text-xs text-muted-foreground">
          {{ t("owner.branches.redeem.descriptionPrefix") }}
          <span class="font-mono">RLY-DEMO-2026</span
          >{{ t("owner.branches.redeem.descriptionSuffix") }}
        </p>
        <Alert v-if="redeemError" variant="destructive">
          {{ redeemError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('owner.branches.redeem.keyLabel')">
          <Input
            :id="id"
            v-model="licenseKey"
            :placeholder="t('owner.branches.redeem.keyPlaceholder')"
            class="font-mono uppercase"
            required
          />
        </Field>
        <div class="flex justify-end gap-2">
          <Button type="button" variant="outline" @click="redeemOpen = false">
            {{ t("owner.branches.redeem.cancel") }}
          </Button>
          <Button type="submit" :disabled="redeemBusy">
            {{
              redeemBusy ? t("owner.branches.redeem.verifying") : t("owner.branches.redeem.submit")
            }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Revoke Confirm -->
    <Dialog
      :open="revokeOpen"
      :title="t('owner.branches.revoke.title')"
      :description="t('owner.branches.revoke.description')"
      @update:open="revokeOpen = $event"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="revokeOpen = false">
          {{ t("owner.branches.revoke.cancel") }}
        </Button>
        <Button type="button" variant="destructive" :disabled="revokeBusy" @click="confirmRevoke">
          {{
            revokeBusy ? t("owner.branches.revoke.processing") : t("owner.branches.revoke.confirm")
          }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
