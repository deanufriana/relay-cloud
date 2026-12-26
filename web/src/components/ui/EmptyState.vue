<script setup lang="ts">
import type { Component } from "vue";
import { cn } from "@/lib/utils";

const props = defineProps<{
  icon?: Component;
  title: string;
  description?: string;
  compact?: boolean;
}>();
</script>

<template>
  <div
    :class="
      cn(
        'flex flex-col items-center justify-center gap-2 text-center px-4',
        props.compact ? 'py-7' : 'py-10',
      )
    "
  >
    <div
      v-if="props.icon"
      class="flex size-9 items-center justify-center rounded-lg border border-border bg-muted/40 text-muted-foreground"
    >
      <component :is="props.icon" aria-hidden="true" class="size-4" />
    </div>
    <div class="space-y-1">
      <p class="text-sm font-medium text-foreground">{{ props.title }}</p>
      <p v-if="props.description" class="mx-auto max-w-xs text-xs text-muted-foreground">
        {{ props.description }}
      </p>
    </div>
    <div v-if="$slots.default" class="pt-1">
      <slot />
    </div>
  </div>
</template>
