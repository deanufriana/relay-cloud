<script lang="ts">
let activeScrollLocks = 0;
let savedHtmlOverflow = "";
let savedBodyOverflow = "";

function acquireScrollLock() {
  if (typeof document === "undefined") return;
  if (activeScrollLocks === 0) {
    savedHtmlOverflow = document.documentElement.style.overflow;
    savedBodyOverflow = document.body.style.overflow;
    document.documentElement.style.overflow = "hidden";
    document.body.style.overflow = "hidden";
  }
  activeScrollLocks += 1;
}

function releaseScrollLock() {
  if (typeof document === "undefined" || activeScrollLocks === 0) return;
  activeScrollLocks -= 1;
  if (activeScrollLocks === 0) {
    document.documentElement.style.overflow = savedHtmlOverflow;
    document.body.style.overflow = savedBodyOverflow;
  }
}
</script>

<script setup lang="ts">
import { onBeforeUnmount, watch } from "vue";
import {
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from "reka-ui";
import { X } from "@lucide/vue";
import { useI18n } from "vue-i18n";
import { cn } from "@/lib/utils";

const { t } = useI18n();

const props = withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    description?: string;
    class?: string;
  }>(),
  {
    description: undefined,
  },
);

const emit = defineEmits<{
  "update:open": [value: boolean];
}>();

let hasLock = false;

function lockBackgroundScroll() {
  if (hasLock) return;
  hasLock = true;
  acquireScrollLock();
}

function unlockBackgroundScroll() {
  if (!hasLock) return;
  hasLock = false;
  releaseScrollLock();
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) lockBackgroundScroll();
    else unlockBackgroundScroll();
  },
  { immediate: true },
);

onBeforeUnmount(unlockBackgroundScroll);
</script>

<template>
  <DialogRoot :open="open" :modal="true" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <DialogOverlay
        data-slot="dialog-overlay"
        class="fixed inset-0 z-50 touch-none overscroll-contain bg-black/50 backdrop-blur-xs"
        @wheel.prevent
        @touchmove.prevent
      />
      <DialogContent
        data-slot="dialog-content"
        :class="
          cn(
            'fixed bottom-0 left-0 right-0 z-50 w-full max-h-[90dvh] overflow-y-auto overscroll-contain rounded-t-xl border border-border bg-card p-6 text-card-foreground shadow-xl focus:outline-none max-md:pb-[max(1.5rem,env(safe-area-inset-bottom))] md:bottom-auto md:left-1/2 md:right-auto md:top-1/2 md:max-h-[calc(100dvh-2rem)] md:w-[calc(100%-2rem)] md:max-w-lg md:-translate-x-1/2 md:-translate-y-1/2 md:rounded-xl',
            props.class,
          )
        "
      >
        <div class="flex items-start justify-between gap-4 mb-4">
          <div class="space-y-1">
            <DialogTitle class="text-lg font-semibold leading-tight">{{ title }}</DialogTitle>
            <DialogDescription v-if="description" class="text-sm text-muted-foreground">
              {{ description }}
            </DialogDescription>
          </div>
          <button
            type="button"
            :aria-label="t('common.actions.close')"
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            @click="emit('update:open', false)"
          >
            <X class="h-4 w-4" />
          </button>
        </div>
        <slot />
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
