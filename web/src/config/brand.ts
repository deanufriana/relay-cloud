export const brand = {
  name: "Relay",
  tagline: "Offline is the Floor, Online is the Superpower.",
  domain: "relay.id",
  opsHost: "ops.relay.id",
  supportEmail: "support@relay.id",
  supportWhatsapp: "https://wa.me/6281200000000",
  apiBase: import.meta.env.VITE_API_BASE_URL || "/api/v1",
  updatesManifestUrl: import.meta.env.VITE_UPDATES_URL || "/updates/latest.json",
  copyrightYear: new Date().getFullYear(),
} as const;
