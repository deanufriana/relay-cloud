import { brand } from "@/config/brand";
import { generateIdempotencyKey } from "@/lib/utils";
import type { ApiProblem, FieldError } from "@/lib/types";

export const isMockMode = import.meta.env.VITE_USE_MOCK === "true";

/** Resolves a server-relative `/media/...` URL against `brand.apiBase`'s origin when cross-origin. */
export function resolveMediaUrl(url: string | undefined): string {
  if (!url) return "";
  if (url.startsWith("http://") || url.startsWith("https://") || url.startsWith("data:")) {
    return url;
  }
  if (
    url.startsWith("/") &&
    (brand.apiBase.startsWith("http://") || brand.apiBase.startsWith("https://"))
  ) {
    try {
      return `${new URL(brand.apiBase).origin}${url}`;
    } catch {
      return url;
    }
  }
  return url;
}

export class ApiError extends Error {
  status: number;
  code: string;
  title: string;
  detail: string;
  fieldErrors: FieldError[];

  constructor(status: number, problem: ApiProblem, fallbackMessage: string) {
    const message = problem.detail || problem.title || fallbackMessage;
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = problem.code || `HTTP_${status}`;
    this.title = problem.title || fallbackMessage;
    this.detail = problem.detail || fallbackMessage;
    this.fieldErrors = problem.errors || problem.fields || [];
  }

  fieldErrorMap(): Record<string, string> {
    const out: Record<string, string> = {};
    for (const fe of this.fieldErrors) {
      out[fe.field] = fe.message;
    }
    return out;
  }
}

export interface RequestOptions extends Omit<RequestInit, "body"> {
  body?: unknown;
  idempotent?: boolean;
  storeId?: string | null;
  skipAuth?: boolean;
  tokenOverride?: string | null;
  responseType?: "blob";
}

async function parseError(res: Response): Promise<ApiError> {
  const fallback = res.statusText || "Terjadi kesalahan pada server.";
  const contentType = res.headers.get("content-type") || "";
  if (contentType.includes("json")) {
    try {
      const json = (await res.json()) as ApiProblem;
      return new ApiError(res.status, json, fallback);
    } catch {
      return new ApiError(res.status, {}, fallback);
    }
  }
  const text = await res.text().catch(() => "");
  return new ApiError(res.status, { detail: text || fallback }, fallback);
}

function readCookie(name: string): string | null {
  if (typeof document === "undefined") return null;
  const prefix = `${name}=`;
  for (const part of document.cookie.split(";")) {
    const trimmed = part.trim();
    if (trimmed.startsWith(prefix)) {
      return decodeURIComponent(trimmed.slice(prefix.length));
    }
  }
  return null;
}

export async function rawRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  if (isMockMode) {
    const { handleMockRequest } = await import("@/lib/mockApi");
    return handleMockRequest<T>(path, {
      method: options.method,
      body: options.body,
      storeId: options.storeId,
      tokenOverride: options.tokenOverride,
    });
  }

  const headers = new Headers(options.headers);
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }

  const method = (options.method || "GET").toUpperCase();
  const isMutation = ["POST", "PUT", "PATCH", "DELETE"].includes(method);

  let body: BodyInit | undefined;
  if (options.body !== undefined) {
    if (options.body instanceof FormData) {
      body = options.body;
    } else {
      headers.set("Content-Type", "application/json");
      body = JSON.stringify(options.body);
    }
  }

  if (options.tokenOverride) {
    headers.set("Authorization", `Bearer ${options.tokenOverride}`);
  }

  if (options.storeId && options.storeId !== "all") {
    headers.set("X-Store-Id", options.storeId);
  }

  if (isMutation && !headers.has("X-CSRF-Token")) {
    const csrf = readCookie("tunaique_csrf");
    if (csrf) {
      headers.set("X-CSRF-Token", csrf);
    }
  }

  if (isMutation && options.idempotent !== false && !headers.has("Idempotency-Key")) {
    headers.set("Idempotency-Key", generateIdempotencyKey());
  }

  const { responseType, ...fetchOptions } = options;
  const url = path.startsWith("http") ? path : `${brand.apiBase}${path}`;
  const res = await fetch(url, {
    ...fetchOptions,
    credentials: "include",
    method,
    headers,
    body,
  });

  if (!res.ok) {
    throw await parseError(res);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  // Binary downloads (XLSX) must not go through res.text() or the zip bytes get corrupted.
  if (responseType === "blob") {
    return (await res.blob()) as T;
  }

  const contentType = res.headers.get("content-type") || "";
  if (contentType.includes("json")) {
    return (await res.json()) as T;
  }
  return (await res.text()) as T;
}

export interface AuthTokenAdapter {
  getAccessToken: () => string | null;
  getStoreId?: () => string | null;
  refresh?: () => Promise<boolean>;
}

export function createApiClient(adapter: AuthTokenAdapter) {
  return async function request<T>(
    path: string,
    options: RequestOptions = {},
    hasRetried = false,
  ): Promise<T> {
    const token = options.skipAuth ? null : adapter.getAccessToken();
    const storeId = options.storeId !== undefined ? options.storeId : adapter.getStoreId?.();

    try {
      return await rawRequest<T>(path, {
        ...options,
        tokenOverride: options.tokenOverride ?? token,
        storeId,
      });
    } catch (err) {
      if (
        err instanceof ApiError &&
        err.status === 401 &&
        !options.skipAuth &&
        !hasRetried &&
        adapter.refresh
      ) {
        const refreshed = await adapter.refresh();
        if (refreshed) {
          return request<T>(path, options, true);
        }
      }
      throw err;
    }
  };
}

export const publicApi = createApiClient({
  getAccessToken: () => null,
});
