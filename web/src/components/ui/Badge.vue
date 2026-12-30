<script setup lang="ts">
import { computed } from "vue";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const badgeVariants = cva(
  "inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap",
  {
    variants: {
      variant: {
        default: "bg-foreground text-background",
        primary: "bg-primary-soft text-primary",
        secondary: "bg-secondary text-secondary-foreground",
        muted: "bg-muted text-muted-foreground",
        success: "bg-emerald-600 text-white",
        outline: "border border-border text-foreground",
      },
    },
    defaultVariants: {
      variant: "muted",
    },
  },
);

type BadgeVariants = VariantProps<typeof badgeVariants>;

const { variant = "muted", class: className } = defineProps<{
  variant?: BadgeVariants["variant"];
  class?: string;
}>();

const classes = computed(() => cn(badgeVariants({ variant }), className));
</script>

<template>
  <span :class="classes">
    <slot />
  </span>
</template>
