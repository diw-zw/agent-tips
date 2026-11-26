---
name: tech-doc-clarity
description: Prevents readability problems such as empty AI-style prose, undefined coined terms, and unexplained symbols when writing or revising technical proposals, design documents, and RFCs. Also use when the user requests a self-check or wants to remove an AI-written feel from a document. Not for formatting-only proofreading, grammar correction, or code review.
---

# Tech Doc Clarity

Writing and self-check guidance for technical proposals, design documents, and RFCs. The goal is for the intended reader to understand each claim on the first reading without guessing definitions that exist only in the author's mind.

Focus on three common problems:

1. Empty AI-style prose: impressive-sounding language that does not affect the reader's judgment.
2. Coined terms: names invented in the document that readers do not know and that are never defined.
3. Unexplained symbols: for example, the author has `B = A + C` in mind and uses `A` in the text without telling the reader what `A` means.

## Core Rules

1. **Reader first:** Before writing, identify the intended audience and what they already know. Every concept must either be familiar to that audience or defined on first use.
2. **Remove words that add no information:** Remove empty modifiers such as "empower," "leverage," "closed loop," "seamlessly," and "robust." Replace them with concrete objects, actions, measurements, or trade-offs.
3. **No undefined coined terms:** If a new term is necessary, define it in one sentence on first use. Keep its name, capitalization, and Chinese/English form consistent throughout.
4. **Symbols are terms:** Define every variable, abbreviation, and unit in a formula or diagram at or immediately next to its use. Do not assume readers remember symbols when the prose refers to them.
5. **One term per concept:** Do not switch among synonyms for the same concept, such as casually interchanging "component," "module," and "service."
6. **Example before abstraction:** Introduce a new concept with a small example or counterexample, then give the abstract definition.
7. **Consider deletion before rewriting a correction:** When the user rejects a statement, first decide whether it needs to remain in the document. If it was an assumption introduced during writing, delete it. Rewrite it as a correct statement only if readers might genuinely misunderstand; avoid defensive patches such as "Note that A is not B."

## Workflow

- Before writing: Identify the audience, what readers know and do not know, and the questions the document must answer.
- While writing: Maintain a glossary as you go. Define every term, abbreviation, and symbol on first use.
- Before delivery: Follow the checklist in [references/self-check.md](references/self-check.md) and revise the document.

## References

- [references/wording-rules.md](references/wording-rules.md): Always read before generating a document.
- [references/self-check.md](references/self-check.md): Pre-delivery checklist and good/bad examples. Must be completed before finishing a writing task.
- [references/style-guides.md](references/style-guides.md): Links to authoritative technical writing guides from Google, Microsoft, and others. Read when deeper guidance is needed on clarity, document structure, terminology, or Chinese/English typography.
