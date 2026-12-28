<script setup lang="ts">
import { RouterLink } from "vue-router";
import {
  ArrowRight,
  Check,
  Cloud,
  DatabaseBackup,
  Download,
  HardDrive,
  Keyboard,
  Mail,
  Printer,
  ShieldCheck,
  Store,
  X,
  Zap,
} from "@lucide/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import PosPreviewFrame from "@/components/marketing/PosPreviewFrame.vue";
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import Accordion, { type FaqItem } from "@/components/ui/Accordion.vue";
import { brand } from "@/config/brand";
import { offlinePlans, onlinePlans } from "@/config/pricing";

const vsCloudRows = [
  {
    situation: "Internet toko putus saat ramai",
    other: "Transaksi tertunda / error",
    tunaique: "Tetap melayani tanpa jeda",
  },
  {
    situation: "Telat perpanjang langganan",
    other: "Kasir langsung dikunci",
    tunaique: "Tetap jalan di mode lokal",
  },
  {
    situation: "Punya 1 toko, tak mau biaya bulanan",
    other: "Wajib langganan tiap bulan",
    tunaique: "Tersedia Beli Putus sekali bayar",
  },
  {
    situation: "Kasir lihat harga modal (HPP)",
    other: "Sering bocor / perlu paket mahal",
    tunaique: "Otomatis tersembunyi per role",
  },
  {
    situation: "Ingin ambil data sendiri",
    other: "Terbatas / dikunci di cloud",
    tunaique: "Backup & ekspor JSON/Excel kapan saja",
  },
] as const;

const previewFaq: FaqItem[] = [
  {
    id: "offline-upgrade",
    question:
      "Bisakah saya mulai gratis 1 terminal offline lalu upgrade ke Cloud Online?",
    answer:
      'Ya. Anda dapat beralih ke langganan Cloud Online kapan saja tanpa instal ulang aplikasi. Cukup tekan "Periksa Lisensi" di Pengaturan setelah paket diaktifkan.',
  },
  {
    id: "expired-floor",
    question:
      "Apa yang terjadi jika langganan Online saya terlambat diperpanjang?",
    answer:
      "Kasir toko TIDAK pernah dikunci. Sistem otomatis turun ke mode lokal sehingga kasir tetap melayani pembeli hingga langganan diperpanjang.",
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
      class="relative overflow-hidden bg-background pt-12 pb-16 md:pt-20 md:pb-24"
    >
      <div
        aria-hidden="true"
        class="pointer-events-none absolute inset-0 bg-[radial-gradient(var(--border)_1px,transparent_1px)] bg-size-[22px_22px] mask-[radial-gradient(ellipse_80%_75%_at_50%_30%,black_55%,transparent_100%)]"
      />
      <div class="relative mx-auto max-w-6xl px-4 md:px-6 text-center">
        <p
          class="mx-auto mb-5 inline-flex items-center gap-2 rounded-full border border-border bg-card px-3.5 py-1 text-xs font-medium text-muted-foreground shadow-2xs"
        >
          <span
            class="h-1.5 w-1.5 rounded-full bg-emerald-700"
            aria-hidden="true"
          />
          Gratis 1 Terminal Offline &amp; Cloud Multi-Cabang
        </p>
        <h1
          class="mx-auto max-w-3xl text-balance text-4xl font-bold tracking-[-0.03em] leading-[1.06] text-foreground sm:text-5xl lg:text-6xl"
        >
          Kasir Modern yang Tetap Jalan Tanpa Internet.
        </h1>
        <p
          class="mx-auto mt-5 max-w-2xl text-base md:text-lg leading-relaxed text-muted-foreground"
        >
          Wi-Fi mati atau langganan telat bayar, kasir tetap jalan. Mulai
          gratis selamanya untuk 1 terminal kasir, atau sinkronkan semua cabang
          saat bisnis berkembang.
        </p>

        <div
          class="mt-8 flex flex-col sm:flex-row items-center justify-center gap-3"
        >
          <RouterLink to="/signup" class="w-full sm:w-auto">
            <Button size="lg" class="w-full sm:w-auto px-6">
              Coba Gratis 30 Hari
              <ArrowRight class="h-4 w-4" />
            </Button>
          </RouterLink>
          <RouterLink to="/pricing" class="w-full sm:w-auto">
            <Button variant="outline" size="lg" class="w-full sm:w-auto px-6">
              Lihat Paket Harga
            </Button>
          </RouterLink>
        </div>

        <p class="mt-3 text-xs text-muted-foreground">
          Tanpa kartu kredit · Data 100% milik Anda · Bisa ekspor kapan saja
        </p>

        <p class="mt-5 text-xs font-medium tracking-wide text-muted-foreground">
          Windows · macOS · Data Tersimpan Aman di Komputer · Printer Thermal
          58/80mm · Barcode Scanner USB
        </p>

        <div class="mt-10 md:mt-14 mx-auto max-w-7xl">
          <p
            class="mb-3 inline-flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-xs text-muted-foreground"
          >
            <span
              class="inline-flex items-center gap-1.5 font-medium text-foreground"
            >
              <span
                class="size-1.5 rounded-full bg-primary"
                aria-hidden="true"
              />
              Demo Interaktif
            </span>
            <span aria-hidden="true">·</span>
            <span>
              Klik menu, tekan
              <kbd
                class="inline-flex items-center justify-center rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs leading-none text-foreground align-middle"
                >F8</kbd
              >
              untuk bayar, atau coba ganti mode Online/Offline
            </span>
          </p>
          <PosPreviewFrame />
        </div>
      </div>
    </section>

    <!-- Split Editorial Band: Anti-Sandera & Seamless Upgrade -->
    <section class="border-y border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
          >
            Bayar sekali untuk toko pertama. Naik ke Cloud saat siap buka
            cabang.
          </h2>
          <p class="mt-3 text-muted-foreground">
            Tidak ada kasir terhenti saat Wi-Fi toko mati, dan tidak ada biaya
            bulanan terpaksa di awal.
          </p>
        </div>

        <div class="mt-10 grid grid-cols-1 gap-6 md:grid-cols-2">
          <div
            class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4"
          >
            <div class="flex items-center justify-between gap-3">
              <div
                class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
              >
                <HardDrive class="h-5 w-5" />
              </div>
              <StatusBadge status="local" />
            </div>
            <h3 class="text-xl font-semibold tracking-tight text-foreground">
              Mode Offline · Beli Putus
            </h3>
            <p class="text-sm leading-relaxed text-muted-foreground">
              Data toko tersimpan aman langsung di komputer kasir. Tidak butuh
              internet untuk transaksi, cetak struk tetap jalan, backup file
              kapan saja, dan kasir tidak pernah dikunci meski langganan
              berakhir.
            </p>
          </div>

          <div
            class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs space-y-4"
          >
            <div class="flex items-center justify-between gap-3">
              <div
                class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-primary-soft text-primary"
              >
                <Cloud class="h-5 w-5" />
              </div>
              <StatusBadge status="synced" />
            </div>
            <h3 class="text-xl font-semibold tracking-tight text-foreground">
              Mode Cloud · Multi-Cabang
            </h3>
            <p class="text-sm leading-relaxed text-muted-foreground">
              Sinkronisasi otomatis saat internet kembali, pantau stok dan omzet
              seluruh cabang dari laptop atau HP, plus backup cloud otomatis.
              Bisa aktifkan kapan saja tanpa instal ulang atau pindah data.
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
            class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
          >
            Cegah kebocoran kasir sebelum terjadi.
          </h2>
          <p class="mt-3 text-muted-foreground">
            Dibangun untuk kecepatan antrean meja kasir sekaligus menjaga margin
            pemilik toko.
          </p>
        </div>

        <div
          class="mt-10 grid grid-cols-1 gap-4 md:grid-cols-6 lg:grid-cols-12"
        >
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
                Dirancang agar kasir menyelesaikan transaksi tanpa menyentuh
                mouse—mendukung USB barcode scanner dan tombol bayar cepat.
              </p>
            </div>
            <div class="flex flex-wrap gap-2 text-xs font-mono">
              <span
                class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5"
                >F2 · Cari / Scan</span
              >
              <span
                class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5"
                >F8 · Bayar</span
              >
              <span
                class="rounded-sm border border-border bg-muted/60 px-2.5 py-1.5"
                >Esc · Kosongkan</span
              >
              <span
                class="rounded-sm border border-border bg-background px-2.5 py-1.5"
                >Pas</span
              >
              <span
                class="rounded-sm border border-border bg-background px-2.5 py-1.5"
                >50rb</span
              >
              <span
                class="rounded-sm border border-border bg-background px-2.5 py-1.5"
                >100rb</span
              >
            </div>
          </div>

          <!-- Card 2 (5 cols) -->
          <div
            class="md:col-span-6 lg:col-span-5 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <Printer class="h-5 w-5 text-primary" />
              <h3 class="text-lg font-semibold text-foreground">
                Struk Thermal 58mm &amp; 80mm
              </h3>
              <p class="text-sm text-muted-foreground">
                Tata letak monospace tajam dengan pembulatan ke bawah yang
                transparan dan nomor faktur yang selalu dapat dilacak.
              </p>
            </div>
            <pre
              class="receipt-mono rounded-sm border border-border bg-muted/40 p-3 text-xs text-foreground overflow-x-auto"
            >
TUNAIQUE STORE
INV-T01-20261226-0042
----------------------
Es Kopi x2      50.000
Croissant x1    35.000
----------------------
TOTAL           85.000</pre
            >
          </div>

          <!-- Card 3 (4 cols) -->
          <div
            class="md:col-span-3 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <Store class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                Multi-Cabang &amp; Multi-Perangkat
              </h3>
              <p class="text-sm text-muted-foreground">
                Pantau omzet tiap cabang atau ringkasan seluruh toko serta
                kontribusi setiap terminal kasir.
              </p>
            </div>
            <div
              class="divide-y divide-border rounded-sm border border-border bg-muted/30 text-xs"
            >
              <div class="flex items-center justify-between px-3 py-2">
                <span class="text-muted-foreground">Cabang 1</span>
                <span class="font-mono font-medium tabular-nums text-foreground"
                  >Rp 4,2 jt</span
                >
              </div>
              <div class="flex items-center justify-between px-3 py-2">
                <span class="text-muted-foreground">Cabang 2</span>
                <span class="font-mono font-medium tabular-nums text-foreground"
                  >Rp 3,8 jt</span
                >
              </div>
            </div>
          </div>

          <!-- Card 4 (4 cols) -->
          <div
            class="md:col-span-3 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <ShieldCheck class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                Cegah Kebocoran &amp; Jaga Margin
              </h3>
              <p class="text-sm text-muted-foreground">
                Void dan refund wajib PIN Supervisor, harga jual tak bisa turun
                di bawah batas aman, dan modal (HPP) tersembunyi dari kasir.
              </p>
            </div>
            <div class="flex flex-wrap gap-1.5 text-xs font-medium">
              <span
                class="rounded-full border border-border bg-muted/50 px-2.5 py-0.5 text-foreground"
              >
                PIN Supervisor
              </span>
              <span
                class="rounded-full border border-border bg-muted/50 px-2.5 py-0.5 text-foreground"
              >
                Batas Harga Bawah
              </span>
              <span
                class="rounded-full border border-border bg-muted/50 px-2.5 py-0.5 text-foreground"
              >
                HPP Tersembunyi
              </span>
            </div>
          </div>

          <!-- Card 5 (4 cols) -->
          <div
            class="md:col-span-6 lg:col-span-4 rounded-xl border border-border bg-card p-6 shadow-xs flex flex-col justify-between gap-4"
          >
            <div class="space-y-2">
              <DatabaseBackup class="h-5 w-5 text-primary" />
              <h3 class="text-base font-semibold text-foreground">
                Data 100% Milik Anda
              </h3>
              <p class="text-sm text-muted-foreground">
                Ekspor katalog, riwayat, dan backup toko ke file Excel/JSON
                kapan saja—aman di mode offline maupun online.
              </p>
            </div>
            <div>
              <span
                class="inline-flex items-center gap-1.5 rounded-sm border border-border bg-muted/40 px-2.5 py-1.5 font-mono text-xs text-foreground"
              >
                backup-toko.json
                <span class="font-sans text-muted-foreground">· 1 Klik</span>
              </span>
            </div>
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
                  Tak Perlu Beli Mesin Kasir Baru
                </h3>
                <p class="text-sm text-muted-foreground">
                  Langsung jalan ringan di laptop atau PC Windows/macOS yang
                  sudah ada di toko—bahkan di layar 1024×600. Tinggal colok
                  printer thermal 58/80mm dan barcode scanner USB.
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

    <!-- Comparison: Tunaique vs Kasir Cloud Biasa -->
    <section class="border-t border-border bg-surface-subtle py-16 md:py-24">
      <div class="mx-auto max-w-5xl px-4 md:px-6 space-y-8">
        <div class="max-w-2xl">
          <h2
            class="text-balance text-3xl font-semibold tracking-tight leading-[1.15] text-foreground md:text-4xl"
          >
            Tunaique vs. Kasir Cloud Biasa
          </h2>
          <p class="mt-2 text-muted-foreground">
            Dirancang untuk situasi nyata di toko—bukan hanya saat koneksi
            internet sempurna.
          </p>
        </div>

        <!-- Mobile stacked cards -->
        <div class="space-y-3 sm:hidden">
          <div
            v-for="row in vsCloudRows"
            :key="row.situation"
            class="rounded-xl border border-border bg-card p-4 shadow-xs space-y-2.5 text-sm"
          >
            <p class="font-semibold text-foreground">{{ row.situation }}</p>
            <div class="space-y-1.5 text-xs">
              <p class="flex items-start gap-2 text-muted-foreground">
                <X
                  class="mt-0.5 size-3.5 shrink-0 text-muted-foreground/70"
                  aria-hidden="true"
                />
                <span
                  ><strong class="font-medium">Cloud biasa:</strong>
                  {{ row.other }}</span
                >
              </p>
              <p class="flex items-start gap-2 font-medium text-foreground">
                <Check
                  class="mt-0.5 size-3.5 shrink-0 text-emerald-700 dark:text-emerald-400"
                  aria-hidden="true"
                />
                <span
                  ><strong class="font-semibold">Tunaique:</strong>
                  {{ row.tunaique }}</span
                >
              </p>
            </div>
          </div>
        </div>

        <!-- Tablet & Desktop table -->
        <div
          class="hidden sm:block overflow-x-auto rounded-xl border border-border bg-card shadow-xs"
        >
          <table class="w-full min-w-160 border-collapse text-left text-sm">
            <thead>
              <tr class="border-b border-border bg-muted/40">
                <th
                  class="px-5 py-3.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground"
                >
                  Situasi di Toko
                </th>
                <th
                  class="px-5 py-3.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground"
                >
                  Kasir Cloud Biasa
                </th>
                <th
                  class="px-5 py-3.5 text-xs font-semibold uppercase tracking-wider text-primary dark:text-foreground"
                >
                  Tunaique
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="row in vsCloudRows" :key="row.situation">
                <td class="px-5 py-4 font-medium text-foreground">
                  {{ row.situation }}
                </td>
                <td class="px-5 py-4 text-muted-foreground">
                  <span class="inline-flex items-center gap-2">
                    <X
                      class="size-4 shrink-0 text-muted-foreground/70"
                      aria-hidden="true"
                    />
                    {{ row.other }}
                  </span>
                </td>
                <td class="px-5 py-4 font-medium text-foreground">
                  <span class="inline-flex items-center gap-2">
                    <Check
                      class="size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    {{ row.tunaique }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>

    <!-- Pricing Preview Band -->
    <section
      id="pricing"
      class="border-y border-border bg-background py-16 md:py-24"
    >
      <div class="mx-auto max-w-6xl px-4 md:px-6">
        <div
          class="flex flex-col md:flex-row md:items-end justify-between gap-4"
        >
          <div>
            <h2
              class="text-3xl font-semibold tracking-tight text-foreground md:text-4xl"
            >
              Mulai sesuai kebutuhan toko Anda.
            </h2>
            <p class="mt-2 text-muted-foreground">
              Mulai gratis untuk 1 terminal offline, atau aktifkan Langganan
              Cloud dengan uji coba gratis 30 hari.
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
          <div
            class="flex flex-col justify-between gap-6 rounded-xl border border-border bg-card p-6 md:p-8 shadow-xs"
          >
            <div class="space-y-4">
              <StatusBadge status="perpetual" label="Gratis · Offline" />
              <h3 class="text-2xl font-bold text-foreground">
                {{ offlinePlans[0].name }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ offlinePlans[0].description }}
              </p>
              <div>
                <p class="font-mono text-lg font-semibold text-foreground">
                  {{ offlinePlans[0].priceLabel }}
                </p>
                <p
                  v-if="offlinePlans[0].addonPriceLabel"
                  class="mt-0.5 text-xs font-medium text-primary dark:text-foreground"
                >
                  {{ offlinePlans[0].addonPriceLabel }}
                </p>
              </div>
              <ul class="space-y-2 pt-2 text-sm text-muted-foreground">
                <li
                  v-for="feat in offlinePlans[0].features.slice(0, 4)"
                  :key="feat"
                  class="flex items-start gap-2"
                >
                  <Check
                    class="mt-0.5 size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                    aria-hidden="true"
                  />
                  <span>{{ feat }}</span>
                </li>
              </ul>
            </div>
            <RouterLink to="/pricing" class="w-full sm:w-auto">
              <Button variant="outline" class="w-full sm:w-auto"
                >Lihat Detail Paket</Button
              >
            </RouterLink>
          </div>

          <div
            class="flex flex-col justify-between gap-6 rounded-2xl border border-border-subtle bg-surface-elevated p-6 md:p-8 shadow-lg"
          >
            <div class="space-y-4">
              <StatusBadge status="active" label="Langganan · Online" />
              <h3 class="text-2xl font-bold text-foreground">
                {{ onlinePlans[1].name }}
              </h3>
              <p class="text-sm text-muted-foreground">
                {{ onlinePlans[1].description }}
              </p>
              <div>
                <p class="font-mono text-lg font-semibold text-foreground">
                  {{ onlinePlans[1].priceLabel }}
                </p>
                <p
                  v-if="
                    onlinePlans[1].annualPriceLabel &&
                    onlinePlans[1].annualSavingsLabel
                  "
                  class="mt-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-400"
                >
                  Tahunan {{ onlinePlans[1].annualPriceLabel }} ·
                  {{ onlinePlans[1].annualSavingsLabel }}
                </p>
                <p
                  v-if="onlinePlans[1].addonPriceLabel"
                  class="mt-0.5 text-xs font-medium text-primary dark:text-foreground"
                >
                  {{ onlinePlans[1].addonPriceLabel }}
                </p>
              </div>
              <ul class="space-y-2 pt-2 text-sm text-muted-foreground">
                <li
                  v-for="feat in onlinePlans[1].features.slice(0, 4)"
                  :key="feat"
                  class="flex items-start gap-2"
                >
                  <Check
                    class="mt-0.5 size-4 shrink-0 text-emerald-700 dark:text-emerald-400"
                    aria-hidden="true"
                  />
                  <span>{{ feat }}</span>
                </li>
              </ul>
            </div>
            <RouterLink to="/signup" class="w-full sm:w-auto">
              <Button class="w-full sm:w-auto">Coba Gratis 30 Hari</Button>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- FAQ Teaser -->
    <section class="py-16 md:py-24 bg-surface-subtle">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-8">
        <div class="text-center space-y-2">
          <h2
            class="text-2xl md:text-3xl font-semibold tracking-tight text-foreground"
          >
            Pertanyaan yang sering diajukan
          </h2>
          <p class="text-sm text-muted-foreground">
            Lihat jawaban lengkap di halaman
            <RouterLink
              to="/help"
              class="text-primary dark:text-foreground hover:underline font-medium"
              >Bantuan &amp; FAQ</RouterLink
            >.
          </p>
        </div>

        <Accordion :items="previewFaq" />
      </div>
    </section>

    <!-- Closing CTA Band -->
    <section class="border-t border-border bg-background py-16 md:py-20">
      <div class="mx-auto max-w-4xl px-4 md:px-6">
        <div
          class="rounded-2xl border border-border bg-card px-6 py-10 md:px-12 md:py-12 text-center shadow-xs space-y-5"
        >
          <h2
            class="text-balance text-2xl font-semibold tracking-tight text-foreground md:text-3xl"
          >
            Siap pakai Tunaique di toko Anda?
          </h2>
          <p
            class="mx-auto max-w-xl text-sm md:text-base text-muted-foreground"
          >
            Coba gratis selama 30 hari penuh di perangkat kasir Anda sendiri.
            Tanpa kartu kredit, data tetap 100% milik Anda.
          </p>
          <div
            class="flex flex-col sm:flex-row items-center justify-center gap-3 pt-1"
          >
            <RouterLink to="/signup" class="w-full sm:w-auto">
              <Button size="lg" class="w-full sm:w-auto px-6">
                Coba Gratis 30 Hari
                <ArrowRight class="h-4 w-4" />
              </Button>
            </RouterLink>
            <a :href="`mailto:${brand.supportEmail}`" class="w-full sm:w-auto">
              <Button variant="outline" size="lg" class="w-full sm:w-auto px-6">
                <Mail class="h-4 w-4" />
                Hubungi via Email
              </Button>
            </a>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
