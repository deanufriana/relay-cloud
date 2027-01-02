import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { createApiClient, rawRequest } from "@/lib/api";
import { roleAtLeast, roleRank } from "@/lib/utils";
import { useSwrCacheStore } from "@/stores/swrCache";
import type { AuthResult, AuthStore, AuthUser, Role } from "@/lib/types";

const STORAGE_KEY = "tunaique.session";

interface StoredSession {
  accessToken: string;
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
  const user = ref<AuthUser | null>(initial?.user ?? null);
  const stores = ref<AuthStore[]>(initial?.stores ?? []);
  const activeStoreId = ref<string | null>(initial?.activeStoreId ?? null);
  let refreshPromise: Promise<boolean> | null = null;

  const isAuthenticated = computed(() => Boolean(accessToken.value && user.value));
  const manageableStores = computed(() =>
    stores.value.filter((s) => s.role === "owner" || s.role === "admin"),
  );
  const accessibleStores = computed(() => manageableStores.value);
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
  const defaultAppRoute = computed(() => "/app/overview");
  const needsStoreSetup = computed(() =>
    Boolean(activeStore.value && activeStore.value.name.trim() === ""),
  );

  function hasMinRole(min: Role): boolean {
    return roleAtLeast(activeRole.value, min);
  }

  function updateUser(patch: Partial<AuthUser>) {
    if (!user.value) return;
    user.value = { ...user.value, ...patch };
    persist();
  }

  function updateStore(storeId: string, patch: Partial<AuthStore>) {
    stores.value = stores.value.map((s) => (s.id === storeId ? { ...s, ...patch } : s));
    persist();
  }

  function persist() {
    if (!accessToken.value || !user.value) {
      writeStoredSession(null);
      return;
    }
    writeStoredSession({
      accessToken: accessToken.value,
      user: user.value,
      stores: stores.value,
      activeStoreId: activeStoreId.value,
    });
  }

  function clearSession() {
    accessToken.value = null;
    user.value = null;
    stores.value = [];
    activeStoreId.value = null;
    useSwrCacheStore().clear();
    writeStoredSession(null);
  }

  function hydrateFromResult(res: AuthResult, preferredStoreId?: string | null) {
    accessToken.value = res.accessToken;
    user.value = res.user;
    stores.value = res.stores || [];

    const all = stores.value;
    const manageable = all.filter((s) => s.role === "owner" || s.role === "admin");
    if (
      preferredStoreId &&
      ((preferredStoreId === "all" && manageable.length > 1) ||
        manageable.some((s) => s.id === preferredStoreId))
    ) {
      activeStoreId.value = preferredStoreId;
    } else if (manageable.length === 1) {
      activeStoreId.value = manageable[0].id;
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

  async function loginWithGoogle(idToken: string): Promise<AuthResult> {
    const res = await rawRequest<AuthResult>("/auth/google", {
      method: "POST",
      body: { idToken },
      idempotent: false,
    });
    hydrateFromResult(res);
    return res;
  }

  async function fetchAuthConfig(): Promise<{ googleClientId: string }> {
    try {
      return await rawRequest<{ googleClientId: string }>("/auth/config", {
        method: "GET",
      });
    } catch {
      return { googleClientId: "" };
    }
  }

  function selectStore(storeId: string) {
    activeStoreId.value = storeId;
    persist();
  }

  async function refresh(): Promise<boolean> {
    if (refreshPromise) return refreshPromise;
    refreshPromise = (async () => {
      try {
        const res = await rawRequest<AuthResult>("/auth/refresh", {
          method: "POST",
          body: {},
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
    const at = accessToken.value;
    clearSession();
    if (at) {
      await rawRequest("/auth/logout", {
        method: "POST",
        body: {},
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
    user,
    stores,
    accessibleStores,
    manageableStores,
    activeStoreId,
    activeStore,
    activeRole,
    defaultAppRoute,
    needsStoreSetup,
    hasMinRole,
    updateUser,
    updateStore,
    isAuthenticated,
    canAccessConsole,
    login,
    loginWithGoogle,
    fetchAuthConfig,
    selectStore,
    refresh,
    logout,
    clearSession,
    api,
  };
});
