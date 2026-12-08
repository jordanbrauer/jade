---
id: decision-14
title: >-
  Explicit dangerous-output escape hatch via Pug unescaped interpolation and
  code
date: '2026-12-08T22:57:00Z'
status: accepted
---

## Context

Pug has unescaped interpolation (`!{}`), unescaped buffered code (`!=`) and raw
code (`-`). They are useful escape hatches but bypass `html/template`'s
contextual escaping if used carelessly. The fork treats templates as trusted
app code, but the dangerous path must be explicit.

## Decision

Unescaped output is an explicit, documented escape hatch. Escaped forms
(`#{}`, `=`) remain the default. Unescaped forms are accepted only through the
documented trusted-value path (for example a `template.HTML` value or a
documented safe helper); arbitrary client JavaScript is not executed. Raw code
is limited to the documented Go-template escape hatch.

## Consequences

- Tests cover escaped versus unescaped output and trusted-value handling.
- Documentation warns that unescaped output bypasses contextual escaping.
- No default behaviour is changed for ordinary interpolation.
- The exact trusted-value helper and raw-code restrictions remain to be
  settled during implementation.
