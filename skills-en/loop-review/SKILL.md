---
name: loop-review
description: Repeatedly invokes cc-review, comment-analyze, and fix-chain-analyze to assess code issues and fix chains, apply and validate changes, and commit each round. Combines analysis and trade-offs in a table, then condenses the record for the next round until no actionable items remain. Use when the user requests iterative review and repair, ongoing changes based on review comments, or another review after fixes. Not for review-only or comment-analysis-only requests.
---

# Loop Review

## Overall Workflow

1. **Before the loop**: Confirm goals, the comparison baseline, and initial code state; prepare dependencies and records.
2. **Loop**: `cc-review → comment-analyze → fix-chain-analyze → consolidate the analysis table and decide → fix and validate → commit → condense the cumulative summary → next round`. When completion conditions are met, skip changes and committing, then condense the summary and deliver.
3. **After the loop**: Check that the final code matches the analysis results, then summarize changes, trade-offs, and remaining items.

The three Skills retain their own judgment criteria. This Skill consolidates decisions, applies changes, and passes records between rounds.

## Before the Loop

1. **Define the task.** Confirm goals, acceptance requirements, review scope, and project guidelines. By default, cover all changes on the current branch; follow any scope specified by the user. Preserve original goals and necessary constraints separately rather than rewriting them with the summary. Record confirmed requirement changes separately.
2. **Fix the comparison baseline.** Confirm the actual base branch and record the initial commit SHAs for base, HEAD, and merge-base. Review against the same merge-base throughout the loop, rather than replacing the baseline with the previous round's fixes.
3. **Record the initial state.** Inspect staged, unstaged, and untracked content, distinguishing the user's existing changes from subsequent fixes. The current working tree is the version to deliver. If there are no changes within scope, proceed directly to the post-loop steps and report "No changes to review."
4. **Prepare execution.** Confirm that all three dependency Skills are available, along with validation and commit conventions and any round or time budget. Keep each round's analysis table and a cumulative summary in the conversation. Start the first round with existing review, fix, and trade-off records, or an empty table if none exist.
5. **Preserve scope and start a coverage record.** Carry forward the acceptance goal, required changes, behaviors to preserve, non-goals and sources from `cc-review`. For each critical behavior, identify an observable result that would disprove it. Prioritize paths sharing state or controlling each other's execution. A new fix or suggestion alone cannot expand scope.

## Loop

### Stop Conditions

Evaluate **successful completion** after consolidating this round's review, comment analysis, and fix-chain analysis. All of the following must hold:

- The review and fix-chain analysis cover all current changes, including the latest changes, and the deliverable content has not changed since.
- The final version has undergone the counterexample search in step 1 and a historical regression check. Evidence applicable to this version covers critical behaviors, high-risk interactions and assumptions behind material fixes. A clean round, reviewer agreement or passing tests alone cannot establish coverage.
- If the change could block other work, the Dimension 8 record from `cc-review` must justify each critical operation that should wait and show how independent work still progresses during the wait. A material gap in that evidence prevents successful completion.
- This round's items and previously unresolved items have been addressed. No fixes, adopted simplifications, or re-reviews remain pending, and no open questions or missing critical checks affect the conclusion.
- Required validation for the applied changes has passed, and each round's changes have been committed. Any validation deemed inapplicable has a clear justification.

The goal is "no items still require action," not zero comments or an inability to find simpler code. Record reasons for retaining an approach. Deferred items must meet their conditions and have any required risk acceptance confirmed.

**Stop without completion** when execution cannot continue, for example because a dependency or required validation is unavailable, a key trade-off needs confirmation, or a change requires expanding the scope. Also stop and explain the obstacle if repeated changes to the same issue make no progress, or the same trade-off keeps reversing without new grounds.

By default, continue until completion conditions are met. If the user asks to stop or the budget is exhausted, deliver the progress made so far. A round includes review and both analyses, optional changes and a commit, and end-of-round condensation. Re-review after the final change commit counts as the next round; explicitly state if it has not been completed.

### Steps in Each Round

#### 1. Invoke the cc-review Skill

Establish the full net changes using the fixed goals, constraints, comparison baseline and current HEAD. Distribute prior summaries by role as described below.

- Use `git diff <fixed merge-base SHA> HEAD` to obtain cumulative committed changes, including fixes from earlier rounds. Each round's commit updates only the HEAD under review; the comparison baseline remains unchanged.
- If initial uncommitted content remains within scope, use `git diff <fixed merge-base SHA>` to include the working tree's net changes, and use `git ls-files --others --exclude-standard` to identify untracked files that need to be read.

Each round, use `cc-review` on the full change set against the fixed baseline and reassess whether Dimension 8 applies. Retain the full report and limitations. Use the existing reviewer assignments for the following checks.

- **Independent counterexample search.** Give at least one reviewer a fresh context to examine critical behavior from a real entry point. Supply original requirements, confirmed constraints, project guidance and complete changes. Withhold prior findings, fix rationales, resolution labels and other reviewers' conclusions until the initial assessment is recorded. If isolation is unavailable, trace counterexamples separately first and disclose the limitation without claiming independent review.
- **Historical regression check.** The main agent or a regression reviewer uses the cumulative summary and original evidence to revisit open and resolved issues. For each material fix, choose a reachable scenario that challenges its premise and a nearby case that should keep working. For example, if a trigger disappears before retry, check both recovery and progress of unrelated operations.
- **Recheck the scope of waits.** Enable Dimension 8 when changed conditions, early returns or retries could block other operations. Include the per-operation results in the coverage record. Carry unverified reasons for waiting and evidence gaps across rounds. After a fix, recheck both the prohibited actions and the work that should continue.

Combine evidence after the initial assessment. In later rounds prioritize coverage gaps and changed assumptions, and identify what new evidence the round added. Avoid repeating identical checks to meet a round count.

`cc-review` uses committed diffs by default. When including uncommitted content, verify the actual coverage. If the execution method cannot cover that content, first confirm how it should be committed; a report on the committed version cannot replace a complete re-review.

#### 2. Invoke the comment-analyze Skill

Provide the fixed goals and constraints, this round's complete review report, the previous cumulative summary, the corresponding version, and fix evidence. Identify local findings by round and code location. If there is no actual PR, mark platform-specific information as not applicable.

Link issues by root cause, recheck previously unresolved items, and determine whether new comments merely repeat already accepted costs. An issue is not resolved merely because it is no longer mentioned. Comment analysis may be skipped when both this round's comments and previously unresolved items are empty, but still proceed to fix-chain analysis.

#### 3. Invoke fix-chain-analyze, Consolidate the Analysis Table, and Decide

Provide the fixed goals and constraints, baseline and complete current changes, fix history, previous cumulative summary, and this round's comment analysis and candidate fixes. Use changes already made to reconstruct chains; unexecuted suggestions are only candidate approaches. State limitations when history is insufficient.

Each round, combine comment and fix-chain analysis in one table, with one row per issue or fix chain. Reuse stable IDs and preserve sources. Mark either analysis as not applicable when it has no corresponding content.

| ID and source | Issue or fix chain | comment-analyze conclusion | fix-chain-analyze conclusion | Final decision and applicable premises | Status and evidence |
| --- | --- | --- | --- | --- | --- |
| Stable ID, round, original comment or chain reference | Original issue and subsequent change relationships | Validity, responsibility, timing, and approach | Complexity impact, simplification recommendation, and costs | Adopted approach, accepted costs, necessary constraints, and confirmation status | Pending action / Awaiting re-review / Resolved / Retained / Deferred / Pending confirmation; commit and validation references |

Separately track coverage of critical behaviors, including those with no findings. A compact format is `behavior or interaction | scenario and expectation | version and evidence (static trace / execution) | result, gap and next step`. For stateful flows, follow the real call order to completion, a wait with a wake-up path, or a specific failure. Avoid exhaustive combinations.

The main agent makes the final decision based on goals and evidence, rather than letting report order override conclusions:

- Apply the responsibility, compatibility and remedy rules from `cc-review`. Compare earlier fixes and current proposals together against the original scope, checking conflicts and cumulative cost. Consider reverting or narrowing the causal change first. Keep independent follow-ups out of the current action list.
- Add necessary fixes and worthwhile in-scope simplifications that preserve required capabilities to this round's change list and validation plan.
- Record reasons for retaining or conditionally deferring items. A recommendation is not an adopted decision; obtain necessary confirmation for reduced goals or risk acceptance.
- Perform available checks for conflicts or unverified items, then ask the relevant Skill to update its assessment. Treat unresolved decisions as reasons to stop.

Accepted costs do not automatically become fix tasks again while their premises still hold. New evidence, changed premises, or a prior decision that violates necessary constraints can justify reconsideration, but record the grounds in the table. Prior decisions do not exempt defects.

Evaluate the stop conditions against both issue history and coverage. On completion, proceed to step 6 and deliver. For adopted fixes, continue to step 4. If only critical evidence is missing, investigate the gap and reassess without editing code or creating an empty commit. If blocked, record the obstacle and impact and deliver an incomplete result through step 6.

#### 4. Fix and Validate

- Apply fixes and simplifications in dependency order according to the table's final decisions. If new facts emerge, approaches conflict, or a substantial adjustment is needed, return to the relevant analysis and update the decisions in the table.
- Run tests relevant to this round's changes, add regression cases when needed, and run applicable lint checks, type checks, or builds.
- When validation fails, distinguish newly introduced issues from pre-existing failures and environment limitations. Analyze and fix newly introduced issues, and record how other failures affect the conclusion.

#### 5. Commit This Round's Changes

After validation passes, create a separate commit for this round's fixes and simplifications:

- Stage and commit only this round's changes and related tests. Inspect the staging area before committing; if existing changes cannot be separated from this round's changes, confirm the commit scope first.
- Follow project conventions for the commit message, including the round number and a summary of the changes. Keep each round's commit separate rather than overwriting the previous one. Do not create an empty commit when there are no actual changes.
- If committing fails, address the cause and retry. If it cannot be completed, stop and identify the changes that remain uncommitted.

Update this round's table with the commit SHA, corresponding issues, and validation results, marking committed changes as "Awaiting re-review." An item is resolved only after validation and subsequent review and analysis confirm it.

#### 6. Condense the Cumulative Summary and Hand Off to the Next Round

At the end of each round, merge the previous cumulative summary with this round's table to produce a new cumulative summary. Preserve the full table for traceability, noting the analyzed version, end-of-round HEAD, and scope of uncommitted content.

- Combine items with the same root cause and duplicates, retaining stable IDs, sources, and chain relationships.
- Preserve unresolved items, pending confirmations, deferral conditions, and still-applicable adopted approaches, accepted costs, and premises. Do not discard relevant trade-offs merely because an issue is resolved.
- Reduce details of resolved items that no longer affect later judgments to a conclusion and evidence reference. Retain necessary rejection reasons for superseded approaches.
- Condensation must not change status or evidence strength. In particular, never turn "Awaiting re-review" or "Pending confirmation" into "Resolved."
- Preserve coverage evidence, applicable versions and unverified scenarios. Reopen affected conclusions when a change alters a path, assumption or test's ability to detect failure. Explain why any reused evidence remains applicable.

On continuation, return to step 1 and route the summary to historical regression review, comment analysis and fix-chain analysis. Consult original evidence as needed. Preserve incomplete checks on both completion and early stop before proceeding to post-loop steps.

## After the Loop

Before declaring successful completion, check that the current code still matches the latest review and analysis; recheck if the content has changed. If execution has stopped early, only record uncovered changes rather than resuming on your own. If the baseline or task scope has changed, reconfirm the scope first.

Briefly state the following in the final response:

- **Outcome**: No actionable items remain within the current scope, no changes to review, or the reason for stopping.
- **Scope and progress**: The comparison baseline, rounds actually completed, and whether the final re-review covers the latest changes.
- **Coverage and limits**: Summarize critical scenarios checked on the final version, new evidence and remaining limitations. Distinguish noncritical validation limits from critical gaps that prevent completion.
- **Changes and validation**: Fixes and simplifications, key files, commit SHAs for each round, actual validation results, and any incomplete validation.
- **Cumulative summary**: Applicable trade-offs and accepted costs, reasons for retaining or deferring, unresolved items, and decisions needed from the user.

## Additional Notes

- Keep the code unchanged while the three Skills perform analysis. The main agent applies fixes and simplifications.
- This Skill creates local commits for each round while preserving the user's existing changes. Pushing or posting PR comments requires an explicit user request.
