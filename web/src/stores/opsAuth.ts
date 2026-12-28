import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { createApiClient, rawRequest } from "@/lib/api";
import type { AuthResult, AuthUser } from "@/lib/types";

interface MeResponse {
  user: AuthUser;
}

/**
 * Isolated memory-only Super Admin auth store.
 * Tokens are NEVER persisted to localStorage or shared with the Owner Console.
 */
export const useOpsAuthStore = defineStore("opsAuth", () => {
  const accessToken = ref<string | null>(null);
  const user = ref<AuthUser | null>(null);

  const isAuthenticated = computed(() => Boolean(accessToken.value && user.value?.isSuperAdmin));

  function clear() {
    accessToken.value = null;
    user.value = null;
  }

  async function finalizeSession(res: AuthResult): Promise<boolean> {
    const me = await rawRequest<MeResponse>("/auth/me", {
      method: "GET",
      tokenOverride: res.accessToken,
    });

    if (!me.user?.isSuperAdmin) {
      await rawRequest("/auth/logout", {
        method: "POST",
        body: {},
        tokenOverride: res.accessToken,
        idempotent: false,
      }).catch(() => undefined);
      return false;
    }

    accessToken.value = res.accessToken;
    user.value = me.user;
    return true;
  }

  async function login(handle: string, password: string): Promise<boolean> {
    clear();
    try {
      const res = await rawRequest<AuthResult>("/auth/login", {
        method: "POST",
        body: { username: handle, password },
        idempotent: false,
      });
      return await finalizeSession(res);
    } catch {
      clear();
      return false;
    }
  }

  async function loginWithGoogle(idToken: string): Promise<boolean> {
    clear();
    try {
      const res = await rawRequest<AuthResult>("/auth/google", {
        method: "POST",
        body: { idToken },
        idempotent: false,
      });
      return await finalizeSession(res);
    } catch {
      clear();
      return false;
    }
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

  async function logout() {
    const token = accessToken.value;
    clear();
    if (token) {
      await rawRequest("/auth/logout", {
        method: "POST",
        body: {},
        tokenOverride: token,
        idempotent: false,
      }).catch(() => undefined);
    }
  }

  const api = createApiClient({
    getAccessToken: () => accessToken.value,
  });

  return {
    accessToken,
    user,
    isAuthenticated,
    login,
    loginWithGoogle,
    fetchAuthConfig,
    logout,
    clear,
    api,
  };
});
