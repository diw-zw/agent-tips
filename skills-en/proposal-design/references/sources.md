# Sources and Applicability

This skill organizes the following materials into a workflow of "confirm purpose and boundaries → design → review over multiple rounds." The three review rounds and limits on additional revision cycles are this skill's default workflow choices, not a standard jointly prescribed by these sources or an experimentally proven optimal number of rounds.

AI engineering articles describe experience from particular teams and tasks; they cannot guarantee results for every project. Traditional engineering references supplement design and delivery principles. Before adopting a specific technical recommendation, confirm that its version, environment, and constraints apply to the current project.

1. [Patterns for Reducing Friction in AI-Assisted Development](https://martinfowler.com/articles/reduce-friction-ai/), by Rahul Garg, published on Martin Fowler's website.
   - Used for: project context, design before implementation, team conventions, and decision records across sessions.
   - Limitation: The author presents a practical framework, not empirical proof of universal effectiveness.
2. [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/).
   - Used for: goals and non-goals, alternatives, trade-offs, prototype validation, and document depth proportionate to complexity.
   - Limitation: An account of organizational practice; do not copy its document length or review process mechanically.
3. [Architectural decision record process](https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html), AWS.
   - Used for: recording decision context, rationale, and consequences; identifying owners; and preserving changes to accepted decisions.
   - Limitation: Follow the full lifecycle only when the project uses ADRs. Do not require an additional documentation system for every proposal.
4. [Input Validation Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html), OWASP.
   - Used for: trust boundaries, syntactic and semantic checks, and the distinction between valid input and authorization.
   - Limitation: Not a reason to repeat validation at every internal call. Input validation does not replace dedicated controls such as authorization.
5. [Effective harnesses for long-running agents](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents), Anthropic.
   - Used for: incremental progress, durable progress records, explicit completion criteria, and end-to-end verification; avoiding completion claims before verification.
   - Limitation: Experiments mainly concern long-running tasks and full-stack web development. Its file formats, agent roles, and commit strategy are not mandatory.
6. [Effective context engineering for AI agents](https://www.anthropic.com/research/effective-context-engineering-for-ai-agents), Anthropic.
   - Used for: retrieving high-value context on demand, preserving key decisions, and preventing loss of constraints in long sessions or context compression.
   - Limitation: Longer prompts or more agents do not guarantee reliability.
7. [Harness engineering: leveraging Codex in an agent-first world](https://openai.com/index/harness-engineering/), OpenAI.
   - Used for: accessible project knowledge, checkable architectural constraints, and feedback from logs, metrics, and tests.
   - Limitation: Do not copy its layered architecture, custom-built dependencies, or merge strategy, or build a complete agent infrastructure merely to write a proposal.
8. [Ensuring rollback safety during deployments](https://aws.amazon.com/builders-library/ensuring-rollback-safety-during-deployments/), AWS.
   - Used for: version coexistence, read/write compatibility, migration order, and upgrade/downgrade verification; rolling back code is not the same as safe recovery.
   - Limitation: Apply according to actual persistence and deployment practices. Do not impose two-phase deployment on projects without the relevant risks.
