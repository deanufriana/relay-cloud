import type { UpdateManifest } from "@/lib/types";

export interface GitHubReleaseAsset {
  name: string;
  browser_download_url: string;
}

export interface GitHubReleaseResponse {
  tag_name: string;
  published_at?: string;
  body?: string;
  assets?: GitHubReleaseAsset[];
}

export function manifestFromGitHubRelease(release: GitHubReleaseResponse): UpdateManifest {
  const assets = (release.assets ?? []).filter(
    (asset) => !asset.name.endsWith(".sig") && asset.name !== "latest.json",
  );

  const findAsset = (suffixes: string[]): GitHubReleaseAsset | undefined => {
    for (const suffix of suffixes) {
      const match = assets.find((asset) => asset.name.toLowerCase().endsWith(suffix));
      if (match) {
        return match;
      }
    }
    return undefined;
  };

  const platforms: Record<string, { url?: string }> = {};

  const windows = findAsset([".exe", ".msi"]);
  if (windows) {
    platforms["windows-x86_64"] = { url: windows.browser_download_url };
  }

  const macos = findAsset([".dmg", ".app.tar.gz"]);
  if (macos) {
    platforms["darwin-aarch64"] = { url: macos.browser_download_url };
  }

  const linux = findAsset([".appimage", ".deb"]);
  if (linux) {
    platforms["linux-x86_64"] = { url: linux.browser_download_url };
  }

  return {
    version: release.tag_name.replace(/^v/, ""),
    pub_date: release.published_at,
    notes: release.body,
    platforms,
  };
}

export async function fetchLatestReleaseManifest(options: {
  updatesManifestUrl?: string;
  githubReleasesRepo?: string;
}): Promise<UpdateManifest | null> {
  try {
    if (options.updatesManifestUrl) {
      const res = await fetch(options.updatesManifestUrl, {
        headers: { Accept: "application/json" },
      });
      if (!res.ok) {
        return null;
      }
      return (await res.json()) as UpdateManifest;
    }

    if (options.githubReleasesRepo) {
      const url = `https://api.github.com/repos/${options.githubReleasesRepo}/releases/latest`;
      const res = await fetch(url, {
        headers: { Accept: "application/vnd.github+json" },
      });
      if (!res.ok) {
        return null;
      }
      const release = (await res.json()) as GitHubReleaseResponse;
      return manifestFromGitHubRelease(release);
    }

    return null;
  } catch {
    return null;
  }
}
