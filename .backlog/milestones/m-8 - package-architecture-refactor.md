---
id: m-8
title: "Package architecture refactor"
---

## Description

Reshape the flat root `jade` package into a thin public facade over focused internal packages while preserving the public API, emitted html/template source, diagnostics, escaping, and fixture behavior. Non-goals: new template features, Lua work, or public API additions.
