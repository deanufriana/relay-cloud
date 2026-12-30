<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Code2, History } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";
import { Card } from "@/components/ui/card";
import EmptyState from "@/components/ui/EmptyState.vue";
import Select from "@/components/ui/Select.vue";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useOpsAuthStore } from "@/stores/opsAuth";
import { formatDateTime } from "@/lib/utils";
import type { AuditEntry, Envelope, TenantSummary } from "@/lib/types";

const { t } = useI18n();
const opsAuth = useOpsAuthStore();
const tenants = ref<TenantSummary[]>([]);
const selectedStoreId = ref("");
const entries = ref<AuditEntry[]>([]);
const loading = ref(false);
const rawOpen = ref<Record<string, boolean>>({});

interface DiffPill {
  key: string;
  before: string;
  after: string;
}

function formatVal(val: unknown): string {
  if (val === null || val === undefined) return "—";
  if (typeof val === "object") return JSON.stringify(val);
  return String(val);
}

function diffPills(entry: AuditEntry): DiffPill[] {
  const before =
    entry.before && typeof entry.before === "object"
      ? (entry.before as Record<string, unknown>)
      : {};
  const after =
    entry.after && typeof entry.after === "object" ? (entry.after as Record<string, unknown>) : {};
  const keys = Array.from(new Set([...Object.keys(before), ...Object.keys(after)]));
  return keys
    .filter((key) => JSON.stringify(before[key]) !== JSON.stringify(after[key]))
    .map((key) => ({
      key,
      before: formatVal(before[key]),
      after: formatVal(after[key]),
    }));
}

async function loadAudit() {
  if (!selectedStoreId.value) {
    entries.value = [];
    return;
  }
  loading.value = true;
  try {
    const res = await opsAuth.api<Envelope<AuditEntry>>(
      `/admin/stores/${selectedStoreId.value}/audit`,
    );
    entries.value = res.data ?? [];
  } finally {
    loading.value = false;
  }
}

watch(selectedStoreId, loadAudit);

onMounted(async () => {
  const res = await opsAuth.api<Envelope<TenantSummary>>("/admin/stores");
  tenants.value = res.data ?? [];
  if (tenants.value.length > 0) {
    selectedStoreId.value = tenants.value[0].id;
  }
});
</script>

<template>
  <div class="space-y-6">
    <!-- Persistent Read-Only Tenant Privacy Banner -->
    <Alert variant="warning">
      {{ t("ops.audit.banner") }}
    </Alert>

    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ t("ops.audit.title") }}
        </h1>
        <p class="text-sm text-muted-foreground">
          {{ t("ops.audit.subtitle") }}
        </p>
      </div>
      <Select
        v-model="selectedStoreId"
        :aria-label="t('ops.audit.selectTenantAriaLabel')"
        class="max-w-xs"
      >
        <option v-for="t in tenants" :key="t.id" :value="t.id">{{ t.name }}</option>
      </Select>
    </div>

    <Card class="overflow-x-auto">
      <Table class="min-w-170">
        <TableHeader>
          <TableRow>
            <TableHead>{{ t("ops.audit.colTime") }}</TableHead>
            <TableHead>{{ t("ops.audit.colOperator") }}</TableHead>
            <TableHead>{{ t("ops.audit.colAction") }}</TableHead>
            <TableHead>{{ t("ops.audit.colChanges") }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="loading">
            <TableRow v-for="n in 3" :key="n">
              <TableCell colspan="4">
                <Skeleton class="h-5 w-full" />
              </TableCell>
            </TableRow>
          </template>
          <TableRow v-else-if="entries.length === 0">
            <TableCell colspan="4" class="p-0">
              <EmptyState
                compact
                :icon="History"
                :title="t('ops.audit.emptyTitle')"
                :description="t('ops.audit.emptyDesc')"
              />
            </TableCell>
          </TableRow>
          <TableRow v-for="e in entries" :key="e.id" class="align-top">
            <TableCell class="font-mono text-xs text-muted-foreground whitespace-nowrap">
              {{ formatDateTime(e.createdAt) }}
            </TableCell>
            <TableCell class="text-xs font-mono text-foreground">
              {{ e.actorEmail || e.actorName || e.actorId || "—" }}
            </TableCell>
            <TableCell class="font-mono text-xs font-medium text-foreground">
              {{ e.action }}
            </TableCell>
            <TableCell class="space-y-2">
              <div class="flex flex-wrap items-center gap-1.5">
                <span
                  v-for="pill in diffPills(e)"
                  :key="pill.key"
                  class="inline-flex items-center gap-1 rounded-sm bg-muted px-2 py-0.5 font-mono text-xs text-foreground"
                >
                  <span class="text-muted-foreground">{{ pill.key }}:</span>
                  <span class="line-through opacity-60">{{ pill.before }}</span>
                  <span>→</span>
                  <span class="font-semibold">{{ pill.after }}</span>
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  class="font-mono"
                  @click="rawOpen[e.id] = !rawOpen[e.id]"
                >
                  <Code2 class="h-3 w-3" />
                  {{ rawOpen[e.id] ? t("ops.audit.hideJson") : t("ops.audit.showJson") }}
                </Button>
              </div>
              <pre
                v-if="rawOpen[e.id]"
                class="max-w-md overflow-x-auto rounded-sm bg-muted/40 p-2 font-mono text-xs text-muted-foreground"
                >{{
                  JSON.stringify({ before: e.before ?? null, after: e.after ?? null }, null, 2)
                }}</pre>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>
  </div>
</template>
