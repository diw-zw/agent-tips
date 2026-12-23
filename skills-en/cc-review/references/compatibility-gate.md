# Compatibility Gate

Decides whether existing behavior should be preserved, and whether such a claim can become a formal finding or a suggested fix. This is not a defect-scanning checklist; it constrains how suggestions are produced and how candidates are filtered.

## When to use

Apply this gate when any of the following occurs:

- A candidate or suggested fix asks to preserve, pass through, or stay compatible with old behavior that conflicts with this change
- A suggestion adds a defensive branch, dual implementation, migration switch, or feature flag
- A review comment asks to change this implementation on the grounds of "keep behavior consistent", "avoid breaking existing callers", "defensive programming", or "we may need to support it later"

Skip it otherwise; the gate should not add review overhead on its own.

Core principle: **"preserve existing behavior" needs both proof and weighing, and compatibility may be suggested only when both steps pass.**

## Step 1: Prove with three questions

1. **Who depends on it?** Name the specific dependents: callers of a public API or protocol, released versions, persisted data, external system agreements, project guideline provisions, or explicit user requirements.
2. **What is the basis?** Name the source of the commitment. Internal implementation details, historical inputs that no validation ever guaranteed, and old behavior with no downstream dependents are not compatibility obligations.
3. **When does it end?** State the condition for removing the compatibility branch, or the data that must be migrated or cleaned up.

The burden of proof rests with the side asking to preserve existing behavior. Consistency of behavior is not a goal by itself; confirmed requirements and contracts are. A request to "stay consistent" that cannot name a dependent does not hold.

A new validation rejecting inputs that were never guaranteed does not amplify impact or break existing behavior. If such inputs do fall inside a committed contract or have real downstream dependents, proceed to step 2 instead of approving the branch.

## Step 2: Weigh the trade-off

Passing step 1 proves the dependency is real, not that changing behavior on the core path for it is justified. Compare each factor:

- **Scale of impact**. Check record and caller counts, trigger frequency and whether the core path is affected. Small scale alone cannot rule out compatibility. Even for a single caller, check whether rejection could cause irreversible loss.
- **Cost of not being compatible**: What actually happens when the input is rejected: production errors, data loss, financial loss, blocked downstream work, or only log noise. Repairable, replayable failures cost far less than irreversible data damage.
- **Cheaper alternatives**: One-off data cleanup or bulk migration, fixing downstream consumers, correcting at the write path, or monitoring plus manual handling may be cheaper than dual branches on the read path. When a cheaper alternative exists, do not choose dual paths.
- **Where the cost lands**: Compatibility logic isolated in a boundary adapter, migration script, or caller is affordable; compatibility logic inside core validation, invariants, or public contracts constrains every future rule change and is the most expensive form.

## Only three possible conclusions

- **No compatibility**. Choose this when the dependency is unproven. For a proven dependency, required constraints must still hold and either rejection has limited, recoverable consequences or a cheaper viable alternative exists.
- **Time-boxed compatibility**: The dependency is real and rejection is costly, but the branch can be isolated at a boundary. It must come with a migration method, a migration owner, and a removal condition.
- **Permanent compatibility**: All three must hold: it is a committed external contract, it cannot be eliminated by data migration or downstream changes, and rejection causes irreversible loss. If any condition fails, return to the previous two.

## Forms rejected by default

Unless all three conditions for permanent compatibility hold, do not adopt these forms:

- **Splitting by timestamp, version, or source field** (for example, allowing only records with `createTime` before a given date): it binds validation to immutable data attributes, the data cannot be migrated, and the branch can hardly be removed.
- **Defensive checks for unreachable inputs**: the input cannot be reached from an external entry point or a supported caller, and no contract requires covering it.
- **Dual paths without a removal condition**: keeping old and new implementations side by side with no removal condition or owner.
- **Reserved extension points**: abstracting interfaces, options, or switches because "we may need to support it later".

## Assessment examples

**Historical dirty data asks for a pass-through.** An entry point did not validate a class of invalid input and the validation is now added; a small amount of such data exists and downstream would reject it. The three questions may be answerable (downstream is a dependent), but the scale is small, failures are replayable, bulk cleanup is cheaper, and the cost lands in core validation. Conclusion: no compatibility; fix the data first.

**External contract change.** A published interface's response structure must change, some external callers cannot be modified, and rejection would break their business irrecoverably. All three conditions hold, so permanent compatibility is justified, with an explanation of why migration is infeasible.

**Isolatable migration window.** Internal callers can be changed but need a release schedule. Conclusion: time-boxed compatibility, with adaptation in the caller or at a boundary layer, a named migration owner and removal date, and a single rule in core validation.

## Common claims and how they are handled

| Claim | Handling |
| --- | --- |
| Keep behavior consistent | Consistency is not a goal; require the dependent and the commitment source, otherwise the claim does not hold |
| Add a guard for safety | Does not hold when the input cannot be reached from an external entry point or a supported caller |
| We may need to support it later | An out-of-scope requirement; do not report it and do not use it to justify extension points |
| Downstream will throw errors | Repairable, replayable failures are not irreversible loss; compare the cost of fixing data and downstream first |
| If there are dependents, compatibility is required | Passing step 1 is not a conclusion; step 2 and an explicit conclusion are required |
