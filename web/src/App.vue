<script setup lang="ts">
import { computed } from "vue";
import { RouterView, useRoute } from "vue-router";
import { useHead } from "@unhead/vue";
import Toaster from "@/components/ui/Toaster.vue";
import { brand, defaultDescription, formatPageTitle } from "@/config/brand";

const route = useRoute();

const baseUrl = `https://${brand.domain}`;
const ogImage = `${baseUrl}/logo.png`;

const structuredData = {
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
      inLanguage: "id-ID",
      publisher: { "@id": `${baseUrl}/#organization` },
    },
    {
      "@type": "SoftwareApplication",
      "@id": `${baseUrl}/#software`,
      name: brand.name,
      applicationCategory: "BusinessApplication",
      operatingSystem: "Windows, macOS",
      description: defaultDescription,
      url: baseUrl,
      image: ogImage,
      publisher: { "@id": `${baseUrl}/#organization` },
    },
  ],
};

const seo = computed(() => {
  const robots = typeof route.meta.robots === "string" ? route.meta.robots : "index, follow";
  const indexable = !robots.includes("noindex");
  const title = formatPageTitle(route.meta.title);
  const description =
    typeof route.meta.description === "string" ? route.meta.description : defaultDescription;
  const path = route.path.length > 1 ? route.path.replace(/\/+$/, "") : "/";
  const url = `${baseUrl}${path}`;

  return {
    htmlAttrs: { lang: "id" },
    title,
    meta: [
      { name: "robots", content: robots },
      ...(indexable
        ? [
            { name: "description", content: description },
            { property: "og:type", content: "website" },
            { property: "og:site_name", content: brand.name },
            { property: "og:locale", content: "id_ID" },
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
    link: indexable ? [{ rel: "canonical", href: url }] : [],
    script:
      route.name === "home"
        ? [{ type: "application/ld+json", textContent: JSON.stringify(structuredData) }]
        : [],
  };
});

useHead(seo);
</script>

<template>
  <RouterView />
  <Toaster />
</template>
