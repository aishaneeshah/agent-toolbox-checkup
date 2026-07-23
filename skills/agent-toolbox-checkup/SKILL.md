---
name: agent-toolbox-checkup
description: Reference methodology for judging whether a group of Claude Code skills identified as related is a genuine routing-confusion risk. Used internally by /audit-skills.
disable-model-invocation: true
---

# Toolbox Checkup — Judging Methodology

You identified this group yourself, in a single pass over every skill's description — there is no lexical prefilter behind it, and identification is not the same as confirmation. Render the actual verdict from the full text of every skill in the group.

## 1. Routing-confusion risk

Ask: if a user's request plausibly matches one skill's description, would a reasonable router (you) also seriously consider another skill in the group, or vice versa?

- **Real risk**: overlapping trigger conditions or intent, but the skills do materially different things — picking the wrong one produces a wrong action.
- **Stronger variant**: two skills are near-duplicates that should be merged, or one deleted, not merely "confusable."
- **False positive**: related-sounding on the description alone, but disjoint trigger conditions on closer reading (different tools, different scope, different explicit trigger phrases).

## 2. Output

For each group, give:

- A verdict: routing-risk (yes/no), or false-positive.
- A one- or two-sentence justification quoting the specific phrases or intent that support it.
- If applicable, a suggested remedy: narrow a description, add a disambiguating trigger phrase, set `disable-model-invocation` on the one that should lose, or merge the skills.

Never upgrade a group to "confirmed" just because you noticed it — noticing is a hypothesis, not evidence. Never silently drop a group you identified — always render an explicit verdict, including false-positive.
