<script setup lang="ts">
import { useHead } from "@unhead/vue";
import { RouterLink } from "vue-router";
import Button from "@/components/ui/Button.vue";

useHead({
  title: "Halaman Tidak Ditemukan — Tunaique",
  meta: [{ name: "robots", content: "noindex, nofollow" }],
});
</script>

<template>
  <main
    class="min-h-screen flex flex-col items-center justify-center bg-background px-6 py-16 text-center"
  >
    <p class="font-mono text-sm font-semibold text-muted-foreground tabular-nums">404</p>
    <h1 class="mt-2 text-2xl md:text-3xl font-bold tracking-tight text-foreground">
      Halaman tidak ditemukan
    </h1>
    <p class="mt-3 max-w-md text-sm text-muted-foreground">
      Tautan yang Anda buka tidak tersedia atau telah dipindahkan.
    </p>
    <RouterLink to="/" class="mt-6">
      <Button variant="default">Kembali ke Beranda</Button>
    </RouterLink>
  </main>
</template>
