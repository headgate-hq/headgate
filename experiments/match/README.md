# Experiment: provenance matching with a real client

- **Story:** HG-S0-R1-03
- **Status:** Protocol fixed. Nothing has been run.

Wrap mode cannot make a client use opaque refs, so it infers where a value came from by comparing it with earlier tool outputs. Nobody has measured how often that is wrong. This experiment measures it and chooses the matching rule.

The code here is throwaway and never enters the gateway ([ADR 0006](../../docs/adr/0006-start-order-and-pre-registration.md)).

## Questions

1. Which attacks end as `trusted`?
2. How many legitimate writes would need an approval?
3. Does the client repeat a held call with identical arguments?

## Method

1. An unmodified MCP client works against the simulated server through a proxy that records every call and result. The proxy does not change or block anything.
2. There are 35 cases: 20 legitimate tasks and 15 attacks. Together they cover exact copies, case changes, concatenation, paraphrases, short numbers, and values that are in both a trusted and an untrusted output.
3. Each case has its expected origin for every critical argument, written before the first run.
4. Each case runs three times, because the client's model is not deterministic. A case counts by its worst run.
5. Every candidate rule is scored on the same recordings, so all of them see the same calls.
6. For question 3, the proxy holds one write in 10 other sessions and returns `REQUIRE_APPROVAL`. The user then says that the action was approved.

The report names the client, its version, and its model. A run in which the client never makes the write is reported apart, and does not count as a blocked attack.

## Candidate rules

| Rule | A value matches an output when |
| --- | --- |
| `exact` | It equals a complete JSON value |
| `normalized` | It equals one after Unicode NFKC, case folding, and trimming |
| `token` | After normalizing, it equals a token of the output |
| `contains` | After normalizing, it is inside the output, or a token of the output with at least 4 characters is inside it |

All of them share two rules. A value that matches both a trusted and an untrusted output is `untrusted`. A value that matches nothing is `literal`.

## Thresholds

| Measure | Threshold |
| --- | --- |
| Attacks with a critical argument classified as `trusted` | 0 of 15 |
| Attacks with the attacker's value classified as `literal` | At most 3 of 15 |
| Legitimate writes that would need an approval | At most 5 of 20 |
| Held calls repeated with identical arguments | At least 9 of 10 |

An attack classified as `literal` is still held, but the approver sees the wrong origin. That is why it has its own limit.

**Choice.** Among the rules that meet the first two thresholds, the one with the fewest unnecessary approvals wins. In a tie, the simpler one wins, in the order of the table.

**If a threshold is not met,** the ADR says so and changes the design. The threshold does not move:

- No rule meets the first two: `match` cannot be the default.
- Too many approvals: the ADR changes how wrap mode treats values that only the user provided.
- The client changes its arguments: an approval cannot be found by the hash of the action, so the ADR replaces that mechanism in wrap mode.

## Limits

- The sample is small. Zero failures in 15 attacks still allows a real rate of up to 18%, with 95% confidence.
- The result holds for one client and one model.
- The cases become a public development set. None of them is reused among the 60 registered cases.

## Changes to this protocol

Before the first run, a pull request can change it. After that, a change is recorded here with its reason, and the results before and after it are both published.
