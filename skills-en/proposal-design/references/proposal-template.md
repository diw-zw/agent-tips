# Proposal Template

Sections may be combined, trimmed, or mapped to a project template. Purpose, both types of boundaries, key decisions, acceptance, and open questions must remain. Expand only risks relevant to the current change; do not invent requirements to fill the template. Keep necessary design detail and reference existing contracts or schemas instead of copying complete definitions that can become outdated.

```markdown
# <Proposal Title>

Status: <Purpose and boundaries awaiting confirmation / Design draft / Review requires revisions / Review approved, awaiting implementation>

## Purpose and Current State
- The problem, affected users or roles, and why it needs to be solved.
- Current behavior, reusable capabilities, relevant constraints, and evidence sources.
- Separate confirmed facts, working assumptions, and open questions.

## Goals, Boundaries, and Acceptance
- Goals and non-goals; existing behavior that must be preserved.
- Responsibility boundaries: what this project, upstream/downstream systems, users, and operators each own.
- Trade-off boundaries: minimum quality requirements, priorities, acceptable limitations, and complexity costs.
- Confirmation status of purpose and boundaries; unconfirmed items must not be treated as settled commitments.

| Goal | Acceptance scenario and expected result | Verification method |
| --- | --- | --- |
| <Goal> | <Success, failure, or edge case> | <Observable evidence> |

## Approach Comparison and Recommendation
- Genuinely feasible alternatives, including the status quo or a minimal change when viable.
- Benefits, costs, limitations, and reasons for recommending or rejecting each approach.
- Key assumptions that could overturn the recommendation, how to verify them, and alternatives if they fail.

## Key Design
- Responsibility allocation, dependencies, and reuse.
- Data ownership, key interfaces or state changes, and global constraints that must hold.
- Concrete scenarios illustrating the end-to-end flow and relevant failure behavior.
- Necessary security and trust-boundary controls, and fallbacks explicitly not provided.
- Details left to implementation and changes that require renewed confirmation.

## Delivery, Verification, and Operation
- Incremental delivery order and verification for each stage.
- Applicable compatibility, migration, staged rollout, rollback, and irreversible steps.
- Necessary metrics, troubleshooting information, and maintenance responsibilities.
- Distinguish verified results, planned verification, and items not verified because of limitations.

## Risks, Open Questions, and Decision Record
- Risk triggers, impact, and response; who must accept residual risk.
- How unknowns will be resolved, who confirms them, and whether they block design or implementation.
- Key decisions and rationale; when revising a design, record reasons for changes and their impact.

## Review Summary
- Rounds and dimensions actually completed, and their scope.
- Key findings, revisions, and recheck results; inapplicable dimensions and reasons.
- Open issues, unperformed verification, current conclusion, and next steps.
```

## Example Purpose and Boundary Summary

Scenario: Add "preview, then confirm" to an existing bulk import. The current submission API already checks authorization and data constraints.

- Purpose: Help users detect field-mapping errors before submission.
- Current scope: Reuse existing parsing rules, show preview results and clear errors, and leave the business semantics of the actual import unchanged.
- Responsibility boundaries: The project handles parsing and enforces authorization and data constraints during submission. Users confirm whether valid mappings match their business intent; the project does not automatically guess or correct mappings for them.
- Trade-off boundaries: Start with file formats already supported; do not build a new pluggable import framework. Preview and submission reuse validation rules, but sharing those rules must not remove necessary submission-time checks.
- Acceptance examples: Valid files can be previewed without writing business data; invalid mappings produce actionable location information; no submission occurs without confirmation; if permissions change after preview, submission still checks current permissions.
- Pending confirmation: Allowed file size and preview latency targets. Confirm these first if they affect the core approach; do not invent numbers.

This example illustrates the level of detail for the summary. It does not require other projects to adopt bulk-import components, mechanisms, or constraints.
