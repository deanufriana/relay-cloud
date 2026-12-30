<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useHead } from "@unhead/vue";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Accordion, { type FaqItem } from "@/components/ui/Accordion.vue";
import Button from "@/components/ui/Button.vue";
import { brand } from "@/config/brand";

const { t } = useI18n();

const faqItems = computed<FaqItem[]>(() => [
  {
    id: "printer",
    question: t("marketing.help.items.printer.question"),
    answer: t("marketing.help.items.printer.answer"),
  },
  {
    id: "barcode",
    question: t("marketing.help.items.barcode.question"),
    answer: t("marketing.help.items.barcode.answer"),
  },
  {
    id: "upgrade",
    question: t("marketing.help.items.upgrade.question"),
    answer: t("marketing.help.items.upgrade.answer"),
  },
  {
    id: "offline-floor",
    question: t("marketing.help.items.offlineFloor.question"),
    answer: t("marketing.help.items.offlineFloor.answer"),
  },
  {
    id: "hpp-privacy",
    question: t("marketing.help.items.hppPrivacy.question"),
    answer: t("marketing.help.items.hppPrivacy.answer"),
  },
  {
    id: "backup",
    question: t("marketing.help.items.backup.question"),
    answer: t("marketing.help.items.backup.answer"),
  },
]);

useHead(() => ({
  script: [
    {
      type: "application/ld+json",
      textContent: JSON.stringify({
        "@context": "https://schema.org",
        "@type": "FAQPage",
        mainEntity: faqItems.value.map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      }),
    },
  ],
}));
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-3xl px-4 md:px-6 space-y-10">
        <div class="text-center space-y-3">
          <h1 class="text-3xl md:text-4xl font-bold tracking-tight text-foreground">
            {{ t("marketing.help.title") }}
          </h1>
          <p class="text-muted-foreground">
            {{ t("marketing.help.subtitle") }}
          </p>
        </div>

        <div v-reveal>
          <Accordion :items="faqItems" />
        </div>

        <div
          v-reveal="80"
          class="rounded-xl border border-border bg-surface-subtle p-6 text-center space-y-3"
        >
          <h2 class="text-lg font-semibold text-foreground">
            {{ t("marketing.help.contactTitle") }}
          </h2>
          <p class="text-sm text-muted-foreground">
            {{ t("marketing.help.contactSubtitle") }}
          </p>
          <a :href="`mailto:${brand.supportEmail}`" class="inline-block">
            <Button variant="outline">{{
              t("marketing.help.contactBtn", { email: brand.supportEmail })
            }}</Button>
          </a>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
