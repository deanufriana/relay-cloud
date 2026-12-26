export type Role = "owner" | "admin" | "kasir";

export interface FieldError {
  field: string;
  message: string;
}

export interface ApiProblem {
  type?: string;
  title?: string;
  status?: number;
  detail?: string;
  code?: string;
  errors?: FieldError[];
  fields?: FieldError[];
}

export interface AuthUser {
  id: string;
  username: string;
  email: string;
  fullName: string;
  phone?: string;
  avatarUrl?: string;
  isSuperAdmin: boolean;
  status: string;
  lastLoginAt?: string | null;
}

export interface AuthStore {
  id: string;
  name: string;
  role: Role;
  timezone: string;
  currency: string;
}

export interface AuthResult {
  accessToken: string;
  refreshToken: string;
  expiresIn: number;
  refreshExpiresIn: number;
  user: AuthUser;
  stores: AuthStore[];
  nextStep: "select_store" | "open_console";
}

export interface RegisterRequest {
  store: {
    name: string;
    whatsapp?: string;
    city?: string;
    province?: string;
    address?: string;
    phone?: string;
    timezone?: string;
  };
  owner: {
    username: string;
    email: string;
    fullName: string;
    password: string;
  };
}

export interface Envelope<T> {
  data: T[];
  meta?: {
    page: number;
    perPage: number;
    total: number;
    totalPages: number;
    hasMore: boolean;
  };
}

export interface StoreDTO {
  id: string;
  name: string;
  city?: string;
  province?: string;
  phone?: string;
  whatsapp?: string;
  address?: string;
  timezone?: string;
  currency?: string;
  isActive?: boolean;
}

export interface UserDTO {
  id: string;
  username: string;
  email: string;
  fullName: string;
  phone?: string;
  role?: Role;
  status: string;
  createdAt?: string;
  memberships?: Array<{
    storeId: string;
    storeName?: string;
    role: Role;
    status: string;
  }>;
}

export interface ProductDTO {
  id: string;
  code?: string;
  barcode?: string;
  name: string;
  categoryName?: string;
  sellPrice: number;
  buyPrice?: number;
  stock: number;
  minStock?: number;
  unitName?: string;
  isActive?: boolean;
}

export interface DeviceDTO {
  id: string;
  name?: string;
  deviceName?: string;
  deviceId?: string;
  platform?: string;
  appVersion?: string;
  status?: string;
  lastSeenAt?: string | null;
  registeredAt?: string | null;
}

export interface TenantOwnerDTO {
  userId?: string;
  username: string;
  email: string;
  fullName: string;
  phone?: string;
  status: string;
  role: string;
}

export interface TenantLicenseDTO {
  present: boolean;
  state: "scheduled" | "active" | "grace" | "expired" | "revoked" | string;
  accessStatus: string;
  plan: string;
  mode: "offline" | "online" | string;
  startsAt: string | null;
  expiresAt: string | null;
  perpetual: boolean;
  graceUntil: string | null;
  deviceSeats: number;
  activeSeats: number;
  remainingSeats: number;
  adminNote: string;
}

export interface TenantDevicesDTO {
  registered: number;
  active: number;
  lastSeenAt?: string | null;
  syncStatus?: string;
}

export interface TenantSummary {
  id: string;
  name: string;
  city: string;
  province: string;
  phone: string;
  whatsapp: string;
  isActive: boolean;
  registrationSource: string;
  createdAt: string;
  owner: TenantOwnerDTO;
  license: TenantLicenseDTO;
  devices: TenantDevicesDTO;
}

export interface AuditEntry {
  id: string;
  actorId?: string;
  actorName?: string;
  actorEmail?: string;
  action: string;
  entityType?: string;
  entityId?: string;
  before?: unknown;
  after?: unknown;
  createdAt: string;
  ip?: string;
}

export interface LicenseKeyDTO {
  id: string;
  keyPrefix?: string;
  key?: string;
  plan: string;
  mode: string;
  deviceSeats: number;
  months?: number;
  redeemedAt?: string | null;
  redeemedStoreId?: string | null;
  createdAt?: string;
}

export interface UpdateManifest {
  version: string;
  notes?: string;
  pub_date?: string;
  platforms?: Record<
    string,
    {
      url?: string;
      signature?: string;
    }
  >;
}
