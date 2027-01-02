import type { Ref } from "vue";
import { defineStore } from "pinia";

/**
 * In-memory stale-while-revalidate cache for owner console pages.
 * Lets route switches render cached data immediately while refreshing in the background.
 */
export const useSwrCacheStore = defineStore("swrCache", () => {
  const entries = new Map<string, unknown>();

  function get<T>(key: string): T | undefined {
    return entries.get(key) as T | undefined;
  }

  function set<T>(key: string, value: T): void {
    entries.set(key, value);
  }

  /**
   * Apply a cached value immediately if present and update loading state.
   * Returns the cached value (or undefined) so callers can guard form overwrites or failed refreshes.
   */
  function apply<T>(key: string, loading: Ref<boolean>, onHit: (value: T) => void): T | undefined {
    const cached = get<T>(key);
    if (cached !== undefined) {
      onHit(cached);
      loading.value = false;
    } else {
      loading.value = true;
    }
    return cached;
  }

  function clear(): void {
    entries.clear();
  }

  return { get, set, apply, clear };
});
