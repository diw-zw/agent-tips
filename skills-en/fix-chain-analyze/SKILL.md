---
name: fix-chain-analyze
description: Analyzes causal chains across multiple rounds of PR fixes, assesses complexity such as API changes and logic refactoring, and compares simplification options, costs, and losses against PR goals to recommend trade-offs. Use when the user is concerned that fixes keep adding complexity, wants to examine fix chains, or asks whether fixes have expanded excessively. Performs analysis only; does not automatically modify code.
---

# Fix Chain Analyze

## Overall Workflow

Confirm PR goals and versions → reconstruct fix chains → assess complexity remaining in the current version → compare simplification options and losses against goals → recommend trade-offs.

Analyze causal chains between issues and changes to determine whether fixes introduced unnecessary work and long-term burdens.

## 1. Confirm Goals and Analysis Scope

Prefer the PR, branch, review reports, and fix records supplied by the user. Ask when the target is ambiguous; a local branch can be analyzed without a remote PR.

- Record base, head, and merge-base SHAs and the history covered. Check the local version and whether uncommitted content is included. Record the pre-fix version when it can be identified.
- Extract goals, non-goals, and confirmed requirement changes from the PR description, requirements, and acceptance criteria. Do not automatically treat added implementation details as requirements.
- Identify use cases, committed compatibility contracts (with their source), security and data constraints, and agreed performance and reliability targets that must be preserved. List unclear sources as open questions rather than as grounds for retention. Flag missing requirements that affect trade-offs for confirmation.

## 2. Reconstruct Fix Chains

Trace the evolution using the overall diff, per-commit changes, callers, tests, and review records.

For each original issue, identify:

- **Initial issue Q1**: Trigger conditions, actual consequences, and the goal or constraint violated. Is it valid, and is it this PR's responsibility?
- **Fix M1**: The implementation chosen to resolve Q1 and the behavior or contracts it changed.
- **Subsequent issues and changes**: How M1 led to Q2, why M2 became necessary, and which other callers, state, configuration, or workflows were affected.
- **Current result**: Which changes remain in the final version, which were reverted, combined, or replaced, and whether the original and subsequent issues are now resolved.

Chains can branch or converge, such as `Q1 → M1 → Q2 → M2` and `M1 → Q3 → M3`. Issues and commits need not map one-to-one; link shared changes to each relevant chain.

### Verify Each Causal Relationship

Compare versions before and after the change and the current version. Cite commits, comments, and code locations, explaining the specific behavioral changes. Distinguish these relationships:

- An earlier change introduced or amplified an issue, and a later change compensates for it.
- An implementation choice created adaptation or maintenance obligations, such as migrating callers after an API change. This is not necessarily a defect.
- A later discovery concerns an issue that already existed.
- A later change completes a capability required by the original goal or implements a confirmed new requirement.
- Evidence is missing and the relationship needs confirmation.

For a key relationship, answer: would the subsequent issue or work still exist without the earlier change? Commit messages, comments, and chronological order are only clues; verify them against before-and-after behavior.

Follow commit parent relationships and exclude unrelated upstream changes. If history is missing or squashed, still assess current complexity, but mark causal relationships and ordering that cannot be reconstructed as unknown.

## 3. Assess Added Complexity and Impact

Compare the current version against both the pre-fix version and the PR baseline to identify fix-specific changes and the PR's overall impact. Find implementation choices that shifted subsequent work toward maintaining newly introduced mechanisms.

Assess the dimensions that apply:

- **APIs and compatibility**: Internal or external contract changes, caller adaptations, and data or configuration migrations. Distinguish external contracts with a committed source and published data formats (a real burden) from internal implementation details and historical behavior that was never guaranteed (not a compatibility burden merely because it exists).
- **Logic and structure**: Expansion across modules, changes in responsibilities, rewrites of core paths, and new abstractions or dependencies.
- **State and operations**: Consistency, concurrency, and operational burdens introduced by mechanisms such as caching, synchronization, or retries.
- **Goals and validation**: Whether added capabilities are necessary and whether regression testing and maintenance scope have grown substantially.

Rate each important chain's impact as low, medium, or high, explaining the basis:

| Level | Assessment guidance |
| --- | --- |
| Low | Local impact, understandable behavior, no external contracts or new long-lived state, and limited validation and maintenance costs |
| Medium | Cross-module adaptation, substantial control-flow refactoring, or new internal mechanisms; bounded impact but additional regression testing and maintenance |
| High | Broad effects on public contracts or callers, data migration or distributed state, rewritten core business semantics, or divergence from core acceptance goals |

Rate by actual impact scope, behavior changes, and reversibility, not line counts, commit counts, or chain length. Impact is distinct from defect severity and simplification priority; a high-impact fix may still be necessary.

Separate past backtracking from current burdens: reverted changes explain the history but are not current costs, and shared mechanisms are not counted repeatedly.

Compatibility and defensive branches count under the same standard: allow-through paths, dual implementations, or migration switches kept for unguaranteed historical behavior are added complexity in themselves; without a commitment source and an exit condition they are current burdens, not "necessary retention". A commitment source alone still does not make retention mandatory: also compare the affected scale, the cost of rejection, whether data migration or downstream changes can substitute, and whether the branch sits on a core path or can be isolated at a boundary.

## 4. Compare Simplification Options and Costs

Return to the earliest point with a viable alternative, such as reconsidering M1 instead of continuing to patch M3. Use the current implementation as the comparison baseline. Consider local fixes, reuse of existing guarantees, replacement mechanisms, or reduced functionality; state when no credible alternative exists.

Answer four questions for each option:

- **What changes?** Identify the locations and mechanisms to retain or remove, and explain why Q1 would still be resolved. Preserve necessary behavior of later changes that serve independent responsibilities or other chains. When a compatibility branch is involved, state whether data migration, downstream fixes, or boundary isolation can replace branching on the core path.
- **What are the benefits and costs?** Describe reduced long-term burdens, implementation and migration costs, regression risks, and trade-offs such as performance. Identify any costs shifted elsewhere; less code alone is not sufficient evidence of benefit.
- **Are goals compromised?** Against acceptance requirements, mark capabilities as preserved, reduced, removed, or pending verification. Distinguish removing out-of-scope extensions from cutting committed capabilities. Sacrificing necessary security or data guarantees is not an equivalent simplification. Compatibility counts as a goal loss only when a commitment source exists; unsupported "keep behavior consistent" requests are not goal losses, and removing them is not a capability cut. Even with a commitment source, compare the cost of retention against alternatives such as migration or downstream fixes rather than treating it as untouchable because "it is a contract".
- **How is it verified?** Check that Q1 is resolved, Q2/Q3 do not regress, and original acceptance criteria still hold. Distinguish static reasoning, completed verification, and unverified assumptions.

## 5. Recommend a Trade-Off

Read [Report Guide](references/report-guide.md) before producing the output. Assess each chain, then summarize the PR as a whole:

- **Recommend simplifying**: A viable alternative preserves necessary capabilities, and reduced long-term burdens justify implementation and regression costs.
- **Recommend retaining**: The current complexity is necessary, or simplification would lose key capabilities, merely shift costs, or provide insufficient benefit.
- **Verify or confirm before deciding**: Key premises of the alternative are unproven, or the user must accept explicit capability losses and risks.

Explain whether the change is worth making in this PR and why. Compare options with shared implementations together to ensure the recommendations can coexist. When a user decision is needed, identify the specific capability or risk trade-off.

## Scope and Permissions

Local checks that do not change business state are allowed. Code changes or PR operations require separate authorization. This analysis does not replace comprehensive code review or CI.
