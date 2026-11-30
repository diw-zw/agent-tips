---
name: loop-review
description: Repeatedly invokes cc-review to review code and comment-analyze to assess review comments, then applies the recommended fixes, validates them, and creates a commit for each round until no fixes remain within the current scope. Use when the user requests iterative review and repair, ongoing changes based on review comments, or another review after fixes. Not for review-only or comment-analysis-only requests.
---

# Loop Review

## Overall Workflow

1. **Before the loop**: Confirm the task scope, comparison baseline, and initial code state; prepare dependencies and issue records.
2. **Loop**: `cc-review → comment-analyze → decide whether to stop → fix and validate → commit → next round`.
3. **After the loop**: Check that the final code matches the latest review results, then summarize changes, validation, and remaining items.

Code review and comment analysis follow the judgment criteria of their respective dependency Skills. This Skill turns analysis results into actions and controls the loop.

## Before the Loop

1. **Define the task.** Confirm the goal, acceptance requirements, review scope, and applicable project guidelines. By default, cover all changes on the current branch; follow any file or feature scope specified by the user.
2. **Fix the comparison baseline.** Confirm the actual base branch and record the initial commit SHAs for base, HEAD, and merge-base. Review against the same merge-base throughout the loop, rather than replacing the baseline with the previous round's fixes.
3. **Record the initial state.** Inspect staged, unstaged, and untracked content, distinguishing the user's existing changes from subsequent fixes. The current working tree is the version to deliver. If there are no changes within scope, proceed directly to the post-loop steps and report "No changes to review."
4. **Prepare execution.** Confirm that both dependency Skills are available, identify the project's validation and commit conventions, and check whether the user has specified a round or time budget. Keep conversation records of issue sources, root causes, analysis conclusions, fixes and validation results, each round's commit SHA, and re-review status for reuse across rounds.

## Loop

### Stop Conditions

Evaluate **successful completion** after the current round's review and comment analysis. All of the following must hold:

- The review covers all current changes, including the latest fixes, and the deliverable content has not changed since that review.
- All comments from this round and previously unresolved items have been analyzed. No fixes remain, and no open questions or missing critical checks affect the conclusion.
- Required validation for the applied fixes has passed, and each round's changes have been committed. Any validation deemed inapplicable has a clear justification.

The goal is "no fixes remain after analysis," not a raw comment count of zero. Retain conclusions for comments that require no changes. Deferred items must meet the conditions identified by the analysis and have any required risk acceptance confirmed.

**Stop without completion** when execution cannot continue, for example because a dependency or required validation is unavailable, key requirements or permissions need confirmation, or a fix requires expanding the scope. Also stop and explain the obstacle when repeated attempts to fix the same issue make no progress and no new actionable approach is available.

By default, continue until a stop condition is met. If the user asks to stop or the budget is exhausted, deliver the progress made so far. One review and its analysis, optional fixes, validation, and commit count as one round. Re-review after the final fix commit counts as the next round; explicitly state if it has not been completed.

### Steps in Each Round

#### 1. Invoke the cc-review Skill

Prepare and provide the fixed baseline, task context, this round's HEAD, the complete net changes, and historical issue records:

- Use `git diff <fixed merge-base SHA> HEAD` to obtain cumulative committed changes, including fixes from earlier rounds. Each round's commit updates only the HEAD under review; the comparison baseline remains unchanged.
- If initial uncommitted content remains within scope, use `git diff <fixed merge-base SHA>` to include the working tree's net changes, and use `git ls-files --others --exclude-standard` to identify untracked files that need to be read.

Request a review of the full current change set, not just the previous round's commit. Retain the complete report and any review limitations.

`cc-review` uses committed diffs by default. When including uncommitted content, verify the actual coverage. If the execution method cannot cover that content, first confirm how it should be committed; a report on the committed version cannot replace a complete re-review.

#### 2. Invoke the comment-analyze Skill

Provide `comment-analyze` with this round's complete review report and previously unresolved items, along with the corresponding version, task context, relevant code, and evidence of existing fixes. Treat findings in a local report as comment input, identifying their sources by round and code location. If there is no actual PR, mark platform-specific information as not applicable.

Choose the next action based on the analysis:

| Analysis Recommendation | Action |
| --- | --- |
| A fix is needed now | Add the recommended approach and validation method to this round's fix list |
| No change is needed, or deferral conditions have been met | Retain the rationale and remaining items; do not add the item to this round's fix list |
| Verify, clarify, or make a trade-off first | Perform available local checks, then update the analysis; treat decisions still requiring the user as reasons to stop |

Link issues across rounds by root cause and recheck previously unresolved items. An issue is not resolved merely because it is no longer mentioned. Analyze unresolved items even when there are no new comments in this round; skip comment analysis only when both sets are empty.

Check the stop conditions now. If they are met, proceed to the post-loop steps; otherwise, apply fixes. If only items needing verification remain, verify them first and reassess. Stop if execution cannot continue.

#### 3. Fix and Validate

- Combine fixes with the same root cause and apply the approaches recommended by the analysis in dependency order. If new facts emerge, approaches conflict, or a substantial adjustment is needed, return to comment analysis and update the conclusions.
- Run tests relevant to the fixes, add regression cases when needed, and run applicable lint checks, type checks, or builds. These checks belong to the repair stage.
- When validation fails, distinguish newly introduced issues from pre-existing failures and environment limitations. Analyze and fix newly introduced issues, and record how other failures affect the conclusion.

#### 4. Commit This Round's Fixes and Continue

After validation passes, create a separate commit for this round's fixes:

- Stage and commit only this round's fixes and related tests. Inspect the staging area before committing; if existing changes cannot be separated from the fixes, confirm the commit scope first.
- Follow project conventions for the commit message, including the round number and a summary of the fixes. Keep each round's commit separate rather than overwriting the previous one. Do not create an empty commit when there are no actual changes.
- If committing fails, address the cause and retry. If it cannot be completed, stop and identify the changes that remain uncommitted.

Record the commit SHA, corresponding issues, and validation results, and mark committed fixes as "Awaiting re-review." Return to step 1 and review the cumulative changes at the new HEAD. An issue is resolved only after validation and a subsequent review confirm the fix.

## After the Loop

First check that the current code still matches the latest review. If the content has changed, another review is needed before declaring successful completion. If the baseline or task scope has changed, reconfirm the scope first.

Briefly state the following in the final response:

- **Outcome**: No fixes remain within the current scope, no changes to review, or the reason for stopping.
- **Scope and progress**: The comparison baseline, rounds actually completed, and whether the final re-review covers the latest changes.
- **Changes and validation**: Resolved issues, key files, commit SHAs for each round, actual validation results, and any incomplete validation.
- **Remaining items**: Important conclusions to leave unchanged or defer, unresolved issues, and decisions needed from the user.

## Additional Notes

- Keep the code unchanged during review and comment analysis. The main agent applies fixes.
- This Skill creates local commits for each round while preserving the user's existing changes. Pushing or posting PR comments requires an explicit user request.
