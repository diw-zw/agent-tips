# Outline and Coverage Guide

Organize chapters around questions readers need to understand. Use source areas to verify facts and check coverage. The approaches below are adaptable, not fixed requirements for chapter counts or a uniform format.

## Arrange the Learning Path Around Goals

| Content level | Reader's question | Possible content |
| --- | --- | --- |
| Get oriented | What is the project for, and when is it useful? | Problem context, capability boundaries, minimal examples, expected results |
| See the whole system | How does the system complete a task end to end? | Architecture, module responsibilities, complete workflows, code map |
| Understand mechanisms | Why are these designs needed, and how do they work? | Necessary principles, core subsystems, data and state, key trade-offs |
| Understand variations | What changes across modes or extensions? | Implementation variants, plugins and extensions, special paths, applicable conditions |
| Apply the knowledge | How do I configure, troubleshoot, validate, or modify it? | Configuration interactions, testing, observability, tuning, development entry points |
| Look things up | Where can I find details I have forgotten? | Parameter and interface references, terminology, source and test indexes |

Select or combine this content according to the project. An SDK can be organized around API usage, object lifecycles, and extension contracts; a compiler can follow input representations, transformations at each stage, and optimization. Do not force topics such as service startup or distributed deployment onto every project.

Distinguish the main narrative, in-depth topics, and reference material in the outline. The main narrative explains what readers need to understand the whole system and its major mechanisms. In-depth topics cover algorithms and special modes that require more background. References support lookup of parameters, interfaces, and source entry points. These describe how readers use the content, not a requirement for exactly three parts.

### Arrange Knowledge Dependencies

- Explain user-visible behavior and component responsibilities before introducing implementation names. Establish inputs and outputs in the overview; expand internal identifiers, fields, and protocol states when they are needed to explain a specific problem.
- Distinguish runtime dependencies from learning dependencies. Two modules calling each other does not mean readers must learn both simultaneously. Define their contracts first, then investigate each in depth.
- Add only the background needed for later explanations. Link back to existing explanations rather than repeating them in every chapter. A glossary supports lookup; it does not replace explaining a term on first use in the text.
- Explain shared principles once, then focus on differences and their consequences in each variant. Keep scenarios and terminology consistent in recurring examples without concealing unsupported modes to make an example uniform.
- After the overview, follow the main workflow or dependency relationships where possible. After breaking down several modules, use a suitable integrated example to connect them again.

## Chapter Plan

Record the following for each chapter in short paragraphs or a table; the field names need not be copied verbatim:

- **Learning questions**: What should readers be able to explain or do afterward, and how can this be checked from the text? Use concrete questions, not just a list of terms.
- **Prerequisites**: Required concepts and chapters, and background to introduce in this chapter.
- **Boundaries and depth**: Mechanisms covered here, constraints that must be explained, and details assigned to in-depth topics or reference material.
- **Evidence and examples**: Source areas, tests, and documents to examine, plus a scenario that connects the explanation.
- **Connections**: How this chapter's insights support later chapters, and where related deeper content belongs.

### Example: A Chapter on Scheduling

- Learning questions: When do requests begin execution? Why not simply execute them all in arrival order? How do insufficient capacity, cancellation, and completion affect the queue?
- Prerequisites: The complete request journey and the resource-budget concepts actually used by the project.
- Boundaries: Explain admission, selection, handoff to execution, and exit; do not expand execution-backend internals here.
- Evidence: Scheduling entry points, queue and batch structures, policy implementations, and tests for capacity limits and cancellation behavior.
- Depth: Walk a set of requests through the decisions in the main text so readers can determine why a request waits, when it runs, and when its resources are released. Compare policy differences in a table; provide source entry points for ordinary helper functions.

This is an organizational example, not an assumption that the target project has these mechanisms.

## Coverage Table

Use capabilities and behaviors discovered during the repository survey as entries, rather than copying outline headings into a checklist. Suggested information:

| Capability or behavior | Evidence and source scope | Primary explanation and depth | Branches, constraints, and other entry points | Verification and explanation status |
| --- | --- | --- | --- | --- |
| Resource reclamation after request cancellation | Entry points, resource owners, and tests for the relevant version | Lifecycle chapter: explain the relationship between cancellation and release | Limits on cancellation during execution; related configuration or interface references | Example: behavior verified; explanation needs expansion |

- Check the capability inventory against the chapters for omissions, then cross-check the major source areas already surveyed for missing features or operating modes.
- Assess verification and explanation separately. Finding documentation or listing source entry points provides investigation leads; record evidence once behavior is verified, and consider the explanation complete only when the text answers the agreed learning questions. Label overview-level coverage explicitly rather than treating it as equivalent to an in-depth explanation of a core mechanism.
- An explanation marked "Checked" answers the learning questions and agrees with the evidence and planned depth. This does not mean runtime tests passed; record execution results separately.
- When selecting a representative implementation, check related implementations for important semantic differences. Do not generalize one backend's conclusions to all backends.
- Explain why content is out of scope. Mark insufficient evidence as awaiting verification rather than silently dropping an item to make the table appear complete.
- Record the primary explanation location; summarize and link from other chapters as needed. Remind readers of important constraints where they apply.

## Reader Navigation and Authoring Records

The home page identifies the audience, applicable version, coverage boundaries, recommended routes, and entry points for each part. The main narrative supports sequential reading; in-depth topics and references support on-demand lookup. Provide separate routes for usage, troubleshooting, or contributing code when useful. Each chapter provides access to the table of contents and previous/next chapter navigation; references to specific sections link to their anchors.

Keep authoring records separate from the text. The version, chapter plan, coverage table, key evidence, and incomplete checks are sufficient. When resuming, first compare these records with current files. Update the plan as new facts emerge rather than treating the initial outline as immutable.
