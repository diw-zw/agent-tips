---
name: code-review
description: Review changes on the current branch against the base branch for a pre-PR check or independent code review. Assess defects, responsibility for changes and engineering trade-offs of fixes. Exclude standalone analysis of existing review comments and iterative review-and-fix workflows.
---

# Code Review Skill

Review code changes on a local branch before opening a PR. Review seven core dimensions and activate an independent eighth dimension when state transitions or interactions affect correctness, verify how each issue relates to the current changes, and then filter by confidence. No specific vendor or model is required.

**Philosophy** — Search broadly, establish responsibility with evidence and validate the direction first. Aim for the smallest independently shippable behavior that satisfies acceptance and safety constraints. Architectural changes can land before independent fixes. Apply the same necessity test to existing changes and proposed fixes.

## Review Scope and Responsibility

Read beyond the diff as needed. Determine responsibility from behavior changes and necessary dependencies.
Judge separately whether the issue is valid, whether this PR is responsible and whether it must be addressed before merge.

Compare behavior before and after the change to classify each candidate.

- **Introduced by this PR** — New or changed behavior violates confirmed requirements, contracts or necessary constraints.
- **Amplified by this PR** — The change makes an existing issue reachable or increases its likelihood, scope or severity.
- **Necessary dependency** — The PR cannot achieve its goal without resolving an existing issue. Prove the dependency and consider whether changing the implementation could avoid it.
- **Out of scope** — Exclude issues this PR neither introduces nor amplifies and whose resolution it does not require.
- **Pending confirmation** — When requirements or causal evidence are insufficient, raise the question only if it affects the review conclusion.

Changed lines, severity and confidence cannot substitute for assessing responsibility.

### Proving and Weighing Compatibility Requirements

An existing dependency alone does not justify compatibility. Before recommending that a change preserve old behavior, relax validation or add a compatibility branch, use the [Compatibility Gate](references/compatibility-gate.md) to verify the dependency and weigh the scale of impact, cost of rejection, alternatives and long-term maintenance costs.

Exclude compatibility proposals from formal findings unless both the evidence and the trade-offs justify them.

## Review Process

Follow these steps precisely:

### Step 1: Confirm the Review Scope

Follow the user's specified review scope. By default, review the current branch against the base branch, including uncommitted changes.

If there are no changes to review, explain why and stop.

### Step 2: Gather Applicable Project Guidelines

Find the project guidelines that apply to the changed files, including `AGENTS.md`, `CONTRIBUTING.md` and any coding or review conventions the project explicitly specifies.

Apply only relevant rules. For each guideline violation, cite the specific file and provision. Do not treat personal preferences as project requirements. Use rules specific to other tools only when the project or current environment explicitly makes them applicable.

### Step 3: Validate the Goal and Define the Minimum Deliverable

Confirm the actual base branch and record the base, head and merge-base commits. Read the changes and commit history within the scope defined in Step 1. The default scope includes staged and unstaged changes as well as new untracked files.

**Validate the goal**

Identify who is affected, under what conditions and what observable benefit the change provides. Compare leaving things unchanged, fixing the root cause and adopting the proposed solution. Would the need remain if an upstream defect or misplaced responsibility were corrected? Unshipped upstream plans alone cannot establish that the current work is unnecessary. If a smaller alternative falls short, explain which requirement it misses.

Question the direction only when evidence challenges the need, architectural assumptions or feasibility. While a premise remains unresolved, continue independent checks and defer recommendations that depend on it.

**Define the minimum deliverable**

The lead agent gives all reviewers the same scope statement covering the following points.

- Acceptance goals and their basis, including what should change, what should stay the same and explicit non-goals.
- Supported usage, compatibility commitments, security and data constraints, and their sources.
- Key call paths, behavior changes and applicable project guidelines.
- Required conditions for key behaviors and counterexamples that would disprove the assessment.
- Confirmed facts, inferences and assumptions awaiting confirmation.

Do not invent product requirements. Neither existing behavior nor missing tests alone establish a requirement. Treat compatibility commitments without a known source as open questions, not constraints. If requirements are unclear, continue independent checks and raise only ambiguities that affect the conclusion.

Assess shared paths separately by policy or caller. In later rounds, revise the scope only when evidence about requirements or contracts changes, and record why. Do not treat incidental changes in the patch as new goals.

**Decide whether to enable Dimension 8**

Enable it when repeated execution, delayed observation, retries, recovery or shared state could affect correctness or the progress of other operations. Asynchronous or stateful code alone is insufficient. Reassess when new evidence emerges.

### Step 4: Review All Applicable Dimensions

Review Dimensions 1–7 every time. Enable Dimension 8 when the conditions in Step 3 apply.

Assign one independent agent per applicable dimension. Run agents in parallel or in batches when concurrency is limited. Give all agents the same review baseline, scope statement, project guidelines, responsibility categories, scoring criteria, exclusion rules and limits on proposed fixes. Each agent focuses on its assigned dimension without expanding the PR's goals.

For each candidate finding, provide the following evidence and recommendations.

- Expected behavior and its basis.
- Trigger conditions, actual consequences, scope of impact and code location. Distinguish static reasoning from observed results.
- The causal link to this change and a comparison with the baseline.
- Which acceptance criteria would fail if the change were withdrawn or the fix deferred. Flag separable changes even when correctly implemented.
- A viable fix and verification method, stating whether the fix goes beyond this PR's goals.

Return an empty list when there are no findings. Do not invent suggestions to meet a quota. Report incomplete checks separately.

After consolidating findings with a common root cause, the lead agent reassesses responsibility, confidence, timing, compatibility and the engineering trade-offs of proposed fixes.

**Dimension 1: Project Guideline Compliance**

Check changes against the guidelines identified in Step 2. Do not report requirements limited to development or other workflows as code defects. If none apply, mark this dimension inapplicable and continue with the others.

**Dimension 2: Multi-Depth Bug Scan**

Read each changed file in full. Follow calls into the implementations needed to verify behavior, including unchanged code.

- **Execution paths**. Check spelling, variable names, missing returns and copy errors. Trace concrete inputs through branches and loops, considering failure at each step.
- **Signals across calls**. Verify return and error conventions. Trace ignored failures such as asynchronous `false` or `null` results, events without listeners and unawaited promises. Check operation completion and state propagation separately for premature reads.
- **Input coverage**. Derive the full set of required inputs from contracts, real entry points and runtime conditions. Include types, events, status codes, format variants and applicable empty, singleton, boundary and malformed inputs. Compare each required case with actual branches to identify completely missing handling. Rejection may satisfy the contract. Flag a missing guard only when a contract or required security constraint demands handling the input. Even for unsupported inputs, check whether attackers can cross trust boundaries or violate required constraints through real entry points. Apply the [Compatibility Gate](references/compatibility-gate.md) when adding validation, expanding input boundaries or preserving old behavior.
- **Guards and filters**. Check the full value range under the language's type and truthiness rules for both false acceptance and false rejection. In JavaScript, `typeof x === 'object'` also accepts `null` and arrays, while `if (!value) return` can reject valid zeros and empty strings. For each changed guard, filter or early return, trace a blocked case and a similar case that should proceed. Check whether the condition proves the business fact. For example, does a matching version establish that a member should remain?
- **Refactoring regressions**. When restructuring code, including splitting components, extracting functions or moving call sites, compare explicit non-default values such as properties, configuration settings, thresholds, timeouts and limits against the baseline. Verify that omissions or resets were intentional.

**Dimension 3: Historical Context Analysis**

Use `git blame` and the history of changed code to understand earlier patterns and their purpose. Check for broken constraints, new defects and regressions.

**Dimension 4: Related Code Review**

Read affected files and compare peer implementations. Report differences only when they affect the behavior under review or violate applicable rules. Exclude unrelated historical cleanup.

**Dimension 5: Code Comment Compliance**

Check changes against guidance in comments and documentation in modified files. Include existing TODOs and FIXMEs only when their relevance to this goal or behavior change is demonstrated.

**Dimension 6: Failure Mode and Execution Scope Analysis**

- **Failure paths**. Construct inputs or execution conditions that challenge the implementation’s assumptions. Consider asynchronous rejection, timeouts, network failures, unexpected responses or parsing errors including malformed and truncated inputs. Check error handling and resource cleanup.
- **Irreversible or externally visible operations**. Verify prerequisites before the first irreversible action. Trace reachable partial success, rejected requests and lost responses. Distinguish attempted, accepted and observed complete. Check persisted state, events and retry decisions against actual outcomes.
- **Execution scope**. Verify callers, timing, frequency and cleanup. Check whether code that assumes it runs only once can actually run repeatedly. Check whether imports, construction, rendering (including server-side), loops or callbacks trigger expensive work, I/O, global registration, background tasks, subscriptions or timers too early, repeatedly or outside the intended scope.

**Dimension 7: Test Coverage Gaps**

Limit review to new or changed behavior, required contracts and regression risks. Verify that tests reach the target path and cover error paths, boundaries and required parser or regex input variants. For changed conditions, check both true and false outcomes. For multi-way branches, check every case required by the contract. Identify the missing scenario and risk or test requirement. Avoid unrelated historical coverage demands and do not infer a runtime defect from missing tests.

For critical regression tests, identify which assertion should fail if a specific behavior is removed. Check for false passes from alternate paths, unrealistic data, mocks or skipped steps. Suggest a counterexample when useful. Distinguish static reasoning from observed results and claim execution only with evidence.

**Dimension 8: State Transition and Interaction Analysis (conditional)**

Start at real entry points and prioritize high-risk interactions involving shared objects or competing operations. Trace how one operation changes another's inputs, conditions, order or progress without enumerating all combinations. Distinguish observed, persisted, in-memory and external state. Introduce reachable changes between steps, such as a state change or restart after partial success. If a retry relies on a member remaining visible, check whether cleanup could remove it first. Check safety and progress across executions until completion, a justified wait with a wake-up path or a concrete failure.

Add these checks only if the change can introduce or extend a wait.

- Compare with the baseline to locate the condition, early return, backoff or retry responsible. Try reaching the same state through a different event. Follow return values to callers and assess separately whether each skipped responsibility must wait. For example, waiting for an old member to exit may block creation of its replacement while updates already underway on other members must still finish.
- Where operations can overlap, start one before triggering the wait and sustain the condition for a realistic duration. Before release, compare both versions for prohibited actions, timely independent progress, which conditions retries encounter again and whether they push back earlier deadlines. Then check recovery after release.
- Record each critical operation, whether and why it should wait, expected versus observed or inferred results before release, and evidence or gaps. Scheduled retries or eventual success do not prove progress during the wait.

Apply the common scope and evidence rules. Even with no findings, return key constraints, execution sequences, observed or inferred results and evidence gaps to the lead agent. List material unverified paths as review limitations.

### Step 5: Map Dependencies and Recheck Responsibility and Timing

The lead agent consolidates root causes and independently applies the same criteria to make the final selection, even when rechecks are delegated. Assess each finding before considering proposed fixes or priorities. Prior conclusions and reviewer agreement do not count as evidence.

**Verify delivery dependencies**

Group the full change by behavior, including correct changes, earlier fixes and tests. Map existing changes and proposed fixes to each acceptance goal from Step 3. Analyze shared dependencies once. A sentence suffices for simple cases.

- **Necessity**. Identify what removal, under which input, breaks which acceptance criterion or constraint. Calls, file proximity, code volume and PR numbers cannot establish dependencies alone.
- **Separation**. Retain shared capabilities and essential tests. Model removing each optional branch with its dedicated fixes, then all removals together. Recommend splitting independent work and dropping redundant patches only if the remainder can ship independently.
- **Fix chains**. When fixes add state, retries or compatibility branches, return to the earliest optional choice and compare withdrawal, replacement and further repair. Keep blockers while the risk remains.
- **Order**. Assess this PR alone, the related PR first and both together. Mark unverified outcomes as inferred. Require a prerequisite PR only when this PR cannot safely meet acceptance criteria alone and narrowing cannot avoid the dependency.

**Recheck each candidate**

1. **Validity**. Reread relevant code. Verify requirements, reachability, consequences and whether upstream guarantees or downstream handling resolve the issue. Recheck cited rules and their scope.
2. **Responsibility**. Compare the baseline and the version scoped in Step 1 with identical inputs and initial state. Use HEAD as an intermediate comparison for uncommitted work. Trace previous behavior → current behavior → added harm chronologically. Separate historical causes from newly exposed paths, affected parties or harm. Without an increase, prove necessity or classify as unrelated. Flag insufficient evidence as pending.
3. **Confidence**. Score only evidence of validity, independently of frequency, severity, ownership and blocking status. For test gaps, score evidence that a specific risk or requirement lacks coverage.
4. **Timing**. Resolve acceptance failures, critical regressions, broken compatibility commitments (cite sources) and material security or data risks before merge, even if rare or expensive. Justify deferral with impact limits, mitigations and how required constraints still hold. Keep blockers until any required owner acceptance is confirmed.
5. **Fix boundaries**. Consider withdrawal or narrowing first, then existing guarantees, local fixes or replacement. Resolve the proven issue without unrelated changes. Justify large changes by explaining where smaller options fail. Line count alone cannot decide. Do not preserve known defects for consistency.

**Confidence scale (share verbatim when delegating)**

- **0** Refuted or fails basic scrutiny.
- **25** Speculative trigger, expectation or consequence.
- **50** Partial evidence with an unresolved premise that could change the conclusion.
- **75** Clear requirement or contract, reachable path and harm. Main counterevidence checked.
- **100** Complete verifiable evidence or stable reproduction under matching conditions, with no material doubts.

### Step 6: Filter Findings, Compare Options and Classify Comments

Check scope before score. Formal findings require introduction, amplification or necessary dependency, evidence of expected behavior, trigger and impact, confidence ≥ 70 and no exclusion. Apply the [Compatibility Gate](references/compatibility-gate.md) before retaining old behavior, relaxing validation or proposing dual paths or migration switches. Exclude compatibility claims without a verified outcome.

#### Compare remedies

For behavior changes and bug fixes, the lead agent weighs trade-offs once per root cause. A sentence suffices for simple cases.

- **Likelihood and severity**. Describe real triggers, frequency and evidence. State unknown frequency explicitly. Never extrapolate production frequency from test reproducibility. For security issues, check who can trigger them deliberately. Assess harm given safeguards, affected parties, duration and recovery effort.
- **Benefits and costs**. Compare with leaving behavior unchanged. Identify avoided harm and residual risk. Separate development and testing costs from recurring runtime and maintenance costs. Identify who pays, on which paths and how often. For example, an extra remote read on every reconciliation to avoid occasional idempotent retries warrants checking normal-load latency and throttling.
- **Side effects**. For shared paths, waits or long-lived state, trace a scenario that should remain unaffected before and after the fix. Reject a remedy whose costs outweigh benefits without dismissing the finding. Keep current behavior and omit a low-value suggestion only if constraints hold and no further risk acceptance is needed.

Define the delivery scope first. Score only viable in-scope options satisfying the same constraints and justify each. One sufficient option is enough for simple cases. Score differences cannot determine ownership, order or blocking status. Low implementation cost never expands PR responsibility. Split out independent improvements by default.

| Score | Benefit given impact and exposure | Cost including tests, maintenance and regression risk |
|---|---|---|
| 1 | Small polish | Simple local edit |
| 2 | Better diagnostics or maintenance | Single module and tests |
| 3 | Reachable edge failure or missed test regression prevented | Coordinated logic and test changes |
| 4 | Important function restored | Cross-module changes or persistent state |
| 5 | Outage, data loss or core goal failure prevented | Architecture, public contract or long-term compatibility changes |

#### Final review before reporting

Choose one label per item.

- **[Must]** Proven blocker. Consider withdrawal first. Include any direction or narrowing advice here. Prerequisite PRs must pass Step 5. Specify merge order and how to verify resolution. Filing an issue alone never clears a blocker.
- **[Challenge]** Evidence undermines the goal or architectural premise. State what evidence would change the judgment.
- **[Narrow]** Identify optional branches, dependent changes removable with them and retained acceptance criteria. A smaller option alone does not prove a defect.
- **[Follow-up]** Independently valuable work safe to defer. Explain why it does not block.
- **[Drop]** Internal only. Omit polish, low-value or duplicate suggestions and those made obsolete by withdrawing a parent branch.

Before each summary, compare earlier changes and current recommendations with the original scope. Combine shared fixes and assess cumulative state, dependencies, compatibility branches and testing burden. If scope grows, revisit narrowing and specify what stays and what splits out.

### Step 7: Generate Report

Open with “Code Review”, branch, base, scope, file count and lines added and removed. Summarize goal validity, minimum deliverable and limitations (incomplete checks, reasons and impact). List only completed checks, marking inapplicable guidelines accordingly. Summarize sequences checked under Dimension 8 when applicable. Omit empty sections.

1. List [Challenge] and [Narrow] separately, even without formal findings. For complex dependencies, show a short tree with retained, separate and prerequisite work and verification.
2. Use the format below for formal findings. Count blocking and deferrable findings separately. If none qualify, say so within the completed scope. Retain limitations and key questions. This does not replace CI or establish merge safety.
3. Include only questions affecting the conclusion. Identify missing evidence, how to verify it and the decision affected. Never treat open questions as confirmed defects requiring author changes.
4. Summarize independent follow-ups. Separate out-of-scope reminders only when requested or materially useful. Explain consequences and why this PR is unrelated. Suggest separate tracking when useful. Exclude direction, optional narrowing, questions and unrelated historical issues from defect and blocker counts.

**{N}. [{Label}] {Summary} (confidence {score})**

- **Evidence**. Link the causal `file:lines` and specific requirements, contracts or guideline provisions. Include unchanged locations and relevant snippets as needed. State responsibility, trigger, expected versus actual behavior and impact. Separate inference and observation.
- **Decision**. Give blocking status, delivery location (current PR, prerequisite PR or later issue), reasons and risk acceptance status.
- **Remedy**. Specify scope, benefit B/5, cost C/5, difference and rationale. For changed behavior or bug fixes, include likelihood, severity, actual benefits and material side effects. Include alternatives or examples when useful without prescribing a single implementation.
- **Compatibility**. Write “none” if inapplicable. Otherwise give dependents, commitment source, scale, rejection cost, alternatives, cost location and outcome (none, time-boxed or permanent). For temporary support include migration, owner and exit criteria.
- **Verification**. Specify behaviors or test cases and mark unexecuted checks.

## False Positives to Ignore

Share these exclusions when delegating.

- Unrelated historical issues, out-of-scope features, unrelated refactoring or generalization. Intentional changes meeting goals and constraints are valid, but intent cannot waive compatibility, security or data obligations.
- Pure style, general quality preferences without applicable rules, tool-detectable formatting, type or import issues and corresponding checks explicitly disabled by lint directives.
- Guards for unreachable inputs without contractual obligations. Exclude compatibility proposals without dependency evidence or that fail the compatibility assessment. Never reject compatibility on scale alone. Weigh the consequences of rejection, recoverability and alternatives. Reject exemptions by time, version or origin by default. Exceptions must meet the gate’s permanent compatibility criteria.

## Candidates That Deserve Close Examination

Check unhandled async errors, parsing and validation boundaries, regex capture groups, reachable null or undefined access, resource leaks on failure and test gaps on new paths. Collect uncertainties as candidates and apply Step 6 without expanding author responsibility.

## Scope Judgment Examples

- **[Challenge]** An upstream fix may eliminate a workaround. Verify shipped versions and entry points. Assess remaining supported legacy paths separately.
- **[Narrow]** To prevent stale DELETE requests removing a replacement Pod with the same name, keep UID preconditions, deletion result handling and replacement tests. Separate group ordering and retries if acceptance still holds without them.
- **[Must]** A port reference could already fail, but an in-place update now deletes the only serving instance. Withdraw that path and verify UID retention for identical inputs (outage avoidance 5, single-module fix 2, difference +3). Track general validation separately.
- More rebuilds alone do not prove more failures. Architecture can land first if existing risks have not increased and acceptance holds. Resolve any new path that deletes replacement instances first.
- A new caller passes `null` and crashes an unchanged function. If reachable and contrary to contract, attribute the failure to the new call and cite the old function as evidence.
- A legacy parser rejects newly promised input. Compare parser repair with caller changes and scope work to the proven dependency.
- Avoid duplicate validation when all entry points enforce the guarantee. Check bypasses and intervening state changes. Safely reject unsupported formats that could trigger unauthorized access or data corruption.

## Notes

- Start with a task list, using text if needed. Use local Git, not the GitHub API. Leave building and type checking to CI and do not inspect build results.
- Analyze regex, parser and state machine semantics in depth. Keep recommendations actionable.
- Default to analysis and recommendations only. Code changes, commits, posting comments and creating issues require separate authorization. When authorized to post, retain these labels and follow repository language rules.
- See [Google's Code Review Guidelines](https://google.github.io/eng-practices/review/reviewer/looking-for.html).

## Git Commands Reference

Replace `origin/main` with the actual base branch. Follow Step 1 for scope. Read untracked files separately when included, as the working tree diff omits them.

```bash
git branch --show-current
git symbolic-ref --short refs/remotes/origin/HEAD
base=$(git merge-base HEAD origin/main)
git log --oneline "$base"..HEAD
git diff "$base" HEAD
git diff --stat "$base" HEAD
git diff --name-only "$base" HEAD

# Only when uncommitted changes are in scope
git diff --cached
git diff
git ls-files --others --exclude-standard
git diff "$base"

# Historical context
git blame -- {file}
git log --oneline -10 -- {file}
```
