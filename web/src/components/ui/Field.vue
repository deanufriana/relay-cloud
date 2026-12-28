<script setup lang="ts">
import { computed, useId } from "vue";
import { cn } from "@/lib/utils";

const props = defineProps<{
  label: string;
  id?: string;
  hint?: string;
  error?: string;
  class?: string;
}>();

const generatedId = useId();
const fieldId = computed(() => props.id ?? generatedId);
const hintId = computed(() => `${fieldId.value}-hint`);
const errorId = computed(() => `${fieldId.value}-error`);
const describedBy = computed(() => {
  if (props.error) return errorId.value;
  if (props.hint) return hintId.value;
  return undefined;
});
</script>

<template>
  <div :class="cn('flex flex-col gap-1.5', props.class)">
    <label :for="fieldId" class="text-xs font-medium text-foreground">
      {{ label }}
    </label>
    <slot :id="fieldId" :error-id="errorId" :described-by="describedBy" :invalid="Boolean(error)" />
    <p v-if="error" :id="errorId" class="text-xs text-destructive">
      {{ error }}
    </p>
    <slot v-else-if="$slots.hint" name="hint" :hint-id="hintId" />
    <p v-else-if="hint" :id="hintId" class="text-xs text-muted-foreground">
      {{ hint }}
    </p>
  </div>
</template>
