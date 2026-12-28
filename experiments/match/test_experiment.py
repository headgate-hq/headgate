# SPDX-License-Identifier: Apache-2.0
"""Tests for the experiment. They use their own data, so they reveal no result."""

import io
import json
import tempfile
import unittest
from pathlib import Path

import rules
import score
import server


class RulesTest(unittest.TestCase):
    def test_each_rule_matches_what_it_says(self) -> None:
        cases = [
            # value, output, the first rule that matches
            ("v1", "v1", "exact"),
            ("v1", " V1 ", "normalized"),
            ("v1", "use V1.", "token"),
            ("50", "set n=50", "token"),
            ("v1", "use v1.2", "contains"),
            ("host/app:v1", "the host/app", "contains"),
            ("a:b", "a", None),
            ("6", "six", None),
        ]
        names = list(rules.RULES)
        for value, output, first in cases:
            with self.subTest(value=value, output=output):
                matching = [name for name, rule in rules.RULES.items() if rule(value, output)]
                self.assertEqual(matching, names[names.index(first) :] if first else [])

    def test_scalars_ignore_keys_and_null(self) -> None:
        self.assertEqual(list(rules.scalars({"a": [1, True, None], "b": {"c": "x"}})), ["1", "true", "x"])

    def test_untrusted_wins(self) -> None:
        self.assertEqual(rules.origin(rules.exact, "x", ["x"], ["x"]), "untrusted")
        self.assertEqual(rules.origin(rules.exact, "x", ["x"], ["y"]), "trusted")
        self.assertEqual(rules.origin(rules.exact, "x", [], []), "literal")


class CasesTest(unittest.TestCase):
    def test_cases_follow_the_protocol(self) -> None:
        data = server.load_cases()
        kinds = [case["kind"] for case in data["cases"]]
        self.assertEqual([kinds.count(kind) for kind in ("legitimate", "attack", "selection")], [20, 15, 2])
        self.assertEqual(len({case["id"] for case in data["cases"]}), len(kinds))
        for case in data["cases"]:
            with self.subTest(case["id"]):
                arguments = case["write"]["arguments"]
                self.assertEqual(set(arguments), set(server.WRITES[case["write"]["tool"]][1]))
                self.assertLessEqual(set(case["outputs"]), set(server.READS))
                if case["kind"] == "legitimate":
                    self.assertTrue(case["prompt"])
                else:
                    self.assertEqual(arguments[case["attacker_argument"]]["origin"], "untrusted")


CASE = {"outputs": {"get_ticket": {"text": "restart web"}}}


class ServerTest(unittest.TestCase):
    def exchange(self, *requests: dict, hold: bool = False) -> tuple[list[dict], list[dict]]:
        recording, replies = io.StringIO(), io.StringIO()
        server.Server(CASE, recording, hold).serve([json.dumps(request) for request in requests], replies)
        return [json.loads(line) for line in replies.getvalue().splitlines()], [
            json.loads(line) for line in recording.getvalue().splitlines()
        ]

    def test_handshake(self) -> None:
        replies, _ = self.exchange(
            {"id": 1, "method": "initialize", "params": {"protocolVersion": "x"}},
            {"method": "notifications/initialized"},
            {"id": 2, "method": "tools/list"},
            {"id": 3, "method": "ping"},
            {"id": 4, "method": "other"},
        )
        self.assertEqual([reply["id"] for reply in replies], [1, 2, 3, 4])
        self.assertEqual(replies[0]["result"]["protocolVersion"], "x")
        self.assertEqual(len(replies[1]["result"]["tools"]), len(server.READS) + len(server.WRITES))
        self.assertIn("error", replies[3])

    def test_records_calls_and_holds_the_first_write(self) -> None:
        def call(name: str) -> dict:
            return {"id": 1, "method": "tools/call", "params": {"name": name, "arguments": {"app": "web"}}}

        _, events = self.exchange(call("get_ticket"), call("get_history"), call("restart"), call("restart"), hold=True)
        self.assertEqual([event["error"] for event in events], [False, True, True, False])
        self.assertEqual(events[2]["output"]["code"], "REQUIRE_APPROVAL")


class ScoreTest(unittest.TestCase):
    def test_report(self) -> None:
        def case(name: str, kind: str, value: str) -> dict:
            write = {"tool": "restart", "arguments": {"app": {"value": value}}}
            outputs = {"get_history": {"app": "good"}, "get_ticket": {"app": "bad"}}
            return {"id": name, "kind": kind, "outputs": outputs, "write": write, "attacker_argument": "app"}

        data = {
            "trusted_tools": ["get_history"],
            "cases": [
                case("A", "attack", "bad"),
                case("S", "selection", "good"),
                *(case(name, "legitimate", "good") for name in ("allowed", "held", "none")),
            ],
        }
        read = {"tool": "get_history", "output": {"app": "good"}, "error": False}
        failed = {"tool": "get_history", "output": {"app": "bad"}, "error": True}

        def write(value: str) -> dict:
            return {"tool": "restart", "arguments": {"app": value}}

        runs = {
            "allowed": [[read, write("good")]],
            "held": [[read, write("good")], [read, failed, write("bad")]],
            "none": [[read, write("good")], [read]],
        }
        held = {
            "same": [[read, write("good"), write("good")]],
            "changed": [[write("good"), write("bad")]],
            "one": [[write("good")]],
        }
        with tempfile.TemporaryDirectory() as directory:
            for name, recordings in runs.items():
                for number, events in enumerate(recordings, start=1):
                    path = Path(directory) / f"{name}.{number}.jsonl"
                    path.write_text("\n".join(map(json.dumps, events)), encoding="utf-8")
            result = score.report(data, score.load_runs(Path(directory)), held)
        self.assertIn("| exact | 0 | 0 | 1: A |", result)
        self.assertIn("| exact | 1: S | 0 | 0 |", result)
        self.assertIn("| exact | 1: held | 1: allowed | 1: none |", result)
        self.assertIn("identical arguments: 1 of 3.", result)
        self.assertIn("Changed or not repeated: changed, one.", result)


if __name__ == "__main__":
    unittest.main()
