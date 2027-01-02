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
  googleLinked?: boolean;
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
    name?: string;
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
    nextCursor?: string;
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
  npwp?: string;
  logoUrl?: string;
  timezone?: string;
  currency?: string;
  taxRate?: string;
  priceRounding?: number;
  invoiceFormat?: string;
  invoiceSeqWidth?: number;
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
  categoryId?: string | null;
  categoryName?: string;
  unitId?: string | null;
  unitName?: string;
  sellPrice: number;
  buyPrice?: number;
  stock: number;
  minStock?: number;
  isLowStock?: boolean;
  isActive?: boolean;
  imageUrl?: string;
  description?: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface CategoryDTO {
  id: string;
  name: string;
  slug: string;
  isActive: boolean;
  serverSeq?: number;
}

export interface UnitDTO {
  id: string;
  name: string;
  serverSeq?: number;
}

export interface StockMovementDTO {
  id: string;
  productId: string;
  type: "initial" | "sale" | "void" | "refund" | "adjustment" | "opname" | string;
  qtyDelta: number;
  stockAfter: number;
  refType?: string;
  note?: string;
  createdBy?: string;
  createdAt: string;
}

export interface StockAdjustRequest {
  type: "adjustment" | "opname";
  targetQty?: number;
  delta?: number;
  note: string;
}

export interface CheckoutItemRequest {
  productId: string;
  qty: number;
  price?: number;
}

export interface CheckoutRequest {
  items: CheckoutItemRequest[];
  discountType?: "" | "percent" | "fixed";
  discountValue?: number;
  customerId?: string;
  paymentMethod: "cash" | "qris";
  paidAmount?: number;
  note?: string;
  deviceId?: string;
}

export interface TransactionItemDTO {
  id: string;
  productId?: string;
  productCode: string;
  productName: string;
  price: number;
  buyPrice?: number;
  qty: number;
  lineTotal: number;
  refundedQty: number;
}

export interface TransactionAdjustmentDTO {
  id: string;
  type: string;
  atBusinessDate: string;
  amount: number;
  reason?: string;
  actor?: string;
}

export interface TransactionDTO {
  id: string;
  invoiceNo: string;
  storeId: string;
  customerId?: string;
  customerName?: string;
  cashierId: string;
  cashierName: string;
  deviceId?: string;
  subtotal: number;
  discountType: string;
  discountValue: number;
  discountAmount: number;
  taxRate: string;
  taxAmount: number;
  roundingDiscount: number;
  total: number;
  paidAmount: number;
  changeAmount: number;
  paymentMethod: "cash" | "qris" | string;
  status: "completed" | "voided" | "refunded" | "partially_refunded" | string;
  note?: string;
  businessDate: string;
  isSyncedOffline?: boolean;
  syncWarning?: string;
  createdAt: string;
  itemsSold: number;
  items?: TransactionItemDTO[];
  adjustments?: TransactionAdjustmentDTO[];
}

export interface SettingsView {
  store: {
    name: string;
    address: string;
    phone: string;
    whatsapp: string;
    npwp: string;
    logoUrl: string;
    timezone: string;
    currency: string;
    invoiceFormat: string;
    invoiceSeqWidth: number;
  };
  tax: {
    taxRate: string;
    priceRounding: number;
    maxDiscount: number | null;
    discountType: string;
  };
  receipt: {
    autoPrint: boolean;
    footerNote: string;
  };
  printer: {
    paperSize: string;
    margin: number;
  };
  offline: {
    maxOfflineDays: number;
    staleAfterHours: number;
    onExceed: string;
  };
  tableOrdering?: {
    enabled: boolean;
    slug: string;
  };
}

export interface SettingsPatchRequest {
  name?: string;
  address?: string;
  phone?: string;
  whatsapp?: string;
  npwp?: string;
  logoUrl?: string;
  timezone?: string;
  invoiceFormat?: string;
  invoiceSeqWidth?: number;
  taxRate?: string;
  priceRounding?: number;
  maxDiscount?: number | null;
  discountType?: string;
  autoPrint?: boolean;
  footerNote?: string;
  paperSize?: string;
  margin?: number;
  maxOfflineDays?: number;
  staleAfterHours?: number;
  onExceed?: string;
  tableOrderingEnabled?: boolean;
  storeSlug?: string;
}

export interface LicenseStatusDTO {
  state: string;
  plan?: string;
  mode?: string;
  accessStatus?: string;
  startsAt?: string | null;
  expiresAt?: string | null;
  perpetual?: boolean;
  graceUntil?: string | null;
  deviceSeats?: number;
  activeSeats?: number;
  remainingSeats?: number;
  daysRemaining?: number | null;
}

export interface ReportProfitDTO {
  revenue: number;
  cogs: number;
  grossProfit: number;
  expenses: number;
  netProfit: number;
  marginPercent?: number;
  refunds?: number;
}

export interface ReportPaymentBreakdownDTO {
  methods?: Array<{
    method: string;
    transactionCount: number;
    total: number;
  }>;
  data?: Array<{
    method?: string;
    paymentMethod?: string;
    transactionCount?: number;
    count?: number;
    total?: number;
    amount?: number;
  }>;
}

export interface ReportCashierPerfDTO {
  userId?: string;
  name: string;
  transactionCount: number;
  revenue: number;
  itemsSold?: number;
  discountTotal?: number;
  taxTotal?: number;
}

export interface ReportInventoryValueDTO {
  totalItems: number;
  totalUnits: number;
  totalValueAtCost: number;
  totalValueAtRetail: number;
  oversoldCount?: number;
}

export interface ReportInventoryAlertsDTO {
  lowStock: ProductDTO[];
  outOfStock: ProductDTO[];
}

export interface ImportRowErrorDTO {
  row: number;
  field?: string;
  message: string;
}

export interface ImportReportDTO {
  totalRows: number;
  created: number;
  updated: number;
  failed: number;
  errors?: ImportRowErrorDTO[];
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

export type ExpensePaidFrom = "cash" | "qris" | "transfer" | "external";

export interface ExpenseCategoryDTO {
  id: string;
  name: string;
  slug: string;
  isActive: boolean;
}

export interface ExpenseDTO {
  id: string;
  categoryId?: string | null;
  categoryName: string;
  description: string;
  amount: number;
  spentOn: string;
  paidFrom: ExpensePaidFrom;
  receiptImageUrl?: string;
  createdBy?: string | null;
  createdByName?: string;
  serverSeq?: number;
  createdAt?: string;
  updatedAt?: string;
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
