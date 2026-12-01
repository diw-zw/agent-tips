# Writing and Depth Guide

## Decide Where Details Belong

| Level | Suitable content | What readers should gain |
| --- | --- | --- |
| Main narrative | Responsibilities, workflows, key states, contracts, design trade-offs, and necessary constraints | Ability to explain how the system works and use it correctly |
| In-depth topics | Core algorithms, complex state transitions, and important implementation differences | Understanding of the implementation behind behavior and ability to analyze specific issues |
| References and indexes | Parameters, interfaces, variant catalogs, file and symbol entry points | Quick lookup and starting points for further source investigation |

To decide whether a detail needs explanation, ask: would omitting it cause readers to misunderstand behavior, use the project incorrectly, fail to explain a key trade-off, or lack an entry point for further investigation?

- Explain details that affect the main learning goals in the main text.
- Put details specific to certain modes in in-depth topics, stating their applicability and linking to them from the main text.
- Summarize repeated implementations and routine helper logic with indexes; do not omit important semantic differences along with them.
- Do not omit correctness, security, data, or compatibility constraints merely because they arise rarely, or hide them only in appendices.

Avoiding excessive code detail means omitting implementation details unrelated to the learning questions, not omitting the reasoning needed to understand a mechanism. Stop investigating more deeply when the section's questions are answered, key behavior, constraints, and differences are explained, and readers know how to verify and continue exploring. A newly encountered function or field is not, by itself, a reason to expand the explanation.

For example, a caching chapter can first walk through a sequence of accesses to show how entries are created, reused, allocated, and released, then explain keys, invalidation rules, state ownership, and capacity and consistency costs. Ordinary container wrappers can be indexed; invalidation order that affects consistency deserves an explanation even if it occupies only a few lines.

## Organize Explanations by Chapter Type

These are writing approaches, not a uniform subheading template:

- **Overview**: Real tasks and project value → minimal usage → capability boundaries → architecture and complete workflows → further reading entry points.
- **Mechanism explanation**: Why it is needed → its place in the whole system → inputs, processing, outputs, and state → key trade-offs and limitations → examples and implementation evidence.
- **Practical tutorial**: Applicable scenarios and prerequisites → actions → expected observations → how to check results → common failures and recovery.
- **Reference material**: Group by purpose; explain meaning, default or derived behavior, constraints, interactions, and applicable versions, linking back to mechanism chapters.

Do not explain core mechanisms solely through terminology lists, call sequences, or tables of conclusions. Choose a suitable problem or scenario to explain why the mechanism is needed, how it processes inputs, who owns and modifies state, how results are produced, and what happens when key constraints change. Explain why control passes to the next step, what is handed over, and what would happen without that step. Source entry points support further exploration; they do not replace answering the learning questions in the text.

Use analogies to build intuition, not to replace accurate descriptions; explain where they stop applying. Do not require everyday analogies, common misconceptions, Q&A, or summaries in every section, since a fixed format can create repetition.

## Source Code and Facts

- Explain the mechanism in prose first, then provide the smallest sufficient code excerpt. Snippets support specific conclusions rather than reproducing large blocks in file order.
- Identify the source and omitted portions of real excerpts. Distinguish teaching pseudocode and added commentary from original code; do not call rewritten snippets verbatim source.
- Keep key conclusions traceable through relative file paths and symbols at the fixed version, with code or test references as needed. Use line numbers only after checking them; a link on every sentence is unnecessary.
- Distinguish current behavior, intended contracts, and design motivations. Source code establishes how something executes, not necessarily why its author chose it. Without design records, present rationale as analysis rather than inventing author intent.
- Claims about correctness, performance, and supported scope must not exceed the evidence. Distinguish design goals, verification scope, and actual limitations. Scenarios shown in tests do not automatically establish the full supported scope; declared configuration defaults may differ from effective values, so verify actual derivation and consumption.
- State the environment, workload, and measurement evidence behind performance and capacity claims. Separate teaching numbers from actual measurements; illustrative animations cannot prove real execution timing or performance.

## Examples, Diagrams, and Validation

Reuse examples across chapters where practical, retaining only the information each chapter needs. A practical tutorial follows one complete path through environment setup, operations, and result checks. Give other deployment methods or variants separate entry points rather than switching between them without explanation during the steps.

For commands, state where to run them, environment requirements, necessary inputs, expected observations, and how to judge success. Mark examples and tests that were not run; do not present expected or illustrative output as measured results. Run validation within the permitted environment and scope; confirm first when external services, credentials, data changes, or expensive resources are involved.

Choose diagrams according to the relationships being explained:

- Architecture diagrams show responsibilities, boundaries, and connections.
- Sequence or flow diagrams show handoffs, decisions, and results.
- State diagrams show transitions and their triggers.
- Data-layout diagrams show field meanings, shapes, and ownership.

Give each diagram a clear explanatory purpose. Define arrows and symbols, and ensure abstracted relationships correspond to the implementation. Do not fill an overview diagram with function names or repeat the prose just to add a diagram.

Add interactive demonstrations only when static diagrams cannot adequately convey state evolution or operational feedback. State whether they are teaching models or actual runtime results. Exercises should test understanding and application, not memorization of incidental variable names or source line numbers.

## Clear Writing and Source Entry Points

- Use the project's existing terminology; original English names may be retained. Explain new abbreviations, symbols, and terms on first use, keep names consistent, and avoid awkward literal translations and undefined shorthand.
- Explain cause and effect in complete sentences, leading with conclusions before conditions and exceptions. Use tables and lists for comparisons, steps, and lookup rather than compressing a continuous explanation into a terminology list.
- Describe concrete behavior and consequences with fewer judgments and slogans. Instead of calling something a "clever design," explain what work it reduces and what trade-off it introduces. Do not substitute "this is all you need to know" for the actual scope of applicability.
- Explain current behavior first. Discuss history only when it helps readers understand compatibility or trade-offs.
- Add summaries where useful and show how the content connects to the whole system. Cross-reference shared context instead of copying it into every chapter.
- Source indexes should explain where to start, what to focus on, and which question the code answers, rather than merely listing file names. Provide commit-pinned links when source code is remotely accessible; otherwise, retain accurate paths.

For example, "Scheduling entry point: see how one loop iteration consumes the queue and hands work to the executor" helps readers continue learning more than a bare directory entry does.
