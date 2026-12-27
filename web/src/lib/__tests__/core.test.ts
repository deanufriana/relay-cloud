import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { createPinia, setActivePinia } from "pinia";
import { ApiError, createApiClient } from "@/lib/api";
import { computeMoneyPreview, formatIDRCompact, roleAtLeast } from "@/lib/utils";
import { useAuthStore } from "@/stores/auth";
import { useOpsAuthStore } from "@/stores/opsAuth";

describe("ApiError", () => {
  it("maps RFC 7807 field errors cleanly", () => {
    const err = new ApiError(
      422,
      {
        code: "VALIDATION_FAILED",
        title: "Validation failed",
        detail: "invalid registration",
        errors: [
          { field: "owner.email", message: "must be a valid email" },
          { field: "store.name", message: "is required" },
        ],
      },
      "Fallback",
    );

    expect(err.status).toBe(422);
    expect(err.code).toBe("VALIDATION_FAILED");
    expect(err.message).toBe("invalid registration");
    expect(err.fieldErrorMap()).toEqual({
      "owner.email": "must be a valid email",
      "store.name": "is required",
    });
  });
});

describe("createApiClient", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("retries once after silent refresh on 401 and forwards X-Store-Id and Idempotency-Key", async () => {
    let token = "expired-token";
    const refresh = vi.fn(async () => {
      token = "fresh-token";
      return true;
    });

    const fetchMock = vi
      .spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ detail: "token expired" }), {
          status: 401,
          headers: { "content-type": "application/problem+json" },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ ok: true }), {
          status: 200,
          headers: { "content-type": "application/json" },
        }),
      );

    const client = createApiClient({
      getAccessToken: () => token,
      getStoreId: () => "store-active",
      refresh,
    });

    const res = await client<{ ok: boolean }>("/users/1/memberships", {
      method: "POST",
      storeId: "store-target",
      body: { role: "kasir" },
    });

    expect(res).toEqual({ ok: true });
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledTimes(2);

    const retryHeaders = fetchMock.mock.calls[1][1]?.headers as Headers;
    expect(retryHeaders.get("Authorization")).toBe("Bearer fresh-token");
    expect(retryHeaders.get("X-Store-Id")).toBe("store-target");
    expect(retryHeaders.get("Idempotency-Key")).toBeTruthy();
  });
});

describe("auth stores", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("blocks kasir-only users from web console", async () => {
    const storage = new Map<string, string>();
    vi.stubGlobal("window", {
      localStorage: {
        getItem: (k: string) => storage.get(k) ?? null,
        setItem: (k: string, v: string) => storage.set(k, v),
        removeItem: (k: string) => storage.delete(k),
      },
    });
    try {
      vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            accessToken: "tok",
            refreshToken: "ref",
            expiresIn: 3600,
            refreshExpiresIn: 7200,
            user: {
              id: "u1",
              username: "kasir",
              email: "kasir@example.com",
              fullName: "Kasir",
              isSuperAdmin: false,
              status: "active",
            },
            stores: [
              {
                id: "s1",
                name: "Store 1",
                role: "kasir",
                timezone: "Asia/Jakarta",
                currency: "IDR",
              },
            ],
            nextStep: "open_console",
          }),
          { status: 200, headers: { "content-type": "application/json" } },
        ),
      );

      const auth = useAuthStore();
      await auth.login("kasir", "password");
      expect(auth.isAuthenticated).toBe(true);
      expect(auth.accessibleStores.length).toBe(0);
      expect(auth.canAccessConsole).toBe(false);
      expect(auth.hasMinRole("kasir")).toBe(false);
      expect(auth.hasMinRole("admin")).toBe(false);
      expect(auth.hasMinRole("owner")).toBe(false);
      expect(auth.defaultAppRoute).toBe("/app/overview");
      const stored = storage.get("tunaique.session");
      expect(stored).toBeTruthy();
      expect(JSON.parse(stored ?? "{}")).not.toHaveProperty("refreshToken");
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("refreshes via HttpOnly cookie with credentials include and X-CSRF-Token", async () => {
    vi.stubGlobal("document", { cookie: "tunaique_csrf=test-csrf-token" });
    try {
      const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            accessToken: "fresh-tok",
            refreshToken: "server-rotated",
            expiresIn: 3600,
            refreshExpiresIn: 7200,
            user: {
              id: "u1",
              username: "owner",
              email: "owner@example.com",
              fullName: "Owner",
              isSuperAdmin: false,
              status: "active",
            },
            stores: [],
            nextStep: "open_console",
          }),
          { status: 200, headers: { "content-type": "application/json" } },
        ),
      );

      const auth = useAuthStore();
      const ok = await auth.refresh();
      expect(ok).toBe(true);
      expect(auth.accessToken).toBe("fresh-tok");

      const init = fetchMock.mock.calls[0][1];
      expect(init?.credentials).toBe("include");
      expect(init?.body).toBe("{}");
      expect(new Headers(init?.headers).get("X-CSRF-Token")).toBe("test-csrf-token");
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("rejects non-super-admin users in useOpsAuthStore and stays memory-only", async () => {
    vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            accessToken: "tok",
            refreshToken: "ref",
            expiresIn: 3600,
            refreshExpiresIn: 7200,
            user: {
              id: "u2",
              username: "owner",
              email: "owner@example.com",
              fullName: "Owner",
              isSuperAdmin: false,
              status: "active",
            },
            stores: [],
            nextStep: "open_console",
          }),
          { status: 200, headers: { "content-type": "application/json" } },
        ),
      )
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            user: {
              id: "u2",
              username: "owner",
              email: "owner@example.com",
              fullName: "Owner",
              isSuperAdmin: false,
              status: "active",
            },
          }),
          { status: 200, headers: { "content-type": "application/json" } },
        ),
      )
      .mockResolvedValueOnce(new Response(null, { status: 204 }));

    const opsAuth = useOpsAuthStore();
    const ok = await opsAuth.login("owner", "password");
    expect(ok).toBe(false);
    expect(opsAuth.isAuthenticated).toBe(false);
    expect(opsAuth.accessToken).toBeNull();
  });
});

describe("roleAtLeast & computeMoneyPreview", () => {
  it("evaluates RBAC hierarchy correctly", () => {
    expect(roleAtLeast("owner", "kasir")).toBe(true);
    expect(roleAtLeast("owner", "admin")).toBe(true);
    expect(roleAtLeast("admin", "kasir")).toBe(true);
    expect(roleAtLeast("admin", "owner")).toBe(false);
    expect(roleAtLeast("kasir", "kasir")).toBe(true);
    expect(roleAtLeast("kasir", "admin")).toBe(false);
    expect(roleAtLeast(null, "kasir")).toBe(false);
  });

  it("uses half-up integer rounding and satisfies money identity", () => {
    const halfUp = computeMoneyPreview(101, { discountType: "percent", discountValue: 50 });
    expect(halfUp.discountAmount).toBe(51);
    expect(halfUp.total).toBe(50);

    const one = computeMoneyPreview(1, { discountType: "percent", discountValue: 50 });
    expect(one.discountAmount).toBe(1);
    expect(one.total).toBe(0);

    const full = computeMoneyPreview(64000, {
      discountType: "percent",
      discountValue: 10,
      taxRate: "0.1100",
      priceRounding: 100,
    });
    expect(full.discountAmount).toBe(6400);
    expect(full.taxAmount).toBe(6336);
    expect(full.roundingDiscount).toBe(36);
    expect(full.total).toBe(
      full.subtotal - full.discountAmount + full.taxAmount - full.roundingDiscount,
    );
  });

  it("formats compact IDR labels for chart axes", () => {
    expect(formatIDRCompact(0)).toBe("Rp 0");
    expect(formatIDRCompact(750)).toBe("Rp 750");
    expect(formatIDRCompact(500_000)).toBe("Rp 500rb");
    expect(formatIDRCompact(1_500_000)).toBe("Rp 1,5jt");
    expect(formatIDRCompact(14_000_000)).toBe("Rp 14jt");
    expect(formatIDRCompact(2_300_000_000)).toBe("Rp 2,3M");
  });
});
