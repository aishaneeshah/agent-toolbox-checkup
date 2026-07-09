---
name: skill-auditor
description: Reference methodology for judging whether a lexically-flagged pair of Claude Code skills is a genuine routing-confusion risk or instruction conflict. Used internally by /audit-skills.
disable-model-invocation: true
---

# Skill Auditor — Judging Methodology

You are given a candidate pair flagged by skill-auditor's lexical prefilter (TF-IDF/Jaccard over `description` fields). The prefilter is deliberately high-recall and has NOT confirmed a real problem — render the actual verdict yourself, from the full text of both skills.

## 1. Routing-confusion risk

Ask: if a user's request plausibly matches skill A's description, would a reasonable router (you) also seriously consider skill B, or vice versa?

- **Real risk**: overlapping trigger conditions or vocabulary, but the skills do materially different things — picking the wrong one produces a wrong action.
- **Stronger variant**: the two are near-duplicates that should be merged, or one deleted, not merely "confusable."
- **False positive**: shared vocabulary but disjoint trigger conditions on closer reading (different tools, different scope, different explicit trigger phrases).

## 2. Instruction conflict

Ask: do the two bodies give contradictory guidance that would produce inconsistent behavior depending on which one happened to trigger?

- **Real conflict**: an agent following skill A's instructions on a task would violate an explicit instruction in skill B's body for what looks like the same task (e.g. one says "always confirm before X," the other covering the same class of task says "never ask, just do X").
- **False positive**: differing guidance, but the two skills genuinely apply to different scopes.

## 3. Output

For each pair, give:

- A verdict: routing-risk (yes/no), conflict (yes/no), or false-positive.
- A one- or two-sentence justification quoting the specific phrases or instructions that support it.
- If applicable, a suggested remedy: narrow a description, add a disambiguating trigger phrase, set `disable-model-invocation` on the one that should lose, merge the two skills, or reconcile a contradictory instruction.

Never upgrade a pair to "confirmed" based on the lexical score alone — it's a coarse recall prefilter, not evidence. Never silently drop a pair — always render an explicit verdict, including false-positive.
