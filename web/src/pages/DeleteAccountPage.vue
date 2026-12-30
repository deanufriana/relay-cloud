<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { Trash2, Mail, ArrowRight } from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import { brand } from "@/config/brand";
import { localizePath, type AppLocale } from "@/i18n";

const { locale } = useI18n();
const isEn = computed(() => locale.value === "en");
const activeLocale = computed<AppLocale>(() => (isEn.value ? "en" : "id"));
const lp = (path: string) => localizePath(path, activeLocale.value);

const mailtoHref = computed(() => {
  const subject = isEn.value
    ? `Account Deletion Request - ${brand.name}`
    : `Permintaan Hapus Akun - ${brand.name}`;
  const body = isEn.value
    ? [
        `Hello ${brand.name} Support,`,
        "",
        "I would like to request permanent deletion of my account and associated cloud data.",
        "",
        "- Registered Email / Google Account:",
        "- Store Name (if any):",
        "- Reason (optional):",
      ].join("\n")
    : [
        `Halo Tim Support ${brand.name},`,
        "",
        "Saya ingin mengajukan penghapusan permanen akun saya beserta data cloud terkait.",
        "",
        "- Email Terdaftar / Akun Google:",
        "- Nama Toko (jika ada):",
        "- Alasan (opsional):",
      ].join("\n");
  return `mailto:${brand.supportEmail}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
});

const steps = computed(() =>
  isEn.value
    ? [
        `Send an email to ${brand.supportEmail} using the button below from your registered email address (or state the email/Google account linked to ${brand.name}).`,
        "Include your store name (if applicable) so we can verify ownership and locate your records.",
        "Our team will verify the request and permanently delete your account and associated cloud data within 7 business days.",
        "We will send a confirmation email once deletion is complete.",
      ]
    : [
        `Kirim email ke ${brand.supportEmail} melalui tombol di bawah dari alamat email yang terdaftar (atau sebutkan email/akun Google yang terhubung ke ${brand.name}).`,
        "Sertakan nama toko Anda (jika ada) agar kami dapat memverifikasi kepemilikan dan menemukan data Anda.",
        "Tim kami akan memverifikasi permintaan dan menghapus akun beserta data cloud terkait secara permanen dalam waktu maksimal 7 hari kerja.",
        "Kami akan mengirimkan email konfirmasi setelah penghapusan selesai.",
      ],
);

const deletedItems = computed(() =>
  isEn.value
    ? [
        "Your user account, profile details, and sign-in credentials",
        "Synced store profile, catalog, tables, and staff records associated exclusively with your account",
        "Active sessions and authentication tokens",
      ]
    : [
        "Akun pengguna, detail profil, dan kredensial masuk Anda",
        "Profil toko, katalog, meja, dan data staf yang tersinkron dan hanya terhubung ke akun Anda",
        "Sesi aktif dan token autentikasi",
      ],
);

const retainedItems = computed(() =>
  isEn.value
    ? [
        "Minimal billing, invoice, or security audit records strictly required to be kept by applicable law or tax regulations (retained only for the legally required period).",
        "Offline data stored locally on your own device is controlled by you — uninstalling the app or clearing app storage removes it from that device.",
      ]
    : [
        "Catatan penagihan, faktur, atau log audit keamanan minimal yang wajib disimpan sesuai hukum atau ketentuan pajak yang berlaku (hanya selama periode wajib).",
        "Data offline yang tersimpan secara lokal di perangkat Anda dikelola oleh Anda — menghapus aplikasi atau membersihkan penyimpanan aplikasi akan menghapus data dari perangkat tersebut.",
      ],
);
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-10">
        <header class="space-y-3 border-b border-border pb-8">
          <div
            class="inline-flex items-center gap-2 rounded-full border border-destructive/20 bg-destructive/5 px-3 py-1 text-xs font-medium text-destructive"
          >
            <Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ isEn ? "Data & Account Control" : "Kontrol Akun & Data" }}</span>
          </div>
          <h1 class="text-3xl md:text-4xl font-bold tracking-tight text-foreground">
            {{ isEn ? "Delete Your Account & Data" : "Hapus Akun & Data Anda" }}
          </h1>
          <p class="text-base text-muted-foreground leading-relaxed">
            {{
              isEn
                ? `You can request permanent deletion of your ${brand.name} account and associated cloud data at any time.`
                : `Anda dapat mengajukan penghapusan permanen akun ${brand.name} beserta data cloud terkait kapan saja.`
            }}
          </p>
        </header>

        <div class="rounded-xl border border-border bg-surface-subtle p-6 space-y-4">
          <h2 class="text-lg font-semibold text-foreground">
            {{ isEn ? "How to Request Deletion" : "Cara Mengajukan Penghapusan" }}
          </h2>
          <ol class="space-y-3 text-sm text-muted-foreground leading-relaxed list-decimal pl-5">
            <li v-for="(step, idx) in steps" :key="idx">{{ step }}</li>
          </ol>
          <div class="pt-2 flex flex-wrap gap-3">
            <a :href="mailtoHref">
              <Button variant="destructive">
                <Mail class="h-4 w-4 mr-2" aria-hidden="true" />
                {{ isEn ? "Email Deletion Request" : "Kirim Permintaan via Email" }}
              </Button>
            </a>
            <RouterLink :to="lp('/privacy')">
              <Button variant="outline">
                {{ isEn ? "Read Privacy Policy" : "Baca Kebijakan Privasi" }}
                <ArrowRight class="h-4 w-4 ml-2" aria-hidden="true" />
              </Button>
            </RouterLink>
          </div>
        </div>

        <div class="grid gap-6 md:grid-cols-2">
          <section class="rounded-xl border border-border p-6 space-y-3">
            <h2 class="text-base font-semibold text-foreground">
              {{ isEn ? "What Gets Deleted" : "Data yang Dihapus" }}
            </h2>
            <ul class="space-y-2 text-sm text-muted-foreground leading-relaxed list-disc pl-5">
              <li v-for="(item, idx) in deletedItems" :key="idx">{{ item }}</li>
            </ul>
          </section>

          <section class="rounded-xl border border-border p-6 space-y-3">
            <h2 class="text-base font-semibold text-foreground">
              {{ isEn ? "What May Be Retained" : "Data yang Mungkin Disimpan" }}
            </h2>
            <ul class="space-y-2 text-sm text-muted-foreground leading-relaxed list-disc pl-5">
              <li v-for="(item, idx) in retainedItems" :key="idx">{{ item }}</li>
            </ul>
          </section>
        </div>

        <p class="text-xs text-muted-foreground text-center">
          {{
            isEn
              ? `Direct email: ${brand.supportEmail} · App: ${brand.name}`
              : `Email langsung: ${brand.supportEmail} · Aplikasi: ${brand.name}`
          }}
        </p>
      </div>
    </section>
  </MarketingLayout>
</template>
