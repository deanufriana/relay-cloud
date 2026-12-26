<script setup lang="ts">
import { Repeat2 } from "lucide-vue-next";
import { brand } from "@/config/brand";

withDefaults(
  defineProps<{
    compact?: boolean;
  }>(),
  { compact: false },
);
</script>

<template>
  <span class="inline-flex items-center gap-2 font-semibold tracking-tight text-foreground">
    <span
      class="inline-flex h-8 w-8 items-center justify-center rounded-sm bg-primary text-primary-foreground"
    >
      <Repeat2 class="h-4 w-4" />
    </span>
    <span v-if="!compact" class="text-base">{{ brand.name }}</span>
  </span>
</template>
