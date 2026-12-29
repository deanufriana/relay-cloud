<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import { watchDebounced } from "@vueuse/core";
import { Plus, Search, SlidersHorizontal, Store } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import LicenseSeatDrawer from "@/components/ops/LicenseSeatDrawer.vue";
import { useOpsAuthStore } from "@/stores/opsAuth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import { formatDateTime } from "@/lib/utils";
import type { Envelope, TenantSummary } from "@/lib/types";

const { t } = useI18n();
const opsAuth = useOpsAuthStore();
const toast = useToastStore();

const filterChips = computed(() => [
  { id: "all" as const, label: t("ops.tenants.chipAll") },
  { id: "online" as const, label: t("ops.tenants.chipOnline") },
  { id: "perpetual" as const, label: t("ops.tenants.chipPerpetual") },
  { id: "attention" as const, label: t("ops.tenants.chipAttention") },
]);

const tenants = ref<TenantSummary[]>([]);
const search = ref("");
const filterChip = ref<"all" | "online" | "perpetual" | "attention">("all");
const loading = ref(false);
const error = ref("");

const filteredTenants = computed(() => {
  switch (filterChip.value) {
    case "online":
      return tenants.value.filter(
        (t) => t.license.mode === "online" && t.license.state === "active",
      );
    case "perpetual":
      return tenants.value.filter((t) => t.license.perpetual || t.license.mode === "offline");
    case "attention":
      return tenants.value.filter(
        (t) =>
          t.license.state === "grace" ||
          t.license.state === "expired" ||
          t.license.state === "revoked" ||
          t.license.accessStatus === "offline_floor",
      );
    default:
      return tenants.value;
  }
});

const drawerOpen = ref(false);
const selectedTenant = ref<TenantSummary | null>(null);

const createOpen = ref(false);
const creating = ref(false);
const createError = ref("");
const createForm = reactive({
  storeName: "",
  city: "",
  province: "",
  fullName: "",
  username: "",
  email: "",
  password: "",
  mode: "offline" as "offline" | "online",
  deviceSeats: 1,
});

let loadSeq = 0;

async function loadTenants() {
  const seq = ++loadSeq;
  loading.value = true;
  error.value = "";
  const qs = search.value.trim() ? `?search=${encodeURIComponent(search.value.trim())}` : "";
  try {
    const res = await opsAuth.api<Envelope<TenantSummary>>(`/admin/stores${qs}`);
    if (seq !== loadSeq) return;
    tenants.value = res.data ?? [];
  } catch (err) {
    if (seq !== loadSeq) return;
    error.value = err instanceof ApiError ? err.message : t("ops.tenants.loadError");
  } finally {
    if (seq === loadSeq) loading.value = false;
  }
}

function openDrawer(tenant: TenantSummary) {
  selectedTenant.value = tenant;
  drawerOpen.value = true;
}

async function createTenant() {
  creating.value = true;
  createError.value = "";
  try {
    await opsAuth.api("/admin/stores", {
      method: "POST",
      body: {
        store: {
          name: createForm.storeName.trim(),
          city: createForm.city.trim(),
          province: createForm.province.trim(),
          timezone: "Asia/Jakarta",
        },
        fullName: createForm.fullName.trim(),
        username: createForm.username.trim(),
        email: createForm.email.trim(),
        password: createForm.password,
        license: {
          mode: createForm.mode,
          plan: createForm.mode === "offline" ? "perpetual" : "starter",
          deviceSeats: Number(createForm.deviceSeats),
        },
      },
    });
    createOpen.value = false;
    createForm.storeName = "";
    createForm.fullName = "";
    createForm.username = "";
    createForm.email = "";
    createForm.password = "";
    toast.success(t("ops.tenants.createSuccess"));
    await loadTenants();
  } catch (err) {
    createError.value = err instanceof ApiError ? err.message : t("ops.tenants.createError");
  } finally {
    creating.value = false;
  }
}

watchDebounced(
  search,
  () => {
    loadTenants();
  },
  { debounce: 250 },
);

onMounted(loadTenants);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("ops.tenants.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("ops.tenants.subtitle") }}
        </p>
      </div>
      <Button @click="createOpen = true">
        <Plus class="h-4 w-4" />
        {{ t("ops.tenants.createButton") }}
      </Button>
    </div>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="max-w-sm w-full">
        <Input v-model="search" :placeholder="t('ops.tenants.searchPlaceholder')" />
      </div>

      <div
        class="flex flex-wrap items-center gap-1.5"
        role="group"
        :aria-label="t('ops.tenants.filterAriaLabel')"
      >
        <button
          v-for="chip in filterChips"
          :key="chip.id"
          type="button"
          :aria-pressed="filterChip === chip.id"
          :class="[
            'rounded-full px-3 py-1 text-xs font-medium transition-colors',
            filterChip === chip.id
              ? 'bg-foreground text-background'
              : 'bg-muted text-muted-foreground hover:text-foreground',
          ]"
          @click="filterChip = chip.id"
        >
          {{ chip.label }}
        </button>
      </div>
    </div>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <div class="overflow-x-auto rounded-lg border border-border bg-card shadow-2xs">
      <table class="w-full min-w-190 text-left text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground"
        >
          <tr>
            <th class="px-5 py-3">{{ t("ops.tenants.colStoreName") }}</th>
            <th class="px-5 py-3">{{ t("ops.tenants.colOwner") }}</th>
            <th class="px-5 py-3">{{ t("ops.tenants.colMode") }}</th>
            <th class="px-5 py-3">{{ t("ops.tenants.colLicenseStatus") }}</th>
            <th class="px-5 py-3 text-center">{{ t("ops.tenants.colSeats") }}</th>
            <th class="px-5 py-3">{{ t("ops.tenants.colLastSync") }}</th>
            <th class="px-5 py-3 text-right">{{ t("ops.tenants.colActions") }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <template v-if="loading">
            <tr v-for="n in 3" :key="n">
              <td colspan="7" class="px-5 py-3.5">
                <div class="h-5 w-full animate-pulse rounded-sm bg-muted/60" />
              </td>
            </tr>
          </template>
          <tr v-else-if="filteredTenants.length === 0">
            <td colspan="7" class="p-0">
              <EmptyState
                v-if="search || filterChip !== 'all'"
                :icon="Search"
                :title="t('ops.tenants.emptyFilteredTitle')"
                :description="t('ops.tenants.emptyFilteredDesc')"
              >
                <Button
                  variant="outline"
                  size="sm"
                  @click="
                    search = '';
                    filterChip = 'all';
                  "
                >
                  {{ t("ops.tenants.resetFilter") }}
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="Store"
                :title="t('ops.tenants.emptyTitle')"
                :description="t('ops.tenants.emptyDesc')"
              >
                <Button size="sm" @click="createOpen = true">
                  <Plus class="size-3.5" />
                  {{ t("ops.tenants.createButton") }}
                </Button>
              </EmptyState>
            </td>
          </tr>
          <tr v-for="tenant in filteredTenants" :key="tenant.id">
            <td class="px-5 py-3.5">
              <p class="font-medium text-foreground">{{ tenant.name }}</p>
              <p class="text-xs text-muted-foreground">{{ tenant.city || "—" }}</p>
            </td>
            <td class="px-5 py-3.5">
              <p class="text-sm text-foreground">{{ tenant.owner.fullName }}</p>
              <p class="text-xs font-mono text-muted-foreground">{{ tenant.owner.email }}</p>
            </td>
            <td class="px-5 py-3.5 uppercase font-mono text-xs text-foreground">
              {{ tenant.license.mode }}
            </td>
            <td class="px-5 py-3.5">
              <StatusBadge
                :status="
                  tenant.license.perpetual
                    ? 'perpetual'
                    : tenant.license.accessStatus === 'offline_floor'
                      ? 'floor'
                      : tenant.license.state
                "
              />
            </td>
            <td class="px-5 py-3.5 text-center font-mono text-xs tabular-nums">
              {{ tenant.license.activeSeats }} / {{ tenant.license.deviceSeats }}
            </td>
            <td class="px-5 py-3.5 font-mono text-xs text-muted-foreground">
              {{ formatDateTime(tenant.devices.lastSeenAt) }}
            </td>
            <td class="px-5 py-3.5 text-right">
              <Button variant="outline" size="sm" @click="openDrawer(tenant)">
                <SlidersHorizontal class="h-3.5 w-3.5" />
                {{ t("ops.tenants.manageLicense") }}
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <LicenseSeatDrawer v-model:open="drawerOpen" :tenant="selectedTenant" @updated="loadTenants" />

    <Dialog
      v-model:open="createOpen"
      :title="t('ops.tenants.dialogTitle')"
      :description="t('ops.tenants.dialogDesc')"
    >
      <form class="space-y-4" @submit.prevent="createTenant">
        <Alert v-if="createError" variant="destructive">
          {{ createError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('ops.tenants.fieldStoreName')">
          <Input
            :id="id"
            v-model="createForm.storeName"
            required
            :placeholder="t('ops.tenants.placeholderStoreName')"
          />
        </Field>
        <div class="grid grid-cols-2 gap-3">
          <Field v-slot="{ id }" :label="t('ops.tenants.fieldCity')">
            <Input
              :id="id"
              v-model="createForm.city"
              :placeholder="t('ops.tenants.placeholderCity')"
            />
          </Field>
          <Field v-slot="{ id }" :label="t('ops.tenants.fieldProvince')">
            <Input
              :id="id"
              v-model="createForm.province"
              :placeholder="t('ops.tenants.placeholderProvince')"
            />
          </Field>
        </div>
        <Field v-slot="{ id }" :label="t('ops.tenants.fieldOwnerName')">
          <Input
            :id="id"
            v-model="createForm.fullName"
            required
            :placeholder="t('ops.tenants.placeholderOwnerName')"
          />
        </Field>
        <div class="grid grid-cols-2 gap-3">
          <Field v-slot="{ id }" :label="t('ops.tenants.fieldUsername')">
            <Input :id="id" v-model="createForm.username" required />
          </Field>
          <Field v-slot="{ id }" :label="t('ops.tenants.fieldEmail')">
            <Input :id="id" v-model="createForm.email" type="email" required />
          </Field>
        </div>
        <Field v-slot="{ id }" :label="t('ops.tenants.fieldInitialPassword')">
          <Input :id="id" v-model="createForm.password" type="password" required />
        </Field>
        <div class="grid grid-cols-2 gap-3">
          <Field v-slot="{ id }" :label="t('ops.tenants.fieldLicenseMode')">
            <Select :id="id" v-model="createForm.mode" variant="muted" class="w-full">
              <option value="offline">{{ t("ops.tenants.optionOffline") }}</option>
              <option value="online">{{ t("ops.tenants.optionOnline") }}</option>
            </Select>
          </Field>
          <Field v-slot="{ id }" :label="t('ops.tenants.fieldDeviceSeats')">
            <Input
              :id="id"
              v-model="createForm.deviceSeats"
              type="number"
              min="1"
              max="100"
              class="font-mono"
            />
          </Field>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="createOpen = false">
            {{ t("ops.tenants.cancel") }}
          </Button>
          <Button type="submit" :disabled="creating">
            {{ creating ? t("ops.tenants.creating") : t("ops.tenants.createSubmit") }}
          </Button>
        </div>
      </form>
    </Dialog>
  </div>
</template>
