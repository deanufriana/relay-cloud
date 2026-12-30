<script setup lang="ts">
import { ref, useSlots } from "vue";
import { Eye, EyeOff } from "@lucide/vue";
import { useI18n } from "vue-i18n";
import { cn } from "@/lib/utils";

const { t } = useI18n();

defineOptions({
  inheritAttrs: false,
});

const model = defineModel<string>({ default: "" });

const {
  placeholder = "",
  disabled,
  required,
  autocomplete,
  id,
  name,
  class: className,
} = defineProps<{
  placeholder?: string;
  disabled?: boolean;
  required?: boolean;
  autocomplete?: string;
  id?: string;
  name?: string;
  class?: string;
}>();

const slots = useSlots();
const visible = ref(false);
</script>

<template>
  <div class="relative">
    <span
      v-if="slots.prefix"
      class="pointer-events-none absolute inset-y-0 left-3 z-10 flex items-center text-muted-foreground"
      aria-hidden="true"
    >
      <slot name="prefix" />
    </span>
    <input
      v-bind="$attrs"
      :id="id"
      v-model="model"
      :name="name"
      :type="visible ? 'text' : 'password'"
      :placeholder="placeholder"
      :disabled="disabled"
      :required="required"
      :autocomplete="autocomplete"
      :class="
        cn(
          'flex h-11 md:h-10 w-full rounded-sm border-none bg-muted/40 px-3 pr-10 text-sm text-foreground placeholder:text-muted-foreground/70 transition-colors focus-visible:bg-muted/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50',
          slots.prefix && 'pl-9',
          className,
        )
      "
    />
    <button
      type="button"
      :aria-label="visible ? t('common.password.hide') : t('common.password.show')"
      class="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
      @click="visible = !visible"
    >
      <EyeOff v-if="visible" class="h-4 w-4" />
      <Eye v-else class="h-4 w-4" />
    </button>
  </div>
</template>
