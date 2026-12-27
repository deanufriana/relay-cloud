export const brand = {
  name: "Tunaique",
  tagline: "Offline is the Floor, Online is the Superpower.",
  domain: "tunaique.app",
  opsHost: "ops.tunaique.app",
  supportEmail: "deanheart09@gmail.com",
  apiBase: import.meta.env.VITE_API_BASE_URL || "/api/v1",
  updatesManifestUrl: import.meta.env.VITE_UPDATES_URL || "",
  githubReleasesRepo: import.meta.env.VITE_GITHUB_RELEASES_REPO ?? "deanufriana/tunaique-releases",
  copyrightYear: new Date().getFullYear(),
} as const;
