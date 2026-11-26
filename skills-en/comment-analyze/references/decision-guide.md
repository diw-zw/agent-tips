# Decision Rules and Examples

Use the criteria below to assess validity, relationship to the current PR, whether action is needed before merge, and the suitability of a fix. These are decision rules, not a requirement for every project to implement every defensive mechanism.

## 1. Validity and Version Status

- **Valid:** Evidence supports the trigger conditions and behavior, which violate confirmed requirements, contracts, or project conventions.
- **Partially valid:** The core concern exists, but the impact scope, trigger conditions, or some claims are inaccurate. State which parts are valid and which are not.
- **Invalid:** Concrete counterevidence exists, such as all relevant entry points already providing the necessary guarantees, or the reviewer misunderstanding behavior in the actual version. Failure to find evidence alone is not enough for this judgment.
- **Insufficient evidence:** Requirements, configuration, implementation details, or runtime data that affect the conclusion are missing. Explain the smallest useful verification method; uncertainty does not mean there is no risk.
- **Not applicable:** The comment asks a question or expresses a preference without alleging a defect that needs verification.

For the version status recorded in the main workflow, check whether the original trigger conditions still apply. When marking an issue as "resolved in the current version," identify the fix, explain how it covers the original conditions, and state whether verification was static analysis or actual execution.

## 2. Relationship to the Current PR

| Situation | What to assess |
| --- | --- |
| Introduced by this PR | Compare the baseline and head, explaining what behavior was added or changed |
| Made reachable or amplified by this PR | Explain how new call paths, retries, concurrency, or usage scope change the risk |
| The current change depends on resolving the issue first | Can the current goal be achieved while the existing issue remains? Is there an alternative that avoids this prerequisite? |
| Unrelated pre-existing issue | This PR neither introduces nor amplifies the issue and does not depend on its resolution; follow up separately rather than demand an incidental fix |
| Out-of-scope requirement | Is this a future capability explicitly excluded from scope? Declining the extension must still preserve current security and behavioral constraints |

Compare call paths and behavior before and after the change to verify the relationship. If evidence is insufficient, mark the relationship to the current PR as "pending confirmation."

## 3. Whether Action Is Required Before Merge

### Usually Requires Action Before Merge

- The change has a reachable authorization violation, unrecoverable data error, or regression in key functionality.
- It fails to meet the current goal, acceptance criteria, compatibility commitments, or explicit hard project constraints.
- Core correctness depends on an unverified key premise. Verify it first rather than recommending merge unconditionally.

"Action" may mean a fix, narrowing the change, or withdrawing the relevant feature after confirmation; it need not mean introducing a whole new framework. Rare but severe issues cannot be deferred solely because of low probability.

### Deferral May Be Appropriate

- The item is an unrelated pre-existing issue, nonessential optimization, or future requirement that does not affect current commitments.
- Even if the issue is valid, its impact has clear limits, enforceable restrictions or mitigations exist, and the residual risk is acceptable.

A deferral recommendation must answer:

1. Why does it not compromise the current PR's goal or necessary constraints?
2. When does the risk arise, whom does it affect, and how will it be controlled during deferral?
3. What exactly should the follow-up issue address, how will it be accepted, and what conditions require action?
4. Is acceptance of the risk by a responsible owner required, and has that acceptance been confirmed?

Assess deferral using fix cost, temporary restrictions, and residual risk. When an owner must accept the residual risk, record the confirmation. If it has not been obtained, mark the recommendation as "defer, pending confirmation."

## 4. Suitability of the Fix

Compare, in order, explaining without changing code, reusing existing guarantees, making a local change, and undertaking a larger redesign. Consider compatibility, added state and dependencies, maintenance cost, and regression risk. Choose an option that meets requirements with reasonable maintenance cost; do not mechanically minimize lines of code.

To assess whether defensive measures are necessary, ask:

- Do they protect an explicit authorization, data, or operation contract, or second-guess a user's legitimate business choices?
- Are the trigger conditions actually reachable, and is the protection placed correctly?
- After upstream validation, is a trust boundary crossed, can state change, or are there entry points that the validation does not cover?
- Do they needlessly duplicate reliable guarantees or replace a clear failure with complex automatic recovery?
- What consistency, compatibility, and maintenance costs would new caching, retries, configuration, or abstractions introduce?

If the reviewer proposed no fix, mark it as "not proposed" in the report and recommend an approach based on the issue.

## Example 1: New Retry Logic Amplifies an Existing API Issue

Comment: "Retrying a timed-out create operation may produce duplicate records. Add a global deduplication cache to the API."

Assume the following has been verified: the existing API is not idempotent; this PR adds automatic retries after timeouts; a timeout can occur after the server has written the record; retries of the same operation reuse the same operation ID and identical request content; and the existing storage supports a unique constraint on the record's operation ID.

- Validity: The duplicate-write risk is valid.
- Relationship to the current PR: The retry introduces a new repeated-execution path for the existing API.
- Timing: Address before merge; otherwise, the contract of one record per operation is violated.
- Fix: Add a unique constraint on the operation ID. When a repeated request hits that constraint, query and return the original record. This prevents duplicate writes for the same operation and establishes the creation result after a lost response, without maintaining an additional global deduplication cache. Removing automatic retries would also eliminate the newly introduced repeated-execution path, but would still require a way to determine the result after a timeout.
- Suggested verification: Simulate a successful server-side write followed by a lost response. Check the record count and response semantics after retrying.

## Example 2: Repeated Internal Validation May Add No Value

Comment: "The internal calculation function should also check that the input is positive."

Assume the following has been verified: all entry points construct validated immutable values through runtime validation; the function is not exposed externally; and no bypass or transformation can invalidate the constraint.

- If the claim is "invalid input can reach this function and cause an error," the entry-point guarantees provide counterevidence. If this is merely a preference for local validation, mark validity as "not applicable."
- No additional validation is currently needed to establish the same guarantee. Explain the validation location and coverage.
- Reassess if there are additional entry points, mutable state, or only type annotations without runtime guarantees. Do not carry over the conclusion in those cases.

## Example 3: A Previously Valid Comment Has Been Addressed

The comment targets an older commit that returned success without waiting for an asynchronous write. Assume all relevant paths at the current head now await the write and propagate failure results.

- Validity: Valid for the old version. Version status: Resolved in the current version.
- Timing: No code change needed; explain the fix location and current behavior.
- Example reply: "Static inspection shows that the current version waits for the write to complete and propagates failures. Tests have not yet been run."

## Example 4: A Future Requirement Suitable for a Follow-Up Issue

Comment: "Turn this CSV import into a plugin framework supporting arbitrary formats."

Assume this change explicitly supports only CSV, there is no requirement for a second format, and the implementation meets acceptance criteria without violating necessary constraints.

- Type: Future requirement. Validity: Not applicable.
- Relationship to the current PR: Out of scope; the implementation already meets the current goal.
- Timing: No code change needed. Follow up later if the product owner confirms the future requirement.
- Recommendation: Keep the current implementation. If the product owner confirms a future need, prepare an issue draft specifying the actual format requirements and the conditions for reconsidering the design.
- Communication: Explain the current scope to the reviewer and record the platform's merge requirements and whether they are met.
