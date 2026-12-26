import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { createPinia, setActivePinia } from "pinia";
import { ApiError, createApiClient } from "@/lib/api";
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

  it("blocks kasir-only users from Owner Console", async () => {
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
    expect(auth.canAccessConsole).toBe(false);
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
