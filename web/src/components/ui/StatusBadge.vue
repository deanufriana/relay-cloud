<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { cn } from "@/lib/utils";

const { t } = useI18n();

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
        defaultLabel:
          props.status.toLowerCase() === "local"
            ? t("common.status.local")
            : t("common.status.perpetual"),
      };
    case "active":
    case "synced":
    case "completed":
      return {
        classes: "bg-emerald-700 text-white",
        defaultLabel:
          props.status.toLowerCase() === "synced"
            ? t("common.status.synced")
            : props.status.toLowerCase() === "completed"
              ? t("common.status.completed")
              : t("common.status.active"),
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
            ? t("common.status.floor")
            : props.status.toLowerCase() === "grace"
              ? t("common.status.grace")
              : props.status.toLowerCase() === "scheduled"
                ? t("common.status.scheduled")
                : props.status.toLowerCase() === "refunded"
                  ? t("common.status.refunded")
                  : props.status.toLowerCase() === "partially_refunded"
                    ? t("common.status.partiallyRefunded")
                    : props.status.toLowerCase() === "low_stock"
                      ? t("common.status.lowStock")
                      : t("common.status.pending"),
      };
    case "offline":
    case "expired":
    case "revoked":
    case "voided":
      return {
        classes: "bg-destructive text-white",
        defaultLabel:
          props.status.toLowerCase() === "revoked"
            ? t("common.status.revoked")
            : props.status.toLowerCase() === "expired"
              ? t("common.status.expired")
              : props.status.toLowerCase() === "voided"
                ? t("common.status.voided")
                : t("common.status.offline"),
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
