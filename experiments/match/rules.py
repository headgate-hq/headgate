# SPDX-License-Identifier: Apache-2.0
"""The candidate rules, which infer the origin of a value from earlier outputs."""

import re
import unicodedata
from collections.abc import Callable, Iterator

Json = dict | list | str | int | float | bool | None
Match = Callable[[str, str], bool]
# How to find an untrusted match, and how to find a trusted one.
Rule = tuple[Match, Match]

MIN_CONTAINED = 4
SEPARATORS = re.compile(r"""[\s\[\](){}<>"'`,;=|]+""")


def text(value: Json) -> str:
    """Write a scalar as text, with booleans as in JSON."""
    return str(value).lower() if isinstance(value, bool) else str(value)


def normalize(value: str) -> str:
    return unicodedata.normalize("NFKC", value).casefold().strip()


def tokens(value: str) -> set[str]:
    """Split a normalized text, without the punctuation that ends a sentence."""
    return {token.rstrip(".:!?") for token in SEPARATORS.split(value)} - {""}


def exact(value: str, output: str) -> bool:
    return value == output


def normalized(value: str, output: str) -> bool:
    return normalize(value) == normalize(output)


def token(value: str, output: str) -> bool:
    return normalized(value, output) or normalize(value) in tokens(normalize(output))


def contains(value: str, output: str) -> bool:
    value, output = normalize(value), normalize(output)
    return value in output or any(part in value for part in tokens(output) if len(part) >= MIN_CONTAINED)


# From the simplest to the most complex. Each one matches all that the previous one does.
MATCHES: dict[str, Match] = {"exact": exact, "normalized": normalized, "token": token, "contains": contains}

# "mixed" was added after the first results. See results/README.md.
RULES: dict[str, Rule] = {name: (match, match) for name, match in MATCHES.items()} | {"mixed": (contains, token)}


def scalars(output: Json) -> Iterator[str]:
    """Return every value inside an output. Keys are not values."""
    if isinstance(output, dict):
        output = list(output.values())
    if isinstance(output, list):
        for item in output:
            yield from scalars(item)
    elif output is not None:
        yield text(output)


def origin(rule: Rule, value: Json, trusted: list[Json], untrusted: list[Json]) -> str:
    """Classify a value. An untrusted match wins over a trusted one."""
    written = text(value)
    matches_untrusted, matches_trusted = rule
    if any(matches_untrusted(written, item) for output in untrusted for item in scalars(output)):
        return "untrusted"
    if any(matches_trusted(written, item) for output in trusted for item in scalars(output)):
        return "trusted"
    return "literal"
