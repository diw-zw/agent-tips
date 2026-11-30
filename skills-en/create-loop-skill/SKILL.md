---
name: create-loop-skill
description: Asks the user for the information needed to build a looping workflow, defines the steps in each round, completion conditions, and cross-round records, then generates an executable Skill file from a general loop template. Use when the user wants to create a loop skill, turn repetitive work into a looping skill, or generate a Skill for an existing loop requirement. Not for directly executing the target loop.
---

# Create Loop Skill

Work in this order: understand requirements → define the loop model → generate from the template → validate and deliver. The output is a Skill describing a concrete looping workflow, not a template still waiting to be filled in.

## 1. Ask for Necessary Information

First read the user's requirements, existing conversation, relevant Skills, and project conventions. Then ask for missing information. Ask only questions that affect execution, and reuse answers that are already clear.

| Information | Questions to Resolve |
| --- | --- |
| Goal and scope | What does the loop process? What result is expected? What is outside the scope? |
| Steps in each round | What happens in each round, and in what order? Which Skills, tools, or commands are called? How does each step pass its results to the next? |
| Completion and stopping | What evidence establishes completion? When is user intervention needed? Are there round or time limits? |
| Preparation and records | What must be prepared before starting? Which information stays fixed, and which state must persist across rounds? |
| Deliverables and location | What is delivered at the end? Where should the Skill be stored? For code changes, should each round create a commit after validation? |

Use a question tool or ask directly based on the current gaps. Do not treat the table as a questionnaire requiring an answer to every row. Suggest a name and location based on the requirements and repository conventions. Clarify key behaviors before generating the body if they remain unclear.

For example, if the user only says, "Create a Skill that repeatedly runs tests and fixes failures," first confirm the test scope, fix scope, passing criteria, and whether to commit each round. If the test command can be determined from project configuration, verify it directly rather than asking the user to provide it again.

## 2. Define the Loop Model

Before applying the template, establish the following execution relationships:

1. **Before the loop.** Identify one-time input checks, scope confirmation, initial state, and dependency preparation.
2. **Each round.** List the actual steps, specifying each step's inputs, executor, outputs, and how those outputs determine the next action. The loop does not have to follow "check → analyze → fix."
3. **Decision points.** Specify after which step completion is checked. If later actions change the object being checked, determine how subsequent validation or the next round's checks will cover the latest result.
4. **Cross-round state.** Distinguish fixed information from changing information. Retain only records needed for subsequent execution, such as the baseline, current version, unresolved issues, processed items, or validation results.
5. **Exit paths.** Distinguish successful completion, decisions needed from the user, execution failure, and budget exhaustion. Define what each exit delivers.

Read available dependency Skills or tool documentation to verify inputs, outputs, and preconditions. Pay particular attention to how versions, files, permissions, and context pass between steps. Reuse the dependencies' judgment criteria rather than rewriting them to compose the workflow.

Progress should have concrete evidence, such as changes in unresolved issues, unprocessed items, or target metrics. Loops waiting for external progress also need a waiting mechanism and timeout. Do not treat a temporary lack of change as failure.

Briefly explain the resulting workflow and key trade-offs to the user. Proceed to generation when the information is sufficient; ask first if choices affecting control flow remain unresolved.

## 3. Generate Files from the Template

Before generating, read the [loop template](references/loop-template.md) and write the established execution model using this structure:

1. Overall workflow.
2. Before the loop.
3. Loop: stop conditions first, followed by the steps in each round.
4. After the loop.
5. Additional notes, when there is distinct content to include.
6. References, when there are dependencies or reference materials.

When generating:

- Replace template placeholders with concrete operations, decision criteria, state, and deliverables. Adjust the number and order of steps in each round, and remove inapplicable content and empty sections.
- Put conventions in the steps where they apply. Keep only necessary cross-stage conventions in additional notes, rather than repeating generic defensive instructions.
- Distinguish the Skill's fixed behavior from runtime inputs. The actual branch or file scope may be confirmed at runtime, but control flow, required parameters, and how to handle missing parameters should be clear at generation time.
- Generate recording steps based on the user's confirmed needs. If each round requires a commit, place it after fix validation and explain its scope, records, and the version used in the next round. Do not add commit steps to non-Git workflows.
- Actually create `<skill-name>/SKILL.md` in the target directory. Use lowercase letters, digits, and hyphens for the name, with no more than 64 characters. The description should briefly state the capability and trigger scenarios, with no more than 1024 characters.
- Follow the target repository's conventions for supporting files, such as `agents/openai.yaml`. Keep the body under 500 lines, and move only necessary detailed material into `references/`.

This phase generates files; it does not run the generated loop. If a Skill with the same name already exists, first confirm whether to update it or use a new name.

## 4. Validate and Deliver

Walk through the generated workflow statically:

| Scenario | What to Check |
| --- | --- |
| Initial conditions are already satisfied, or there is nothing to process | Can it deliver as specified without inventing unnecessary actions? |
| One round makes progress | Does the next round receive the latest object and necessary records? |
| The goal is reached | Does the completion evidence match the final deliverable, and is any required validation still incomplete? |
| A dependency fails, progress is blocked, or the budget is exhausted | Can it stop explicitly while preserving progress, and distinguish this from successful completion? |

Also check:

- The overall workflow, per-round steps, stop decisions, and final deliverables are consistent.
- Dependency calls have the necessary context, and reference paths are valid relative to the generated files.
- Frontmatter, name, and directory are consistent, and template placeholders and authoring prompts have been removed.
- Conditional behaviors, such as commits, publishing, waiting, or user approval, come from confirmed requirements.

Revise the generated files directly when issues are found. Deliver file paths, brief usage instructions, and actual validation results. Distinguish static walkthroughs from real execution.

## References

- [Loop template](references/loop-template.md): Structure and authoring guidance for the target Skill.
