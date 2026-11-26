# Proposal Review Checklist

Review the latest proposal and relevant evidence in each round. These questions identify gaps related to the current goal; they do not require every project to implement every mechanism. Mark dimensions without relevant scenarios as not applicable and explain why. Treat an issue as confirmed only when specific locations, trigger conditions, and impacts support it.

## Round 1: Purpose and Boundaries

- Does the problem actually exist, and is current behavior supported by evidence, rather than inferring requirements solely from the user's proposed technical solution?
- Do goals, non-goals, and acceptance criteria correspond? Are confirmed requirements missing or new requirements being added silently?
- Are responsibilities separated among the project, upstream/downstream systems, users, and operators? Are any unowned or promised beyond the project's authority?
- Are legitimate user business choices being mistaken for errors the project must correct? Are necessary authorization or data constraints being shifted to the user?
- Are minimum quality requirements, optimization priorities, and acceptable costs clear enough to resolve conflicts?
- Are assumptions presented as facts? Have outdated documentation or unverified dependency capabilities become design premises?
- Could existing modules, configuration, or processes solve the problem? Has the change scope expanded unnecessarily?

## Round 2: Technical Design and Risk

### Structure, Contracts, and State

- Trace a concrete input end to end: are module inputs, outputs, errors, and completion semantics consistent?
- Who holds and modifies the data? Are dependency directions clear, and who guarantees cross-module business constraints?
- Do the required external APIs and dependency versions actually support the needed capabilities? Have their limits been confirmed?
- In asynchronous or concurrent scenarios, can a timeout occur after an operation has taken effect? What results from retries, repeated execution, cancellation, and partial success?
- After state changes, do earlier authorization checks or data validation still hold? Do not use "avoiding duplicate validation" to conceal changes in state after a check.

### Security, Data, and Resources

- Where are the trust boundaries, and is data crossing them handled appropriately? Are valid formatting and authorization being confused?
- Are there relevant paths to authorization violations, sensitive data exposure, unrecoverable data loss, or resource exhaustion? Are existing controls being used?
- Which workload, data volume, and measurements support performance, capacity, and cost conclusions? Are unsupported claims honestly marked as awaiting verification?
- Do fallback, recovery, or compatibility mechanisms address actual risks? If an explicit failure satisfies the contract, has unnecessary automatic recovery still been added?
- Have high-risk assumptions that could change the core approach been verified, or explicitly recorded as blockers to finalization?

## Round 3: Delivery, Simplification, and Writing

### Acceptance and Transition

- Does every goal have an executable verification method covering key success and failure paths?
- Can verification reveal problems in combined modules, rather than merely passing the implementation's own local tests?
- Can old and new code, interfaces, and data coexist during transition? Does deployment order affect correctness?
- What can rollback actually restore? Could new data prevent the old version from working? Are irreversible steps explicit?
- Does staged delivery preserve necessary constraints, and can each stage be accepted or stopped promptly?
- How will production regressions be detected and key failures diagnosed? Who owns new operational and maintenance work?

### Remove Unnecessary Complexity

- If a new component, abstraction, configuration option, or fallback were removed, which confirmed goal or constraint would fail? If there is no clear answer, prefer removing or deferring it.
- Can existing capabilities be reused? Is a generic framework being built prematurely for an imagined second consumer?
- Are total development, review, migration, and maintenance costs proportionate to the benefits?
- Has review feedback added capabilities explicitly excluded earlier or silently lowered acceptance criteria?
- Are terminology, examples, diagrams, interfaces, and state descriptions consistent? Which duplicated content can become references?

### Use tech-doc-clarity to Revise the Writing

- Was `tech-doc-clarity` invoked as required by the main workflow, its wording rules and self-check followed, and identified writing issues actually revised?
- Were empty AI-style phrases removed, necessary new terms and symbols explained, and terminology kept consistent?
- Did revisions preserve technical meaning, boundaries, evidence, and acceptance criteria? Were substantive ambiguities returned to the appropriate review dimension?

## Final Overall Recheck

- Read the latest proposal from beginning to end, reconnecting purpose, boundaries, key decisions, failure behavior, and acceptance. Do not read only recently edited paragraphs.
- Verify evidence of each round's resolutions and check whether fixing one issue broke another constraint.
- Check whether open questions affect the core approach and whether an authorized owner really accepted the risk. The agent cannot declare acceptance on the user's behalf.
- Check the entire document after writing revisions, including later edits, for changes in meaning.
- Verify that actual review rounds, execution of `tech-doc-clarity`, unperformed verification, and final status are reported honestly.
- Finish according to the main workflow's convergence criteria. If blockers remain, deliver a draft and the items awaiting confirmation.

## Example Issue Record

- ID: R2-01. Round/dimension: Round 2, state and authorization.
- Location and evidence: The proposal's "Confirm Import" section relies only on permissions checked during preview, but submission may occur after permissions change.
- Trigger conditions and impact: A user whose permissions are revoked after preview may still submit data, violating the confirmed authorization-isolation constraint.
- Severity: Blocking.
- Resolution: Reuse authorization checks in the existing submission API. Do not use preview results as authorization credentials or introduce an entirely new authorization system.
- Recheck: Verify the designed submission path and add an acceptance scenario for "permissions revoked after preview." If only the design was checked, record the design revision as rechecked and runtime verification as pending implementation.

## Feedback That Must Not Automatically Become a Defect

- Future requirements explicitly out of scope that do not affect current security requirements or promised behavior.
- An approach that differs from the reviewer's personal preference but satisfies project constraints.
- Pre-existing issues unrelated to the current goal; if one prevents the proposal from working, explain it as a dependency or blocker.
- Suggestions using only adjectives such as "more robust," "more generic," or "more elegant," with no trigger conditions or observable impact.
