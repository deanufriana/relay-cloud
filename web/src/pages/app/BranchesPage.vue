<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { KeyRound, Laptop, Store as StoreIcon } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { brand } from "@/config/brand";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { formatDateTime } from "@/lib/utils";
import type { DeviceDTO, Envelope, LicenseStatusDTO } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();
const devices = ref<DeviceDTO[]>([]);
const licenseStatus = ref<LicenseStatusDTO | null>(null);
const loading = ref(false);

const isOwner = computed(() => auth.hasMinRole("owner"));

// Redeem modal
const redeemOpen = ref(false);
const licenseKey = ref("");
const redeemBusy = ref(false);
const redeemError = ref("");

// Revoke confirm
const revokeOpen = ref(false);
const revokeBusy = ref(false);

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

async function submitRedeem() {
  const key = licenseKey.value.trim();
  if (!key) {
    redeemError.value = t("owner.branches.redeem.keyRequired");
    return;
  }
  redeemBusy.value = true;
  redeemError.value = "";
  try {
    const updated = await auth.api<LicenseStatusDTO>("/license/redeem", {
      method: "POST",
      body: { key },
    });
    licenseStatus.value = updated;
    redeemOpen.value = false;
    licenseKey.value = "";
    toast.success(t("owner.branches.redeem.success"));
  } catch (err) {
    redeemError.value = err instanceof ApiError ? err.message : t("owner.branches.redeem.error");
  } finally {
    redeemBusy.value = false;
  }
}

async function confirmRevoke() {
  revokeBusy.value = true;
  try {
    await auth.api("/license/revoke", { method: "POST" });
    revokeOpen.value = false;
    toast.success(t("owner.branches.revoke.success"));
    await loadBranches();
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : t("owner.branches.revoke.error"));
  } finally {
    revokeBusy.value = false;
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
      <div class="flex flex-wrap gap-2">
        <Button v-if="isOwner" class="gap-1.5" @click="redeemOpen = true">
          <KeyRound class="h-4 w-4" />
          {{ t("owner.branches.redeemButton") }}
        </Button>
        <a :href="`mailto:${brand.supportEmail}`">
          <Button variant="outline">{{ t("owner.branches.upgradeButton") }}</Button>
        </a>
      </div>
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
              licenseStatus &&
              (store.id === auth.activeStore?.id || auth.manageableStores.length === 1)
                ? String(licenseStatus.state ?? 'active')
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

          <div class="border-t border-border pt-3 space-y-2">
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

          <div
            v-if="isOwner && licenseStatus && licenseStatus.state !== 'revoked'"
            class="flex justify-end border-t border-border pt-3"
          >
            <Button
              variant="ghost"
              size="sm"
              class="text-destructive hover:text-destructive"
              @click="revokeOpen = true"
            >
              {{ t("owner.branches.revokeButton") }}
            </Button>
          </div>
        </template>
      </div>
    </div>

    <!-- Redeem Dialog -->
    <Dialog
      :open="redeemOpen"
      :title="t('owner.branches.redeem.title')"
      @update:open="redeemOpen = $event"
    >
      <form class="space-y-4" @submit.prevent="submitRedeem">
        <p class="text-xs text-muted-foreground">
          {{ t("owner.branches.redeem.descriptionPrefix") }}
          <span class="font-mono">RLY-DEMO-2026</span
          >{{ t("owner.branches.redeem.descriptionSuffix") }}
        </p>
        <Alert v-if="redeemError" variant="destructive">
          {{ redeemError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('owner.branches.redeem.keyLabel')">
          <Input
            :id="id"
            v-model="licenseKey"
            :placeholder="t('owner.branches.redeem.keyPlaceholder')"
            class="font-mono uppercase"
            required
          />
        </Field>
        <div class="flex justify-end gap-2">
          <Button type="button" variant="outline" @click="redeemOpen = false">
            {{ t("owner.branches.redeem.cancel") }}
          </Button>
          <Button type="submit" :disabled="redeemBusy">
            {{
              redeemBusy ? t("owner.branches.redeem.verifying") : t("owner.branches.redeem.submit")
            }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Revoke Confirm -->
    <Dialog
      :open="revokeOpen"
      :title="t('owner.branches.revoke.title')"
      :description="t('owner.branches.revoke.description')"
      @update:open="revokeOpen = $event"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="revokeOpen = false">
          {{ t("owner.branches.revoke.cancel") }}
        </Button>
        <Button type="button" variant="destructive" :disabled="revokeBusy" @click="confirmRevoke">
          {{
            revokeBusy ? t("owner.branches.revoke.processing") : t("owner.branches.revoke.confirm")
          }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
