---
title: "Locked Everything integration fixture"
description: "Prepare and scan a reproducible npm tree before local integration"
status: draft
tier: 3
last_updated: "2026-12-08"
related_files: ["package.json", "package-lock.json", "UPSTREAM-LICENSE.txt", "../everything_test.go", "../fixture_helpers_test.go", "../fixture_test.go"]
---

# Locked Everything integration fixture

The default upstream integration uses npx with a fresh cache and floating
transitive dependencies. This optional fixture pins the reviewed resolution
without changing that default or running npm during prepared-fixture execution.
CG-28 is tracked in the hub's `cloudgov/TRACKED-WORK.md`.

## Provenance and license

Top-level package: `@modelcontextprotocol/server-everything@2026.8.18`.
Archive integrity:
`sha512-sBW2l6uMa9ii78QixTKjXgNSv/Ad6LB8cTGBApJMytHe+VCufLQyME55JbLl/0+fcLmcx93wsZ6ce+0aOF8YXA==`.
Lockfile SHA256:
`13d9e9ccd1f6120df0974459bcbf87d4bffef6e9f57d45a05e240438549a46ff`.
Root identity is explicitly `mmmcp-cg28-everything-fixture` version `1.0.0`,
with a private manifest so npm does not infer identity from a temporary directory.
This metadata-only correction preserves all 108 non-root dependency entries.
The archive integrity was checked during preparation; registry signature
verification and source-to-dist attestation are not claimed.

The registry reports source commit `644cbe65648f1d6c687b3b647683e1aaa4ed1eba`
in modelcontextprotocol/servers. Its full root LICENSE is preserved here because
the npm package omits its referenced LICENSE file. It describes Apache-2.0 for
new/consented code, MIT for original unconsented contributions and CC-BY-4.0 for
non-specification documentation. Do not label the package Apache-only.
Upstream license SHA256:
`0382b0057770ca05e9c350a50aa3b1c1fea84da0bc81d723bf00b9aa841be58a`.

Installed manifest review: 95 MIT, 7 ISC, 2 BSD-3-Clause, 1 BSD-2-Clause,
JSZip MIT OR GPL-3.0-or-later, Pako MIT AND Zlib, plus the top-level notice.
Retain dependency copyright/license texts, including isarray's README MIT text.
Internal test use was operator-approved; this is not redistribution approval or
independent legal clearance. npm marks the date-based package deprecated; no
upgrade is implied. Direct resolved dependencies include SDK 1.32.2, cors 2.8.6,
express 5.3.0, JSZip 3.10.2 and Zod 4.6.7.

## Prepare outside the repository

Obtain explicit dependency-download approval first. In an operator-local shell
at repository root, create a fresh installation; do not overwrite prior fixtures:

```bash
CG28_EVERYTHING_DIR="$(mktemp -d "${TMPDIR:-/tmp}/cg28-everything.XXXXXX")"
cp integration/everything/fixture/package.json "$CG28_EVERYTHING_DIR/"
cp integration/everything/fixture/package-lock.json "$CG28_EVERYTHING_DIR/"
cp integration/everything/fixture/UPSTREAM-LICENSE.txt "$CG28_EVERYTHING_DIR/"
(
  cd "$CG28_EVERYTHING_DIR" || exit 1
  npm ci --cache "$CG28_EVERYTHING_DIR/npm-cache" \
    --registry=https://registry.npmjs.org --ignore-scripts --no-audit --no-fund
)
```

Stop on errors or unexpected lock changes. Lifecycle scripts remain disabled.
Run inside the prepared directory: operator npm 11 rejected `npm ci --prefix`
with an inferred-directory identity mismatch despite matching root metadata.
Check `shasum -a 256 "$CG28_EVERYTHING_DIR/package-lock.json"` against the
recorded hash. This install is outside the source tree to avoid tracked
node_modules or accidental fixture scan of unrelated repository material.

## Scan before execution

Use an already approved Trivy installation/database; refresh is separately gated:

```bash
trivy --cache-dir "$CG28_TRIVY_CACHE" fs --scanners vuln --pkg-types library \
  --skip-db-update --severity UNKNOWN,LOW,MEDIUM,HIGH,CRITICAL --exit-code 1 \
  --timeout 10m "$CG28_EVERYTHING_DIR"
```

Record scanner/database versions, findings and explicit exit code. No automatic
suppression, dependency upgrade or execution on a failed scan.

## Execute only after scan and listener approval

Full integration and binary builds remain operator-local. It starts temporary
HTTP processes and SQLite stores, exercises direct/search and HTTP/stdio modes,
and tests actual MCP tools, prompts and resources. The fixture HTTP listener's
binding must be reviewed before approval; the upstream Node service may use a
wildcard bind even though clients connect via loopback. No production data.

```bash
CG28_EVERYTHING_BIN="$(mktemp -d "${TMPDIR:-/tmp}/cg28-mmmcp-bin.XXXXXX")/mmmcp"
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go build -o "$CG28_EVERYTHING_BIN" ./cmd/mmmcp
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
MMMCP_TEST_BINARY="$CG28_EVERYTHING_BIN" \
MMMCP_TEST_EVERYTHING_ENTRYPOINT="$CG28_EVERYTHING_DIR/node_modules/@modelcontextprotocol/server-everything/dist/index.js" \
go test -count=1 -v -tags=integration -timeout=3m ./integration/everything
```

Prepared mode locates Node and the explicit regular entrypoint file, fails closed
on invalid paths, and never invokes npx. Operators must use the scanned locked
installation; the entrypoint option is not itself an integrity verifier or network
sandbox. Tests manage child shutdown. Dispose only approved temporary resources
after evidence retention; do not remove unrelated files or services.

Local Node 26 differs from CI Node 24; retain that compatibility caveat. MySQL
integration is separately deferred. This fixture does not establish full Obot
vMCP credential rejection, JWT/owner routing, or live acceptance.

AI assistance: OpenCode AI agent authored fixture wiring and this runbook.
Human review and CI remain required; no commit/publication authorized.
