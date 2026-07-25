---
description: Check your installed Claude Code skills for routing entropy — trigger descriptions that overlap enough to make the model's skill selection unreliable
allowed-tools: Bash(*), Read
---

# /agent-toolbox-checkup:audit-skills

1. If `$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup` does not exist, run `bash "$CLAUDE_PLUGIN_ROOT/scripts/build.sh"` once to build it (requires a Go toolchain on PATH — if that script fails because `go` isn't installed, report that clearly to the user and stop). Reuse the cached binary on subsequent invocations.

2. Run `"$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup" --json --session-skills` and parse the JSON output. This inventories skill files the user actually owns (project `.claude/skills/`, user `~/.claude/skills/`, plus anything under `--path`) and, via `--session-skills`, also fetches `session_skills` — a deterministic list of *every* skill loaded in a live Claude Code session, built-ins included. The CLI makes no judgments — it gives you the skills, their descriptions, and the session grounding list to reason over.

3. Identify related skills within the scanned set yourself — there is no lexical prefilter feeding you candidates, so this is entirely your judgment:
   - Read every model-invocable skill's `description` (`model_invocable: true` in the JSON) together, in one pass, the way a person skimming a table of contents would — not one pairwise comparison at a time.
   - Compare each skill against every other one; don't stop at the first overlapping group you notice. Look for shared trigger conditions or intent, not just shared words — two descriptions phrased completely differently can still compete for the same request.
   - For every group of two or more skills that plausibly compete for the same kind of request, follow up: read their full SKILL.md bodies at their `path`s, then render an explicit verdict using the criteria in **Rendering a verdict** below, quoting the specific overlapping phrase or intent.
   - Never claim a group is a confirmed routing collision without having read the bodies. If nothing overlaps, say so plainly rather than manufacturing a finding.
   - This single pass is judgment, not mechanical enumeration — be honest in your final report if the skill count is large enough (roughly 50+) that you're not confident you caught every overlap.

4. Cross-check against everything actually competing for routing this session — grounded by `session_skills`, not guesswork:
   - When `session_skills.available` is `true`, `session_skills.names` is a deterministic list of *every* skill loaded in a live session (built-ins and other plugins included) — the ground truth for what competes for routing. Use it, not just your own recollection, as the set to check against.
   - It is **names only**: it tells you *which* skills exist, not what each does. For any name not in the scanned set (e.g. a built-in like `dataviz` or `code-review`), supply what it triggers on from your own knowledge of that skill. Do not treat the absence of a description as "no overlap".
   - For each scanned, model-invocable skill (`model_invocable: true`), compare its intent against every `session_skills` name that was *not* part of the scan. Flag any meaningful overlap. The built-in/other skill can't be edited, so frame the remedy for the user's own skill: sharpen its description, add disambiguating trigger phrases, or set `disable-model-invocation: true` if the other skill should always win.
   - If `session_skills.available` is `false` (the probe failed — e.g. no `claude` on PATH), fall back to your own session context for this cross-check, and say so in the report.
   - Caveat: `session_skills` comes from a fresh headless session in the project directory, which can differ from the user's live session if that was started with custom `--plugin-dir`/settings. If it disagrees with what you can see yourself, note the discrepancy rather than treating either as definitively correct.

5. Produce one final report combining your per-group verdicts (including explicit false-positives) and any built-in/plugin collisions found in step 4.

## Rendering a verdict

This audit is about routing collisions *between* skills — whether two or more plausibly compete for the same request. It is **not** a single-skill quality, structure, or security review (missing frontmatter, weak examples, prompt-injection risk in a skill's own body). A skill that is simply poorly written but doesn't overlap with anything else is out of scope; don't fold that into a verdict.

Render each group's verdict from the full text of every skill in the group — identifying a group is a hypothesis, not a confirmation.

Verdict categories:

- **Routing-risk** — overlapping trigger conditions or intent, but the skills do materially different things, so picking the wrong one produces a wrong action.
- **Near-duplicate** (stronger) — two skills are close enough that they should be merged, or one deleted, not merely disambiguated.
- **False-positive** — related-sounding on the description alone, but disjoint trigger conditions on closer reading (different tools, scope, or explicit trigger phrases).

For each group, output:

- The verdict (routing-risk / near-duplicate / false-positive).
- A one- or two-sentence justification quoting the specific overlapping phrase or intent.
- If actionable, a remedy: narrow a description, add a disambiguating trigger phrase, set `disable-model-invocation: true` on the one that should lose, or merge the skills.

Never upgrade a group to "confirmed" just because you noticed it — noticing is a hypothesis, not evidence. Never silently drop a group you identified; always render an explicit verdict, including false-positives.
