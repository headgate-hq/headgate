# SPDX-License-Identifier: Apache-2.0
"""The candidate rules, which infer the origin of a value from earlier outputs."""

import re
import unicodedata
from collections.abc import Callable, Iterator

Json = dict | list | str | int | float | bool | None
Rule = Callable[[str, str], bool]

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
RULES: dict[str, Rule] = {"exact": exact, "normalized": normalized, "token": token, "contains": contains}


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
    if any(rule(written, item) for output in untrusted for item in scalars(output)):
        return "untrusted"
    if any(rule(written, item) for output in trusted for item in scalars(output)):
        return "trusted"
    return "literal"
