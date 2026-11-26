# Wording Rules and Rewrite Examples

## 1. AI-Style Prose

Test: If you delete this word or sentence, does the reader's judgment change? If not, delete it.

This guide calls words that do not affect the reader's judgment "zero-information words."

Common examples, not an exhaustive list:

- In Chinese: 赋能 (empower), 抓手 (lever), 闭环 (closed loop), 对齐 (align, when overused), 颗粒度 (granularity), 底层逻辑 (underlying logic), 心智 (mindset), 生态 (ecosystem), 护城河 (moat), 降本增效 (reduce costs and increase efficiency), 一体化 (integration), 深度融合 (deep integration), 强大的 (powerful), 优雅的 (elegant), 显著的 (significant), 极大的 (enormous).
- In English: seamlessly, leverage, robust, elegant, powerful, cutting-edge, holistic, streamline, supercharge, game-changer, unlock, deep dive.

Rewrite by replacing adjectives with verifiable information.

```text
❌ Provides powerful extensibility.
✅ Supports loading new routing rules without restarting the process;
   measured hot-reload time is < 100 ms.

❌ This design is very elegant.
✅ This design separates protocol parsing from business routing;
   adding a protocol changes only one file.
```

These are not blanket-banned words. "Robust" may remain when followed by specific failure modes and test results; the problem is using the word instead of evidence.

## 2. Coined Terms

Rules:

1. Prefer established industry or project names over inventing a near-synonym for the current document.
2. If a new term is necessary, define it in one sentence on first use: "X means..."
3. If the term comes from project documentation, an issue, or an earlier discussion, link to the source.
4. After defining it, use one consistent form. Do not call the same thing "scheduler," "Scheduler," and "scheduling module."

```text
❌ We introduce a dynamic affinity model to solve cold starts.
✅ We introduce a "dynamic affinity model": a scheduling policy that adjusts
   the placement of Pods relative to cache nodes based on the request
   distribution over the last 5 minutes, to address cold starts.
```

## 3. Symbols, Formulas, and Abbreviations

Rules:

1. Symbols are terms: define variables, constants, and units on first use.
2. For complex formulas, immediately follow them with a variable table or a "where..." explanation for each element.
3. Expand abbreviations on first use; the abbreviation alone may be used afterward.
4. Use the same notation in diagrams and prose. Add any missing legends first.

```text
❌ Given B = A + C, B rises when A rises.

✅ Let:
   A = the number of requests waiting in the queue
   C = the number of requests currently being processed
   B = the total current backlog in the system, B = A + C

   When A rises while C remains unchanged, B rises by the same amount.
```

Checking technique: Examine each symbol from a new reader's perspective. Ask, "If I started reading at this paragraph, would I know what this means?" If not, add a definition.

## 4. One Term per Concept

Varying synonyms to avoid repetition is common in general writing, but undermines precision in technical documents:

- If "component," "module," and "unit" refer to the same thing, choose one throughout.
- In mixed Chinese/English text, keep one primary name. Use the other only in the initial definition.

## 5. Example Before Abstraction

Abstract definitions can make readers nod without understanding. Suggested order:

```text
❌ A batch executor is an abstract execution unit that supports task dependency graph scheduling.
✅ Batch executor: submit 100 translation tasks that depend on 10 model-loading
   tasks. The executor loads the 10 models first, then schedules the 100
   translation tasks in parallel.
   More formally, it is an execution unit that schedules tasks by a dependency graph.
```

## 6. Avoid Overly Defensive Corrections

Scenario: The user points out that a statement in the document is wrong.

Before correcting it, ask two questions:

1. Did this statement need to be in the document at all? If it was an assumption, association, or unnecessary background introduced during writing, delete it.
2. Is a reader genuinely likely to misunderstand this point? Only if the answer is yes should you rewrite it as a correct fact or retain a clarification.

Rules:

- A negation is not a fix. Changing an incorrect claim into "Note that A is not B" reassures the author without helping the reader.
- The user is often rejecting "something you wrote," not identifying "knowledge the document must contain." Keep those distinct.
- After correcting a statement, check derived content: update paragraphs, conclusions, and legends based on the mistake, not just the original sentence.

Example:

```text
Original (introduced by the author):
  A is B, therefore xxx.
User correction: A is not B.

❌ Note: A is not B.
✅ (If the A/B relationship is irrelevant to the document) Delete the sentence
   and state the actual basis for xxx.
✅ (If the reader needs the distinction) A is not B; the actual reason is C,
   therefore xxx.
```
