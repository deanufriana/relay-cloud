<script setup lang="ts">
import { RouterLink } from "vue-router";
import {
  ArrowRight,
  Cloud,
  Download,
  HardDrive,
  Keyboard,
  Printer,
  ShieldCheck,
  Store,
  Zap,
  DatabaseBackup,
} from "lucide-vue-next";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import PosPreviewFrame from "@/components/marketing/PosPreviewFrame.vue";
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import Accordion, { type FaqItem } from "@/components/ui/Accordion.vue";
import { offlinePlans, onlinePlans } from "@/config/pricing";

const previewFaq: FaqItem[] = [
  {
    id: "offline-upgrade",
    question: "Bisakah saya mulai dari Beli Putus Offline lalu upgrade ke Online?",
    answer:
      'Ya. Anda dapat beralih ke langganan Online kapan saja tanpa instal ulang aplikasi. Cukup tekan "Periksa Lisensi" di Pengaturan setelah paket diaktifkan.',
  },
  {
    id: "expired-floor",
    question: "Apa yang terjadi jika langganan Online saya terlambat diperpanjang?",
    answer:
      "Kasir toko TIDAK pernah dikunci. Sistem otomatis turun ke Offline Floor sehingga kasir tetap melayani pembeli secara lokal hingga langganan diperpanjang.",
  },
  {
    id: "hardware",
    question: "Printer thermal dan scanner barcode apa yang didukung?",
    answer:
      "Printer thermal 58mm dan 80mm melalui dialog cetak sistem operasi, serta USB barcode scanner mode keyboard wedge (otomatis diakhiri Enter).",
  },
];
</script>

<template>
  <MarketingLayout>
    <!-- Hero -->
    <section
      class="relative overflow-hidden bg-background bg-[radial-gradient(var(--border)_1px,transparent_1px)] bg-[size:22px_22px] pt-12 pb-16 md:pt-20 md:pb-24"
    >
      <div class="mx-auto max-w-6xl px-4 md:px-6 text-center">
        <p
          class="mx-auto mb-5 inline-flex items-center gap-2 rounded-full border border-border bg-card px-3.5 py-1 text-xs font-medium text-muted-foreground shadow-2xs"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-700" aria-hidden="true" />
          Beli Putus Offline &amp; Cloud Multi-Cabang
        </p>
        <h1
          class="mx-auto max-w-3xl text-balance text-4xl font-bold tracking-[-0.03em] leading-[1.06] text-foreground sm:text-5xl lg:text-6xl"
        >
          Kasir Modern yang Tetap Jalan Tanpa Internet.
        </h1>
        <p
          class="mx-auto mt-5 max-w-2xl text-base md:text-lg leading-relaxed text-muted-foreground"
        >
          Offline is the Floor, Online is the Superpower. Mulai sekali bayar offline, atau
          sinkronkan seluruh cabang secara real-time saat bisnis Anda siap.
        </p>

        <div class="mt-8 flex flex-col sm:flex-row items-center justify-center gap-3">
          <RouterLink to="/signup" class="w-full sm:w-auto">
            <Button size="lg" class="w-full sm:w-auto px-6">
              Coba Gratis 30 Hari
              <ArrowRight class="h-4 w-4" />
            </Button>
          </RouterLink>
          <RouterLink to="/pricing" class="w-full sm:w-auto">
            <Button variant="outline" size="lg" class="w-full sm:w-auto px-6">
              Lihat Paket Beli Putus
            </Button>
          </RouterLink>
        </div>

        <p class="mt-6 text-xs font-medium tracking-wide text-muted-foreground">
          Windows · macOS · Linux · SQLite Lokal · Printer Thermal 58/80mm
        </p>

        <div class="mt-10 md:mt-14 mx-auto max-w-7xl">
          <PosPreviewFrame />
        </div>
      </div>
    </section>

    <!-- Split Editorial Band: Offline Floor vs Cloud Superpower -->
    <section class="border-y border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-[-0.025em] leading-[1.15] text-foreground md:text-4xl"
          >
            Dua mode kerja. Satu aplikasi kasir.
          </h2>
          <p class="mt-3 text-muted-foreground">
            Tidak ada lagi kasir terhenti saat Wi-Fi toko mati, dan tidak ada lagi biaya bulanan
            terpaksa untuk toko tunggal.
          </p>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2">
          <div class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4">
            <div class="flex items-center justify-between gap-3">
              <div
                class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
              >
                <HardDrive class="h-5 w-5" />
              </div>
              <StatusBadge status="local" />
            </div>
            <h3 class="text-xl font-semibold tracking-tight text-foreground">
              Offline Floor (Lantai Aman)
            </h3>
            <p class="text-sm leading-relaxed text-muted-foreground">
              Database SQLite tersimpan 100% lokal di komputer kasir. Zero internet dependency,
              penomoran faktur lokal (<span class="font-mono text-xs">OFF-*</span>), ekspor backup
              JSON satu klik, dan kasir tidak pernah dikunci meski langganan berakhir.
            </p>
          </div>

          <div class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4">
            <div class="flex items-center justify-between gap-3">
              <div
                class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-primary-soft text-primary"
              >
                <Cloud class="h-5 w-5" />
              </div>
              <StatusBadge status="synced" />
            </div>
            <h3 class="text-xl font-semibold tracking-tight text-foreground">Cloud Superpower</h3>
            <p class="text-sm leading-relaxed text-muted-foreground">
              Antrean outbox otomatis saat koneksi kembali, sinkronisasi stok dan omzet antar
              terminal &amp; cabang, Owner Web Console dari laptop atau HP, serta backup cloud
              otomatis melindungi data dari kerusakan perangkat.
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- Asymmetric 6-Card Bento Grid -->
    <section id="features" class="py-16 md:py-24 bg-background">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-[-0.025em] leading-[1.15] text-foreground md:text-4xl"
          >
            Dibangun untuk kecepatan meja kasir dan ketenangan pemilik toko.
          </h2>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-6 lg:grid-cols-12">
          <!-- Card 1 (7 cols) -->
          <div
            class="md:col-span-6 lg:col-span-7 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-6"
          >
            <div class="space-y-2">
              <Keyboard class="h-5 w-5 text-primary" />
              <h3 class="text-lg font-semibold text-foreground">
                Checkout Kilat Barcode &amp; Pintasan Keyboard
              </h3>
              <p class="text-sm text-muted-foreground">
                Dirancang agar kasir menyelesaikan transaksi tanpa menyentuh mouse—mendukung USB
                barcode scanner dan tombol bayar cepat.
              </p>
            </div>
            <div class="flex flex-wrap gap-2 text-xs font-mono">
              <span class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5"
                >F2 · Cari / Scan</span
              >
              <span class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5"
                >F8 · Bayar</span
              >
              <span class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5"
                >Esc · Kosongkan</span
              >
              <span class="rounded-sm border border-border bg-background px-2.5 py-1.5">Pas</span>
              <span class="rounded-sm border border-border bg-background px-2.5 py-1.5">50rb</span>
              <span class="rounded-sm border border-border bg-background px-2.5 py-1.5">100rb</span>
            </div>
          </div>

          <!-- Card 2 (5 cols) -->
          <div
            class="md:col-span-6 lg:col-span-5 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <Printer class="h-5 w-5 text-primary" />
              <h3 class="text-lg font-semibold text-foreground">Struk Thermal 58mm &amp; 80mm</h3>
              <p class="text-sm text-muted-foreground">
                Tata letak monospace tajam dengan pembulatan ke bawah yang transparan dan nomor
                faktur yang selalu dapat dilacak.
              </p>
            </div>
            <pre
              class="receipt-mono rounded-sm border border-border bg-muted/40 p-3 text-[11px] text-foreground overflow-x-auto"
            >
RELAYPOS COFFEE
INV-T01-20261226-0042
----------------------
Es Kopi x2      50.000
Croissant x1    35.000
----------------------
TOTAL           85.000</pre>
          </div>

          <!-- Card 3 (4 cols) -->
          <div
            class="md:col-span-2 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs space-y-3"
          >
            <Store class="h-5 w-5 text-primary" />
            <h3 class="text-base font-semibold text-foreground">
              Multi-Cabang &amp; Multi-Perangkat
            </h3>
            <p class="text-sm text-muted-foreground">
              Pantau omzet Cabang 1, Cabang 2, atau ringkasan seluruh cabang serta kontribusi setiap
              terminal kasir.
            </p>
          </div>

          <!-- Card 4 (4 cols) -->
          <div
            class="md:col-span-2 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs space-y-3"
          >
            <ShieldCheck class="h-5 w-5 text-primary" />
            <h3 class="text-base font-semibold text-foreground">
              Privasi Modal (HPP) &amp; Hak Akses
            </h3>
            <p class="text-sm text-muted-foreground">
              Pemisahan ketat antara role owner, admin cabang, dan kasir. Harga modal HPP otomatis
              tersembunyi dari layar kasir.
            </p>
          </div>

          <!-- Card 5 (4 cols) -->
          <div
            class="md:col-span-2 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs space-y-3"
          >
            <DatabaseBackup class="h-5 w-5 text-primary" />
            <h3 class="text-base font-semibold text-foreground">Backup &amp; Restore Satu Klik</h3>
            <p class="text-sm text-muted-foreground">
              Ekspor katalog dan data toko ke file <span class="font-mono text-xs">.json</span> ke
              flashdisk kapan saja—aman di mode offline maupun online.
            </p>
          </div>

          <!-- Card 6 (12 cols) -->
          <div
            class="md:col-span-6 lg:col-span-12 rounded-xl border border-border bg-surface-subtle p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
          >
            <div class="flex items-start sm:items-center gap-3">
              <div
                class="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-sm bg-primary-soft text-primary"
              >
                <Zap class="h-5 w-5" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-foreground">
                  Native Desktop Speed (Tauri v2 + Rust)
                </h3>
                <p class="text-sm text-muted-foreground">
                  Ringan dan responsif bahkan di perangkat kasir sederhana 1024×600. Tersedia untuk
                  Windows, macOS, dan Linux.
                </p>
              </div>
            </div>
            <RouterLink to="/download" class="shrink-0">
              <Button variant="outline">
                <Download class="h-4 w-4" />
                Unduh Installer
              </Button>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- Pricing Preview Band -->
    <section id="pricing" class="border-y border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="flex flex-col md:flex-row md:items-end justify-between gap-4">
          <div>
            <h2 class="text-3xl font-semibold tracking-[-0.025em] text-foreground md:text-4xl">
              Mulai sesuai kebutuhan toko Anda.
            </h2>
            <p class="mt-2 text-muted-foreground">
              Pilih Beli Putus (Offline) atau Langganan Cloud (Online) dengan uji coba gratis 30
              hari.
            </p>
          </div>
          <RouterLink to="/pricing">
            <Button variant="outline">
              Bandingkan Semua Fitur
              <ArrowRight class="h-4 w-4" />
            </Button>
          </RouterLink>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2">
          <div class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4">
            <StatusBadge status="perpetual" label="Beli Putus · Offline" />
            <h3 class="text-2xl font-bold text-foreground">{{ offlinePlans[0].name }}</h3>
            <p class="text-sm text-muted-foreground">{{ offlinePlans[0].description }}</p>
            <p class="font-mono text-lg font-semibold text-foreground">
              {{ offlinePlans[0].priceLabel }}
            </p>
            <RouterLink to="/pricing" class="inline-block">
              <Button variant="outline">Lihat Detail Paket</Button>
            </RouterLink>
          </div>

          <div
            class="rounded-2xl border border-border-subtle bg-surface-elevated p-6 md:p-8 shadow-lg space-y-4"
          >
            <StatusBadge status="active" label="Langganan · Online" />
            <h3 class="text-2xl font-bold text-foreground">{{ onlinePlans[1].name }}</h3>
            <p class="text-sm text-muted-foreground">{{ onlinePlans[1].description }}</p>
            <p class="font-mono text-lg font-semibold text-foreground">
              {{ onlinePlans[1].priceLabel }}
            </p>
            <RouterLink to="/signup" class="inline-block">
              <Button>Coba Gratis 30 Hari</Button>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- FAQ Teaser -->
    <section class="py-16 md:py-24 bg-background">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-8">
        <div class="text-center space-y-2">
          <h2 class="text-2xl md:text-3xl font-semibold tracking-tight text-foreground">
            Pertanyaan yang sering diajukan
          </h2>
          <p class="text-sm text-muted-foreground">
            Lihat jawaban lengkap di halaman
            <RouterLink to="/help" class="text-primary hover:underline font-medium"
              >Bantuan &amp; FAQ</RouterLink
            >.
          </p>
        </div>

        <Accordion :items="previewFaq" />
      </div>
    </section>
  </MarketingLayout>
</template>
