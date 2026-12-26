<script setup lang="ts">
import { ref, watch } from "vue";
import { Laptop, Store as StoreIcon } from "lucide-vue-next";
import Button from "@/components/ui/Button.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { brand } from "@/config/brand";
import { useAuthStore } from "@/stores/auth";
import { formatDateTime } from "@/lib/utils";
import type { DeviceDTO, Envelope } from "@/lib/types";

const auth = useAuthStore();
const devices = ref<DeviceDTO[]>([]);
const licenseStatus = ref<Record<string, unknown> | null>(null);
const loading = ref(false);

async function loadBranches() {
  loading.value = true;
  try {
    const devRes = await auth.api<Envelope<DeviceDTO>>("/sync/devices").catch(() => ({ data: [] }));
    devices.value = devRes.data ?? [];

    const firstDeviceId = devices.value[0]?.id ?? devices.value[0]?.deviceId;
    if (firstDeviceId) {
      licenseStatus.value = await auth
        .api<Record<string, unknown>>("/license/status", {
          headers: { "X-Device-Id": firstDeviceId },
        })
        .catch(() => null);
    } else {
      licenseStatus.value = null;
    }
  } finally {
    loading.value = false;
  }
}

watch(() => auth.activeStoreId, loadBranches, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Cabang &amp; Lisensi</h1>
        <p class="text-sm text-muted-foreground">
          Status lisensi, kuota terminal kasir, dan aktivitas sinkronisasi cabang.
        </p>
      </div>
      <a :href="brand.supportWhatsapp" target="_blank" rel="noopener noreferrer">
        <Button variant="outline">Ajukan Upgrade Paket</Button>
      </a>
    </div>

    <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div
        v-for="store in auth.manageableStores"
        :key="store.id"
        class="rounded-lg border border-border bg-card p-5 shadow-2xs space-y-4"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-3">
            <div
              class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
            >
              <StoreIcon class="h-5 w-5" />
            </div>
            <div>
              <h2 class="font-semibold text-foreground">{{ store.name }}</h2>
              <p class="text-xs text-muted-foreground uppercase">
                {{ store.role }} · {{ store.timezone }}
              </p>
            </div>
          </div>
          <StatusBadge
            :status="
              licenseStatus && store.id === auth.activeStore?.id
                ? String(licenseStatus.state ?? licenseStatus.status ?? 'active')
                : 'active'
            "
          />
        </div>

        <div
          v-if="store.id === auth.activeStore?.id || auth.manageableStores.length === 1"
          class="border-t border-border pt-3 space-y-2"
        >
          <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Terminal Terdaftar ({{ loading ? "—" : devices.length }})
          </p>
          <div v-if="devices.length === 0" class="text-xs text-muted-foreground">
            Belum ada terminal desktop terdaftar untuk cabang ini.
          </div>
          <ul v-else class="space-y-1.5">
            <li
              v-for="d in devices"
              :key="d.id"
              class="flex items-center justify-between rounded-sm bg-muted/40 px-3 py-2 text-xs"
            >
              <span class="inline-flex items-center gap-2 font-medium text-foreground">
                <Laptop class="h-3.5 w-3.5 text-muted-foreground" />
                {{ d.name || d.deviceName || d.id.slice(0, 8) }}
              </span>
              <span class="font-mono text-muted-foreground">
                {{ formatDateTime(d.lastSeenAt ?? d.registeredAt) }}
              </span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>
