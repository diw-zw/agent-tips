---
name: repo-handbook
description: Generates project handbooks that progress from introductory concepts to deeper understanding, using a GitHub repository or local source code. New handbooks default to a Docusaurus documentation site. Investigates architecture and key workflows, recursively breaks down topics in learning-dependency order, explains mechanisms and their interactions at each level, adds visualizations where useful, and uses concrete scenarios to check depth, coverage, and factual consistency. Use when the user wants a repository learning guide, project handbook, architecture and source walkthrough, or Markdown or Docusaurus documentation site. Not for requests limited to summarizing a README or a single function.
---

# Repo Handbook

## Overall Workflow

Confirm the target and audience → survey the repository → build an overall model → build the content tree and learning-question list → internally calibrate depth on a core mechanism branch → automatically break down, explain, and check each question → check the whole handbook → complete and validate the deliverables.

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

Produce architecture diagrams, workflow explanations, and terminology that the whole handbook can reuse. Before outlining chapters, use the tasks readers need to perform and the behavior they need to explain to identify core mechanisms requiring depth, necessary prerequisites, and variants that can be summarized. Allocate depth accordingly rather than first expanding a local algorithm.

## 4. Build the Content Tree, Learning Dependencies, and Coverage

Read [Outline and Coverage Guide](references/outline-guide.md). For example, break scheduling into request ordering, capacity admission, and execution handoff, then break down those subquestions as needed. A content tree records this hierarchy of topics and subquestions, with each node representing a learning topic. Track cross-topic interactions and learning dependencies separately. Give shared mechanisms one primary explanation location; other topics explain their role in the current scenario and link to it.

Before writing the text, use reader goals and key source behaviors to list learning questions for important topics and assign stable IDs. Record the decisions, state changes, or operational results each question must explain, along with prerequisites, boundaries, source evidence, planned depth, and check scenarios. List parent-level interaction questions separately. Establish the main questions first and add necessary subquestions before writing each branch. Independently adjust the breakdown and explanation plan based on findings, recording reasons while preserving the established learning goals.

The content tree supports analysis; chapters may combine related questions or give complex topics separate treatments. Arrange reading order by learning dependencies. Usually, introduce the problem, minimal usage, and overall picture before necessary principles, subsystems, and engineering practices. Use the coverage table to track explanation locations, check results, and gaps per question. Introduce prerequisites when first needed.

Within the established audience, scope, and delivery format, independently choose the outline, investigation order, and explanation depth; briefly describe the approach and continue. Ask the user only if these task requirements need to change. Let the content determine chapter counts, step counts, diagrams, and length rather than imposing fixed quotas.

Once the outline is settled, create or adjust the minimal site scaffold and navigation needed for the first mechanism branch, check text and diagram rendering, and expand the site as writing proceeds. For plain Markdown, create a table of contents with relative links and explain how to read the handbook with support for its diagrams.

Keep one authoring record in the output directory containing the source version, content tree with question IDs, chapter plan, coverage table, check walkthroughs, and next steps. Cross-reference tables and walkthroughs by ID, keeping the record separate from the reader-facing narrative.

## 5. Automatically Complete a Core Mechanism Branch and Calibrate Depth

Before writing the first mechanism branch, invoke the `tech-doc-clarity` skill and follow its workflow, referenced wording rules, and self-check checklist.

Read [Writing and Depth Guide](references/writing-guide.md). First complete the overall introduction, then select a mechanism branch that explains a core behavior as an internal sample, such as cache reuse, resource admission, or representation transformation. Apply the recursive process in Section 6, progressing from a concrete problem through necessary principles, data representations, internal rules, and state changes. Complete the branch's necessary subquestions and parent-level interactions. Lifecycle walkthroughs connect these mechanisms; the mechanism sample explains how results are obtained. For a small project, it can be combined with the introduction. Introductory content explains behavior before introducing necessary internal names.

Apply the guide's checks to each question listed before writing. Fix inputs, configuration, initial state, and event order. Using only the text and agreed prerequisites, write out key steps, decision rules, state changes, and results; then change conditions that affect decisions and explain the differences. Cover the branch's necessary questions, including boundaries and interactions. For operational content, check execution steps, expected observations, and success criteria.

In the authoring record, retain scenario conditions, walkthroughs, supporting passages, and gaps by question ID. Verify the reasoning against actual source rules; expand and recheck explanations that depend on unexplained knowledge or implicit conditions. Record factual verification, learning checks, and execution verification separately. Complete feasible static checks even when the runtime environment is unavailable.

The sample calibrates depth internally and requires no user confirmation. When checks reveal gaps, automatically return to the relevant implementation and prerequisites, fill in the explanation, and repeat the reasoning. Once the checks pass, proceed directly to other core branches until the text and whole-handbook checks cover the agreed scope.

## 6. Break Down, Explain, and Validate Each Level

Use the depth and writing approach calibrated through the sample, following learning dependencies through the content tree. Apply this process at each topic's agreed depth, with explanation and validation covering both parent and leaf nodes:

1. **Introduce the whole topic and investigate.** Explain the problem it solves, its place in the parent workflow, its inputs and outputs, and its boundaries. Read relevant implementations, call relationships, configuration, examples, and tests to verify key behavior and limitations. Resolve discrepancies between documentation and code.
2. **Check and break down.** Start from the topic's previously listed questions and apply the writing guide's per-topic checks to identify prerequisites, explanation perspectives, and visualization needs. Probe key conclusions in the text for their basis, required data, and internal rules. Add unexplained parts as necessary subquestions and recursively investigate and explain them. Supply knowledge needed for the reasoning in the current or preceding chapters, linking to existing complete explanations. When stopping, cite passed question checks and explain why remaining details do not affect the goals.
3. **Explain mechanisms and interactions.** Follow `tech-doc-clarity`, using concrete examples, necessary code, and diagrams to explain decisions and state changes. After completing subquestions, return to the parent topic to connect handoffs, shared state, and mutual constraints. For a leaf topic, explain how its rules transform inputs into results.
4. **Check each question and revise.** Use the questions and scenarios established before writing, applying the same walkthrough checks as the sample. Check step by step that states carry forward, conditions remain consistent, and prose, diagrams, and source evidence support conclusions. Record supporting passages for each question, fill gaps, and recheck. Perform proportionate execution verification where feasible; otherwise, identify static checks and unexecuted parts.
5. **Update question status.** Follow the outline guide to track planned depth, factual verification, learning checks, and execution verification separately. Retain passed questions, questions needing expansion, and overview-only coverage within the same chapter. Mark a parent topic complete only after all necessary subquestions and interaction questions pass. When new facts affect other questions, revise them and mark them for rechecking.

Source references must match the fixed version and retain verified paths and symbols; prefer commit-pinned remote links. Identify local differences for uncommitted content rather than presenting a commit link as its actual version. Cite external conceptual sources and their applicable conditions. Distinguish performance figures, design-rationale claims, and teaching simplifications from verifiable facts.

When working in batches, resume from the content tree and gaps in the authoring records, identifying the current topic and unfinished explanations of parent-level interactions. If the source version changes, identify the affected scope before either updating consistently or retaining the original version. Do not mix behavior from different versions.

## 7. Check the Whole Handbook

After completing individual chapters, check the current handbook along the following dimensions, then recheck affected content after revisions:

| Dimension | What to check |
| --- | --- |
| Learning continuity | Follow the recommended reading routes: readers have the knowledge needed on reaching each section and can connect individual mechanisms into complete workflows |
| Goal attainment | Check each ability promised on the home page: the text supports explaining mechanisms, performing operations or modifications, and checking results; a table of contents, source links, and exercises do not replace explanations |
| Content coverage | Compare the content inventory, question list with IDs, and text item by item; necessary subquestions and parent-level interactions have check results, question removals or depth changes have reasons, and shared mechanisms have a primary explanation |
| Factual consistency | Versions, terminology, interfaces, default behavior, and numbers agree; diagrams, prose, examples, and source evidence align |
| Depth and balance | Passed questions have complete conditions, intermediate reasoning, and supporting passages; boundaries and changed conditions cover key decisions; chapter status reflects question status, and stopping reasons and unfinished items are accurate |
| Connections and repetition | Later chapters explain mechanisms or differences, connect knowledge, or support operations; passages that only repeat an overview are consolidated or replaced with references |

Read the whole handbook using the `tech-doc-clarity` self-check checklist, revise identified writing issues, and recheck the changes. Verify revisions affecting technical meaning against the source evidence.

Return to the parent-level interaction questions established during planning. Using only the text and agreed prerequisites, explain a complete task, analyze a failure, or determine the impact of a change. Use the same conditions for recurring scenarios across chapters; list changed conditions as separate branches and check subsequent states. Record walkthroughs and supporting passages, check differences in other major modes, and retain unanswered questions as incomplete.

When necessary content is missing or key facts await verification, continue investigating, writing, and rechecking. If source access, environment, or execution-budget limits prevent progress on an item, record the specific blocker and unfinished work, and complete unaffected content. Deliver partial results only when further progress is blocked, preserving chapters that have reached the agreed depth and identifying outlines, overviews, unverified material, and next steps.

## 8. Complete and Validate the Deliverables

Finish the text and supporting files in the agreed directory. Complete the home page, learning paths, chapter navigation, glossary, and source index. Give tutorials, mechanism explanations, and reference material their own entry points so readers need not read an entire parameter catalog sequentially.

A documentation site includes the configuration, dependency information, and reproducible local instructions needed to build and run it. Prefer reusing existing components. Select diagrams, exercises, and interactive demonstrations for their learning value; do not copy unrelated components or placeholder configuration from the reference site.

- Check file and chapter links, anchors, code blocks, diagrams, and references. Address broken links even if the build reports them only as warnings.
- Run the applicable site build and inspect the home page, navigation, and representative chapters in a browser to confirm that diagrams and interactions actually work. Where animations or interactive demonstrations exist, check step-by-step viewing, displayed states, and agreement with the reasoning and results in the text. For plain Markdown, check navigation and diagrams in the agreed reading environment.
- Check that final files match the verification records, remove unfilled template content, and record actual validation and environment limitations.

Deliver the handbook entry point, applicable repository and commit, actual coverage, run instructions where relevant, validation results, and unfinished items. Source investigation is read-only by default; generating a handbook does not include changing the target project's business logic, committing, pushing, or deploying.
