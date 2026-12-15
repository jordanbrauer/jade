---
id: m-9
title: "Dependency and test infrastructure cleanup"
---

## Description

Remove the external Joker/hpp dependency by inlining or locally replacing its example pretty-printing use, and replace hand-maintained HTML golden files with cupaloy snapshot tests and a single documented regeneration workflow. Non-goals: compiler feature changes, Lua work, or changing rendered output behavior.
