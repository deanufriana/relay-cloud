<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import { Check, Copy, KeyRound, Plus } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import { Card } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import Select from "@/components/ui/Select.vue";
import Dialog from "@/components/ui/Dialog.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useOpsAuthStore } from "@/stores/opsAuth";
import { useToastStore } from "@/stores/toast";
import { formatDateTime } from "@/lib/utils";
import type { Envelope, LicenseKeyDTO } from "@/lib/types";

const { t } = useI18n();
const opsAuth = useOpsAuthStore();
const toast = useToastStore();
const keys = ref<LicenseKeyDTO[]>([]);
const loading = ref(false);
const createOpen = ref(false);
const creating = ref(false);
const generatedKey = ref<string | null>(null);
const copied = ref(false);

const form = reactive({
  mode: "offline" as "offline" | "online",
  plan: "perpetual",
  deviceSeats: 1,
  months: 12,
});

async function loadKeys() {
  loading.value = true;
  try {
    const res = await opsAuth.api<Envelope<LicenseKeyDTO>>("/admin/license-keys");
    keys.value = res.data ?? [];
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  generatedKey.value = null;
  copied.value = false;
  createOpen.value = true;
}

async function createKey() {
  creating.value = true;
  try {
    const res = await opsAuth.api<{ key?: string }>("/license/keys", {
      method: "POST",
      body: {
        mode: form.mode,
        plan: form.mode === "offline" ? "perpetual" : form.plan,
        deviceSeats: Number(form.deviceSeats),
        months: form.mode === "offline" ? 0 : Number(form.months),
      },
    });
    generatedKey.value = res.key ?? null;
    copied.value = false;
    toast.success(t("ops.licenses.createSuccess"));
    await loadKeys();
  } finally {
    creating.value = false;
  }
}

async function copyKey() {
  if (!generatedKey.value) return;
  try {
    await navigator.clipboard.writeText(generatedKey.value);
    copied.value = true;
    toast.success(t("ops.licenses.copySuccess"));
  } catch {
    copied.value = false;
  }
}

onMounted(loadKeys);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("ops.licenses.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("ops.licenses.subtitle") }}
        </p>
      </div>
      <Button @click="openCreate">
        <Plus class="h-4 w-4" />
        {{ t("ops.licenses.createButton") }}
      </Button>
    </div>

    <Card class="overflow-x-auto">
      <Table class="min-w-160">
        <TableHeader>
          <TableRow>
            <TableHead>{{ t("ops.licenses.colKey") }}</TableHead>
            <TableHead>{{ t("ops.licenses.colMode") }}</TableHead>
            <TableHead>{{ t("ops.licenses.colPlan") }}</TableHead>
            <TableHead class="text-center">{{ t("ops.licenses.colSeats") }}</TableHead>
            <TableHead>{{ t("ops.licenses.colCreated") }}</TableHead>
            <TableHead>{{ t("ops.licenses.colStatus") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell colspan="6" class="py-8 text-center text-muted-foreground">
              {{ t("ops.licenses.loading") }}
            </TableCell>
          </TableRow>
          <TableRow v-else-if="keys.length === 0">
            <TableCell colspan="6" class="p-0">
              <EmptyState
                compact
                :icon="KeyRound"
                :title="t('ops.licenses.emptyTitle')"
                :description="t('ops.licenses.emptyDesc')"
              >
                <Button size="sm" @click="openCreate">
                  <Plus class="size-3.5" />
                  {{ t("ops.licenses.createButton") }}
                </Button>
              </EmptyState>
            </TableCell>
          </TableRow>
          <TableRow v-for="k in keys" :key="k.id">
            <TableCell class="font-mono text-xs font-medium text-foreground">
              {{ k.keyPrefix || k.key || k.id }}
            </TableCell>
            <TableCell class="uppercase font-mono text-xs">{{ k.mode }}</TableCell>
            <TableCell class="text-muted-foreground">{{ k.plan }}</TableCell>
            <TableCell class="text-center font-mono text-xs tabular-nums">
              {{ k.deviceSeats }}
            </TableCell>
            <TableCell class="font-mono text-xs text-muted-foreground">
              {{ formatDateTime(k.createdAt) }}
            </TableCell>
            <TableCell>
              <StatusBadge
                :status="k.redeemedAt ? 'synced' : k.mode === 'offline' ? 'perpetual' : 'pending'"
                :label="
                  k.redeemedAt
                    ? t('ops.licenses.statusRedeemed')
                    : t('ops.licenses.statusAvailable')
                "
              />
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>

    <Dialog
      v-model:open="createOpen"
      :title="
        generatedKey ? t('ops.licenses.dialogCreatedTitle') : t('ops.licenses.dialogCreateTitle')
      "
      :description="generatedKey ? t('ops.licenses.dialogCreatedDesc') : undefined"
    >
      <div v-if="generatedKey" class="space-y-4">
        <div
          class="flex items-center justify-between gap-2 rounded-sm border border-border bg-muted/40 px-3 py-2.5"
        >
          <code class="text-xs font-mono font-semibold text-foreground break-all">{{
            generatedKey
          }}</code>
          <Button variant="outline" size="sm" @click="copyKey">
            <Check v-if="copied" class="h-3.5 w-3.5 text-emerald-700" />
            <Copy v-else class="h-3.5 w-3.5" />
            {{ copied ? t("ops.licenses.copied") : t("ops.licenses.copy") }}
          </Button>
        </div>
        <div class="flex justify-end">
          <Button @click="createOpen = false">{{ t("ops.licenses.done") }}</Button>
        </div>
      </div>

      <form v-else class="space-y-4" @submit.prevent="createKey">
        <Field v-slot="{ id }" :label="t('ops.licenses.fieldMode')">
          <Select :id="id" v-model="form.mode" variant="muted" class="w-full">
            <option value="offline">{{ t("ops.licenses.optionOffline") }}</option>
            <option value="online">{{ t("ops.licenses.optionOnline") }}</option>
          </Select>
        </Field>
        <div class="grid grid-cols-2 gap-3">
          <Field v-slot="{ id }" :label="t('ops.licenses.fieldDeviceSeats')">
            <Input
              :id="id"
              v-model="form.deviceSeats"
              type="number"
              min="1"
              max="100"
              class="font-mono"
            />
          </Field>
          <Field
            v-if="form.mode === 'online'"
            v-slot="{ id }"
            :label="t('ops.licenses.fieldDurationMonths')"
          >
            <Input
              :id="id"
              v-model="form.months"
              type="number"
              min="1"
              max="60"
              class="font-mono"
            />
          </Field>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <Button variant="outline" @click="createOpen = false">
            {{ t("ops.licenses.cancel") }}
          </Button>
          <Button type="submit" :disabled="creating">
            {{ creating ? t("ops.licenses.creating") : t("ops.licenses.generateSubmit") }}
          </Button>
        </div>
      </form>
    </Dialog>
  </div>
</template>
