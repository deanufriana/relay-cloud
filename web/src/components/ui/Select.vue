<script setup lang="ts" generic="T extends string | number = string">
import { ChevronDown } from "@lucide/vue";
import { cn } from "@/lib/utils";

defineOptions({ inheritAttrs: false });

const props = withDefaults(
  defineProps<{
    modelValue?: T;
    modelModifiers?: { number?: boolean };
    id?: string;
    name?: string;
    disabled?: boolean;
    required?: boolean;
    variant?: "default" | "muted";
    size?: "default" | "sm";
    class?: string;
    selectClass?: string;
  }>(),
  {
    variant: "default",
    size: "default",
  },
);

const emit = defineEmits<{
  "update:modelValue": [value: T];
}>();

function onChange(event: Event) {
  const raw = (event.target as HTMLSelectElement).value;
  const value = props.modelModifiers?.number ? Number(raw) : raw;
  emit("update:modelValue", value as T);
}
</script>

<template>
  <div :class="cn('relative inline-flex items-center', props.class)">
    <select
      v-bind="$attrs"
      :id="id"
      :name="name"
      :value="modelValue"
      :disabled="disabled"
      :required="required"
      :class="
        cn(
          'w-full appearance-none truncate rounded-sm text-sm text-foreground transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50',
          props.variant === 'muted'
            ? 'border-none bg-muted/40 focus-visible:bg-muted/70'
            : 'border border-border bg-background',
          props.size === 'sm' ? 'h-9 pl-2.5 pr-8' : 'h-10 pl-3 pr-9',
          props.selectClass,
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
