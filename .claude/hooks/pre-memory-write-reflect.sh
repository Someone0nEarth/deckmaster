#!/usr/bin/env bash
# PreToolUse hook: when writing to personal memory, nudge toward the repo if the
# lesson is really project knowledge that anyone working here would need.

python3 -c 'import sys, json, re
try:
    d = json.load(sys.stdin)
except Exception:
    sys.exit(0)

fp = (d.get("tool_input") or {}).get("file_path", "") or ""
if "/.claude/projects/" not in fp:
    sys.exit(0)

content = (d.get("tool_input") or {}).get("content", "") or ""
m = re.search(r"^\s*type:\s*(\w+)", content, re.M)
t = m.group(1) if m else ""

msg = ("If this lesson applies to anyone working on this project, not just this one "
       "session, it belongs in the repo (CLAUDE.md or the matching .claude/*.md file) "
       "instead of personal memory. Personal memory is for the interaction language and "
       "genuine single-machine specifics only.")

if t in ("feedback", "project"):
    msg += (" Type %r is almost always repo-worthy; write it there instead unless this "
            "one is a genuine exception." % t)
elif t in ("user", "reference"):
    msg += " Type %r is more often legitimately personal — still worth a second check." % t

print(json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse", "additionalContext": msg}}))'
