---
name: code-review
description: Pre-PR code review for branch changes. Use when the user wants to review changes before opening a PR, asks to check their current branch for issues, or requests a code review. Analyzes the diff against the base branch for code quality, bugs, security vulnerabilities, logic errors, and style/convention violations. Provides detailed analysis with file and line references and improvement suggestions.
---

# Code Review Skill

Review code changes on a local branch before opening a PR. Review seven core dimensions and activate an independent eighth dimension when state transitions or interactions affect correctness, verify how each issue relates to the current changes, and then filter by confidence. No specific vendor or model is required.

**Philosophy** — Search broadly, establish responsibility with evidence and validate the direction first. Aim for the smallest independently shippable behavior that satisfies acceptance and safety constraints. Architectural changes can land before independent fixes. Apply the same necessity test to existing changes and proposed fixes.

## When to Use

Activate when user:

- Asks to review changes before opening a PR
- Wants a code review of their current branch
- Says things like "review my changes", "check my code", "ready for PR"

## Review Scope and Responsibility

Reading may extend beyond the diff, but the scope of formal findings must not expand automatically just because more code was read. Judge separately whether an issue is valid, whether it is the current PR's responsibility, and whether it requires action before merge. A single score cannot replace these three judgments.

Classify each candidate by its relationship to the PR, with evidence of behavior or dependencies before and after the change:

- **Introduced by this PR**: New or changed behavior violates confirmed requirements, contracts, or necessary constraints.
- **Made reachable or amplified by this PR**: Explain how new call paths, inputs, retries, concurrency, or usage scope change the risk of an existing issue.
- **Resolution required to achieve this PR's goal**: The issue already exists, but the confirmed goal cannot be achieved without addressing it. Prove the specific dependency; "improving things while we are here" is not sufficient. Also consider changing the current implementation to avoid that dependency.
- **Unrelated pre-existing issue or out-of-scope requirement**: This PR neither introduces nor amplifies the issue, and does not depend on its resolution. Exclude it from formal findings.
- **Pending confirmation**: Decisive requirement or causal evidence is missing. Do not treat it as a confirmed defect; list it as an open question only if it affects the current review's conclusion.

Whether a line was modified does not determine responsibility. A failure in unchanged code may be triggered by this PR; changing a function does not oblige the author to clean up all of its historical issues. Never skip the responsibility check because an issue is severe or has high confidence.

### Proving and Weighing Compatibility Requirements

"Preserve existing behavior" needs both proof and weighing, and compatibility may be suggested only when both steps pass. The three questions (who depends, commitment source, when it ends) prove only that the dependency is real; then compare the scale of impact, the cost of rejection, cheaper alternatives (data migration, downstream fixes, write-path correction), and where the cost lands (core validation or an isolatable boundary). Only three conclusions are possible: no compatibility, time-boxed compatibility, or permanent compatibility. Passing through objects split by timestamp, version, or source field is rejected by default.

"There are downstream dependents" alone does not justify compatibility. The full criteria, the conditions for each conclusion, the forms rejected by default, and assessment examples are in the [Compatibility Gate](references/compatibility-gate.md): read it before proposing compatibility or defensive changes, before rechecking candidates that contain compatibility claims, and before filtering formal findings.

## Review Process

Follow these steps precisely:

### Step 1: Eligibility Check

Check if the branch is eligible for review:

- Is the branch the same as the base branch (nothing to review)?
- Are there any uncommitted changes that should be committed first?
- Are there any changes at all?

If not eligible, explain why and stop.

### Step 2: Gather Applicable Project Guidelines

Along with instructions already loaded in the current environment, find project guidelines that apply to the changed files:

- Instruction files such as `AGENTS.md` at the repository root and along the directory path to each changed file, plus ancestor-directory rules that the environment explicitly declares applicable
- Contribution guides, coding standards, and review conventions explicitly designated by the project, such as relevant sections of `CONTRIBUTING.md` or `README.md`
- Project rule configurations supported by the current environment, applying their directory scope, file-matching criteria, and activation conditions

Use rule files specific to other tools only when the current environment or project explicitly declares them applicable; do not require those files. Follow the environment's instruction precedence and rule scope, and do not combine unrelated rules.

Record the guideline files and specific provisions actually used for subsequent checks and citations. If no project guidelines are found, continue reviewing correctness, security, and the other dimensions. Do not invent project conventions or treat missing guideline files as a defect.

### Step 3: Validate the Goal and Define the Minimum Deliverable

Confirm the actual base branch and record the commits for base, head, and merge-base. Replace `origin/main` consistently in the following commands with the actual base branch. Then examine the diff and commit history:

1. Run `git diff origin/main...HEAD`
2. Run `git log --oneline $(git merge-base HEAD origin/main)..HEAD`
3. Summarize behavior before and after the changes using the user's requirements, an existing PR description if available, related designs, API contracts, tests, and relevant implementation

Check the goal before judging the solution. Who is affected, under what conditions, and what observable benefit would the fix provide? If an upstream defect or a misplaced responsibility were corrected, what need would remain? Compare leaving things as they are, fixing the cause directly and implementing the proposal. Explain where a smaller solution falls short. Distinguish shipped upstream guarantees from pending plans. A plan alone cannot establish redundancy. Open a direction discussion only when evidence challenges the need, architectural premise or feasibility. While a premise is unresolved, continue independent checks and defer recommendations that depend on it.

Prepare a shared scope statement for all review agents:

- The current goal, acceptance requirements, and explicit non-goals, with sources. Do not invent product requirements.
- Supported inputs, runtime environments, and callers, plus committed compatibility contracts (with their source) and security and data constraints. List unclear sources as open questions rather than as constraints.
- Relevant files, key call paths, behavior changes, and applicable project guidelines.
- Confirmed facts, inferences, and assumptions awaiting confirmation. The current implementation or a lack of tests alone does not establish that behavior meets requirements.

Before delegation, the main agent states the acceptance goal in one sentence and lists what must change, what must stay stable, and explicit non-goals. Split shared paths by strategy or caller. Carry this scope across rounds. Record any revision and its new requirement or contract evidence. Incidental edits do not create new goals.

If there is no PR description, use available materials rather than stopping. When requirements are unclear, continue checking issues supported by sufficient existing evidence. Ask the user about, or list as open questions, only ambiguities that materially affect the conclusion. Do not present speculation as a defect.

For each critical behavior in that scope, state the property that must hold, its source and the observable result that would disprove it. Share these with reviewers. Keep assumptions separate from confirmed requirements.

Enable Dimension 8 when the change can affect correctness across multiple executions, delayed observations, retries, recovery, or interacting mechanisms that share state or control each other's progress. For example, an early return or longer backoff may cause callers to skip other work. Base this decision on affected behavior, not the mere presence of asynchronous or stateful code. Reassess if new evidence emerges.

### Step 4: Review All Applicable Dimensions

Assign one independent agent per applicable dimension, running them in parallel or in batches when concurrency is limited. Give each agent the same base/head, scope statement, project guidelines, and this skill's rules for responsibility classification, scoring, exclusions, and fix boundaries; when compatibility or defensive claims are involved, also provide the [Compatibility Gate](references/compatibility-gate.md). Each agent handles only its assigned dimension and must not expand the PR's goals to fit its review topic.

For each candidate issue, return:

- Requirement or constraint basis: Where the expected behavior comes from, rather than merely claiming one implementation is "better."
- Concrete evidence: Trigger conditions, actual versus expected results, impact, and code locations. Distinguish static reasoning from actual execution results.
- Relationship to this PR: Apply the responsibility categories above. Identify which change introduces the issue, amplifies its impact, or creates a necessary dependency. Check the baseline version to determine whether the issue already existed.
- Provisional timing and evidence. Identify the acceptance check that would fail if the change were removed or the fix deferred. Flag removable branches even when they work correctly. The main agent decides scope and labels.
- A suggested fix and verification method that satisfy current constraints, stating whether the proposal involves changes beyond the current goal.
- Whether the suggestion introduces compatibility or defensive branches: if it retains old behavior or adds defensive checks, apply the [Compatibility Gate](references/compatibility-gate.md) and give the dependents, commitment source, exit condition, and conclusion (no compatibility / time-boxed / permanent), stating whether the cost lands on the core path or can be isolated at a boundary.

An empty list is acceptable when no issues are found; do not manufacture suggestions to meet a quota. Report any checks that could not be completed separately.

Review Dimensions 1–7 for every change. Include Dimension 8 when triggered in Step 3.

**Dimension 1: Project Guideline Compliance**

- Check that changes follow the project guidelines confirmed as applicable in Step 2
- Use only provisions relevant to the current code and review task; instructions for writing code or other workflows do not necessarily apply during review
- If no guidelines apply, mark this dimension as not applicable and continue with the others

**Dimension 2: Multi-Depth Bug Scan**

Read the full content of every changed file (not just the diff). Scan for bugs at multiple depths:
- **Surface level**: Typos, wrong variable names, missing returns, copy-paste errors
- **Logic level**: Trace through conditionals and loops with concrete example inputs
- **Failure level**: For each operation, ask "what if this fails?" - null returns, exceptions, promise rejections
- **Edge case level**: When a contract or the declared support scope requires coverage, check empty inputs, boundary values, malformed data, and single-item collections
- **Cross-function level**: Follow call paths affected by the changes and read the callee implementations needed to verify behavior, including functions in unchanged files. Verify: (a) the caller correctly handles return values and error contracts; (b) `false`/`null` returned by async functions on failure is not silently ignored; (c) the caller does not assume that state set internally by the callee has already propagated when execution continues.

**Implicit communication channels**: Look for cases where one piece of code signals a result and the receiving side ignores it. Ask: does this function return a value that conveys success/failure? Is it checked? Does this async operation set state that a caller then reads immediately (before awaiting)? Are there event emitters with no listeners, or promises created but not awaited?

**Incomplete coverage of a known input space**: When code handles a set of variants (regex patterns, switch/if-else chains, union type branches, event type handlers, HTTP status ranges), first establish which inputs must be handled correctly based on contracts, call paths, and the runtime environment, then check coverage. Do not equate "inputs we can imagine" with "features that must be supported." Where the contract requires coverage, common gaps include a text-processing regex that handles single-quoted strings but not double-quoted strings; a status-code handler that covers 4xx but not 5xx; and a union type handler that handles two of three variants.

Unsupported input may only require rejection according to the contract, not new support. Do not dismiss security issues merely because malicious input is "unsupported": check whether an attacker can reach the relevant path through actual entry points, cross a trust boundary, or violate necessary constraints.

**Guard correctness for the actual type space**: When you see a conditional guard, ask whether it correctly excludes every case the author intends to exclude, given how the language actually works. Common wrong assumptions: `typeof x === 'object'` also passes for `null` and arrays; `!value` rejects `0` and `""` as well as `null`/`undefined`; `x == null` catches both `null` and `undefined` (which can be intentional or a bug depending on context).

For changed guards, filters and early returns, trace both a case that should be blocked and a nearby case that must proceed. Check whether the signal actually proves the business fact being inferred. For example, matching a revision may say nothing about whether a member is still desired.

This dimension checks whether existing conditions are written correctly and whether branches required by the contract are missing; it does not demand new guards because more inputs can be imagined. When adding validation, extending an input boundary, or retaining old behavior, apply the [Compatibility Gate](references/compatibility-gate.md); a missing guard is not a candidate by itself unless a contract requires covering that input.

**Refactoring regressions**: When code is structurally reorganized (component split, function extracted, call site changed), verify that specific non-default values — props with explicit values, config options set to non-defaults, thresholds, timeouts, limits — that were present in the old version still appear in the new version, or their absence is clearly intentional. The structural change is easy to verify correct; the dropped detail is easy to miss.

**Dimension 3: Historical Context Analysis**

- Read git blame and history of modified code
- Identify bugs in light of historical context
- Check what patterns existed before and if changes break them

**Dimension 4: Related Code Review**

- Read related files that might be affected by changes
- Check for patterns in sibling files that should be followed
- Look for inconsistencies with existing code and verify whether they affect current behavior or violate applicable guidelines; implementation differences alone are not defects
- Use related files to verify the impact of this PR, not as targets for incidental cleanup of old issues

**Dimension 5: Code Comment Compliance**

- Read code comments in modified files
- Ensure changes comply with guidance in existing comments
- Check TODOs, FIXMEs, and documentation comments. Existing TODOs/FIXMEs do not automatically become work required by this PR; establish their relationship to the current goal or behavior changes

**Dimension 6: Failure Mode and Execution Scope Analysis**

- For async operations: Is rejection/error handled? Could this cause unhandled promise rejection?
- For external calls/APIs: What happens on timeout, network failure, or unexpected response?
- For parsing code: What happens with malformed, truncated, or unexpected input?
- For resource acquisition: Are resources properly released on error paths?
- Ask: "If I were trying to break this code, what input would I use?"

For destructive or externally visible actions, check which prerequisites must be established before the first irreversible step. Trace partial success, rejection and lost acknowledgements where reachable. Compare persisted state, events and retry decisions with what actually happened. Distinguish an attempted operation, acceptance and observed completion.

**Execution scope mismatch**: Ask "where does this code actually run?" for anything that looks like it might execute at a broader or earlier scope than intended:
- Module-level code (outside functions/classes): does it instantiate workers, open connections, register globals, or make network requests? These fire for every importer unconditionally.
- Code in component render bodies that should be inside `useMemo`/`useCallback` (recomputed every render).
- Subscriptions or timers set up outside `useEffect` (no cleanup, run during SSR, etc.).
- Constructors or class field initializers that perform I/O or expensive work that should be deferred to an explicit `init()` call.
- Code that assumes it runs once but is placed where it can run multiple times (e.g. inside a loop or a callback that fires repeatedly).

**Dimension 7: Test Coverage Gaps**

Assess only behavior introduced or changed by this PR, necessary contracts, and regression risks. When reporting a test gap, identify the specific missing scenario and its risk or the applicable testing requirement. Do not demand coverage of historical branches merely because they are untested, and do not equate missing tests with proven runtime defects.

- For new code paths: Is there a test that exercises this specific path?
- For conditional branches: Are both/all branches tested?
- For error handling code: Are error paths tested, not just happy paths?
- For edge cases in the code: Is there a corresponding test case?
- For parsing/regex: Are all input format variations tested?

For critical regression tests, identify the behavior whose removal should make the assertion fail. Check whether another path, an unrealistic fixture, a mock or a skipped caller step could mask that failure. Use static reasoning or available validation evidence and state which. Recommend a focused negative control when needed. Do not claim a test was run without execution evidence.

**Dimension 8: State Transition and Interaction Analysis (conditional)**

- Start at the real entry point. Select high-risk paths where one operation changes another's inputs, eligibility, ordering or ability to progress. Prioritize shared objects and competing actions over exhaustive combinations.
- Apply the following checks only when the change could make other work wait or extend an existing wait.
  - Compare against the baseline to identify new or longer waits, for example after a change to a condition, early return, backoff or retry. Try reaching the same state through a different event. Trace return values into callers, break skipped functions down by responsibility and justify each operation that must wait.
  - If operations can overlap, start one before triggering the wait. Hold the wait for a duration the system allows. Before release, compare the baseline and current version for prohibited actions and timely progress of independent work. Check which condition the next retry encounters and whether an earlier deadline slips. Then release the wait and check recovery. For example, waiting for an old member to exit may prevent replacement creation while updates already underway on other members still need to finish.
  - For each affected critical operation, record “operation | should it wait and why | expected vs. observed or inferred outcome before release | evidence or gap”. Scheduling a retry or succeeding after release alone cannot establish progress during the wait.
- Trace a representative sequence through subsequent executions until completion, a justified wait with a wake-up path, or a concrete failure. Distinguish observed, persisted, in-memory and external state where they can diverge.
- Challenge a critical assumption between steps using a reachable change, such as partial success followed by a phase change or restart. Check both safety and progress. For example, if a retry relies on the triggering member remaining visible, check whether another cleanup path can remove it first.
- Return the critical property, sequence, observed or inferred outcome and any unresolved evidence gap, even when no defect is found. Apply the same scope and evidence filters as other dimensions. Report material unverified paths as review limitations.

### Step 5: Map Dependencies and Recheck Responsibility and Timing

The main agent consolidates candidates, merges findings with a common root cause, and checks the following for each one. Verification may be delegated to other agents, but the main agent must apply the same criteria in the final selection. Neither an earlier conclusion nor agreement among multiple agents is evidence by itself.

The main agent groups the full diff by behavior, including changes with no reported defects, earlier fixes and tests. Build a dependency tree rooted in the acceptance goal from Step 3. Include both implemented changes and proposed remedies. Give distinct confirmed goals separate roots and evaluate shared dependencies once. A sentence suffices for a simple change.

- **Prove necessity.** For every required edge, name the change removed, the triggering input and the acceptance criterion or constraint that would fail. Call relationships, shared files, sunk effort and PR numbers alone cannot establish prerequisites.
- **Remove each branch in turn.** Consider reverting the branch and its exclusive remedies while preserving shared capabilities and required tests. Can the remainder ship independently? If so, split out work with independent value and omit repairs needed only by the removed implementation. Verify that all proposed removals also work together.
- **Trace cascading fixes.** If a remedy adds state, retries or compatibility branches, return to the earliest optional choice. Compare removal and replacement with further repairs. Keep blockers active while the risky code remains.
- **Check delivery order.** For related PRs, assess this PR alone, the related change alone and the combined behavior in the proposed order. Require a prerequisite only when the current PR cannot safely meet acceptance on its own and narrowing cannot remove that dependency. Identify untested combinations as inferences.

Independently assess each candidate before adopting any proposed remedy or priority.

1. **Validity**: Re-read the code and necessary context. Verify the requirement basis, reachable trigger conditions, actual consequences, and whether upstream guarantees or downstream handling already address the issue.
2. **Responsibility.** Compare the same input and initial state at the merge base and HEAD. Record previous behavior → current behavior → incremental harm, in time order for state changes. For an existing defect, identify newly reachable paths, affected users or consequences. If exposure is unchanged, name the acceptance criterion that would fail without a fix. If neither applies, classify it as unrelated. Flag missing evidence as an open question. Separate the regression from the underlying historical defect.
3. **Confidence**: Score the strength of evidence that the issue is valid (0–100). Do not mix severity, frequency, or merge-blocking status into this score.
4. **Timing**: Decide independently whether action is required before merge. Violations of this PR's acceptance requirements, compatibility commitments (with their source), necessary security or data constraints, and regressions in key functionality generally require action first. Rare but severe issues cannot be deferred solely because of low frequency. A deferral recommendation must explain the limits of the impact, temporary restrictions or mitigations, and why the PR's necessary constraints remain satisfied. Explicitly state when risk acceptance by a responsible owner is required but has not yet been confirmed.
5. **Fix boundaries**: The proposal must address the proven issue without adding unrelated refactoring, features, or general-purpose frameworks. Compare reusing existing guarantees, a local fix, and adjusting or narrowing the current implementation. If a larger change is truly necessary, explain why smaller options are insufficient; do not mechanically minimize changed lines. A proposal must not preserve a proven defective behavior in the name of "behavioral consistency"; when proposing a compatibility branch, dual path, or migration switch, it must first read and apply the [Compatibility Gate](references/compatibility-gate.md) and state the conclusion, where the cost lands, and the migration or removal conditions. "There are downstream dependents" alone does not justify compatibility.

**Shared Confidence Rubric (provide verbatim when delegating):**

- **0**: Contradicted by evidence, or does not withstand light scrutiny.
- **25**: Speculative; key trigger conditions, expected behavior, or consequences lack evidence.
- **50**: Some evidence exists, but a key premise that could change the conclusion remains unverified.
- **75**: Requirements or contracts, reachable paths, and incorrect consequences have clear evidence. Major counterarguments have been checked, providing sufficient support that the issue is valid.
- **100**: A complete, directly verifiable evidence chain exists, or the issue reproduces consistently under matching conditions. No key doubts about validity remain.

High confidence does not mean the issue is severe, frequent, or the current PR's responsibility. For project guideline issues, recheck the specific provision and its scope. For test gaps, score the evidence that a concrete risk or testing requirement lacks coverage, not a hypothetical runtime failure.

### Step 6: Filter Findings, Compare Options and Classify Comments

A formal finding must meet all of these conditions: expected behavior has a basis; the issue is introduced or amplified by this PR, or its resolution is a necessary dependency; trigger conditions and impact have evidence; confidence is >= 70; and no exclusion applies. Scope filtering takes precedence over scores. Do not retain out-of-scope issues because they score highly. A candidate asking to preserve old behavior or add a pass-through branch must have a conclusion from the [Compatibility Gate](references/compatibility-gate.md); without one it is an unverified compatibility claim and does not become a formal finding.

- **Formal findings** — Decide timing and delivery separately. Apply the prerequisite test in Step 5 before requiring another PR to land first. State merge order and how to verify that the blocker is cleared. Opening an issue alone does not clear a blocker.
- **Open questions**: Keep only key uncertainties that affect the current judgment. Explain what evidence is missing, how to confirm it, and which conclusion it affects. Do not move every low-confidence guess here or demand code changes as though these were confirmed defects.
- **Out-of-scope items**: Omit by default. Only when requested by the user or genuinely worth mentioning, place them in a separate "Out-of-Scope Notes (Not Required Fixes for This PR)" section. Do not mix them into formal findings, issue counts, or merge blockers. A serious unrelated pre-existing issue may warrant a risk note, but must not be attributed to this PR.

#### Compare remedies

For comments proposing behavior changes or bug fixes, the lead agent weighs the trade-offs once per root cause after consolidation. One sentence suffices for simple cases.

- **Likelihood and severity**. Explain how common the trigger is in actual use and cite the evidence. When frequency is unknown, describe the known conditions and state the uncertainty. Never infer production frequency from test reproducibility. For security issues, consider who can deliberately trigger the failure. Assess harm given existing safeguards, affected parties, duration and recovery effort.
- **Benefits and costs**. Compare each remedy with leaving the behavior unchanged. Identify the harm avoided and residual risk. Separate one-time development and testing costs from recurring runtime and maintenance costs. Identify who pays, on which paths and how often. For example, an extra remote read on every reconciliation to avoid an occasional idempotent retry warrants checking latency and throttling under normal load.
- **Effects on other scenarios**. If a remedy changes a shared path or wait condition or adds long-lived state, trace a scenario that should remain unaffected before and after the fix. Reject a remedy whose costs outweigh its benefits while preserving the finding's independent assessment. Retain current behavior and omit a low-value suggestion as [Drop] only when required constraints hold and no further risk acceptance is needed.

Score only remedies within this PR’s responsibility. For each formal finding, first consider withdrawing or narrowing the change. Then consider a local fix, a prerequisite PR or a later issue. Score each viable option with a short rationale. One sufficient option is enough for simple cases. Confidence measures evidence only.

| Score | Benefit given impact and exposure | Cost including tests, maintenance and regression risk |
|---|---|---|
| 1 | Small polish | Simple local edit |
| 2 | Better diagnostics or maintenance | Single module and tests |
| 3 | Reachable edge failure or missed test regression prevented | Coordinated logic and test changes |
| 4 | Important function restored | Cross-module changes or persistent state |
| 5 | Outage, data loss or core goal failure prevented | Architecture, public contract or long-term compatibility changes |

Decide the delivery boundary first. Use benefit and cost to compare remedies that satisfy the same constraints. Scores cannot determine ownership, merge order or blocking status. Split out independent improvements by default, even cheap ones. Resolve critical regressions, acceptance failures and material security or data risks before merge regardless of cost.

#### Final review before reporting

- Choose one label per item. **[Challenge]** raises an evidence-backed concern about the goal or architectural premise and identifies what would change the conclusion. **[Must]** requires eliminating a blocker before merge, including by reverting the relevant change. **[Narrow]** recommends removing an optional branch, listing dependent changes that can go with it and acceptance checks to retain. **[Follow-up]** identifies independent work worth pursuing and explains why deferral is safe. **[Drop]** is internal only. Omit low-value and duplicate suggestions and roll derivative work into the parent removal.
- Report direction and narrowing proposals separately. A smaller alternative alone establishes no defect. Use [Must] for confirmed blockers and explain any change of direction or removal there to avoid double counting. Retain blockers pending any required risk acceptance. Omit routine polish by default.
- A valuable independent risk may warrant a suggested comment such as “[Follow-up] This predates the PR. The change neither increases exposure nor depends on a fix. Please track … in a separate issue. This does not block the PR.” Give the concrete impact. Omit low-value observations. When authorized to post, preserve the classification and follow the repository’s language rules.
- Each round, compare the combined proposals and earlier fixes with the original scope. Merge overlapping remedies. Check the cumulative state, dependencies, compatibility branches and test burden. If the combined work expands scope, reconsider narrowing the change and say what stays and what moves out.

If there are no formal findings, report that no issues meeting the reporting criteria were found within the completed review scope. Retain any review limitations or key open questions; do not conclude from this alone that the PR is safe to merge.

### Step 7: Generate Report

Start with the validity of the goal, minimum deliverable and review limitations. Both report variants may include [Challenge] and [Narrow] recommendations, including justified splits when no defects were found. For complex dependencies, show a short tree identifying what stays, what moves out, prerequisites and verification. Present formal findings next and summarize independent follow-ups last. Include only completed checks. Mark project guideline checks as inapplicable when no guidelines apply. Include open questions and out-of-scope notes as needed. Omit empty sections.

---

## Code Review

**Branch:** `{branch}` -> `{base}`
**Files Changed:** {count} files (+{added}/-{removed} lines)

### Formal Findings for This PR

{Include only issues that pass every filter in Step 6:}

**{N}. [{Label}] {Brief description}** (Confidence: {score})

- **Location:** `{file}:{line_start}-{line_end}`; prefer the change that causes the issue, adding evidence locations in unchanged code where needed
- **Requirement or Constraint Basis:** {References to requirements, contracts, or project guideline files and specific provisions}
- **Relationship to This PR:** {Responsibility category; which change causes what behavior difference, or creates which necessary dependency}
- **Details and Impact:** {Trigger conditions, actual versus expected results, and impact scope; distinguish static reasoning from actual verification}
- **Trade-offs** {For behavior changes or bug fixes, summarize likelihood, severity, actual benefit and major costs or side effects. May be folded into the impact and options rationale.}
- **Decision** {Blocking status, current PR / prerequisite PR / later issue, rationale and any required risk acceptance}
- **Options** {Remedy, benefit B/5, cost C/5, difference and rationale. Include alternatives when material.}

```{language}
{Relevant code snippet}
```

**Suggested Fix:** {A fix that satisfies current constraints, its boundaries, and rationale; justify any larger changes}

```{language}
{Provide a fix example when useful; do not present one implementation as the only acceptable option}
```

**Compatibility Trade-off:** {Conclusion (no compatibility / time-boxed / permanent) and its basis; scale of impact, cost of rejection, alternatives, and where the cost lands; time-boxed compatibility must state the migration method and removal condition; write "None" when no compatibility is involved}

**Verification:** {Specific behavior or test scenarios to verify; explicitly mark verification that has not been performed}

Count blockers and deferrable formal findings separately. Exclude direction discussions, optional scope reductions, open questions and unrelated historical defects from defect counts.

---

If there are no formal findings, use this format:

---

## Code Review

**Branch:** `{branch}` -> `{base}`
**Files Changed:** {count} files

No issues within this PR's responsibility met the reporting criteria in the completed review scope. This does not replace CI or establish that key open questions have been resolved. Checks completed (retain only those actually performed):

- Project guideline compliance (mark as not applicable if no guidelines apply)
- Logic bugs and edge cases
- Failure modes (error handling, async rejections)
- Test coverage gaps
- State transitions and interactions (only when performed, briefly name the sequence checked)
- Changes inconsistent with historical context
- Consistency with related code
- Code comment compliance

**Review Limitations:** {Incomplete checks, reasons, and their impact on the conclusion; omit if all checks were completed}

---

## False Positives to Ignore

These should not enter the formal findings list (also provide this list to delegated reviewers):

- Unrelated pre-existing issues: this PR neither introduces them, makes them reachable, nor amplifies their impact, and does not depend on their resolution
- Something that looks like a bug but isn't
- Issues linters/typecheckers/compilers catch (formatting, types, imports)
- General code quality issues unless explicitly required by applicable project guidelines
- Issues covered by project guidelines but suppressed by lint ignore comments
- Intentional functionality changes that satisfy confirmed goals and necessary constraints; intent does not exempt changes from committed compatibility contracts, security, or data constraints
- Compatibility demands for historical behavior with no demonstrable dependents: asking to preserve old behavior that conflicts with this change without naming a caller, contract, or data dependency
- Defensive checks added for unreachable scenarios: the input cannot be reached from an external entry point or a supported caller, and no contract requires covering it
- Compatibility options that fail the trade-off: the dependency is real, but the affected scale is small, rejection is cheap, or cheaper alternatives such as data migration or downstream fixes exist
- Passing through objects split by timestamp, version, or source field: it binds validation to immutable data attributes and makes the branch permanent, and is rejected unless rejection causes irreversible loss
- Issues noticed while reading related code without a proven causal relationship or necessary dependency to this PR
- New feature demands beyond the confirmed support scope, unrelated refactoring, or generalization suggestions
- Pure style nitpicks unrelated to correctness

## Candidates That Deserve Close Examination

Do not skip these cases because they seem minor. They must still meet responsibility, evidence, and confidence requirements; do not report them without passing Step 6:

- Missing error handling for async operations (unhandled promise rejections can crash Node.js)
- Missing edge case handling in parsing/validation code
- Incorrect capture group usage in regex
- Test coverage gaps for new code paths
- Potential null/undefined access without guards (only when the input can be reached from an external entry point or a supported caller; do not demand guards for unreachable scenarios)
- Resource leaks on error paths

## Scope Judgment Examples

| Scenario | Treatment |
| --- | --- |
| An upstream fix would eliminate the trigger for a workaround | [Challenge] Verify the versions and entry points covered by the upstream fix. Assess any remaining need for supported older callers separately. |
| The goal is to stop a stale DELETE from deleting a same-name replacement. The patch also changes group rebuild ordering. | [Narrow] Keep UID preconditions, delete result handling and the same-name replacement test. If acceptance still passes without group ordering, review ordering and its retries separately. |
| An architectural change preserves instance identity. An old defect remains reachable under the same configuration. | More intended rebuilds alone do not prove more failures. Let the architecture land first if the defect stays unchanged and acceptance holds. Eliminate any new path that can delete a replacement instance before merge. |
| A dangling port reference was already possible. In-place updates now delete the only serving instance first, causing downtime. | [Must] Narrow the change to remove the new deletion path (outage prevention 5, single-module fix 2, difference +3) and verify the same input preserves the UID. Track general reference validation as a separate [Follow-up] across creation paths. |
| This PR promises only JSON support; a suggestion asks for YAML support | An out-of-scope requirement; do not report it as a defect or demand its implementation. Reassess if an existing contract promises YAML |
| A new caller passes `null`, causing an unchanged function to crash | If the path is reachable and violates a contract, this is the PR's responsibility; point to the new call and cite evidence from the existing function |
| Reading a neighboring module reveals an old resource leak; this PR does not change its reachability or impact and does not depend on fixing it | Exclude from formal findings; add a separate out-of-scope risk note only if warranted |
| A new feature depends on an existing parser that cannot handle valid input promised by this PR | Include once the necessary dependency is proven; compare fixing the parser with adjusting the current implementation, without demanding fixes for every old parser issue |
| An internal function lacks duplicate validation, but all reachable entry points already provide reliable guarantees | Missing local validation alone is not a defect; reassess if a bypass or state change invalidates the guarantee |
| A new critical branch lacks tests, while the module also has many historically untested branches | Explain the concrete risk or testing requirement for the new scenario; do not demand coverage of all historical branches |
| An out-of-scope format can reach a public entry point and trigger an authorization violation or data corruption introduced by this PR | Do not dismiss the security risk because the format is unsupported; verify the entry point and impact. A fix may reject the input safely rather than support the format |
| A new validation rejects historical invalid inputs that were never blocked before; a finding asks to keep an allow-through branch for them | Prove and weigh first; when there is no dependency, the scale is small with cheap rejection, or data migration can resolve it, reject under the same rule |
| Old behavior has downstream callers or published data depending on it | The dependency is real, but still compare scale, cost of rejection, and alternatives; a time-boxed conclusion must state the migration plan and removal condition |
| Passing through objects split by timestamp or version (for example, only records before a given date) | High cost and almost impossible to exit; unless rejection causes irreversible loss, fix the data or downstream first instead of branching inside validation |

## Notes

- Do not check build results or attempt to build/typecheck - assume CI handles this
- Use git commands to examine changes, not GitHub API
- Make a todo list first; use a text checklist if no task-management tool is available
- Cite and link each issue; when relying on project guidelines, cite the relevant file and specific provision
- Focus on actionable issues that genuinely improve code quality
- For complex logic (regex, parsers, state machines): DO perform deep semantic analysis
- When uncertain about error handling or edge cases, collect the concern as a candidate and verify it first. Apply responsibility and evidence filters to the final report; do not expand the author's responsibility in the name of accepting false positives
- By default, this skill delivers only review analysis and recommendations. Code changes, commits, posting comments, or creating issues require separate authorization
- Reference: [Google's Code Review Guidelines](https://google.github.io/eng-practices/review/reviewer/looking-for.html)

## Git Commands Reference

```bash
# Get current branch
git branch --show-current

# Get base branch
git symbolic-ref refs/remotes/origin/HEAD 2>/dev/null | sed 's@^refs/remotes/origin/@@' || echo "main"

# Get diff against base
git diff origin/main...HEAD

# Get changed files
git diff --name-only origin/main...HEAD

# Get diff stats
git diff --stat origin/main...HEAD

# Get commit log for branch
git log --oneline $(git merge-base HEAD origin/main)..HEAD

# Get git blame for a file
git blame {file}

# Get history for a file
git log --oneline -10 -- {file}
```

## Invocation Examples

This skill activates for:

- "Review my changes"
- "Code review before PR"
- "Check my branch for issues"
- "Review this before I open a PR"
- "Pre-PR review"
