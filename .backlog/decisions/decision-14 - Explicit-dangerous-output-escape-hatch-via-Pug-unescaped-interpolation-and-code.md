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
(`#{}`, `=`) remain the default. `!{}` text interpolation and `!=` buffered
text/code compile through a documented `safeHTML` helper that returns
`template.HTML`; `template.HTML` values remain accepted. The author explicitly
marks the value trusted. Unescaped attribute values use the same marker but are
a restricted case: `html/template` still applies attribute-context escaping, and
the mixed `=`/`!=` attribute-flag bug must be fixed or explicitly diagnosed.
Arbitrary client JavaScript is not executed. Unbuffered `-` raw code is deferred
to m-7 TASK-13 (Lua L2/L3) and is not part of v1.

## Consequences

- Tests cover escaped versus unescaped text, `safeHTML`, `template.HTML`, and
  the restricted attribute path, including the mixed `=`/`!=` bug.
- Documentation warns that unescaped output bypasses contextual escaping.
- No default behaviour is changed for ordinary interpolation.
- `safeHTML` is part of the compiler runtime helper surface that hex/view must
  merge when templates use `!{}` or `!=`.
- Raw `-` code, deeper Pug unescaping, and attribute-value raw injection are
  deferred to m-7 (Lua L2/L3) rather than being approximated.
