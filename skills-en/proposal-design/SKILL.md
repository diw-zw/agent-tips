---
name: proposal-design
description: Creates or revises technical proposals, design documents, and RFCs for complex software projects. Confirms purpose, responsibility boundaries, and trade-off limits before designing a solution, then refines it through multiple review rounds and perspectives. Use when the user wants to discuss implementation approaches, develop a technical design, or review an existing proposal. Not for directly implementing features, reviewing code, or polishing prose alone.
---

# Proposal Design

Work in this order: confirm purpose and boundaries → design → review and revise over multiple rounds. Produce an evidence-based proposal that can be implemented and tested against acceptance criteria. When key questions remain unresolved, deliver a draft with explicit blockers rather than presenting it as final.

## Principles

- Prefer a smaller proposal scope over an excessive one. It only needs to solve the confirmed problem.
- Distinguish confirmed facts, working assumptions, and open questions. Support key conclusions with code, configuration, tests, execution results, or documentation for the applicable version. Do not invent sources.
- Existing implementations and documents may be outdated or contradictory. Verify conflicts rather than treating any single source as unquestionably correct.
- The user confirms goals, non-goals, responsibilities, and hard constraints. Reuse clear existing decisions instead of asking again; implementation details that do not affect these decisions do not need individual approval.
- Reviews seek evidence-backed issues, not a target issue count. Do not continually add defensive measures or extensions for imagined scenarios.
- Match design detail to risk. Make key decisions explicit while preserving freedom over local implementation details; do not require an inventory of every file and function.
- By default, only investigate, discuss, and write the proposal. Running prototypes, changing application code, deploying, and making external changes require appropriate authorization.

## Phase 1: Confirm Purpose and Boundaries

### 1. Build the Minimum Necessary Project Understanding

Read project conventions, relevant entry points, key call or data flows, tests, and existing design decisions. Expand from the current task as needed, rather than reading the entire repository indiscriminately.

Record current behavior, relevant project responsibilities, reusable capabilities, technology versions, and constraints. Without code access, identify missing evidence and its impact; do not claim to have verified the project's current state.

### 2. Align on the Proposal's Purpose

Present a concise summary of purpose and boundaries to the user, answering at least:

- Who has what problem, and why does it need to be solved now?
- What are the current goals, observable acceptance criteria, and explicit non-goals?
- Which existing behaviors must be preserved? Which performance, cost, reliability, or delivery requirements are hard constraints?
- When goals conflict, which takes priority, and what costs are acceptable?

Acceptance criteria describe user-observable outcomes and cover relevant success, failure, and edge cases. Do not use code volume, document length, or an AI's self-reported completion as success criteria.

### 3. Establish Two Types of Boundaries

**Responsibility boundaries: who is responsible for what.**

- Separate the responsibilities of this project, upstream and downstream systems, users, and operators. Do not promise on behalf of this project what only another project can deliver.
- The project maintains necessary authorization isolation, data integrity, and agreed operation semantics.
- Users are responsible for choices within the agreed scope. The project need not guess their intent, automatically correct their inputs, or guarantee the soundness of their business decisions.
- Explicitly reject unsupported operations or explain their limits. Do not automatically add compatibility, recovery, or unlimited fallbacks.
- Do not use "the user is responsible" to omit necessary trust-boundary checks, or repeat the same validation at every internal layer when a reliable contract already exists.

For example, a valid parameter that does not match the user's business intent need not be corrected automatically. A resource ID belonging to someone else must still be handled according to authorization constraints.

**Trade-off boundaries: how far to go and at what cost.**

- Define minimum quality requirements, optimization priorities, and acceptable limitations. Do not demand the best outcome in every dimension or promise zero risk.
- New dependencies, abstractions, services, configuration, and recovery mechanisms must address a current requirement or an evidence-backed risk.
- Explain why future capabilities are not being built now and what would trigger reconsideration. Do not implement unconfirmed extensions in advance.

### 4. Exit Criteria

Proceed to design once purpose and boundaries are confirmed; reuse confirmations already present in the conversation.

- Resolve uncertainty through project evidence first. Ask only questions that change scope, responsibilities, hard constraints, or the core approach.
- If the user requests a draft in one pass, proceed with explicit assumptions, but do not present unconfirmed items as accepted commitments.
- For blocking unknowns, state how they will be resolved and who must confirm them. Do not hide them behind an apparently complete design.
- If later work requires changing purpose, boundaries, or hard constraints, return to this phase for confirmation and identify affected design and review conclusions.

## Phase 2: Design the Solution

Read the [Proposal Template](references/proposal-template.md) before writing. When using an existing project template, retain the necessary content without forcing a different section structure.

1. **Compare feasible approaches.** Consider leaving the system unchanged, adjusting configuration or processes, reusing existing capabilities, making local changes, and building new capabilities. Include only genuinely viable options, not invented alternatives to meet a quota. Compare their ability to meet goals, complexity, maintenance cost, and migration cost. Explain recommendations and rejections.
2. **Verify critical assumptions first.** Identify premises that would invalidate the design if wrong. Propose small experiments, prototypes, or checks with pass criteria and fallback approaches. Record verification as complete only if it was actually performed.
3. **Define key structure and contracts.** Describe responsibilities, dependency directions, data ownership, key interfaces, state transitions, and global constraints that must hold. Use end-to-end scenarios to examine collaboration between modules, not just a component list.
4. **Design failure behavior in proportion to risk.** Define semantics for relevant timeouts, retries, duplicate requests, concurrency, and partial success. Prefer existing mechanisms; do not default to distributed transactions, compensation frameworks, or automatic repair.
5. **Describe transition and operation.** As applicable, cover old/new version and data compatibility, migration order, staged rollout, rollback scope, irreversible steps, monitoring metrics, and maintenance responsibilities. Rolling back code does not restore data. Briefly explain sections that do not apply.
6. **Plan incremental delivery and verification.** Break the solution into independently verifiable stages, stating dependency order, acceptance evidence, and stop conditions. Include end-to-end verification for user workflows rather than relying solely on local unit tests.
7. **Preserve decision rationale.** Keep selection reasons, unresolved questions, and important changes in the proposal. Follow an existing ADR process if the repository has one. Do not create a separate document for every small decision or rely only on chat history.

Maintain the mapping from goal → design decision → acceptance method. Label unsupported performance figures, capacity estimates, and claims about external capabilities as targets or assumptions awaiting verification.

## Phase 3: Multi-Round, Multi-Perspective Review

After designing, read the [Review Checklist](references/review-checklist.md). By default, the current agent performs the rounds; multiple agents are not required. Do not describe repeated self-checks by the same agent as independent external review.

### Review Order

Complete at least the following three rounds. Each round examines the latest proposal, records issues, and revises the proposal before moving to the next:

1. **Purpose and boundaries:** Check missing requirements, scope expansion, misplaced responsibilities, conflicting constraints, and unsupported assumptions.
2. **Technical design and risk:** Follow concrete success and failure scenarios to examine contracts, data, concurrency, security, dependencies, and feasibility. Explain dimensions that do not apply.
3. **Delivery, simplification, and writing:** Check acceptance, migration, rollback, operations, maintenance, and overall consistency. Actively look for design elements that can be removed or reused, verify that revisions did not create new issues, and use `tech-doc-clarity` to revise the writing.

Record each issue as: `ID | Round/dimension | Location and evidence | Trigger conditions and impact | Severity | Resolution and recheck result`.

- **Blocking:** Goals or hard constraints cannot be met, necessary security or data guarantees are violated, or facts and authorization needed to choose the core approach are missing.
- **Important:** Affects key behavior, compatibility, acceptance, or maintenance, but has a feasible revision path.
- **Suggestion:** An optional improvement that does not affect the current goal; do not automatically turn it into a delivery requirement.

Without sufficient evidence, record an item as requiring verification rather than as a confirmed defect. Resolve conflicting feedback using confirmed constraints and goal priorities, not a vote count. Do not eliminate issues by lowering acceptance criteria.

### Writing Revisions

During the third round, invoke the `tech-doc-clarity` skill and actually revise the latest proposal's writing, rather than merely suggesting changes. If the skill is not registered in the current environment but repository files are available, read [tech-doc-clarity/SKILL.md](../tech-doc-clarity/SKILL.md) and follow its workflow, referenced wording rules, and self-check checklist.

### Revision and Convergence

- After revisions, check related sections, interfaces, acceptance items, and upstream/downstream effects. Important design changes require rechecking the affected dimensions.
- After the three rounds, perform an overall recheck of the latest version. Confirm that facts, purpose, boundaries, design, and acceptance do not contradict one another, and verify how earlier issues were addressed.
- If the overall recheck finds new issues, perform at most two additional cycles of "revise → review affected dimensions → overall recheck" by default. If the budget is exceeded, key evidence is missing, or the user must choose a trade-off, deliver the current draft with specific blockers rather than looping indefinitely.
- Convergence requires all three rounds, writing revisions, and the overall recheck; no unresolved blockers; and important issues either revised and rechecked or their acceptable residual risk explicitly accepted by an authorized owner. Unmet hard constraints prevent approval; changing constraints requires returning to Phase 1 for confirmation.
- "No new issues found" describes only this review's result; it does not prove the design is risk-free. Proposal review approval does not mean the solution has been verified by execution or that implementation is authorized.

## Delivery

- If the user requests a file, actually create or update the proposal, preferring the specified path or project convention. Do not create files without permission when the user only wants discussion.
- Record applicable context, purpose and boundaries, the recommended approach and trade-offs, verification and delivery plans, risks, and unresolved questions.
- Include a brief review summary: rounds and dimensions actually completed, key revisions, verification not performed, residual risks, and open questions. Prefer keeping detailed issue records in the same proposal.
- Use the statuses "Purpose and boundaries awaiting confirmation," "Design draft," "Review requires revisions," or "Review approved, awaiting implementation." Report only the status actually reached.
- When updating a proposal, preserve valid confirmed decisions and explain the changes and their reasons. Do not silently expand scope through regeneration.

## References

- [Proposal Template](references/proposal-template.md): Read during design and adapt to project size.
- [Review Checklist](references/review-checklist.md): Read before reviewing and use round by round.
- [Sources and Applicability](references/sources.md): Read when explaining principles or checking further evidence; visiting every page is not required for every task.
