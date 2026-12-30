<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { ToggleGroupItem, type ToggleGroupItemProps, useForwardProps } from "reka-ui";
import { cn } from "@/lib/utils";

const props = defineProps<ToggleGroupItemProps & { class?: HTMLAttributes["class"] }>();
const forwarded = useForwardProps(props);
</script>

<template>
  <ToggleGroupItem
    data-slot="toggle-group-item"
    v-bind="forwarded"
    :class="
      cn(
        'inline-flex items-center justify-center rounded-sm px-3 py-1.5 font-medium whitespace-nowrap text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-2xs',
        props.class,
      )
    "
  >
    <slot />
  </ToggleGroupItem>
</template>
