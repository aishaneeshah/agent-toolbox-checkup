---
name: skill-auditor
description: Reference methodology for judging whether a lexically-flagged pair of Claude Code skills is a genuine routing-confusion risk. Used internally by /audit-skills.
disable-model-invocation: true
---

# Skill Auditor — Judging Methodology

You are given a candidate pair flagged by skill-auditor's lexical prefilter (TF-IDF/Jaccard over `description` fields). The prefilter is deliberately high-recall and has NOT confirmed a real problem — render the actual verdict yourself, from the full text of both skills.

## 1. Routing-confusion risk

Ask: if a user's request plausibly matches skill A's description, would a reasonable router (you) also seriously consider skill B, or vice versa?

- **Real risk**: overlapping trigger conditions or vocabulary, but the skills do materially different things — picking the wrong one produces a wrong action.
- **Stronger variant**: the two are near-duplicates that should be merged, or one deleted, not merely "confusable."
- **False positive**: shared vocabulary but disjoint trigger conditions on closer reading (different tools, different scope, different explicit trigger phrases).

## 2. Output

For each pair, give:

- A verdict: routing-risk (yes/no), or false-positive.
- A one- or two-sentence justification quoting the specific phrases that support it.
- If applicable, a suggested remedy: narrow a description, add a disambiguating trigger phrase, set `disable-model-invocation` on the one that should lose, or merge the two skills.

Never upgrade a pair to "confirmed" based on the lexical score alone — it's a coarse recall prefilter, not evidence. Never silently drop a pair — always render an explicit verdict, including false-positive.
