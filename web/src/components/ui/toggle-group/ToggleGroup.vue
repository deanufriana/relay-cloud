<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import {
  ToggleGroupRoot,
  type ToggleGroupRootEmits,
  type ToggleGroupRootProps,
  useForwardPropsEmits,
} from "reka-ui";
import { cn } from "@/lib/utils";

const props = defineProps<ToggleGroupRootProps & { class?: HTMLAttributes["class"] }>();
const emits = defineEmits<ToggleGroupRootEmits>();
const forwarded = useForwardPropsEmits(props, emits);
</script>

<template>
  <ToggleGroupRoot
    data-slot="toggle-group"
    v-bind="forwarded"
    :class="
      cn(
        'inline-flex w-fit max-w-full items-center overflow-x-auto rounded-sm border border-border bg-muted/40 p-0.5 text-xs [scrollbar-width:none] [&::-webkit-scrollbar]:hidden',
        props.class,
      )
    "
  >
    <slot />
  </ToggleGroupRoot>
</template>
