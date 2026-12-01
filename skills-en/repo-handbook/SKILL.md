---
name: repo-handbook
description: Generates project handbooks that progress from introductory concepts to deeper understanding, using a GitHub repository or local source code. New handbooks default to a Docusaurus documentation site. Investigates architecture and key workflows, designs learning paths, explains core mechanisms, engineering practices, and source entry points chapter by chapter, and checks learning goals, coverage, and factual consistency. Use when the user wants a repository learning guide, project handbook, architecture and source walkthrough, or Markdown or Docusaurus documentation site. Not for requests limited to summarizing a README or a single function.
---

# Repo Handbook

## Overall Workflow

Confirm the target and audience → survey the repository → build an overall model → design the learning path and coverage → calibrate depth with sample chapters → investigate and write chapter by chapter → check the whole handbook → complete and validate the deliverables.

Repository analysis may trace source code back and forth, but the reader's learning sequence follows knowledge dependencies. Explain the problem the project solves and how the whole system works before expanding individual mechanisms. Completeness means covering important capabilities, behaviors, and constraints, not explaining source code line by line.

## 1. Confirm the Target, Audience, and Deliverables

Reuse the repository, reference handbook, and requirements supplied by the user. Ask only for missing information that affects the content or execution:

- **Target and version**: GitHub URL or local path, target tag or branch resolved to a specific commit SHA, and whether local uncommitted content is included.
- **Audience and goals**: Existing knowledge and the abilities readers should gain, such as using the project, explaining its architecture, troubleshooting, or extending it. Unless specified otherwise, write for engineers with programming experience who are unfamiliar with the project.
- **Scope and format**: The whole project or a specified subsystem, output language, and directory. New handbooks default to a locally runnable Docusaurus documentation site. Follow explicit requests for plain Markdown or another stack, and retain the original stack when extending an existing site. Determine the output language separately from the user's requirements and context; ask if it remains unclear. The language of the Skill's instructions does not determine the handbook's language.

Obtain source code through an available local copy, GitHub tools, or a checkout in a separate directory, and fix the version under analysis. Explain the impact of inaccessible source code or incomplete access. A limited outline is possible, but README-based guesses cannot stand in for a complete implementation explanation.

Use a reference handbook to understand organization, depth, and presentation. It is not factual evidence about the target repository, and the generated handbook must not depend on its local filesystem path.

## 2. Survey the Repository and Build a Content Inventory

Browse the README, existing documentation, package and build configuration, major directories, entry points, examples, and tests to identify:

- The problem the project solves, major capabilities, user-facing entry points, and typical scenarios.
- Major modules, responsibilities, dependencies, and core data and state.
- Configuration, extension points, runtime usage, tests, and engineering constraints.

Build a broad inventory before choosing where to investigate in depth. Cover the whole project or specified subsystem according to the task, without requiring indiscriminate close reading of every file. Distinguish project logic, third-party or generated code, tests, and supporting tools, and record areas not yet examined.

Map capabilities to source areas as the basis for later coverage checks. Directories are investigation clues, not a ready-made table of contents; code volume does not determine teaching importance either.

## 3. Build an Overall Model and Trace Representative Workflows

Choose end-to-end scenarios that demonstrate core capabilities. Trace inputs, component handoffs, data or state changes, and outputs. Examples include a service request, a compiler run, a framework UI update, or an SDK call.

- **Static structure**: Major components, responsibility boundaries, and dependency directions; distinguish processes, threads, and deployment units where applicable.
- **Dynamic workflows**: Which component consumes another's output, who owns state, and where key decisions occur.
- **Lifecycles and branches**: Initialization, completion, failure or cancellation, resource release, and important modes that change behavior.

Verify key connections using implementations, callers, and tests rather than constructing an architecture from file or class names alone. Cover independent core workflows separately; representative scenarios do not replace investigation of other major capabilities.

Produce architecture diagrams, workflow explanations, and terminology that the whole handbook can reuse, rather than first expanding a local algorithm.

## 4. Design the Learning Path and Coverage

Read [Outline and Coverage Guide](references/outline-guide.md). Arrange chapters around reader goals and knowledge dependencies. Usually, introduce the problem, minimal usage, and overall picture before necessary principles, subsystems, and engineering practices. Add background knowledge when first needed; it need not occupy a separate part.

Define each chapter's learning questions, prerequisites, boundaries, source evidence, and depth. Use a coverage table to assign important capabilities and behaviors to the main narrative, in-depth topics, or reference material, marking gaps and items awaiting verification.

Briefly present the outline and depth trade-offs to the user. Continue when existing requirements are sufficient; confirm changes to the audience, scope, or delivery format first. Let the content determine chapter counts, step counts, diagrams, and length rather than imposing fixed quotas.

Once the outline is settled, create or adjust the site scaffold, home-page entry point, and hierarchical navigation. Integrate chapters and check rendering as writing progresses. For plain Markdown, create a table of contents with relative links and explain how to read the handbook with support for its diagrams.

Keep concise authoring records in the output directory, including the source version, chapter plan, coverage status, evidence locations, and next steps. Prefer one consolidated record over a new file for every investigation. Keep these records separate from the reader-facing narrative.

## 5. Calibrate Depth with Sample Chapters

Before writing the samples, invoke the `tech-doc-clarity` skill, read its wording rules as directed by its workflow, and apply them to the handbook.

Read [Writing and Depth Guide](references/writing-guide.md). First complete representative content covering the overall introduction and a core mechanism. These can be combined for a small project; two separate chapters are not mandatory. Starting from the agreed prerequisites, answer the learning questions using only the sample text and prerequisite chapters already written:

- Does introductory content explain behavior before introducing necessary internal names?
- Can readers use a concrete scenario to explain a core mechanism's inputs, processing, state changes, and results, including the effects of key constraints?
- Where operations are involved, can readers follow the steps through to a result and tell whether they succeeded or failed?

If the answers still depend on unexplained terms, source code, or external specifications, expand the explanation and recheck it before writing other chapters. Code and diagrams should help answer the questions; move prematurely expanded side topics to suitable locations. Hand off here if the user requested style approval; otherwise, continue after self-checking when the boundaries are clear.

## 6. Investigate, Write, and Check Each Chapter

Use the depth and writing approach calibrated through the samples, proceeding chapter by chapter in learning-dependency order:

1. **Investigate the questions.** Read relevant implementations, call relationships, configuration, examples, and tests. Gather evidence for conclusions and their limitations. Investigate discrepancies between documentation and code; comments do not replace behavioral verification.
2. **Organize the explanation.** Apply the writing guidance from `tech-doc-clarity` while addressing the chapter's questions through context, mechanisms, key trade-offs, and boundaries. Use examples to connect data or state changes, adding diagrams, short code excerpts, and source entry points as needed.
3. **Validate the content.** Check key symbols, default configuration behavior, agreement between diagrams and prose, and examples. Reuse the learning checks applied to the samples. Perform proportionate verification when execution is feasible; otherwise, identify static checks and unexecuted parts without inventing runtime results.
4. **Update the records.** Track evidence verification and explanation completeness separately, alongside open verification items and execution results. When new facts affect earlier chapters or the plan, update the relevant content and mark affected previously checked chapters for rechecking.

Source references must match the fixed version and retain verified paths and symbols; prefer commit-pinned remote links. Identify local differences for uncommitted content rather than presenting a commit link as its actual version. Cite external conceptual sources and their applicable conditions. Distinguish performance figures, design-rationale claims, and teaching simplifications from verifiable facts.

When working in batches, resume from the authoring records rather than relying only on the previous chapter. If the source version changes, identify the affected scope before either updating consistently or retaining the original version. Do not mix behavior from different versions.

## 7. Check the Whole Handbook

After completing individual chapters, check the current handbook along the following dimensions, then recheck affected content after revisions:

| Dimension | What to check |
| --- | --- |
| Learning continuity | Follow the recommended reading routes: readers have the knowledge needed on reaching each section and can connect individual mechanisms into complete workflows |
| Goal attainment | Check each ability promised on the home page: the text supports explaining mechanisms, performing operations or modifications, and checking results; a table of contents, source links, and exercises do not replace explanations |
| Content coverage | Compare the inventory with the text item by item; major capabilities, key constraints, and important branches reach the planned depth, with overviews clearly distinguished from in-depth explanations |
| Factual consistency | Versions, terminology, interfaces, default behavior, and numbers agree; diagrams, prose, examples, and source evidence align |
| Depth and balance | No module is overdeveloped while other core modules receive only an overview; details contribute to understanding, usage, or investigation |
| Connections and repetition | Shared concepts have a primary explanation; cross-chapter references are correct and repeated passages can be consolidated |

Read the whole handbook using the `tech-doc-clarity` self-check checklist, revise identified writing issues, and recheck the changes. Verify revisions affecting technical meaning against the source evidence.

Walk representative scenarios from entry to result again, checking for missing component handoffs and differences in other major modes. Prioritize gaps that affect understanding and usage rather than adding length or uniformly shortening content for superficial balance.

If necessary content remains uncovered, key facts need confirmation, or the budget is exhausted, deliver clearly labeled partial results and remaining work rather than calling the handbook complete.

## 8. Complete and Validate the Deliverables

Finish the text and supporting files in the agreed directory. Complete the home page, learning paths, chapter navigation, glossary, and source index. Give tutorials, mechanism explanations, and reference material their own entry points so readers need not read an entire parameter catalog sequentially.

A documentation site includes the configuration, dependency information, and reproducible local instructions needed to build and run it. Prefer reusing existing components. Select diagrams, exercises, and interactive demonstrations for their learning value; do not copy unrelated components or placeholder configuration from the reference site.

- Check file and chapter links, anchors, code blocks, diagrams, and references. Address broken links even if the build reports them only as warnings.
- Run the applicable site build and inspect the home page, navigation, and representative chapters in a browser to confirm that diagrams and interactions actually work. For plain Markdown, check navigation and diagrams in the agreed reading environment.
- Check that final files match the verification records, remove unfilled template content, and record actual validation and environment limitations.

Deliver the handbook entry point, applicable repository and commit, actual coverage, run instructions where relevant, validation results, and unfinished items. Source investigation is read-only by default; generating a handbook does not include changing the target project's business logic, committing, pushing, or deploying.
