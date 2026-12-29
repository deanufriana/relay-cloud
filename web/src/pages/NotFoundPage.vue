<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { useHead } from "@unhead/vue";
import { RouterLink } from "vue-router";
import Button from "@/components/ui/Button.vue";
import { localizePath } from "@/i18n";

const { locale, t } = useI18n();

useHead(() => ({
  title: t("marketing.notFound.pageTitle"),
  meta: [{ name: "robots", content: "noindex, nofollow" }],
}));
</script>

<template>
  <main
    class="min-h-screen flex flex-col items-center justify-center bg-background px-6 py-16 text-center"
  >
    <p class="font-mono text-sm font-semibold text-muted-foreground tabular-nums">404</p>
    <h1 class="mt-2 text-2xl md:text-3xl font-bold tracking-tight text-foreground">
      {{ t("marketing.notFound.title") }}
    </h1>
    <p class="mt-3 max-w-md text-sm text-muted-foreground">
      {{ t("marketing.notFound.description") }}
    </p>
    <RouterLink :to="localizePath('/', locale === 'en' ? 'en' : 'id')" class="mt-6">
      <Button variant="default">{{ t("marketing.notFound.backHome") }}</Button>
    </RouterLink>
  </main>
</template>
