<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { FileText, Mail } from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import { brand } from "@/config/brand";
import { localizePath, type AppLocale } from "@/i18n";

const { locale } = useI18n();
const isEn = computed(() => locale.value === "en");
const activeLocale = computed<AppLocale>(() => (isEn.value ? "en" : "id"));
const lp = (path: string) => localizePath(path, activeLocale.value);

const lastUpdated = computed(() => (isEn.value ? "January 2, 2027" : "2 Januari 2027"));

const sections = computed(() =>
  isEn.value
    ? [
        {
          id: "acceptance",
          title: "1. Acceptance of Terms",
          items: [
            `By accessing or using the ${brand.name} desktop/mobile apps, web console, or website (${brand.domain}), you agree to be bound by these Terms of Service.`,
            "If you are using the service on behalf of a business or organization, you represent that you have the authority to bind that entity to these terms.",
          ],
        },
        {
          id: "accounts",
          title: "2. Accounts & Security",
          items: [
            "You are responsible for maintaining the confidentiality of your account credentials, staff accounts, and PINs.",
            "You must provide accurate information when registering and notify us promptly if you suspect unauthorized access to your account.",
            "When signing in with Google, your authentication is subject to Google's terms and our Privacy Policy.",
          ],
        },
        {
          id: "service",
          title: "3. License, Subscriptions & Offline Mode",
          items: [
            `${brand.name} grants you a limited, non-exclusive, non-transferable right to use the software for your business operations in accordance with your selected plan.`,
            "Free trials, licenses, and cloud subscriptions are subject to the features and pricing published on our website at the time of activation.",
            "In offline mode, store and transaction data resides locally on your device. You are responsible for maintaining local backups of offline data.",
          ],
        },
        {
          id: "acceptable-use",
          title: "4. Acceptable Use",
          items: [
            "You may not use the service for unlawful activities, fraud, or violating applicable tax, consumer, or trade regulations.",
            "You may not attempt to reverse engineer, disrupt, overload, or bypass security or licensing controls of the service.",
          ],
        },
        {
          id: "data",
          title: "5. Your Data & Content",
          items: [
            "You retain ownership of all store, product, inventory, and transaction data you enter into Tunaique.",
            "You grant us permission to store, process, and synchronize your cloud data solely as needed to provide and support the service.",
            "For details on how personal data is collected, used, and deleted, please review our Privacy Policy.",
          ],
        },
        {
          id: "availability",
          title: "6. Availability & Disclaimer",
          items: [
            "We strive to keep the cloud service reliable, but do not guarantee uninterrupted, error-free operation. Maintenance and updates may occasionally require brief downtime.",
            `To the fullest extent permitted by law, ${brand.name} is provided "as is" without warranties of any kind.`,
          ],
        },
        {
          id: "termination",
          title: "7. Suspension & Termination",
          items: [
            "You may stop using the service and request account deletion at any time via our Account Deletion page or support email.",
            "We may suspend or terminate access if you materially violate these terms or pose a security or abuse risk to the service or other users.",
          ],
        },
        {
          id: "changes",
          title: "8. Changes to These Terms",
          items: [
            "We may update these Terms of Service from time to time. Continued use of the service after changes are posted constitutes acceptance of the updated terms.",
          ],
        },
      ]
    : [
        {
          id: "acceptance",
          title: "1. Penerimaan Ketentuan",
          items: [
            `Dengan mengakses atau menggunakan aplikasi desktop/mobile ${brand.name}, web console, atau situs web (${brand.domain}), Anda setuju untuk terikat pada Syarat & Ketentuan ini.`,
            "Apabila Anda menggunakan layanan atas nama bisnis atau organisasi, Anda menyatakan memiliki wewenang untuk mengikat entitas tersebut pada ketentuan ini.",
          ],
        },
        {
          id: "accounts",
          title: "2. Akun & Keamanan",
          items: [
            "Anda bertanggung jawab menjaga kerahasiaan kredensial akun, akun staf, serta PIN Anda.",
            "Anda wajib memberikan informasi yang akurat saat mendaftar dan segera memberi tahu kami jika menduga adanya akses tidak sah pada akun Anda.",
            "Saat masuk dengan Google, proses autentikasi juga tunduk pada ketentuan Google dan Kebijakan Privasi kami.",
          ],
        },
        {
          id: "service",
          title: "3. Lisensi, Langganan & Mode Offline",
          items: [
            `${brand.name} memberikan hak terbatas, non-eksklusif, dan tidak dapat dipindahtangankan untuk menggunakan perangkat lunak bagi operasional bisnis Anda sesuai paket yang dipilih.`,
            "Uji coba gratis, lisensi, dan langganan cloud mengikuti fitur dan harga yang dipublikasikan di situs kami pada saat aktivasi.",
            "Pada mode offline, data toko dan transaksi tersimpan secara lokal di perangkat Anda. Anda bertanggung jawab melakukan pencadangan (backup) lokal untuk data offline.",
          ],
        },
        {
          id: "acceptable-use",
          title: "4. Penggunaan yang Diperbolehkan",
          items: [
            "Anda dilarang menggunakan layanan untuk aktivitas ilegal, penipuan, atau melanggar peraturan perpajakan, konsumen, maupun perdagangan yang berlaku.",
            "Anda dilarang mencoba melakukan rekayasa balik (reverse engineer), mengganggu, membebani secara berlebihan, atau mengakali mekanisme keamanan maupun lisensi layanan.",
          ],
        },
        {
          id: "data",
          title: "5. Data & Konten Anda",
          items: [
            "Anda tetap menjadi pemilik penuh atas seluruh data toko, produk, stok, dan transaksi yang Anda masukkan ke Tunaique.",
            "Anda memberikan izin kepada kami untuk menyimpan, memproses, dan menyinkronkan data cloud Anda semata-mata untuk menyediakan dan mendukung layanan.",
            "Untuk rincian cara data pribadi dikumpulkan, digunakan, dan dihapus, silakan tinjau Kebijakan Privasi kami.",
          ],
        },
        {
          id: "availability",
          title: "6. Ketersediaan & Penafian",
          items: [
            "Kami berupaya menjaga keandalan layanan cloud, namun tidak menjamin layanan selalu bebas gangguan atau kesalahan. Pemeliharaan dan pembaruan dapat sesekali memerlukan waktu henti singkat.",
            `Sejauh diizinkan oleh hukum yang berlaku, ${brand.name} disediakan "sebagaimana adanya" tanpa jaminan dalam bentuk apa pun.`,
          ],
        },
        {
          id: "termination",
          title: "7. Penangguhan & Pengakhiran",
          items: [
            "Anda dapat berhenti menggunakan layanan dan mengajukan penghapusan akun kapan saja melalui halaman Hapus Akun kami atau email dukungan.",
            "Kami dapat menangguhkan atau menghentikan akses apabila Anda melanggar ketentuan ini secara material atau menimbulkan risiko keamanan maupun penyalahgunaan terhadap layanan atau pengguna lain.",
          ],
        },
        {
          id: "changes",
          title: "8. Perubahan Ketentuan",
          items: [
            "Kami dapat memperbarui Syarat & Ketentuan ini dari waktu ke waktu. Penggunaan layanan secara berkelanjutan setelah perubahan dipublikasikan berarti Anda menyetujui ketentuan yang telah diperbarui.",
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
            <FileText class="h-3.5 w-3.5 text-primary" aria-hidden="true" />
            <span>{{ isEn ? "Legal & Terms" : "Legal & Ketentuan" }}</span>
          </div>
          <h1 class="text-3xl md:text-4xl font-bold tracking-tight text-foreground">
            {{ isEn ? "Terms of Service" : "Syarat & Ketentuan" }}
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
                ? `These terms govern your access to and use of ${brand.name}. Please read them carefully before using our app or web console.`
                : `Ketentuan ini mengatur akses dan penggunaan layanan ${brand.name}. Mohon baca dengan saksama sebelum menggunakan aplikasi atau web console kami.`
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
              {{ isEn ? "Questions About These Terms" : "Pertanyaan Mengenai Ketentuan Ini" }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{
                isEn
                  ? "Need clarification on these Terms of Service or want to review how we handle your data?"
                  : "Butuh penjelasan mengenai Syarat & Ketentuan ini atau ingin meninjau cara kami mengelola data Anda?"
              }}
            </p>
          </div>
          <div class="flex flex-wrap gap-3">
            <a :href="`mailto:${brand.supportEmail}?subject=Terms%20Inquiry%20-%20${brand.name}`">
              <Button variant="outline">
                <Mail class="h-4 w-4 mr-2" aria-hidden="true" />
                {{ brand.supportEmail }}
              </Button>
            </a>
            <RouterLink :to="lp('/privacy')">
              <Button variant="ghost">
                {{ isEn ? "Privacy Policy" : "Kebijakan Privasi" }}
              </Button>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
