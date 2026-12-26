# TASK: Server-side desktop updater

Companion to `docs/TASK-APP-UPDATE-AND-SUPPORT.md` §1.3–1.4. The app half is implemented;
this document is the server/release half that makes *Periksa Pembaruan* actually install
anything.

Status: **server routes and deployment implemented, no release published yet.** `UPDATE_DIR`
enables public `GET`/`HEAD` routes for `latest.json` and the versioned artifacts, and compose
mounts `./updates` read-only. The endpoint is still the existing API host over plain HTTP (§4),
no signed release has been published, and the §7 end-to-end checklist has not been run. See
`docs/OPEN-ITEMS.md` entry **B16** in the `relay-pos` repository.

---

## 1. What the updater needs from the server

The desktop app performs one anonymous HTTPS `GET`:

```
GET /updates/latest.json
```

and, when the manifest names a newer version, downloads the artifact URL inside it. The server
stores files; it does not run any update logic.

| File | Purpose | Size |
| --- | --- | --- |
| `latest.json` | The manifest: newest version, release notes, and one entry per platform | ~1 KB |
| `SenjaPOS_<version>_x64-setup.exe` | Windows NSIS updater artifact | tens of MB |
| `SenjaPOS_<version>_aarch64.app.tar.gz` | macOS updater artifact | tens of MB |
| `*.sig` | Signatures produced by Tauri; their **contents** go into the manifest | ~300 B |

The endpoint must be reachable **without authentication**: the updater runs in the native process
and has no API token. Signature verification, not authentication, is the trust boundary.

### Current endpoint

```json
"plugins": {
  "updater": {
    "endpoints": ["http://43.173.28.248:8090/updates/latest.json"],
    "dangerousInsecureTransportProtocol": true
  }
}
```

`dangerousInsecureTransportProtocol` exists only because the current host has no TLS. Remove it
together with the move to HTTPS (§4). Tauri still verifies the artifact signature, so HTTP cannot
inject code, but it can block or replace the manifest and stop updates.

---

## 2. Manifest format

Tauri validates the **whole** file before comparing versions, so every platform entry present must
have both `url` and `signature`. Omit platforms you do not build.

```json
{
  "version": "0.2.0",
  "notes": "Perbaikan sinkronisasi offline dan cetak struk.",
  "pub_date": "2026-10-20T10:00:00Z",
  "platforms": {
    "darwin-aarch64": {
      "signature": "<contents of SenjaPOS.app.tar.gz.sig, newline stripped>",
      "url": "http://43.173.28.248:8090/updates/files/SenjaPOS_0.2.0_aarch64.app.tar.gz"
    },
    "windows-x86_64": {
      "signature": "<contents of SenjaPOS_0.2.0_x64-setup.exe.sig, newline stripped>",
      "url": "http://43.173.28.248:8090/updates/files/SenjaPOS_0.2.0_x64-setup.exe"
    }
  }
}
```

Rules that matter:

- `version` must be valid SemVer and **greater** than the installed one. Tauri refuses downgrades
  by default.
- `signature` is the file's **content**, not a path or URL. Strip the trailing newline.
- `url` must be absolute and downloadable by the client. Versioned filenames are strongly
  recommended so an old manifest stays valid.
- `darwin-x86_64` is only needed if you build an Intel Mac artifact. The current CI matrix uses
  `macos-latest`, which is Apple Silicon, so only `darwin-aarch64` is produced.
- The `version` here is stamped from the git tag by `scripts/stamp-version.mjs`, so it always
  matches the bundle and `tauri.conf.json`.

---

## 3. Serving the files from the Go API

Recommended for the current single-host deployment: no new service, and the files ride the
existing container.

### 3.1 Config (`../server/internal/config/config.go`)

```go
type Config struct {
    // ...
    Updates Updates
}

// Updates is the read-only directory the desktop updater reads. Empty disables the routes,
// so a server-only deployment is unaffected.
type Updates struct {
    Dir string `env:"UPDATE_DIR"`
}
```

### 3.2 Router (`../server/internal/adapter/http/router.go`)

Register next to the existing public `/media` route, before `v1` and outside `auth`. Do not put
these behind `RateLimit`/`Authenticate`: the native updater sends no token.

```go
if dir := d.Config.Updates.Dir; dir != "" {
    r.GET("/updates/latest.json", func(c *gin.Context) {
        c.Header("Cache-Control", "no-store")
        c.File(filepath.Join(dir, "latest.json"))
    })

    // One flat file per release, named <app>_<version>_<arch>.<ext>. No subdirectories.
    r.GET("/updates/files/:name", func(c *gin.Context) {
        name := c.Param("name")
        if !validUpdateName(name) {
            httpx.Fail(c, domain.ErrNotFound)
            return
        }
        c.Header("Cache-Control", "public, max-age=31536000, immutable")
        c.File(filepath.Join(dir, "files", name))
    })
}

func validUpdateName(name string) bool {
    if name == "" || name == "." || name == ".." || len(name) > 255 {
        return false
    }
    for _, r := range name {
        switch {
        case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
        case r == '.', r == '-', r == '_':
        default:
            return false
        }
    }
    return true
}
```

Imports to add: `path/filepath`.

### 3.3 Deployment (`../server/docker-compose.yml`)

The image is distroless and runs as `nonroot`. Mount the directory read-only and point the config
at it:

```yaml
services:
  api:
    environment:
      UPDATE_DIR: /app/data/updates
    volumes:
      - media:/app/data/media
      - ./updates:/app/data/updates:ro
```

Create the host directory with world-readable files:

```bash
sudo mkdir -p /srv/senjapos/updates/files
sudo chmod -R a+rX /srv/senjapos/updates
```

If the container cannot read the bind mount, check the host directory mode: `nonroot` needs `o+r`
on the directory and `o+r` on each file.

### 3.4 Publishing a release

`scripts/publish-update.sh <version> <artifacts-dir> <dest-dir> <base-url> [notes]` implements
steps 1–3 below, including the "artifacts first, manifest last" order and refusing to overwrite an
already-published version. Run it after the CI build; the hand-rolled equivalent is:

Run after the CI build, on the machine that holds the artifacts:

```bash
#!/usr/bin/env bash
set -euo pipefail

VERSION=0.2.0
BASE=http://43.173.28.248:8090/updates/files
DEST=/srv/senjapos/updates

# 1. Versioned artifacts first, never overwriting an existing version. The NSIS installer is
#    already versioned; the macOS tarball is not, so rename it (the signature is over the
#    contents, not the file name).
cp SenjaPOS.app.tar.gz "SenjaPOS_${VERSION}_aarch64.app.tar.gz"
scp SenjaPOS_${VERSION}_x64-setup.exe      root@43.173.28.248:$DEST/files/
scp SenjaPOS_${VERSION}_aarch64.app.tar.gz root@43.173.28.248:$DEST/files/

# 2. Signatures: strip the trailing newline, or the JSON string is invalid.
WIN_SIG=$(tr -d '\n' < SenjaPOS_${VERSION}_x64-setup.exe.sig)
MAC_SIG=$(tr -d '\n' < SenjaPOS.app.tar.gz.sig)

# 3. Manifest last. A client that reads it must find every artifact already in place.
cat > latest.json <<JSON
{
  "version": "${VERSION}",
  "notes": "Perbaikan sinkronisasi offline dan cetak struk.",
  "pub_date": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "platforms": {
    "darwin-aarch64": {
      "signature": "${MAC_SIG}",
      "url": "${BASE}/SenjaPOS_${VERSION}_aarch64.app.tar.gz"
    },
    "windows-x86_64": {
      "signature": "${WIN_SIG}",
      "url": "${BASE}/SenjaPOS_${VERSION}_x64-setup.exe"
    }
  }
}
JSON

scp latest.json root@43.173.28.248:$DEST/latest.json
```

Ordering is the release procedure, not a suggestion: artifacts first, manifest last, because the
manifest is the commit point. A client that downloads between the two steps must never see a URL
that 404s.

### 3.5 Rollback

Keep every old artifact. To roll back, do **not** publish a lower `version` in `latest.json` —
clients that already updated will ignore it, because Tauri refuses downgrades by default. Instead
publish a **new, higher version** built from the previous commit (for example `0.2.1`), and leave
the bad release's artifacts unpublished from the manifest. Allowing real downgrades needs the
Rust `version_comparator` API, which is a deliberate trust decision and not part of this task.

---

## 4. Move to HTTPS before public rollout

The current host exposes plain HTTP on `43.173.28.248:8090`. That is acceptable only while the
feature is being tested. Before shops install the app:

1. Point a domain at the host, e.g. `updates.senjapos.id`.
2. Put a TLS terminator in front. Caddy is the smallest option:

   ```caddyfile
   updates.senjapos.id {
       root * /srv/senjapos/updates
       file_server
       header /latest.json Cache-Control "no-store"
   }
   ```

   Or Nginx:

   ```nginx
   server {
       listen 443 ssl;
       server_name updates.senjapos.id;
       root /srv/senjapos/updates;

       location = /latest.json {
           add_header Cache-Control "no-store";
       }
       location /files/ {
           add_header Cache-Control "public, max-age=31536000, immutable";
       }
   }
   ```

3. Change `plugins.updater.endpoints` in `src-tauri/tauri.conf.json` to
   `https://updates.senjapos.id/latest.json`.
4. Remove `dangerousInsecureTransportProtocol` from that block.
5. Rebuild and ship one manual installer. Installed builds keep checking the old endpoint, so the
   first HTTPS build must be installed manually once.

If the files are served by Caddy/Nginx, the Go routes in §3 become unnecessary; keep the config
field only if you actually mount the directory.

---

## 5. Signing key

Generated on 2026-10-20 on the development machine:

| Item | Location |
| --- | --- |
| Private key | `~/.tauri/senjapos.key` (no password) |
| Public key | `~/.tauri/senjapos.key.pub` |
| Public key in app | `src-tauri/tauri.conf.json` → `plugins.updater.pubkey` |

GitHub Actions needs two repository secrets before the first tag build:

| Secret | Value |
| --- | --- |
| `TAURI_SIGNING_PRIVATE_KEY` | The **contents** of `~/.tauri/senjapos.key` (or a path on the runner) |
| `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` | Empty for the current passwordless key |

Operational rules:

- **Back the private key up offline now.** If it is lost, every installed app refuses all future
  updates and each terminal must be reinstalled by hand.
- **Never rotate it after the first public release.** A new key means a new public key baked into
  the app, which installed builds do not have.
- **Do not commit it.** `~/.tauri/` is outside the repository by design.
- The current key has no password. Before the first public release you may regenerate one with a
  password, replace `pubkey` in `tauri.conf.json`, and update both secrets. Do this **before**
  anyone installs a release, because after that the old public key is frozen in the field.
- The signature is independent of Apple/Microsoft code signing. Apple signing removes the macOS
  Gatekeeper warning on the first manual install; it is not required by the updater.

---

## 6. CI contract

`.github/workflows/build-desktop.yml` already stamps the tag into every manifest and now:

- adds `--config src-tauri/tauri.updater.conf.json` on `v*` tags only, which sets
  `bundle.createUpdaterArtifacts: true`; branch and PR builds stay buildable without secrets;
- passes `TAURI_SIGNING_PRIVATE_KEY` and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` from secrets;
- uploads `latest.json` next to the GitHub release assets (`includeUpdaterJson`).

The GitHub manifest points at GitHub release URLs. For the server endpoint, either:

- rewrite the generated `latest.json` with the §3.4 script, or
- use the GitHub URL as the endpoint and make the releases repository public.

Do not ship both endpoints pointing at different manifests unless the two are kept in lockstep;
the first endpoint that answers wins, and a stale manifest silently pins the fleet.

---

## 7. Verification checklist

Server side:

```bash
curl -i http://43.173.28.248:8090/updates/latest.json
# 200, application/json, the current manifest

curl -I http://43.173.28.248:8090/updates/files/SenjaPOS_0.2.0_x64-setup.exe
# 200, Content-Length present, Content-Type application/octet-stream
```

End to end:

1. Build `v0.1.0` with `--config src-tauri/tauri.updater.conf.json` and the signing key, install
   it manually on Windows and macOS.
2. Publish `v0.2.0` artifacts and manifest.
3. Open `v0.1.0`, wait for the pill (or use `/pengaturan`), click **Perbarui & Muat Ulang**.
4. Confirm the app restarts and the version in `StatusStrip` / `Ubah` card reads `v0.2.0`.
5. Tamper test: replace one artifact on the server without re-signing it. The install must fail
   with a signature error and leave the old version running.
6. Offline test: disconnect the network, open the app, confirm the check fails silently and the
   till keeps selling.
7. Cart guard: add an item to the till, open the update dialog, confirm install is disabled and
   says why.

Nothing in this checklist has been run yet. **B16** stays open until steps 1–7 are done on both
platforms.

---

## 8. Deliberate limits

- **Static manifest, no staged rollout.** Everyone sees a release at the same time. Per-terminal
  rollout needs a dynamic endpoint that reads `{{current_version}}`, which this task does not add.
- **No delta updates.** Each release downloads the whole artifact.
- **HTTP until §4 lands.** The signature protects integrity; TLS protects availability and
  metadata.
- **The first install is manual.** An app with no updater cannot receive one.
