---
description: Run a checkup on your installed Claude Code skills for routing entropy (description overlap, too many model-invocable skills) and description-quality issues that degrade skill selection
allowed-tools: Bash(*), Read
---

# /audit-skills

1. If `$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup` does not exist, run `bash "$CLAUDE_PLUGIN_ROOT/scripts/build.sh"` once to build it (requires a Go toolchain on PATH — if that script fails because `go` isn't installed, report that clearly to the user and stop). Reuse the cached binary on subsequent invocations.

2. Run `"$CLAUDE_PLUGIN_ROOT/bin/agent-toolbox-checkup" --json --fail-on never` and parse the JSON output. This audits skill files the user actually owns: project `.claude/skills/`, user `~/.claude/skills/`, plus anything under `--path`.

3. Report `lint_issues` and `volume_alert` as-is in your final summary — these are already deterministic, confirmed findings, not candidates that need further judgment.

4. Identify related skills within the scanned set yourself — there is no lexical prefilter feeding you candidates anymore, so this is entirely your judgment:
   - Read every model-invocable skill's `description` (`model_invocable: true` in the JSON) together, in one pass, the way a person skimming a table of contents would — not one pairwise comparison at a time.
   - Compare each skill against every other one; don't stop at the first overlapping group you notice. Look for shared trigger conditions or intent, not just shared words — two descriptions phrased completely differently can still compete for the same request.
   - For every group of two or more skills that plausibly compete for the same kind of request, follow up: read their full SKILL.md bodies at their `path`s, then apply the judging methodology in `$CLAUDE_PLUGIN_ROOT/skills/agent-toolbox-checkup/SKILL.md` to render an explicit verdict — routing-risk or false-positive — with a one-line justification quoting the specific overlapping phrase or intent.
   - Never claim a group is a confirmed routing collision without having read the bodies. If nothing overlaps, say so plainly rather than manufacturing a finding.
   - This single pass is judgment, not mechanical enumeration — be honest in your final report if the skill count is large enough (roughly 50+) that you're not confident you caught every overlap.

5. Cross-check against what's actually live right now, using nothing but your own context — no additional tool calls needed:
   - You already know, from your own system context, the full set of skills currently available for use with the Skill tool (built-ins, installed plugins, everything actually competing for routing this session). That list is not reachable by `agent-toolbox-checkup` itself — some of it isn't backed by any file on disk at all.
   - For each of the scanned skills reported by `agent-toolbox-checkup` that is model-invocable (`model_invocable: true` in the JSON), compare its intent against every skill in your own visible list that was *not* part of the scan. Flag any meaningful overlap.
   - The built-in/other skill can't be edited, so frame the remedy for the user's own skill: sharpen its description, add disambiguating trigger phrases, or set `disable-model-invocation: true` if the other skill should always win.
   - Also compare the *total* size of your own visible skill list (a superset that already includes the scanned skills) against `volume_alert.threshold`. Report this total-pool comparison alongside the CLI's scanned-only volume count, since the whole competing pool — not just what the user added — is what actually degrades routing.

6. Produce one final report combining: lint issues, the scanned-only and total-pool volume alerts, your per-group verdicts (including explicit false-positives), and any built-in/plugin collisions found in step 5.
