<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { watchDebounced } from "@vueuse/core";
import { Plus, Search, SlidersHorizontal, Store } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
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

const opsAuth = useOpsAuthStore();
const toast = useToastStore();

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
    error.value = err instanceof ApiError ? err.message : "Gagal memuat daftar tenant.";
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
    toast.success("Toko baru berhasil dibuat.");
    await loadTenants();
  } catch (err) {
    createError.value = err instanceof ApiError ? err.message : "Gagal membuat toko manual.";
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
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Tenants &amp; Stores</h1>
        <p class="text-sm text-muted-foreground">
          Direktori seluruh tenant Tunaique, status lisensi, dan kuota terminal.
        </p>
      </div>
      <Button @click="createOpen = true">
        <Plus class="h-4 w-4" />
        Buat Toko Manual
      </Button>
    </div>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="max-w-sm w-full">
        <Input v-model="search" placeholder="Cari nama toko atau owner..." />
      </div>

      <div
        class="flex flex-wrap items-center gap-1.5"
        role="group"
        aria-label="Filter status lisensi"
      >
        <button
          v-for="chip in [
            { id: 'all', label: 'Semua' },
            { id: 'online', label: 'Online' },
            { id: 'perpetual', label: 'Perpetual' },
            { id: 'attention', label: 'Grace / Expired' },
          ] as const"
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

    <div
      v-if="error"
      role="alert"
      class="rounded-sm border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
    >
      {{ error }}
    </div>

    <div class="overflow-x-auto rounded-lg border border-border bg-card shadow-2xs">
      <table class="w-full min-w-190 text-left text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground"
        >
          <tr>
            <th class="px-5 py-3">Nama Toko</th>
            <th class="px-5 py-3">Owner</th>
            <th class="px-5 py-3">Mode</th>
            <th class="px-5 py-3">Status Lisensi</th>
            <th class="px-5 py-3 text-center">Seats</th>
            <th class="px-5 py-3">Sinkron Terakhir</th>
            <th class="px-5 py-3 text-right">Aksi</th>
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
                title="Tidak ada tenant yang cocok"
                description="Ubah kata kunci pencarian atau reset filter untuk melihat semua tenant."
              >
                <Button
                  variant="outline"
                  size="sm"
                  @click="
                    search = '';
                    filterChip = 'all';
                  "
                >
                  Reset Filter
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="Store"
                title="Belum ada tenant terdaftar"
                description="Buat toko baru secara manual untuk mulai mengelola tenant dan lisensi."
              >
                <Button size="sm" @click="createOpen = true">
                  <Plus class="size-3.5" />
                  Buat Toko Manual
                </Button>
              </EmptyState>
            </td>
          </tr>
          <tr v-for="t in filteredTenants" :key="t.id">
            <td class="px-5 py-3.5">
              <p class="font-medium text-foreground">{{ t.name }}</p>
              <p class="text-xs text-muted-foreground">{{ t.city || "—" }}</p>
            </td>
            <td class="px-5 py-3.5">
              <p class="text-sm text-foreground">{{ t.owner.fullName }}</p>
              <p class="text-xs font-mono text-muted-foreground">{{ t.owner.email }}</p>
            </td>
            <td class="px-5 py-3.5 uppercase font-mono text-xs text-foreground">
              {{ t.license.mode }}
            </td>
            <td class="px-5 py-3.5">
              <StatusBadge
                :status="
                  t.license.perpetual
                    ? 'perpetual'
                    : t.license.accessStatus === 'offline_floor'
                      ? 'floor'
                      : t.license.state
                "
              />
            </td>
            <td class="px-5 py-3.5 text-center font-mono text-xs tabular-nums">
              {{ t.license.activeSeats }} / {{ t.license.deviceSeats }}
            </td>
            <td class="px-5 py-3.5 font-mono text-xs text-muted-foreground">
              {{ formatDateTime(t.devices.lastSeenAt) }}
            </td>
            <td class="px-5 py-3.5 text-right">
              <Button variant="outline" size="sm" @click="openDrawer(t)">
                <SlidersHorizontal class="h-3.5 w-3.5" />
                Kelola Lisensi
              </Button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <LicenseSeatDrawer v-model:open="drawerOpen" :tenant="selectedTenant" @updated="loadTenants" />

    <Dialog
      v-model:open="createOpen"
      title="Buat Toko Manual"
      description="Provisioning tenant baru beserta akun owner untuk klien offline atau enterprise."
    >
      <form class="space-y-4" @submit.prevent="createTenant">
        <div
          v-if="createError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
        >
          {{ createError }}
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">Nama Toko *</label>
          <Input v-model="createForm.storeName" required placeholder="Toko Contoh" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Kota</label>
            <Input v-model="createForm.city" placeholder="Jakarta" />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Provinsi</label>
            <Input v-model="createForm.province" placeholder="DKI Jakarta" />
          </div>
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">Nama Owner *</label>
          <Input v-model="createForm.fullName" required placeholder="Pemilik Toko" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Username *</label>
            <Input v-model="createForm.username" required />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Email *</label>
            <Input v-model="createForm.email" type="email" required />
          </div>
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">Password Awal *</label>
          <Input v-model="createForm.password" type="password" required />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Mode Lisensi</label>
            <Select v-model="createForm.mode" variant="muted" class="w-full">
              <option value="offline">Offline (Perpetual)</option>
              <option value="online">Online (Subscription)</option>
            </Select>
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Device Seats</label>
            <Input
              v-model="createForm.deviceSeats"
              type="number"
              min="1"
              max="100"
              class="font-mono"
            />
          </div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="createOpen = false">Batal</Button>
          <Button type="submit" :disabled="creating">
            {{ creating ? "Membuat..." : "Buat Toko" }}
          </Button>
        </div>
      </form>
    </Dialog>
  </div>
</template>
