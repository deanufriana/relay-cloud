export const brand = {
  name: "RelayPOS",
  tagline: "Offline is the Floor, Online is the Superpower.",
  domain: "relay.id",
  opsHost: "ops.relay.id",
  supportEmail: "deanheart09@gmail.com",
  apiBase: import.meta.env.VITE_API_BASE_URL || "/api/v1",
  updatesManifestUrl: import.meta.env.VITE_UPDATES_URL || "",
  githubReleasesRepo: import.meta.env.VITE_GITHUB_RELEASES_REPO ?? "deanufriana/relay-pos-releases",
  copyrightYear: new Date().getFullYear(),
} as const;
