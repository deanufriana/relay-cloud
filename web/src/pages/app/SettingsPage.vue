<script setup lang="ts">
import { reactive, ref, watch } from "vue";
import { Save } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import type { SettingsView } from "@/lib/types";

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
}

async function loadSettings() {
  loading.value = true;
  error.value = "";
  try {
    const res = await auth.api<SettingsView>("/settings");
    hydrate(res);
    await refreshPreview();
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "Gagal memuat pengaturan.";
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
      },
    });
    hydrate(updated);
    toast.success("Pengaturan toko berhasil disimpan.");
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "Gagal menyimpan pengaturan.";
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
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Pengaturan Toko</h1>
        <p class="text-sm text-muted-foreground">
          Atur profil cabang, format invoice, pajak, pembulatan, serta konfigurasi struk dan
          printer.
        </p>
      </div>
      <Button type="submit" class="gap-1.5" :disabled="saving || loading">
        <Save class="h-4 w-4" />
        {{ saving ? "Menyimpan..." : "Simpan Pengaturan" }}
      </Button>
    </div>

    <div
      v-if="error"
      role="alert"
      class="rounded-sm border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
    >
      {{ error }}
    </div>

    <!-- Store & Invoice -->
    <section class="rounded-lg border border-border bg-card p-6 space-y-4">
      <h2 class="font-semibold text-foreground border-b border-border pb-3">
        Profil Toko &amp; Invoice
      </h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <label for="st-name" class="text-xs font-medium text-foreground">Nama Toko</label>
          <Input id="st-name" v-model="form.name" required />
        </div>
        <div class="space-y-1.5">
          <label for="st-tz" class="text-xs font-medium text-foreground">Zona Waktu</label>
          <select
            id="st-tz"
            v-model="form.timezone"
            class="h-10 w-full rounded-sm border border-border bg-background px-3 text-sm text-foreground"
          >
            <option value="Asia/Jakarta">Asia/Jakarta (WIB)</option>
            <option value="Asia/Makassar">Asia/Makassar (WITA)</option>
            <option value="Asia/Jayapura">Asia/Jayapura (WIT)</option>
          </select>
        </div>
        <div class="space-y-1.5 sm:col-span-2">
          <label for="st-addr" class="text-xs font-medium text-foreground">Alamat</label>
          <Input id="st-addr" v-model="form.address" />
        </div>
        <div class="space-y-1.5">
          <label for="st-phone" class="text-xs font-medium text-foreground">Telepon</label>
          <Input id="st-phone" v-model="form.phone" />
        </div>
        <div class="space-y-1.5">
          <label for="st-npwp" class="text-xs font-medium text-foreground">NPWP</label>
          <Input id="st-npwp" v-model="form.npwp" />
        </div>
        <div class="space-y-1.5">
          <label for="st-inv" class="text-xs font-medium text-foreground">Format Invoice</label>
          <Input id="st-inv" v-model="form.invoiceFormat" @blur="refreshPreview" />
        </div>
        <div class="space-y-1.5">
          <label for="st-seq" class="text-xs font-medium text-foreground"
            >Lebar Urutan ({SEQ})</label
          >
          <Input
            id="st-seq"
            v-model.number="form.invoiceSeqWidth"
            type="number"
            min="2"
            max="8"
            @blur="refreshPreview"
          />
        </div>
      </div>
      <div class="flex items-center justify-between rounded-sm bg-muted/40 px-3 py-2 text-xs">
        <span class="text-muted-foreground">
          Pratinjau nomor:
          <strong class="font-mono text-foreground">{{ invoicePreview || "—" }}</strong>
        </span>
        <button type="button" class="text-primary hover:underline" @click="refreshPreview">
          Perbarui Pratinjau
        </button>
      </div>
    </section>

    <!-- Tax & Rounding -->
    <section class="rounded-lg border border-border bg-card p-6 space-y-4">
      <h2 class="font-semibold text-foreground border-b border-border pb-3">
        Pajak &amp; Pembulatan
      </h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <label for="st-tax" class="text-xs font-medium text-foreground">
            Tarif Pajak (desimal, isi 0 untuk non-pajak)
          </label>
          <Input id="st-tax" v-model="form.taxRate" placeholder="0.1100" class="font-mono" />
        </div>
        <div class="space-y-1.5">
          <label for="st-round" class="text-xs font-medium text-foreground"
            >Pembulatan Harga (Ke Bawah)</label
          >
          <select
            id="st-round"
            v-model.number="form.priceRounding"
            class="h-10 w-full rounded-sm border border-border bg-background px-3 text-sm text-foreground"
          >
            <option :value="0">Tanpa pembulatan (0)</option>
            <option :value="10">Kelipatan Rp 10</option>
            <option :value="50">Kelipatan Rp 50</option>
            <option :value="100">Kelipatan Rp 100</option>
            <option :value="1000">Kelipatan Rp 1.000</option>
          </select>
        </div>
        <div class="space-y-1.5">
          <label for="st-disc-type" class="text-xs font-medium text-foreground"
            >Tipe Diskon Default</label
          >
          <select
            id="st-disc-type"
            v-model="form.discountType"
            class="h-10 w-full rounded-sm border border-border bg-background px-3 text-sm text-foreground"
          >
            <option value="percent">Persen (%)</option>
            <option value="fixed">Nominal (Rp)</option>
          </select>
        </div>
        <div class="space-y-1.5">
          <label for="st-max-disc" class="text-xs font-medium text-foreground"
            >Batas Maksimal Diskon (Rp)</label
          >
          <Input
            id="st-max-disc"
            v-model="form.maxDiscount"
            type="number"
            min="0"
            placeholder="Tanpa batas"
          />
        </div>
      </div>
    </section>

    <!-- Receipt & Printer -->
    <section class="rounded-lg border border-border bg-card p-6 space-y-4">
      <h2 class="font-semibold text-foreground border-b border-border pb-3">
        Struk &amp; Printer Thermal
      </h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <label for="st-paper" class="text-xs font-medium text-foreground">Ukuran Kertas</label>
          <select
            id="st-paper"
            v-model="form.paperSize"
            class="h-10 w-full rounded-sm border border-border bg-background px-3 text-sm text-foreground"
          >
            <option value="58mm">58mm</option>
            <option value="80mm">80mm</option>
          </select>
        </div>
        <div class="space-y-1.5">
          <label for="st-margin" class="text-xs font-medium text-foreground">Margin (mm)</label>
          <Input id="st-margin" v-model.number="form.margin" type="number" min="0" max="20" />
        </div>
        <div class="space-y-1.5 sm:col-span-2">
          <label for="st-footer" class="text-xs font-medium text-foreground"
            >Catatan Kaki Struk</label
          >
          <Input id="st-footer" v-model="form.footerNote" />
        </div>
        <label class="flex items-center gap-2 text-sm text-foreground sm:col-span-2">
          <input
            v-model="form.autoPrint"
            type="checkbox"
            class="h-4 w-4 rounded-sm border-border"
          />
          Cetak struk otomatis setelah pembayaran selesai
        </label>
      </div>
    </section>
  </form>
</template>
