<script setup lang="ts">
import { computed } from "vue";
import { RouterView, useRoute } from "vue-router";
import { useHead } from "@unhead/vue";
import Toaster from "@/components/ui/Toaster.vue";
import { brand } from "@/config/brand";

const route = useRoute();

const robotsMeta = computed(() => {
  const robots = route.meta.robots;
  return typeof robots === "string" ? robots : "index, follow";
});

const pageTitle = computed(() => {
  const title = route.meta.title;
  return typeof title === "string"
    ? `${title} — ${brand.name}`
    : `${brand.name} — Kasir Modern Offline-First & Cloud`;
});

useHead({
  title: pageTitle,
  meta: [{ name: "robots", content: robotsMeta }],
});
</script>

<template>
  <RouterView />
  <Toaster />
</template>
