<script setup lang="ts">
import { computed } from "vue";
import { AlertCircle, AlertTriangle, Info } from "@lucide/vue";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const alertVariants = cva("flex items-start gap-2 rounded-sm border px-3 py-2.5 text-sm", {
  variants: {
    variant: {
      default: "border-border bg-muted/40 text-foreground",
      info: "border-primary/30 bg-primary-soft text-foreground",
      warning:
        "border-amber-500/30 bg-amber-500/10 text-amber-800 dark:border-amber-400/30 dark:bg-amber-400/10 dark:text-amber-200",
      destructive: "border-destructive/30 bg-destructive/10 text-destructive",
    },
  },
  defaultVariants: {
    variant: "default",
  },
});

type AlertVariants = VariantProps<typeof alertVariants>;

const props = withDefaults(
  defineProps<{
    variant?: AlertVariants["variant"];
    showIcon?: boolean;
    class?: string;
  }>(),
  {
    variant: "default",
    showIcon: true,
  },
);

const role = computed(() =>
  props.variant === "destructive" || props.variant === "warning" ? "alert" : "status",
);

const iconComponent = computed(() => {
  if (props.variant === "destructive") return AlertCircle;
  if (props.variant === "warning") return AlertTriangle;
  return Info;
});

const classes = computed(() => cn(alertVariants({ variant: props.variant }), props.class));
</script>

<template>
  <div :role="role" :class="classes">
    <slot v-if="showIcon" name="icon">
      <component :is="iconComponent" class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
    </slot>
    <div class="min-w-0 flex-1">
      <slot />
    </div>
  </div>
</template>
