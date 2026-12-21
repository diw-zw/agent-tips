# Outline and Coverage Guide

Organize chapters around questions readers need to understand. Use source areas to verify facts and check coverage. The approaches below are adaptable, not fixed requirements for chapter counts or a uniform format.

## Arrange the Learning Path Around Goals

First identify the tasks readers need to perform and the behavior they need to explain, then determine the mechanisms, prerequisites, and important variants needed to meet those goals. Set the depth of core mechanisms by the judgments readers need to make, rather than dividing space evenly among modules.

| Content level | Reader's question | Possible content |
| --- | --- | --- |
| Get oriented | What is the project for, and when is it useful? | Problem context, capability boundaries, minimal examples, expected results |
| See the whole system | How does the system complete a task end to end? | Architecture, module responsibilities, complete workflows, code map |
| Understand mechanisms | Why are these designs needed, and how do they work? | Necessary principles, core subsystems, data and state, key trade-offs |
| Understand variations | What changes across modes or extensions? | Implementation variants, plugins and extensions, special paths, applicable conditions |
| Apply the knowledge | How do I configure, troubleshoot, validate, or modify it? | Configuration interactions, testing, observability, tuning, development entry points |
| Look things up | Where can I find details I have forgotten? | Parameter and interface references, terminology, source and test indexes |

Select or combine this content according to the project and reader goals. For example, an SDK's call lifecycle, retries, and error handling; a compiler's representation transformations and optimization conditions; or a plugin framework's loading, dependencies, and resource release may require in-depth explanation. Do not force topics such as service startup or distributed deployment onto every project.

Distinguish the main narrative, in-depth topics, and reference material in the outline. The main narrative explains what readers need to understand the whole system and its major mechanisms. In-depth topics cover algorithms and special modes that require more background. References support lookup of parameters, interfaces, and source entry points. These describe how readers use the content, not a requirement for exactly three parts.

### Arrange Knowledge Dependencies

- Explain user-visible behavior and component responsibilities before introducing implementation names. Establish inputs and outputs in the overview; expand internal identifiers, fields, and protocol states when they are needed to explain a specific problem.
- Distinguish runtime dependencies from learning dependencies. Two modules calling each other does not mean readers must learn both simultaneously. Define their contracts first, then investigate each in depth.
- Explain background needed for later reasoning in the current or preceding chapters, linking back to existing primary explanations. A glossary supports lookup; explain domain principles and their applicable conditions in the text.
- Explain shared principles once, then focus on differences and their consequences in each variant. Keep scenarios and terminology consistent in recurring examples without concealing unsupported modes to make an example uniform.
- After the overview, explain necessary principles and subsystem mechanisms in knowledge-dependency order. After breaking down several modules, reconnect them through an integrated example showing how they jointly complete the main workflow.

## Break Topics Down Level by Level

For example, a cache participates in both request scheduling and model execution. Explain the cache mechanism in one place, then have scheduling and execution explain how each uses it. The content tree records which subquestions a topic contains; track cross-topic interactions and learning dependencies separately.

- Organize each node around answerable learning questions, using stable IDs to connect the plan, text, and check records. Subquestions support the parent topic's learning goals.
- Split siblings along a consistent dimension, such as responsibilities, processing stages, or decision questions. Use files, classes, and functions to investigate those questions.
- Give shared mechanisms a primary explanation location and record references to it. For mutually dependent topics, establish interfaces and boundaries first, then expand them according to learning needs.
- Establish major topics first, automatically complete one core mechanism branch and its necessary background, then continue to other branches after calibrating depth. Let learning questions determine the depth of each branch.

### When to Split and When to Stop

Probe beneath the current answer: why does the result hold, which rules determine it, which data or state do those rules require, and how is that state established and changed? Parts requiring independent explanations that affect readers' judgments become subquestions to investigate and explain. For cache reuse, first explain which computation results can be reused and under what conditions. Then explain how matching determines the hit length, how indexes locate shared data, and how data in use is protected from reclamation, before deriving which computation is avoided.

When stopping, list the branch's questions established before writing and link to their passed checks, explaining why remaining details do not affect the goals. The text and agreed prerequisites must support deriving normal scenarios, key boundaries, and changed conditions, with necessary internal rules explained. Provide source entry points for optional further investigation.

When evidence is insufficient, the execution environment is unavailable, or the budget is exhausted, record unanswered questions and next steps, retaining them as awaiting verification or incomplete explanations. Explain exclusions from scope. Check overview-only topics against their agreed goals and retain the overview label.

### Arrange Chapters from the Content Tree

A node may become a section, related nodes may share a chapter, and complex nodes may warrant separate in-depth topics. Arrange pages and navigation around learning dependencies and reading effort rather than mechanically turning analysis levels into deeply nested pages.

Introduce the parent topic first. After expanding its subquestions, reconnect them through an integrated scenario that explains handoff order, state ownership, and mutual constraints. Check this explanation of interactions separately even after the subquestions are individually explained.

## Topic and Chapter Plan

Before writing each branch, map reader goals to responsibilities, key decisions, data representations, and lifecycles in the source to form a learning-question list. Questions cover both internal mechanisms and parent-level interactions. Replace goals such as "understand a module" with specific behavior to explain or judge under given conditions.

Record the following for each question; shared background can be recorded once:

- **ID and learning question**: Stable ID, parent topic, result to determine, and intermediate steps that must be explained.
- **Prerequisites**: Required concepts and chapters. If readers have only programming experience, introduce domain principles needed for the reasoning, such as which cached computation results can be reused and why.
- **Boundaries and depth**: Planned overview or in-depth explanation, necessary subquestions, the basis for splitting or stopping, and the roles of in-depth topics and references.
- **Evidence and check scenarios**: Source areas, tests, and documents to examine. Fix inputs, configuration, initial state, and event order; list key boundaries or changed conditions to check, filling in answers after investigation and reasoning.
- **Connections**: Parent-level interaction questions, primary explanations of shared mechanisms, and learning dependencies.

After writing, check against the original list. New findings may add or revise questions. When merging, removing, or reducing a question to an overview, retain its original ID, disposition, and reason, and check that the established learning goals remain achievable. Keep necessary questions not yet answered by the text as needing expansion, and automatically investigate and write the missing explanations.

### Example: A Chapter on Scheduling

- Learning questions: Given arriving requests, running tasks, and available capacity, which requests form the next batch and why do the others wait? How does selection change after capacity changes, cancellation, or completion?
- Prerequisites: The complete request journey and the resource-budget concepts actually used by the project.
- Boundaries: Explain admission, selection, handoff to execution, and exit; do not expand execution-backend internals here.
- Evidence: Scheduling entry points, queue and batch structures, policy implementations, and tests for capacity limits and cancellation behavior.
- Depth: Walk a set of requests through the decisions in the main text so readers can determine why a request waits, when it runs, and when its resources are released. Compare policy differences in a table; provide source entry points for ordinary helper functions.

If the project has these mechanisms, the topic could be broken down further:

```text
Q1 How does scheduling decide which requests run this round and next?
├── Q1.1 How do pool capacity, allocations, and reservations determine available budgets?
├── Q1.2 How are waiting requests ordered, and how does changing policy affect order?
├── Q1.3 Which conditions govern admission, and does failure stop or skip scanning?
├── Q1.4 How do inputs and state map to requests when handing a batch to the executor?
└── Q1.5 When do completion or cancellation make resources available for the next round?
```

Subquestions explain ordering rules, capacity checks, and state changes separately. The parent topic follows the same requests through multiple scheduling rounds, checking what happens when a high-ranked request lacks resources and how resource release affects the next round. When the ordering rule already supports deriving the result, ordinary list operations may need only source entry points. If readers still cannot determine why a request waits, expand the admission and handoff explanation.

This is an organizational example; choose actual branches from the target project's mechanisms and reader goals.

## Coverage Table

Use questions established before writing as entries, retaining parent-child relationships and primary explanation locations. The example below shows different statuses within one chapter; actual records must include the corresponding evidence and text sections:

| ID and learning question | Evidence and source scope | Primary explanation and planned depth | Factual verification | Learning check | Supporting reasoning or gap |
| --- | --- | --- | --- | --- | --- |
| Q1.3 Scheduling → does admission failure stop or skip scanning? | Admission conditions and loop-exit branches | Scheduling chapter, admission section; in depth | Verified | Needs expansion | Budget names are listed, but remaining budgets have not been calculated request by request |
| Q1.5 Scheduling → when are resources released after cancellation? | Cancellation entry points, resource owners, and tests | Scheduling chapter, reclamation section; in depth | Awaiting verification | Not written | Release timing for cancellation during execution remains unverified |
| Q1 Scheduling → which requests run this round and next? | Scheduling loop and result processing | Scheduling chapter, integrated scenario; in depth | Awaiting verification | Needs expansion | Requires Q1.3 and Q1.5 explanations and a complete multi-round walkthrough |

- Check the capability inventory against the question list for omissions, then cross-check major source areas for missing features or operating modes.
- Planned depth records requirements such as "Overview / In depth"; factual verification records whether evidence has been checked; learning checks use "Not written / Needs expansion / Passed / Recheck needed." Record execution verification separately, including actions, results, or reasons it was not performed.
- "Passed" requires fixed conditions, step-by-step reasoning, results, and supporting text sections, following the writing guide. When reusing a scenario, list the question IDs actually checked; leave other questions' statuses unchanged.
- Summarize passed questions, gaps, and overview-only coverage per chapter. Mark a parent topic complete only after necessary subquestions and its own interaction questions pass; retain the depth label for overview items.
- Keep stopping reasons, gaps found in the sample, revisions, and recheck results in the same authoring record.
- When selecting a representative implementation, check related implementations for important semantic differences. Do not generalize one backend's conclusions to all backends.
- Explain why content is out of scope. Mark insufficient evidence as awaiting verification rather than silently dropping an item to make the table appear complete.
- Record the primary explanation location; summarize and link from other chapters as needed. Remind readers of important constraints where they apply.

## Reader Navigation and Authoring Records

The home page identifies the audience, applicable version, coverage boundaries, recommended routes, and entry points for each part. The main narrative supports sequential reading; in-depth topics and references support on-demand lookup. Provide separate routes for usage, troubleshooting, or contributing code when useful. Each chapter provides access to the table of contents and previous/next chapter navigation; references to specific sections link to their anchors.

Keep authoring records separate from the text. Consolidate the version, content tree with question IDs and learning dependencies, chapter plan, coverage table, check walkthroughs, and sample revision results. When resuming, check the current question, unfinished subquestions, and parent-level interactions. Update the question list as new findings emerge, retaining reasons for changes.
