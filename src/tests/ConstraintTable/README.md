# The constraint table

Small Go programs in which one generic function hands its type parameter on to another one. They ask one question of each go2cs:
does a program that the last release converts, builds and runs right still do so?

A type parameter whose constraint has methods becomes one of several C# forms, by its constraint, by the constraint of the
function it is handed to, by the element type and by the package each of them is in. Three shapes of ordinary Go were lost in one
change to these forms (issue 80), and each was found by a program that happened to have it.

`table.py` holds the factors and writes the programs:

| Factor | Values |
|---|---|
| constraint of the outer function | own, another package's, one that embeds another package's, an alias of an interface without a name, another package's alias, `error`, written in place, one that embeds the inner constraint, an alias of one that does |
| constraint of the inner function | the first seven of these |
| element type | plain, generic, an alias, another package's generic, and a plain or generic struct that has the methods from an embed: of a third package, or of the package that holds the functions |
| elements | values, pointers |
| the functions | beside `main`, in a library, in a library whose inner function is exported |
| the hand-over | a slice, `xs...`, an element, from a method of a generic type, as a func value, in two steps, by mutual recursion, none |
| the caller | leaves the slice alone, or replaces an element of it during the call |

The whole product is 48,384 programs. The table holds 576 of them, chosen so that every combination of values of any three factors is
in at least one. The choice has no chance in it, and is the same on every run.

`read.py` converts, builds and runs them, and compares what each prints with `go run`:

```bash
python3 src/tests/ConstraintTable/read.py <go2cs program> <checkout, or a version such as 1.26.12.1> <scratch folder>
```

It takes 20 to 35 minutes on four cores. A second start with the same arguments carries on where the first stopped. Its last lines
name every program that reads worse than in `last-reading.txt`; a silent difference is worse than a build that fails, and that is worse
than a refusal with a code. A change to the way a constraint is written should end with none. Then copy the scratch folder's
`reading.txt` over `last-reading.txt`.

## What the states mean

`last-reading.txt` has only `SAME`. The other states are those of the readings before it:

- `REFUSED` with `GO2CS2006`: go2cs copies the slice for the call, and the program could see that
  ([issue 80](https://github.com/ritchiecarroll/go2cs/issues/80), and [issue 179](https://github.com/ritchiecarroll/go2cs/issues/179)
  for an alias).
- `REFUSED` with `GO2CS2013`: one of the two functions takes a shape witness, and the other cannot.
- `NOBUILD` with `CS0314`: the outer constraint does not embed the inner one. Go compares the methods, C# the names.
- `DIFF`: a slice of values that go2cs copies, of a type from a third package. `GO2CS2006` does not look at these, so the program
  runs and reads the old element.

Read on linux-x64 with go1.26.12:

| Read | SAME | REFUSED | NOBUILD | DIFF |
|---|---|---|---|---|
| go2cs 1.26.12.1 | 104 | 287 | 183 | 2 |
| the tree of 2026-12-27, before issue 80 | 138 | 273 | 163 | 2 |
| with issue 80 for every constraint but an alias | 289 | 189 | 98 | 0 |
| with issues 80 and 179, `last-reading.txt` | 576 | 0 | 0 | 0 |

Programs that no release built are part of the table on purpose: they show what a change gains.
