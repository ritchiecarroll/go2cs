#!/usr/bin/env python3
"""record.py <reading> <commit> : writes README.md, every program that does not match, from a reading and causes.txt.

causes.txt holds `<program>|<class>|<cause>`: class `known` (its cause, or the anchor of its entry in docs/KnownIssues.md),
`text` (only the text of a message differs), `out` (it tests Go's own compiler, linker or runtime) or `nogo` (not run). A
program that does not match and has no line is named on stderr, and so is a line of a program that matches.
"""
import os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
reading = [line.split() for line in open(sys.argv[1], encoding="utf-8") if line.strip()]
causes = {}

for line in open(os.path.join(here, "causes.txt"), encoding="utf-8"):
    name, kind, cause = line.rstrip("\n").split("|", 2)
    causes[name] = kind, re.sub(r"^#([a-z0-9-]+)$", r"[Known issues](../../../../docs/KnownIssues.md#\1)", cause)

SILENT = ("convert5", "fixedbugs/issue22881", "typeparam/nested")  # prints another value, with no message
HOW = {"text-out": "prints other text", "text-err": "prints other text on standard error", "stops": "ends with another status",
       "stops-timeout": "does not end", "build": "does not build", "convert": "refused by the converter"}
PARTS = (("known", "Known: a difference in go2cs"), ("text", "Only the text of a message differs"),
         ("out", "Out of scope: tests Go's own compiler, linker or runtime"), ("nogo", "Not run"))
rows, matches = {kind: [] for kind, _ in PARTS}, 0

for name, state in reading:
    if state == "ok":
        matches += 1
        if name in causes: print(f"matches, and has a cause: {name}", file=sys.stderr)
    elif name not in causes:
        print(f"no cause for {name} ({state})", file=sys.stderr)
    else:
        kind, cause = causes[name]
        rows[kind].append((name not in SILENT, name, "**silent**" if name in SILENT else HOW.get(state, ""), cause))

print(f"""# Every program of Go's `test` folder that Go runs, converted by go2cs

Read at commit `{sys.argv[2]}` with go1.26.12, its own test sources, on linux/amd64: {len(reading):,} programs.

These are the programs that start with `// run` or `// rundir`, in every folder of `test`, `fixedbugs` among them. The
[record one folder up](../README.md) holds 408 of them, read with another script at its own commit. Here standard output, the
exit status and standard error up to the first goroutine are compared. Go's sources are not kept here.

[reading.txt](reading.txt) has one line per program. A program that matches is only there. To read again:

```bash
python3 src/tests/GoTestPrograms/every-program/run.py -tests <go sources>/test -converter <go2cs> -repo . -work <scratch folder> -results <results file>
```

A second start carries on where the first one stopped; the whole set takes about five hours on 4 cores. Then:

```bash
python3 src/tests/GoTestPrograms/every-program/run.py -reading <results file> > src/tests/GoTestPrograms/every-program/reading.txt
```

```bash
python3 src/tests/GoTestPrograms/every-program/record.py src/tests/GoTestPrograms/every-program/reading.txt <commit> > src/tests/GoTestPrograms/every-program/README.md
```

| State | Programs |
|---|---|
| matches | {matches:,} |""")
for kind, title in PARTS: print(f"| {title[0].lower() + title[1:]} | {len(rows[kind])} |")
for kind, title in PARTS:
    print(f"\n## {title}\n")
    print("| Program | Why |\n|---|---|" if kind == "nogo" else "| Program | How | Why |\n|---|---|---|")
    for _, name, how, cause in sorted(rows[kind]):
        cause = cause.replace("|", "\\|")
        print(f"| `{name}` | {cause} |" if kind == "nogo" else f"| `{name}` | {how} | {cause} |")
