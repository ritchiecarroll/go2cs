# Hunt: address chains (G, 2026-12-01)

The last hunt before the freeze (COORD 20261201, the address-chains order). P3 found that `&slice[i].arr[j]` does not
compile at master with no closure involved, so this grid covers address chains with no closure axis.
Base: master `4e3850f0b8` (converter, golib, `src/core`); Go 1.26.11, windows/amd64.

## The grid

`gen.go` writes the programs. Each cell declares a root, reaches a leaf through a chain of two to four steps,
applies one operation to the leaf through that chain, and reads the value back through the root (and, for a
receiver, parameter or result, through the caller's variable too).

| Axis | Values |
|---|---|
| root (9) | local, parameter, value receiver, pointer receiver, named result, package variable, boxed local (its address also taken), `range` variable, `for` clause variable |
| step (9) | field, pointer field, embedded field, embedded pointer, array element, slice element, map value read (a map of pointers), call result (a method returning a pointer into its receiver), parenthesized |
| op (8) | `&x` then a write, pointer method, promoted pointer method, method value, op-assign, `++`, `defer` of a pointer method, `&x` passed to a function that keeps it (a later write goes through the kept pointer) |
| leaf (4) | struct (embedding `Base`), named int, named array, generic struct `G[int]` |

Three sets keep the grid buildable: A, every chain of two, three and four steps on every root, with pointer method
and `&x` on the struct leaf; B, every two-step chain on a local with every op and leaf; C, twelve chains crossed with
every root, op and leaf. 9,906 cells. `go run gen.go <dir>` writes `<dir>/p00..p05/src` (one module per program,
one file each) and `cells.tsv`; it reproduces every program byte for byte.

Each program was run with `go`, converted with go2cs into its own output folder, built Release against the arm's
tree, and run; the outputs were joined by cell id. A cell whose C# did not compile was recorded with its first error
and left out (`-exclude`), and the programs regenerated, until the rest built. Leaving cells out repacks the later
programs; the join is by id, and on every arm each of the 9,906 cells ran in both or is recorded as not compiling.
One conversion at a time.

## Arms

| Arm | Converter and tree | Match Go | Differ | Do not compile |
|---|---|---|---|---|
| master | `4e3850f0b8` | 8,425 | 316 | 1,165 |
| union | master + the READY tips (below), `59716078db` | 8,497 | 259 | 1,150 |
| P2 | `claude/p2-generic-body-copies` `45cdd8944b` (contains `claude/p2-array-copy-sites`) | 8,425 | 316 | 1,165 |

The union: `claude/p1-method-value-binding`, `p4-clause-method-write` (with `p4-closure-deep-receiver`),
`p4-variadic-spread-shares`, `g-closure-ptr-param` (with `g-converter-map-race`), `h-promoted-pointer-record`,
`h-generic-impl`, `r-switch-literals`, `r-typeswitch-nil-arm`, `c1-nested-constraint`, `i9-constant-fidelity`,
`i9-ctrl-close-grace`, `p5-package-var-init`, `p5-m17-goroutine-init`, `p6-array-type-arg-zero`,
`p6-generics-union`, at their tips of 2026-12-01 ~19:45Z. Both P2 branches conflict with P1's in
`convSelectorExpr.go`, so P2 is its own arm; it matches master cell for cell.

`results/cells.tsv` gives every cell's axes, its status on each arm (OK, DIFF, CS = does not compile) and its root
on master and on the union. `results/differing-cells.tsv` lists the differing cells per arm (Go's line, then the
C#'s); `results/compile-failing-cells.tsv` the cells that do not compile, with the first error.

## Roots

A root counts only if it is open on the union. A cell takes its root from its first C# error, or, for a wrong
answer, from its chain.

| Root | Shape | Master | Union |
|---|---|---|---|
| A1 | an address, pointer method, method value or kept pointer whose chain crosses a pointer hop (embedded pointer, map value, pointer field, call result) and then goes deeper: the C# boxes a copy of the value behind the hop (`Ꮡ(r.e).Ꮡf`, `Ꮡ(r[0].f.f).of(…)`, `Ꮡ((r.p.ValueSlot)[1].f).Ꮡf`) and the write lands in the copy | 265 | 259 |
| K1 | the address (or a method on) an element of a named array type held in a field, `&r.f[1]`: `Ꮡr.at(FieldRefFunc<T, array<TElem>>, i)` cannot infer `TElem` from the named array, CS0411 | 464 | 464 |
| K2 | a pointer method called on a parenthesized addressable operand, `(r).get()`: Go takes `&r`, the C# calls on the value, CS1929 | 300 | 300 |
| K3 | the address of an array element reached through a slice element or an embedded pointer, `&r[1].f[1]`, `&s[1][1]`, `&o.e[1]` (P3's `&slice[i].arr[j]`): the C# names a box the variable does not have, CS0103 | 261 | 248 |
| K4 | the address of an element of an array of arrays in a package variable or behind a pointer receiver, `&g[1][1]`: the C# indexes the box, CS0021 | 58 | 58 |
| K5 | a pointer receiver of an array type indexed, `(*(r))[1].Inc()` or `(*r[1].get())`: CS1061 (`ValueSlot` or `at` on the `this ref` value) | 43 | 43 |
| K6 | a promoted pointer method (`Bump`) on a `G[int]` value reached through a pointer field or an array element: the type argument is emitted as an expression, CS1525 | 29 | 20 |
| K7 | the address of an element three arrays deep under an embedded struct, `&r.e[1][1][1]`: the field accessor is applied to the wrong box, CS1929 (CS1061 in the witness) | 10 | 10 |
| U1 | new on the union, from `claude/p4-closure-deep-receiver` (`ac71d0c326`): `(r).f.Inc()` on a pointer receiver emits `Ꮡr.Ꮡf.Inc()` for a `this ref` receiver, and `defer (*r.e.get()).Inc()` names `Ꮡrʗ1`/`Ꮡrʗ2`, never declared; CS0103 | 0 | 7 |
| A2 | a method value or `defer` through a parenthesized step reads late | 51 | 0 (cured on the union; 3 of its cells are U1 there) |

U1 was traced by converting its witness with every READY tip's converter: only `p4-closure-deep-receiver` and the
branches that merge it change the two lines. At master the first shape compiles and is wrong (A2); the second
compiles and is right.

## Witnesses

`witness/` holds one standalone program per open root, each printing Go's answer in its header. Run one with
`go run <file>`; to compare, copy it alone into an empty module, convert that folder with go2cs, build and run.

| Witness | master, union and P2 |
|---|---|
| `a1-address-behind-pointer-hop.go` | `embedptr 1`, `map 1`, `slice 1` (Go: 6, 2, 6) |
| `k1-named-array-field-element.go` | CS0411 |
| `k2-pointer-method-through-parens.go` | CS1929 |
| `k3-array-element-under-element.go` | CS0103 (`Ꮡr`, `Ꮡo`) |
| `k4-array-of-array-element.go` | CS0021 |
| `k5-paren-deref-pointer-receiver.go` | CS1061 |
| `k6-promoted-method-generic-element.go` | CS1525 |
| `k7-nested-array-under-embed.go` | CS1061 |
| `u1-union-regression.go` | master and P2: `paren v 1 x 1` (Go: 2, 2), defer right; union: CS0103 (`Ꮡr`, `Ꮡrʗ1`, `Ꮡrʗ2`) |
