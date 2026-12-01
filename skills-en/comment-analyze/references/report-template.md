# Report Template and Self-Check

Start with context and conclusions, then present the evidence. Use the structure below as needed: answer simple comments briefly and add detail for complex disputes.

## Overview

```markdown
# PR Comment Analysis

Target: <Repository and PR link>
Version: <Target branch, actual comparison baseline, PR head commit; explicitly mark unknowns>
Comment scope: <All or selected threads; retrieved comment types and coverage limitations>

## PR Context and Implementation
<What problem is being solved, and what changes? Explain the key implementation flow and boundaries in a few sentences.>

## Recommendation Summary
| ID and source | Core request | Validity / Version status | Relationship to this PR | Timing |
| --- | --- | --- | --- | --- |
| <C1 and comment link> | <Issue or suggestion> | <Assessment> | <Relationship assessment or pending confirmation> | <Recommendation> |

<Key blockers, items requiring verification, deferrable items, and items needing only explanation; common root causes, conflicts, and recommended order of action.>
<Conclusions and scope of this comment analysis; platform merge requirements, their fulfillment status, and open questions.>
```

For many comments, group by action timing. State the unit used for counts, do not count fixes for the same issue more than once, and explain any unanalyzed items.

## Per-Item Analysis

For simple comments, use:

```markdown
### C1: <Request summary; comment link or ID>
- **Conclusion**: <Validity and version status; relationship to the PR; action timing>.
- **Evidence**: <Key behavior and supporting evidence, including verification methods and limitations>.
- **Recommendation**: <Suitability, costs, and limitations of the reviewer's proposal; recommended action and verification, or reasons and prerequisites for making no change or deferring>.
```

For complex disputes, expand on the relevant implementation, triggering scenario (input → path → actual and expected results), and comparison of approaches. Distinguish original and current versions when needed. Do not repeat shared context for each item; distinguish the reviewer's intent from the analyst's inferences.

References must match the analyzed version and accurate locations. Prefer commit-pinned links for remote code, and identify the source of unverified locations. Quote only necessary code and explain new terms on first use.

When a draft reply is needed, explain the basis for agreement or disagreement neutrally, distinguishing completed work from proposed next steps.

## Follow-Up Issue Draft (When Needed)

- Title and original comment source.
- Current behavior, trigger conditions, impact, and evidence.
- Relationship to the current PR and why action is not required in this change.
- Restrictions during deferral, residual risk, and whose confirmation is still needed.
- Follow-up scope, non-goals, acceptance criteria, and triggers for revisiting the issue.

Mark the draft as proposed. Fill in the owner, priority, and schedule only as actually confirmed; leave unknowns pending confirmation.

## Pre-Delivery Self-Check

- [ ] Comment coverage is complete, merged items remain traceable, and unanalyzed items are explained.
- [ ] Evidence matches the analyzed version, with facts, inferences, and verification limitations clearly distinguished.
- [ ] Conclusions and recommendations agree; deferral prerequisites, risk acceptance, and platform conditions are accounted for.
