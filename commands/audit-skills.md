---
description: Check your installed Claude Code skills for routing entropy — trigger descriptions that overlap enough to make the model's skill selection unreliable
allowed-tools: Bash(*), Read
---

# /audit-skills

1. If `$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup` does not exist, run `bash "$CLAUDE_PLUGIN_ROOT/scripts/build.sh"` once to build it (requires a Go toolchain on PATH — if that script fails because `go` isn't installed, report that clearly to the user and stop). Reuse the cached binary on subsequent invocations.

2. Run `"$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup" --json --session-skills` and parse the JSON output. This inventories skill files the user actually owns (project `.claude/skills/`, user `~/.claude/skills/`, plus anything under `--path`) and, via `--session-skills`, also fetches `session_skills` — a deterministic list of *every* skill loaded in a live Claude Code session, built-ins included. The CLI makes no judgments — it gives you the skills, their descriptions, and the session grounding list to reason over.

3. Identify related skills within the scanned set yourself — there is no lexical prefilter feeding you candidates, so this is entirely your judgment:
   - Read every model-invocable skill's `description` (`model_invocable: true` in the JSON) together, in one pass, the way a person skimming a table of contents would — not one pairwise comparison at a time.
   - Compare each skill against every other one; don't stop at the first overlapping group you notice. Look for shared trigger conditions or intent, not just shared words — two descriptions phrased completely differently can still compete for the same request.
   - For every group of two or more skills that plausibly compete for the same kind of request, follow up: read their full SKILL.md bodies at their `path`s, then apply the judging methodology in `$CLAUDE_PLUGIN_ROOT/skills/agent-toolbox-checkup/SKILL.md` to render an explicit verdict — routing-risk or false-positive — with a one-line justification quoting the specific overlapping phrase or intent.
   - Never claim a group is a confirmed routing collision without having read the bodies. If nothing overlaps, say so plainly rather than manufacturing a finding.
   - This single pass is judgment, not mechanical enumeration — be honest in your final report if the skill count is large enough (roughly 50+) that you're not confident you caught every overlap.

4. Cross-check against everything actually competing for routing this session — grounded by `session_skills`, not guesswork:
   - When `session_skills.available` is `true`, `session_skills.names` is a deterministic list of *every* skill loaded in a live session (built-ins and other plugins included) — the ground truth for what competes for routing. Use it, not just your own recollection, as the set to check against.
   - It is **names only**: it tells you *which* skills exist, not what each does. For any name not in the scanned set (e.g. a built-in like `dataviz` or `code-review`), supply what it triggers on from your own knowledge of that skill. Do not treat the absence of a description as "no overlap".
   - For each scanned, model-invocable skill (`model_invocable: true`), compare its intent against every `session_skills` name that was *not* part of the scan. Flag any meaningful overlap. The built-in/other skill can't be edited, so frame the remedy for the user's own skill: sharpen its description, add disambiguating trigger phrases, or set `disable-model-invocation: true` if the other skill should always win.
   - If `session_skills.available` is `false` (the probe failed — e.g. no `claude` on PATH), fall back to your own session context for this cross-check, and say so in the report.
   - Caveat: `session_skills` comes from a fresh headless session in the project directory, which can differ from the user's live session if that was started with custom `--plugin-dir`/settings. If it disagrees with what you can see yourself, note the discrepancy rather than treating either as definitively correct.

5. Produce one final report combining your per-group verdicts (including explicit false-positives) and any built-in/plugin collisions found in step 4.
