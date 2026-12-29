<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from "reka-ui";
import { Laptop, ShieldAlert, X } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useOpsAuthStore } from "@/stores/opsAuth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { formatDateTime } from "@/lib/utils";
import type { DeviceDTO, Envelope, TenantSummary } from "@/lib/types";

const props = defineProps<{
  open: boolean;
  tenant: TenantSummary | null;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  updated: [];
}>();

const { t } = useI18n();
const opsAuth = useOpsAuthStore();
const toast = useToastStore();

const mode = ref<"offline" | "online">("online");
const deviceSeats = ref(1);
const expiresAt = ref("");
const saving = ref(false);
const saveError = ref("");

const devices = ref<DeviceDTO[]>([]);
const loadingDevices = ref(false);

const revokeTarget = ref<DeviceDTO | null>(null);
const confirmText = ref("");
const revoking = ref(false);

const expectedConfirm = computed(() => {
  if (!props.tenant || !revokeTarget.value) return "";
  return props.tenant.name;
});

watch(
  () => [props.open, props.tenant] as const,
  async ([isOpen, tenant]) => {
    if (!isOpen || !tenant) return;
    mode.value = tenant.license.mode === "offline" ? "offline" : "online";
    deviceSeats.value = tenant.license.deviceSeats || 1;
    expiresAt.value = tenant.license.expiresAt ? tenant.license.expiresAt.slice(0, 10) : "";
    saveError.value = "";
    revokeTarget.value = null;
    confirmText.value = "";

    loadingDevices.value = true;
    try {
      const res = await opsAuth.api<Envelope<DeviceDTO>>(`/admin/stores/${tenant.id}/devices`);
      devices.value = res.data ?? [];
    } catch {
      devices.value = [];
    } finally {
      loadingDevices.value = false;
    }
  },
);

async function saveLicense() {
  if (!props.tenant) return;
  saving.value = true;
  saveError.value = "";
  try {
    await opsAuth.api(`/admin/stores/${props.tenant.id}/license`, {
      method: "PUT",
      body: {
        mode: mode.value,
        plan: mode.value === "offline" ? "perpetual" : props.tenant.license.plan || "starter",
        deviceSeats: Number(deviceSeats.value),
        expiresAt:
          mode.value === "offline"
            ? null
            : expiresAt.value
              ? new Date(expiresAt.value).toISOString()
              : undefined,
      },
    });
    toast.success(t("ops.drawer.saveSuccess", { name: props.tenant.name }));
    emit("updated");
    emit("update:open", false);
  } catch (err) {
    saveError.value = err instanceof ApiError ? err.message : t("ops.drawer.saveError");
  } finally {
    saving.value = false;
  }
}

async function confirmDeactivate() {
  if (!props.tenant || !revokeTarget.value || confirmText.value !== expectedConfirm.value) return;
  revoking.value = true;
  const targetName = revokeTarget.value.name || revokeTarget.value.id;
  try {
    await opsAuth.api(
      `/admin/stores/${props.tenant.id}/devices/${revokeTarget.value.id}/release-seat`,
      {
        method: "POST",
        body: { reason: "admin_release", confirmPendingDataLoss: true },
      },
    );
    devices.value = devices.value.filter((d) => d.id !== revokeTarget.value?.id);
    revokeTarget.value = null;
    confirmText.value = "";
    toast.success(t("ops.drawer.deactivateSuccess", { name: targetName }));
    emit("updated");
  } catch (err) {
    saveError.value = err instanceof ApiError ? err.message : t("ops.drawer.deactivateError");
  } finally {
    revoking.value = false;
  }
}
</script>

<template>
  <DialogRoot :open="open" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <DialogOverlay class="fixed inset-0 z-50 bg-black/40 backdrop-blur-xs" />
      <DialogContent
        class="fixed inset-y-0 right-0 z-50 flex w-full max-w-lg flex-col border-l border-border bg-card text-card-foreground shadow-2xl focus:outline-none"
      >
        <!-- Drawer Header -->
        <div class="flex items-start justify-between gap-4 border-b border-border px-6 py-4">
          <div class="space-y-1 min-w-0">
            <DialogTitle class="truncate text-lg font-semibold leading-tight">
              {{
                tenant
                  ? t("ops.drawer.titleWithTenant", { name: tenant.name })
                  : t("ops.drawer.titleDefault")
              }}
            </DialogTitle>
            <DialogDescription class="text-xs text-muted-foreground">
              {{ t("ops.drawer.description") }}
            </DialogDescription>
          </div>
          <button
            type="button"
            :aria-label="t('ops.drawer.closePanel')"
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            @click="emit('update:open', false)"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <!-- Drawer Body -->
        <div v-if="tenant" class="flex-1 overflow-y-auto px-6 py-5 space-y-6">
          <Alert v-if="saveError" variant="destructive">
            {{ saveError }}
          </Alert>

          <!-- Mode Switch -->
          <div class="space-y-2">
            <p class="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {{ t("ops.drawer.modeHeading") }}
            </p>
            <div class="grid grid-cols-2 gap-2 rounded-sm border border-border bg-muted/40 p-1">
              <button
                type="button"
                :aria-pressed="mode === 'offline'"
                :class="[
                  'rounded-sm py-2 text-xs font-medium transition-colors',
                  mode === 'offline'
                    ? 'bg-foreground text-background'
                    : 'text-muted-foreground hover:text-foreground',
                ]"
                @click="mode = 'offline'"
              >
                {{ t("ops.drawer.optionOffline") }}
              </button>
              <button
                type="button"
                :aria-pressed="mode === 'online'"
                :class="[
                  'rounded-sm py-2 text-xs font-medium transition-colors',
                  mode === 'online'
                    ? 'bg-emerald-700 text-white'
                    : 'text-muted-foreground hover:text-foreground',
                ]"
                @click="mode = 'online'"
              >
                {{ t("ops.drawer.optionOnline") }}
              </button>
            </div>
          </div>

          <!-- Seats & Expiry -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Field v-slot="{ id }" :label="t('ops.drawer.seatsLabel')">
              <div class="flex items-center gap-1.5">
                <Input
                  :id="id"
                  v-model="deviceSeats"
                  type="number"
                  min="1"
                  max="100"
                  class="font-mono"
                />
                <Button
                  v-for="n in [1, 2, 5]"
                  :key="n"
                  variant="outline"
                  size="sm"
                  @click="deviceSeats = n"
                >
                  {{ n }}
                </Button>
              </div>
            </Field>

            <Field v-slot="{ id }" :label="t('ops.drawer.expiryLabel')">
              <Input
                v-if="mode === 'online'"
                :id="id"
                v-model="expiresAt"
                type="date"
                class="font-mono"
              />
              <div
                v-else
                class="flex h-10 items-center rounded-sm bg-muted/40 px-3 text-xs text-muted-foreground"
              >
                {{ t("ops.drawer.perpetualLabel") }}
              </div>
            </Field>
          </div>

          <div class="flex justify-end gap-2">
            <Button variant="outline" @click="emit('update:open', false)">
              {{ t("ops.drawer.cancel") }}
            </Button>
            <Button :disabled="saving" @click="saveLicense">
              {{ saving ? t("ops.drawer.saving") : t("ops.drawer.saveButton") }}
            </Button>
          </div>

          <!-- Active Terminals -->
          <div class="border-t border-border pt-4 space-y-3">
            <div class="flex items-center justify-between">
              <h3 class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                {{
                  t("ops.drawer.activeTerminalsTitle", {
                    count: devices.length,
                    seats: deviceSeats,
                  })
                }}
              </h3>
              <StatusBadge
                :status="tenant.license.perpetual ? 'perpetual' : tenant.license.state"
              />
            </div>

            <div v-if="loadingDevices" class="space-y-2">
              <div v-for="n in 2" :key="n" class="h-12 animate-pulse rounded-sm bg-muted/60" />
            </div>
            <EmptyState
              v-else-if="devices.length === 0"
              compact
              :icon="Laptop"
              :title="t('ops.drawer.emptyTitle')"
              :description="t('ops.drawer.emptyDesc')"
            />
            <ul v-else class="space-y-2">
              <li
                v-for="d in devices"
                :key="d.id"
                class="flex items-center justify-between gap-3 rounded-sm border border-border bg-muted/30 px-3 py-2.5 text-xs"
              >
                <div class="min-w-0">
                  <p class="inline-flex items-center gap-1.5 font-medium text-foreground">
                    <Laptop class="h-3.5 w-3.5 text-muted-foreground" />
                    {{ d.name || d.deviceName || d.id }}
                  </p>
                  <p class="font-mono text-xs text-muted-foreground">
                    v{{ d.appVersion || "—" }} · {{ formatDateTime(d.lastSeenAt) }}
                  </p>
                </div>
                <Button
                  variant="destructive"
                  size="sm"
                  @click="
                    revokeTarget = d;
                    confirmText = '';
                  "
                >
                  {{ t("ops.drawer.deactivate") }}
                </Button>
              </li>
            </ul>

            <!-- Type-to-confirm destructive action -->
            <div
              v-if="revokeTarget"
              class="rounded-sm border border-destructive/40 bg-destructive/5 p-4 space-y-3"
            >
              <div class="flex items-start gap-2 text-xs text-destructive">
                <ShieldAlert class="h-4 w-4 shrink-0 mt-0.5" />
                <i18n-t keypath="ops.drawer.confirmWarning" tag="p">
                  <template #device>
                    <strong>{{ revokeTarget.name || revokeTarget.id }}</strong>
                  </template>
                  <template #store>
                    <strong class="font-mono">{{ expectedConfirm }}</strong>
                  </template>
                </i18n-t>
              </div>
              <Input v-model="confirmText" :placeholder="expectedConfirm" variant="default" />
              <div class="flex justify-end gap-2">
                <Button variant="outline" size="sm" @click="revokeTarget = null">
                  {{ t("ops.drawer.cancel") }}
                </Button>
                <Button
                  variant="destructive"
                  size="sm"
                  :disabled="confirmText !== expectedConfirm || revoking"
                  @click="confirmDeactivate"
                >
                  {{ revoking ? t("ops.drawer.revoking") : t("ops.drawer.confirmDeactivate") }}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
