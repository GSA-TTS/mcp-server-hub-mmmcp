---
title: "Use typed HTTP rejections and opt-in discovery responses"
description: "Keep plain component rejection separate from user OAuth"
status: draft
decision_status: proposed
tier: 2
date: "2026-12-08"
last_updated: "2026-12-08"
decision_makers: ["Requesting operator", "Human implementation reviewer pending"]
category: "Input Validation and Output Handling"
nist_controls: ["SI-10", "SI-15", "SA-11", "AU-3"]
impact_level: pending-human-confirmation
ato_relevance: pending-human-confirmation
risk_treatment: mitigate
related_files: ["../../component/http_error.go", "../../options.go", "../../http.go"]
---

# Use typed HTTP rejections and opt-in discovery responses

## Context and problem statement

CG-28 found that a plain upstream 403 becomes an untyped error and frontend
discovery returns 500. A rejection is not evidence of an OAuth grant requirement
or of a particular credential being invalid.

## Decision drivers and considered options

Preserve OAuth, error ancestry, bounded response handling and consumer defaults.
Rejected alternatives are treating every 403 as OAuth, matching response bodies,
or globally changing all discovery errors to 502.

## Proposed decision outcome

Add `component.HTTPError` containing status and configuration component identity,
but no upstream response body, headers or URL. Its error text contains only status.
Add an opt-in `Options.DiscoveryErrorResponse` callback at request-time frontend
discovery, before OAuth capture or response commitment. A handled result writes
the complete response; an unhandled result leaves the writer untouched and retains
existing behavior. Consumers own response policy and credential-ownership context.

Implementation starts from fork main `f2e7dbd6cb3f3fdb891a4a90e4c59972946a415c`,
explicitly approved instead of v0.2.2. This includes runtime/session/notification
changes requiring downstream compatibility verification. No module path or
dependency changes are part of this patch.

## Consequences and verification

Existing consumers retain their default 500/OAuth response selection. Consumers
can handle a plain rejection without fabricating a challenge. The compiler can
cancel on a non-OAuth failure and return its cause without sibling OAuth errors;
this patch does not change that selection. The callback does not cover startup, later tool failures,
or committed streams; its limited contract must remain explicit.

Tests cover ancestry, classification, body closure, response defaults, callback
handling and unchanged pure OAuth discovery. Go tests, downstream verification,
security review and upstream contribution remain separately gated. Reverting the
scoped patch restores default behavior; no persisted data migration is required.

OpenCode AI agent authored this proposed record. Human review is required; source
approval is not production or ATO acceptance. Durable work: hub CG-28.
