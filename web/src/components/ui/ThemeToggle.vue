<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { Moon, Sun } from "@lucide/vue";
import { useI18n } from "vue-i18n";

const STORAGE_KEY = "tunaique.theme";
const { t } = useI18n();
const isDark = ref(false);

function applyDark(next: boolean) {
  isDark.value = next;
  if (typeof document !== "undefined") {
    document.documentElement.classList.toggle("dark", next);
  }
  try {
    localStorage.setItem(STORAGE_KEY, next ? "dark" : "light");
  } catch {
    // Ignore storage errors.
  }
}

function toggleDark() {
  applyDark(!isDark.value);
}

function syncFromDom() {
  if (typeof document !== "undefined") {
    isDark.value = document.documentElement.classList.contains("dark");
  }
}

function handleStorage(event: StorageEvent) {
  if (event.key !== STORAGE_KEY) return;
  const next = event.newValue === "dark";
  isDark.value = next;
  if (typeof document !== "undefined") {
    document.documentElement.classList.toggle("dark", next);
  }
}

let mediaQuery: MediaQueryList | null = null;
function handleSystemSchemeChange(event: MediaQueryListEvent) {
  try {
    if (localStorage.getItem(STORAGE_KEY)) return;
  } catch {
    // Ignore storage errors.
  }
  isDark.value = event.matches;
  if (typeof document !== "undefined") {
    document.documentElement.classList.toggle("dark", event.matches);
  }
}

onMounted(() => {
  syncFromDom();
  if (typeof window !== "undefined") {
    window.addEventListener("storage", handleStorage);
    mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
    mediaQuery.addEventListener("change", handleSystemSchemeChange);
  }
});

onBeforeUnmount(() => {
  if (typeof window !== "undefined") {
    window.removeEventListener("storage", handleStorage);
  }
  mediaQuery?.removeEventListener("change", handleSystemSchemeChange);
});

type ViewTransitionDoc = Document & {
  startViewTransition?: (callback: () => void) => { ready: Promise<void> };
};

function onToggle(event: MouseEvent) {
  const prefersReduced =
    typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const startViewTransition =
    typeof document !== "undefined"
      ? (document as ViewTransitionDoc).startViewTransition?.bind(document)
      : undefined;

  if (!startViewTransition || prefersReduced) {
    toggleDark();
    return;
  }

  let x = event.clientX;
  let y = event.clientY;
  if (x === 0 && y === 0 && event.currentTarget instanceof HTMLElement) {
    const rect = event.currentTarget.getBoundingClientRect();
    x = rect.left + rect.width / 2;
    y = rect.top + rect.height / 2;
  }

  const endRadius = Math.hypot(
    Math.max(x, window.innerWidth - x),
    Math.max(y, window.innerHeight - y),
  );

  const transition = startViewTransition(() => {
    toggleDark();
  });

  transition.ready.then(() => {
    document.documentElement.animate(
      {
        clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${endRadius}px at ${x}px ${y}px)`],
      },
      {
        duration: 420,
        easing: "cubic-bezier(0.22, 1, 0.36, 1)",
        pseudoElement: "::view-transition-new(root)",
      },
    );
  });
}
</script>

<template>
  <button
    type="button"
    :aria-label="isDark ? t('common.theme.switchToLight') : t('common.theme.switchToDark')"
    class="inline-flex h-10 w-10 md:h-9 md:w-9 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    @click="onToggle"
  >
    <Sun class="hidden h-4 w-4 dark:block" />
    <Moon class="h-4 w-4 dark:hidden" />
  </button>
</template>
