# SPDX-License-Identifier: Apache-2.0
"""Check the v1 contracts: schemas, fixtures, hash vectors, and compatibility.

Usage: check_contracts.py <contracts directory> [<published contracts directory>]
"""

import contextlib
import hashlib
import json
import sys
from pathlib import Path
from typing import Any

import rfc8785
from jsonschema import Draft202012Validator

AUDIT_DOMAIN = b"headgate-audit-v1\n"
FIRST_PREV_HASH = "0" * 64
ANNOTATIONS = {"$comment", "description", "examples", "title"}
# Under these keywords, the keys are names that authors choose.
NAMED_SCHEMAS = {"$defs", "properties"}

Json = Any


def parse(text: str) -> Json:
    """Decode JSON, and reject what decoders do not all read in the same way.

    Every program that writes or verifies audit events needs these rules.
    """

    def unique(pairs: list[tuple[str, Json]]) -> dict[str, Json]:
        result = dict(pairs)
        if len(result) != len(pairs):
            raise ValueError("repeated key")
        return result

    def reject_number(literal: str) -> Json:
        raise ValueError(f"number that is not written as an integer: {literal}")

    value = json.loads(text, object_pairs_hook=unique, parse_float=reject_number, parse_constant=reject_number)
    json.dumps(value, ensure_ascii=False).encode()  # Fails on an unpaired surrogate.
    return value


def load(path: Path) -> Json:
    """Read a JSON file."""
    return parse(path.read_text(encoding="utf-8"))


def check_fixtures(schema: Json, cases: Json) -> list[str]:
    """Valid events must pass. Each invalid case changes the first valid event.

    Malformed cases are texts that must not decode.
    """
    validator = Draft202012Validator(schema)
    errors = [
        f"valid case {name!r}: {error.message}"
        for name, event in cases["valid"].items()
        for error in validator.iter_errors(event)
    ]
    base = next(iter(cases["valid"].values()))
    for name, change in cases["invalid"].items():
        event = {
            key: value for key, value in (base | change.get("set", {})).items() if key not in change.get("remove", [])
        }
        if validator.is_valid(event):
            errors.append(f"invalid case {name!r} was accepted")
    for name, text in cases["malformed"].items():
        with contextlib.suppress(ValueError):
            parse(text)
            errors.append(f"malformed case {name!r} was accepted")
    return errors


def check_audit_chain(schema: Json, links: list[Json]) -> list[str]:
    """Recompute every canonical form and hash, and the links between events."""
    validator = Draft202012Validator(schema)
    errors = []
    prev_hash = FIRST_PREV_HASH
    for seq, link in enumerate(links, start=1):
        event = link["event"]
        errors += [f"event {seq}: {error.message}" for error in validator.iter_errors(event)]
        canonical = rfc8785.dumps({key: value for key, value in event.items() if key != "event_hash"})
        if canonical.decode() != link["canonical"]:
            errors.append(f"event {seq}: canonical form differs")
        if hashlib.sha256(AUDIT_DOMAIN + canonical).hexdigest() != event["event_hash"]:
            errors.append(f"event {seq}: event_hash differs")
        if (event["seq"], event["prev_hash"]) != (seq, prev_hash):
            errors.append(f"event {seq}: broken link")
        prev_hash = event["event_hash"]
    return errors


def incompatibilities(old: Json, new: Json, path: str = "") -> list[str]:
    """List what changed in a published schema.

    Only annotations may change, and only definitions may be added. Even a new
    optional property rejects data that an open object accepted before.
    """
    if not (isinstance(old, dict) and isinstance(new, dict)):
        # Compare the text, because Python treats 1 and True as equal.
        return [] if json.dumps(old, sort_keys=True) == json.dumps(new, sort_keys=True) else [f"{path or '/'}: changed"]

    keyword = path.rsplit("/", 1)[-1]
    if keyword not in NAMED_SCHEMAS:
        old, new = ({key: value for key, value in schema.items() if key not in ANNOTATIONS} for schema in (old, new))
    errors = [f"{path}/{key}: removed" for key in old if key not in new]
    if keyword != "$defs":
        errors += [f"{path}/{key}: added" for key in new if key not in old and key != "$defs"]
    for key in old.keys() & new.keys():
        errors += incompatibilities(old[key], new[key], f"{path}/{key}")
    return sorted(errors)


def check_compatibility(current: Path, published: Path) -> list[str]:
    """Compare every published schema with the current one."""
    errors = []
    for old_path in sorted(published.glob("schemas/v1/*.schema.json")):
        new_path = current / "schemas/v1" / old_path.name
        if new_path.exists():
            errors += [f"{old_path.name}{error}" for error in incompatibilities(load(old_path), load(new_path))]
        else:
            errors.append(f"{old_path.name}: removed")
    return errors


def check(contracts: Path) -> list[str]:
    """Check every schema and the files that go with it."""
    errors = []
    for path in sorted(contracts.glob("schemas/v1/*.schema.json")):
        schema = load(path)
        Draft202012Validator.check_schema(schema)
        name = path.name.removesuffix(".schema.json")
        errors += [f"{name}: {error}" for error in check_fixtures(schema, load(contracts / f"fixtures/v1/{name}.json"))]
    chain = load(contracts / "vectors/v1/audit-chain.json")
    schema = load(contracts / "schemas/v1/audit-event.schema.json")
    return errors + [f"audit-chain: {error}" for error in check_audit_chain(schema, chain)]


def main(arguments: list[str]) -> int:
    """Print every problem and return the exit code."""
    contracts, *published = map(Path, arguments)
    errors = check(contracts)
    for directory in published:
        errors += check_compatibility(contracts, directory)
    for error in errors:
        print(error, file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
