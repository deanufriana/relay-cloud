<script setup lang="ts">
import { computed, onMounted } from "vue";
import { RouterView, useRoute } from "vue-router";
import { useHead } from "@unhead/vue";
import { useI18n } from "vue-i18n";
import Toaster from "@/components/ui/Toaster.vue";
import CookieConsentBar from "@/components/ui/CookieConsentBar.vue";
import { brand } from "@/config/brand";
import { localizePath, resolveInitialLocale, syncHtmlLang } from "@/i18n";

const route = useRoute();
const { locale, t, te } = useI18n();

onMounted(() => {
  // Public routes get their locale from the URL prefix.
  // For unprefixed console/ops routes, apply the saved or browser locale after hydration.
  if (route.meta.locale !== "id" && route.meta.locale !== "en") {
    const initial = resolveInitialLocale();
    if (initial !== locale.value) {
      locale.value = initial;
    }
  }
  syncHtmlLang(locale.value === "en" ? "en" : "id");
});

const baseUrl = `https://${brand.domain}`;
const ogImage = `${baseUrl}/logo.png`;

const structuredData = computed(() => ({
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "Organization",
      "@id": `${baseUrl}/#organization`,
      name: brand.name,
      url: baseUrl,
      logo: ogImage,
      email: brand.supportEmail,
    },
    {
      "@type": "WebSite",
      "@id": `${baseUrl}/#website`,
      url: baseUrl,
      name: brand.name,
      inLanguage: locale.value === "en" ? "en-US" : "id-ID",
      publisher: { "@id": `${baseUrl}/#organization` },
    },
    {
      "@type": "SoftwareApplication",
      "@id": `${baseUrl}/#software`,
      name: brand.name,
      applicationCategory: "BusinessApplication",
      operatingSystem: "Windows, macOS",
      description: t("common.seo.defaultDescription"),
      url: baseUrl,
      image: ogImage,
      offers: {
        "@type": "Offer",
        price: "0",
        priceCurrency: "IDR",
      },
      publisher: { "@id": `${baseUrl}/#organization` },
    },
  ],
}));

const seo = computed(() => {
  const robots = typeof route.meta.robots === "string" ? route.meta.robots : "index, follow";
  const indexable = !robots.includes("noindex");
  const rawName = typeof route.name === "string" ? route.name : "";
  const routeName = rawName.endsWith("-en") ? rawName.slice(0, -3) : rawName;
  const titleKey = `common.seo.${routeName}Title`;
  const descKey = `common.seo.${routeName}Description`;
  const rawTitle = routeName && te(titleKey) ? t(titleKey) : route.meta.title;
  const title =
    typeof rawTitle === "string"
      ? `${rawTitle} — ${brand.name}`
      : `${brand.name} — ${t("common.seo.defaultTitle")}`;
  const description =
    routeName && te(descKey)
      ? t(descKey)
      : typeof route.meta.description === "string"
        ? route.meta.description
        : t("common.seo.defaultDescription");
  const path = route.path.length > 1 ? route.path.replace(/\/+$/, "") : "/";
  const url = `${baseUrl}${path}`;
  const idUrl = `${baseUrl}${localizePath(path, "id")}`;
  const enUrl = `${baseUrl}${localizePath(path, "en")}`;

  return {
    htmlAttrs: { lang: locale.value },
    title,
    meta: [
      { name: "robots", content: robots },
      ...(indexable
        ? [
            { name: "description", content: description },
            { property: "og:type", content: "website" },
            { property: "og:site_name", content: brand.name },
            { property: "og:locale", content: locale.value === "en" ? "en_US" : "id_ID" },
            { property: "og:title", content: title },
            { property: "og:description", content: description },
            { property: "og:url", content: url },
            { property: "og:image", content: ogImage },
            { name: "twitter:card", content: "summary" },
            { name: "twitter:title", content: title },
            { name: "twitter:description", content: description },
            { name: "twitter:image", content: ogImage },
          ]
        : []),
    ],
    link: indexable
      ? [
          { rel: "canonical", href: url },
          { rel: "alternate", hreflang: "id", href: idUrl },
          { rel: "alternate", hreflang: "en", href: enUrl },
          { rel: "alternate", hreflang: "x-default", href: idUrl },
        ]
      : [],
    script:
      routeName === "home"
        ? [{ type: "application/ld+json", textContent: JSON.stringify(structuredData.value) }]
        : [],
  };
});

useHead(seo);
</script>

<template>
  <RouterView />
  <Toaster />
  <CookieConsentBar />
</template>
