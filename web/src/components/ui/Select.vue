<script setup lang="ts" generic="T extends string | number = string">
import { ChevronDown } from "@lucide/vue";
import { cn } from "@/lib/utils";

defineOptions({ inheritAttrs: false });

const [model, modifiers] = defineModel<T, "number">();

const {
  id,
  name,
  disabled,
  required,
  variant = "default",
  size = "default",
  class: className,
  selectClass,
} = defineProps<{
  id?: string;
  name?: string;
  disabled?: boolean;
  required?: boolean;
  variant?: "default" | "muted";
  size?: "default" | "sm";
  class?: string;
  selectClass?: string;
}>();

function onChange(event: Event) {
  const raw = (event.target as HTMLSelectElement).value;
  model.value = (modifiers.number ? Number(raw) : raw) as T;
}
</script>

<template>
  <div :class="cn('relative inline-flex items-center', className)">
    <select
      v-bind="$attrs"
      :id="id"
      :name="name"
      :value="model"
      :disabled="disabled"
      :required="required"
      :class="
        cn(
          'w-full appearance-none truncate rounded-sm text-sm text-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50',
          variant === 'muted'
            ? 'border-none bg-muted/40 focus-visible:bg-muted/70'
            : 'border border-border bg-background',
          size === 'sm' ? 'h-9 pl-2.5 pr-8' : 'h-10 pl-3 pr-9',
          selectClass,
        )
      "
      @change="onChange"
    >
      <slot />
    </select>
    <ChevronDown
      aria-hidden="true"
      class="pointer-events-none absolute right-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
    />
  </div>
</template>
