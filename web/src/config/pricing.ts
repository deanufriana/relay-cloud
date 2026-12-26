export interface PricingPlan {
  id: string;
  mode: "offline" | "online";
  name: string;
  badge?: string;
  description: string;
  priceLabel: string;
  annualPriceLabel?: string;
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
    badge: "Sekali Bayar Selamanya",
    description:
      "Cocok untuk 1 toko yang ingin hemat, anti ribet, tanpa biaya bulanan, dan jalan 100% tanpa internet.",
    priceLabel: "Hubungi Sales",
    billingNote: "Lisensi perpetual (expiresAt: null) · Tanpa biaya berulang",
    seats: "1 perangkat kasir fisik",
    highlighted: true,
    features: [
      "Database SQLite lokal mandiri di komputer kasir",
      "Transaksi & printer thermal 58/80mm jalan tanpa internet",
      "Penomoran faktur lokal otomatis (OFF-*)",
      "Ekspor & restore backup file JSON satu klik",
      "Perlindungan data modal (HPP) tersimpan lokal",
      "Bisa upgrade ke Cloud Online kapan saja tanpa instal ulang",
    ],
    ctaLabel: "Konsultasi Paket Beli Putus",
    ctaTo: "/signup",
  },
];

export const onlinePlans: PricingPlan[] = [
  {
    id: "online-starter",
    mode: "online",
    name: "Cloud Starter",
    description:
      "Untuk toko tunggal yang ingin pantau omzet real-time dan backup cloud otomatis dari mana saja.",
    priceLabel: "Rp — / bln",
    annualPriceLabel: "Rp — / thn",
    billingNote: "Harga dapat dikonfigurasi · Uji coba gratis 30 hari",
    seats: "Hingga 2 perangkat kasir",
    features: [
      "Semua keunggulan offline + sinkronisasi cloud otomatis",
      "Owner Web Console dari laptop atau smartphone",
      "Antrean outbox otomatis saat internet gangguan",
      "Backup cloud otomatis + ekspor manual JSON",
      "Offline Floor aktif jika masa sewa berakhir (kasir tetap jalan)",
    ],
    ctaLabel: "Coba Gratis 30 Hari",
    ctaTo: "/signup",
  },
  {
    id: "online-branch",
    mode: "online",
    name: "Cloud Multi-Branch",
    badge: "Populer untuk Berkembang",
    description: "Untuk bisnis dengan beberapa cabang dan kasir yang membutuhkan kontrol terpusat.",
    priceLabel: "Rp — / bln",
    annualPriceLabel: "Rp — / thn",
    billingNote: "Harga per cabang · Termasuk Multi-Store Switcher",
    seats: "Kuota terminal fleksibel (5+)",
    highlighted: true,
    features: [
      "Semua fitur Cloud Starter",
      "Ringkasan omzet lintas cabang (Semua Cabang)",
      "Breakdown pendapatan per terminal / kasir",
      "Manajemen role owner, admin cabang, dan kasir",
      "Katalog harga & batas harga bawah terpusat",
      "Prioritas dukungan upgrade & aktivasi terminal",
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
