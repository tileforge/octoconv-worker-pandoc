# Run the Pandoc worker

[Overview](../README.md) · [Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) · [Remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md)

## Installation

In an [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, add `pandoc` to
`COMPOSE_PROFILES` in `deploy/standalone/.env`. Keep any existing profiles.
Run `docker compose up -d --build` from `deploy/standalone`. The stack configures
the worker certificate and manifest. Use a Linux host or VM with Landlock.

For a remote instance, select `pandoc` in `REMOTE_WORKERS` and use
`octoconv worker token create --type pandoc` on the issuer. Follow the linked
enrollment guide for fingerprint verification, key renewal and revocation.

## Build from source

To build this worker separately, switch to the root of the
`octoconv-worker-pandoc` checkout. Use its [Dockerfile](../Dockerfile).

```bash
docker build -t octoconv-pandoc-worker .
```

The [manifest](../schema/manifest-pandoc-convert.json) declares `octoconv.convert.pandoc`
version 1. Core must approve it before the worker can receive jobs.

## Runtime requirements

The worker image supports Linux AMD64 and ARM64. For a local engine on
`PATH`, use Pandoc built with `embed_data_files`. A build that stores its
templates on disk can convert simple markup but fail to create DOCX or EPUB
with exit code 97 under [Pandoc's sandbox](https://pandoc.org/MANUAL.html#option--sandbox).
Keep both sandbox layers enabled. The confined startup check exercises
Markdown to HTML, DOCX and EPUB, then verifies denial of an outside read.

If sandbox initialization or the startup check fails, the worker exits
with status 1. Status 78 belongs to the per-job helper when sandbox setup
fails before it launches the engine.

`pandoc` must be on `PATH`. The default engine budget is 65s
(`PANDOC_ENGINE_TIMEOUT`). `PANDOC_MAX_INPUT_BYTES` defaults to 3145728. The
output ceiling is 100 MiB. `--sandbox` is pandoc's own flag. Landlock confines
pandoc to the job directory. `PANDOC_SANDBOX_DISABLED=true` turns that off.

## Preview support

The separate [render manifest](../schema/manifest-pandoc-render.json) describes
`octoconv.render.pandoc` for MD, RST, ORG, LATEX, HTML, DOCX, EPUB to PNG.
Pandoc emits HTML, WeasyPrint paginates it and `pdftoppm` fits a page to the square.
Preview subprocesses require Landlock ABI 4 or later and run without TCP
connections. Unconfined workers skip optional previews. Use embedded media.
The Standalone `pandoc` profile provisions conversion only. Check Core support
before registering a renderer. The protocol renderer uses a 1280-pixel square.
Direct converter tests can set `size` from 256 to 2048.

## Manual configuration

Use direct file access (`WORKER_FILE_ACCESS=direct` on Core). Provide
signed HTTPS links that work without redirects. File downloads and uploads
carry no session or attempt token, so a gateway that requires those tokens
cannot serve this worker.

The worker needs a writable job directory under `TMPDIR` or, by default,
`/tmp`.

Only sandboxed startup requires the worker account to create a test
directory in `/var/tmp`. This check runs before the connection to Core.

With the sandbox enabled, Landlock ABI 1 and 2 cannot restrict file
truncation. In every mode, use filesystem permissions to protect files
outside the job directory from modification by the worker account.

Run the commands below from the `octoconv-worker-pandoc` root with Go 1.27.3 or later.
Use one approved worker UUID and one matching manifest per process.
Mount credentials read-only. The certificate's worker UUID must match
the approved identity, and the manifest must match the approved bytes.

```bash
go build -o ./bin/pandoc-worker ./cmd/pandoc-worker
export PANDOC_PROTOCOL_CORE_URL='https://workers.example.org:8443'
export PANDOC_PROTOCOL_CLIENT_CERT=/identity/public.crt
export PANDOC_PROTOCOL_CLIENT_KEY=/identity/private.key
export PANDOC_PROTOCOL_CLIENT_CA=/identity/ca.crt
export PANDOC_PROTOCOL_WORKER_ID="$(cat /identity/worker.id)"
export PANDOC_PROTOCOL_MANIFEST_PATH=schema/manifest-pandoc-convert.json
./bin/pandoc-worker
```

Replace the example Core hostname with your installation's DNS name.
Leave `PANDOC_WORKER_CONCURRENCY` unset or set it to `1`.
The worker refuses to start with `DATABASE_URL` or `REDIS_ADDR` set.
It pulls one job at a time over [Worker Protocol v2](https://github.com/tileforge/octoconv/blob/main/docs/WORKER-PROTOCOL.md).
The route prefix remains `/worker/v1/`.

### Standalone preview role

On Core versions that provide the `pandoc-render` profile, enable that
profile for `render` to PNG. It can run independently of `pandoc` conversion.
The [Standalone manifest](../schema/manifest-pandoc-render-standalone.json) assigns
MD, RST, ORG and EPUB to Pandoc. Document handles DOCX, HTML handles
HTML and Tectonic handles LaTeX.
Use a separate worker identity. Omit conversion options on preview jobs.

## Automatic previews

With a compatible Core, include a multipart field named `preview` when
submitting a conversion. For example, `{"enabled":true,"sizes":[128,512,1280],"format":"webp"}`
requests three square stills from the original input. The feature is off
by default. The conversion worker uses its local renderer and the same
job directory. No separate render profile is required for these files.
Read `outputs` by role. Missing previews do not replace the primary result.

Automatic previews look for content on at most the first eight pages.
Explicit render requests keep their existing page selection.
