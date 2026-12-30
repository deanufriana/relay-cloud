<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { TabsList, type TabsListProps } from "reka-ui";
import { cn } from "@/lib/utils";

const props = defineProps<TabsListProps & { class?: HTMLAttributes["class"] }>();
</script>

<template>
  <TabsList
    data-slot="tabs-list"
    :class="
      cn(
        'inline-flex h-10 w-fit max-w-full items-center justify-start gap-1 overflow-x-auto rounded-sm border border-border bg-muted/40 p-1 text-muted-foreground [scrollbar-width:none] [&::-webkit-scrollbar]:hidden',
        props.class,
      )
    "
  >
    <slot />
  </TabsList>
</template>
