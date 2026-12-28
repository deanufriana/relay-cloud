<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { Lock } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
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
        <Alert v-if="error" variant="destructive">
          {{ error }}
        </Alert>

        <Field v-slot="{ id }" label="Email / Username">
          <Input :id="id" v-model="handle" required autocomplete="username" />
        </Field>

        <Field v-slot="{ id }" label="Password">
          <PasswordInput :id="id" v-model="password" required autocomplete="current-password" />
        </Field>

        <p class="text-xs text-muted-foreground">
          Slot verifikasi TOTP/MFA 6-digit dijadwalkan pada Phase 2 backend hardening.
        </p>

        <Button type="submit" class="w-full" :disabled="loading">
          {{ loading ? "Memverifikasi..." : "Masuk" }}
        </Button>

        <div
          v-if="isMockMode"
          class="rounded-sm border border-dashed border-border bg-muted/40 p-2.5 text-xs text-muted-foreground font-mono"
        >
          Mock: admin@tunaique.app (password bebas)
        </div>
      </form>
    </div>
  </main>
</template>
