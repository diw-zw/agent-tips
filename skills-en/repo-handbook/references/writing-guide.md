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

A core mechanism is explained sufficiently when readers can use the text to explain how a concrete scenario reaches its result and determine how behavior changes when a key condition changes, rather than merely restating its purpose.

Choose details around the learning questions, retaining implementation evidence needed to derive results. Use the outline guide to decide when to split or stop expanding; source entry points support optional investigation beyond the current goals.

For a cache of computation results, first explain which inputs determine the result and when reuse is valid. Then use two requests to show how keys match, how cached data is located, which computation reuse avoids, and when data is invalidated or released. Continue expanding matching and reclamation rules that affect the result; ordinary container wrappers can be indexed.

## Check Each Topic

Apply these checks to every important topic, including both parent and leaf topics. Automatically investigate source code, supply prerequisites, break down subquestions, and revise the text to address gaps. Continue to the next branch after completing the current one. These questions guide investigation and writing; choose headings according to the content:

| Question | Decision to make |
| --- | --- |
| Does this topic need further breakdown? | Which mechanisms, decisions, or state changes need independent explanations, and how do they support the current goal? If the explanation is sufficient, state the basis for stopping |
| What prerequisites are needed? | What readers already know, what to introduce here, and what to link to in topics already explained |
| Which aspects need explanation? | Choose objects and representations, inputs and outputs, state and decisions, constraints, trade-offs, or operating instructions according to topic type |
| How do the parts interact? | Who consumes whose output, who modifies state, the handoff order, and mutual constraints |
| Is the explanation sufficient? | Whether each question listed before writing has passed its checks, whether the text supports intermediate reasoning and key changes in conditions, and which steps remain unexplained |
| Which relationships need visualization? | What prose struggles to convey and which judgment a diagram or demonstration should help readers make |

## Check Questions Established Before Writing

Answer each question in the original list, checking key decisions, necessary boundaries, and parent-level interactions. Checks may reuse examples from the text, but use changes in conditions selected in advance to test whether readers can apply the explanation to a different case. Checking a default value or restating a purpose establishes only that fact's verification status.

1. **Fix the conditions.** Record question IDs, inputs, effective configuration, initial state, and event order. If a missing condition could change the result, investigate it or derive separate cases. Label teaching assumptions and retain rules that affect the current learning goal.
2. **Reason from the text alone.** Write out each step as "state before → triggering event → decision and its basis → state after," citing specific text sections. Derive intermediate conclusions that the question asks readers to explain, such as hit lengths or admission outcomes, from the rules in the text. Give units and calculations for numbers; show how representations, indexes, or shapes correspond across data transformations. When required domain principles exceed readers' existing knowledge, explain their role and the material needed for the reasoning in the current or preceding chapters.
3. **Check continuity and changes.** Carry each step's state into the next and use the same conditions across chapters. Treat changes to arrival order, budgets, configuration, or other conditions as separate branches and derive their consequences. Choose boundaries that affect key decisions rather than changing irrelevant inputs.
4. **Verify and assess.** Check implementations, callers, and tests to confirm the rules and boundaries used in the text. Mark a question as needing expansion if steps skip internal decisions, conditions change partway through, or answers require unexplained domain knowledge. Automatically trace the missing evidence, revise the text, and recheck. Retain facts that remain unverifiable as awaiting verification, record the blocker, and continue with content that does not depend on those facts.

For each question, retain conditions, reasoning, results, supporting passages, and gaps; link to a complete walkthrough already in the text where available. Identify the question IDs covered by shared scenarios. Subquestions check their own mechanisms; parent-level interaction questions check handoffs and shared state. Record site-build results, factual verification, and execution verification separately.

### Example: From Budget Names to Actual Decisions

This simplified teaching model illustrates the check process, not a particular project's scheduling algorithm. The question is: "Why does C wait this round, and can it run next round?" Fix these conditions:

- Attempt admission in A, B, C order. The first request that fails a condition stops scanning for this round.
- Each round has a compute budget of 6 work units. The resource pool initially has 5 free slots and no running tasks.
- A needs 4 work units and 3 slots; B needs 3 work units and 2 slots; C needs 2 work units and 1 slot. Both budgets must suffice.
- Slots remain occupied until a request completes. A completes at the end of this round and releases all its slots before the next round; no other arrivals or state changes occur.

| Step | Decision and reason | Remaining compute budget (work units) / free slots (count) |
| --- | --- | --- |
| Try A | 4 ≤ 6 and 3 ≤ 5; admit A | 2 / 2 |
| Try B | 3 > 2; stop scanning; C has not been checked | 2 / 2 |
| Execute and complete A | This round's batch is A; release 3 slots | Round ended / 5 |
| Try B next round | Reset compute budget to 6; admit B | 3 / 3 |
| Then try C | 2 ≤ 3 and 1 ≤ 3; admit C; this round's batch is B, C | 1 / 2 |

Change the failure rule to "skip and continue scanning," retaining the other initial conditions. After admitting A in the first round, B is skipped; C satisfies 2 ≤ 2 and 1 ≤ 2, so the batch becomes A, C, with 0 work units and 1 free slot remaining. C originally waited because scanning stopped, not because its own resource demand was too high.

This example checks admission and continuity across rounds. An actual handbook must apply verified project rules and cite supporting passages. Other planned questions, such as cache reuse or cancellation during execution, still require their own checks.

## Organize Explanations by Chapter Type

These are writing approaches, not a uniform subheading template:

- **Overview**: Real tasks and project value → minimal usage → capability boundaries → architecture and complete workflows → further reading entry points.
- **Mechanism explanation**: Why it is needed → its place in the whole system → inputs, processing, outputs, and state → key trade-offs and limitations → examples and implementation evidence.
- **Practical tutorial**: Applicable scenarios and prerequisites → actions → expected observations → how to check results → common failures and recovery.
- **Reference material**: Group by purpose; explain meaning, default or derived behavior, constraints, interactions, and applicable versions, linking back to mechanism chapters.

Start a core mechanism with a concrete problem or scenario, providing enough inputs, conditions, and intermediate changes to derive the result. As relevant to the mechanism, check whether the explanation covers:

- **Objects and representations**: What is processed, what the relevant data or state represents, and how it is related; use concrete values, layouts, or indexes to show correspondence before and after transformations.
- **Processing and decisions**: How transformations, choices, or handoffs occur and why a branch is taken; where state exists, explain rules for its creation, sharing, modification, and release.
- **Constraints and consequences**: Which conditions must hold and how changes or violations are handled.
- **Design trade-offs**: What problem is solved, what costs or limits are introduced, and what evidence supports the explanation.

These are checking perspectives, not mandatory subsection headings. Overviews, tutorials, and references follow their own goals. Function names, call arrows, and conclusion tables can support an explanation, but the basis for intermediate decisions still needs to be explained; source entry points support further exploration.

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

Identify the question a visualization should answer while planning the topic, then build it alongside the text after verifying the mechanism. Choose a format according to the relationships being explained:

- Architecture diagrams show responsibilities, boundaries, and connections.
- Sequence or flow diagrams show handoffs, decisions, and results.
- State diagrams show transitions and their triggers.
- Data-layout diagrams show field meanings, shapes, and ownership.
- Step-by-step demonstrations or animations show state evolution across repeated selection, resource allocation and release, or concurrent interleavings.

Tie each diagram to a learning question, define arrows and symbols, and connect it to a verified walkthrough in the text. Overview diagrams show responsibilities and boundaries; mechanism diagrams show before-and-after states, mappings, or decisions, such as tree-node splits, index-to-storage mappings, or the order of cache writes and subsequent lookups. Use prose or static diagrams directly when they are sufficient.

When multiple state changes or operational feedback need to be demonstrated, provide an animation or interactive demonstration that readers can pause and inspect step by step. Show the current state, event, and reason for each change. Allow key inputs to be adjusted where comparing conditions is useful, and provide static steps or prose so the mechanism can be understood without operating the demonstration. State teaching assumptions and omissions, distinguish teaching models from real execution results, and use the same scenario as the text to check decisions, states, and final results.

Where exercises are useful, test application by changing conditions, predicting results, or explaining failures, with the text providing the reasoning. Select exercises according to learning needs rather than requiring them in every chapter.

## Clear Writing and Source Entry Points

- Use the project's existing terminology; original English names may be retained. Explain new abbreviations, symbols, and terms on first use, keep names consistent, and avoid awkward literal translations and undefined shorthand.
- Explain cause and effect in complete sentences, leading with conclusions before conditions and exceptions. Use tables and lists for comparisons, steps, and lookup rather than compressing a continuous explanation into a terminology list.
- Describe concrete behavior and consequences with fewer judgments and slogans. Instead of calling something a "clever design," explain what work it reduces and what trade-off it introduces. Do not substitute "this is all you need to know" for the actual scope of applicability.
- Explain current behavior first. Discuss history only when it helps readers understand compatibility or trade-offs.
- Add summaries where useful and show how the content connects to the whole system. Cross-reference shared context instead of copying it into every chapter.
- Source indexes should explain where to start, what to focus on, and which question the code answers, rather than merely listing file names. Provide commit-pinned links when source code is remotely accessible; otherwise, retain accurate paths.

For example, "Scheduling entry point: see how one loop iteration consumes the queue and hands work to the executor" helps readers continue learning more than a bare directory entry does.
