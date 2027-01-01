import { describe, expect, it } from "vite-plus/test";
import { handleMockRequest } from "@/lib/mockApi";
import type {
  AuthResult,
  CategoryDTO,
  LicenseStatusDTO,
  ProductDTO,
  SettingsView,
  StockMovementDTO,
  TransactionDTO,
  UnitDTO,
} from "@/lib/types";

describe("mockApi end-to-end flows", () => {
  it("logs in kasir, admin, and owner with matching roles", async () => {
    const kasir = await handleMockRequest<AuthResult>("/auth/login", {
      method: "POST",
      body: { username: "kasir@tunaique.app", password: "any" },
    });
    expect(kasir.stores[0].role).toBe("kasir");
    expect(kasir.accessToken).toBe("mock-kasir-token");

    const admin = await handleMockRequest<AuthResult>("/auth/login", {
      method: "POST",
      body: { username: "siti@tunaique.app", password: "any" },
    });
    expect(admin.stores[0].role).toBe("admin");

    const owner = await handleMockRequest<AuthResult>("/auth/login", {
      method: "POST",
      body: { username: "owner@tunaique.app", password: "any" },
    });
    expect(owner.stores.length).toBeGreaterThan(1);
    expect(owner.stores[0].role).toBe("owner");
  });

  it("handles checkout, stock decrement, receipt html, partial refund, and void", async () => {
    const before = await handleMockRequest<{ data: ProductDTO[] }>("/products");
    const product = before.data.find((p) => p.id === "p-1")!;
    const startStock = product.stock;

    const txn = await handleMockRequest<TransactionDTO>("/transactions/checkout", {
      method: "POST",
      tokenOverride: "mock-kasir-token",
      body: {
        items: [{ productId: "p-1", qty: 2 }],
        paymentMethod: "cash",
        paidAmount: 100000,
      },
    });
    expect(txn.status).toBe("completed");
    expect(txn.total).toBe(
      txn.subtotal - txn.discountAmount + txn.taxAmount - txn.roundingDiscount,
    );

    const html = await handleMockRequest<string>(`/transactions/${txn.id}/receipt?format=html`);
    expect(html).toContain(txn.invoiceNo);

    const mid = await handleMockRequest<{ data: ProductDTO[] }>("/products");
    expect(mid.data.find((p) => p.id === "p-1")!.stock).toBe(startStock - 2);

    const refunded = await handleMockRequest<TransactionDTO>(`/transactions/${txn.id}/refund`, {
      method: "POST",
      body: {
        reason: "Uji refund sebagian",
        items: [{ itemId: txn.items![0].id, qty: 1 }],
      },
    });
    expect(refunded.status).toBe("partially_refunded");

    const voided = await handleMockRequest<TransactionDTO>(`/transactions/${txn.id}/void`, {
      method: "POST",
      body: { reason: "Uji void" },
    });
    expect(voided.status).toBe("voided");

    const after = await handleMockRequest<{ data: ProductDTO[] }>("/products");
    expect(after.data.find((p) => p.id === "p-1")!.stock).toBe(startStock);
  });

  it("handles stock adjustment and movement ledger", async () => {
    const adjusted = await handleMockRequest<ProductDTO>("/products/p-2/stock-adjust", {
      method: "POST",
      body: { type: "adjustment", delta: 5, note: "Restock uji" },
    });
    expect(adjusted.stock).toBeGreaterThan(0);

    const movements = await handleMockRequest<{ data: StockMovementDTO[] }>(
      "/products/p-2/movements",
    );
    expect(movements.data[0].note).toBe("Restock uji");
  });

  it("supports categories & units CRUD", async () => {
    const cat = await handleMockRequest<CategoryDTO>("/categories", {
      method: "POST",
      body: { name: "Snack" },
    });
    expect(cat.slug).toBe("snack");
    await handleMockRequest(`/categories/${cat.id}`, {
      method: "PATCH",
      body: { name: "Camilan" },
    });
    await handleMockRequest(`/categories/${cat.id}`, { method: "DELETE" });

    const unit = await handleMockRequest<UnitDTO>("/units", {
      method: "POST",
      body: { name: "Pack" },
    });
    expect(unit.name).toBe("Pack");
    await handleMockRequest(`/units/${unit.id}`, { method: "DELETE" });
  });

  it("supports settings update, invoice preview, license redeem, and reports", async () => {
    const updated = await handleMockRequest<SettingsView>("/settings", {
      method: "PATCH",
      body: { taxRate: "0.1100", priceRounding: 100 },
    });
    expect(updated.tax.taxRate).toBe("0.1100");

    const preview = await handleMockRequest<{ preview: string }>(
      "/stores/01900000-0000-7000-8000-000000000101/invoice-format/preview",
      {
        method: "POST",
        body: { invoiceFormat: "POS-{YYYY}-{SEQ}", invoiceSeqWidth: 5 },
      },
    );
    expect(preview.preview).toContain("00001");

    const redeemed = await handleMockRequest<LicenseStatusDTO>("/license/redeem", {
      method: "POST",
      body: { key: "RLY-DEMO-2026", deviceId: "01900000-0000-7000-8000-000000000900" },
    });
    expect(redeemed.state).toBe("active");

    const profit = await handleMockRequest<{ revenue: number; grossProfit: number }>(
      "/reports/profit",
    );
    expect(profit.revenue).toBeGreaterThan(0);
    expect(profit.grossProfit).toBeGreaterThan(0);
  });

  it("handles forgot-password and reset-password in id and en", async () => {
    const forgotId = await handleMockRequest<{ message: string; resetLink: string }>(
      "/auth/forgot-password",
      {
        method: "POST",
        body: { email: "owner@tunaique.app", locale: "id" },
      },
    );
    expect(forgotId.resetLink).toBe("/reset-password?token=mock-reset-token");
    expect(forgotId.message).toContain("tautan reset");

    const forgotEn = await handleMockRequest<{ message: string; resetLink: string }>(
      "/auth/forgot-password",
      {
        method: "POST",
        body: { email: "owner@tunaique.app", locale: "en" },
      },
    );
    expect(forgotEn.resetLink).toBe("/en/reset-password?token=mock-reset-token");
    expect(forgotEn.message).toContain("reset link");

    const reset = await handleMockRequest<{ message: string }>("/auth/reset-password", {
      method: "POST",
      body: { token: "mock-reset-token", newPassword: "newpassword123" },
    });
    expect(reset.message).toBeTruthy();

    await expect(
      handleMockRequest("/auth/reset-password", {
        method: "POST",
        body: { token: "mock-reset-token", newPassword: "short" },
      }),
    ).rejects.toThrow();
  });
});
