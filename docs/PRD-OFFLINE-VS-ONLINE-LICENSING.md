# Product Guide & Specification: Offline (Perpetual) vs. Online (Subscription) Licensing

This document outlines the comparison, merchant benefits, current system support in **Tunaique**, and the upgrade path from **Offline (Perpetual / *Beli Putus*)** to **Online (Monthly/Annual Subscription)**.

---

## 1. Executive Summary & Value Proposition

Tunaique is designed around a single principle: **"Offline is the Floor, Online is the Superpower."**

- **Offline (Perpetual / *Beli Putus*)**: Built for single-store shops and SMBs that want predictable one-time pricing, operate without reliable internet, and prefer 100% local data ownership.
- **Online (Monthly/Annual Subscription)**: Built for growing businesses that need multi-branch/multi-terminal access, real-time cloud synchronization, remote owner analytics, and automatic cloud backups protecting against hardware loss.

---

## 2. Feature & Benefit Comparison

| Aspect / Need | Offline License (Perpetual) | Online License (Subscription) | Customer Value |
| :--- | :--- | :--- | :--- |
| **Payment Model** | **One-time lifetime fee** (*Perpetual*) | **Recurring subscription** (Monthly / Annual) | Offline minimizes long-term cost; Online lowers upfront capital (OPEX). |
| **Internet Dependency** | **100% Standalone** — zero internet required | **Resilient**: Registers keep selling offline and auto-sync when internet returns. | Physical stores never halt checkout during ISP outages. |
| **Data Storage** | Local SQLite database on the register (`local_products`, `local_txns`) | Local database + cloud sync to central server | Online protects against stolen or damaged register hardware. |
| **Multi-Device / Multi-Branch** | Single physical device (local) | **Real-time centralized sync** across registers and branches | Online lets owners monitor sales remotely from home or mobile. |
| **Backup Mechanism** | **Manual file export** (JSON backup) to USB drive / external disk | **Automatic cloud sync** + manual export | Offline stays safe with one-click local backup/restore. |
| **Expiry Behavior** | **Never expires** (`expiresAt: null`) | Active per billing cycle | Offline buyers have zero recurring billing anxiety. |
| **Cost Price (HPP) Security** | Stored locally in the register database | Role-based RBAC isolation on the cloud server | Protects sensitive margin data under both models. |

---

## 3. Current Support Status in Tunaique

> [!NOTE]
> **Does the current system already support this tier split and upgrade flow?**
> **Yes.** Both the core architecture and the desktop POS UI already support it.

Tunaique implements clean tier separation:

1. **Perpetual Offline Mode (`mode: "offline"`, Perpetual)**:
   - Server and client recognize perpetual licenses with `expiresAt: null`.
   - The desktop POS displays: *"Berlaku sampai tanpa batas waktu"*.
   - While offline mode is active, the outbox sync queue is disabled so the app wastes zero resources attempting server connections.
   - Invoice numbering automatically switches to the local format: `OFF-<deviceId>-<YYYYMMDD>-<seq>`.

2. **Online Subscription Mode (`mode: "online"`)**:
   - Sales are queued in the local outbox and synced to the cloud server whenever online.
   - Temporary internet loss never stops checkout; queued sales sync automatically once connectivity returns.

3. **"Offline is the Floor" Guarantee (*Offline Floor*)**:
   - If an Online subscription lapses or expires, **the cashier register is NEVER locked**.
   - The system automatically downgrades to the *Offline Floor*: cashiers continue serving customers locally, while cloud management features pause until renewal.

---

## 4. Upgrade Path: Offline (Perpetual) → Online

Merchants commonly start on a single perpetual offline register and upgrade to Online Subscription when revenue grows or they open a second branch.

### A. System Upgrade Flow
1. **Merchant Requests Upgrade**:
   - Merchant contacts Tunaique sales/support to activate an online subscription.
   - A vendor `super_admin` updates the store license (`mode: "online"`, billing duration, and `deviceSeats` quota).
2. **POS Client Detects the Upgrade**:
   - Merchant clicks **"Periksa Lisensi"** in Settings, or logs back in.
   - The register transitions directly to **Online Sync**.

### B. Data Migration Rules (Accounting Integrity)
1. **New Transactions**:
   - Once switched to Online, every new sale and catalog edit syncs automatically to the cloud.
2. **Historical Offline Sales**:
   - **Safety Rule**: Transactions created while in offline mode stay marked `local` and are not bulk-uploaded automatically upon upgrade (preventing invoice sequence collisions and bandwidth spikes).
   - Product catalogs and master items can be moved cleanly using the built-in one-click `.json` **Backup & Restore** feature.

---

## 5. Recommended Marketing / Brochure Copy (`/pricing` & `/signup`)

Use these merchant-facing Indonesian snippets on `/pricing` and sales collateral:

> **Pilih Paket yang Sesuai dengan Kebutuhan Toko Anda:**
>
> **Paket Beli Putus (Offline Selamanya)**
> *"Cocok untuk 1 toko yang ingin hemat, anti ribet, tanpa biaya bulanan, dan jalan tanpa internet."*
> - Bayar 1x untuk seumur hidup.
> - Bekerja 100% mandiri tanpa koneksi internet.
> - Data tersimpan aman di komputer kasir toko Anda.
> - Bebas ekspor laporan & backup ke file lokal kapan saja.
>
> **Paket Cloud Online (Langganan Bulanan/Tahunan)**
> *"Cocok untuk toko yang ingin fleksibilitas, multi-kasir, dan pantau bisnis dari mana saja."*
> - Pantau omzet toko dan laporan penjualan secara real-time.
> - Sinkronisasi otomatis antar komputer kasir dan cabang.
> - Backup cloud otomatis (bebas khawatir jika komputer kasir rusak).
> - Kasir tetap bisa jualan meski internet toko sedang gangguan.
>
> *Mulai dari Beli Putus Offline sekarang, dan Anda bisa upgrade ke Online kapan pun toko Anda siap ekspansi tanpa perlu instal ulang aplikasi!*
