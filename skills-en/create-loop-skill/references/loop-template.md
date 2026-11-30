# Loop Skill Template

This template provides a recommended reading structure. The prompts in each section suggest information to consider; they do not prescribe the number of items, the order of operations, or a uniform format.

- Replace `{{authoring prompts}}` with concrete content that fits the requirements. Do not leave the prompts unchanged in the generated Skill.
- Choose paragraphs, lists, subheadings, or flowcharts to suit the actual workflow. Add necessary subsections, and combine or omit inapplicable content.
- Flexible organization does not mean omitting execution criteria. The generated Skill still needs to explain what to do, how to continue, when to stop, and what to deliver.

```markdown
---
name: {{skill-name}}
description: {{Specific capability, trigger scenarios, and scope}}
---

# {{Skill display name}}

## Overall Workflow

{{Briefly explain how the workflow moves from preparation into the loop and then to final delivery. It can usually be summarized as "before the loop → loop → after the loop," using a short paragraph, list, or flowchart. Highlight the main flow without repeating the detailed steps below.}}

## Before the Loop

{{Describe the one-time preparation needed before entering the loop. This may include goals and scope, runtime inputs, dependencies and execution conditions, initial state, a fixed baseline, or cross-round records.
Choose the preparation work needed for the task, deciding its number and order. Keep brief or omit anything already clear or requiring no preparation.}}

## Loop

### Stop Conditions

{{It is generally useful to consider the following three categories. Select, combine, or extend them for the task; they do not each need a separate section:

- Successful completion: What result means the goal is reached, what evidence establishes it, and when is it checked? If relevant, explain what happens when the initial conditions are already satisfied or there is nothing to process.
- Termination: What circumstances prevent further progress for now, such as a decision needed from the user, a dependency failure, or repeated attempts without progress? Consider explaining the decision criteria, which progress to retain, and how to hand off the work.
- Loop budget: Are rounds, time, or resources limited? When a budget is specified, explain how it is measured, when it is checked, and what happens when it is exhausted. If there is no fixed limit, explain which conditions end the loop.

The specific conditions should match the decision points in the per-round steps and distinguish reaching the goal from exiting before completion.}}

### Steps in Each Round

{{Describe each round according to the actual control flow, without fixing the number of steps or assuming an order such as "check → analyze → fix." Use numbered steps, responsibility-based subsections, or branching flows as appropriate.

When describing an operation, include inputs, Skills or tools, actions, outputs, and their uses as needed. These details help explain the step; they do not require an "input / execution / output" format for every step.

At each decision point, make the next action clear, such as continuing, branching, waiting, retrying, or exiting. Expand validation, recording, and version updates as needed. Define the round boundaries, where the next round starts, and which state it reads. Include actions such as creating commits only when explicitly required.

If an operation changes an object that has already been checked, explain when the updated result will be checked before using it to determine completion.}}

## After the Loop

{{Describe any remaining wrap-up and delivery work after exiting the loop. Choose what the task requires, such as checking final results, saving deliverables, summarizing progress, or handing off unfinished work.

Delivery may include the reason for stopping, actual deliverables and their locations, necessary execution or validation records, and remaining items. Organize these around the user's needs rather than fixing them to four items. Successful completion and early termination may have different wrap-up paths. Explain the corresponding validation for any post-loop operation that still changes the deliverable.}}

## Additional Notes

{{Optionally include cross-stage conventions that do not fit into a particular step, such as collaboration arrangements, scope boundaries, or actions requiring confirmation. Select what is relevant; omit this section if there is no distinct content.}}

## References

{{List dependency Skills, tool documentation, or reference materials as needed, briefly stating their purpose or when to consult them. Use names, links, or file paths; paths should be valid from the generated Skill's location. Omit this section if there are no relevant materials.}}
```
