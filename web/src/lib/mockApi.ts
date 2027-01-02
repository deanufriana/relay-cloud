import { ApiError } from "@/lib/api";
import { computeMoneyPreview } from "@/lib/utils";
import type {
  AuditEntry,
  AuthResult,
  AuthStore,
  AuthUser,
  CategoryDTO,
  DeviceDTO,
  ImportReportDTO,
  LicenseKeyDTO,
  LicenseStatusDTO,
  ProductDTO,
  RegisterRequest,
  SettingsView,
  StockMovementDTO,
  TenantSummary,
  TransactionDTO,
  UnitDTO,
  UpdateManifest,
  UserDTO,
} from "@/lib/types";

// A tiny valid XLSX (headers + one sample product row) so mock downloads open in Excel.
const MOCK_XLSX_BASE64 =
  "UEsDBBQAAAAIAAqSm11uYbgN/gAAAC0CAAATAAAAW0NvbnRlbnRfVHlwZXNdLnhtbK2RzU7DMBCEX8XytYqdckAIJe2BnyNwKA+w2JvEiv/kdUv69jhp4YAKXDit7JnZb2Q328lZdsBEJviWr0XNGXoVtPF9y193j9UNZ5TBa7DBY8uPSHy7aXbHiMRK1lPLh5zjrZSkBnRAIkT0RelCcpDLMfUyghqhR3lV19dSBZ/R5yrPO/imuccO9jazh6lcn3oktMTZ3ck4s1oOMVqjIBddHrz+RqnOBFGSi4cGE2lVDFxeJMzKz4Bz7rk8TDIa2Quk/ASuuORk5XtI41sIo/h9yYWWoeuMQh3U3pWIoJgQNA2I2VmxTOHA+NXf/MVMchnrfy7ytf+zh1y+e/MBUEsDBBQAAAAIAAqSm12Y2uuLrgAAACcBAAALAAAAX3JlbHMvLnJlbHONz8EOgjAMBuBXWXqXgQdjDIOLMeFq8AHmVgYB1mWbCm/vjmI8eGz69/vTsl7miT3Rh4GsgCLLgaFVpAdrBNzay+4ILERptZzIooAVA9RVecVJxnQS+sEFlgwbBPQxuhPnQfU4y5CRQ5s2HflZxjR6w51UozTI93l+4P7TgK3JGi3AN7oA1q4O/7Gp6waFZ1KPGW38UfGVSLL0BqOAZeIv8uOdaMwSCrwq+ebB6g1QSwMEFAAAAAgACpKbXS4sVtG8AAAAGwEAAA8AAAB4bC93b3JrYm9vay54bWyNj8tuwkAMRX9l5D1MYIGqKAlSVSGxpx/gZpxkRMaO7IG2f98pjz0rv3SP7232P2l2V1KLwi1s1hU44l5C5LGFz9Nh9QbOMnLAWZha+CWDfdd8i56/RM6uyNlamHJeau+tnyihrWUhLpdBNGEuo47eFiUMNhHlNPttVe18wshwJ9T6CkOGIfb0If0lEec7RGnGXMzbFBeDrrl9sEd1jKmYfkdFHkuQ/90xlJzgtI6l0WPYgO8a/5T5Z7LuD1BLAwQUAAAACAAKkptdWv2Ca7EAAAAoAQAAGgAAAHhsL19yZWxzL3dvcmtib29rLnhtbC5yZWxzjc/JCsJADAbgVxlyt2k9iEinXkToVeoDDNN0oZ2Fybj07R08iAUPnkLyky+kPD7NLO4UeHRWQpHlIMhq1462l3Btzps9CI7Ktmp2liQsxHCsygvNKqYVHkbPIhmWJQwx+gMi64GM4sx5sinpXDAqpjb06JWeVE+4zfMdhm8D1qaoWwmhbgsQzeLpH9t13ajp5PTNkI0/TuDDhYkHophQFXqKEj4jxncpsqQCViWuPqxeUEsDBBQAAAAIAAqSm13qpvmMiQEAAB8FAAAYAAAAeGwvd29ya3NoZWV0cy9zaGVldDEueG1sfZRZbsIwEIavYvkdHGihUCVB7GsXifYAI2KClcSObAfa29csQpR6+mbPzKfZfjvsfRU52XNthJIRbdQDSrjcqETINKKfH5NahxJjQSaQK8kj+s0N7cXhQenM7Di3xPHSRHRnbfnMmNnseAGmrkounWerdAHWXXXKTKk5JCeoyFkzCNqsACFpHJ5sI7AQh1odiHZ1OOvmeOg3KLERFTIXkq+tdnZh4tDGrypkNg7Z8cY2l+gBFr1UCScD0CBTDzZEk0ABODZCs4HlqdLCw4wxZg22AukhJhgxA5266njuyzP9n1pUkHuoGVqdVZknfo7FvwgpiqogCLfA87gxGA+xxAi3HadW7kFWGDLiJtOiNHdzY057VwE2rwI8nvZxI2T7W6E1sdW/vdeCbtcnMgwZHx+GMYqs3ZvLfZ2M0Gyq9IoMix9WpU9h5xafgiD43eX00nvnj2d29rTuzPMLcGdeYPX0Myu2vm1jQKfbbTQfHltt/4xXaONKWrUjpVZJlfnWzm7+IHb93OIfUEsBAhQDFAAAAAgACpKbXW5huA3+AAAALQIAABMAAAAAAAAAAAAAAIABAAAAAFtDb250ZW50X1R5cGVzXS54bWxQSwECFAMUAAAACAAKkptdmNrri64AAAAnAQAACwAAAAAAAAAAAAAAgAEvAQAAX3JlbHMvLnJlbHNQSwECFAMUAAAACAAKkptdLixW0bwAAAAbAQAADwAAAAAAAAAAAAAAgAEGAgAAeGwvd29ya2Jvb2sueG1sUEsBAhQDFAAAAAgACpKbXVr9gmuxAAAAKAEAABoAAAAAAAAAAAAAAIAB7wIAAHhsL19yZWxzL3dvcmtib29rLnhtbC5yZWxzUEsBAhQDFAAAAAgACpKbXeqm+YyJAQAAHwUAABgAAAAAAAAAAAAAAIAB2AMAAHhsL3dvcmtzaGVldHMvc2hlZXQxLnhtbFBLBQYAAAAABQAFAEUBAACXBQAAAAA=";

function mockXlsxBlob(): Blob {
  const bytes = Uint8Array.from(atob(MOCK_XLSX_BASE64), (c) => c.charCodeAt(0));
  return new Blob([bytes], {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  });
}

export const mockUpdateManifest: UpdateManifest = {
  version: "0.1.0",
  pub_date: new Date().toISOString(),
  notes: "Mock release manifest untuk pengujian lokal.",
  platforms: {
    "windows-x86_64": { url: "#mock-download-windows" },
    "darwin-aarch64": { url: "#mock-download-macos" },
    android: { url: "#mock-download-android" },
  },
};

const nowIso = () => new Date().toISOString();
const daysAgoIso = (days: number) => new Date(Date.now() - days * 86400_000).toISOString();
const daysAheadIso = (days: number) => new Date(Date.now() + days * 86400_000).toISOString();

const ownerUser: AuthUser = {
  id: "01900000-0000-7000-8000-000000000001",
  username: "owner",
  email: "owner@tunaique.app",
  fullName: "Budi Santoso",
  phone: "081234567890",
  isSuperAdmin: false,
  status: "active",
  lastLoginAt: nowIso(),
};

const superAdminUser: AuthUser = {
  id: "01900000-0000-7000-8000-000000000099",
  username: "superadmin",
  email: "admin@tunaique.app",
  fullName: "Ops Internal",
  isSuperAdmin: true,
  status: "active",
  lastLoginAt: nowIso(),
};

const ownerStores: AuthStore[] = [
  {
    id: "01900000-0000-7000-8000-000000000101",
    name: "Kopi Nusantara Pusat",
    role: "owner",
    timezone: "Asia/Jakarta",
    currency: "IDR",
  },
  {
    id: "01900000-0000-7000-8000-000000000102",
    name: "Kopi Nusantara Kemang",
    role: "owner",
    timezone: "Asia/Jakarta",
    currency: "IDR",
  },
];

const mockTables: {
  id: string;
  storeId: string;
  label: string;
  qrToken: string;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}[] = [
  {
    id: "01900000-0000-7000-8000-000000001001",
    storeId: ownerStores[0].id,
    label: "Meja 1",
    qrToken: "mock-meja-1",
    isActive: true,
    createdAt: nowIso(),
    updatedAt: nowIso(),
  },
  {
    id: "01900000-0000-7000-8000-000000001002",
    storeId: ownerStores[0].id,
    label: "Meja 2",
    qrToken: "mock-meja-2",
    isActive: true,
    createdAt: nowIso(),
    updatedAt: nowIso(),
  },
];

const mockTableOrders: Record<string, unknown>[] = [];

const staffList: UserDTO[] = [
  {
    id: ownerUser.id,
    username: ownerUser.username,
    email: ownerUser.email,
    fullName: ownerUser.fullName,
    role: "owner",
    status: "active",
    memberships: [
      {
        storeId: ownerStores[0].id,
        storeName: ownerStores[0].name,
        role: "owner",
        status: "active",
      },
      {
        storeId: ownerStores[1].id,
        storeName: ownerStores[1].name,
        role: "owner",
        status: "active",
      },
    ],
  },
  {
    id: "01900000-0000-7000-8000-000000000002",
    username: "siti.admin",
    email: "siti@tunaique.app",
    fullName: "Siti Rahma",
    role: "admin",
    status: "active",
    memberships: [
      {
        storeId: ownerStores[0].id,
        storeName: ownerStores[0].name,
        role: "admin",
        status: "active",
      },
    ],
  },
  {
    id: "01900000-0000-7000-8000-000000000003",
    username: "andi.kasir",
    email: "andi@tunaique.app",
    fullName: "Andi Wijaya",
    role: "kasir",
    status: "active",
    memberships: [
      {
        storeId: ownerStores[0].id,
        storeName: ownerStores[0].name,
        role: "kasir",
        status: "active",
      },
    ],
  },
];

const mockCategories: CategoryDTO[] = [
  { id: "cat-kopi", name: "Kopi", slug: "kopi", isActive: true, serverSeq: 1 },
  { id: "cat-non-kopi", name: "Non-Kopi", slug: "non-kopi", isActive: true, serverSeq: 2 },
  { id: "cat-pastry", name: "Pastry", slug: "pastry", isActive: true, serverSeq: 3 },
];

const mockUnits: UnitDTO[] = [
  { id: "unit-cup", name: "Cup", serverSeq: 1 },
  { id: "unit-pcs", name: "Pcs", serverSeq: 2 },
  { id: "unit-box", name: "Box", serverSeq: 3 },
];

const products: ProductDTO[] = [
  {
    id: "p-1",
    code: "KOP-001",
    barcode: "899123456001",
    name: "Es Kopi Susu Gula Aren",
    categoryId: "cat-kopi",
    categoryName: "Kopi",
    unitId: "unit-cup",
    unitName: "Cup",
    sellPrice: 25000,
    buyPrice: 11000,
    stock: 120,
    minStock: 20,
    isLowStock: false,
    isActive: true,
    description: "Espresso double shot dengan susu segar dan gula aren pilihan.",
  },
  {
    id: "p-2",
    code: "KOP-002",
    barcode: "899123456002",
    name: "Americano Iced",
    categoryId: "cat-kopi",
    categoryName: "Kopi",
    unitId: "unit-cup",
    unitName: "Cup",
    sellPrice: 22000,
    buyPrice: 8000,
    stock: 95,
    minStock: 15,
    isLowStock: false,
    isActive: true,
  },
  {
    id: "p-3",
    code: "NON-001",
    barcode: "899123456003",
    name: "Matcha Latte",
    categoryId: "cat-non-kopi",
    categoryName: "Non-Kopi",
    unitId: "unit-cup",
    unitName: "Cup",
    sellPrice: 32000,
    buyPrice: 15000,
    stock: 64,
    minStock: 15,
    isLowStock: false,
    isActive: true,
  },
  {
    id: "p-4",
    code: "PST-001",
    barcode: "899123456004",
    name: "Butter Croissant",
    categoryId: "cat-pastry",
    categoryName: "Pastry",
    unitId: "unit-pcs",
    unitName: "Pcs",
    sellPrice: 35000,
    buyPrice: 17500,
    stock: 8,
    minStock: 10,
    isLowStock: true,
    isActive: true,
  },
  {
    id: "p-5",
    code: "PST-002",
    barcode: "899123456005",
    name: "Almond Danish",
    categoryId: "cat-pastry",
    categoryName: "Pastry",
    unitId: "unit-pcs",
    unitName: "Pcs",
    sellPrice: 38000,
    buyPrice: 19000,
    stock: 4,
    minStock: 8,
    isLowStock: true,
    isActive: true,
  },
];

const mockMovements: Record<string, StockMovementDTO[]> = {
  "p-1": [
    {
      id: "mv-1",
      productId: "p-1",
      type: "initial",
      qtyDelta: 120,
      stockAfter: 120,
      refType: "manual",
      note: "Stok awal",
      createdAt: daysAgoIso(10),
    },
  ],
  "p-4": [
    {
      id: "mv-2",
      productId: "p-4",
      type: "sale",
      qtyDelta: -2,
      stockAfter: 8,
      refType: "transaction",
      note: "INV-202612-0001",
      createdAt: daysAgoIso(1),
    },
  ],
};

const defaultSettings: SettingsView = {
  store: {
    name: "Kopi Nusantara Pusat",
    address: "Jl. Senopati No. 12, Jakarta Selatan",
    phone: "021-5550101",
    whatsapp: "081234567890",
    npwp: "01.234.567.8-901.000",
    logoUrl: "",
    timezone: "Asia/Jakarta",
    currency: "IDR",
    invoiceFormat: "INV-{YYYY}{MM}-{SEQ}",
    invoiceSeqWidth: 4,
  },
  tax: {
    taxRate: "0.1100",
    priceRounding: 100,
    maxDiscount: 50000,
    discountType: "percent",
  },
  receipt: {
    autoPrint: true,
    footerNote: "Terima kasih telah berbelanja di Kopi Nusantara!",
  },
  printer: {
    paperSize: "thermal-88",
    margin: 2,
  },
  offline: {
    maxOfflineDays: 7,
    staleAfterHours: 24,
    onExceed: "warn",
  },
};

const mockSettingsByStore: Record<string, SettingsView> = {
  "01900000-0000-7000-8000-000000000101": structuredClone(defaultSettings),
  "01900000-0000-7000-8000-000000000102": {
    ...structuredClone(defaultSettings),
    store: {
      ...defaultSettings.store,
      name: "Kopi Nusantara Kemang",
      address: "Jl. Kemang Raya No. 45, Jakarta Selatan",
      phone: "021-5550102",
    },
  },
};

function getSettings(storeId?: string | null): SettingsView {
  const key = storeId && storeId !== "all" ? storeId : ownerStores[0].id;
  if (!mockSettingsByStore[key]) {
    mockSettingsByStore[key] = structuredClone(defaultSettings);
  }
  return mockSettingsByStore[key];
}

function recordMovement(
  productId: string,
  type: StockMovementDTO["type"],
  qtyDelta: number,
  stockAfter: number,
  note: string,
  refType = "manual",
) {
  if (!mockMovements[productId]) mockMovements[productId] = [];
  mockMovements[productId].unshift({
    id: `mv-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    productId,
    type,
    qtyDelta,
    stockAfter,
    refType,
    note,
    createdAt: nowIso(),
  });
}

let invoiceSeqCounter = 5;

const todayDateOnly = () => new Date().toISOString().slice(0, 10);

const mockTransactions: TransactionDTO[] = [
  {
    id: "txn-1001",
    invoiceNo: "INV-202612-0001",
    storeId: ownerStores[0].id,
    cashierId: "01900000-0000-7000-8000-000000000003",
    cashierName: "Andi Wijaya",
    subtotal: 120000,
    discountType: "",
    discountValue: 0,
    discountAmount: 0,
    taxRate: "0.1100",
    taxAmount: 13200,
    roundingDiscount: 0,
    total: 133200,
    paidAmount: 150000,
    changeAmount: 16800,
    paymentMethod: "cash",
    status: "completed",
    note: "",
    businessDate: todayDateOnly(),
    createdAt: daysAgoIso(0),
    itemsSold: 4,
    items: [
      {
        id: "txi-1",
        productId: "p-1",
        productCode: "KOP-001",
        productName: "Es Kopi Susu Gula Aren",
        price: 25000,
        buyPrice: 11000,
        qty: 2,
        lineTotal: 50000,
        refundedQty: 0,
      },
      {
        id: "txi-2",
        productId: "p-4",
        productCode: "PST-001",
        productName: "Butter Croissant",
        price: 35000,
        buyPrice: 17500,
        qty: 2,
        lineTotal: 70000,
        refundedQty: 0,
      },
    ],
  },
  {
    id: "txn-1002",
    invoiceNo: "INV-202612-0002",
    storeId: ownerStores[0].id,
    cashierId: "01900000-0000-7000-8000-000000000003",
    cashierName: "Andi Wijaya",
    subtotal: 64000,
    discountType: "percent",
    discountValue: 10,
    discountAmount: 6400,
    taxRate: "0.1100",
    taxAmount: 6336,
    roundingDiscount: 36,
    total: 63900,
    paidAmount: 63900,
    changeAmount: 0,
    paymentMethod: "qris",
    status: "completed",
    note: "Member promo 10%",
    businessDate: todayDateOnly(),
    createdAt: daysAgoIso(0),
    itemsSold: 2,
    items: [
      {
        id: "txi-3",
        productId: "p-3",
        productCode: "NON-001",
        productName: "Matcha Latte",
        price: 32000,
        buyPrice: 15000,
        qty: 2,
        lineTotal: 64000,
        refundedQty: 0,
      },
    ],
  },
  {
    id: "txn-1003",
    invoiceNo: "INV-202612-0003",
    storeId: ownerStores[0].id,
    cashierId: "01900000-0000-7000-8000-000000000002",
    cashierName: "Siti Rahma",
    subtotal: 44000,
    discountType: "",
    discountValue: 0,
    discountAmount: 0,
    taxRate: "0.1100",
    taxAmount: 4840,
    roundingDiscount: 40,
    total: 48800,
    paidAmount: 50000,
    changeAmount: 1200,
    paymentMethod: "cash",
    status: "voided",
    note: "Salah input pesanan",
    businessDate: daysAgoIso(1).slice(0, 10),
    createdAt: daysAgoIso(1),
    itemsSold: 2,
    items: [
      {
        id: "txi-4",
        productId: "p-2",
        productCode: "KOP-002",
        productName: "Americano Iced",
        price: 22000,
        buyPrice: 8000,
        qty: 2,
        lineTotal: 44000,
        refundedQty: 0,
      },
    ],
    adjustments: [
      {
        id: "adj-1",
        type: "void",
        atBusinessDate: daysAgoIso(1).slice(0, 10),
        amount: 48800,
        reason: "Salah input pesanan",
        actor: "Siti Rahma",
      },
    ],
  },
  {
    id: "txn-1004",
    invoiceNo: "INV-202612-0004",
    storeId: ownerStores[0].id,
    cashierId: "01900000-0000-7000-8000-000000000003",
    cashierName: "Andi Wijaya",
    subtotal: 76000,
    discountType: "",
    discountValue: 0,
    discountAmount: 0,
    taxRate: "0.1100",
    taxAmount: 8360,
    roundingDiscount: 60,
    total: 84300,
    paidAmount: 84300,
    changeAmount: 0,
    paymentMethod: "qris",
    status: "partially_refunded",
    note: "",
    businessDate: daysAgoIso(2).slice(0, 10),
    createdAt: daysAgoIso(2),
    itemsSold: 2,
    items: [
      {
        id: "txi-5",
        productId: "p-5",
        productCode: "PST-002",
        productName: "Almond Danish",
        price: 38000,
        buyPrice: 19000,
        qty: 2,
        lineTotal: 76000,
        refundedQty: 1,
      },
    ],
    adjustments: [
      {
        id: "adj-2",
        type: "refund",
        atBusinessDate: daysAgoIso(2).slice(0, 10),
        amount: 38000,
        reason: "Kemasan penyok",
        actor: "Budi Santoso",
      },
    ],
  },
];

function slugify(name: string): string {
  return name
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
}

function renderInvoicePreview(format: string, width: number, seq = 1): string {
  const now = new Date();
  const yyyy = String(now.getFullYear());
  const mm = String(now.getMonth() + 1).padStart(2, "0");
  const dd = String(now.getDate()).padStart(2, "0");
  const seqStr = String(seq).padStart(Math.max(1, Math.min(8, width || 4)), "0");
  return (format || "INV-{YYYY}{MM}-{SEQ}")
    .replace(/\{YYYY\}/g, yyyy)
    .replace(/\{YY\}/g, yyyy.slice(-2))
    .replace(/\{MM\}/g, mm)
    .replace(/\{DD\}/g, dd)
    .replace(/\{SEQ\}/g, seqStr);
}

function renderReceiptHtml(txn: TransactionDTO, settings: SettingsView): string {
  const rows = (txn.items ?? [])
    .map(
      (i) =>
        `<tr><td>${i.productName}<br/><small>${i.qty} x Rp ${i.price.toLocaleString("id-ID")}</small></td><td style="text-align:right">Rp ${i.lineTotal.toLocaleString("id-ID")}</td></tr>`,
    )
    .join("");
  return `<!doctype html>
<html lang="id">
<head><meta charset="utf-8"/><title>${txn.invoiceNo}</title>
<style>
  body { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; margin: 0; padding: 12px; color: #111; }
  .center { text-align: center; }
  .line { border-top: 1px dashed #666; margin: 8px 0; }
  table { width: 100%; border-collapse: collapse; }
  td { padding: 3px 0; vertical-align: top; }
</style></head>
<body>
  <div class="center"><strong>${settings.store.name}</strong><br/>${settings.store.address}<br/>${settings.store.phone}</div>
  <div class="line"></div>
  <div>No: ${txn.invoiceNo}<br/>Kasir: ${txn.cashierName}<br/>Tgl: ${new Date(txn.createdAt).toLocaleString("id-ID")}<br/>Status: ${txn.status}</div>
  <div class="line"></div>
  <table>${rows}</table>
  <div class="line"></div>
  <table>
    <tr><td>Subtotal</td><td style="text-align:right">Rp ${txn.subtotal.toLocaleString("id-ID")}</td></tr>
    ${txn.discountAmount > 0 ? `<tr><td>Diskon</td><td style="text-align:right">-Rp ${txn.discountAmount.toLocaleString("id-ID")}</td></tr>` : ""}
    ${txn.taxAmount > 0 ? `<tr><td>Pajak</td><td style="text-align:right">Rp ${txn.taxAmount.toLocaleString("id-ID")}</td></tr>` : ""}
    ${txn.roundingDiscount > 0 ? `<tr><td>Pembulatan</td><td style="text-align:right">-Rp ${txn.roundingDiscount.toLocaleString("id-ID")}</td></tr>` : ""}
    <tr><td><strong>Total</strong></td><td style="text-align:right"><strong>Rp ${txn.total.toLocaleString("id-ID")}</strong></td></tr>
    <tr><td>Bayar (${txn.paymentMethod.toUpperCase()})</td><td style="text-align:right">Rp ${txn.paidAmount.toLocaleString("id-ID")}</td></tr>
    ${txn.changeAmount > 0 ? `<tr><td>Kembali</td><td style="text-align:right">Rp ${txn.changeAmount.toLocaleString("id-ID")}</td></tr>` : ""}
  </table>
  <div class="line"></div>
  <div class="center">${settings.receipt.footerNote}</div>
</body></html>`;
}

const tenantDevices: Record<string, DeviceDTO[]> = {
  "01900000-0000-7000-8000-000000000101": [
    {
      id: "dev-101-a",
      name: "Terminal Kasir 01 (Depan)",
      platform: "macOS",
      appVersion: "0.1.0",
      status: "active",
      lastSeenAt: nowIso(),
    },
    {
      id: "dev-101-b",
      name: "Terminal Kasir 02 (Bar)",
      platform: "Windows",
      appVersion: "0.1.0",
      status: "active",
      lastSeenAt: daysAgoIso(1),
    },
  ],
  "01900000-0000-7000-8000-000000000102": [
    {
      id: "dev-102-a",
      name: "Terminal Kemang 01",
      platform: "Windows",
      appVersion: "0.1.0",
      status: "active",
      lastSeenAt: nowIso(),
    },
  ],
  "01900000-0000-7000-8000-000000000103": [
    {
      id: "dev-103-a",
      name: "PC Kasir Toko Berkah",
      platform: "Windows",
      appVersion: "0.1.0",
      status: "active",
      lastSeenAt: daysAgoIso(12),
    },
  ],
};

const tenants: TenantSummary[] = [
  {
    id: "01900000-0000-7000-8000-000000000101",
    name: "Kopi Nusantara Pusat",
    city: "Jakarta Selatan",
    province: "DKI Jakarta",
    phone: "021-5550101",
    whatsapp: "081234567890",
    isActive: true,
    registrationSource: "self_serve",
    createdAt: daysAgoIso(120),
    owner: {
      userId: ownerUser.id,
      username: "owner",
      email: "owner@tunaique.app",
      fullName: "Budi Santoso",
      status: "active",
      role: "owner",
    },
    license: {
      present: true,
      state: "active",
      accessStatus: "full",
      plan: "multi_branch",
      mode: "online",
      startsAt: daysAgoIso(60),
      expiresAt: daysAheadIso(305),
      perpetual: false,
      graceUntil: null,
      deviceSeats: 5,
      activeSeats: 2,
      remainingSeats: 3,
      adminNote: "Paket tahunan aktif",
    },
    devices: { registered: 2, active: 2, lastSeenAt: nowIso(), syncStatus: "synced" },
  },
  {
    id: "01900000-0000-7000-8000-000000000102",
    name: "Kopi Nusantara Kemang",
    city: "Jakarta Selatan",
    province: "DKI Jakarta",
    phone: "021-5550102",
    whatsapp: "081234567890",
    isActive: true,
    registrationSource: "admin",
    createdAt: daysAgoIso(60),
    owner: {
      userId: ownerUser.id,
      username: "owner",
      email: "owner@tunaique.app",
      fullName: "Budi Santoso",
      status: "active",
      role: "owner",
    },
    license: {
      present: true,
      state: "grace",
      accessStatus: "full",
      plan: "starter",
      mode: "online",
      startsAt: daysAgoIso(35),
      expiresAt: daysAgoIso(2),
      perpetual: false,
      graceUntil: daysAheadIso(5),
      deviceSeats: 2,
      activeSeats: 1,
      remainingSeats: 1,
      adminNote: "Menunggu konfirmasi perpanjangan",
    },
    devices: { registered: 1, active: 1, lastSeenAt: nowIso(), syncStatus: "pending" },
  },
  {
    id: "01900000-0000-7000-8000-000000000103",
    name: "Toko Berkah Jaya",
    city: "Bandung",
    province: "Jawa Barat",
    phone: "022-7771234",
    whatsapp: "081398765432",
    isActive: true,
    registrationSource: "admin",
    createdAt: daysAgoIso(240),
    owner: {
      username: "h.rahmat",
      email: "rahmat@berkah.id",
      fullName: "H. Rahmat",
      status: "active",
      role: "owner",
    },
    license: {
      present: true,
      state: "active",
      accessStatus: "full",
      plan: "perpetual",
      mode: "offline",
      startsAt: daysAgoIso(240),
      expiresAt: null,
      perpetual: true,
      graceUntil: null,
      deviceSeats: 1,
      activeSeats: 1,
      remainingSeats: 0,
      adminNote: "Beli putus 1 perangkat",
    },
    devices: { registered: 1, active: 1, lastSeenAt: daysAgoIso(12), syncStatus: "local" },
  },
  {
    id: "01900000-0000-7000-8000-000000000104",
    name: "Warung Maju Bersama",
    city: "Surabaya",
    province: "Jawa Timur",
    phone: "031-8884321",
    whatsapp: "085611223344",
    isActive: true,
    registrationSource: "self_serve",
    createdAt: daysAgoIso(45),
    owner: {
      username: "dewi.maju",
      email: "dewi@maju.id",
      fullName: "Dewi Lestari",
      status: "active",
      role: "owner",
    },
    license: {
      present: true,
      state: "expired",
      accessStatus: "offline_floor",
      plan: "trial",
      mode: "online",
      startsAt: daysAgoIso(45),
      expiresAt: daysAgoIso(15),
      perpetual: false,
      graceUntil: null,
      deviceSeats: 1,
      activeSeats: 0,
      remainingSeats: 1,
      adminNote: "Trial selesai — Offline Floor aktif",
    },
    devices: { registered: 0, active: 0, lastSeenAt: daysAgoIso(15), syncStatus: "offline" },
  },
];

const licenseKeys: LicenseKeyDTO[] = [
  {
    id: "lk-1",
    keyPrefix: "RLY-OFF-9A2F",
    key: "RLY-OFF-9A2F-XXXX",
    plan: "perpetual",
    mode: "offline",
    deviceSeats: 1,
    months: 0,
    createdAt: daysAgoIso(14),
  },
  {
    id: "lk-2",
    keyPrefix: "RLY-ONL-4C81",
    key: "RLY-ONL-4C81-XXXX",
    plan: "starter",
    mode: "online",
    deviceSeats: 2,
    months: 12,
    createdAt: daysAgoIso(7),
  },
];

const auditLogs: Record<string, AuditEntry[]> = {
  "01900000-0000-7000-8000-000000000101": [
    {
      id: "aud-1",
      actorEmail: "admin@tunaique.app",
      action: "license.updated",
      entityType: "license",
      before: { mode: "online", deviceSeats: 3 },
      after: { mode: "online", deviceSeats: 5 },
      createdAt: daysAgoIso(3),
      ip: "10.0.0.1",
    },
    {
      id: "aud-2",
      actorEmail: "admin@tunaique.app",
      action: "tenant.created",
      entityType: "store",
      after: { name: "Kopi Nusantara Pusat" },
      createdAt: daysAgoIso(120),
      ip: "10.0.0.1",
    },
  ],
};

function addAudit(storeId: string, action: string, before: unknown, after: unknown) {
  if (!auditLogs[storeId]) auditLogs[storeId] = [];
  auditLogs[storeId].unshift({
    id: `aud-${Date.now()}`,
    actorEmail: superAdminUser.email,
    action,
    entityType: "license",
    before,
    after,
    createdAt: nowIso(),
    ip: "127.0.0.1",
  });
}

export async function handleMockRequest<T>(
  rawPath: string,
  options: {
    method?: string;
    body?: unknown;
    storeId?: string | null;
    tokenOverride?: string | null;
  } = {},
): Promise<T> {
  if (typeof window !== "undefined") {
    await new Promise((r) => window.setTimeout(r, 100));
  }

  const [pathOnly, queryString] = rawPath.split("?");
  const params = new URLSearchParams(queryString || "");
  const method = (options.method || "GET").toUpperCase();
  const body = (options.body ?? {}) as Record<string, unknown>;

  // Auth
  if (method === "GET" && pathOnly === "/auth/config") {
    return { googleClientId: "mock-google-client-id" } as T;
  }

  if (method === "POST" && pathOnly === "/auth/google") {
    const newStoreId = `store-google-${Date.now()}`;
    const newStore: AuthStore = {
      id: newStoreId,
      name: "", // Empty on purpose so the dashboard setup flow can be tested in mock mode.
      role: "owner",
      timezone: "Asia/Jakarta",
      currency: "IDR",
    };
    const newUser: AuthUser = {
      id: `user-google-${Date.now()}`,
      username: "google_owner",
      email: "google.owner@gmail.com",
      fullName: "Pemilik Google",
      isSuperAdmin: false,
      status: "active",
    };
    tenants.unshift({
      id: newStoreId,
      name: "",
      city: "",
      province: "",
      phone: "",
      whatsapp: "",
      isActive: true,
      registrationSource: "self_serve",
      createdAt: nowIso(),
      owner: {
        userId: newUser.id,
        username: newUser.username,
        email: newUser.email,
        fullName: newUser.fullName,
        status: "active",
        role: "owner",
      },
      license: {
        present: true,
        state: "active",
        accessStatus: "full",
        plan: "trial",
        mode: "online",
        startsAt: nowIso(),
        expiresAt: daysAheadIso(30),
        perpetual: false,
        graceUntil: null,
        deviceSeats: 1,
        activeSeats: 0,
        remainingSeats: 1,
        adminNote: "Trial 30 hari (Google)",
      },
      devices: { registered: 0, active: 0, syncStatus: "pending" },
    });
    return {
      accessToken: "mock-owner-token",
      refreshToken: "mock-owner-refresh",
      expiresIn: 43200,
      refreshExpiresIn: 604800,
      user: newUser,
      stores: [newStore],
      nextStep: "open_console",
    } satisfies AuthResult as T;
  }

  if (method === "POST" && pathOnly === "/auth/register") {
    const reg = body as unknown as RegisterRequest;
    const newStoreId = `store-${Date.now()}`;
    const newStore: AuthStore = {
      id: newStoreId,
      name: reg.store?.name?.trim() || "",
      role: "owner",
      timezone: reg.store?.timezone || "Asia/Jakarta",
      currency: "IDR",
    };
    const newUser: AuthUser = {
      id: `user-${Date.now()}`,
      username: reg.owner?.username || "owner_baru",
      email: reg.owner?.email || "baru@tunaique.app",
      fullName: reg.owner?.fullName || "Owner Baru",
      isSuperAdmin: false,
      status: "active",
    };
    tenants.unshift({
      id: newStoreId,
      name: newStore.name,
      city: reg.store?.city || "",
      province: reg.store?.province || "",
      phone: reg.store?.phone || "",
      whatsapp: reg.store?.whatsapp || "",
      isActive: true,
      registrationSource: "self_serve",
      createdAt: nowIso(),
      owner: {
        userId: newUser.id,
        username: newUser.username,
        email: newUser.email,
        fullName: newUser.fullName,
        status: "active",
        role: "owner",
      },
      license: {
        present: true,
        state: "active",
        accessStatus: "full",
        plan: "trial",
        mode: "online",
        startsAt: nowIso(),
        expiresAt: daysAheadIso(30),
        perpetual: false,
        graceUntil: null,
        deviceSeats: 1,
        activeSeats: 0,
        remainingSeats: 1,
        adminNote: "Trial 30 hari",
      },
      devices: { registered: 0, active: 0, syncStatus: "pending" },
    });
    return {
      accessToken: "mock-owner-token",
      refreshToken: "mock-owner-refresh",
      expiresIn: 43200,
      refreshExpiresIn: 604800,
      user: newUser,
      stores: [newStore],
      nextStep: "open_console",
    } satisfies AuthResult as T;
  }

  if (method === "POST" && pathOnly === "/auth/login") {
    const handle = String(body.username || body.email || "")
      .toLowerCase()
      .trim();
    if (handle === "admin@tunaique.app" || handle === "superadmin") {
      return {
        accessToken: "mock-superadmin-token",
        refreshToken: "mock-superadmin-refresh",
        expiresIn: 3600,
        refreshExpiresIn: 7200,
        user: superAdminUser,
        stores: [],
        nextStep: "open_console",
      } satisfies AuthResult as T;
    }
    if (handle === "siti@tunaique.app" || handle === "siti.admin" || handle === "admin") {
      return {
        accessToken: "mock-admin-token",
        refreshToken: "mock-admin-refresh",
        expiresIn: 43200,
        refreshExpiresIn: 604800,
        user: {
          id: "01900000-0000-7000-8000-000000000002",
          username: "siti.admin",
          email: "siti@tunaique.app",
          fullName: "Siti Rahma",
          phone: "081298765432",
          isSuperAdmin: false,
          status: "active",
          lastLoginAt: nowIso(),
        },
        stores: [{ ...ownerStores[0], role: "admin" }],
        nextStep: "open_console",
      } satisfies AuthResult as T;
    }
    if (handle === "kasir@tunaique.app" || handle === "kasir" || handle === "andi.kasir") {
      return {
        accessToken: "mock-kasir-token",
        refreshToken: "mock-kasir-refresh",
        expiresIn: 43200,
        refreshExpiresIn: 604800,
        user: {
          id: "01900000-0000-7000-8000-000000000003",
          username: "andi.kasir",
          email: "kasir@tunaique.app",
          fullName: "Andi Wijaya",
          phone: "081200001111",
          isSuperAdmin: false,
          status: "active",
          lastLoginAt: nowIso(),
        },
        stores: [{ ...ownerStores[0], role: "kasir" }],
        nextStep: "open_console",
      } satisfies AuthResult as T;
    }
    if (handle === "single@tunaique.app" || handle === "single") {
      return {
        accessToken: "mock-owner-token",
        refreshToken: "mock-owner-refresh",
        expiresIn: 43200,
        refreshExpiresIn: 604800,
        user: { ...ownerUser, email: "single@tunaique.app" },
        stores: [ownerStores[0]],
        nextStep: "open_console",
      } satisfies AuthResult as T;
    }
    return {
      accessToken: "mock-owner-token",
      refreshToken: "mock-owner-refresh",
      expiresIn: 43200,
      refreshExpiresIn: 604800,
      user: ownerUser,
      stores: ownerStores,
      nextStep: "select_store",
    } satisfies AuthResult as T;
  }

  if (method === "POST" && pathOnly === "/auth/refresh") {
    return {
      accessToken: "mock-owner-token",
      refreshToken: "mock-owner-refresh",
      expiresIn: 43200,
      refreshExpiresIn: 604800,
      user: ownerUser,
      stores: ownerStores,
      nextStep: "select_store",
    } satisfies AuthResult as T;
  }

  if (method === "POST" && pathOnly === "/auth/logout") {
    return undefined as T;
  }

  if (method === "POST" && pathOnly === "/auth/forgot-password") {
    const lang = body.locale === "en" ? "en" : "id";
    const prefix = lang === "en" ? "/en" : "";
    return {
      message:
        lang === "en"
          ? "If the email is registered, a reset link has been sent."
          : "Jika email terdaftar, tautan reset telah dikirim.",
      resetLink: `${prefix}/reset-password?token=mock-reset-token`,
    } as T;
  }

  if (method === "POST" && pathOnly === "/auth/verify-email") {
    const token = String(body.token ?? "").trim();
    if (!token) {
      throw new ApiError(
        401,
        {
          title: "Invalid token",
          detail: "Verification token is required.",
          code: "UNAUTHORIZED",
        },
        "Verification token is required.",
      );
    }
    return { message: "Email berhasil diverifikasi." } as T;
  }

  if (method === "POST" && pathOnly === "/auth/resend-verification") {
    const lang = body.locale === "en" ? "en" : "id";
    const prefix = lang === "en" ? "/en" : "";
    return {
      message:
        lang === "en"
          ? "If the email is registered and unverified, a verification link has been sent."
          : "Jika email terdaftar dan belum diverifikasi, tautan verifikasi telah dikirim.",
      verifyLink: `${prefix}/verify-email?token=mock-verify-token`,
    } as T;
  }

  if (method === "POST" && pathOnly === "/auth/reset-password") {
    const token = String(body.token ?? "").trim();
    const newPassword = String(body.newPassword ?? "");
    if (!token) {
      throw new ApiError(
        401,
        {
          title: "Invalid token",
          detail: "Reset token is required.",
          code: "UNAUTHORIZED",
        },
        "Reset token is required.",
      );
    }
    if (newPassword.length < 8) {
      throw new ApiError(
        422,
        {
          title: "Validation failed",
          detail: "Password must be at least 8 characters.",
          code: "VALIDATION_FAILED",
        },
        "Password must be at least 8 characters.",
      );
    }
    return { message: "Password berhasil diperbarui." } as T;
  }

  if (method === "GET" && pathOnly === "/auth/me") {
    const isOps = options.tokenOverride === "mock-superadmin-token";
    const isKasir = options.tokenOverride === "mock-kasir-token";
    const isAdmin = options.tokenOverride === "mock-admin-token";
    const user = isOps
      ? superAdminUser
      : isKasir
        ? {
            id: "01900000-0000-7000-8000-000000000003",
            username: staffList[2]?.username ?? "andi.kasir",
            email: staffList[2]?.email ?? "kasir@tunaique.app",
            fullName: staffList[2]?.fullName ?? "Andi Wijaya",
            phone: staffList[2]?.phone ?? "081200001111",
            isSuperAdmin: false,
            status: "active",
          }
        : isAdmin
          ? {
              id: "01900000-0000-7000-8000-000000000002",
              username: staffList[1]?.username ?? "siti.admin",
              email: staffList[1]?.email ?? "siti@tunaique.app",
              fullName: staffList[1]?.fullName ?? "Siti Rahma",
              phone: staffList[1]?.phone ?? "081298765432",
              isSuperAdmin: false,
              status: "active",
            }
          : ownerUser;
    return {
      user,
      memberships: isOps
        ? []
        : isKasir
          ? [
              {
                storeId: ownerStores[0].id,
                storeName: ownerStores[0].name,
                role: "kasir",
                status: "active",
              },
            ]
          : isAdmin
            ? [
                {
                  storeId: ownerStores[0].id,
                  storeName: ownerStores[0].name,
                  role: "admin",
                  status: "active",
                },
              ]
            : ownerStores.map((s) => ({
                storeId: s.id,
                storeName: s.name,
                role: s.role,
                status: "active",
              })),
    } as T;
  }

  if (method === "POST" && pathOnly === "/auth/change-password") {
    const current = String(body.currentPassword || "");
    const next = String(body.newPassword || "");
    if (!current) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Password saat ini wajib diisi." },
        "Validation failed",
      );
    }
    if (next.length < 8) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Password baru minimal 8 karakter." },
        "Validation failed",
      );
    }
    return { changed: true } as T;
  }

  // Owner Reports
  if (pathOnly === "/reports/multi-store/dashboard") {
    return {
      period: { from: "2026-12-20", to: "2026-12-26" },
      total: 48_650_000,
      storeCount: 2,
      stores: [
        {
          storeId: "store-1",
          storeName: "Kopi Tunaique Pusat",
          revenue: 31_400_000,
          taxTotal: 0,
          transactionCount: 540,
          itemsSold: 1_210,
          cogs: 18_840_000,
          grossProfit: 12_560_000,
        },
        {
          storeId: "store-2",
          storeName: "Kopi Tunaique Selatan",
          revenue: 17_250_000,
          taxTotal: 0,
          transactionCount: 302,
          itemsSold: 675,
          cogs: 10_350_000,
          grossProfit: 6_900_000,
        },
      ],
    } as T;
  }

  if (pathOnly === "/reports/multi-store/sales-trend") {
    return {
      period: { from: "2026-12-20", to: "2026-12-26" },
      timeline: [
        {
          date: "2026-12-20",
          revenue: 5_200_000,
          expense: 0,
          transactionCount: 92,
          itemsSold: 204,
        },
        {
          date: "2026-12-21",
          revenue: 6_800_000,
          expense: 0,
          transactionCount: 118,
          itemsSold: 263,
        },
        {
          date: "2026-12-22",
          revenue: 6_100_000,
          expense: 0,
          transactionCount: 105,
          itemsSold: 231,
        },
        {
          date: "2026-12-23",
          revenue: 7_450_000,
          expense: 0,
          transactionCount: 129,
          itemsSold: 288,
        },
        {
          date: "2026-12-24",
          revenue: 8_200_000,
          expense: 0,
          transactionCount: 141,
          itemsSold: 315,
        },
        {
          date: "2026-12-25",
          revenue: 7_900_000,
          expense: 0,
          transactionCount: 136,
          itemsSold: 304,
        },
        {
          date: "2026-12-26",
          revenue: 7_000_000,
          expense: 0,
          transactionCount: 121,
          itemsSold: 280,
        },
      ],
      byStore: [],
    } as T;
  }

  if (pathOnly === "/reports/dashboard") {
    return {
      date: "2026-12-26",
      period: { from: "2026-11-27", to: "2026-12-26" },
      summaryCards: {
        todaySales: 1_600_000,
        todaySalesCount: 312,
        todayItemsSold: 420,
        avgTransaction: 45_673,
        salesTrendPct: 8.4,
      },
      revenue: 14_250_000,
      cogs: 8_550_000,
      grossProfit: 5_700_000,
      opex: 1_450_000,
      netProfit: 4_250_000,
      itemsSold: 420,
      expenses: 1_450_000,
    } as T;
  }

  if (pathOnly === "/reports/sales-trend") {
    return {
      data: [
        { date: "2026-12-20", revenue: 1_850_000, expense: 0, transactionCount: 41, itemsSold: 85 },
        {
          date: "2026-12-21",
          revenue: 2_300_000,
          expense: 0,
          transactionCount: 52,
          itemsSold: 109,
        },
        { date: "2026-12-22", revenue: 1_920_000, expense: 0, transactionCount: 43, itemsSold: 91 },
        { date: "2026-12-23", revenue: 2_140_000, expense: 0, transactionCount: 48, itemsSold: 99 },
        {
          date: "2026-12-24",
          revenue: 2_480_000,
          expense: 0,
          transactionCount: 56,
          itemsSold: 121,
        },
        { date: "2026-12-25", revenue: 1_960_000, expense: 0, transactionCount: 44, itemsSold: 93 },
        { date: "2026-12-26", revenue: 1_600_000, expense: 0, transactionCount: 38, itemsSold: 78 },
      ],
    } as T;
  }

  if (pathOnly === "/reports/device-performance") {
    return {
      data: [
        { deviceName: "Terminal Kasir 01 (Depan)", transactionCount: 204, revenue: 9_420_000 },
        { deviceName: "Terminal Kasir 02 (Bar)", transactionCount: 108, revenue: 4_830_000 },
      ],
    } as T;
  }

  if (pathOnly === "/reports/top-products") {
    return {
      data: [
        {
          code: "BRG-001",
          name: "Es Kopi Susu Gula Aren",
          qtySold: 148,
          qtyRefunded: 0,
          revenue: 3_700_000,
          cogs: 1_628_000,
          grossProfit: 2_072_000,
        },
        {
          code: "BRG-002",
          name: "Butter Croissant",
          qtySold: 62,
          qtyRefunded: 0,
          revenue: 2_170_000,
          cogs: 955_000,
          grossProfit: 1_215_000,
        },
        {
          code: "BRG-003",
          name: "Matcha Latte",
          qtySold: 54,
          qtyRefunded: 0,
          revenue: 1_728_000,
          cogs: 760_000,
          grossProfit: 968_000,
        },
        {
          code: "BRG-004",
          name: "Americano Iced",
          qtySold: 49,
          qtyRefunded: 0,
          revenue: 1_078_000,
          cogs: 474_000,
          grossProfit: 604_000,
        },
      ],
    } as T;
  }

  if (pathOnly === "/reports/profit") {
    const completed = mockTransactions.filter((t) => t.status === "completed");
    const revenue =
      completed.reduce((acc, t) => acc + t.subtotal - t.discountAmount, 0) + 12_850_000;
    const cogs = Math.round(revenue * 0.44);
    const expenses = 1_450_000;
    const grossProfit = revenue - cogs;
    const netProfit = grossProfit - expenses;
    const refunds = mockTransactions
      .filter((t) => t.status === "refunded" || t.status === "partially_refunded")
      .reduce((acc, t) => acc + (t.adjustments ?? []).reduce((a, x) => a + x.amount, 0), 0);
    return {
      revenue,
      cogs,
      grossProfit,
      expenses,
      netProfit,
      refunds,
      marginPercent: revenue > 0 ? Math.round((grossProfit * 100) / revenue) : 0,
    } as T;
  }

  if (pathOnly === "/reports/payment-breakdown") {
    const cashTotal =
      mockTransactions
        .filter((t) => t.status === "completed" && t.paymentMethod === "cash")
        .reduce((acc, t) => acc + t.total, 0) + 8_400_000;
    const qrisTotal =
      mockTransactions
        .filter((t) => t.status === "completed" && t.paymentMethod === "qris")
        .reduce((acc, t) => acc + t.total, 0) + 5_850_000;
    return {
      period: { from: "2026-12-20", to: "2026-12-26" },
      total: cashTotal + qrisTotal,
      data: [
        {
          method: "cash",
          amount: cashTotal,
          transactionCount: 194,
          avgAmount: Math.round(cashTotal / 194),
          discountTotal: 0,
          taxTotal: 0,
        },
        {
          method: "qris",
          amount: qrisTotal,
          transactionCount: 118,
          avgAmount: Math.round(qrisTotal / 118),
          discountTotal: 0,
          taxTotal: 0,
        },
      ],
    } as T;
  }

  if (pathOnly === "/reports/expense-breakdown") {
    return {
      period: { from: "2026-12-20", to: "2026-12-26" },
      total: 1_450_000,
      data: [
        { categoryName: "Bahan Baku", amount: 950_000, count: 6, percentage: 65.5 },
        { categoryName: "Listrik & Air", amount: 300_000, count: 2, percentage: 20.7 },
        { categoryName: "Operasional", amount: 200_000, count: 3, percentage: 13.8 },
      ],
    } as T;
  }

  if (pathOnly === "/reports/cashier-performance") {
    return {
      data: [
        {
          userId: "01900000-0000-7000-8000-000000000003",
          name: "Andi Wijaya",
          transactionCount: 215,
          revenue: 9_850_000,
          itemsSold: 412,
          discountTotal: 150_000,
          taxTotal: 0,
        },
        {
          userId: "01900000-0000-7000-8000-000000000002",
          name: "Siti Rahma",
          transactionCount: 97,
          revenue: 4_400_000,
          itemsSold: 186,
          discountTotal: 50_000,
          taxTotal: 0,
        },
      ],
    } as T;
  }

  if (pathOnly === "/reports/inventory-value") {
    const totalUnits = products.reduce((acc, p) => acc + p.stock, 0);
    const totalValueAtCost = products.reduce((acc, p) => acc + p.stock * (p.buyPrice ?? 0), 0);
    const totalValueAtRetail = products.reduce((acc, p) => acc + p.stock * p.sellPrice, 0);
    return {
      totalItems: products.length,
      totalUnits,
      totalValueAtCost,
      totalValueAtRetail,
      oversoldCount: 0,
      byCategory: [],
    } as T;
  }

  if (pathOnly === "/reports/inventory-alerts") {
    return {
      lowStock: products.filter((p) => p.stock > 0 && p.stock <= (p.minStock ?? 0)),
      outOfStock: products.filter((p) => p.stock <= 0),
    } as T;
  }

  // Staff
  if (method === "GET" && pathOnly === "/users") {
    return { data: staffList } as T;
  }
  const userPatchMatch = pathOnly.match(/^\/users\/([^/]+)$/);
  if (userPatchMatch && method === "PATCH") {
    const id = userPatchMatch[1];
    const target = staffList.find((u) => u.id === id);
    if (target) {
      if (body.fullName !== undefined) target.fullName = String(body.fullName);
      if (body.username !== undefined) target.username = String(body.username);
      if (body.email !== undefined) target.email = String(body.email);
      if (body.phone !== undefined) target.phone = String(body.phone);
      if (id === ownerUser.id) {
        if (body.fullName !== undefined) ownerUser.fullName = String(body.fullName);
        if (body.username !== undefined) ownerUser.username = String(body.username);
        if (body.email !== undefined) ownerUser.email = String(body.email);
        if (body.phone !== undefined) ownerUser.phone = String(body.phone);
      }
      return target as T;
    }
    return {
      id,
      fullName: String(body.fullName ?? ownerUser.fullName),
      username: String(body.username ?? ownerUser.username),
      email: String(body.email ?? ownerUser.email),
      phone: body.phone !== undefined ? String(body.phone) : ownerUser.phone,
      status: "active",
    } as T;
  }
  if (method === "POST" && pathOnly === "/users") {
    const newUser: UserDTO = {
      id: `user-${Date.now()}`,
      fullName: String(body.fullName || "Staf Baru"),
      username: String(body.username || "staf"),
      email: String(body.email || "staf@tunaique.app"),
      role: (body.role as UserDTO["role"]) || "kasir",
      status: "active",
      memberships: [
        {
          storeId: ownerStores[0].id,
          storeName: ownerStores[0].name,
          role: (body.role as UserDTO["role"]) || "kasir",
          status: "active",
        },
      ],
    };
    staffList.push(newUser);
    return newUser as T;
  }
  const resetPwdMatch = pathOnly.match(/^\/users\/([^/]+)\/reset-password$/);
  if (resetPwdMatch && method === "POST") {
    return { reset: true } as T;
  }
  const addMembershipMatch = pathOnly.match(/^\/users\/([^/]+)\/memberships$/);
  if (addMembershipMatch && method === "POST") {
    const user = staffList.find((u) => u.id === addMembershipMatch[1]);
    if (user) {
      const storeId = String(options.storeId || body.storeId || "");
      const store = ownerStores.find((s) => s.id === storeId);
      const memberships = user.memberships ?? [];
      if (storeId && !memberships.some((m) => m.storeId === storeId)) {
        memberships.push({
          storeId,
          storeName: store?.name,
          role: (body.role as UserDTO["role"]) || user.role || "kasir",
          status: "active",
        });
      }
      user.memberships = memberships;
    }
    return undefined as T;
  }
  const delMembershipMatch = pathOnly.match(/^\/users\/([^/]+)\/memberships\/([^/]+)$/);
  if (delMembershipMatch && method === "DELETE") {
    const [, userId, storeId] = delMembershipMatch;
    const user = staffList.find((u) => u.id === userId);
    if (user && user.memberships) {
      user.memberships = user.memberships.filter((m) => m.storeId !== storeId);
    }
    return { deleted: true } as T;
  }
  if (method === "PATCH" && pathOnly.startsWith("/users/")) {
    const id = pathOnly.slice("/users/".length);
    const updatedUsername =
      body.username !== undefined ? String(body.username).toLowerCase().trim() : undefined;
    const t = tenants.find((item) => item.owner.userId === id);
    if (t && updatedUsername) {
      t.owner.username = updatedUsername;
    }
    return {
      id,
      username: updatedUsername ?? "",
      fullName: body.fullName !== undefined ? String(body.fullName) : "",
      email: body.email !== undefined ? String(body.email) : "",
      isSuperAdmin: false,
      status: "active",
    } satisfies AuthUser as T;
  }

  if (method === "DELETE" && pathOnly.startsWith("/users/")) {
    const id = pathOnly.split("/")[2];
    const target = staffList.find((u) => u.id === id);
    if (target) target.status = "inactive";
    return { deleted: true } as T;
  }

  // Categories & Units
  if (method === "GET" && pathOnly === "/categories") {
    return { data: mockCategories } as T;
  }
  if (method === "POST" && pathOnly === "/categories") {
    const name = String(body.name || "").trim();
    if (!name) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Nama kategori wajib diisi." },
        "Validation failed",
      );
    }
    const cat: CategoryDTO = {
      id: `cat-${Date.now()}`,
      name,
      slug: slugify(name),
      isActive: true,
      serverSeq: mockCategories.length + 1,
    };
    mockCategories.push(cat);
    return cat as T;
  }
  const catMatch = pathOnly.match(/^\/categories\/([^/]+)$/);
  if (catMatch && method === "PATCH") {
    const cat = mockCategories.find((c) => c.id === catMatch[1]);
    if (!cat)
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Kategori tidak ditemukan." },
        "Not found",
      );
    if (body.name !== undefined) {
      cat.name = String(body.name).trim();
      cat.slug = slugify(cat.name);
      for (const p of products) {
        if (p.categoryId === cat.id) p.categoryName = cat.name;
      }
    }
    return cat as T;
  }
  if (catMatch && method === "DELETE") {
    const idx = mockCategories.findIndex((c) => c.id === catMatch[1]);
    if (idx >= 0) mockCategories.splice(idx, 1);
    return { softDeleted: true } as T;
  }

  if (method === "GET" && pathOnly === "/units") {
    return { data: mockUnits } as T;
  }
  if (method === "POST" && pathOnly === "/units") {
    const name = String(body.name || "").trim();
    if (!name) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Nama satuan wajib diisi." },
        "Validation failed",
      );
    }
    const unit: UnitDTO = {
      id: `unit-${Date.now()}`,
      name,
      serverSeq: mockUnits.length + 1,
    };
    mockUnits.push(unit);
    return unit as T;
  }
  const unitMatch = pathOnly.match(/^\/units\/([^/]+)$/);
  if (unitMatch && method === "PATCH") {
    const unit = mockUnits.find((u) => u.id === unitMatch[1]);
    if (!unit)
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Satuan tidak ditemukan." },
        "Not found",
      );
    if (body.name !== undefined) {
      unit.name = String(body.name).trim();
      for (const p of products) {
        if (p.unitId === unit.id) p.unitName = unit.name;
      }
    }
    return unit as T;
  }
  if (unitMatch && method === "DELETE") {
    const idx = mockUnits.findIndex((u) => u.id === unitMatch[1]);
    if (idx >= 0) mockUnits.splice(idx, 1);
    return { softDeleted: true } as T;
  }

  // Products & Stock & Media
  if (method === "GET" && pathOnly === "/products") {
    const q = (params.get("search") || "").toLowerCase().trim();
    const catId = params.get("categoryId") || "";
    const lowOnly = params.get("lowStock") === "true";
    const list = products.filter((p) => {
      if (
        q &&
        !p.name.toLowerCase().includes(q) &&
        !(p.code ?? "").toLowerCase().includes(q) &&
        !(p.barcode ?? "").toLowerCase().includes(q)
      ) {
        return false;
      }
      if (catId && p.categoryId !== catId) return false;
      if (lowOnly && p.stock > (p.minStock ?? 0)) return false;
      return true;
    });
    return { data: list } as T;
  }
  if (method === "GET" && pathOnly === "/products/low-stock") {
    return { data: products.filter((p) => p.stock <= (p.minStock ?? 0)) } as T;
  }
  if (method === "GET" && pathOnly === "/products/lookup") {
    const barcode = (params.get("barcode") || params.get("q") || "").trim();
    const found = products.find((p) => p.barcode === barcode || p.code === barcode);
    if (!found) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: `Barcode "${barcode}" tidak ditemukan.` },
        "Not found",
      );
    }
    return found as T;
  }
  if (
    method === "GET" &&
    (pathOnly === "/products/import-template" || pathOnly === "/products/export")
  ) {
    return mockXlsxBlob() as T;
  }
  if (method === "POST" && pathOnly === "/products/import") {
    const report: ImportReportDTO = {
      totalRows: 3,
      created: 2,
      updated: 0,
      failed: 1,
      errors: [{ row: 3, field: "sellPrice", message: "Harga jual harus angka positif" }],
    };
    return report as T;
  }
  if (method === "POST" && pathOnly === "/products") {
    if (body.stock !== undefined) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "stock is not allowed on create; use openingStock" },
        "Validation failed",
      );
    }
    const category = mockCategories.find((c) => c.id === body.categoryId);
    const unit = mockUnits.find((u) => u.id === body.unitId);
    const openingStock = Number(body.openingStock ?? 0);
    const minStock = Number(body.minStock ?? 0);
    const createdProduct: ProductDTO = {
      id: `p-${Date.now()}`,
      name: String(body.name || "Produk Baru"),
      code: body.code ? String(body.code) : undefined,
      barcode: body.barcode ? String(body.barcode) : undefined,
      categoryId: category?.id ?? null,
      categoryName: category?.name ?? (body.categoryName ? String(body.categoryName) : undefined),
      unitId: unit?.id ?? null,
      unitName: unit?.name ?? (body.unitName ? String(body.unitName) : undefined),
      sellPrice: Number(body.sellPrice ?? 0),
      buyPrice: body.buyPrice !== undefined ? Number(body.buyPrice) : undefined,
      stock: openingStock,
      minStock,
      isLowStock: openingStock <= minStock,
      description: body.description ? String(body.description) : undefined,
      isActive: true,
    };
    products.unshift(createdProduct);
    if (openingStock > 0) {
      recordMovement(createdProduct.id, "initial", openingStock, openingStock, "Stok awal produk");
    }
    return createdProduct as T;
  }
  const productAdjustMatch = pathOnly.match(/^\/products\/([^/]+)\/stock-adjust$/);
  if (productAdjustMatch && method === "POST") {
    const target = products.find((p) => p.id === productAdjustMatch[1]);
    if (!target) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Produk tidak ditemukan." },
        "Not found",
      );
    }
    const note = String(body.note || "").trim();
    const type = String(body.type || "");
    let delta = 0;
    if (type === "opname") {
      const targetQty = Number(body.targetQty);
      if (!Number.isFinite(targetQty) || targetQty < 0) {
        throw new ApiError(
          422,
          { code: "VALIDATION_FAILED", detail: "targetQty harus >= 0." },
          "Validation failed",
        );
      }
      delta = Math.round(targetQty) - target.stock;
    } else if (type === "adjustment") {
      delta = Math.round(Number(body.delta));
      if (!Number.isFinite(delta) || delta === 0) {
        throw new ApiError(
          422,
          { code: "VALIDATION_FAILED", detail: "delta tidak boleh 0." },
          "Validation failed",
        );
      }
    } else {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "type harus adjustment atau opname." },
        "Validation failed",
      );
    }
    const after = target.stock + delta;
    if (after < 0) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Stok tidak boleh menjadi negatif." },
        "Validation failed",
      );
    }
    target.stock = after;
    target.isLowStock = target.stock <= (target.minStock ?? 0);
    recordMovement(target.id, type, delta, after, note, "manual");
    return target as T;
  }
  const productMovementsMatch = pathOnly.match(/^\/products\/([^/]+)\/movements$/);
  if (productMovementsMatch && method === "GET") {
    return { data: mockMovements[productMovementsMatch[1]] ?? [] } as T;
  }
  const productImageMatch = pathOnly.match(/^\/products\/([^/]+)\/image$/);
  if (productImageMatch && method === "POST") {
    const target = products.find((p) => p.id === productImageMatch[1]);
    if (!target) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Produk tidak ditemukan." },
        "Not found",
      );
    }
    const initials = target.name
      .split(" ")
      .slice(0, 2)
      .map((w) => w[0] ?? "")
      .join("")
      .toUpperCase();
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120"><rect width="120" height="120" rx="16" fill="#0f766e"/><text x="60" y="68" text-anchor="middle" font-size="36" font-family="sans-serif" fill="#ffffff">${initials}</text></svg>`;
    target.imageUrl = `data:image/svg+xml;utf8,${encodeURIComponent(svg)}`;
    return { imageUrl: target.imageUrl } as T;
  }
  const productPatchMatch = pathOnly.match(/^\/products\/([^/]+)$/);
  if (productPatchMatch && method === "PATCH") {
    const target = products.find((p) => p.id === productPatchMatch[1]);
    if (target) {
      if (body.name !== undefined) target.name = String(body.name);
      if (body.code !== undefined) target.code = String(body.code) || undefined;
      if (body.barcode !== undefined) target.barcode = String(body.barcode) || undefined;
      if (body.categoryId !== undefined) {
        const cat = mockCategories.find((c) => c.id === body.categoryId);
        target.categoryId = cat?.id ?? null;
        target.categoryName = cat?.name;
      } else if (body.categoryName !== undefined) {
        target.categoryName = String(body.categoryName) || undefined;
      }
      if (body.unitId !== undefined) {
        const unit = mockUnits.find((u) => u.id === body.unitId);
        target.unitId = unit?.id ?? null;
        target.unitName = unit?.name;
      }
      if (body.sellPrice !== undefined) target.sellPrice = Number(body.sellPrice);
      if (body.buyPrice !== undefined) target.buyPrice = Number(body.buyPrice);
      if (body.minStock !== undefined) {
        target.minStock = Number(body.minStock);
        target.isLowStock = target.stock <= (target.minStock ?? 0);
      }
      if (body.description !== undefined)
        target.description = String(body.description) || undefined;
    }
    return (target ?? {}) as T;
  }
  if (productPatchMatch && method === "DELETE") {
    const idx = products.findIndex((p) => p.id === productPatchMatch[1]);
    if (idx >= 0) products.splice(idx, 1);
    return { softDeleted: true } as T;
  }

  // Transactions & Receipts
  if (method === "POST" && pathOnly === "/transactions/checkout") {
    const rawItems = Array.isArray(body.items)
      ? (body.items as Array<Record<string, unknown>>)
      : [];
    if (rawItems.length === 0) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Keranjang tidak boleh kosong." },
        "Validation failed",
      );
    }
    const paymentMethod = String(body.paymentMethod || "");
    if (paymentMethod !== "cash" && paymentMethod !== "qris") {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Metode pembayaran harus cash atau qris." },
        "Validation failed",
      );
    }
    const settings = getSettings(options.storeId);
    const items = rawItems.map((raw, idx) => {
      const product = products.find((p) => p.id === String(raw.productId));
      if (!product) {
        throw new ApiError(
          404,
          { code: "NOT_FOUND", detail: `Produk ${raw.productId} tidak ditemukan.` },
          "Not found",
        );
      }
      const qty = Math.max(1, Math.round(Number(raw.qty ?? 1)));
      if (product.stock < qty) {
        throw new ApiError(
          409,
          {
            code: "INSUFFICIENT_STOCK",
            detail: `Stok ${product.name} tidak mencukupi (sisa ${product.stock}).`,
          },
          "Insufficient stock",
        );
      }
      return {
        product,
        dto: {
          id: `txi-${Date.now()}-${idx}`,
          productId: product.id,
          productCode: product.code ?? "",
          productName: product.name,
          price: product.sellPrice,
          buyPrice: product.buyPrice ?? 0,
          qty,
          lineTotal: product.sellPrice * qty,
          refundedQty: 0,
        },
      };
    });

    const subtotal = items.reduce((acc, x) => acc + x.dto.lineTotal, 0);
    const discountType = String(body.discountType || "");
    const discountValue = Number(body.discountValue ?? 0);
    const money = computeMoneyPreview(subtotal, {
      discountType,
      discountValue,
      taxRate: settings.tax.taxRate,
      priceRounding: settings.tax.priceRounding,
    });
    const paidAmount =
      paymentMethod === "qris" ? money.total : Math.round(Number(body.paidAmount ?? money.total));
    if (paymentMethod === "cash" && paidAmount < money.total) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Jumlah bayar kurang dari total tagihan." },
        "Validation failed",
      );
    }

    const invNo = renderInvoicePreview(
      settings.store.invoiceFormat,
      settings.store.invoiceSeqWidth,
      invoiceSeqCounter++,
    );
    for (const x of items) {
      x.product.stock -= x.dto.qty;
      x.product.isLowStock = x.product.stock <= (x.product.minStock ?? 0);
      recordMovement(x.product.id, "sale", -x.dto.qty, x.product.stock, invNo, "transaction");
    }

    const isKasir = options.tokenOverride === "mock-kasir-token";
    const isAdmin = options.tokenOverride === "mock-admin-token";
    const txn: TransactionDTO = {
      id: `txn-${Date.now()}`,
      invoiceNo: invNo,
      storeId: options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id,
      cashierId: isKasir
        ? "01900000-0000-7000-8000-000000000003"
        : isAdmin
          ? "01900000-0000-7000-8000-000000000002"
          : ownerUser.id,
      cashierName: isKasir ? "Andi Wijaya" : isAdmin ? "Siti Rahma" : ownerUser.fullName,
      subtotal: money.subtotal,
      discountType,
      discountValue,
      discountAmount: money.discountAmount,
      taxRate: settings.tax.taxRate,
      taxAmount: money.taxAmount,
      roundingDiscount: money.roundingDiscount,
      total: money.total,
      paidAmount,
      changeAmount: Math.max(0, paidAmount - money.total),
      paymentMethod,
      status: "completed",
      note: String(body.note || ""),
      businessDate: todayDateOnly(),
      createdAt: nowIso(),
      itemsSold: items.reduce((acc, x) => acc + x.dto.qty, 0),
      items: items.map((x) => x.dto),
    };
    mockTransactions.unshift(txn);
    return txn as T;
  }

  if (method === "GET" && pathOnly === "/transactions/export") {
    return mockXlsxBlob() as T;
  }

  if (method === "GET" && pathOnly === "/transactions") {
    const q = (params.get("search") || "").toLowerCase().trim();
    const status = (params.get("status") || "").toLowerCase().trim();
    const from = params.get("from") || "";
    const to = params.get("to") || "";
    const filtered = mockTransactions.filter((t) => {
      if (status && t.status.toLowerCase() !== status) return false;
      if (q && !t.invoiceNo.toLowerCase().includes(q) && !t.cashierName.toLowerCase().includes(q))
        return false;
      if (from && t.businessDate < from) return false;
      if (to && t.businessDate > to) return false;
      return true;
    });
    return {
      data: filtered,
      meta: { page: 1, perPage: 50, total: filtered.length, totalPages: 1, hasMore: false },
    } as T;
  }

  const txnReceiptMatch = pathOnly.match(/^\/transactions\/([^/]+)\/receipt$/);
  if (txnReceiptMatch && method === "GET") {
    const txn = mockTransactions.find((t) => t.id === txnReceiptMatch[1]);
    if (!txn)
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Transaksi tidak ditemukan." },
        "Not found",
      );
    const settings = getSettings(txn.storeId);
    if (params.get("format") === "html") {
      return renderReceiptHtml(txn, settings) as T;
    }
    return { store: settings.store, receipt: settings.receipt, transaction: txn } as T;
  }

  const txnVoidMatch = pathOnly.match(/^\/transactions\/([^/]+)\/void$/);
  if (txnVoidMatch && method === "POST") {
    const txn = mockTransactions.find((t) => t.id === txnVoidMatch[1]);
    if (!txn)
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Transaksi tidak ditemukan." },
        "Not found",
      );
    if (txn.status === "voided") {
      throw new ApiError(
        409,
        { code: "STATE_CONFLICT", detail: "Transaksi sudah di-void." },
        "Conflict",
      );
    }
    txn.status = "voided";
    for (const item of txn.items ?? []) {
      const product = products.find((p) => p.id === item.productId);
      if (product) {
        const restoreQty = Math.max(0, item.qty - item.refundedQty);
        product.stock += restoreQty;
        product.isLowStock = product.stock <= (product.minStock ?? 0);
        if (restoreQty > 0) {
          recordMovement(product.id, "void", restoreQty, product.stock, txn.invoiceNo, "void");
        }
      }
    }
    if (!txn.adjustments) txn.adjustments = [];
    txn.adjustments.push({
      id: `adj-${Date.now()}`,
      type: "void",
      atBusinessDate: todayDateOnly(),
      amount: txn.total,
      reason: String(body.reason || "Void oleh admin"),
      actor: ownerUser.fullName,
    });
    return txn as T;
  }

  const txnRefundMatch = pathOnly.match(/^\/transactions\/([^/]+)\/refund$/);
  if (txnRefundMatch && method === "POST") {
    const txn = mockTransactions.find((t) => t.id === txnRefundMatch[1]);
    if (!txn)
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Transaksi tidak ditemukan." },
        "Not found",
      );
    if (txn.status === "voided" || txn.status === "refunded") {
      throw new ApiError(
        409,
        { code: "STATE_CONFLICT", detail: "Transaksi tidak dapat direfund." },
        "Conflict",
      );
    }
    const reason = String(body.reason || "").trim();
    if (!reason) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Alasan refund wajib diisi." },
        "Validation failed",
      );
    }
    const reqItems = Array.isArray(body.items)
      ? (body.items as Array<Record<string, unknown>>)
      : null;
    let refundAmount = 0;
    for (const item of txn.items ?? []) {
      const remaining = Math.max(0, item.qty - item.refundedQty);
      if (remaining === 0) continue;
      let qty = 0;
      if (!reqItems || reqItems.length === 0) {
        qty = remaining;
      } else {
        const match = reqItems.find((r) => String(r.itemId) === item.id);
        if (match) qty = Math.min(remaining, Math.max(0, Math.round(Number(match.qty ?? 0))));
      }
      if (qty > 0) {
        item.refundedQty += qty;
        refundAmount += item.price * qty;
        const product = products.find((p) => p.id === item.productId);
        if (product) {
          product.stock += qty;
          product.isLowStock = product.stock <= (product.minStock ?? 0);
          recordMovement(product.id, "refund", qty, product.stock, txn.invoiceNo, "refund");
        }
      }
    }
    const allRefunded = (txn.items ?? []).every((i) => i.refundedQty >= i.qty);
    txn.status = allRefunded ? "refunded" : "partially_refunded";
    if (!txn.adjustments) txn.adjustments = [];
    txn.adjustments.push({
      id: `adj-${Date.now()}`,
      type: "refund",
      atBusinessDate: todayDateOnly(),
      amount: refundAmount,
      reason,
      actor: ownerUser.fullName,
    });
    return txn as T;
  }

  const txnGetMatch = pathOnly.match(/^\/transactions\/([^/]+)$/);
  if (txnGetMatch && method === "GET") {
    const txn = mockTransactions.find((t) => t.id === txnGetMatch[1]);
    if (!txn)
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Transaksi tidak ditemukan." },
        "Not found",
      );
    return txn as T;
  }

  // Settings & Store Profile
  if (method === "GET" && pathOnly === "/settings") {
    return getSettings(options.storeId) as T;
  }
  if (method === "PATCH" && pathOnly === "/settings") {
    const s = getSettings(options.storeId);
    if (body.name !== undefined) {
      s.store.name = String(body.name);
      const t = tenants.find((item) => item.id === options.storeId);
      if (t) t.name = s.store.name;
    }
    if (body.address !== undefined) s.store.address = String(body.address);
    if (body.phone !== undefined) s.store.phone = String(body.phone);
    if (body.whatsapp !== undefined) s.store.whatsapp = String(body.whatsapp);
    if (body.npwp !== undefined) s.store.npwp = String(body.npwp);
    if (body.timezone !== undefined) s.store.timezone = String(body.timezone);
    if (body.invoiceFormat !== undefined) s.store.invoiceFormat = String(body.invoiceFormat);
    if (body.invoiceSeqWidth !== undefined) s.store.invoiceSeqWidth = Number(body.invoiceSeqWidth);
    if (body.taxRate !== undefined) s.tax.taxRate = String(body.taxRate);
    if (body.priceRounding !== undefined) s.tax.priceRounding = Number(body.priceRounding);
    if (body.maxDiscount !== undefined)
      s.tax.maxDiscount = body.maxDiscount === null ? null : Number(body.maxDiscount);
    if (body.discountType !== undefined) s.tax.discountType = String(body.discountType);
    if (body.autoPrint !== undefined) s.receipt.autoPrint = Boolean(body.autoPrint);
    if (body.footerNote !== undefined) s.receipt.footerNote = String(body.footerNote);
    if (body.paperSize !== undefined) s.printer.paperSize = String(body.paperSize);
    if (body.margin !== undefined) s.printer.margin = Number(body.margin);
    if (body.maxOfflineDays !== undefined) s.offline.maxOfflineDays = Number(body.maxOfflineDays);
    if (body.staleAfterHours !== undefined)
      s.offline.staleAfterHours = Number(body.staleAfterHours);
    if (body.onExceed !== undefined) s.offline.onExceed = String(body.onExceed);
    if (body.tableOrderingEnabled !== undefined || body.storeSlug !== undefined) {
      s.tableOrdering = {
        enabled:
          body.tableOrderingEnabled !== undefined
            ? Boolean(body.tableOrderingEnabled)
            : (s.tableOrdering?.enabled ?? false),
        slug:
          body.storeSlug !== undefined
            ? String(body.storeSlug).trim().toLowerCase()
            : (s.tableOrdering?.slug ?? ""),
      };
    }
    return s as T;
  }

  const publicMenuMatch = pathOnly.match(/^\/public\/tables\/([^/]+)\/menu$/);
  if (publicMenuMatch && method === "GET") {
    const table = mockTables.find((t) => t.qrToken === decodeURIComponent(publicMenuMatch[1]));
    if (!table || !table.isActive) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "QR meja tidak ditemukan." },
        "Not found",
      );
    }
    const s = getSettings(table.storeId);
    const cats = mockCategories.map((c) => ({ id: c.id, name: c.name }));
    const prods = products
      .filter((p) => p.isActive)
      .map((p) => ({
        id: p.id,
        categoryId: p.categoryId ?? null,
        code: p.code,
        name: p.name,
        sellPrice: p.sellPrice,
        imageUrl: p.imageUrl ?? "",
        description: p.description ?? "",
        stock: p.stock,
      }));
    return {
      storeName: s.store.name,
      storeLogo: s.store.logoUrl,
      currency: s.store.currency,
      tableLabel: table.label,
      categories: cats,
      products: prods,
    } as T;
  }

  const publicSlugMenuMatch = pathOnly.match(/^\/public\/stores\/by-slug\/([^/]+)\/menu$/);
  if (publicSlugMenuMatch && method === "GET") {
    const slug = decodeURIComponent(publicSlugMenuMatch[1]).toLowerCase();
    const matchStore = ownerStores.find((st) => getSettings(st.id).tableOrdering?.slug === slug);
    if (!matchStore) {
      throw new ApiError(404, { code: "NOT_FOUND", detail: "Toko tidak ditemukan." }, "Not found");
    }
    const s = getSettings(matchStore.id);
    const cats = mockCategories.map((c) => ({ id: c.id, name: c.name }));
    const prods = products
      .filter((p) => p.isActive)
      .map((p) => ({
        id: p.id,
        categoryId: p.categoryId ?? null,
        code: p.code,
        name: p.name,
        sellPrice: p.sellPrice,
        imageUrl: p.imageUrl ?? "",
        description: p.description ?? "",
        stock: p.stock,
      }));
    return {
      storeName: s.store.name,
      storeLogo: s.store.logoUrl,
      currency: s.store.currency,
      tableLabel: "",
      categories: cats,
      products: prods,
    } as T;
  }

  const publicOrderCreateMatch = pathOnly.match(/^\/public\/tables\/([^/]+)\/orders$/);
  if (publicOrderCreateMatch && method === "POST") {
    const table = mockTables.find(
      (t) => t.qrToken === decodeURIComponent(publicOrderCreateMatch[1]),
    );
    if (!table || !table.isActive) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "QR meja tidak ditemukan." },
        "Not found",
      );
    }
    const rawItems = Array.isArray(body.items) ? body.items : [];
    const items = rawItems.map((raw) => {
      const it = raw as { productId?: string; qty?: number; note?: string };
      const prod = products.find((p) => p.id === it.productId);
      const qty = Math.max(1, Number(it.qty ?? 1));
      return {
        id: `oi-${crypto.randomUUID()}`,
        productId: prod?.id ?? it.productId ?? null,
        productCode: prod?.code ?? "",
        productName: prod?.name ?? "Item",
        price: prod?.sellPrice ?? 0,
        qty,
        note: String(it.note ?? ""),
      };
    });
    const subtotal = items.reduce((sum, i) => sum + i.price * i.qty, 0);
    const created = {
      id: `ord-${crypto.randomUUID()}`,
      storeId: table.storeId,
      tableId: table.id,
      tableLabel: table.label,
      orderNo: `ORD-${String(mockTableOrders.length + 1).padStart(3, "0")}`,
      status: "pending",
      customerName: String(body.customerName ?? ""),
      note: String(body.note ?? ""),
      subtotal,
      transactionId: null,
      items,
      createdAt: nowIso(),
      updatedAt: nowIso(),
    };
    mockTableOrders.push(created);
    return created as T;
  }

  const publicOrderGetMatch = pathOnly.match(/^\/public\/orders\/([^/]+)$/);
  if (publicOrderGetMatch && method === "GET") {
    const order = mockTableOrders.find((o) => o.id === publicOrderGetMatch[1]);
    if (!order) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Pesanan tidak ditemukan." },
        "Not found",
      );
    }
    return order as T;
  }

  // Dining Tables & QR Ordering (mock)
  const tableKey =
    options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
  if (method === "GET" && pathOnly === "/tables") {
    return mockTables.filter((t) => t.storeId === tableKey) as T;
  }
  if (method === "POST" && pathOnly === "/tables") {
    const label = String(body.label ?? "").trim();
    if (!label) {
      throw new ApiError(
        422,
        { code: "VALIDATION_ERROR", detail: "Nama meja wajib diisi." },
        "Validation error",
      );
    }
    const now = nowIso();
    const created = {
      id: `tbl-${crypto.randomUUID()}`,
      storeId: tableKey,
      label,
      qrToken: `mock-${Math.random().toString(36).slice(2, 12)}`,
      isActive: true,
      createdAt: now,
      updatedAt: now,
    };
    mockTables.push(created);
    return created as T;
  }
  const tableRegenMatch = pathOnly.match(/^\/tables\/([^/]+)\/regenerate-qr$/);
  if (tableRegenMatch && method === "POST") {
    const table = mockTables.find((t) => t.id === tableRegenMatch[1] && t.storeId === tableKey);
    if (!table) {
      throw new ApiError(404, { code: "NOT_FOUND", detail: "Meja tidak ditemukan." }, "Not found");
    }
    table.qrToken = `mock-${Math.random().toString(36).slice(2, 12)}`;
    table.updatedAt = nowIso();
    return { ...table } as T;
  }
  const tableMatch = pathOnly.match(/^\/tables\/([^/]+)$/);
  if (tableMatch && method === "PATCH") {
    const table = mockTables.find((t) => t.id === tableMatch[1] && t.storeId === tableKey);
    if (!table) {
      throw new ApiError(404, { code: "NOT_FOUND", detail: "Meja tidak ditemukan." }, "Not found");
    }
    if (body.label !== undefined) table.label = String(body.label).trim();
    if (body.isActive !== undefined) table.isActive = Boolean(body.isActive);
    table.updatedAt = nowIso();
    return { ...table } as T;
  }
  if (tableMatch && method === "DELETE") {
    const idx = mockTables.findIndex((t) => t.id === tableMatch[1] && t.storeId === tableKey);
    if (idx === -1) {
      throw new ApiError(404, { code: "NOT_FOUND", detail: "Meja tidak ditemukan." }, "Not found");
    }
    mockTables.splice(idx, 1);
    return undefined as T;
  }

  const invoicePreviewMatch = pathOnly.match(/^\/stores\/([^/]+)\/invoice-format\/preview$/);
  if (invoicePreviewMatch && method === "POST") {
    const s = getSettings(invoicePreviewMatch[1]);
    const format = String(body.invoiceFormat || s.store.invoiceFormat);
    const width = Number(body.invoiceSeqWidth ?? s.store.invoiceSeqWidth);
    return {
      preview: renderInvoicePreview(format, width, 1),
      invoiceFormat: format,
      invoiceSeqWidth: width,
    } as T;
  }

  const storeMatch = pathOnly.match(/^\/stores\/([^/]+)$/);
  if (storeMatch && method === "GET") {
    const s = getSettings(storeMatch[1]);
    return {
      id: storeMatch[1],
      ...s.store,
      taxRate: s.tax.taxRate,
      priceRounding: s.tax.priceRounding,
    } as T;
  }
  if (storeMatch && method === "PATCH") {
    const s = getSettings(storeMatch[1]);
    if (body.name !== undefined) s.store.name = String(body.name);
    if (body.address !== undefined) s.store.address = String(body.address);
    if (body.phone !== undefined) s.store.phone = String(body.phone);
    if (body.whatsapp !== undefined) s.store.whatsapp = String(body.whatsapp);
    if (body.npwp !== undefined) s.store.npwp = String(body.npwp);
    if (body.timezone !== undefined) s.store.timezone = String(body.timezone);
    return { id: storeMatch[1], ...s.store } as T;
  }

  // Devices & License
  if (method === "GET" && pathOnly === "/sync/devices") {
    const key = options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
    return { data: tenantDevices[key] ?? [] } as T;
  }
  const syncReleaseMatch = pathOnly.match(/^\/sync\/devices\/([^/]+)\/release-seat$/);
  if (method === "POST" && syncReleaseMatch) {
    const key = options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
    const [, devId] = syncReleaseMatch;
    tenantDevices[key] = (tenantDevices[key] ?? []).filter((d) => d.id !== devId);
    const tenant = tenants.find((t) => t.id === key);
    if (tenant) {
      tenant.license.activeSeats = Math.max(0, tenant.license.activeSeats - 1);
      tenant.license.remainingSeats = Math.max(
        0,
        tenant.license.deviceSeats - tenant.license.activeSeats,
      );
      tenant.devices.active = tenantDevices[key].length;
      tenant.devices.registered = tenantDevices[key].length;
    }
    return undefined as T;
  }
  if (method === "GET" && (pathOnly === "/license/status" || pathOnly === "/license/summary")) {
    const key = options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
    const tenant = tenants.find((t) => t.id === key) ?? tenants[0];
    const view: LicenseStatusDTO = {
      state: tenant.license.state,
      plan: tenant.license.plan,
      mode: tenant.license.mode,
      accessStatus: tenant.license.accessStatus,
      startsAt: tenant.license.startsAt,
      expiresAt: tenant.license.expiresAt,
      perpetual: tenant.license.perpetual,
      graceUntil: tenant.license.graceUntil,
      deviceSeats: tenant.license.deviceSeats,
      activeSeats: tenant.license.activeSeats,
      remainingSeats: tenant.license.remainingSeats,
      daysRemaining: tenant.license.expiresAt
        ? Math.max(
            0,
            Math.ceil((new Date(tenant.license.expiresAt).getTime() - Date.now()) / 86400_000),
          )
        : null,
    };
    return view as T;
  }
  if (method === "POST" && pathOnly === "/license/redeem") {
    const rawKey = String(body.key || "")
      .trim()
      .toUpperCase();
    if (!rawKey) {
      throw new ApiError(
        422,
        { code: "VALIDATION_FAILED", detail: "Kode lisensi wajib diisi." },
        "Validation failed",
      );
    }
    const found = licenseKeys.find((k) => k.key?.toUpperCase() === rawKey && !k.redeemedAt);
    const isDemo = rawKey === "RLY-DEMO-2026";
    if (!found && !isDemo) {
      throw new ApiError(
        404,
        { code: "NOT_FOUND", detail: "Kode lisensi tidak valid atau sudah digunakan." },
        "Not found",
      );
    }
    const storeId =
      options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
    const tenant = tenants.find((t) => t.id === storeId) ?? tenants[0];
    if (found) {
      found.redeemedAt = nowIso();
      found.redeemedStoreId = tenant.id;
      tenant.license.plan = found.plan;
      tenant.license.mode = found.mode;
      tenant.license.deviceSeats = found.deviceSeats;
      tenant.license.perpetual = found.mode === "offline";
      tenant.license.expiresAt =
        found.mode === "offline" ? null : daysAheadIso((found.months || 12) * 30);
    } else {
      tenant.license.plan = "multi_branch";
      tenant.license.mode = "online";
      tenant.license.deviceSeats = 5;
      tenant.license.perpetual = false;
      tenant.license.expiresAt = daysAheadIso(365);
    }
    tenant.license.state = "active";
    tenant.license.accessStatus = "full";
    tenant.license.remainingSeats = Math.max(
      0,
      tenant.license.deviceSeats - tenant.license.activeSeats,
    );
    return {
      state: tenant.license.state,
      plan: tenant.license.plan,
      mode: tenant.license.mode,
      accessStatus: tenant.license.accessStatus,
      expiresAt: tenant.license.expiresAt,
      perpetual: tenant.license.perpetual,
      deviceSeats: tenant.license.deviceSeats,
      activeSeats: tenant.license.activeSeats,
      remainingSeats: tenant.license.remainingSeats,
    } as T;
  }
  if (method === "POST" && pathOnly === "/license/revoke") {
    const storeId =
      options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
    const tenant = tenants.find((t) => t.id === storeId) ?? tenants[0];
    tenant.license.state = "revoked";
    tenant.license.accessStatus = "offline_floor";
    return { revoked: true, at: nowIso() } as T;
  }

  // Public pricing catalog (mock mode preview)
  if (method === "GET" && pathOnly === "/public/pricing") {
    return {
      baseMonthlyIdr: 99_000,
      tier2SeatIdr: 59_000,
      tier3SeatIdr: 39_000,
      annualMonths: 10,
    } as T;
  }

  // Billing (mock mode preview)
  if (method === "GET" && pathOnly === "/billing/config") {
    return {
      enabled: true,
      clientKey: "",
      isProduction: false,
      baseMonthlyIdr: 99_000,
      tier2SeatIdr: 59_000,
      tier3SeatIdr: 39_000,
      annualMonths: 10,
    } as T;
  }
  if (method === "GET" && pathOnly === "/billing/orders") {
    const storeId =
      options.storeId && options.storeId !== "all" ? options.storeId : ownerStores[0].id;
    return {
      items: [
        {
          id: "mock-order-1",
          orderCode: "TNQ-20261201-DEMO01",
          storeId,
          planCode: "starter",
          cycle: "annual",
          months: 12,
          deviceSeats: 2,
          amountIdr: 990_000,
          status: "paid",
          provider: "midtrans",
          paymentType: "qris",
          paidAt: daysAgoIso(29),
          createdAt: daysAgoIso(29),
        },
      ],
    } as T;
  }

  // Super Admin
  if (method === "GET" && pathOnly === "/admin/stores") {
    const q = (params.get("search") || "").toLowerCase();
    const filtered = q
      ? tenants.filter(
          (t) => t.name.toLowerCase().includes(q) || t.owner.fullName.toLowerCase().includes(q),
        )
      : tenants;
    return {
      data: filtered,
      meta: { page: 1, perPage: 100, total: filtered.length, totalPages: 1, hasMore: false },
    } as T;
  }

  if (method === "POST" && pathOnly === "/admin/stores") {
    const store = (body.store ?? {}) as Record<string, unknown>;
    const id = `store-${Date.now()}`;
    const mode = String((body.license as Record<string, unknown>)?.mode || "offline");
    const created: TenantSummary = {
      id,
      name: String(store.name || "Toko Manual"),
      city: String(store.city || "Jakarta"),
      province: String(store.province || "DKI Jakarta"),
      phone: String(store.phone || ""),
      whatsapp: String(store.whatsapp || ""),
      isActive: true,
      registrationSource: "admin",
      createdAt: nowIso(),
      owner: {
        username: String(body.username || "owner"),
        email: String(body.email || "owner@toko.id"),
        fullName: String(body.fullName || "Pemilik Toko"),
        status: "active",
        role: "owner",
      },
      license: {
        present: true,
        state: "active",
        accessStatus: "full",
        plan: mode === "offline" ? "perpetual" : "starter",
        mode,
        startsAt: nowIso(),
        expiresAt: mode === "offline" ? null : daysAheadIso(30),
        perpetual: mode === "offline",
        graceUntil: null,
        deviceSeats: Number((body.license as Record<string, unknown>)?.deviceSeats || 1),
        activeSeats: 0,
        remainingSeats: Number((body.license as Record<string, unknown>)?.deviceSeats || 1),
        adminNote: "Dibuat manual dari Ops Console",
      },
      devices: { registered: 0, active: 0, syncStatus: mode === "offline" ? "local" : "pending" },
    };
    tenants.unshift(created);
    addAudit(id, "tenant.provisioned", null, { name: created.name, mode });
    return created as T;
  }

  const licMatch = pathOnly.match(/^\/admin\/stores\/([^/]+)\/license$/);
  if (licMatch) {
    const storeId = licMatch[1];
    const tenant = tenants.find((t) => t.id === storeId);
    if (method === "GET") return (tenant?.license ?? {}) as T;
    if (method === "PUT" && tenant) {
      const before = { ...tenant.license };
      const mode = String(body.mode || tenant.license.mode);
      const seats = Number(body.deviceSeats ?? tenant.license.deviceSeats);
      const perpetual = mode === "offline";
      tenant.license = {
        ...tenant.license,
        mode,
        perpetual,
        plan: perpetual ? "perpetual" : String(body.plan || "starter"),
        deviceSeats: seats,
        remainingSeats: Math.max(0, seats - tenant.license.activeSeats),
        expiresAt: perpetual
          ? null
          : typeof body.expiresAt === "string" && body.expiresAt
            ? body.expiresAt
            : daysAheadIso(30),
        state: "active",
      };
      addAudit(
        storeId,
        "license.updated",
        { mode: before.mode, deviceSeats: before.deviceSeats },
        { mode: tenant.license.mode, deviceSeats: tenant.license.deviceSeats },
      );
      return tenant.license as T;
    }
  }

  const devListMatch = pathOnly.match(/^\/admin\/stores\/([^/]+)\/devices$/);
  if (devListMatch && method === "GET") {
    return { data: tenantDevices[devListMatch[1]] ?? [] } as T;
  }

  const releaseMatch = pathOnly.match(/^\/admin\/stores\/([^/]+)\/devices\/([^/]+)\/release-seat$/);
  if (releaseMatch && method === "POST") {
    if (body.confirmPendingDataLoss !== true) {
      throw new Error("confirmPendingDataLoss must be true");
    }
    const [, storeId, deviceId] = releaseMatch;
    const list = tenantDevices[storeId] ?? [];
    tenantDevices[storeId] = list.filter((d) => d.id !== deviceId);
    const tenant = tenants.find((t) => t.id === storeId);
    if (tenant) {
      tenant.devices.active = tenantDevices[storeId].length;
      tenant.devices.registered = tenantDevices[storeId].length;
      tenant.license.activeSeats = tenantDevices[storeId].length;
      tenant.license.remainingSeats = Math.max(
        0,
        tenant.license.deviceSeats - tenant.license.activeSeats,
      );
    }
    addAudit(storeId, "device.seat_released", { deviceId }, { released: true });
    return { released: true } as T;
  }

  const auditMatch = pathOnly.match(/^\/admin\/stores\/([^/]+)\/audit$/);
  if (auditMatch && method === "GET") {
    return { data: auditLogs[auditMatch[1]] ?? [] } as T;
  }

  if (method === "GET" && pathOnly === "/admin/license-keys") {
    return { data: licenseKeys } as T;
  }

  if (method === "POST" && pathOnly === "/license/keys") {
    const mode = String(body.mode || "online");
    const suffix = Math.random().toString(36).slice(2, 6).toUpperCase();
    const rawKey = `RLY-${mode === "offline" ? "OFF" : "ONL"}-${suffix}-${Math.random().toString(36).slice(2, 6).toUpperCase()}`;
    const key: LicenseKeyDTO = {
      id: `lk-${Date.now()}`,
      keyPrefix: `RLY-${mode === "offline" ? "OFF" : "ONL"}-${suffix}`,
      plan: String(body.plan || (mode === "offline" ? "perpetual" : "starter")),
      mode,
      deviceSeats: Number(body.deviceSeats || 1),
      months: mode === "offline" ? 0 : Number(body.months || 12),
      createdAt: nowIso(),
    };
    licenseKeys.unshift(key);
    return { ...key, key: rawKey } as T;
  }

  return {} as T;
}
