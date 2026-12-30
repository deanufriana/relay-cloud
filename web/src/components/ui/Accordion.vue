<script setup lang="ts">
import {
  AccordionContent,
  AccordionHeader,
  AccordionItem,
  AccordionRoot,
  AccordionTrigger,
} from "reka-ui";
import { ChevronDown } from "@lucide/vue";

export interface FaqItem {
  id: string;
  question: string;
  answer: string;
}

defineProps<{
  items: FaqItem[];
}>();
</script>

<template>
  <AccordionRoot
    type="single"
    collapsible
    :unmount-on-hide="false"
    class="divide-y divide-border overflow-hidden rounded-xl border border-border bg-card"
  >
    <AccordionItem
      v-for="item in items"
      :key="item.id"
      :value="item.id"
      class="px-5 transition-colors data-[state=open]:bg-muted/20"
    >
      <AccordionHeader class="flex">
        <AccordionTrigger
          class="group flex w-full items-center justify-between gap-4 py-4 text-left text-sm md:text-base font-medium text-foreground hover:text-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
        >
          <span>{{ item.question }}</span>
          <ChevronDown
            class="h-4 w-4 shrink-0 text-muted-foreground transition-transform duration-200 ease-out group-data-[state=open]:rotate-180"
          />
        </AccordionTrigger>
      </AccordionHeader>
      <AccordionContent class="accordion-content overflow-hidden">
        <div class="pb-4 text-sm leading-relaxed text-muted-foreground">
          {{ item.answer }}
        </div>
      </AccordionContent>
    </AccordionItem>
  </AccordionRoot>
</template>
