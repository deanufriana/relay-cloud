<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { Lock } from "lucide-vue-next";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { useOpsAuthStore } from "@/stores/opsAuth";
import { isMockMode } from "@/lib/api";

const router = useRouter();
const opsAuth = useOpsAuthStore();

const handle = ref("");
const password = ref("");
const loading = ref(false);
const error = ref("");

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    const ok = await opsAuth.login(handle.value.trim(), password.value);
    if (!ok) {
      error.value = "Kredensial tidak valid.";
      return;
    }
    await router.replace("/internal/ops/tenants");
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <main class="min-h-screen flex items-center justify-center bg-background px-4 py-12">
    <div class="w-full max-w-sm rounded-xl border border-border bg-card p-8 shadow-sm space-y-6">
      <div class="flex flex-col items-center text-center gap-2">
        <div
          class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-foreground text-background"
        >
          <Lock class="h-4 w-4" />
        </div>
        <h1 class="text-lg font-semibold tracking-tight text-foreground">Operasional Internal</h1>
      </div>

      <form class="space-y-4" @submit.prevent="onSubmit">
        <div
          v-if="error"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
        >
          {{ error }}
        </div>

        <div class="space-y-1.5">
          <label for="ops-handle" class="text-xs font-medium text-foreground"
            >Email / Username</label
          >
          <Input id="ops-handle" v-model="handle" required autocomplete="username" />
        </div>

        <div class="space-y-1.5">
          <label for="ops-password" class="text-xs font-medium text-foreground">Password</label>
          <PasswordInput
            id="ops-password"
            v-model="password"
            required
            autocomplete="current-password"
          />
        </div>

        <p class="text-[11px] text-muted-foreground">
          Slot verifikasi TOTP/MFA 6-digit dijadwalkan pada Phase 2 backend hardening.
        </p>

        <Button type="submit" class="w-full" :disabled="loading">
          {{ loading ? "Memverifikasi..." : "Masuk" }}
        </Button>

        <div
          v-if="isMockMode"
          class="rounded-sm border border-dashed border-border bg-muted/40 p-2.5 text-[11px] text-muted-foreground font-mono"
        >
          Mock: admin@relaypos.id (password bebas)
        </div>
      </form>
    </div>
  </main>
</template>
