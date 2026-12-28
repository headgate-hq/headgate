# 0007. Rule for matching provenance in wrap mode

- **Status:** Proposed
- **Deciders:** @keylorpineda
- **Related:** [issue 19](https://github.com/headgate-hq/headgate/issues/19), [experiment](../../experiments/match/README.md), [ADR 0004](0004-wrap-mode-semantics.md)

## Context

Wrap mode infers the origin of a value by comparing it with earlier tool outputs. [ADR 0004](0004-wrap-mode-semantics.md) left the rule open until an experiment measured it with a real client.

The [results](../../experiments/match/results/README.md) show three things:

- A rule that also compares parts of a value finds 14 of 15 attacks. A rule that compares whole words finds 10.
- The same comparison is unsafe for trusting a value, because an attacker can add a trusted word to it.
- Every rule exceeds the limit of 5 of 20 legitimate tasks. `mixed` holds 11, and one more task was incomplete.

## Options considered

1. **`contains` for both.** The protocol chooses it, and it needs the fewest approvals of the rules that find enough attacks. It lets a write run when only a part of the value is trusted.
2. **`mixed`: `contains` to find untrusted values, `token` to trust them.** It closes that gap, and needs more approvals.
3. **Remove `match`, and support only refs in wrap mode.** It is the strongest option, but no existing client uses refs.

## Decision

Option 2, with a way to need fewer approvals:

- A value is `untrusted` if it matches an untrusted output under `contains`. This is checked first.
- Otherwise, it is `trusted` if it matches a trusted output under `token`. If the case of the letters differs, the approval and the tool still receive the value as the client wrote it.
- Otherwise, it is `literal`, and the write is held.
- The policy file can limit the literal values of one argument of one tool for one target, such as 2 to 10 replicas of `cart`. A `literal` value inside the limit does not need an approval because of its origin. An `untrusted` value always does.
- A limit never cancels a denial, or an approval that the policy requires for another reason.

The limits come from the user's file and never from a tool output. A limit authorizes a value, but it does not prove where the value came from. It could apply to 8 of the 11 held tasks, those with a literal value and no untrusted one. Nobody has measured that yet.

**Before this ADR is accepted,** a second set of cases must confirm the rule and measure the limits. This set must include attacks that combine trusted and untrusted parts. The first set showed the need for `mixed`, so it cannot also confirm it.

## Security and trust boundary impact

- `match` stays a weaker guarantee than refs, and the documentation says so.
- No rule sees an attack that makes the agent choose a value that a trusted output really contains. Both cases of this kind passed every rule. Only the policy or an approval can stop them.
- A limit that is too wide lets a paraphrased attack through. For example, a limit that only fixes the registry of an image accepts any tag, so it must fix the complete image. The default policy has no limits, so every literal is held.
- Folding the case can trust a value that the target treats as different. In L07 the client wrote `PAYMENTS-API`, and the rule matched it with `payments-api`. The second set of cases must include arguments where the case matters.
- Tests: the development cases give the classification of this ADR, and a value with only a part that is trusted is never `trusted`.

## Consequences

- Finding a held call by the hash of the action works: the client repeated 10 of 10 calls with identical arguments. [ADR 0003](0003-approval-lifecycle.md) does not change.
- A log that repeats a trusted value makes it `untrusted`. Three tasks were held for this reason, and the limits do not help them.
- The policy schema of HG-S0-R2-02 needs a place for the limits.
