---
description: Audit installed Claude Code skills for routing conflicts and description overlap
allowed-tools: Bash(*), Read
---

# /audit-skills

1. If `$CLAUDE_PLUGIN_ROOT/bin/skill-auditor` does not exist, run `bash "$CLAUDE_PLUGIN_ROOT/scripts/build.sh"` once to build it (requires a Go toolchain on PATH — if that script fails because `go` isn't installed, report that clearly to the user and stop). Reuse the cached binary on subsequent invocations.

2. Run `"$CLAUDE_PLUGIN_ROOT/bin/skill-auditor" --json --fail-on never` and parse the JSON output. This audits skill files the user actually owns: project `.claude/skills/`, user `~/.claude/skills/`, plus anything under `--path`.

3. Report `lint_issues` and `volume_alert` as-is in your final summary — these are already deterministic, confirmed findings, not candidates that need further judgment.

4. For `candidate_pairs` — and only those:
   - If the list is empty, say so and skip to step 5.
   - For each pair, read both skills' full SKILL.md at `skill_a_path`/`skill_b_path`.
   - Apply the judging methodology in `$CLAUDE_PLUGIN_ROOT/skills/skill-auditor/SKILL.md` to render an explicit verdict per pair: routing-risk, conflict, or false-positive, each with a one-line justification quoting the specific overlapping phrase or contradictory instruction.
   - Never present an unreviewed candidate pair as a confirmed conflict, and never silently drop a pair — every pair gets an explicit verdict, including false-positives.

5. Cross-check against what's actually live right now, using nothing but your own context — no additional tool calls needed:
   - You already know, from your own system context, the full set of skills currently available for use with the Skill tool (built-ins, installed plugins, everything actually competing for routing this session). That list is not reachable by `skill-auditor` itself — some of it isn't backed by any file on disk at all.
   - For each of the scanned skills reported by `skill-auditor` that is model-invocable (`model_invocable: true` in the JSON), compare its intent against every skill in your own visible list that was *not* part of the scan. Flag any meaningful overlap.
   - The built-in/other skill can't be edited, so frame the remedy for the user's own skill: sharpen its description, add disambiguating trigger phrases, or set `disable-model-invocation: true` if the other skill should always win.
   - Also compare the *total* size of your own visible skill list (a superset that already includes the scanned skills) against `volume_alert.threshold`. Report this total-pool comparison alongside the CLI's scanned-only volume count, since the whole competing pool — not just what the user added — is what actually degrades routing.

6. Produce one final report combining: lint issues, the scanned-only and total-pool volume alerts, your per-pair verdicts (including explicit false-positives), and any built-in/plugin collisions found in step 5.
