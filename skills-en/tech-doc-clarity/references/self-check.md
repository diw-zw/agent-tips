# Pre-Delivery Self-Check

After completing the document, check each item. If any item fails, revise before delivering.

## 1. Terms and Symbols

- [ ] Every nonstandard term is defined on first use or links to an authoritative or existing project definition.
- [ ] Every abbreviation is expanded on first use, such as "Role-Based Group (RBG)."
- [ ] Every variable, constant, and unit in a formula is defined; readers are not assumed to remember earlier symbols.
- [ ] Diagram abbreviations, colors, and axes have legends or adjacent explanations.
- [ ] Each concept has one name throughout; there is no random switching among "component," "module," and "service."
- [ ] Coined terms are used only after definition, with consistent naming, capitalization, and Chinese/English forms throughout.

Example:

```text
❌ Introducing A will significantly reduce the system's overall B.
✅ Here, A is the number of new requests per second (req/s), and B is P99 latency (ms).
   After rate limiting is introduced, B falls from 800 ms to 200 ms.
```

## 2. AI-Style Prose and Empty Expressions

- [ ] Words whose removal would not change the reader's judgment have been removed, such as "empower," "leverage," "closed loop," "seamlessly," or "robust."
- [ ] "Significantly," "substantially," and "dramatically" either have measurements, ranges, or test conditions, or have been removed.
- [ ] No paragraph piles up parallel phrasing or metaphors to sound impressive without conveying information.
- [ ] Each paragraph makes a claim that can be verified or challenged, rather than merely setting a mood.

Example:

```text
❌ This proposal empowers the underlying architecture to deliver an end-to-end closed loop,
   significantly enhancing system robustness.
✅ This proposal moves rate limiting from the gateway into the service process, eliminating
   one cross-node call. Under a load test at 100,000 QPS, the error rate fell from 1.2% to 0.05%.
```

## 3. Specificity

- [ ] Actions readers cannot carry out have been replaced with concrete steps, inputs, outputs, or responsible parties.
- [ ] Key terms have examples; an abstract definition is immediately followed by a small example or counterexample.
- [ ] Numbers include units, conditions, and the statistic used, such as mean or P99.
- [ ] "Industry best practice" is not a substitute for reasoning; any such reference includes a source or data.

## 4. Structure and Reader Perspective

- [ ] The opening identifies the intended audience, the problem to solve, and assumed prior knowledge.
- [ ] The order follows how readers need to learn, not how the author thought through the problem: conclusion or context first, details afterward.
- [ ] Long documents have a table of contents, with no circular dependencies between sections or use of later concepts before they are introduced.

## 5. Corrections and Defensive Content

- [ ] For statements rejected in this revision, the first question was whether they belong in the document, not how to turn them into negations.
- [ ] There are no warnings such as "Note that X is not Y" unless readers are genuinely likely to misunderstand that relationship.
- [ ] Paragraphs, conclusions, and legends derived from rejected claims have also been corrected or removed, rather than only editing the original sentence.

## Final Check

Read the document once from beginning to end as if you had never participated in the discussion. Any place that makes you guess the author's meaning needs revision.
