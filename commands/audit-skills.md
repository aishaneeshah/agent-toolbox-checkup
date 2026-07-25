---
description: Fast, lightweight check for routing entropy — skills whose descriptions overlap enough to make the model's skill selection unreliable
allowed-tools: Bash(*), Read
---

# /agent-toolbox-checkup:audit-skills

A **quick** check for routing entropy: skills whose descriptions overlap enough that the model can't reliably pick between them. The router only ever sees descriptions, so judge from descriptions — this is a lightweight pass, not an investigation.

**Stay lightweight.** Do not consult the advisor, spawn subagents, or browse the web. Do not read skill bodies except in the one rare case in step 2. Aim to finish in a couple of tool calls.

## 1. Run the tool

Your binary is `$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup`. Use `$CLAUDE_PLUGIN_ROOT` directly — do not search the filesystem for it.

- If that binary is missing, build it once: `bash "$CLAUDE_PLUGIN_ROOT/scripts/build.sh"` (needs Go on PATH; if it fails, say so and stop).
- Run `"$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup" --json --session-skills` and parse the JSON.

(If `$CLAUDE_PLUGIN_ROOT` is empty — a `--plugin-dir` dev load rather than an installed plugin — locate the plugin directory in a single step, e.g. `find ~ -type d -path '*/agent-toolbox-checkup' -name agent-toolbox-checkup 2>/dev/null` looking for the one that contains `.claude-plugin/` and `bin/`, then reuse it. Do not run more than one search.)

## 2. Spot overlaps from descriptions

In one pass, read the `description` of every model-invocable scanned skill (`model_invocable: true`) together with `session_skills.names` (the built-ins and other plugins competing this session — use your own knowledge of what those do). A **routing-risk** is two or more skills whose descriptions would make a reasonable router hesitate between them for the same kind of request.

Only open a skill's body (`path`) if two descriptions are genuinely ambiguous and you truly cannot decide from them — this should almost never be needed.

## 3. Keep only actionable risks

Report a risk **only if** at least one skill in it is editable (a scanned skill on disk). Silently drop — and never mention — everything else:

- false-positives (related-sounding but distinct triggers),
- collisions between skills the user can't edit (e.g. two built-ins).

If nothing genuinely overlaps, that is a clean result — do not manufacture risks.

## 4. Report: short and structured

For each actionable risk, three lines:

> ⚠️ `skill-a` ⇄ `skill-b`
> **Why:** one sentence — the kind of request that matches both, quoting the specific overlapping phrase from their descriptions. No routing theory, no restating the descriptions.
> **Fix:** one sentence — a concrete edit to the editable skill.

Match this shape:

> ⚠️ `pdf-rotate` ⇄ `pdf-tools`
> **Why:** "rotate this PDF" hits both — `pdf-tools` says it "handles any PDF manipulation," which swallows `pdf-rotate`'s trigger.
> **Fix:** Narrow `pdf-tools` to exclude rotation, or fold `pdf-rotate` into it.

(Fix options: sharpen the description, add a disambiguating trigger phrase, set `disable-model-invocation: true`, or merge.)

Then a single closing line, with nothing after it:

- if risks found: **`N routing risk(s) found — fixes above.`**
- if clean: **`✓ No routing entropy — M skills route cleanly.`**

Keep the whole thing tight — no methodology, no preamble, no per-skill walkthrough, no list of what you ruled out.
