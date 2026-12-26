<script setup lang="ts">
import type { Component } from "vue";
import { cn } from "@/lib/utils";

const props = withDefaults(
  defineProps<{
    icon?: Component;
    secondaryIcon?: Component;
    title: string;
    description?: string;
    tone?: "default" | "destructive" | "positive";
    variant?: "canvas" | "inline";
    compact?: boolean;
  }>(),
  {
    tone: "default",
    variant: "inline",
    compact: false,
  },
);
</script>

<template>
  <div
    :class="
      cn(
        props.variant === 'canvas'
          ? 'flex min-w-0 flex-1 flex-col items-center justify-center gap-4 rounded-lg border border-dashed border-border bg-card/60 px-6 py-12 text-center text-balance'
          : cn(
              'flex min-w-0 flex-1 flex-col items-center justify-center gap-3 px-4 text-center text-balance',
              props.compact ? 'py-6' : 'py-8 md:py-10',
            ),
      )
    "
  >
    <div class="flex max-w-sm flex-col items-center gap-1.5 text-center">
      <div v-if="props.icon" :class="cn('relative', props.variant === 'canvas' ? 'mb-2' : 'mb-1')">
        <div
          :class="
            cn(
              'flex shrink-0 items-center justify-center ring-1',
              props.variant === 'canvas' ? 'size-12 rounded-xl' : 'size-10 rounded-lg',
              props.tone === 'default' && 'bg-muted text-muted-foreground ring-border/60',
              props.tone === 'destructive' &&
                'bg-destructive/10 text-destructive ring-destructive/20',
              props.tone === 'positive' && 'bg-primary/10 text-primary ring-primary/20',
            )
          "
        >
          <component
            :is="props.icon"
            aria-hidden="true"
            :class="props.variant === 'canvas' ? 'size-5' : 'size-4'"
          />
        </div>
        <span
          v-if="props.secondaryIcon"
          aria-hidden="true"
          :class="
            cn(
              'absolute -right-1 -bottom-1 flex size-5 items-center justify-center rounded-full border bg-background text-muted-foreground shadow-xs',
              props.tone === 'destructive' && 'border-destructive/20 text-destructive',
              props.tone === 'positive' && 'border-primary/20 text-primary',
            )
          "
        >
          <component :is="props.secondaryIcon" class="size-3" />
        </span>
      </div>
      <p
        :role="props.tone === 'destructive' ? 'alert' : 'status'"
        :class="
          cn(
            'text-sm',
            props.variant === 'canvas' ? 'font-semibold' : 'font-medium',
            props.tone === 'destructive' ? 'text-destructive' : 'text-foreground',
          )
        "
      >
        {{ props.title }}
      </p>
      <p v-if="props.description" class="text-xs leading-relaxed text-muted-foreground">
        {{ props.description }}
      </p>
    </div>
    <div v-if="$slots.default" class="flex flex-wrap items-center justify-center gap-2 pt-1">
      <slot />
    </div>
  </div>
</template>
