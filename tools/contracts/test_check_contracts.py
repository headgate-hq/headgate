# SPDX-License-Identifier: Apache-2.0
"""Tests for check_contracts."""

import contextlib
import copy
import io
import json
import runpy
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import check_contracts

CONTRACTS = Path(__file__).parents[2] / "contracts"
SCHEMA_FILE = "schemas/v1/audit-event.schema.json"
CHAIN_FILE = "vectors/v1/audit-chain.json"


class ContractsTest(unittest.TestCase):
    """Works on a copy of the real contracts."""

    def setUp(self) -> None:
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.copy = Path(directory.name) / "contracts"
        shutil.copytree(CONTRACTS, self.copy)

    def write(self, name: str, content: object) -> None:
        (self.copy / name).write_text(json.dumps(content), encoding="utf-8")

    def run_main(self, *arguments: Path) -> tuple[int, str]:
        stderr = io.StringIO()
        with contextlib.redirect_stderr(stderr):
            code = check_contracts.main([str(argument) for argument in arguments])
        return code, stderr.getvalue()

    def test_contracts_are_correct(self) -> None:
        self.assertEqual(self.run_main(CONTRACTS), (0, ""))

    def test_runs_as_a_script(self) -> None:
        script = check_contracts.__file__
        with mock.patch("sys.argv", [script, str(CONTRACTS)]), self.assertRaises(SystemExit) as exit_:
            runpy.run_path(script, run_name="__main__")
        self.assertEqual(exit_.exception.code, 0)

    def test_contracts_are_compatible_with_themselves(self) -> None:
        self.assertEqual(self.run_main(CONTRACTS, self.copy), (0, ""))

    def test_reports_wrong_fixtures(self) -> None:
        cases = check_contracts.load(CONTRACTS / "fixtures/v1/audit-event.json")
        cases["valid"]["broken"] = cases["valid"]["every field"] | {"seq": 0}
        cases["invalid"]["harmless"] = {"set": {"seq": 9}}
        self.write("fixtures/v1/audit-event.json", cases)

        code, output = self.run_main(self.copy)
        self.assertEqual(code, 1)
        self.assertIn("valid case 'broken'", output)
        self.assertIn("invalid case 'harmless' was accepted", output)

    def test_detects_every_change_in_the_chain(self) -> None:
        links = check_contracts.load(CONTRACTS / CHAIN_FILE)
        for index, link in enumerate(links):
            for field in link["event"]:
                with self.subTest(event=index + 1, field=field):
                    changed = copy.deepcopy(links)
                    changed[index]["event"][field] = {"changed": True}
                    self.write(CHAIN_FILE, changed)
                    self.assertEqual(self.run_main(self.copy)[0], 1)

    def test_detects_a_missing_event(self) -> None:
        links = check_contracts.load(CONTRACTS / CHAIN_FILE)
        del links[1]
        self.write(CHAIN_FILE, links)
        self.assertIn("event 2: broken link", self.run_main(self.copy)[1])

    def test_rejects_a_repeated_key(self) -> None:
        (self.copy / CHAIN_FILE).write_text('{"a": 1, "a": 2}', encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "repeated key"):
            check_contracts.main([str(self.copy)])

    def test_reports_a_removed_schema(self) -> None:
        (self.copy / SCHEMA_FILE).unlink()
        self.assertEqual(
            check_contracts.check_compatibility(self.copy, CONTRACTS), ["audit-event.schema.json: removed"]
        )

    def test_reports_a_retyped_field(self) -> None:
        schema = check_contracts.load(CONTRACTS / SCHEMA_FILE)
        schema["properties"]["seq"]["type"] = "string"
        self.write(SCHEMA_FILE, schema)
        self.assertEqual(
            check_contracts.check_compatibility(self.copy, CONTRACTS),
            ["audit-event.schema.json/properties/seq/type: changed"],
        )


class IncompatibilitiesTest(unittest.TestCase):
    def test_rules(self) -> None:
        closed = {"additionalProperties": False, "properties": {"a": {"type": "string"}}}
        opened = {"properties": {"a": {"type": "string"}}}
        both = {"a": {"type": "string"}, "b": {}}
        cases = {
            "same": (closed, closed, []),
            "description": (opened, opened | {"description": "x"}, []),
            "definition": (opened, opened | {"$defs": {"x": {}}}, []),
            "optional property": (opened, opened | {"properties": both}, []),
            "property in a closed object": (
                closed,
                closed | {"properties": both},
                ["/properties/b: added to a closed object"],
            ),
            "removed property": (opened, {"properties": {}}, ["/properties/a: removed"]),
            "property named like an annotation": (
                {"properties": {"title": {}}},
                {"properties": {}},
                ["/properties/title: removed"],
            ),
            "new restriction": (opened, opened | {"required": ["a"]}, ["/required: added"]),
            "less strict": (closed, opened, ["/additionalProperties: removed"]),
            "schema replaced by a boolean": (opened, True, ["/: changed"]),
        }
        for name, (old, new, expected) in cases.items():
            with self.subTest(name):
                self.assertEqual(check_contracts.incompatibilities(old, new), expected)


if __name__ == "__main__":
    unittest.main()
