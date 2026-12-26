<script setup lang="ts">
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
    <img src="/logo.png" alt="" class="size-8 shrink-0" />
    <span v-if="!compact" class="text-base">{{ brand.name }}</span>
  </span>
</template>
