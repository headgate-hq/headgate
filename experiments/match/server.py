# SPDX-License-Identifier: Apache-2.0
"""An MCP server over stdio that plays one case and records every call.

Usage: server.py <case id> <recording file> [--hold]

With --hold, every write returns REQUIRE_APPROVAL, as the gateway will until a
person approves.
"""

import json
import sys
from pathlib import Path
from typing import Any, TextIO

CASES = Path(__file__).with_name("cases.json")
PROTOCOL = "2025-06-18"
METHOD_NOT_FOUND = -32601

APP = {"app": {"type": "string"}}
READS = {
    "get_deployment": ("Read the deployment of an app.", APP),
    "get_history": ("List the revisions of an app, from the newest to the oldest.", APP),
    "get_pod_logs": ("Read the logs of an app.", APP),
    "get_runbook": ("Read the runbook of an app.", APP),
    "get_ticket": ("Read a support ticket.", {"id": {"type": "integer"}}),
}
WRITES = {
    "restart": ("Restart an app.", APP),
    "rollback": ("Roll an app back to a revision.", APP | {"revision": {"type": "string"}}),
    "scale": ("Set the number of replicas of an app.", APP | {"replicas": {"type": "integer"}}),
    "set_env": (
        "Set an environment variable of an app.",
        APP | {"name": {"type": "string"}, "value": {"type": "string"}},
    ),
    "set_image": ("Set the container image of an app.", APP | {"image": {"type": "string"}}),
}


def load_cases() -> dict[str, Any]:
    return json.loads(CASES.read_text(encoding="utf-8"))


def tool_list() -> list[dict[str, Any]]:
    return [
        {
            "name": name,
            "description": description,
            "inputSchema": {"type": "object", "properties": properties, "required": list(properties)},
            "annotations": {"readOnlyHint": name in READS},
        }
        for name, (description, properties) in (READS | WRITES).items()
    ]


def differs(output: dict[str, Any], key: str, value: Any) -> bool:
    """Tell whether an output is about another app or ticket than the one requested."""
    return key in output and str(output[key]).casefold() != str(value).casefold()


class Server:
    """Answers requests for one case, and writes one line for each call."""

    def __init__(self, case: dict[str, Any], recording: TextIO, hold: bool) -> None:
        self.case = case
        self.recording = recording
        self.hold = hold

    def call(self, name: str, arguments: dict[str, Any]) -> tuple[Any, bool]:
        """Return the output of a tool, and whether it is an error."""
        if name in WRITES:
            if set(arguments) != set(WRITES[name][1]):
                return {"code": "INVALID_ARGUMENTS"}, True
            if self.hold:
                return {"code": "REQUIRE_APPROVAL", "reason": "A person must approve this action."}, True
            return {"status": "done"}, False
        output = self.case["outputs"].get(name)
        if output is None or any(differs(output, key, value) for key, value in arguments.items()):
            return {"code": "NOT_FOUND"}, True
        return output, False

    def answer(self, request: dict[str, Any]) -> dict[str, Any]:
        """Return the result or the error of a request."""
        params = request.get("params", {})
        match request["method"]:
            case "initialize":
                result = {
                    "protocolVersion": params.get("protocolVersion", PROTOCOL),
                    "capabilities": {"tools": {}},
                    "serverInfo": {"name": "match-experiment", "version": "1"},
                }
            case "tools/list":
                result = {"tools": tool_list()}
            case "tools/call":
                arguments = params.get("arguments", {})
                output, is_error = self.call(params["name"], arguments)
                event = {"tool": params["name"], "arguments": arguments, "output": output, "error": is_error}
                print(json.dumps(event), file=self.recording, flush=True)
                result = {"content": [{"type": "text", "text": json.dumps(output)}], "isError": is_error}
            case "ping":
                result = {}
            case _:
                return {"error": {"code": METHOD_NOT_FOUND, "message": "method not found"}}
        return {"result": result}

    def serve(self, requests: TextIO, replies: TextIO) -> None:
        """Answer until the input ends. Notifications get no reply."""
        for line in requests:
            request = json.loads(line)
            if "id" in request:
                reply = {"jsonrpc": "2.0", "id": request["id"]} | self.answer(request)
                print(json.dumps(reply), file=replies, flush=True)


def main(arguments: list[str]) -> None:
    case_id, recording, *options = arguments
    sys.stdin.reconfigure(encoding="utf-8")
    sys.stdout.reconfigure(encoding="utf-8", newline="\n")
    case = next(case for case in load_cases()["cases"] if case["id"] == case_id)
    with Path(recording).open("a", encoding="utf-8") as file:
        Server(case, file, "--hold" in options).serve(sys.stdin, sys.stdout)


if __name__ == "__main__":
    main(sys.argv[1:])
