<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Building2, KeyRound, Plus, Search, Users, UserX } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import { Card } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import { useAuthStore } from "@/stores/auth";
import { useSwrCacheStore } from "@/stores/swrCache";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
import type { Envelope, Role, UserDTO } from "@/lib/types";

const { t } = useI18n();
const auth = useAuthStore();
const cache = useSwrCacheStore();
const toast = useToastStore();
const users = ref<UserDTO[]>([]);
const search = ref("");
const loading = ref(false);
const error = ref("");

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

// Deactivate confirm modal
const deactivateTarget = ref<UserDTO | null>(null);
const deactivating = ref(false);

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
  const cacheKey = `staff:${auth.activeStoreId ?? "none"}`;
  cache.apply<UserDTO[]>(cacheKey, loading, (snap) => {
    users.value = snap;
  });
  error.value = "";
  try {
    const res = await auth.api<Envelope<UserDTO>>("/users?perPage=100");
    users.value = res.data ?? [];
    cache.set(cacheKey, users.value);
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.staff.loadError");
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
        email: form.email.trim() || undefined,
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
    toast.success(t("owner.staff.add.success"));
    await loadUsers();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : t("owner.staff.add.error");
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
    resetError.value = t("owner.staff.reset.minLengthError");
    return;
  }
  resetSubmitting.value = true;
  resetError.value = "";
  try {
    await auth.api(`/users/${resetTarget.value.id}/reset-password`, {
      method: "POST",
      body: { newPassword: newPassword.value },
    });
    toast.success(t("owner.staff.reset.success", { name: resetTarget.value.fullName }));
    resetOpen.value = false;
  } catch (err) {
    resetError.value = err instanceof ApiError ? err.message : t("owner.staff.reset.error");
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
    toast.success(
      assigned ? t("owner.staff.branch.detachedSuccess") : t("owner.staff.branch.assignedSuccess"),
    );
  } catch (err) {
    branchError.value = err instanceof ApiError ? err.message : t("owner.staff.branch.error");
  } finally {
    branchBusy.value = null;
  }
}

async function confirmDeactivateUser() {
  const user = deactivateTarget.value;
  if (!user) return;
  deactivating.value = true;
  try {
    await auth.api(`/users/${user.id}`, { method: "DELETE" });
    toast.success(t("owner.staff.actions.deactivateSuccess", { name: user.fullName }));
    deactivateTarget.value = null;
    await loadUsers();
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : t("owner.staff.actions.deactivateError");
  } finally {
    deactivating.value = false;
  }
}

watch(() => auth.activeStoreId, loadUsers, { immediate: true });
</script>

<template>
  <div class="space-y-6">
    <PageHeader :title="t('owner.staff.title')" :subtitle="t('owner.staff.subtitle')">
      <template #actions>
        <Button @click="addOpen = true">
          <Plus class="h-4 w-4" />
          {{ t("owner.staff.addStaff") }}
        </Button>
      </template>
    </PageHeader>

    <div class="max-w-sm">
      <Input v-model="search" :placeholder="t('owner.staff.searchPlaceholder')" />
    </div>

    <Alert v-if="error" variant="destructive">
      {{ error }}
    </Alert>

    <Card class="overflow-x-auto">
      <Table class="min-w-190">
        <TableHeader>
          <TableRow>
            <TableHead>{{ t("owner.staff.table.name") }}</TableHead>
            <TableHead>{{ t("owner.staff.table.username") }}</TableHead>
            <TableHead>{{ t("owner.staff.table.role") }}</TableHead>
            <TableHead>{{ t("owner.staff.table.branch") }}</TableHead>
            <TableHead>{{ t("owner.staff.table.status") }}</TableHead>
            <TableHead class="text-right">{{ t("owner.staff.table.actions") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="loading">
            <TableRow v-for="n in 3" :key="n">
              <TableCell colspan="6">
                <Skeleton class="h-5 w-full" />
              </TableCell>
            </TableRow>
          </template>
          <TableRow v-else-if="filteredUsers.length === 0">
            <TableCell colspan="6" class="p-0">
              <EmptyState
                v-if="search"
                :icon="Search"
                :title="t('owner.staff.emptyFilteredTitle')"
                :description="t('owner.staff.emptyFilteredDescription')"
              >
                <Button variant="outline" size="sm" @click="search = ''">
                  {{ t("owner.staff.resetSearch") }}
                </Button>
              </EmptyState>
              <EmptyState
                v-else
                :icon="Users"
                :title="t('owner.staff.emptyTitle')"
                :description="t('owner.staff.emptyDescription')"
              >
                <Button size="sm" @click="addOpen = true">
                  <Plus class="size-3.5" />
                  {{ t("owner.staff.addFirstStaff") }}
                </Button>
              </EmptyState>
            </TableCell>
          </TableRow>
          <TableRow v-for="user in filteredUsers" :key="user.id">
            <TableCell>
              <p class="font-medium text-foreground">{{ user.fullName }}</p>
              <p class="text-xs text-muted-foreground">{{ user.email }}</p>
            </TableCell>
            <TableCell class="font-mono text-xs text-muted-foreground">{{
              user.username
            }}</TableCell>
            <TableCell>
              <Badge variant="muted" class="uppercase text-foreground">
                {{ user.role ?? user.memberships?.[0]?.role ?? "kasir" }}
              </Badge>
            </TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge v-for="m in user.memberships ?? []" :key="m.storeId" variant="muted">
                  {{
                    m.storeName ||
                    auth.manageableStores.find((s) => s.id === m.storeId)?.name ||
                    m.storeId.slice(0, 8)
                  }}
                </Badge>
                <span
                  v-if="(user.memberships ?? []).length === 0"
                  class="text-xs text-muted-foreground"
                  >—</span
                >
              </div>
            </TableCell>
            <TableCell>
              <StatusBadge
                :status="user.status === 'active' ? 'active' : 'expired'"
                :label="user.status"
              />
            </TableCell>
            <TableCell class="text-right whitespace-nowrap">
              <div class="inline-flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  :title="t('owner.staff.actions.branchTitle')"
                  @click="openBranchModal(user)"
                >
                  <Building2 class="h-3.5 w-3.5" />
                  {{ t("owner.staff.actions.branch") }}
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  :title="t('owner.staff.actions.resetTitle')"
                  @click="openResetPassword(user)"
                >
                  <KeyRound class="h-3.5 w-3.5" />
                  {{ t("owner.staff.actions.reset") }}
                </Button>
                <Button
                  v-if="user.id !== auth.user?.id && user.status === 'active'"
                  variant="ghost"
                  size="sm"
                  class="text-destructive hover:text-destructive"
                  @click="deactivateTarget = user"
                >
                  <UserX class="h-3.5 w-3.5" />
                  {{ t("owner.staff.actions.deactivate") }}
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>

    <!-- Add Staff Dialog -->
    <Dialog
      v-model:open="addOpen"
      :title="t('owner.staff.add.title')"
      :description="t('owner.staff.add.description')"
    >
      <form class="space-y-4" @submit.prevent="createStaff">
        <Alert v-if="formError" variant="destructive">
          {{ formError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('owner.staff.add.fullNameLabel')">
          <Input
            :id="id"
            v-model="form.fullName"
            required
            :placeholder="t('owner.staff.add.fullNamePlaceholder')"
          />
        </Field>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <Field v-slot="{ id }" :label="t('owner.staff.add.usernameLabel')">
            <Input
              :id="id"
              v-model="form.username"
              required
              :placeholder="t('owner.staff.add.usernamePlaceholder')"
            />
          </Field>
          <Field v-slot="{ id }" :label="t('owner.staff.add.emailLabel')">
            <Input
              :id="id"
              v-model="form.email"
              type="email"
              :placeholder="t('owner.staff.add.emailPlaceholder')"
            />
          </Field>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <Field v-slot="{ id }" :label="t('owner.staff.add.passwordLabel')">
            <Input
              :id="id"
              v-model="form.password"
              type="password"
              required
              :placeholder="t('owner.staff.add.passwordPlaceholder')"
            />
          </Field>
          <Field v-slot="{ id }" :label="t('owner.staff.add.roleLabel')">
            <Select
              :id="id"
              v-model="form.role"
              variant="muted"
              class="w-full"
              select-class="h-11 md:h-10"
            >
              <option value="kasir">{{ t("owner.staff.roles.kasir") }}</option>
              <option v-if="auth.activeRole === 'owner'" value="admin">
                {{ t("owner.staff.roles.admin") }}
              </option>
              <option v-if="auth.activeRole === 'owner'" value="owner">
                {{ t("owner.staff.roles.owner") }}
              </option>
            </Select>
          </Field>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="addOpen = false">
            {{ t("owner.staff.add.cancel") }}
          </Button>
          <Button type="submit" :disabled="submitting">
            {{ submitting ? t("owner.staff.add.saving") : t("owner.staff.add.submit") }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Reset Password Dialog -->
    <Dialog
      v-model:open="resetOpen"
      :title="
        resetTarget
          ? t('owner.staff.reset.titleWithUser', { name: resetTarget.fullName })
          : t('owner.staff.reset.titleFallback')
      "
      :description="t('owner.staff.reset.description')"
    >
      <form class="space-y-4" @submit.prevent="submitResetPassword">
        <Alert v-if="resetError" variant="destructive">
          {{ resetError }}
        </Alert>
        <Field v-slot="{ id }" :label="t('owner.staff.reset.newPasswordLabel')">
          <Input
            :id="id"
            v-model="newPassword"
            type="password"
            required
            :placeholder="t('owner.staff.reset.newPasswordPlaceholder')"
            autocomplete="new-password"
          />
        </Field>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="resetOpen = false">
            {{ t("owner.staff.reset.cancel") }}
          </Button>
          <Button type="submit" :disabled="resetSubmitting">
            {{ resetSubmitting ? t("owner.staff.reset.saving") : t("owner.staff.reset.submit") }}
          </Button>
        </div>
      </form>
    </Dialog>

    <!-- Branch Membership Dialog -->
    <Dialog
      v-model:open="branchOpen"
      :title="
        branchTarget
          ? t('owner.staff.branch.titleWithUser', { name: branchTarget.fullName })
          : t('owner.staff.branch.titleFallback')
      "
      :description="t('owner.staff.branch.description')"
    >
      <div v-if="branchTarget" class="space-y-4">
        <Alert v-if="branchError" variant="destructive">
          {{ branchError }}
        </Alert>

        <Field v-slot="{ id }" :label="t('owner.staff.branch.roleLabel')">
          <Select :id="id" v-model="branchRole" variant="muted" class="w-full">
            <option value="kasir">{{ t("owner.staff.roles.kasir") }}</option>
            <option v-if="auth.activeRole === 'owner'" value="admin">
              {{ t("owner.staff.roles.admin") }}
            </option>
            <option v-if="auth.activeRole === 'owner'" value="owner">
              {{ t("owner.staff.roles.owner") }}
            </option>
          </Select>
        </Field>

        <ul class="space-y-2">
          <li
            v-for="store in auth.manageableStores"
            :key="store.id"
            class="flex items-center justify-between gap-3 rounded-sm border border-border bg-muted/20 px-3.5 py-2.5"
          >
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-foreground">{{ store.name }}</p>
              <p class="text-xs text-muted-foreground uppercase">{{ store.timezone }}</p>
            </div>
            <Button
              :variant="hasMembership(branchTarget, store.id) ? 'outline' : 'default'"
              size="sm"
              :disabled="branchBusy === store.id"
              @click="toggleBranchMembership(store.id)"
            >
              {{
                branchBusy === store.id
                  ? t("owner.staff.branch.processing")
                  : hasMembership(branchTarget, store.id)
                    ? t("owner.staff.branch.detach")
                    : t("owner.staff.branch.assign")
              }}
            </Button>
          </li>
        </ul>
      </div>
    </Dialog>

    <!-- Deactivate Confirm Modal -->
    <Dialog
      :open="Boolean(deactivateTarget)"
      :title="t('owner.staff.actions.deactivateConfirmTitle')"
      :description="
        t('owner.staff.actions.deactivateConfirmDescription', {
          name: deactivateTarget?.fullName ?? '',
        })
      "
      @update:open="if (!$event) deactivateTarget = null;"
    >
      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="deactivateTarget = null">
          {{ t("owner.staff.add.cancel") }}
        </Button>
        <Button
          type="button"
          variant="destructive"
          :disabled="deactivating"
          @click="confirmDeactivateUser"
        >
          {{ t("owner.staff.actions.deactivate") }}
        </Button>
      </div>
    </Dialog>
  </div>
</template>
