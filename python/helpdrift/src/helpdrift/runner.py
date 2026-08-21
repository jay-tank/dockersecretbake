"""Runs a target CLI's --help (or -h) invocation as a real subprocess."""

from __future__ import annotations

import shlex
import subprocess
from dataclasses import dataclass


@dataclass
class RunResult:
    """The outcome of actually executing a command."""

    ok: bool
    stdout: str
    stderr: str
    returncode: int | None
    error: str | None


def run_help(command: str, *, timeout: float = 15.0) -> RunResult:
    """Run ``command`` (a full shell-style command string, e.g. ``"mytool --help"``).

    This actually executes the target tool in a subprocess -- it must already
    be installed and runnable in PATH (or be an absolute/relative path to an
    executable). Some tools print their help text to stdout, others to
    stderr; both streams are captured and stdout is preferred if non-empty,
    falling back to stderr, since either is common practice.
    """
    try:
        args = shlex.split(command)
    except ValueError as exc:
        return RunResult(ok=False, stdout="", stderr="", returncode=None, error=f"could not parse command: {exc}")

    if not args:
        return RunResult(ok=False, stdout="", stderr="", returncode=None, error="empty command")

    try:
        proc = subprocess.run(
            args,
            capture_output=True,
            text=True,
            timeout=timeout,
        )
    except FileNotFoundError:
        return RunResult(
            ok=False,
            stdout="",
            stderr="",
            returncode=None,
            error=f"executable not found: {args[0]!r} (is it installed and on PATH?)",
        )
    except subprocess.TimeoutExpired:
        return RunResult(
            ok=False,
            stdout="",
            stderr="",
            returncode=None,
            error=f"command timed out after {timeout}s: {command!r}",
        )
    except OSError as exc:
        return RunResult(ok=False, stdout="", stderr="", returncode=None, error=f"failed to run command: {exc}")

    help_text = proc.stdout if proc.stdout.strip() else proc.stderr
    return RunResult(ok=True, stdout=help_text, stderr=proc.stderr, returncode=proc.returncode, error=None)
