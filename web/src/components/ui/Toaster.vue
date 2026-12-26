<script setup lang="ts">
import { AlertCircle, CheckCircle2, X } from "lucide-vue-next";
import { useToastStore } from "@/stores/toast";

const toast = useToastStore();
</script>

<template>
  <div
    aria-live="polite"
    class="pointer-events-none fixed right-4 bottom-4 z-50 flex w-[calc(100%-2rem)] max-w-sm flex-col gap-2"
  >
    <div
      v-for="item in toast.toasts"
      :key="item.id"
      role="status"
      :class="[
        'pointer-events-auto flex items-start gap-2.5 rounded-sm border bg-card px-3.5 py-2.5 text-sm shadow-lg',
        item.kind === 'error'
          ? 'border-destructive/40 text-destructive'
          : 'border-emerald-700/30 text-foreground',
      ]"
    >
      <AlertCircle v-if="item.kind === 'error'" class="mt-0.5 h-4 w-4 shrink-0 text-destructive" />
      <CheckCircle2 v-else class="mt-0.5 h-4 w-4 shrink-0 text-emerald-700" />
      <span class="flex-1 text-xs font-medium leading-relaxed">{{ item.message }}</span>
      <button
        type="button"
        aria-label="Tutup notifikasi"
        class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground"
        @click="toast.dismiss(item.id)"
      >
        <X class="h-3.5 w-3.5" />
      </button>
    </div>
  </div>
</template>
