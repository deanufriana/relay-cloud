export interface PricingPlan {
  id: string;
  mode: "offline" | "online";
  name: string;
  badge?: string;
  description: string;
  priceLabel: string;
  addonPriceLabel?: string;
  annualPriceLabel?: string;
  annualSavingsLabel?: string;
  billingNote: string;
  seats: string;
  highlighted?: boolean;
  features: string[];
  ctaLabel: string;
  ctaTo: string;
}

export const offlinePlans: PricingPlan[] = [
  {
    id: "perpetual-offline",
    mode: "offline",
    name: "Beli Putus (Offline)",
    badge: "Sekali Bayar",
    description: "100% offline, tanpa biaya bulanan.",
    priceLabel: "Rp 1.950.000",
    addonPriceLabel: "+Rp 950.000 / terminal tambahan",
    billingNote: "Termasuk 1 thn dukungan & update · Gratis 6 bln Cloud Online",
    seats: "Hingga 3 terminal kasir",
    features: [
      "Bonus 6 bulan gratis Cloud Online",
      "Jalan penuh tanpa internet (SQLite lokal)",
      "Printer thermal 58/80mm & barcode scanner",
      "Backup & restore JSON satu klik",
      "Data modal (HPP) tersimpan lokal",
    ],
    ctaLabel: "Mulai Paket Beli Putus",
    ctaTo: "/signup",
  },
];

export const onlinePlans: PricingPlan[] = [
  {
    id: "online-starter",
    mode: "online",
    name: "Cloud Starter",
    description: "1 toko dengan pantau omzet & backup cloud.",
    priceLabel: "Rp 149.000 / bln",
    annualPriceLabel: "Rp 1.490.000 / thn",
    annualSavingsLabel: "Hemat Rp 298.000 / thn",
    addonPriceLabel: "+Rp 59.000 / terminal tambahan",
    billingNote: "Uji coba gratis 30 hari",
    seats: "1 cabang · 1 terminal kasir",
    features: [
      "Semua fitur Offline + sync cloud otomatis",
      "Owner Web Console (HP & laptop)",
      "Backup cloud otomatis",
      "Offline Floor jika langganan habis",
    ],
    ctaLabel: "Coba Gratis 30 Hari",
    ctaTo: "/signup",
  },
  {
    id: "online-branch",
    mode: "online",
    name: "Cloud Multi-Branch",
    badge: "Populer",
    description: "Kontrol terpusat untuk bisnis multi-cabang.",
    priceLabel: "Rp 349.000 / bln",
    annualPriceLabel: "Rp 3.490.000 / thn",
    annualSavingsLabel: "Hemat Rp 698.000 / thn",
    addonPriceLabel: "+Rp 99.000 / cabang tambahan",
    billingNote: "Uji coba gratis 30 hari",
    seats: "Hingga 3 cabang · 3 terminal",
    highlighted: true,
    features: [
      "Semua fitur Cloud Starter, plus:",
      "Ringkasan omzet semua cabang",
      "Laporan per terminal & kasir",
      "Role owner, admin & kasir (RBAC)",
      "Prioritas dukungan & aktivasi",
    ],
    ctaLabel: "Coba Gratis 30 Hari",
    ctaTo: "/signup",
  },
];

export interface ComparisonRow {
  aspect: string;
  offline: string;
  online: string;
  benefit: string;
}

export const comparisonRows: ComparisonRow[] = [
  {
    aspect: "Model Pembayaran",
    offline: "Sekali bayar seumur hidup (Perpetual)",
    online: "Berlangganan berkala (Bulanan / Tahunan)",
    benefit: "Offline hemat jangka panjang; Online modal awal ringan.",
  },
  {
    aspect: "Ketergantungan Internet",
    offline: "100% Mandiri tanpa internet",
    online: "Fleksibel (antre lokal saat mati, sync saat pulih)",
    benefit: "Toko fisik tidak pernah berhenti melayani pembeli.",
  },
  {
    aspect: "Penyimpanan Data",
    offline: "SQLite lokal di komputer kasir",
    online: "Database lokal + Sinkronisasi Cloud pusat",
    benefit: "Online aman dari risiko perangkat rusak atau hilang.",
  },
  {
    aspect: "Multi-Device / Multi-Cabang",
    offline: "Terbatas per perangkat fisik",
    online: "Real-time terpusat antar-terminal & cabang",
    benefit: "Pemilik bisa pantau omzet dari rumah / smartphone.",
  },
  {
    aspect: "Mekanisme Backup",
    offline: "Ekspor JSON manual ke USB / disk eksternal",
    online: "Cloud sync otomatis + ekspor manual",
    benefit: "Data toko terlindungi di kedua model.",
  },
  {
    aspect: "Saat Masa Aktif Habis",
    offline: "Tidak pernah kedaluwarsa",
    online: "Otomatis turun ke Offline Floor (kasir tetap jalan)",
    benefit: "Operasional toko tidak pernah terkunci mati.",
  },
  {
    aspect: "Keamanan Modal (HPP)",
    offline: "Tersimpan terisolasi secara lokal",
    online: "RBAC ketat terisolasi di server cloud",
    benefit: "Margin dan rahasia modal toko tetap terjaga.",
  },
];
