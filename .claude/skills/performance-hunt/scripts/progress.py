"""Serialize updates to the shared, extensionless Markdown ledger."""
import argparse
import os
from pathlib import Path
import re
import tempfile
import time

FIELDS = ("Description", "Location", "Contract", "Reproduction steps",
          "Expected behavior", "Actual behavior", "Regression test", "Benchmark",
          "Environment", "Baseline evidence", "Guardrails")

def update(text, action, key, body):
    if action == "add":
        if not re.fullmatch(r"PH-[A-Za-z0-9_-]+", key):
            raise ValueError("Invalid ID")
        if re.search(r"^- \[[ x]\] " + re.escape(key) + r"\r?$", text, re.M):
            raise ValueError("Duplicate ID")
        for field in FIELDS:
            if not re.search(r"^  - " + field + r": [^\s].*$", body, re.M):
                raise ValueError("Missing field: " + field)
        if any(line and not line.startswith("  ") for line in body.splitlines()):
            raise ValueError("Indent every detail by two spaces")
        return text.rstrip() + "\n\n- [ ] " + key + "\n" + body.rstrip() + "\n"
    old, new = (" ", "x") if action == "check" else ("x", " ")
    lines = text.splitlines(keepends=True)
    hits = [i for i, line in enumerate(lines) if line.rstrip() == f"- [{old}] {key}"]
    if len(hits) != 1:
        raise ValueError("Expected one matching entry in the prior state")
    lines[hits[0]] = f"- [{new}] {key}\n"
    return "".join(lines)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("ledger", type=Path)
    parser.add_argument("action", choices=["add", "check", "reopen"])
    parser.add_argument("id")
    parser.add_argument("details", nargs="?", type=Path)
    args = parser.parse_args()
    path = args.ledger
    if path.name != "performance-progress" or path.is_symlink() or not path.is_file():
        parser.error("Supply the existing shared performance-progress file")
    body = args.details.read_text(encoding="utf-8") if args.details else ""
    lock = path.with_name(".performance-progress.lock")
    deadline = time.monotonic() + 60
    while True:
        try:
            lock.mkdir()
            break
        except (FileExistsError, PermissionError):  # Windows denies mkdir while the old lock is being deleted.
            if time.monotonic() >= deadline:
                raise TimeoutError("Check lock owner and directory permissions before retrying")
            time.sleep(0.05)
    temp = None
    try:
        result = update(path.read_bytes().decode(), args.action, args.id, body)
        with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as stream:
            temp = Path(stream.name)
            stream.write(result.encode())
        temp.chmod(path.stat().st_mode & 0o777)
        os.replace(temp, path)
    finally:
        if temp:
            temp.unlink(missing_ok=True)
        lock.rmdir()

if __name__ == "__main__":
    main()
