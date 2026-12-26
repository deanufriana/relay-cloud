import { describe, expect, it } from "vite-plus/test";
import { manifestFromGitHubRelease } from "@/lib/releases";

describe("manifestFromGitHubRelease", () => {
  it("strips leading v from tag_name and ignores .sig and latest.json", () => {
    const manifest = manifestFromGitHubRelease({
      tag_name: "v0.2.3",
      published_at: "2026-12-26T10:00:00Z",
      body: "Release notes",
      assets: [
        {
          name: "latest.json",
          browser_download_url: "https://example.com/latest.json",
        },
        {
          name: "RelayPOS_0.2.3_x64-setup.exe.sig",
          browser_download_url: "https://example.com/win.exe.sig",
        },
        {
          name: "RelayPOS_0.2.3_aarch64.app.tar.gz.sig",
          browser_download_url: "https://example.com/mac.app.tar.gz.sig",
        },
      ],
    });

    expect(manifest.version).toBe("0.2.3");
    expect(manifest.pub_date).toBe("2026-12-26T10:00:00Z");
    expect(manifest.notes).toBe("Release notes");
    expect(manifest.platforms).toEqual({});
  });

  it("prefers dmg over app.tar.gz, exe over msi, and AppImage over deb", () => {
    const manifest = manifestFromGitHubRelease({
      tag_name: "v1.0.0",
      assets: [
        {
          name: "RelayPOS_1.0.0_x64_en-US.msi",
          browser_download_url: "https://example.com/win.msi",
        },
        {
          name: "RelayPOS_1.0.0_x64-setup.exe",
          browser_download_url: "https://example.com/win.exe",
        },
        {
          name: "RelayPOS_1.0.0_aarch64.app.tar.gz",
          browser_download_url: "https://example.com/mac.app.tar.gz",
        },
        {
          name: "RelayPOS_1.0.0_aarch64.dmg",
          browser_download_url: "https://example.com/mac.dmg",
        },
        {
          name: "RelayPOS_1.0.0_amd64.deb",
          browser_download_url: "https://example.com/linux.deb",
        },
        {
          name: "RelayPOS_1.0.0_amd64.AppImage",
          browser_download_url: "https://example.com/linux.AppImage",
        },
      ],
    });

    expect(manifest.platforms).toEqual({
      "windows-x86_64": { url: "https://example.com/win.exe" },
      "darwin-aarch64": { url: "https://example.com/mac.dmg" },
      "linux-x86_64": { url: "https://example.com/linux.AppImage" },
    });
  });

  it("falls back to msi, app.tar.gz, and deb when primary installers are absent", () => {
    const manifest = manifestFromGitHubRelease({
      tag_name: "0.3.0",
      assets: [
        {
          name: "RelayPOS_0.3.0_x64_en-US.msi",
          browser_download_url: "https://example.com/win.msi",
        },
        {
          name: "RelayPOS_0.3.0_aarch64.app.tar.gz",
          browser_download_url: "https://example.com/mac.app.tar.gz",
        },
        {
          name: "RelayPOS_0.3.0_amd64.deb",
          browser_download_url: "https://example.com/linux.deb",
        },
      ],
    });

    expect(manifest.version).toBe("0.3.0");
    expect(manifest.platforms).toEqual({
      "windows-x86_64": { url: "https://example.com/win.msi" },
      "darwin-aarch64": { url: "https://example.com/mac.app.tar.gz" },
      "linux-x86_64": { url: "https://example.com/linux.deb" },
    });
  });
});
