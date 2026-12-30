<script setup lang="ts">
import { ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import { CreditCard, Laptop, Store as StoreIcon } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import { Card, CardContent } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import { Separator } from "@/components/ui/separator";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useAuthStore } from "@/stores/auth";
import { formatDateTime } from "@/lib/utils";
import type { DeviceDTO, Envelope, LicenseStatusDTO } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const devices = ref<DeviceDTO[]>([]);
const licenseStatus = ref<LicenseStatusDTO | null>(null);
const loading = ref(false);

async function loadBranches() {
  loading.value = true;
  try {
    const devRes = await auth.api<Envelope<DeviceDTO>>("/sync/devices").catch(() => ({ data: [] }));
    devices.value = devRes.data ?? [];

    licenseStatus.value = await auth.api<LicenseStatusDTO>("/license/summary").catch(() => null);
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
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("owner.branches.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("owner.branches.subtitle") }}
        </p>
      </div>
      <RouterLink to="/app/settings?tab=billing" class="self-start sm:self-auto">
        <Button variant="outline" class="gap-1.5">
          <CreditCard class="h-4 w-4" />
          {{ t("owner.branches.manageBillingButton") }}
        </Button>
      </RouterLink>
    </div>

    <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <Card v-for="store in auth.manageableStores" :key="store.id">
        <CardContent class="space-y-4">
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
                licenseStatus &&
                (store.id === auth.activeStore?.id || auth.manageableStores.length === 1)
                  ? licenseStatus.perpetual
                    ? 'perpetual'
                    : String(licenseStatus.state ?? 'active')
                  : 'active'
              "
            />
          </div>

          <template v-if="store.id === auth.activeStore?.id || auth.manageableStores.length === 1">
            <div
              v-if="licenseStatus"
              class="grid grid-cols-2 gap-2 rounded-sm bg-muted/40 p-3 text-xs"
            >
              <div>
                <p class="text-muted-foreground">{{ t("owner.branches.planAndMode") }}</p>
                <p class="font-semibold uppercase text-foreground">
                  {{ licenseStatus.plan || "—" }} · {{ licenseStatus.mode || "online" }}
                </p>
              </div>
              <div>
                <p class="text-muted-foreground">{{ t("owner.branches.deviceQuota") }}</p>
                <p class="font-mono font-semibold text-foreground">
                  {{ licenseStatus.activeSeats ?? devices.length }} /
                  {{ licenseStatus.deviceSeats ?? "—" }}
                </p>
              </div>
              <div class="col-span-2">
                <p class="text-muted-foreground">{{ t("owner.branches.validUntil") }}</p>
                <p class="font-medium text-foreground">
                  {{
                    licenseStatus.perpetual
                      ? t("owner.branches.perpetual")
                      : licenseStatus.expiresAt
                        ? formatDateTime(licenseStatus.expiresAt)
                        : "—"
                  }}
                </p>
              </div>
            </div>

            <Separator />
            <div class="space-y-2">
              <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
                {{
                  t("owner.branches.registeredTerminals", {
                    count: loading ? "—" : devices.length,
                  })
                }}
              </p>
              <EmptyState
                v-if="devices.length === 0"
                compact
                :icon="Laptop"
                :title="t('owner.branches.emptyTerminalsTitle')"
                :description="t('owner.branches.emptyTerminalsDescription')"
              />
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
          </template>
        </CardContent>
      </Card>
    </div>
  </div>
</template>
