# 🐙 OctoConv Pandoc Worker

Convert Markdown, office documents and ebooks with Pandoc. Keep a manuscript in
one source format and export it for editing or publication.

<p align="center">
  <picture>
    <source media="(max-width: 600px)" srcset="assets/readme/hero-mobile.svg">
    <img src="assets/readme/hero.svg" width="100%"
         alt="Markdown headings and lists become a Word document.">
  </picture>
</p>

[Quick start](#quick-start) · [Formats](#formats-and-options) · [PNG previews](#png-previews) ·
[Worker setup](docs/worker.md) · [Manifest](schema/manifest-pandoc-convert.json)

## Quick start

**Run the worker** on a Linux host or VM with Landlock.
From the root of a fresh [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, run

```sh
./octoconv install --profiles pandoc
```

**Existing installation.** Changing profiles can restart Core. During a
maintenance window, stop new submissions, [pause active roles](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#pause-for-maintenance)
and wait for running jobs to finish. Add `pandoc` to `COMPOSE_PROFILES`
in `deploy/standalone/.env`, keeping the profiles already enabled.
From `deploy/standalone`, run `(unset COMPOSE_PROFILES && docker compose up -d --build)`
so the shell does not override the saved list. Check worker sessions
and resume only the roles you paused.

**Convert Markdown to DOCX.** Save this as `plan.md`.

```markdown
# Plan

- Cut
- Fold
```

From the input directory, use Bash, curl and a
[client key](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access).

```bash
# Use curl 7.76 or later for --fail-with-body.
# Use a trusted host. Before entering a key, check that Core owns the
# loopback port with docker compose ps core in deploy/standalone.
# Set API_PORT to the published port if it differs from 8090.
API="http://127.0.0.1:${API_PORT:-8090}"
read -rs -p 'OctoConv API key ' OCTOCONV_API_KEY
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs" -H @- \
  -F operation=convert -F target=docx \
  -F 'opts={"toc":true}' \
  -F file=@plan.md
```

Enter the `job_id` from the response to [check the job](https://github.com/tileforge/octoconv/blob/main/docs/API.md).

```bash
read -r -p 'Job ID ' JOB_ID
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs/$JOB_ID" -H @-
```

Repeat the status request while the job is `queued` or `active`. If it
fails, check `error_code`. When the status is `done`, open `download_url`
to get a Word document with a **Plan** heading, two bullets and a table
of contents. Word may ask you to update the table when you open it.
Verify signed downloads with the [installation CA](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access). Send the API key only to Core.

## Formats and options

The `pandoc` profile enables `octoconv.convert.pandoc` with a default
input limit of 3 MiB (3145728 bytes). Submit one file with `operation=convert`.

| Source | Targets |
|---|---|
| Markdown (`md`) | HTML, DOCX, EPUB, RST, Org, LaTeX |
| RST, Org, LaTeX | HTML, DOCX, EPUB, Markdown |
| HTML | Markdown, DOCX, EPUB, RST, LaTeX |
| DOCX | Markdown, HTML, RST, Org, LaTeX, EPUB |
| EPUB | Markdown, HTML, DOCX |

The container uses the official Linux builds of [Pandoc 3.15](https://github.com/jgm/pandoc/releases/tag/3.15)
with embedded data files. Both DOCX and EPUB export work with `--sandbox`.
The Docker build checks each architecture's archive against its SHA-256 digest.

The 32 pairs accept `standalone`, `toc`, `number_sections`, `section_divs`
and `wrap` (`auto`, `none` or `preserve`). HTML, LaTeX, DOCX and EPUB
always use standalone output. For LaTeX to PDF use the
[Tectonic worker](https://github.com/tileforge/octoconv-worker-tectonic).

## PNG previews

Enable [`pandoc-render`](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#enable-png-previews)
for Markdown, RST, Org and EPUB previews. Check `operations.render.pandoc`
in `GET /v1/formats`. Send `operation=render` and `target=png` without
`opts`. The [Standalone manifest](schema/manifest-pandoc-render-standalone.json)
leaves DOCX to `document-render`, HTML to `html-render` and LaTeX to
`tectonic-render`.

The full [render manifest](schema/manifest-pandoc-render.json) for
`octoconv.render.pandoc` is not approved by the Standalone profile.
It supports `md`, `rst`, `org`, `epub`, `docx`, `html` and `latex`.
Pandoc, `weasyprint` and `pdftoppm` produce a 1280 × 1280 PNG.
The protocol `parameter_schema` accepts no options. Direct converter calls
can set `size` from 256 to 2048 pixels.

## Run a worker

[Setup and runtime limits](docs/worker.md) cover local builds, manual mTLS
configuration and the engine dependencies. For a worker on another machine,
follow [remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md) with role `pandoc`.

## Optional resource metrics

Set `OCTOCONV_WORKER_METRICS=1` inside a dedicated container with a private
cgroup v2 namespace to report CPU usage, memory and process uptime to Core.
100% CPU represents one logical CPU. Set `OCTOCONV_WORKER_VERSION` to an
optional build identifier. Unsupported counters are omitted. By default
the worker sends the original protocol v2 heartbeat.

## Development

From the repository root with [mise](https://mise.jdx.dev/), run

```sh
mise install
mise run build
mise run lint
mise run test
```

The worker binary goes into `bin/`. The tasks use Go's existing build,
vet and test commands.

Run `mise run test:integration` with Docker on Linux or a Linux VM with
Landlock ABI 4 or later. This runs the real engine for all 32 conversions and
seven PNG previews. It also reads DOCX and EPUB results back into Markdown
and checks that the sample text survived. No Core or storage service is needed.

Without mise, use Go 1.27.3 or later.

```bash
go build ./...
go vet ./...
go test ./...
```

## License

This repository does not specify a project license.
