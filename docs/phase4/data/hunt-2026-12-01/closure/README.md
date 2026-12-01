# Hunt: closure capture (G, 2026-12-01)

A systematic grid over the rules in `src/go2cs/variableAnalysisOperations.go` that decide whether a captured variable
is snapshot-copied, referenced through its heap box, or shared natively (COORD 20261201, the closure-capture order).
Base: master `4e3850f0b8` (converter, golib, `src/core`); Go 1.26.11, windows/amd64.

## The grid

`gen.go` writes one Go program per variable kind. Each cell is one function that declares a variable, captures it
one way, changes it one way at one point in time, and records what the function body and the captor see:

| Axis | Values |
|---|---|
| kind (11) | local `var`, `:=`, parameter, named result, receiver, `range`, `for` clause, type switch, `:=` in `if`, `:=` in `switch`, `select` receive |
| type (12) | named basic, struct (fields, a field one and two levels down, pointer methods at each), named array, struct of array, named array of struct, named slice, named map, named func, chan, interface, pointer, type parameter |
| captor (8) | closure, `go` literal, `defer` literal, literal nested in a literal, literal returned by a literal, range-over-func body, method value (`f := v.M`), `defer v.M()` |
| op | assign, field, element, pointer method (direct, one field down, two fields down, through an index), address taken then written (`&v`, `&v.f`, `&v[i]`), pointer-method value |
| where (7) | in the captor; after capture; before capture; by another closure; in a loop; captors collected in a loop and run after it; a captor that outlives the function |

17,519 cells (ids 1..17677; a cell whose op does not apply to its type takes no id).
`go run gen.go -perfile 100000 <dir>` writes `<dir>/<kind>/src` (a module) and `<dir>/<kind>/cells.tsv`.
Each program was run with `go`, converted
with go2cs into a separate output folder, built Release against the base tree, and run; the two outputs were joined
by cell id. One source file per program (`-perfile 100000`): with several files the converter itself can crash
(F1). A cell whose C# did not compile was recorded and left out, and the program regenerated without it (`-exclude`),
until the rest built: 16,869 cells ran in both, 650 did not compile. The prelude gained `begin`/`end` (used only by
`-direct`) after the run; every cell and `main` regenerate byte for byte.

`results/differing-cells.tsv` lists the 2,182 cells whose output differs (Go's line, then the C#'s);
`results/compile-failing-cells.tsv` the 650 that did not compile, with the first error.

Routed by COORD on 2026-12-01: R1 and C1 to P4; R3, R9 and C4 to P1; R7 to H; R8 to P2. F1, C2 and F2 were G's.

## Arms (dedupe against train 22)

- **union**: master + `claude/p1-method-value-binding` (with operand-receiver-copy and found1) +
  `claude/p4-clause-method-write` (with loopvar-version) + `claude/p4-variadic-spread-shares`; one conflict in
  `convIdent.go`, resolved by keeping both guards. P2's branch conflicts with P1's in the method-value receiver hoist,
  so it is its own arm. Run on all 11 kinds.
- **P2**: `claude/p2-array-copy-sites` alone (`local` and `for`).
- **M:N**: `-direct` programs (main calls each cell, so main is twinned), built with `GoTwinsFor` and the tree's
  `Directory.Build.targets` imported, run with `GO2CS_MN=1`: `mainꞏtwin` present and a `READING go-scheduler` line
  (all 11 kinds). The differing cells are exactly the plain run's in every kind.

## Roots

A cell counts under the first root it matches (R1, R3, R2, R4, then by kind). A cure was measured by running the
same programs on the arm; no arm cell differed where master's did not.

| Root | Shape | Cells | Status |
|---|---|---|---|
| R1 | pointer method two fields down (`v.mid.in.Add`), or its method value, in any captor | 334 + C1 | P4 (`claude/p4-closure-deep-receiver`, test only at `3b4c7b1ca3`) |
| C1 | that method value, or one through an index (`v.arr[0].Add`), inside a captor: CS0103 / CS1662 | 297 | R1's compile face |
| R2 | value-method value on a basic local reads late | 44 | cured on the union (P1), in every kind it ran |
| R3 | `defer v.M()`, pointer method, on a parameter, named result or basic local binds a copy | 29 | open (master and union) |
| R4 | value-method value or `defer v.Rec()` on an array-holding type reads late | 660 | cured on P2 (`local`: 60 of 60) |
| R5 | `range` variable snapshot under a write after capture | 388 | cured on the union (P4): `range` keeps only R1/R3/R4/R9 cells |
| R6 | `for` clause variable: a body write does not carry to the next iteration | 418 | cured on the union (P4): `for` keeps only R8 and R1/R3/R4 cells |
| R7 | type-switch clause variable (slice, map, pointer, interface, func, chan, type parameter) captured, then `&v` or a pointer-method value: writes land in a copy | 222 | open (master and union) |
| R8 | `for` clause variable holding an array: the per-iteration copy shares the array with the next iteration's | 81 | open (master, union and P2) |
| R9 | value-method value on a func-typed parameter, receiver or named result reads late | 6 | open (master and union) |
| C2 | `&v` of a pointer parameter or receiver that a closure captures: CS0029 | 50 | cured on `claude/g-closure-ptr-param` (2fcf3bb2b3, 3a5caeee1b): wider than the grid, CS0029 or CS1503 with or without a closure; all 50 cells match Go |
| C3 | `&v` or a pointer-method value on a `range`/`for` variable inside a captor: CS0103 / CS1662 | 298 | cured on the union (P4) |
| C4 | `defer v.arr[0].Add(…)` on a parameter, receiver or named result: CS0103 | 5 | open (master and union) |
| F1 | the converter crashes (`fatal error: concurrent map writes`): per-file escape-analysis goroutines write the package-wide `packageCaptureModeBoxIdents` unlocked (`escapeAnalysisOperations.go`, the `isInherentlyHeapAllocatedType` arm) | 1 of 10 conversions of a 12-file program | cured on `claude/g-converter-map-race` (df5245d8ea, train 22) |
| F2 | a pointer method on a named func type: CS8337 | the prelude | cured on `claude/g-closure-ptr-param` (c7be84d4e1); the grid has no pointer method on its func type |

`witness/` holds one standalone program per open root, each printing Go's answer. Run one with `go run <file>`; to
compare, copy it alone into an empty module, convert that folder with go2cs, build and run the converted project.

| Witness | At master and on the union |
|---|---|
| `r1-deep-receiver.go` | CS0103 (the method-value line) |
| `r3-defer-pointer-method.go` | `param end 1`, `result 1`, `local end 1` (Go: 4, 4, 11) |
| `r7-typeswitch-clause-address.go` | `[1]` twice (Go: `[1 7 8]`) |
| `r8-for-clause-array-copy.go` | iteration 1 `[1 12 3]` (Go: `[1 7 3]`) |
| `r9-func-type-method-value.go` | `param 2 2` (Go: `1 2`) |
| `c2-captured-pointer-param-address.go` | CS0029 |
| `c4-defer-indexed-pointer-method.go` | CS0103 |
| `f2-pointer-method-on-func-type.go` | CS8337 |
