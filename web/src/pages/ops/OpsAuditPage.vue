<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Code2, History, ShieldAlert } from "@lucide/vue";
import EmptyState from "@/components/ui/EmptyState.vue";
import Select from "@/components/ui/Select.vue";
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
    <div
      class="rounded-sm bg-amber-500 px-4 py-2.5 text-amber-950 flex items-center gap-2 text-xs font-medium"
    >
      <ShieldAlert class="h-4 w-4 shrink-0" />
      <span>
        {{ t("ops.audit.banner") }}
      </span>
    </div>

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

    <div class="overflow-x-auto rounded-lg border border-border bg-card shadow-2xs">
      <table class="w-full min-w-170 text-left text-sm">
        <thead
          class="border-b border-border bg-muted/40 text-xs uppercase tracking-wider text-muted-foreground"
        >
          <tr>
            <th class="px-5 py-3">{{ t("ops.audit.colTime") }}</th>
            <th class="px-5 py-3">{{ t("ops.audit.colOperator") }}</th>
            <th class="px-5 py-3">{{ t("ops.audit.colAction") }}</th>
            <th class="px-5 py-3">{{ t("ops.audit.colChanges") }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <template v-if="loading">
            <tr v-for="n in 3" :key="n">
              <td colspan="4" class="px-5 py-3.5">
                <div class="h-5 w-full animate-pulse rounded-sm bg-muted/60" />
              </td>
            </tr>
          </template>
          <tr v-else-if="entries.length === 0">
            <td colspan="4" class="p-0">
              <EmptyState
                compact
                :icon="History"
                :title="t('ops.audit.emptyTitle')"
                :description="t('ops.audit.emptyDesc')"
              />
            </td>
          </tr>
          <tr v-for="e in entries" :key="e.id" class="align-top">
            <td class="px-5 py-3.5 font-mono text-xs text-muted-foreground whitespace-nowrap">
              {{ formatDateTime(e.createdAt) }}
            </td>
            <td class="px-5 py-3.5 text-xs font-mono text-foreground">
              {{ e.actorEmail || e.actorName || e.actorId || "—" }}
            </td>
            <td class="px-5 py-3.5 font-mono text-xs font-medium text-foreground">
              {{ e.action }}
            </td>
            <td class="px-5 py-3.5 space-y-2">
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
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-sm border border-border px-2 py-0.5 font-mono text-xs text-muted-foreground hover:bg-muted hover:text-foreground"
                  @click="rawOpen[e.id] = !rawOpen[e.id]"
                >
                  <Code2 class="h-3 w-3" />
                  {{ rawOpen[e.id] ? t("ops.audit.hideJson") : t("ops.audit.showJson") }}
                </button>
              </div>
              <pre
                v-if="rawOpen[e.id]"
                class="max-w-md overflow-x-auto rounded-sm bg-muted/40 p-2 font-mono text-xs text-muted-foreground"
                >{{
                  JSON.stringify({ before: e.before ?? null, after: e.after ?? null }, null, 2)
                }}</pre>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
