<script setup lang="ts">
import { cn } from "@/lib/utils";

const props = withDefaults(
  defineProps<{
    modelValue?: string | number;
    type?: string;
    placeholder?: string;
    disabled?: boolean;
    required?: boolean;
    autofocus?: boolean;
    autocomplete?: string;
    id?: string;
    name?: string;
    min?: string | number;
    max?: string | number;
    class?: string;
    variant?: "default" | "muted";
  }>(),
  {
    type: "text",
    variant: "muted",
  },
);

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

function onInput(event: Event) {
  emit("update:modelValue", (event.target as HTMLInputElement).value);
}
</script>

<template>
  <input
    :id="id"
    :name="name"
    :type="type"
    :value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :required="required"
    :autofocus="autofocus"
    :autocomplete="autocomplete"
    :min="min"
    :max="max"
    :class="
      cn(
        'flex w-full rounded-sm px-3 text-sm text-foreground placeholder:text-muted-foreground/70 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50',
        props.variant === 'muted'
          ? 'h-11 md:h-10 border-none bg-muted/40 focus-visible:bg-muted/70'
          : 'h-11 md:h-10 border border-input bg-background',
        props.class,
      )
    "
    @input="onInput"
  />
</template>
