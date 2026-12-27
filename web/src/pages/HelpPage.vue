<script setup lang="ts">
import { useHead } from "@unhead/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Accordion, { type FaqItem } from "@/components/ui/Accordion.vue";
import Button from "@/components/ui/Button.vue";
import { brand } from "@/config/brand";

const faqItems: FaqItem[] = [
  {
    id: "printer",
    question: "Printer thermal ukuran apa saja yang didukung?",
    answer:
      "Tunaique mendukung printer thermal 58mm dan 80mm melalui dialog cetak bawaan sistem operasi (Windows dan macOS) dengan format monospace yang rapi dan mudah dibaca.",
  },
  {
    id: "barcode",
    question: "Apakah mendukung USB barcode scanner?",
    answer:
      "Ya. Semua barcode scanner USB/Bluetooth yang bekerja sebagai keyboard wedge (mengirim karakter diikuti tombol Enter) langsung berfungsi tanpa instalasi driver khusus.",
  },
  {
    id: "upgrade",
    question: "Bagaimana alur upgrade dari Offline (Beli Putus) ke Online (Langganan)?",
    answer:
      'Setelah paket Online diaktifkan oleh tim kami, cukup klik "Periksa Lisensi" di Pengaturan aplikasi kasir atau login ulang. Transaksi baru akan langsung tersinkron ke cloud, sementara transaksi offline lama tetap tersimpan aman secara lokal untuk mencegah bentrok nomor urut faktur.',
  },
  {
    id: "offline-floor",
    question: "Apakah kasir terkunci jika masa aktif langganan Online habis?",
    answer:
      'Tidak. Tunaique menerapkan prinsip "Offline is the Floor". Jika langganan habis, aplikasi otomatis turun ke mode Offline Floor: kasir tetap dapat melayani penjualan lokal, sementara fitur sinkronisasi dan laporan cloud dijeda hingga perpanjangan.',
  },
  {
    id: "hpp-privacy",
    question: "Apakah kasir dapat melihat harga modal (HPP) dan margin laba?",
    answer:
      "Tidak. Harga modal (HPP) dan laporan laba kotor dilindungi oleh hak akses (RBAC). Hanya akun owner dan admin yang berwenang yang dapat melihatnya.",
  },
  {
    id: "backup",
    question: "Bagaimana cara mengamankan data pada paket Beli Putus Offline?",
    answer:
      "Gunakan fitur Backup & Restore (.json) satu klik di dalam aplikasi untuk menyimpan cadangan katalog dan data ke USB flashdisk atau penyimpanan eksternal secara berkala.",
  },
];

useHead({
  script: [
    {
      type: "application/ld+json",
      textContent: JSON.stringify({
        "@context": "https://schema.org",
        "@type": "FAQPage",
        mainEntity: faqItems.map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      }),
    },
  ],
});
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-10">
        <div class="text-center space-y-3">
          <h1 class="text-3xl md:text-4xl font-bold tracking-tight text-foreground">
            Pusat Bantuan &amp; FAQ
          </h1>
          <p class="text-muted-foreground">
            Jawaban lengkap seputar perangkat kasir, migrasi offline ke online, dan keamanan data.
          </p>
        </div>

        <Accordion :items="faqItems" />

        <div class="rounded-xl border border-border bg-surface-subtle p-6 text-center space-y-3">
          <h2 class="text-lg font-semibold text-foreground">Masih punya pertanyaan lain?</h2>
          <p class="text-sm text-muted-foreground">
            Tim kami siap membantu konsultasi hardware, paket Beli Putus, maupun migrasi cabang.
          </p>
          <a :href="`mailto:${brand.supportEmail}`" class="inline-block">
            <Button variant="outline">Hubungi via Email ({{ brand.supportEmail }})</Button>
          </a>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
