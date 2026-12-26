<script setup lang="ts">
import { computed } from "vue";
import { cn } from "@/lib/utils";

export type SemanticStatus =
  | "perpetual"
  | "local"
  | "active"
  | "synced"
  | "completed"
  | "pending"
  | "grace"
  | "floor"
  | "offline"
  | "expired"
  | "revoked"
  | "voided"
  | "refunded"
  | "partially_refunded"
  | "low_stock"
  | "scheduled";

const props = defineProps<{
  status: SemanticStatus | string;
  label?: string;
  class?: string;
}>();

const meta = computed(() => {
  switch (props.status.toLowerCase()) {
    case "perpetual":
    case "local":
      return {
        classes: "bg-foreground text-background",
        defaultLabel: props.status.toLowerCase() === "local" ? "Lokal" : "Perpetual",
      };
    case "active":
    case "synced":
    case "completed":
      return {
        classes: "bg-emerald-700 text-white",
        defaultLabel:
          props.status.toLowerCase() === "synced"
            ? "Tersinkron"
            : props.status.toLowerCase() === "completed"
              ? "Selesai"
              : "Active",
      };
    case "pending":
    case "grace":
    case "floor":
    case "scheduled":
    case "refunded":
    case "partially_refunded":
    case "low_stock":
      return {
        classes: "bg-amber-500 text-amber-950",
        defaultLabel:
          props.status.toLowerCase() === "floor"
            ? "Offline Floor"
            : props.status.toLowerCase() === "grace"
              ? "Grace Period"
              : props.status.toLowerCase() === "scheduled"
                ? "Scheduled"
                : props.status.toLowerCase() === "refunded"
                  ? "Refund"
                  : props.status.toLowerCase() === "partially_refunded"
                    ? "Refund Sebagian"
                    : props.status.toLowerCase() === "low_stock"
                      ? "Stok Menipis"
                      : "Pending",
      };
    case "offline":
    case "expired":
    case "revoked":
    case "voided":
      return {
        classes: "bg-destructive text-white",
        defaultLabel:
          props.status.toLowerCase() === "revoked"
            ? "Revoked"
            : props.status.toLowerCase() === "expired"
              ? "Expired"
              : props.status.toLowerCase() === "voided"
                ? "Void"
                : "Offline",
      };
    default:
      return {
        classes: "bg-muted text-muted-foreground",
        defaultLabel: props.status,
      };
  }
});
</script>

<template>
  <span
    :class="
      cn(
        'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
        meta.classes,
        props.class,
      )
    "
  >
    {{ label ?? meta.defaultLabel }}
  </span>
</template>
