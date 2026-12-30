<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { ShieldCheck, Mail } from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import { brand } from "@/config/brand";
import { localizePath, type AppLocale } from "@/i18n";

const { locale } = useI18n();
const isEn = computed(() => locale.value === "en");
const activeLocale = computed<AppLocale>(() => (isEn.value ? "en" : "id"));
const lp = (path: string) => localizePath(path, activeLocale.value);

const lastUpdated = computed(() => (isEn.value ? "December 30, 2026" : "30 Desember 2026"));

const sections = computed(() =>
  isEn.value
    ? [
        {
          id: "collect",
          title: "1. Information We Collect",
          items: [
            "Account information: name, email address, username, phone/WhatsApp number, and authentication identifiers when you sign up or sign in with Google.",
            "Store and business data: store name, branch details, product catalog, inventory, tables, staff accounts, and point-of-sale (POS) transaction records you choose to sync to the cloud.",
            "Device and technical data: app version, operating system, basic diagnostic logs, and network status needed to keep sync, licensing, and security working.",
            "Offline-only data: when using Tunaique in offline mode, your store and transaction data stays stored locally on your device.",
          ],
        },
        {
          id: "use",
          title: "2. How We Use Your Information",
          items: [
            "To provide, operate, and maintain the Tunaique POS app and web console.",
            "To authenticate your account, manage team access, and validate licenses or subscriptions.",
            "To synchronize store data across devices and branches when cloud sync is enabled.",
            "To respond to support requests, prevent abuse, and improve app reliability.",
          ],
        },
        {
          id: "sharing",
          title: "3. Data Sharing & Third Parties",
          items: [
            "We do not sell your personal data or store transaction data to third parties.",
            "We use trusted infrastructure and authentication providers (such as Google Sign-In and cloud hosting) strictly to operate the service.",
            "We may disclose information if required by applicable law or valid legal process.",
          ],
        },
        {
          id: "storage",
          title: "4. Storage, Security & Retention",
          items: [
            "Data transmitted between the Tunaique app and our servers is encrypted using HTTPS/TLS.",
            "We retain your account and synced store data for as long as your account remains active or as needed to provide the service and comply with legal obligations.",
            "You can request export or deletion of your account and associated cloud data at any time.",
          ],
        },
        {
          id: "rights",
          title: "5. Your Rights & Account Deletion",
          items: [
            "You may access, update, or correct your profile and store information through the Tunaique app or web console.",
            "You may request deletion of your account and personal data via our Account Deletion page or by emailing our support team.",
          ],
        },
        {
          id: "children",
          title: "6. Children's Privacy",
          items: [
            "Tunaique is a business point-of-sale application and is not intended for children under 13. We do not knowingly collect personal information from children.",
          ],
        },
        {
          id: "changes",
          title: "7. Changes to This Policy",
          items: [
            "We may update this Privacy Policy from time to time. Changes will be posted on this page with an updated effective date.",
          ],
        },
      ]
    : [
        {
          id: "collect",
          title: "1. Informasi yang Kami Kumpulkan",
          items: [
            "Informasi akun: nama, alamat email, username, nomor telepon/WhatsApp, serta pengenal autentikasi saat Anda mendaftar atau masuk dengan Google.",
            "Data toko dan bisnis: nama toko, detail cabang, katalog produk, stok, meja, akun staf, dan catatan transaksi kasir (POS) yang Anda pilih untuk disinkronkan ke cloud.",
            "Data perangkat dan teknis: versi aplikasi, sistem operasi, log diagnostik dasar, dan status jaringan untuk menjaga fungsi sinkronisasi, lisensi, dan keamanan.",
            "Data mode offline: saat menggunakan Tunaique secara offline, data toko dan transaksi Anda disimpan secara lokal di perangkat Anda.",
          ],
        },
        {
          id: "use",
          title: "2. Cara Kami Menggunakan Informasi",
          items: [
            "Menyediakan, mengoperasikan, dan memelihara aplikasi kasir Tunaique serta web console.",
            "Mengautentikasi akun Anda, mengelola akses tim, dan memvalidasi lisensi atau langganan.",
            "Menyinkronkan data toko antar perangkat dan cabang saat fitur cloud sync aktif.",
            "Menanggapi permintaan dukungan, mencegah penyalahgunaan, dan meningkatkan keandalan aplikasi.",
          ],
        },
        {
          id: "sharing",
          title: "3. Pembagian Data & Pihak Ketiga",
          items: [
            "Kami tidak menjual data pribadi maupun data transaksi toko Anda kepada pihak ketiga.",
            "Kami menggunakan penyedia infrastruktur dan autentikasi tepercaya (seperti Google Sign-In dan hosting cloud) semata-mata untuk mengoperasikan layanan.",
            "Kami dapat mengungkapkan informasi apabila diwajibkan oleh hukum yang berlaku atau proses hukum yang sah.",
          ],
        },
        {
          id: "storage",
          title: "4. Penyimpanan, Keamanan & Retensi",
          items: [
            "Data yang dikirim antara aplikasi Tunaique dan server kami dienkripsi menggunakan HTTPS/TLS.",
            "Kami menyimpan data akun dan data toko yang disinkronkan selama akun Anda aktif atau selama diperlukan untuk menyediakan layanan dan memenuhi kewajiban hukum.",
            "Anda dapat meminta penghapusan akun beserta data cloud terkait kapan saja.",
          ],
        },
        {
          id: "rights",
          title: "5. Hak Anda & Penghapusan Akun",
          items: [
            "Anda dapat mengakses, memperbarui, atau memperbaiki informasi profil dan toko melalui aplikasi Tunaique atau web console.",
            "Anda dapat meminta penghapusan akun dan data pribadi melalui halaman Penghapusan Akun kami atau dengan mengirim email ke tim dukungan.",
          ],
        },
        {
          id: "children",
          title: "6. Privasi Anak",
          items: [
            "Tunaique adalah aplikasi kasir bisnis dan tidak ditujukan untuk anak di bawah usia 13 tahun. Kami tidak secara sengaja mengumpulkan informasi pribadi dari anak-anak.",
          ],
        },
        {
          id: "changes",
          title: "7. Perubahan Kebijakan",
          items: [
            "Kami dapat memperbarui Kebijakan Privasi ini dari waktu ke waktu. Perubahan akan dipublikasikan di halaman ini beserta tanggal pembaruan terbaru.",
          ],
        },
      ],
);
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-10">
        <header class="space-y-3 border-b border-border pb-8">
          <div
            class="inline-flex items-center gap-2 rounded-full border border-border bg-surface-subtle px-3 py-1 text-xs font-medium text-muted-foreground"
          >
            <ShieldCheck class="h-3.5 w-3.5 text-primary" aria-hidden="true" />
            <span>{{ isEn ? "Legal & Privacy" : "Legal & Privasi" }}</span>
          </div>
          <h1 class="text-3xl md:text-4xl font-bold tracking-tight text-foreground">
            {{ isEn ? "Privacy Policy" : "Kebijakan Privasi" }}
          </h1>
          <p class="text-sm text-muted-foreground">
            {{
              isEn
                ? `Effective date: ${lastUpdated} · Applies to the ${brand.name} Android/Desktop apps and web console (${brand.domain}).`
                : `Berlaku sejak: ${lastUpdated} · Berlaku untuk aplikasi Android/Desktop ${brand.name} dan web console (${brand.domain}).`
            }}
          </p>
          <p class="text-base text-muted-foreground leading-relaxed pt-1">
            {{
              isEn
                ? `${brand.name} respects your privacy. This policy explains what information we collect, how we use it, and how you can control or delete your data.`
                : `${brand.name} menghormati privasi Anda. Kebijakan ini menjelaskan informasi apa yang kami kumpulkan, bagaimana kami menggunakannya, dan bagaimana Anda dapat mengelola atau menghapus data Anda.`
            }}
          </p>
        </header>

        <div class="space-y-8">
          <section v-for="section in sections" :key="section.id" :id="section.id" class="space-y-3">
            <h2 class="text-lg font-semibold text-foreground">{{ section.title }}</h2>
            <ul class="space-y-2 text-sm text-muted-foreground leading-relaxed list-disc pl-5">
              <li v-for="(item, idx) in section.items" :key="idx">{{ item }}</li>
            </ul>
          </section>
        </div>

        <div class="rounded-xl border border-border bg-surface-subtle p-6 space-y-4">
          <div class="space-y-1">
            <h2 class="text-base font-semibold text-foreground">
              {{ isEn ? "Contact & Data Requests" : "Kontak & Permintaan Data" }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{
                isEn
                  ? "Have questions about this Privacy Policy or want to delete your account?"
                  : "Punya pertanyaan tentang Kebijakan Privasi ini atau ingin menghapus akun Anda?"
              }}
            </p>
          </div>
          <div class="flex flex-wrap gap-3">
            <a :href="`mailto:${brand.supportEmail}?subject=Privacy%20Inquiry%20-%20${brand.name}`">
              <Button variant="outline">
                <Mail class="h-4 w-4 mr-2" aria-hidden="true" />
                {{ brand.supportEmail }}
              </Button>
            </a>
            <RouterLink :to="lp('/delete-account')">
              <Button variant="ghost">
                {{ isEn ? "Request Account Deletion" : "Ajukan Penghapusan Akun" }}
              </Button>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
