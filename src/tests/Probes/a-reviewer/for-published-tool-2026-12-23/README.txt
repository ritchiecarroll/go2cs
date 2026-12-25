Go modules for a run with the published go2cs 1.26.11.1 (reviewer, 2026-12-23)

These are the programs I could not run at the published version from my side: they import packages that
were not in the offline package copy I worked from (strings, sort, bytes, maps, the encoding packages).
Each folder is one module: go.mod, the sources, and go1.txt, Go's own output (three go run runs, identical).
One output line per unit; the first token of a line is the unit's id.

The question for each is only the units that are NOT right at this train. A unit that is right at
1.26.11.1 and listed here as not right is what matters.

genx-full/      Generics across three packages (main, mid, lib): 522 units, 522 lines.
                State measured at 35cdde844d of this train (Windows, Debug): 501 right, 0 wrong, 21 refused
                or not building. The 21 ids are in not-building-at-this-train.txt; the units are functions
                u00NNN in main.go, shown from main() by show(NNN, ...).
                To build it without them, drop those functions and their show lines.

reflect-1/      Random types through json, xml, gob, text/template, fmt, reflect, sort, slices, maps:
                654 units, 654 lines. The output holds raw bytes: compare as binary text (diff -a).
                State at 35cdde844d: 652 right, 2 wrong (ids 00667 and 00676, both an unnamed array type
                inside a map: off-go-at-this-train.txt holds Go's line and this train's line for each).
                None not building.

gf1/            A type declared in a generic function, one type for each instantiation: 2 lines.
                State at the tip 856bc00890: line 1 wrong (a struct type argument prints "struct { a int }",
                Go prints "struct { main.a int }"); line 2 right.

NOT here because nothing in them is red at this train, so there is nothing to ask the published tool:
the three generics generators (610, 167 and 23 units, all right at 35cdde844d), reflect-libraries'
second program (690 units, all right), panic flow (2,322), flow and concurrency (70 and 21 units).
Their generators are in the folders beside this one.

More reduced programs that need those packages are added below as their state at the tip is known.
