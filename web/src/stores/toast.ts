import { ref } from "vue";
import { defineStore } from "pinia";

export interface ToastItem {
  id: number;
  kind: "success" | "error";
  message: string;
}

export const useToastStore = defineStore("toast", () => {
  const toasts = ref<ToastItem[]>([]);
  let nextId = 1;

  function push(kind: ToastItem["kind"], message: string) {
    const id = nextId++;
    toasts.value.push({ id, kind, message });
    if (typeof window !== "undefined") {
      window.setTimeout(() => {
        dismiss(id);
      }, 3200);
    }
  }

  function success(message: string) {
    push("success", message);
  }

  function error(message: string) {
    push("error", message);
  }

  function dismiss(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id);
  }

  return {
    toasts,
    success,
    error,
    dismiss,
  };
});
