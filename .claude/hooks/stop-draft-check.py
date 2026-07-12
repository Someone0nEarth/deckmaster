#!/usr/bin/env python3
"""Stop hook (deterministic, no model call, fails open) enforcing write-first: it
flags a change shown in chat but never written this turn, which would otherwise
skip the write-time convention review."""

import json
import re
import sys

WRITE_TOOLS = ("Write", "Edit", "MultiEdit")

# A real diff proposal opens a fenced block: ```diff at the start of a line (up to a
# little indent). Matching the bare substring anywhere would false-fire on prose that
# merely *mentions* ```diff.
DIFF_FENCE = re.compile(r"^[ \t]*```diff", re.MULTILINE)

# A markdown fenced block on its own is often an illustrative snippet, not a file
# draft. What distinguishes a real draft is that the same message names its target
# .md file — that pairing is proposed file content the agent forgot to write.
MD_FENCE = re.compile(r"^[ \t]*```(?:markdown|md)\b", re.MULTILINE)
MD_FILE = re.compile(r"\b[\w./-]+\.md\b")


def load(path):
    records = []
    for line in open(path).read().splitlines():
        line = line.strip()
        if not line:
            continue
        try:
            records.append(json.loads(line))
        except ValueError:
            pass
    return records


def is_user_prompt(record):
    if record.get("type") != "user":
        return False
    content = (record.get("message") or {}).get("content")
    if isinstance(content, str):
        return True
    if isinstance(content, list):
        # A real prompt carries a non-tool_result item; pure tool_result turns don't.
        return any(isinstance(c, dict) and c.get("type") != "tool_result" for c in content)
    return False


def main():
    try:
        payload = json.load(sys.stdin)
    except ValueError:
        return

    # Already continuing from a prior Stop hook -> don't re-fire (loop guard).
    if payload.get("stop_hook_active"):
        return

    path = payload.get("transcript_path", "")
    if not path:
        return
    try:
        records = load(path)
    except OSError:
        return

    last_user = -1
    for i, record in enumerate(records):
        if is_user_prompt(record):
            last_user = i
    turn = records[last_user + 1:] if last_user >= 0 else records

    wrote_file = False
    last_text = None
    for record in turn:
        if record.get("type") != "assistant":
            continue
        for chunk in (record.get("message") or {}).get("content", []) or []:
            if not isinstance(chunk, dict):
                continue
            if chunk.get("type") == "tool_use" and chunk.get("name") in WRITE_TOOLS:
                wrote_file = True
            elif chunk.get("type") == "text":
                last_text = chunk.get("text", "")

    if last_text is None or wrote_file:
        return
    showed_diff = DIFF_FENCE.search(last_text) is not None
    showed_md_draft = MD_FENCE.search(last_text) is not None and MD_FILE.search(last_text) is not None
    if not (showed_diff or showed_md_draft):
        return

    block = "```diff block" if showed_diff else "```markdown block naming a .md file"
    reason = (
        f"You ended the turn with a {block} but wrote no file (no Write/Edit) this "
        "turn, so the convention-review hook never checked it. If this is a change "
        "meant to land in a repo file, follow write-first: write it to the target file so "
        "the hook reviews it, fix any findings, then show the resulting diff. If it "
        "was purely illustrative, ignore this."
    )
    print(json.dumps({"decision": "block", "reason": reason}))


if __name__ == "__main__":
    try:
        main()
    except Exception:
        pass
