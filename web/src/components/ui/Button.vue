<script setup lang="ts">
import { computed } from "vue";
import { Primitive, type PrimitiveProps } from "reka-ui";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-sm text-sm font-medium transition-all select-none active:scale-[0.98] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/90",
        secondary: "bg-secondary text-secondary-foreground hover:bg-secondary/80",
        outline: "border border-border bg-transparent text-foreground hover:bg-muted",
        ghost: "bg-transparent text-foreground hover:bg-muted",
        destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
        link: "text-primary underline-offset-4 hover:underline active:scale-100",
        subtle: "text-muted-foreground hover:text-foreground active:scale-100",
      },
      size: {
        default: "h-10 px-4 py-2",
        sm: "h-8 px-3 text-xs",
        lg: "h-11 px-6 text-sm",
        icon: "h-10 w-10",
        inline: "h-auto p-0 text-xs",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
);

type ButtonVariants = VariantProps<typeof buttonVariants>;

interface Props extends PrimitiveProps {
  variant?: ButtonVariants["variant"];
  size?: ButtonVariants["size"];
  type?: "button" | "submit" | "reset";
  disabled?: boolean;
  class?: string;
}

const {
  as = "button",
  asChild,
  variant = "default",
  size = "default",
  type = "button",
  disabled = false,
  class: className,
} = defineProps<Props>();

const classes = computed(() => cn(buttonVariants({ variant, size }), className));
</script>

<template>
  <Primitive
    :as="as"
    :as-child="asChild"
    :type="!asChild && as === 'button' ? type : undefined"
    :disabled="disabled || undefined"
    :class="classes"
  >
    <slot />
  </Primitive>
</template>
