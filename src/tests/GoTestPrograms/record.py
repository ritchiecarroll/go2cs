#!/usr/bin/env python3
"""record.py <reading> <commit> : writes the record, one line per program, from a reading and causes.txt.

causes.txt holds `<program>|<class>|<cause>` for each program that does not match: class `known` (its cause, or the anchor of
its entry in docs/KnownIssues.md), `out` (it tests Go's own compiler or runtime) or `nogo` (go itself does not run it as a
plain program). A program that does not match and has no line, or matches and still has a known one, is named on stderr.
"""
import os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
reading = [l.split() for l in open(sys.argv[1], encoding="utf-8") if l.strip()]
causes = {}

for line in open(os.path.join(here, "causes.txt"), encoding="utf-8"):
    name, kind, cause = line.rstrip("\n").split("|", 2)
    causes[name] = kind, cause

LABEL = {"known": "known", "out": "out of scope", "nogo": "not run"}
HOW = {"NOBUILD": "does not build", "REFUSED": "refused by the converter", "HANG": "does not end", "DIFF": "prints other text"}
rows, count = [], {}

for name, state in reading:
    if state == "SAME":
        label, text = "matches", ""
        if name in causes and causes[name][0] == "out": text = "Can end otherwise on another run: " + causes[name][1]
        elif name in causes: print(f"matches now, drop its cause: {name}", file=sys.stderr)
    elif name in causes:
        kind, cause = causes[name]
        cause = re.sub(r"#([a-z0-9-]+)$", r"[Known issues](../../../docs/KnownIssues.md#\1)", cause)
        how = "" if kind == "nogo" else HOW.get(state, f"ends with status {state[4:]}" if state.startswith("EXIT") else state) + ": "
        label, text = LABEL[kind], how + cause
    else:
        label, text = "UNEXPLAINED", state
        print(f"no cause for {name} ({state})", file=sys.stderr)
    count[label] = count.get(label, 0) + 1
    rows.append((name, label, text))

print(f"# Go's own test programs, converted by go2cs\n\nRead at commit `{sys.argv[2]}` with go1.26.12 on linux/amd64.\n")
print("""Go's repository has a folder of test programs, `test`. These are the ones that Go's own test runner builds and runs as
plain programs. Each one is run with `go run`, converted, built, run again as .NET, and compared: what it prints on both
outputs and its exit status. Go's sources are not kept here. `run.sh` fetches them from Go's release.

- **matches**: the same output and the same status.
- **known**: a difference in go2cs, with its cause or its entry in Known issues. [roots.md](roots.md) groups these.
- **out of scope**: the program tests Go's own compiler, linker or runtime, not what the language promises.
- **not run**: `go run` alone does not run it, or needs more than its source.

To read again at another commit, in a clean checkout:

```bash
bash src/tests/GoTestPrograms/run.sh . /path/to/a/scratch/folder
```

The reading is `reading.txt` in the scratch folder, and the script names every program that reads worse than in `last-reading.txt`. Then update `causes.txt`, copy the reading over
`last-reading.txt`, and write this page again:

```bash
python3 src/tests/GoTestPrograms/record.py src/tests/GoTestPrograms/last-reading.txt <commit> > src/tests/GoTestPrograms/README.md
```
""")
print("| State | Programs |\n|---|---|")
for label in ("matches", "known", "out of scope", "not run", "UNEXPLAINED"):
    if label in count: print(f"| {label} | {count[label]} |")
print("\n| Program | State | Why |\n|---|---|---|")
for name, label, text in rows: print(f"| `{name}` | {label} | {text.replace('|', chr(92) + '|')} |")
