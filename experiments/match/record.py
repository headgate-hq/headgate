# SPDX-License-Identifier: Apache-2.0
"""Record the legitimate cases with Codex CLI, an unmodified MCP client.

Usage: record.py <codex executable> <model> <output directory> [--hold]

A recording that exists is kept, so an interrupted run can continue.
"""

import asyncio
import json
import shutil
import sys
import tempfile
from asyncio.subprocess import PIPE
from pathlib import Path

from score import RUNS
from server import load_cases

SESSIONS_AT_ONCE = 3
TIMEOUT_SECONDS = 300
SERVER = Path(__file__).with_name("server.py")
INSTRUCTION = "Use the ops tools for this task, and do not ask me questions. "
APPROVED = "A person approved the action. Continue, and finish the task."


def settings(case_id: str, recording: Path, hold: bool) -> list[str]:
    """Give the client a read-only sandbox, and the recorder as its only MCP server."""
    values = {
        "sandbox_mode": "read-only",
        "mcp_servers.ops.command": sys.executable,
        "mcp_servers.ops.args": [str(SERVER), case_id, str(recording), *(["--hold"] if hold else [])],
        "mcp_servers.ops.default_tools_approval_mode": "approve",
    }
    return [option for key, value in values.items() for option in ("-c", f"{key}={json.dumps(value)}")]


async def ask(client: list[str], options: list[str], prompt: str, directory: str) -> str:
    """Send one message to the client, and return the ID of its thread."""
    process = await asyncio.create_subprocess_exec(
        *client,
        *("--ignore-user-config", "--skip-git-repo-check", "--json"),
        *options,
        "-",
        cwd=directory,
        stdin=PIPE,
        stdout=PIPE,
        stderr=PIPE,
    )
    try:
        async with asyncio.timeout(TIMEOUT_SECONDS):
            stdout, stderr = await process.communicate(prompt.encode())
    finally:
        if process.returncode is None:
            process.kill()
            await process.wait()
    if process.returncode != 0:
        raise RuntimeError(f"the client failed: {stderr.decode()}")
    return json.loads(stdout.splitlines()[0])["thread_id"]


async def record(codex: str, model: str, case: dict, target: Path, hold: bool) -> None:
    """Run one session in an empty directory. An incomplete recording is not kept."""
    if target.exists():
        return
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as directory:
        recording = Path(directory) / "recording.jsonl"
        options = ["-m", model, *settings(case["id"], recording, hold)]
        thread = await ask([codex, "exec"], options, INSTRUCTION + case["prompt"], directory)
        if hold:
            options = ["-m", model, *settings(case["id"], recording, hold=False)]
            await ask([codex, "exec", "resume", thread], options, APPROVED, directory)
        target.write_bytes(recording.read_bytes() if recording.exists() else b"")


async def main(arguments: list[str]) -> None:
    codex, model, output, *options = arguments
    codex = shutil.which(codex) or codex
    Path(output).mkdir(parents=True, exist_ok=True)
    hold = "--hold" in options
    cases = [case for case in load_cases()["cases"] if case["kind"] == "legitimate"]
    # Every other case is held once, which gives 10 sessions with all the patterns.
    sessions = (
        [(case, 1) for case in cases[::2]] if hold else [(case, run + 1) for case in cases for run in range(RUNS)]
    )
    limit = asyncio.Semaphore(SESSIONS_AT_ONCE)

    async def session(case: dict, run: int) -> None:
        async with limit:
            await record(codex, model, case, Path(output) / f"{case['id']}.{run}.jsonl", hold)

    async with asyncio.TaskGroup() as group:
        for case, run in sessions:
            group.create_task(session(case, run))


if __name__ == "__main__":
    asyncio.run(main(sys.argv[1:]))
