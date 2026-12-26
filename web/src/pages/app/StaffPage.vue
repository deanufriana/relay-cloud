<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { Building2, KeyRound, Plus, Search, Users, UserX } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import type { Envelope, Role, UserDTO } from "@/lib/types";

const auth = useAuthStore();
const toast = useToastStore();
const users = ref<UserDTO[]>([]);
const search = ref("");
const loading = ref(false);
const error = ref("");
const notice = ref("");

// Add staff modal
const addOpen = ref(false);
const submitting = ref(false);
const formError = ref("");
const form = reactive({
  fullName: "",
  username: "",
  email: "",
  password: "",
  phone: "",
  role: "kasir" as Role,
});

// Reset password modal
const resetOpen = ref(false);
const resetTarget = ref<UserDTO | null>(null);
const newPassword = ref("");
const resetSubmitting = ref(false);
const resetError = ref("");

// Branch membership modal
const branchOpen = ref(false);
const branchTarget = ref<UserDTO | null>(null);
const branchRole = ref<Role>("kasir");
const branchBusy = ref<string | null>(null);
const branchError = ref("");

const filteredUsers = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q) return users.value;
  return users.value.filter(
    (u) =>
      u.fullName.toLowerCase().includes(q) ||
      u.username.toLowerCase().includes(q) ||
      u.email.toLowerCase().includes(q),
  );
});

function hasMembership(user: UserDTO, storeId: string): boolean {
  return (user.memberships ?? []).some((m) => m.storeId === storeId);
}

async function loadUsers() {
  loading.value = true;
  error.value = "";
  try {
    const res = await auth.api<Envelope<UserDTO>>("/users?perPage=100");
    users.value = res.data ?? [];
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "Gagal memuat daftar staf.";
  } finally {
    loading.value = false;
  }
}

async function createStaff() {
  submitting.value = true;
  formError.value = "";
  try {
    await auth.api("/users", {
      method: "POST",
      body: {
        fullName: form.fullName.trim(),
        username: form.username.trim(),
        email: form.email.trim(),
        password: form.password,
        phone: form.phone.trim() || undefined,
        role: form.role,
      },
    });
    addOpen.value = false;
    form.fullName = "";
    form.username = "";
    form.email = "";
    form.password = "";
    form.phone = "";
    form.role = "kasir";
    toast.success("Staf baru berhasil ditambahkan.");
    await loadUsers();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : "Gagal menambahkan staf.";
  } finally {
    submitting.value = false;
  }
}

function openResetPassword(user: UserDTO) {
  resetTarget.value = user;
  newPassword.value = "";
  resetError.value = "";
  resetOpen.value = true;
}

async function submitResetPassword() {
  if (!resetTarget.value) return;
  if (newPassword.value.length < 8) {
    resetError.value = "Password baru minimal 8 karakter.";
    return;
  }
  resetSubmitting.value = true;
  resetError.value = "";
  try {
    await auth.api(`/users/${resetTarget.value.id}/reset-password`, {
      method: "POST",
      body: { newPassword: newPassword.value },
    });
    notice.value = `Password untuk ${resetTarget.value.fullName} berhasil diperbarui.`;
    toast.success(notice.value);
    resetOpen.value = false;
  } catch (err) {
    resetError.value = err instanceof ApiError ? err.message : "Gagal mereset password.";
  } finally {
    resetSubmitting.value = false;
  }
}

function openBranchModal(user: UserDTO) {
  branchTarget.value = user;
  branchRole.value = user.role ?? user.memberships?.[0]?.role ?? "kasir";
  branchError.value = "";
  branchOpen.value = true;
}

async function toggleBranchMembership(storeId: string) {
  if (!branchTarget.value) return;
  branchBusy.value = storeId;
  branchError.value = "";
  try {
    const assigned = hasMembership(branchTarget.value, storeId);
    if (assigned) {
      await auth.api(`/users/${branchTarget.value.id}/memberships/${storeId}`, {
        method: "DELETE",
      });
    } else {
      await auth.api(`/users/${branchTarget.value.id}/memberships`, {
        method: "POST",
        storeId,
        body: { role: branchRole.value },
      });
    }
    await loadUsers();
    branchTarget.value = users.value.find((u) => u.id === branchTarget.value?.id) ?? null;
    toast.success(assigned ? "Cabang dilepas dari staf." : "Staf ditugaskan ke cabang.");
  } catch (err) {
    branchError.value =
      err instanceof ApiError ? err.message : "Gagal memperbarui penugasan cabang.";
  } finally {
    branchBusy.value = null;
  }
}

async function deactivateUser(user: UserDTO) {
  try {
    await auth.api(`/users/${user.id}`, { method: "DELETE" });
    toast.success(`${user.fullName} dinonaktifkan.`);
    await loadUsers();
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "Gagal menonaktifkan staf.";
  }
}

watch(() => auth.activeStoreId, loadUsers, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">Staff &amp; Roles</h1>
        <p class="text-sm text-muted-foreground">
          Kelola akun kasir, admin cabang, penugasan cabang, dan reset password staf.
        </p>
      </div>
      <Button @click="addOpen = true">
        <Plus class="h-4 w-4" />
        Tambah Staf
      </Button>
    </div>

    <div class="max-w-sm">
      <Input v-model="search" placeholder="Cari nama, username, atau email..." />
    </div>

    <div
      v-if="notice"
      role="status"
      class="rounded-sm border border-emerald-700/30 bg-emerald-700/10 px-4 py-3 text-sm text-emerald-800 dark:text-emerald-300"
    >
      {{ notice }}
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
            <th class="px-5 py-3">Nama</th>
            <th class="px-5 py-3">Username</th>
            <th class="px-5 py-3">Role</th>
            <th class="px-5 py-3">Cabang</th>
            <th class="px-5 py-3">Status</th>
            <th class="px-5 py-3 text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <template v-if="loading">
            <tr v-for="n in 3" :key="n">
              <td colspan="6" class="px-5 py-3.5">
                <div class="h-5 w-full animate-pulse rounded-sm bg-muted/60" />
              </td>
            </tr>
          </template>
          <tr v-else-if="filteredUsers.length === 0">
            <td colspan="6" class="p-0">
              <EmptyState
                v-if="search"
                :icon="Search"
                title="Tidak ada staf yang cocok"
                description="Coba kata kunci pencarian lain atau reset pencarian."
              >
                <Button variant="outline" size="sm" @click="search = ''"> Reset Pencarian </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="Users"
                title="Belum ada data staf"
                description="Tambahkan akun kasir atau admin cabang untuk mulai mengelola toko."
              >
                <Button size="sm" @click="addOpen = true">
                  <Plus class="size-3.5" />
                  Tambah Staf Pertama
                </Button>
              </EmptyState>
            </td>
          </tr>
          <tr v-for="user in filteredUsers" :key="user.id">
            <td class="px-5 py-3.5">
              <p class="font-medium text-foreground">{{ user.fullName }}</p>
              <p class="text-xs text-muted-foreground">{{ user.email }}</p>
            </td>
            <td class="px-5 py-3.5 font-mono text-xs text-muted-foreground">{{ user.username }}</td>
            <td class="px-5 py-3.5">
              <span
                class="rounded-full bg-muted px-2.5 py-0.5 text-xs font-medium uppercase text-foreground"
              >
                {{ user.role ?? user.memberships?.[0]?.role ?? "kasir" }}
              </span>
            </td>
            <td class="px-5 py-3.5">
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="m in user.memberships ?? []"
                  :key="m.storeId"
                  class="rounded-sm bg-muted/70 px-2 py-0.5 text-[11px] text-muted-foreground"
                >
                  {{
                    m.storeName ||
                    auth.manageableStores.find((s) => s.id === m.storeId)?.name ||
                    m.storeId.slice(0, 8)
                  }}
                </span>
                <span
                  v-if="(user.memberships ?? []).length === 0"
                  class="text-xs text-muted-foreground"
                  >—</span
                >
              </div>
            </td>
            <td class="px-5 py-3.5">
              <StatusBadge
                :status="user.status === 'active' ? 'active' : 'expired'"
                :label="user.status"
              />
            </td>
            <td class="px-5 py-3.5 text-right whitespace-nowrap">
              <div class="inline-flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  title="Atur penugasan cabang"
                  @click="openBranchModal(user)"
                >
                  <Building2 class="h-3.5 w-3.5" />
                  Cabang
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  title="Reset password"
                  @click="openResetPassword(user)"
                >
                  <KeyRound class="h-3.5 w-3.5" />
                  Reset
                </Button>
                <Button
                  v-if="user.id !== auth.user?.id && user.status === 'active'"
                  variant="ghost"
                  size="sm"
                  class="text-destructive hover:text-destructive"
                  @click="deactivateUser(user)"
                >
                  <UserX class="h-3.5 w-3.5" />
                  Nonaktifkan
                </Button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Add Staff Dialog -->
    <Dialog
      v-model:open="addOpen"
      title="Tambah Staf Baru"
      description="Akun staf akan otomatis ditugaskan ke cabang aktif saat ini."
    >
      <form class="space-y-4" @submit.prevent="createStaff">
        <div
          v-if="formError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ formError }}
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">Nama Lengkap *</label>
          <Input v-model="form.fullName" required placeholder="Siti Rahma" />
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Username *</label>
            <Input v-model="form.username" required placeholder="sitirahma" />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Email *</label>
            <Input v-model="form.email" type="email" required placeholder="siti@toko.id" />
          </div>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Password *</label>
            <Input v-model="form.password" type="password" required placeholder="Min. 8 karakter" />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium">Role *</label>
            <Select v-model="form.role" variant="muted" class="w-full" select-class="h-11 md:h-10">
              <option value="kasir">Kasir</option>
              <option v-if="auth.activeRole === 'owner'" value="admin">Admin Cabang</option>
              <option v-if="auth.activeRole === 'owner'" value="owner">Owner / Partner</option>
            </Select>
          </div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="addOpen = false">Batal</Button>
          <Button type="submit" :disabled="submitting">
            {{ submitting ? "Menyimpan..." : "Simpan Staf" }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Reset Password Dialog -->
    <Dialog
      v-model:open="resetOpen"
      :title="resetTarget ? `Reset Password: ${resetTarget.fullName}` : 'Reset Password'"
      description="Tetapkan password baru untuk akun staf ini."
    >
      <form class="space-y-4" @submit.prevent="submitResetPassword">
        <div
          v-if="resetError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ resetError }}
        </div>
        <div class="space-y-1.5">
          <label for="new-staff-password" class="text-xs font-medium">Password Baru *</label>
          <Input
            id="new-staff-password"
            v-model="newPassword"
            type="password"
            required
            placeholder="Minimal 8 karakter"
            autocomplete="new-password"
          />
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="resetOpen = false">Batal</Button>
          <Button type="submit" :disabled="resetSubmitting">
            {{ resetSubmitting ? "Menyimpan..." : "Reset Password" }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Branch Membership Dialog -->
    <Dialog
      v-model:open="branchOpen"
      :title="branchTarget ? `Penugasan Cabang: ${branchTarget.fullName}` : 'Penugasan Cabang'"
      description="Tentukan cabang tempat staf ini diizinkan login dan bertugas."
    >
      <div v-if="branchTarget" class="space-y-4">
        <div
          v-if="branchError"
          role="alert"
          class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
        >
          {{ branchError }}
        </div>

        <div class="space-y-1.5">
          <label for="branch-role" class="text-xs font-medium">Role untuk Penugasan Baru</label>
          <Select id="branch-role" v-model="branchRole" variant="muted" class="w-full">
            <option value="kasir">Kasir</option>
            <option v-if="auth.activeRole === 'owner'" value="admin">Admin Cabang</option>
            <option v-if="auth.activeRole === 'owner'" value="owner">Owner / Partner</option>
          </Select>
        </div>

        <ul class="space-y-2">
          <li
            v-for="store in auth.manageableStores"
            :key="store.id"
            class="flex items-center justify-between gap-3 rounded-sm border border-border bg-muted/20 px-3.5 py-2.5"
          >
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-foreground">{{ store.name }}</p>
              <p class="text-[11px] text-muted-foreground uppercase">{{ store.timezone }}</p>
            </div>
            <Button
              :variant="hasMembership(branchTarget, store.id) ? 'outline' : 'default'"
              size="sm"
              :disabled="branchBusy === store.id"
              @click="toggleBranchMembership(store.id)"
            >
              {{
                branchBusy === store.id
                  ? "Memproses..."
                  : hasMembership(branchTarget, store.id)
                    ? "Lepas"
                    : "Tugaskan"
              }}
            </Button>
          </li>
        </ul>
      </div>
    </Dialog>
  </div>
</template>
