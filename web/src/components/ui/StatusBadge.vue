<script setup lang="ts">
import { computed } from "vue";
import { cn } from "@/lib/utils";

export type SemanticStatus =
  | "perpetual"
  | "local"
  | "active"
  | "synced"
  | "pending"
  | "grace"
  | "floor"
  | "offline"
  | "expired"
  | "revoked"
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
      return {
        classes: "bg-emerald-700 text-white",
        defaultLabel: props.status.toLowerCase() === "synced" ? "Tersinkron" : "Active",
      };
    case "pending":
    case "grace":
    case "floor":
    case "scheduled":
      return {
        classes: "bg-amber-500 text-amber-950",
        defaultLabel:
          props.status.toLowerCase() === "floor"
            ? "Offline Floor"
            : props.status.toLowerCase() === "grace"
              ? "Grace Period"
              : props.status.toLowerCase() === "scheduled"
                ? "Scheduled"
                : "Pending",
      };
    case "offline":
    case "expired":
    case "revoked":
      return {
        classes: "bg-destructive text-white",
        defaultLabel:
          props.status.toLowerCase() === "revoked"
            ? "Revoked"
            : props.status.toLowerCase() === "expired"
              ? "Expired"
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
