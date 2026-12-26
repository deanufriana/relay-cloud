import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { createApiClient, rawRequest } from "@/lib/api";
import { roleAtLeast, roleRank } from "@/lib/utils";
import type { AuthResult, AuthStore, AuthUser, Role } from "@/lib/types";

const STORAGE_KEY = "relaypos.owner.session";

interface StoredSession {
  accessToken: string;
  refreshToken: string;
  user: AuthUser;
  stores: AuthStore[];
  activeStoreId: string | null;
}

function readStoredSession(): StoredSession | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    return JSON.parse(raw) as StoredSession;
  } catch {
    return null;
  }
}

function writeStoredSession(session: StoredSession | null) {
  if (typeof window === "undefined") return;
  try {
    if (!session) {
      window.localStorage.removeItem(STORAGE_KEY);
    } else {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(session));
    }
  } catch {
    // ignore storage quota errors
  }
}

export const useAuthStore = defineStore("auth", () => {
  const initial = readStoredSession();
  const accessToken = ref<string | null>(initial?.accessToken ?? null);
  const refreshToken = ref<string | null>(initial?.refreshToken ?? null);
  const user = ref<AuthUser | null>(initial?.user ?? null);
  const stores = ref<AuthStore[]>(initial?.stores ?? []);
  const activeStoreId = ref<string | null>(initial?.activeStoreId ?? null);
  let refreshPromise: Promise<boolean> | null = null;

  const isAuthenticated = computed(() => Boolean(accessToken.value && user.value));
  const accessibleStores = computed(() => stores.value);
  const manageableStores = computed(() =>
    stores.value.filter((s) => s.role === "owner" || s.role === "admin"),
  );
  const canAccessConsole = computed(() => accessibleStores.value.length > 0);
  const activeStore = computed(() => {
    if (!activeStoreId.value || activeStoreId.value === "all") return null;
    return stores.value.find((s) => s.id === activeStoreId.value) ?? null;
  });
  const activeRole = computed<Role | null>(() => {
    if (activeStore.value) return activeStore.value.role;
    if (accessibleStores.value.length === 0) return null;
    let best: Role = accessibleStores.value[0].role;
    for (const s of accessibleStores.value) {
      if ((roleRank[s.role] ?? 0) > (roleRank[best] ?? 0)) {
        best = s.role;
      }
    }
    return best;
  });
  const defaultAppRoute = computed(() =>
    activeRole.value === "kasir" ? "/app/pos" : "/app/overview",
  );

  function hasMinRole(min: Role): boolean {
    return roleAtLeast(activeRole.value, min);
  }

  function updateUser(patch: Partial<AuthUser>) {
    if (!user.value) return;
    user.value = { ...user.value, ...patch };
    persist();
  }

  function persist() {
    if (!accessToken.value || !refreshToken.value || !user.value) {
      writeStoredSession(null);
      return;
    }
    writeStoredSession({
      accessToken: accessToken.value,
      refreshToken: refreshToken.value,
      user: user.value,
      stores: stores.value,
      activeStoreId: activeStoreId.value,
    });
  }

  function clearSession() {
    accessToken.value = null;
    refreshToken.value = null;
    user.value = null;
    stores.value = [];
    activeStoreId.value = null;
    writeStoredSession(null);
  }

  function hydrateFromResult(res: AuthResult, preferredStoreId?: string | null) {
    accessToken.value = res.accessToken;
    refreshToken.value = res.refreshToken;
    user.value = res.user;
    stores.value = res.stores || [];

    const all = stores.value;
    const manageable = all.filter((s) => s.role === "owner" || s.role === "admin");
    if (
      preferredStoreId &&
      ((preferredStoreId === "all" && manageable.length > 1) ||
        all.some((s) => s.id === preferredStoreId))
    ) {
      activeStoreId.value = preferredStoreId;
    } else if (all.length === 1) {
      activeStoreId.value = all[0].id;
    } else {
      activeStoreId.value = null;
    }
    persist();
  }

  async function login(handle: string, password: string): Promise<AuthResult> {
    const res = await rawRequest<AuthResult>("/auth/login", {
      method: "POST",
      body: { username: handle, password },
      idempotent: false,
    });
    hydrateFromResult(res);
    return res;
  }

  function selectStore(storeId: string) {
    activeStoreId.value = storeId;
    persist();
  }

  async function refresh(): Promise<boolean> {
    if (!refreshToken.value) {
      clearSession();
      return false;
    }
    if (refreshPromise) return refreshPromise;
    refreshPromise = (async () => {
      try {
        const res = await rawRequest<AuthResult>("/auth/refresh", {
          method: "POST",
          body: { refreshToken: refreshToken.value },
          idempotent: false,
        });
        hydrateFromResult(res, activeStoreId.value);
        return true;
      } catch {
        clearSession();
        return false;
      } finally {
        refreshPromise = null;
      }
    })();
    return refreshPromise;
  }

  async function logout() {
    const rt = refreshToken.value;
    const at = accessToken.value;
    clearSession();
    if (at) {
      await rawRequest("/auth/logout", {
        method: "POST",
        body: rt ? { refreshToken: rt } : {},
        tokenOverride: at,
        idempotent: false,
      }).catch(() => undefined);
    }
  }

  const api = createApiClient({
    getAccessToken: () => accessToken.value,
    getStoreId: () => {
      if (activeStoreId.value && activeStoreId.value !== "all") return activeStoreId.value;
      return accessibleStores.value[0]?.id ?? null;
    },
    refresh,
  });

  return {
    accessToken,
    refreshToken,
    user,
    stores,
    accessibleStores,
    manageableStores,
    activeStoreId,
    activeStore,
    activeRole,
    defaultAppRoute,
    hasMinRole,
    updateUser,
    isAuthenticated,
    canAccessConsole,
    login,
    selectStore,
    refresh,
    logout,
    clearSession,
    api,
  };
});
