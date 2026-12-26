import type {
  AuditEntry,
  AuthResult,
  AuthStore,
  AuthUser,
  DeviceDTO,
  LicenseKeyDTO,
  ProductDTO,
  RegisterRequest,
  TenantSummary,
  UpdateManifest,
  UserDTO,
} from "@/lib/types";

export const mockUpdateManifest: UpdateManifest = {
  version: "0.1.0",
  pub_date: new Date().toISOString(),
  notes: "Mock release manifest untuk pengujian lokal.",
  platforms: {
    "windows-x86_64": { url: "#mock-download-windows" },
    "darwin-aarch64": { url: "#mock-download-macos" },
    "linux-x86_64": { url: "#mock-download-linux" },
  },
};

const nowIso = () => new Date().toISOString();
const daysAgoIso = (days: number) => new Date(Date.now() - days * 86400_000).toISOString();
const daysAheadIso = (days: number) => new Date(Date.now() + days * 86400_000).toISOString();

const ownerUser: AuthUser = {
  id: "01900000-0000-7000-8000-000000000001",
  username: "owner",
  email: "owner@relaypos.id",
  fullName: "Budi Santoso",
  phone: "081234567890",
  isSuperAdmin: false,
  status: "active",
  lastLoginAt: nowIso(),
};

const superAdminUser: AuthUser = {
  id: "01900000-0000-7000-8000-000000000099",
  username: "superadmin",
  email: "admin@relaypos.id",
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
    email: "siti@relaypos.id",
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
    email: "andi@relaypos.id",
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

const products: ProductDTO[] = [
  {
    id: "p-1",
    code: "KOP-001",
    barcode: "899123456001",
    name: "Es Kopi Susu Gula Aren",
    categoryName: "Kopi",
    sellPrice: 25000,
    buyPrice: 11000,
    stock: 120,
  },
  {
    id: "p-2",
    code: "KOP-002",
    barcode: "899123456002",
    name: "Americano Iced",
    categoryName: "Kopi",
    sellPrice: 22000,
    buyPrice: 8000,
    stock: 95,
  },
  {
    id: "p-3",
    code: "NON-001",
    barcode: "899123456003",
    name: "Matcha Latte",
    categoryName: "Non-Kopi",
    sellPrice: 32000,
    buyPrice: 15000,
    stock: 64,
  },
  {
    id: "p-4",
    code: "PST-001",
    barcode: "899123456004",
    name: "Butter Croissant",
    categoryName: "Pastry",
    sellPrice: 35000,
    buyPrice: 17500,
    stock: 28,
  },
  {
    id: "p-5",
    code: "PST-002",
    barcode: "899123456005",
    name: "Almond Danish",
    categoryName: "Pastry",
    sellPrice: 38000,
    buyPrice: 19000,
    stock: 16,
  },
];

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
      email: "owner@relaypos.id",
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
      email: "owner@relaypos.id",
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
      actorEmail: "admin@relaypos.id",
      action: "license.updated",
      entityType: "license",
      before: { mode: "online", deviceSeats: 3 },
      after: { mode: "online", deviceSeats: 5 },
      createdAt: daysAgoIso(3),
      ip: "10.0.0.1",
    },
    {
      id: "aud-2",
      actorEmail: "admin@relaypos.id",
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
  },
): Promise<T> {
  if (typeof window !== "undefined") {
    await new Promise((r) => window.setTimeout(r, 100));
  }

  const [pathOnly, queryString] = rawPath.split("?");
  const params = new URLSearchParams(queryString || "");
  const method = (options.method || "GET").toUpperCase();
  const body = (options.body ?? {}) as Record<string, unknown>;

  // Auth
  if (method === "POST" && pathOnly === "/auth/register") {
    const reg = body as unknown as RegisterRequest;
    const newStoreId = `store-${Date.now()}`;
    const newStore: AuthStore = {
      id: newStoreId,
      name: reg.store?.name || "Toko Baru",
      role: "owner",
      timezone: reg.store?.timezone || "Asia/Jakarta",
      currency: "IDR",
    };
    const newUser: AuthUser = {
      id: `user-${Date.now()}`,
      username: reg.owner?.username || "owner_baru",
      email: reg.owner?.email || "baru@relaypos.id",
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
    if (handle === "admin@relaypos.id" || handle === "superadmin") {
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
    if (handle === "kasir@relaypos.id" || handle === "kasir") {
      return {
        accessToken: "mock-kasir-token",
        refreshToken: "mock-kasir-refresh",
        expiresIn: 43200,
        refreshExpiresIn: 604800,
        user: {
          ...ownerUser,
          email: "kasir@relaypos.id",
          username: "kasir",
          fullName: "Andi Wijaya",
        },
        stores: [{ ...ownerStores[0], role: "kasir" }],
        nextStep: "open_console",
      } satisfies AuthResult as T;
    }
    if (handle === "single@relaypos.id" || handle === "single") {
      return {
        accessToken: "mock-owner-token",
        refreshToken: "mock-owner-refresh",
        expiresIn: 43200,
        refreshExpiresIn: 604800,
        user: { ...ownerUser, email: "single@relaypos.id" },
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

  if (method === "GET" && pathOnly === "/auth/me") {
    const isOps = options.tokenOverride === "mock-superadmin-token";
    return {
      user: isOps ? superAdminUser : ownerUser,
      memberships: isOps
        ? []
        : ownerStores.map((s) => ({
            storeId: s.id,
            storeName: s.name,
            role: s.role,
            status: "active",
          })),
    } as T;
  }

  // Owner Reports
  if (pathOnly === "/reports/multi-store/dashboard") {
    return {
      totalRevenue: 48_650_000,
      totalTransactions: 842,
      grossProfit: 19_460_000,
      activeTerminals: 3,
    } as T;
  }

  if (pathOnly === "/reports/multi-store/sales-trend") {
    return {
      data: [
        { date: "12-20", total: 5_200_000 },
        { date: "12-21", total: 6_800_000 },
        { date: "12-22", total: 6_100_000 },
        { date: "12-23", total: 7_450_000 },
        { date: "12-24", total: 8_200_000 },
        { date: "12-25", total: 7_900_000 },
        { date: "12-26", total: 7_000_000 },
      ],
    } as T;
  }

  if (pathOnly === "/reports/dashboard") {
    return {
      today: {
        totalRevenue: 14_250_000,
        transactionCount: 312,
        grossProfit: 5_700_000,
      },
    } as T;
  }

  if (pathOnly === "/reports/sales-trend") {
    return {
      data: [
        { date: "2026-12-20", total: 1_850_000 },
        { date: "2026-12-21", total: 2_300_000 },
        { date: "2026-12-22", total: 1_920_000 },
        { date: "2026-12-23", total: 2_140_000 },
        { date: "2026-12-24", total: 2_480_000 },
        { date: "2026-12-25", total: 1_960_000 },
        { date: "2026-12-26", total: 1_600_000 },
      ],
    } as T;
  }

  if (pathOnly === "/reports/device-performance") {
    return {
      data: [
        { deviceName: "Terminal Kasir 01 (Depan)", transactionCount: 204, totalRevenue: 9_420_000 },
        { deviceName: "Terminal Kasir 02 (Bar)", transactionCount: 108, totalRevenue: 4_830_000 },
      ],
    } as T;
  }

  if (pathOnly === "/reports/top-products") {
    return {
      data: [
        { productName: "Es Kopi Susu Gula Aren", qtySold: 148, revenue: 3_700_000 },
        { productName: "Butter Croissant", qtySold: 62, revenue: 2_170_000 },
        { productName: "Matcha Latte", qtySold: 54, revenue: 1_728_000 },
        { productName: "Americano Iced", qtySold: 49, revenue: 1_078_000 },
      ],
    } as T;
  }

  // Staff
  if (method === "GET" && pathOnly === "/users") {
    return { data: staffList } as T;
  }
  if (method === "POST" && pathOnly === "/users") {
    const newUser: UserDTO = {
      id: `user-${Date.now()}`,
      fullName: String(body.fullName || "Staf Baru"),
      username: String(body.username || "staf"),
      email: String(body.email || "staf@relaypos.id"),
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
  if (method === "DELETE" && pathOnly.startsWith("/users/")) {
    const id = pathOnly.split("/")[2];
    const target = staffList.find((u) => u.id === id);
    if (target) target.status = "inactive";
    return { deleted: true } as T;
  }

  // Products & Devices & License
  if (method === "GET" && pathOnly === "/products") {
    return { data: products } as T;
  }
  if (method === "POST" && pathOnly === "/products") {
    if (body.stock !== undefined) {
      throw new Error("stock is not allowed on create; use openingStock");
    }
    const createdProduct: ProductDTO = {
      id: `p-${Date.now()}`,
      name: String(body.name || "Produk Baru"),
      code: body.code ? String(body.code) : undefined,
      barcode: body.barcode ? String(body.barcode) : undefined,
      categoryName: body.categoryName ? String(body.categoryName) : undefined,
      sellPrice: Number(body.sellPrice ?? 0),
      buyPrice: body.buyPrice !== undefined ? Number(body.buyPrice) : undefined,
      stock: Number(body.openingStock ?? 0),
      isActive: true,
    };
    products.unshift(createdProduct);
    return createdProduct as T;
  }
  const productPatchMatch = pathOnly.match(/^\/products\/([^/]+)$/);
  if (productPatchMatch && method === "PATCH") {
    const target = products.find((p) => p.id === productPatchMatch[1]);
    if (target) {
      if (body.name !== undefined) target.name = String(body.name);
      if (body.code !== undefined) target.code = String(body.code) || undefined;
      if (body.barcode !== undefined) target.barcode = String(body.barcode) || undefined;
      if (body.categoryName !== undefined)
        target.categoryName = String(body.categoryName) || undefined;
      if (body.sellPrice !== undefined) target.sellPrice = Number(body.sellPrice);
      if (body.buyPrice !== undefined) target.buyPrice = Number(body.buyPrice);
    }
    return (target ?? {}) as T;
  }
  if (method === "GET" && pathOnly === "/sync/devices") {
    return { data: tenantDevices["01900000-0000-7000-8000-000000000101"] ?? [] } as T;
  }
  if (method === "GET" && pathOnly === "/license/status") {
    return { state: "active", mode: "online", deviceSeats: 5, activeSeats: 2 } as T;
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
