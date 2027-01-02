<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import {
  ArrowRight,
  CreditCard,
  Laptop,
  Loader2,
  Plus,
  Store as StoreIcon,
  Trash2,
} from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import { Card, CardContent } from "@/components/ui/card";
import Dialog from "@/components/ui/Dialog.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Input from "@/components/ui/Input.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import { Separator } from "@/components/ui/separator";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { ApiError } from "@/lib/api";
import { type BillingConfig, loadSnapScript } from "@/lib/midtrans";
import { useAuthStore } from "@/stores/auth";
import { useSwrCacheStore } from "@/stores/swrCache";
import { useToastStore } from "@/stores/toast";
import { formatDateTime, formatIDR } from "@/lib/utils";
import type { DeviceDTO, Envelope, LicenseStatusDTO } from "@/lib/types";

interface BillingOrder {
  orderCode: string;
  status: string;
  snapToken?: string;
  paymentUrl?: string;
}

const { t } = useI18n();
const auth = useAuthStore();
const cache = useSwrCacheStore();
const toast = useToastStore();
const devices = ref<DeviceDTO[]>([]);
const licenseStatus = ref<LicenseStatusDTO | null>(null);
const billingConfig = ref<BillingConfig | null>(null);
const loading = ref(false);

const isOwner = computed(() => auth.hasMinRole("owner"));
const canManageDevices = computed(() => auth.hasMinRole("admin"));
const releaseTarget = ref<DeviceDTO | null>(null);
const releaseBusy = ref(false);
const releaseError = ref("");
const addOpen = ref(false);
const addBusy = ref(false);
const addError = ref("");
const branchName = ref("");
const branchTimezone = ref("Asia/Jakarta");
const addCycle = ref<"monthly" | "annual">("monthly");

const renewAllOpen = ref(false);
const renewAllBusy = ref(false);
const renewAllError = ref("");
const renewAllCycle = ref<"monthly" | "annual">("annual");

const renewAllCycleModel = computed<string>({
  get: () => renewAllCycle.value,
  set: (val) => {
    if (val === "monthly" || val === "annual") renewAllCycle.value = val;
  },
});

const ownedBranches = computed(() => auth.manageableStores.filter((s) => s.role === "owner"));

const renewAllMultiplier = computed(() => {
  const c = billingConfig.value;
  if (!c) return 1;
  return renewAllCycle.value === "annual" ? c.annualMonths : 1;
});

const renewAllBaseEstimate = computed(() => {
  const c = billingConfig.value;
  if (!c) return 0;
  return c.baseMonthlyIdr * renewAllMultiplier.value * ownedBranches.value.length;
});

const seatPercent = computed(() => {
  const maxSeats = licenseStatus.value?.deviceSeats ?? 0;
  if (maxSeats <= 0) return 0;
  const active = licenseStatus.value?.activeSeats ?? devices.value.length;
  return Math.min(100, Math.round((active / maxSeats) * 100));
});

function isCurrentCard(storeId: string): boolean {
  return storeId === auth.activeStore?.id || auth.manageableStores.length === 1;
}

const addCycleModel = computed<string>({
  get: () => addCycle.value,
  set: (val) => {
    if (val === "monthly" || val === "annual") addCycle.value = val;
  },
});

const addMultiplier = computed(() => {
  const c = billingConfig.value;
  if (!c) return 1;
  return addCycle.value === "annual" ? c.annualMonths : 1;
});

const addTotalIdr = computed(() => {
  const c = billingConfig.value;
  if (!c) return 0;
  return c.baseMonthlyIdr * addMultiplier.value;
});

async function pollBranchCreated(orderCode: string) {
  for (let attempt = 0; attempt < 4; attempt++) {
    await new Promise((resolve) => setTimeout(resolve, 2000));
    const synced = await auth
      .api<BillingOrder>(`/billing/orders/${encodeURIComponent(orderCode)}/sync`, {
        method: "POST",
      })
      .catch(() => null);
    if (synced?.status === "paid") {
      await auth.refresh();
      await loadBranches();
      return;
    }
  }
  await auth.refresh();
  await loadBranches();
}

function openAddDialog() {
  branchName.value = "";
  branchTimezone.value = "Asia/Jakarta";
  addCycle.value = "monthly";
  addError.value = "";
  addOpen.value = true;
}

async function submitAddBranch() {
  const name = branchName.value.trim();
  if (!name) {
    addError.value = t("owner.branches.addBranch.nameRequired");
    return;
  }
  addBusy.value = true;
  addError.value = "";
  try {
    const order = await auth.api<BillingOrder>("/billing/checkout", {
      method: "POST",
      body: {
        planCode: "starter",
        cycle: addCycle.value,
        extraSeats: 0,
        newStoreName: name,
        newStoreTimezone: branchTimezone.value,
      },
    });
    addOpen.value = false;
    if (order.snapToken && billingConfig.value?.clientKey) {
      const loaded = await loadSnapScript(
        billingConfig.value.clientKey,
        billingConfig.value.isProduction,
      );
      if (loaded && window.snap) {
        window.snap.pay(order.snapToken, {
          onSuccess: async () => {
            toast.success(t("owner.branches.addBranch.success"));
            await pollBranchCreated(order.orderCode);
          },
          onPending: () => {
            toast.success(t("owner.settings.billing.paymentPending"));
          },
          onError: () => {
            toast.error(t("owner.settings.billing.paymentError"));
          },
        });
        return;
      }
    }
    if (order.paymentUrl) {
      window.open(order.paymentUrl, "_blank", "noopener,noreferrer");
    }
  } catch (err) {
    addError.value = err instanceof ApiError ? err.message : t("owner.branches.addBranch.error");
  } finally {
    addBusy.value = false;
  }
}

async function submitRenewAll() {
  renewAllBusy.value = true;
  renewAllError.value = "";
  try {
    const order = await auth.api<BillingOrder>("/billing/checkout-all", {
      method: "POST",
      body: { cycle: renewAllCycle.value },
    });
    renewAllOpen.value = false;
    if (order.snapToken && billingConfig.value?.clientKey) {
      const loaded = await loadSnapScript(
        billingConfig.value.clientKey,
        billingConfig.value.isProduction,
      );
      if (loaded && window.snap) {
        window.snap.pay(order.snapToken, {
          onSuccess: async () => {
            toast.success(t("owner.branches.renewAll.success"));
            await pollBranchCreated(order.orderCode);
          },
          onPending: () => {
            toast.success(t("owner.settings.billing.paymentPending"));
          },
          onError: () => {
            toast.error(t("owner.settings.billing.paymentError"));
          },
        });
        return;
      }
    }
    if (order.paymentUrl) {
      window.open(order.paymentUrl, "_blank", "noopener,noreferrer");
    }
  } catch (err) {
    renewAllError.value =
      err instanceof ApiError ? err.message : t("owner.branches.renewAll.error");
  } finally {
    renewAllBusy.value = false;
  }
}

async function confirmReleaseSeat() {
  const target = releaseTarget.value;
  if (!target) return;
  releaseBusy.value = true;
  releaseError.value = "";
  const label = target.name || target.deviceName || target.id.slice(0, 8);
  try {
    await auth.api(`/sync/devices/${target.id}/release-seat`, { method: "POST" });
    releaseTarget.value = null;
    toast.success(t("owner.branches.releaseSeat.success", { name: label }));
    await loadBranches();
  } catch (err) {
    releaseError.value =
      err instanceof ApiError ? err.message : t("owner.branches.releaseSeat.error");
  } finally {
    releaseBusy.value = false;
  }
}

async function loadBranches() {
  const cacheKey = `branches:${auth.activeStoreId ?? "none"}`;
  type BranchesSnapshot = {
    devices: DeviceDTO[];
    licenseStatus: LicenseStatusDTO | null;
    billingConfig: BillingConfig | null;
  };
  const cached = cache.apply<BranchesSnapshot>(cacheKey, loading, (snap) => {
    devices.value = snap.devices;
    licenseStatus.value = snap.licenseStatus;
    billingConfig.value = snap.billingConfig;
  });
  try {
    const [devRes, licRes, cfgRes] = await Promise.allSettled([
      auth.api<Envelope<DeviceDTO>>("/sync/devices"),
      auth.api<LicenseStatusDTO>("/license/summary"),
      auth.api<BillingConfig>("/billing/config"),
    ]);
    let anyOk = false;
    if (devRes.status === "fulfilled") {
      devices.value = devRes.value.data ?? [];
      anyOk = true;
    } else if (!cached) {
      devices.value = [];
    }
    if (licRes.status === "fulfilled") {
      licenseStatus.value = licRes.value;
      anyOk = true;
    } else if (!cached) {
      licenseStatus.value = null;
    }
    if (cfgRes.status === "fulfilled") {
      billingConfig.value = cfgRes.value;
      anyOk = true;
    } else if (!cached) {
      billingConfig.value = null;
    }
    if (anyOk) {
      cache.set<BranchesSnapshot>(cacheKey, {
        devices: devices.value,
        licenseStatus: licenseStatus.value,
        billingConfig: billingConfig.value,
      });
    }
  } finally {
    loading.value = false;
  }
}

watch(() => auth.activeStoreId, loadBranches, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <PageHeader :title="t('owner.branches.title')" :subtitle="t('owner.branches.subtitle')">
      <template #actions>
        <Button
          v-if="isOwner && billingConfig?.enabled && ownedBranches.length > 1"
          variant="outline"
          class="gap-1.5"
          @click="renewAllOpen = true"
        >
          <CreditCard class="h-4 w-4" />
          {{ t("owner.branches.renewAllButton") }}
        </Button>
        <Button v-if="isOwner && billingConfig?.enabled" class="gap-1.5" @click="openAddDialog">
          <Plus class="h-4 w-4" />
          {{ t("owner.branches.addBranchButton") }}
        </Button>
      </template>
    </PageHeader>

    <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <Card
        v-for="store in auth.manageableStores"
        :key="store.id"
        :class="
          isCurrentCard(store.id)
            ? 'border-primary/40 ring-1 ring-primary/10'
            : 'flex flex-col justify-between'
        "
      >
        <CardContent class="space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3 min-w-0">
              <div
                :class="[
                  'inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-sm',
                  isCurrentCard(store.id)
                    ? 'bg-primary/10 text-primary'
                    : 'bg-muted text-muted-foreground',
                ]"
              >
                <StoreIcon class="h-5 w-5" />
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-2">
                  <h2 class="truncate font-semibold text-foreground">{{ store.name }}</h2>
                  <Badge
                    v-if="isCurrentCard(store.id) && auth.manageableStores.length > 1"
                    variant="outline"
                    class="text-[10px] shrink-0"
                  >
                    {{ t("owner.branches.activeBranchBadge") }}
                  </Badge>
                </div>
                <p class="text-xs text-muted-foreground uppercase">
                  {{ store.role }} · {{ store.timezone }}
                </p>
              </div>
            </div>
            <StatusBadge
              v-if="isCurrentCard(store.id) && licenseStatus"
              :status="
                licenseStatus.perpetual ? 'perpetual' : String(licenseStatus.state ?? 'active')
              "
            />
          </div>

          <template v-if="isCurrentCard(store.id)">
            <div
              v-if="licenseStatus"
              class="grid grid-cols-2 gap-3 rounded-sm bg-muted/40 p-3 text-xs"
            >
              <div>
                <p class="text-muted-foreground">{{ t("owner.branches.planAndMode") }}</p>
                <p class="font-semibold uppercase text-foreground">
                  {{ licenseStatus.plan || "—" }} · {{ licenseStatus.mode || "online" }}
                </p>
              </div>
              <div>
                <div class="flex items-center justify-between">
                  <p class="text-muted-foreground">{{ t("owner.branches.deviceQuota") }}</p>
                  <p class="font-mono font-semibold text-foreground">
                    {{ licenseStatus.activeSeats ?? devices.length }} /
                    {{ licenseStatus.deviceSeats ?? "—" }}
                  </p>
                </div>
                <div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    class="h-full rounded-full bg-primary transition-all"
                    :style="{ width: `${seatPercent}%` }"
                  />
                </div>
              </div>
              <div
                class="col-span-2 flex items-center justify-between border-t border-border/60 pt-2"
              >
                <span class="text-muted-foreground">{{ t("owner.branches.validUntil") }}</span>
                <span class="font-medium text-foreground">
                  {{
                    licenseStatus.perpetual
                      ? t("owner.branches.perpetual")
                      : licenseStatus.expiresAt
                        ? formatDateTime(licenseStatus.expiresAt)
                        : "—"
                  }}
                </span>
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
                  <div class="flex items-center gap-2">
                    <span class="font-mono text-muted-foreground">
                      {{ formatDateTime(d.lastSeenAt ?? d.registeredAt) }}
                    </span>
                    <Button
                      v-if="canManageDevices"
                      variant="ghost"
                      size="sm"
                      class="h-7 gap-1 px-2 text-xs text-destructive hover:bg-destructive/10 hover:text-destructive"
                      @click="
                        releaseError = '';
                        releaseTarget = d;
                      "
                    >
                      <Trash2 class="h-3.5 w-3.5" />
                      {{ t("owner.branches.releaseSeat.button") }}
                    </Button>
                  </div>
                </li>
              </ul>
            </div>

            <Separator />
            <div class="flex justify-end">
              <RouterLink to="/app/settings?tab=billing">
                <Button variant="ghost" size="sm" class="gap-1.5 text-primary hover:text-primary">
                  <CreditCard class="h-3.5 w-3.5" />
                  {{ t("owner.branches.manageBillingButton") }}
                  <ArrowRight class="h-3.5 w-3.5" />
                </Button>
              </RouterLink>
            </div>
          </template>

          <div v-else class="pt-2">
            <Button
              variant="outline"
              size="sm"
              class="w-full justify-between"
              @click="auth.selectStore(store.id)"
            >
              {{ t("owner.branches.switchToBranch") }}
              <ArrowRight class="h-3.5 w-3.5" />
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>

    <Dialog
      v-model:open="addOpen"
      :title="t('owner.branches.addBranch.title')"
      :description="t('owner.branches.addBranch.subtitle')"
    >
      <div class="space-y-4">
        <Alert v-if="addError" variant="destructive">{{ addError }}</Alert>

        <div class="space-y-1.5">
          <label for="new-branch-name" class="text-sm font-medium text-foreground">
            {{ t("owner.branches.addBranch.nameLabel") }}
          </label>
          <Input
            id="new-branch-name"
            v-model="branchName"
            :placeholder="t('owner.branches.addBranch.namePlaceholder')"
          />
        </div>

        <div class="space-y-1.5">
          <label for="new-branch-tz" class="text-sm font-medium text-foreground">
            {{ t("owner.branches.addBranch.timezoneLabel") }}
          </label>
          <select
            id="new-branch-tz"
            v-model="branchTimezone"
            class="h-10 w-full rounded-sm border border-input bg-background px-3 text-sm text-foreground"
          >
            <option value="Asia/Jakarta">{{ t("owner.settings.storeSection.tzWib") }}</option>
            <option value="Asia/Makassar">{{ t("owner.settings.storeSection.tzWita") }}</option>
            <option value="Asia/Jayapura">{{ t("owner.settings.storeSection.tzWit") }}</option>
          </select>
        </div>

        <ToggleGroup v-model="addCycleModel" type="single">
          <ToggleGroupItem value="monthly">
            {{ t("owner.settings.billing.cycleMonthly") }}
          </ToggleGroupItem>
          <ToggleGroupItem value="annual">
            {{ t("owner.settings.billing.cycleAnnual") }} ·
            {{ t("owner.settings.billing.saveTwoMonths") }}
          </ToggleGroupItem>
        </ToggleGroup>

        <Separator />

        <div class="flex items-center justify-between text-sm">
          <span class="text-muted-foreground">
            {{ t("owner.settings.billing.totalLabel", { seats: 2 }) }}
          </span>
          <span class="font-mono text-base font-bold tabular-nums text-foreground">
            {{ formatIDR(addTotalIdr) }}
          </span>
        </div>

        <div class="flex justify-end gap-2 pt-1">
          <Button variant="outline" :disabled="addBusy" @click="addOpen = false">
            {{ t("owner.branches.addBranch.cancel") }}
          </Button>
          <Button :disabled="addBusy" class="gap-1.5" @click="submitAddBranch">
            <Loader2 v-if="addBusy" class="size-4 animate-spin" />
            <CreditCard v-else class="size-4" />
            {{ t("owner.branches.addBranch.payButton") }}
          </Button>
        </div>
      </div>
    </Dialog>

    <Dialog
      v-model:open="renewAllOpen"
      :title="t('owner.branches.renewAll.title')"
      :description="t('owner.branches.renewAll.subtitle', { count: ownedBranches.length })"
    >
      <div class="space-y-4">
        <Alert v-if="renewAllError" variant="destructive">{{ renewAllError }}</Alert>

        <ToggleGroup v-model="renewAllCycleModel" type="single">
          <ToggleGroupItem value="monthly">
            {{ t("owner.settings.billing.cycleMonthly") }}
          </ToggleGroupItem>
          <ToggleGroupItem value="annual">
            {{ t("owner.settings.billing.cycleAnnual") }} ·
            {{ t("owner.settings.billing.saveTwoMonths") }}
          </ToggleGroupItem>
        </ToggleGroup>

        <ul class="divide-y divide-border rounded-sm border border-border text-sm">
          <li
            v-for="b in ownedBranches"
            :key="b.id"
            class="flex items-center justify-between px-3 py-2"
          >
            <span class="font-medium text-foreground">{{ b.name }}</span>
            <span class="text-xs text-muted-foreground uppercase">{{ b.timezone }}</span>
          </li>
        </ul>

        <p v-if="billingConfig" class="text-xs text-muted-foreground">
          {{
            t("owner.branches.renewAll.estimateNote", {
              total: formatIDR(renewAllBaseEstimate),
            })
          }}
        </p>

        <div class="flex justify-end gap-2 pt-1">
          <Button variant="outline" :disabled="renewAllBusy" @click="renewAllOpen = false">
            {{ t("owner.branches.renewAll.cancel") }}
          </Button>
          <Button :disabled="renewAllBusy" class="gap-1.5" @click="submitRenewAll">
            <Loader2 v-if="renewAllBusy" class="size-4 animate-spin" />
            <CreditCard v-else class="size-4" />
            {{ t("owner.branches.renewAll.confirm") }}
          </Button>
        </div>
      </div>
    </Dialog>

    <Dialog
      :open="releaseTarget !== null"
      :title="t('owner.branches.releaseSeat.title')"
      :description="
        t('owner.branches.releaseSeat.description', {
          name:
            releaseTarget?.name || releaseTarget?.deviceName || releaseTarget?.id.slice(0, 8) || '',
        })
      "
      @update:open="
        (open) => {
          if (!open && !releaseBusy) releaseTarget = null;
        }
      "
    >
      <div class="space-y-4">
        <Alert v-if="releaseError" variant="destructive">{{ releaseError }}</Alert>
        <div class="flex justify-end gap-2 pt-1">
          <Button variant="outline" :disabled="releaseBusy" @click="releaseTarget = null">
            {{ t("owner.branches.releaseSeat.cancel") }}
          </Button>
          <Button
            variant="destructive"
            :disabled="releaseBusy"
            class="gap-1.5"
            @click="confirmReleaseSeat"
          >
            <Loader2 v-if="releaseBusy" class="size-4 animate-spin" />
            <Trash2 v-else class="size-4" />
            {{
              releaseBusy
                ? t("owner.branches.releaseSeat.processing")
                : t("owner.branches.releaseSeat.confirm")
            }}
          </Button>
        </div>
      </div>
    </Dialog>
  </div>
</template>
