# Report Template and Self-Check

Start with the context and conclusions the user needs to make a decision, then present the evidence. Adjust length to the complexity of the comments. Do not omit limitations that affect the judgment or force simple questions into a long report.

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
| <C1 and comment link> | <Issue or suggestion> | <Assessment> | <Introduced, amplified, prerequisite for the current change, unrelated pre-existing issue, out-of-scope requirement, or pending confirmation> | <Recommendation> |

<Key blockers, items requiring verification, deferrable items, and items needing only explanation; common root causes, conflicts, and recommended order of action.>
<Conclusions and scope of this comment analysis; platform merge requirements, their fulfillment status, and open questions.>
```

For many comments, group by action timing. State whether counts refer to threads or individual issues and suggestions after splitting. When several comments refer to one issue, do not count the fix more than once. List any unanalyzed items and the reasons separately.

## Per-Item Analysis

```markdown
### C1: <Short title>
Source: <Original comment link or ID; quote the relevant wording when needed>
Type: <Defect, maintainability, convention, question, optional suggestion, etc.>

**Reviewer's Request**
<What is the reviewer concerned about, and what fix did they propose? Distinguish their words from the analyst's inferences.>

**Relevant Implementation**
<The role of this code in the overall flow: who calls it, what it receives, changes, and returns.>

**Scenario and Evidence**
<Concrete input or action → Actual path → Actual result → Expected result.>
<Links to code, configuration, tests, or version-specific documentation; distinguish static reasoning, actual verification, and missing evidence.>

**Assessment**
- Validity: <Conclusion, version status, and reasons; distinguish the original and current versions when needed>.
- Relationship to this PR: <Introduced, made reachable or amplified, prerequisite for the current change, unrelated pre-existing issue, out-of-scope requirement, or pending confirmation>.
- Action before merge: <Timing and rationale; spell out prerequisites for conditional deferral>.
- Fix suitability: <Reviewer's proposal is suitable, partially suitable, not recommended, not proposed, or requires verification; explain costs and limitations>.

**Recommended Action**
<Smallest reasonable fix and regression verification; or reasons and next steps for explaining, making no change, or deferring.>

**Draft Reply (When Needed)**
<Explain the basis for agreement, partial agreement, or disagreement, cite evidence, and describe actual progress and proposed next steps neutrally.>
```

Links must match the version and location actually analyzed. For local files, use paths and accurate line numbers; prefer commit-pinned links for remote code. Without access, retain the user's wording or supplied locations rather than inventing references that appear verified. Quote only necessary code and explain new terms on first use.

## Follow-Up Issue Draft (When Needed)

- Title and original comment source.
- Current behavior, trigger conditions, impact, and evidence.
- Relationship to the current PR and why action is not required in this change.
- Restrictions during deferral, residual risk, and whose confirmation is still needed.
- Follow-up scope, non-goals, acceptance criteria, and triggers for revisiting the issue.

Mark the draft as proposed. Fill in the owner, priority, and schedule only as actually confirmed; leave unknowns pending confirmation.

## Pre-Delivery Self-Check

- [ ] Versions and comment scope are clear; local modifications are distinguished from changes already in the PR.
- [ ] Every in-scope comment maps to an analysis result. Merged analyses identify the covered IDs, and omitted comments have reasons.
- [ ] PR context and implementation explanations let a user unfamiliar with the code understand the conclusions.
- [ ] Facts, inferences, missing evidence, and runtime verification results are separated. Both valid and invalid judgments have supporting evidence.
- [ ] Every item includes a conclusion and rationale for validity, relationship to the PR, need for action before merge, and fix suitability.
- [ ] Amplification of existing issues, outdated versions, and invalidated upstream guarantees have been considered.
- [ ] Duplicates and conflicts have been handled; combined fix recommendations do not create an unnecessary redesign.
- [ ] Deferral recommendations state prerequisites and risk-acceptance status. Platform merge requirements and whether they are met are recorded.
- [ ] Reply and issue drafts distinguish actual progress, proposed actions, and open questions. The report states the scope of its conclusions.
