<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { cn } from "@/lib/utils";

const props = defineProps<{
  class?: HTMLAttributes["class"];
}>();
</script>

<template>
  <div
    data-slot="card-footer"
    :class="
      cn('flex items-center px-3.5 py-2.5 sm:px-5 sm:py-3 border-t border-border', props.class)
    "
  >
    <slot />
  </div>
</template>
