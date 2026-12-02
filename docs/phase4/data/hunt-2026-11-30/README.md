# Reviewer hunt programs, 2026-11-30 to 2026-12-01 (lane P3)

Go programs written while reading the train 22 seats. They are kept as regression cover: after .5 they
are to be folded into a few multi-file behavioral projects, one per area, and compared with Go's output.

**Go source only.** Every file is a complete `package main` program. Several files of one folder
declare the same names, so a folder is not a package: run one file at a time.

## Command

```
mkdir run && cp <area>/<name>.go run/main.go && cd run
printf 'module go2cs/probe\n\ngo 1.26\n' > go.mod
go run .                              # the oracle, Go 1.26.11
go2cs -go2cspath <repo>/src . .       # the converter built at the base named below
```

Exceptions to the `go 1.26` line: `loopvar/p4lv-probe.go`, `p4lv-probe2.go` and `p4lv-probe3.go` are
pre-1.22 loop variable programs and need `go 1.21`; `operand-order/opord.go` was written under `go 1.24`.
The two programs in `package-init/`, the folders `package-init/p5m17-pa/` and `package-init/p5m172-pa/`, the two folders
`generics/c1cc-pd/` and `generics/c1cc-pe/` and the folders `struct-literal/p5ke-pa/` and `address-of/gaph2-pj/` are several packages each: copy the folder as it is, add the
same `go.mod` at its root, and run it in place (the module path `go2cs/probe` is what their imports
name).

## Result

**No C# was built or run for any of these.** The review box has no .NET SDK. Each result is from reading
the C# the converter emitted at the base named, and is written up in the lane's post of that time under
`docs/phase4/inbox/COORD/<timestamp>-P3.md` on the mailbox branch. "Go" below is `go run .` on
Go 1.26.11: exit code and number of stdout lines, the same on two runs for every program.

A program listed as "matched" had no row whose emitted C# read differently from Go at its base. A program
with wrong rows has them named in the post; the cure is the owning lane's seat.

### array-copy (base: P2 `claude/p2-array-copy-sites` bb149d84c0, post 20261201T010144Z)

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| p2ac-probe.go | 0, 12 | implicit conversion to `any` and to an interface, fields, maps, slices, channels, returns | matched |
| p2ac-probe2.go | 0, 8 | range, deref, swap, nested rows, literals, go/defer arguments, `Box[S]` copies, explicit conversions | wrong: `g := F(s)`, `e := any(s)` take no copy |
| p2ac-probe3.go | 0, 4 | an explicit conversion to an interface type in eight positions, named array, plain array | wrong in every row |
| p2ac-probe4.go | 0, 7 | methods of generic types (`Set`, `Get`, `Push`, `Top`), inferred generic calls, method values | wrong: `b.Set(a)`, `b.Get()`, `st.Top()`, `Box[T]`, `set := b.Set` |
| p2ac-probe5.go | 0, 17 | returns, method values, method expression, defers, assertions, type switch, range, closures | matched |
| p2ac-probe6.go | 0, 2 | generic call sites: `Wrap[E]` parameter, explicit instantiation, func value, variadic, constraints | wrong: `Hold(w)`, `Keep[[2]int](a)`, `kf(a)` |

### method-value

Bases: P1 `claude/p1-method-value-binding` e3f020deb4 (posts 20261201T010653Z, 20261201T011256Z) for
`p1mv-*`; P1 nil-guard 15e8234115 and its base (post 20261130T215345Z) for `p1rc-*`; master 4e3850f0b8
for `master-*`.

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| p1mv-probe.go | 0, 17 | named basic locals, promotion through a pointer, call/index/map receivers, package initializers, pointer receivers, interfaces, literals, loops, defers, a send, if/switch init | wrong: `psi.Get` (interface method promoted through a pointer) |
| p1mv-probe2.go | 0, 2 | interface methods promoted through a pointer, as a method value and as a direct call; a nil pointer at the binding | wrong: `psi.Get`, `wp.Get` |
| p1mv-probe3.go | 0, 11 | package-level initializers in every literal position, a var read before its declaration, func literals in package vars, named basic parameters, results and loop variables | matched |
| p1mv-probe4.go | 0, 19 | defer and go over a named basic local, a boxed local, promoted value and pointer methods, package variables, interfaces, fields, a closure near miss | matched |
| p1mv-probe5.go | 0, 5 | two-level promotion paths, receivers that are literals, a nil embed at the binding, pointers to pointers | matched |
| p1mv-probe6.go | 0, 1 | a call written to the left of a method value whose receiver is a call, in a call, two literals, a defer and a go | wrong: the receiver call runs first |
| p1mv-probe7.go | 0, 1 | the same order question in `:=`, `=`, a binary operand, a return, the with-parameters form and a receive | wrong in every row |
| p1rc-probe.go to p1rc-probe5.go | 0 | method values over value and pointer receivers, array-holding receivers, `&&` operands, named types | master read the receiver at each call outside `:=`; see the post |
| master-probe6.go | 0, 13 | a receiver that is a call: called once per method value, at its evaluation | wrong at master (called at each call of the func value) |
| master-probe7.go | 0, 7 | field-chain and index receivers kept through a func value | wrong at master (read late) |
| master-probe8.go | 0, 8 | pointer and value receivers from calls, a deferred `newSrv().Close()` | see the post |

### defer-spread (base: C2 `claude/c2-defer-spread-receiver` 5e289124e4, post 20261201T011504Z)

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| c2d-probe.go | 0, 3 | `defer recv.m(g())` over nine receiver kinds, four callee kinds, spreads nested in arguments | wrong: named basic local, value method promoted through a pointer (both right on a union with P1 e3f020deb4) |
| c2d-probe2.go | 0, 3 | package-level receivers and callees, nested spreads in an index, a literal, a conversion, an if, a switch, a deferred literal, a go | wrong: `defer gw.m(g())` (right on the same union) |
| union-probe2.go | 0, 2 | method values beside nested spreads in go/defer arguments | wrong on the union: `defer use4(f(g()), mk().Get)` runs g, mk, f where Go runs g, f, mk |

### loopvar (base: P4 `claude/p4-loopvar-version` fba31b18a07, post 20261201T003229Z)

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| p4lv-probe.go | 0, 11 | pre-1.22 three-clause and range loops, shadowing, defers | see the post |
| p4lv-probe2.go | 0, 5 | pre-1.22 loops capturing struct and array-holding variables | see the post: a captured loop variable of non-basic type is still copied per closure |
| p4lv-probe3.go | 0, 9 | pre-1.22 loops capturing pointer and interface variables, `&v` stored, defer and go closures | the same finding |
| p4lv-probe-cap.go | 0, 7 | range variables written after a closure captured them in the same iteration | wrong at master as well (FOUND A of the post) |
| master-probe-cap.go | 0, 5 | closure capture of a variable written through a pointer and directly, at master | see the post |

### constants

Bases: i9 `claude/i9-constant-fidelity` fa8cde0c60 (post 20261130T232837Z) for `i9c-*`, c909114742
(post 20261201T003701Z) for `i9d-*`; P6 79164811fc for `fma.go` (post 20261201T001144Z); G
`claude/g-constant-go-args` 74c46794da for `master-probe-g.go` (post 20261130T222149Z).

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| i9c-probe.go to i9c-probe5.go | 0 | untyped float and complex constant expressions, division of complex values, named float types | see the post: untyped float short declarations stepped in float64 at master |
| i9d-probe.go | 0, 12 | the fold of the first read: complex division, `-0`, named complex types, increments | see the post |
| i9d-probe2.go, i9d-probe3.go | 0, 5 each | constant float expressions outside `:=`: `var`, arguments, returns, fields | wrong: only `:=` folds exactly, the rest step in float64 |
| i9d-probe4.go | 0, 2 | generic complex division through a map element and a call-indexed element | NIT: the indexed compound form keeps the plain operator |
| fma.go | 0, 1 | `x*y + z` under `//go:noinline`: fused or not, by architecture | documentation question only |
| master-probe-g.go | 0, 0 | constants of every kind as arguments of a `go` statement | see the post: string constants launched plain |

### generics

Bases: C1 `~string` 2d56f87780 (post 20261130T220023Z) for `c1as-*`; C1 08c2c9be8c (posts
20261130T224559Z, 20261130T224713Z) for `c1b-*`, `master-probe-nest.go`, `master-probe-num.go`; C1
`claude/c1-nested-constraint` a195e1a05b (post 20261201T004235Z) for `c1n-*`; H `claude/h-generic-impl`
4f324952ec (post 20261130T233526Z) for `hgi-*`.

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| c1as-probe.go to c1as-probe3.go | 0 | `~string` type parameters: conversions, switches, comparisons, constraints joined with `comparable` | see the post: one silent and four compile-error shapes outside the ruled list |
| c1b-probe.go to c1b-probe3.go | 0 | nested and joined constraints over strings, byte slices and numbers | see the posts |
| master-probe-nest.go, master-probe-num.go | 0 | a constraint that embeds another: `v == 0`, literals, conversions, slices, maps | wrong at master, see the posts: `v == 0` is false; conversions and literals do not compile |
| c1n-probe.go | 0, 7 | the nested-constraint seat's shapes over signed, unsigned, float and joined sets | see the post (no finding in the seat's diff) |
| c1n-probe2.go | 0, 2 | a numeric type parameter converted to a named numeric type (`Count(v)`, `Celsius(v)`) | wrong at master: does not compile |
| c1n-probe3.go | 0, 1 | `interface{ ~string \| ~[]byte; comparable }` | matched |
| hgi-probe.go, hgi-probe-anon.go, hgi-probe-local.go | 0 | generic types whose method or field shares a type parameter's name; anonymous and local generic shapes | see the post: two shapes of the same class left |

### golib-values (Go only; bases are G `claude/g-golib-value-fidelity` commits)

| File | Go | What it holds | Result |
|---|---|---|---|
| gprobe.go | 0, 14 | map keys and equality over structs, arrays, interfaces, NaN, unhashable parts | read against d2d3c9f25a, post 20261130T233216Z |
| gprobe2.go | 0, 4 | panic values of basic kinds | read against b2e3629675, post 20261201T003926Z |
| gprobe3.go | 1, 0 | how the runtime prints a panic value of each kind (it exits by panicking; the text is on stderr) | same post: three NITs |
| gprobe4.go | 0, 2 | a struct key with nine fields, one an interface holding an adapter or an unhashable value | read against b7c8ab9aa8, post 20261201T004538Z: nine or more fields keep the plain hash |

### operand-order

Bases: C2 `claude/c2-spread-left-calls` 368e8ef81b (post 20261130T212123Z) for `c2l-*`; 8943ac9895
(post 20261130T230313Z) for `c2f-*`; P1 `claude/p1-operand-receiver-copy` ca02500c74 (post
20261130T230423Z) for `p1u-*` and `master-probe-deref.go`.

| File | Go | What it holds | Result at the base |
|---|---|---|---|
| c2l-probe.go, c2l-probe2.go | 0, 12 each | a multi-value spread in operands of `&&` and `\|\|`, with calls to its left and right | wrong at 368e8ef81b in the prefix form; cured at 8943ac9895 |
| c2f-probe.go, c2f-probe2.go | 0 | the folds of those findings: prefix precedence, a spread's own receiver, two spreads in one statement | one two-spread shape left, disclosed at 5ef3f513a1 |
| c2f-probe-defer.go | 0, 1 | a spread nested in a defer argument | did not compile until C2 a4053ba43c |
| p1u-probe.go, p1u-probe2.go | 0 | spreads and receiver copies together on the merge of the two seats | matched |
| master-probe-deref.go | 0, 1 | `go f(*&x, done)` and dereferenced arguments of go statements | see the post |
| opord.go | 0, 18 | operand order across assignments, index expressions and calls that write their operands | written 11-24 for the operand-order seat; result not recorded here |

### package-init (base: master 4e3850f0b8; posts 20261130T223702Z, 20261130T224338Z)

| Folder | What it holds | Result at the base |
|---|---|---|
| order/ | five packages that register themselves from `init`; prints the order | wrong at master: depth-first where Go sorts by import path |
| init/ | a package-level var initialized from a registry that a blank-imported driver fills in its `init` | wrong at master: the static constructor ran before the imports were forced |

### Second batch, added 2026-12-01 (programs written after 01:15Z)

The same rules and command as above. Each row names its own base and post.

| File | Go | Base and post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/c1n2-probe.go | 0, 6 | C1 fold fd58324372, post 20261201T012254Z | a numeric type parameter converted to named numeric types and `time.Duration`, methods of `Box[T Number]` | see the post: the named-numeric cure reads right |
| constants/i9f-probe.go | 0, 18 | i9 `claude/i9-constant-fidelity` 4a6ebf0ad0, post 20261201T015708Z | constant float expressions over typed and untyped named constants, float32, conversions, unary forms, comparisons, package vars, `any` and generic slots, complex | see the post: typed constants are right; a unary minus over a parenthesized constant sum steps in float64 |
| constants/i9f-probe2.go | 0, 7 | the same | unary plus and minus over a parenthesized constant sum; a named float type with a `String` method | wrong: `-(a1 + b2)` prints -0.30000000000000004 (same at master); `Radians(math.Pi) / 2` loses its type |
| constants/i9f-probe3.go | 0, 8 | the same | a constant expression of a named float, float32 or integer type in `any`, generic, return, literal, map and channel positions | wrong: the fold emits a bare double literal, so the named type is lost in every inferred slot |
| operand-order/c2rs-probe.go | 0, 27 | C2 `claude/c2-read-spread` 769bb7ecd3, post 20261201T021312Z | a multi-value spread beside an indexed read (`s[idx()] + f(g())`) in `:=`, `&&`, `\|\|`, a `for` condition, a `switch` tag, a return, a store and further statement forms | see the post: 54 of the 60 rows of the five programs read as Go |
| operand-order/c2rs-probe2.go | 0, 19 | the same | reads of maps, strings, arrays, nested slices, struct fields, pointers and captured locals beside a spread; `len`; a go statement, a select send, a tuple assignment | see the post |
| operand-order/c2rs-probe3.go | 0, 7 | the same | a spread inside an index or key: comma-ok map index, plain map and slice index, a store, an `if` with a comma-ok initializer | wrong: in `v, ok := m[idx()+f(g())]` g runs before idx (same at master) |
| operand-order/c2rs-probe4.go | 0, 8 | the same | the same inside a comma-ok receive, a comma-ok assertion, a comma-ok assignment, a slice bound, a literal key, a receive, a range operand and `delete` | wrong in the three comma-ok rows (same at master) |
| operand-order/c2rs-probe5.go | 0, 1 | the same | a send whose channel is indexed out of a slice that the spread rewrites | matched: Go indexes the channel slice at the send |
| method-value/p1mv2-probe.go | 0, 20 | P1 `claude/p1-method-value-binding` d634cae223, post 20261201T021604Z | a call written to the left of a method value over call, promoted, pointer, interface, index, field, deref and receive receivers; three arguments, a spread, `&&` | wrong: an index, field or deref receiver that holds no call is copied ahead of the left call |
| method-value/p1mv2-probe2.go | 0, 13 | the same | the same question over plain identifiers (local, package, promoted) and a value method promoted through a value embed on a call receiver | wrong: `use(c.Inc(), c.Get)` Go 1, C# 0; `use(h(), mkw().Get)` binds late |
| array-copy/p2fx-probe.go | 0, 13 | P2 `claude/p2-array-copy-sites` 8d1e34ead4, post 20261201T022702Z | the fmt print family beside another operand whose `String` or `Error` writes the array; a writer that writes it; explicit conversions to `any` and to an interface | wrong: the exempt array is read after the other operand's method ran (rows 1 to 7) |
| array-copy/p2fx-probe2.go | 0, 7 | the same | an explicit conversion to an interface in about twenty positions; defer, go and a func value of `fmt.Println` | matched; the converter refuses the anonymous interface conversion `i16`, so remove that line to read the rest |
| array-copy/p2fx-probe3.go | 0, 9 | the same | a pointer `String` that writes its own array field, printed in the same call; `go fmt.Fprintln`; `any(t)` in a generic body | wrong: `fmt.Println(c, c.hits)`; `gen` takes no copy (a generic-body shape) |

### Third batch, added 2026-12-01 (programs written after 02:30Z)

A new folder, `switch-literals`, holds the programs about constant case labels. `switch-literals/rsl-pc.go`
holds the characters U+2028, U+2029 and U+0085 raw, in literals and in comments: that is what it tests, so
do not normalize the file.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| operand-order/c2sw-probe.go, c2sw-probe2.go | 0, 20 and 0, 10 | C2 `claude/c2-switch-tag-spread` 8e4d84c7cf, post 20261201T023347Z | a spread call in a switch tag: with an init statement, labeled, nested, in a go literal, over interface, pointer, bool, string, uint8 and named tags; a type-switch guard and tagless cases | the tag cure reads right in 17 rows; wrong (compile error, same at master): a spread in a type-switch guard and in a tagless `f(g()) == 4` case |
| switch-literals/c2sw-probe3.go, c2sw-probe4.go | 0, 5 each | master 4e3850f0b8, post 20261201T023821Z (withdrawn 024932Z: it is R's seat) | untyped constant case labels under an interface tag: integers, named constants, strings, errors, a loop over `[]any` | wrong at master: an untyped integer label never matches the boxed value |
| defer-spread/p4gd-probe.go, p4gd-probe2.go | 0, 28 and 0, 26 | P4 `claude/p4-go-defer-variadic` 41fe2e2b78, post 20261201T024326Z | defer and go of a spread call over identifier, index, map, pointer and call receivers, func values, method values and method expressions, a named slice type | wrong: a receiver that is not an identifier, and a callee that is a call, are read when the deferred call runs |
| defer-spread/p4gd-probe3.go | 0, 15 | the same | defer and go of a callee that is a call, an index, a map element, a field, a literal or a dereference, without a spread | see the post, item 2: a variadic callee that is a call runs late (same at master) |
| defer-spread/p4gd-probe4.go | 0, 4 | the same | a select receive into a map element: value and ok targets, a map of maps, a named map, a type-parameter map | matched, except the type-parameter map (item 4) |
| defer-spread/p4gd-probe5.go | 0, 1 | the same | a select receive into an element of a map of arrays | wrong: does not compile (the indexer chosen has no setter) |
| defer-spread/p4gd-probe6.go | 0, 5 | the same | `go` of a spread call over an index and a call receiver | wrong: `go as[0].add(xs...)`, `go mk().add(xs...)` |
| generics/c1cx-probe.go | 0, 5 | C1 `claude/c1-nested-constraint` f374fb686f, post 20261201T024626Z | fifteen ways a constant meets a type parameter whose set admits a complex type | thirteen fail the C# build by reading; the comparison is refused; the declared variable is silent (next row) |
| generics/c1cx-probe2.go | 0, 3 | the same | a variable declared as such a parameter with a constant value, a named constant, a mixed set | wrong at that base: `any o = 1`, silent; refused from f2fa929709 |
| generics/c1g-pa.go | 0, 6 | C1 f2fa929709 and master, post 20261201T032331Z | twenty-two functions in which a constant meets such a parameter | three declarations refused; every other form fails the C# build by reading |
| generics/c1g-pb.go | 0, 1 | the same | the declared variable in a generic type's method, a function literal, a mixed set, a parenthesized constant | refused at all four |
| generics/c1g-pc.go | 0, 3 | the same | the refusal's near misses: a variable declared from a value, from a constant over a set with no complex term, and with no value | matched |
| generics/hgi2-pa.go | 0, 5 | H `claude/h-generic-impl` 805157db10, post 20261201T030002Z | local named types and anonymous structs in generic functions, with fields named like a type parameter | matched, except `f4` (a field named like a parameter reached only through a nested local type) |
| generics/hgi2-pb.go | 0, 2 | the same, and master | a lifted anonymous struct reused by a function with another parameter order; a local type and an anonymous struct in a method of a generic type | wrong: the reuse takes the reading function's order; the method's lifts lose the receiver's parameters (same at master) |
| generics/hgi2-pc.go | 0, 5 | the same | methods promoted two levels down through generic embeds | wrong: the forwarder keeps the deepest struct's type parameter |
| constants/i9g-p4.go | 0, 9 | i9 `claude/i9-constant-fidelity` 67b0d0370d, post 20261201T031142Z | constants declared from expressions (untyped, typed, a named float type, local) and their uses | matched |
| constants/i9g-p5.go | 0, 4 | the same | literal sub-expressions inside expressions over named constants | matched |
| switch-literals/rsl-pa.go | 0, 6 | R `claude/r-switch-literals` 85753342e6 and master, post 20261201T031600Z | forty values through switches over an `any` tag: untyped integer, rune, float and string labels, labels beyond 32 bits, typed labels, mixed lists | matched, except a literal label beyond 32 bits (read as a compile error, same at master) |
| switch-literals/rsl-pb.go | 0, 5 | the same | what must not move: type-parameter tags, a `~string` tag, a comparable tag, an interface tag with a struct label, error and nil, named-type labels | matched; one line differs from master, the cure |
| switch-literals/rsl-pc.go | 0, 2 | the same, correction 20261201T031841Z | the three separators in a string, a rune, a byte slice, a constant, a case label, raw strings and comments | matched for every literal; a line comment keeps the raw separator |

### Fourth batch, added 2026-12-01 (programs written from 03:30Z to 05:40Z)

`loopvar/p4lv2-py.go` is a pre-1.22 loop variable program and needs `go 1.21`, like the three named above.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| method-value/p1mv3-pa.go | 0, 27 | P1 `claude/p1-method-value-binding` 34afd60676, post 20261201T034644Z | a method value beside a call that writes its receiver: loop conditions and post statements, `&&` and `\|\|` operands, an if init, a switch tag, a tagless label, returns, defer, a literal, a range body | see the post: a call written to the left of the method value reads right; the `right only` row is item 1 |
| method-value/p1mv3-pb.go | 0, 19 | the same | a call written to the RIGHT of a copied method value over identifier, promoted, pointer-promoted, index, tuple, literal, binary, interface and call receivers; a method value in a switch tag, a tagless label, if and for conditions and a switch init | wrong: `use3(0, c.Get, c.Inc())` Go 101, C# 1 (five rows); the tag and the tagless label take no copy (same at master) |
| method-value/p1mv3-pc.go | 0, 4 | the same, and master | a method value and a call in one `:=` or `=` tuple | wrong at master and here: the snapshot's name replaces every use of the variable in the statement |
| method-value/p1mv3-pd.go | 0, 5 | the same | a method value in a tuple beside an address-of, a call that takes the address, a field store, a copy of the receiver and a second method value | see the post, item 3 |
| method-value/p1mv5-pe.go | 0, 15 | P1 626e6e77a9, post 20261201T053344Z | the fold: the right-side call in a short-circuit operand, return tuples, a switch init and tag, two labels, if and else-if, an increment and an op-assign, defer arguments, a send, a composite literal; pointer and interface receivers reassigned | see the post: right ahead of a statement; the value method through a pointer variable is item 2 |
| method-value/p1mv5-pf.go | 0, 9 | the same, 34afd60676 and master | a value method through a pointer variable and a pointer element; the copy inside a condition: an `&&` operand, a lone tagless label, two labels, a for condition; an index expression and an op-assign that store the method value | wrong: `e := &C{}; use3(0, e.Get, e.Inc())` Go 101, C# 1 (same at master); the copy stands ahead of the right call inside each condition (the lone label regressed against master); `xs[store(o.Get)]++` is wrong at master |
| defer-spread/p4gd2-probe7.go | 0, 42 | P4 `claude/p4-go-defer-variadic` 549c7c9c47, post 20261201T035727Z | defer and go of spread calls over pointer-method receivers (field, array and slice elements), field, index and map callees, a conversion, a generic callee, nested and parenthesized callee calls, method expressions | see the post: the receivers and the callee calls read right; the field, index and map callees are item 1 |
| defer-spread/p4gd2-probe8.go | 0, 12 | the same | a callee that is a pointer field, a slice element, a map element or a dereference, variadic and plain, written after the statement | wrong: a variadic callee of those forms is read when the deferred call runs (`defer h.f("a", xs...); h.f = f2` Go f1, C# f2) |
| defer-spread/p4gd2-probe9.go | 0, 17 | the same | a callee that is a call with no argument or with a spread only, a field of a call, a func literal called with a spread | see the post, item 1 |
| defer-spread/p4gd3-pe.go | 0, 32 | P4 4127f2b551, post 20261201T052628Z | the fold: field, index, map and dereference callees for defer and go, at arity zero, with results, variadic and fixed; parameter callees | see the post: the fold reads right; the parameter callee is the next row |
| defer-spread/p4gd3-pf.go | 0, 12 | the same, and master | a local func value as the callee: a parameter, a named result, a plain local, an address-taken local, a local a literal reads or writes, a range variable, an outer local deferred inside a literal | wrong, same at master: the parameter and the named result are read late (Go f1, C# f2); a local a literal reads is read late; a local a literal writes names an undeclared variable (compile error by reading) |
| defer-spread/p4gd3-pg.go | 0, 6 | the same, and master | a parameter callee of arity zero that keeps its lambda: a named func type, a result, a variadic parameter | wrong, same at master: `defer c(); c = c2` over a named func type, Go c1, C# c2 |
| loopvar/p4lv2-pw.go | 0, 17 | P4 `claude/p4-loopvar-version` 46c578bed2, post 20261201T052953Z | a per-iteration variable written after a closure captures it, in a function body: three-clause loops, range over an integer, a string, a map, a channel and an iterator function, an index variable, a pointer method, a stored address, a nested literal, a closure that writes, a deferred closure | matched (16 shapes) |
| loopvar/p4lv2-px.go | 0, 7 | the same | the same write when the loop sits inside a func literal or a `go` literal; a closure that writes; a deferred closure at the top level | wrong: the closure keeps a snapshot (`t.n += 10` after the capture, Go `11 12`, C# 1 2); the post lists the shapes |
| loopvar/p4lv2-py.go | 0, 4 | the same | pre-1.22 loops (one variable for the whole loop) inside func literals: range, three-clause, a deferred closure | matched |
| array-copy/p2fx2-probe4.go | 0, 18 | P2 `claude/p2-array-copy-sites` edb6ade240, post 20261201T042402Z | the every-operand rule of the fmt print family: near misses where no operand offers a method, and operands whose `String`, `Error` or `Write` writes the array | matched |
| generics/hgi3-pd.go | 0, 6 | H `claude/h-generic-impl` 52ee693b1d, post 20261201T042541Z | local types and anonymous structs in methods of a generic type: one parameter used, renamed parameters, inside a literal, none used, the same local name in three receivers | matched |
| operand-order/c2sw2-pa.go | 0, 19 | C2 `claude/c2-switch-tag-spread` 310c678b14, post 20261201T053815Z | a spread call in a type-switch guard (bound and plain, with an init statement, in a loop) and in tagless case labels (after a matching case, two in one case) | matched |
| operand-order/c2sw2-nilarm.go | 0, 3 | the same, and master | a `case nil:` arm of a bound type switch that uses the guard variable | wrong, same at master: the arm names a variable no one declares (compile error by reading) |

### Fifth batch, added 2026-12-01 (programs written from 05:40Z to 06:50Z)

Two new folders, `variadic-spread/` and `interfaces/`. The three `package-init/p5pv-*` folders are several files
each: copy the folder as it is and add the same `go.mod` at its root. `p5pv-ta` and `p5pv-tc` carry test files:
their oracle is `go test .` as well, and they were converted with `go2cs -tests -test-action convert <dir> <out>`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| variadic-spread/p4vs-pa.go | 0, 30 | P4 `claude/p4-variadic-spread-shares` 76f6f189b6 (master's converter), post 20261201T055859Z | what a callee does with a variadic parameter that was given a spread: sorted, converted, stored in a field, a map, a literal and an interface, sent, returned, resliced, cleared, address taken, reassigned, passed on, appended, copied out, `cap` read | see the post: every callee that keeps or writes reads right; `cap` in a callee that only reads is item 1 |
| variadic-spread/p4vs-pb.go | 0, 31 | the same | the capacity a read-only callee sees, and call sites: a named slice, a map element, a dereference, a call result, a func value passed on, recursion, a type-parameter slice, a generic type's method, a promoted pointer method, `...any`, `...string`, a struct element | see the post: `capOf(s...)` over `make([]int, 2, 7)` Go 7, C# 2 by reading (item 1); the call sites read right |
| variadic-spread/p4vs-pc.go | 0, 4 | the same, and P4 4127f2b551 | defer and go of a spread call that keeps or writes the slice | see the post, item 3: at master the deferred spread does not compile by reading (known) |
| generics/hgi3-pe.go | 0, 13 | H `claude/h-generic-impl` 52ee693b1d, post 20261201T062646Z | an anonymous struct from a generic function used where a plain struct of the same shape is expected: an argument, a declared variable, a slice, a map literal value; fields named like the type parameters; a generic type's method | wrong, loud: the lifted type does not convert to the plain one (compile error by reading); see the post, FOUND 2 |
| operand-order/c2rs2-pa.go | 0, 24 | C2 `claude/c2-read-spread` 3da9567e3f, post 20261201T062904Z; again at 9cf7a86ded, post 20261201T065027Z | comma-ok forms whose operand holds a spread: map index, receive and assertion with `:=` and `=`, a call on the left side, nested indexes, blanks, two spreads, if, else-if, switch and for inits, a func literal | at 3da9567e3f matched except the rows with a call on the left side (item 1); matched at 9cf7a86ded |
| operand-order/c2rs2-pb.go | 0, 10 | the same | `arr[li()], ok = m[f(g())]` beside its single-value twin; a for init and post statement | the same |
| operand-order/c2ch-px.go | 0, 10 | C2 `claude/c2-spread-chain` b50aaadec5, post 20261201T065027Z | the folds crossed: a comma-ok init ahead of a type switch guard and of a tag that hold a spread; a defer argument, a tagless label and a comma-ok in one func literal; a go argument | matched |
| interfaces/hw7-pa.go | 0, 13 | H `claude/h-wall7-defined-error` 33bb2d8d2a and master, post 20261201T063158Z | defined types over named interfaces: a chain of three over a local interface, an alias in the chain, defined types over `error`, `fmt.Stringer`, `io.Reader` and `any` | matched at the tip; at master nine conversions name adapters nothing generates (compile error by reading) |
| method-value/p1mv6-pg.go | 0, 24 | P1 `claude/p1-method-value-binding` 669668d96f, post 20261201T063929Z | a copied method value beside a later call that writes its receiver: `\|\|` and negated conditions, an assigned condition, pointer fields and embedded pointers, an interface and a pointer method in conditions, a tag and its label, select send, range, a for post statement, a closure, a nil pointer receiver, package-level initializers | matched, except the type switch guard row (item 1) |
| method-value/p1mv6-ph.go | 0, 7 | the same, 626e6e77a9 and master | the same pair inside a type switch guard: two-type and one-type arms, no binding, a pointer, an interface, an init statement | wrong at 669668d96f: Go 101, C# 1 by reading (item 1); master and 626e6e77a9 print Go's value for the value-receiver rows; the interface row is wrong at all three |
| method-value/p1mv6-pi.go | 0, 15 | the same, and master | more statement forms: a select receive's channel index, go arguments, a return under a defer, a plain for condition, if and else-if, a closure in a condition, comma-ok assertion and map index, a tuple, a generic call, a struct literal, an index store, `(*p).Get`, a range over a slice, a labeled loop | matched, except the comma-ok assertion, the comma-ok map index and the select receive index (item 2, same at master) |
| method-value/p1mv6-pj.go | 0, 9 | the same | loop conditions where the pair sits behind `&&` or `\|\|`: a false left operand, a counted one, a call, a copy on the left with the call on the right | matched |
| package-init/p5pv-ta/ | 0, 4; `go test` ok | P5 `claude/p5-package-var-init` 08b0830d8a and master, post 20261201T064737Z | a package main with an init function and a table variable, an imported package with an init function, and a test file with its own init function | wrong at the tip under `-tests`: no init function of the program runs in the test host (item 1); right at master by reading |
| package-init/p5pv-tb/ | 0, 1 | the same | an imported package whose variable is built from a string constant declared in a later file; a main package with a variable set by a call | wrong at the tip: the variable is never assigned (item 2); right at master by reading |
| package-init/p5pv-tc/ | `go test` ok | the same | a library whose only relocated initializers and init function are in its test files | matched: every emitted file is byte for byte master's |

### Sixth batch, added 2026-12-01 (programs written from 07:50Z to 08:25Z)

No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| loopvar/p4lv3-pz.go | 0, 13 | P4 `claude/p4-loopvar-version` 7ff08ba8475, post 20261201T080002Z | the fold's shapes: a literal in the condition, two levels of literals, a literal's parameter and named result, continue with a copy-back, a pointer-receiver call after the capture, nested loops, a literal's local, a method and a generic, a range over func | see the post: the fold reads right |
| loopvar/p4lv3-qa.go | 0, 5 | the same, and master | a func literal in the loop condition or post statement that reads or writes the clause variable, struct and int | wrong, same at master: the struct variable is read before its declaration (compile error by reading, FOUND 2); the int rows read right |
| loopvar/p4lv3-qb.go | 0, 7 | the same, and master | an inner clause reading an outer boxed variable, a labeled continue, method calls in the clauses, a literal's own loop, break with a boxed clause variable | see the post, FOUND 1 for the method-call rows |
| loopvar/p4lv3-qc.go | 0, 6 | the same, and master | a struct clause variable written only through a pointer method after a closure captures it, with and without a post statement | wrong, same at master: the write is never copied back, so `for t := (T{0}); t.n < 3; { ...; t.Inc() }` does not end (FOUND 1) |
| loopvar/p4lv3-qd.go | 0, 6 | the same, and master | the same write through a field op-assign, an address passed on and a reassignment from a call | see the post, FOUND 1 |
| loopvar/p4lv3-qe.go | 0, 2 | the same, and master | the smallest form of FOUND 1 | wrong, same at master |
| generics/p6c3-a.go | 0, 1 | P6 `claude/p6-ptr-method-constraint-refusal` 1449b1c3ba, post 20261201T080312Z | the seat's shape: a pointer core with a method, `P(&t).Parse(s)` | refused by name, as designed |
| generics/p6c3-b.go | 0, 1 | the same | the same generic functions declared and never instantiated | converts with the old warning (NIT) |
| generics/p6c3-c.go | 0, 1 | the same | the pointer core reached through an embedded constraint | wrong: not refused, the emitted call does not compile by reading (SHOULD-FIX) |
| generics/p6c3-d.go | 0, 1 | the same | the constraint written inline | refused by name |
| generics/p6c3-e.go | 0, 2 | the same | P as a result and as a map value | refused by name |
| generics/p6c3-h.go | 0, 2 | the same | the pair passed on to another generic function; a generic type over the pair | refused by name |
| generics/p6c4-a.go | 0, 6 | P6 `claude/p6-typeparam-local-rename` 078e3faa16, post 20261201T080527Z | a local named like a type parameter: range variables, a comma-ok, a literal's parameter and result, a block with a closure and an address, a local type, a func value, a renamed receiver parameter, a const, a select, a multi-define, a var declaration | matched (17 forms) |
| generics/p6c4-b.go | 0, 1 | the same, and master | `switch T := x.(type)` inside `kind[T any]` | wrong, same at master: the binding is not renamed (compile error by reading, SHOULD-FIX) |
| variadic-spread/p6sp-a.go | 0, 19 | P6 `claude/p6-spread-func-results` e3e4f8dbad, post 20261201T080736Z | a call's results spread into parameters of another func type: named and plain func types, a generic callee, a variadic tail, methods and interface methods, wrappers that return the spread, a called func literal | see the post: 15 call forms read right; the called func literal is SHOULD-FIX 2 |
| variadic-spread/p6sp-b.go | 0, 1 | the same, master and C2 b50aaadec5 | `defer useNamed(two())` and `go useNamed(two())` | wrong at all three: the thunk passes the result with no conversion (compile error by reading, FOUND 1) |
| interfaces/p6pa-a.go | 0, 15 | P6 `claude/p6-ptr-param-conversion` 2281849229, post 20261201T081027Z | `interface{}(x)` and `any(x)` over pointer operands: receivers, fields, map elements, call results, addresses, literals, named pointer types, pointers to pointers | see the post: about 40 operands; master boxed a copy for each pointer operand |
| interfaces/p6pa-b.go | 0, 2 | the same | a pointer receiver converted to an interface and asserted or compared | wrong: `any(p).(fmt.Stringer)` in a pointer-receiver method does not compile by reading (SHOULD-FIX 1) |
| generics/p6tp-a.go | 0, 8 | P6 `claude/p6-type-param-idioms` f5b5fc49f7, post 20261201T082046Z | a type switch whose case label is a type parameter: two labels, a list, `case []T`, a constrained T, a switch on `any(v)`, a generic type's method, a typed nil | matched |
| generics/p6tp-b.go | 0, 3 | the same | the zero of an array type argument at sinks: a named result, `make([]T, n)`, `[2]T`, a struct field, a closed-channel receive, a failed assertion | see the post: these sinks have no companion at this tip (left for the array-type-arg-zero seat) |
| generics/p6tp-c.go | 0, 11 | the same, and master | `U(x)` into and out of a numeric type parameter, integer and float sets, constants, named numeric targets | matched for basic targets; the named targets are the next row |
| generics/p6tp-d.go | 0, 1 | the same, and master | a type parameter converted to a named numeric type: `Duration(n)`, `Celsius(x)` | wrong, same at master: the inner cast does not compile by reading (SHOULD-FIX 2) |
| generics/p6tp-e.go | 0, 5 | the same, master and 1449b1c3ba | method expressions on a type parameter (stored, called, parenthesized, a variadic two-result method, a generic type's method) and comparable-plus-method constraints | the function rows read right; the generic type's method is p6tp-h; `Keyed2` is p6tp-f |
| generics/p6tp-f.go | 0, 5 | the same, and master | comparable beside a method: a constraint that embeds such a constraint and adds a method, a three-part constraint, a generic set type, pointer type arguments | wrong, same at master: `where K : Keyed2<K>, new()` beside a non-generic interface (FOUND 3); a pointer type argument has neither a proxy nor a refusal (FOUND 4) |
| generics/p6tp-g.go | 0, 3 | the same, and master | p6tp-f without the calls under the wider constraints | matched for the value type arguments |
| generics/p6tp-h.go | 0, 2 | the same, and master | `f := T.String` inside a method of a generic type that is also used with a pointer type argument | wrong, at master too: the lambda calls the method on an unconstrained T (compile error by reading, SHOULD-FIX 1) |
| generics/hgi3-pk.go | 0, 4 | H `claude/h-generic-impl` ce44c352e1, post 20261201T075223Z | the five generic shapes the Known-issue entry names: a generic type declared in a function, a local alias of a generic anonymous struct, a named-type field walk, a reused lift with reordered parameters, the lifted struct against the same struct spelled closed | none builds by reading; each is pinned by H's emission test |
| method-value/p1mv8-pk.go | 0, 18 | P1 `claude/p1-method-value-binding` 06a06c2e06, post 20261201T082540Z | round 8: type switch guards (an init that declares the receiver, in a loop with nil and default arms, in a func literal), comma-ok forms (`var`, if-init, an indexed store, a receive), select receives (comma-ok, assignment, two cases, a send beside a receive, default in a loop), a package-level comma-ok | reads as Go's output; the `var` row has no receiver copy (next row) |
| method-value/p1mv8-pl.go | 0, 6 | the same, and master | a method value that outlives a `var` comma-ok declaration, local and package level, beside the `:=` form and a `var` pair | wrong, same at master: `var f1, ok1 = any(g.Get).(func() int)` binds late (Go 0, C# 1 by reading) |
| method-value/p1mv8-pm.go | 0, 11 | the same, master and C2 b50aaadec5 | a `var` comma-ok declaration whose operand holds a spread, beside the `:=` form and a single-value `var` | wrong at all three: `var w, has = m[idx()+add(two())]` does not spill the spread (compile error by reading) |

### Seventh batch, added 2026-12-01 (programs written from 08:30Z to 09:10Z)

One new folder, `package-alias/`. Two entries are several packages each: copy the folder as it is, add the
`go.mod` of the Command section at its root and run it in place. `package-alias/i9dc-e/` has one `main.go`
(`go run .`); `package-init/p5pv2-tv/` has four programs (`go run ./m1` to `./m4`).

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| constants/i9dc-a.go | 0, 9 | i9 `claude/i9-deferred-consts` 2f58bed471, post 20261201T085841Z, and master | an untyped float constant that is a float32 tie (1 + 2^-24 + 2^-60) in about twenty float32 slots, in expressions (`tie + 0`, `-tie`, `tie * 3`), as a local constant, an integer and a past-64-bit constant in float32 slots, and as a type parameter | bare references read right (wrong at master); `-tie` and `var f float32 = wide` read wrong (item 4); `tie + 0` reads wrong here and right at the union with i9 540dd19264; the `~int64 \| ~float32` line is item 1 |
| constants/i9dc-b.go | 0, 2 | the same, and master | float32 constant expressions built from literals only (`0.1 * 0.1` and the like) | matched: folded, byte for byte master's |
| constants/i9dc-c.go | 0, 2 | the same, master and i9 540dd19264 | a named untyped float constant beside a literal in a float32 initializer and argument (`tenth * 0.3`, `tenth + 0.6`, `tenth / 0.6`) | wrong by reading at this base and at master (`tenth * 0.3F`); folded and right at 540dd19264 |
| constants/i9dc-d.go | 0, 7 | the same, and master | an integer constant beyond 2^53 as a type parameter over `~int64 \| ~float32` and `~uint64 \| ~float32` (literal, named, in `+` and `==`); a shift inside a float32 constant expression | wrong, new with the seat: the int64 and uint64 instances lose the low bit (item 1; master reads right). The shift rows are wrong at master too (item 5) |
| package-alias/i9dc-e/ | 0, 10 | the same | two packages both named `util`, imported by different files of one package: `lib` (forwarders over variadic, map, func, anonymous struct, interface, array and channel parameters, interface conversions, embedding, aliases) and `lib2` (an alias of the other package's type declared in a sibling file, explicit import aliases, struct conversions, one file importing both) | `lib` records read right, except that both `util.Kind` types get one value adapter name (item 6); `lib2`'s `Mix1` and `Mix2` forwarders name the wrong package (item 2) |
| package-init/p5pv2-tv/ | 0, 1 each | P5 `claude/p5-package-var-init` cf316708ae, post 20261201T083827Z | four programs over libraries with a constant read from a later file, package variables with and without initializers, and a main package variable initialized from them | matched: every package with an initializer joins the chain |
| variadic-spread/p4vs2-pd.go | 0, 5 | P4 `claude/p4-variadic-spread-shares` 1bc14cc31c3, post 20261201T090144Z | `cap` of a variadic pack in twelve callee forms (plain, parenthesized, with len, in a call, generic, a method, a closure, a loop bound, an if, range over cap, `...string`, `...any`) beside a len-only callee | matched: every cap reader binds the heap prologue, the len-only callee keeps the view |
| switch-literals/rsl2-pd.go | 0, 5 | R `claude/r-switch-literals` 72698b23d2, post 20261201T090830Z, and 85753342e6 | case labels beyond 32 bits in a plain `int` and `uint` switch, a named type, fallthrough, an init statement, under an `any` tag, and an `int64` tag | matched at the tip; before the fold the plain `int` and `uint` labels were constant patterns (a compile error by reading). No row of the seat holds the plain form (item 1) |
| switch-literals/rsl2-pe.go | 0, 2 | the same, and master | labels whose value is inside 32 bits but whose operand literal is not (`-0x80000000`, `0x100000000 - 0x100000000 + 9`) | matched, same form at master |

### Eighth batch, added 2026-12-01 (programs written from 10:20Z to 11:30Z)

One new folder, `type-switch/`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| loopvar/p4cm-pa.go | 0, 12 | P4 `claude/p4-clause-method-write` aaeb7bf95fb, post 20261201T105926Z | a pointer-receiver call on a three-clause loop variable captured by a closure: a parenthesized receiver, a two-field chain, one field, an array element, a method promoted through a value embed, a bound method value, an array clause variable, an element write through a field | one field, the promoted method, the method value and the element write through a field get the copy-back; the parenthesized receiver and the two-field chain get none (SHOULD-FIX 1); for the two array forms see FOUND B in the post |
| loopvar/p4cm-pb.go | 0, 9 | the same, and P2 cd9e241e5a | the same receivers with no closure (controls), the two-field chain under a deferred reader, a per-iteration array clause variable and a struct clause variable holding an array | the controls read right; the array clause variable is copied in and back without a clone (FOUND B, Go `1 2 3`, C# `3 3 3` by reading), the same at P2's tip |
| loopvar/p4cm-pc.go | 0, 6 | the same, and master | no loop: a closure over a local struct value calls a pointer method through two value fields (a deferred closure, a goroutine, a plain closure), beside one-field and plain-write controls | wrong, same at master: through two fields the closure works on a snapshot (FOUND A, Go 1, C# 0 by reading); one field and the plain write read right |
| loopvar/p4cm-pd.go | 0, 3 | the same, and master | a pointer method promoted through a field's own embed and called in a closure, the same receiver written out, an array element receiver in a closure | wrong, same at master: the promoted call locks a copy (FOUND A); the written-out receiver is the two-field case |
| type-switch/rna-pa.go | 0, 10 | R `claude/r-typeswitch-nil-arm` 10d25b7aac, post 20261201T114131Z, and master | a `case nil` arm that reads the binding: its address taken, a closure and a deferred closure, an int arm that takes the address, two switches in one function, a field guard with a nested switch, parenthesized nil after default, a non-empty interface guard, a generic `any(t)` guard, a receive as the guard | matched for nine of ten; `p := &v; *p = 7` in the nil arm boxes a copy (item 1) |
| type-switch/rna-pb.go | 0, 3 | the same, and master | the address of the binding in a default arm and in a multi-type arm, and `set(&v)` in the nil arm | wrong, same at master, for the two `p := &v` rows (item 1); `set(&v)` reads right |
| generics/ruc-pa.go | 0, 6 | R `claude/r-union-constraint` 0ea9e6f292, post 20261201T114131Z, and C1 1469b4e56c | a `[T ~bool]` parameter under `&&`, `\|\|`, an `if`, a constant result, conversions both ways, `== true`, a zero, a switch and a count; mixed sets (`bool \| int64 \| string`) as a map key, in a dedup, in a generic set and in a struct compared with `==` | the mixed sets read right; the `~bool` operators, condition, constant and conversions are emitted as written at both bases (a compile error by reading, item 2: the Known issue names `!` only) |
| generics/rac-pa.go | 0, 12 | R `claude/r-approx-chan` 3f2ae82f69, post 20261201T114131Z | a channel type parameter (`[C ~chan E]`): select with a receive and a send, a nil comparison and a nil zero, receive as a statement, an argument and an expression, range with no variable, conversions to and from `chan E`, a goroutine sending, directional cores, a struct field of type C with methods, an interface element with nil sent | receive, range, send, the directional cores, the field and the zero read right; select, the nil comparison and the conversions are item 4 |
| generics/rac-pb.go | 0, 4 | the same | `defer close(c)` and `go close(c)` on a channel type parameter beside the plain channel form; nil tests on slice, map and channel type parameters; a send and receive pair; a receive-only core collected by range | wrong: `defer close(c)` and `go close(c)` emit an empty argument (a compile error by reading, item 3); `c != nil` emits `c != default` where slice and map emit `.IsNil` (item 4b) |

### Ninth batch, added 2026-12-01 (programs written from 11:30Z to 12:35Z)

Two of these are folders (a main package and a `lib` package each); see the Command section.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/c1cc-pa.go | 0, 8 | C1 `claude/c1-approx-string-method-constraint` e495c9ecad, post 20261201T114913Z | a constraint with `~string` and a method: the inline spelling, a constraint that embeds it and adds a method, a generic type over it, the `~string` surface (range, a constant comparison, a conversion, a switch, a map key), T handed to an interface, explicit instantiation and a function value with two implementers, a variadic, an alias of the constraint | the named forms read right; wrong for the inline spelling (a bare record, item 1), the alias of the constraint (item 4, same at master) and `var s fmt.Stringer = t` (item 5, same at master) |
| generics/c1cc-pb.go | 0, 7 | the same | other term kinds beside a method: `~int \| ~float64`, a slice term, `~string \| ~[]byte`, a map term, a float term with arithmetic, an int term with more operators, two methods and a term | the numeric terms and the two-method form read right; the slice, map and string-or-bytes terms get the record and no surface (item 2) |
| generics/c1cc-pc.go | 0, 2 | the same, and master | controls: the methodless twins of the slice, string-or-bytes and map terms, an int set with conversions out, an alias of a term-only constraint, a method-only constraint whose T is assigned to another interface | the twins carry their surface (the contrast for item 2); the alias is item 4 again; nothing else was flagged |
| generics/c1cc-pd/ | 0, 1 | the same | two packages: the library declares the constraint, a type that implements it and a generic function; main calls it with its own type, with the library's type, and through a local constraint that embeds the library's | main's own type and the embedding constraint read right; main records the library's own pair again (item 3) |
| generics/c1cc-pe/ | 0, 1 | the same | the control for item 3: the same two packages with a method-only constraint | matched: main records nothing for the library's type |
| generics/c1pt-pa.go | 0, 7 | C1 `claude/c1-pointer-method-constraint` 82c25d9ef9 (the red row only), post 20261201T115026Z | the pointer-method constraint idiom (`[T any, PT interface{ *T; Set(string) }]`) in ten shapes the row did not hold: `PT(new(T))` and PT as a result, a nil zero, deref and `(*T)(p)`, a method value, an interface, `any` and an assertion back, containers and passing on, a stored field, defer and go, a foreign interface beside the pointer term, a non-struct T, a generic instance and both type arguments written | not read against a cure (none was pushed); the list of shapes is the post |
| generics/g27-pa.go | 0, 5 | P6 `claude/p6-array-type-arg-zero` 6204fba164, post 20261201T123531Z | `p := new(T)` followed by `*p = x` in a method of a generic type: the paired form with x changed afterwards, x that reads p, a statement between, the `var` form, a plain assignment, the pair inside an if, a case and a closure, a call as x, the pointer's address taken later | the pairing fires and holds back as the seat says; with an array type argument the paired box shares elements with x (item 3, a note for the union with P2's generic-body copies) |
| generics/g27-pb.go | 0, 6 | the same, and master | zeros Go never shows, with a `[2]int` type argument: a method's named result assigned on every path, a local assigned before its read, the zero returned beside false, an exported and an unexported generic function's zero, an exported generic function's named result | the two function zeros get the length companion at the tip; the method's named result on a hit, the local, the miss whose value the caller drops and the function's named result panic by name at the tip, where master printed Go's output for each (items 1 and 2) |
| generics/g27-pc.go | 0, 5 | the same, and master | an unexported generic function's named result (returned unassigned, and assigned on every path), a stack whose Pop declares the zero first, a Pop with a named result | wrong at the tip: all four panic by name; at master the unassigned result is a length-0 array and the other three print Go's output (items 1 and 2) |
| loopvar/p4dr-pa.go | 0, 11 | P4 `claude/p4-closure-deep-receiver` 3b4c7b1ca30 (the red row only; base 7ff08ba8475), post 20261201T121942Z | a closure that calls a pointer method through two value fields of a captured struct: a method value taken in the closure, a nested closure, a parameter and a named result, a generic struct, a range variable; controls: a method promoted from the variable itself, a chain through a pointer or a slice element, an explicit address, a goroutine in a loop | wrong at the base for the first five (a snapshot, or an undeclared name for the method value); the controls read right |

### Tenth batch, added 2026-12-01 (programs written from 13:00Z to 14:45Z)

`package-init/p5m17-pa/` is a folder (a main package and a `lib` package); see the Command section.
`defer-receiver/` is a new area: deferred and spawned method calls.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| type-switch/hts-pa.go | 0, 13 | H `claude/h-typeswitch-captured-addr` 6ef1dbffea, post 20261201T132939Z | a type-switch binding whose address is taken: beside an outer variable of the same name, in two switches of one function, with a call as the guard and a nil arm, in a closure and a deferred call of a re-bind arm, in a nested switch, in a loop, a single-type arm with a pointer-method call, a generic guard; a re-bind arm with no address is the control | all nine shapes read right at the tip |
| package-init/p5m17-pa/ | 0, 1 | P5 `claude/p5-m17-goroutine-init` 2fe85dd8dc, post 20261201T140035Z | package variables whose initializer waits for a goroutine: `sync.WaitGroup.Go`, another package of the module that starts the goroutine, a go statement in a method the initializer calls, a function literal called at once, a variable that reads the first, a two-value form, `time.AfterFunc`, a generic function, a goroutine nobody waits for | the forms with a go statement in the package are relocated; the three where another package starts the goroutine stay field initializers unless a relocated one precedes them (item 1) |
| package-init/p5m17-pb.go | 0, 1 | the same | `time.AfterFunc` first, a goroutine reached through a function value, `sync.OnceValue` | `timed` stays a field initializer (item 1); the function value form is the disclosed one (item 2: no pin) |
| loopvar/p4dr2-pb.go | 0, 7 | P4 `claude/p4-closure-deep-receiver` f4bb13661ad (base 7ff08ba8475), post 20261201T142636Z | a pointer method deep in a captured struct value: parenthesized chains, array elements with a call as the index, method values outside a closure, a three-clause loop variable, value and pointer receivers, a whole reassignment, deferred closures | every snapshot of the base is gone at the tip; one line names an undeclared box at both (the next three files) |
| method-value/p4dr2-pc.go | 0, 4 | the same, and master 4e3850f0b8 | a pointer method promoted through an embed, called on an element of an array of arrays and of an array: outside a closure, inside one, with a call and a constant as the index; the explicit hop as the control | the promoted calls name a box that is not declared (FOUND 1), at master, the base and the tip; the explicit hop reads right |
| method-value/p4dr2-pd.go | 0, 5 | the same, and master | the sizes of that shape: a local array, a range loop over it, an array field of a local struct, a slice field and a local slice, a pointer, a value parameter, package variables, pointer and value receivers | wrong for the local array, the array field, the value parameter and the value receiver; right for the slices, the pointer, the package variables and the pointer receiver |
| method-value/p4dr2-pe.go | 0, 1 | master | the same shape with an embedded `sync.Mutex` (`shards[i].Lock()`), as a local array, an array field and a value receiver | reads right: the variable is declared with its box |
| constants/i9dc2-f.go | 0, 5 | i9 `claude/i9-deferred-consts` 1fa7fcb9df, post 20261201T143105Z | integer constants as a type parameter whose type set mixes an integer kind with float32: an unsigned named constant, a negative named constant and literal, a three-term set with float64, a subtraction, a typed local, a conversion, a constant inside int32 | reads right at the tip |
| constants/i9dc2-g.go | 0, 2 | the same, and master | a named constant above the int64 range in a `~uint64 \| ~float64` set: returned, as an operand, in a three-term set; the literal form as the control | the named form converts through the signed overload for a float64 type argument, at master and the tip (item 2); uint64 and the literal read right |
| defer-receiver/p1dp-pa.go | 0, 12 | P1 `claude/p1-defer-param-receiver` e36f85669b (base 06a06c2e06), post 20261201T144222Z | deferred and spawned pointer-method calls on value variables: a value-receiver near miss, a field, a promoted method, an element with a call as the index, a loop and a range variable, a closure, a parenthesized callee, a pointer variable, a named result with a recovered panic, a generic struct | reads right at the tip; the base bound copies |
| defer-receiver/p1dp-pb.go | 0, 7 | the same | package variables, an array parameter and local, a slice element, a type-switch and an if-init variable of struct type, a parameter in a nested closure, two variables of one define, an explicit return of a boxed named result, go in a loop | reads right at the tip |
| defer-receiver/p1dp-pc.go | 0, 6 | the same | a value method of a func type bound as a method value: a parameter a closure also writes, a field, a loop over a changing parameter, go and defer forms, a closure that takes the method value, a local as the control | reads right at the tip |
| defer-receiver/p1dp-pi.go | 0, 3 | the same, and H 6ef1dbffea | a type-switch clause variable of a basic kind and of a slice kind with a deferred and a spawned pointer method | the basic kind reads right at P1's tip; the slice kind binds a copy at P1's tip and at H's tip, and reads right at the union of the two (item 1) |
| defer-receiver/p1dp-pj.go | 0, 5 | P1 e36f85669b | slice, map and func kinds with a deferred pointer method as a parameter, a named result, a local and a receiver; go on a parameter | reads right at the tip |
| method-value/p1dp-pg.go | 0, 3 | master 4e3850f0b8, post 20261201T144222Z | `%T` of a method value in a package that declares a func type of the same signature with a method | the local is declared with the named func type in all three functions (item 2) |
| method-value/p1dp-ph.go | 0, 2 | the same | the consumers of such a local: a plain func variable, a slice literal, a conversion to the named type, a call argument, a type switch, `%T` | the call argument reads right; the variable, the slice element and the conversion are compile errors by reading, the type switch and `%T` see the named type |

### Eleventh batch, added 2026-12-01 (programs written from 14:20Z to 14:55Z)

Four programs on the pointer-method constraint idiom, `[T any, PT interface{ *T; M() }]`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/c1pt2-pb.go | 0, 7 | C1 `claude/c1-pointer-method-constraint` 05b4ba4466 (base 1469b4e56c), post 20261201T145248Z | the idiom through a named constraint with two methods: forwarding to a function of the same constraint with explicit and inferred type arguments, the zero `PT`, `PT(v)` on a `*T` parameter, `q == r`, recursion with a closure, a goroutine closure and `go PT(&v).Set(s)`, slices and maps of `PT`, `x.(PT)` and `x.(*T)`, a generic type whose method returns `PT`, a function value; instances over a struct, a named int and a promoted method | explicit forwarding, the zero, `p == nil`, the containers, the generic type and the function value read right; `PT(v)` on the parameter is item 1, the go statement item 2, the inferred call, `q == r`, `x.(PT)` and the closure argument item 3 (compile errors by reading) |
| generics/c1pt2-pc.go | 0, 4 | the same | the sizes of items 1 and 3: `PT(v)` on a `*T` parameter used at once, on a `*T` local and on a field; a `PT` parameter captured by closures that call its methods and return it; inferred calls with a `PT` parameter, with `PT(&v)` and with a `PT` local | the parameter form is item 1; the local, the field and both closures read right; of the inferred calls only the one with a `PT` local reads wrong (item 3a) |
| generics/c1pt2-pd.go | 0, 1 | the same, and master 4e3850f0b8 | the methodless form `[T any, P interface{ *T }]`: `P(v)` on a `*T` parameter, an inferred call with a `P` local, a conversion to `any`, `x.(P)`, `==` on two `P` values | wrong at both, the same emission apart from `P(v)` (master casts the deref alias): item 3 is at master |
| generics/c1pt2-pe.go | 0, 1 | the same, and master | the methodless form recursing through a closure with explicit and with inferred type arguments | wrong at both, the same emission (item 3e) |

### Twelfth batch, added 2026-12-01 (programs written from 15:00Z to 15:10Z)

Two programs on the zero value of a type parameter whose type argument is an unnamed array.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/p6g273-pa.go | 0, 11 | P6 `claude/p6-array-type-arg-zero` 7f3490a478 (base 6204fba164), post 20261201T150533Z | named results of a generic function: a blank one, two of one field, in a func literal and a nested literal, of a struct, an array and a slice that hold T, written by a deferred closure, shown by a recover path; a named result in a method of a generic type | the named results read right (the companion's zero); the method keeps the refusal; the blank result is item 1 |
| generics/p6g273-pb.go | 0, 9 | the same, and master 4e3850f0b8 | zeros of T that are elements: `make([]T, n)` in a generic function and in a method, `append(s, make([]T, n)...)`, `var a [2]T`, `clear` on a slice of T; a blank named result in a generic function and method; non-generic blank results of an array type and of a struct that holds an array | wrong by reading at both: the made elements and the array of T are length-0 arrays (item 2), the blank results return `default` (items 1 and 3); `clear` goes to golib's zero builder with the slice's element lengths and is not judged |

### Thirteenth batch, added 2026-12-01 (programs written from 15:30Z to 16:40Z)

Eleven programs: package initializers that hand a function to another package, a `:=` local from a method value
or a function beside a func type of the same signature, a type-switch binding whose address feeds a call, a
promoted pointer method on an array element, the address of an array element inside a slice element, and the
pointer-method idiom's go and defer forms. `address-of/` is a new folder.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| package-init/p5m172-pa/ | 0, 1 | P5 `claude/p5-m17-goroutine-init` d823360ee3 (base 2fe85dd8dc), post 20261201T153953Z | package variables whose initializer hands a function to another package of the module that starts a goroutine: an interface value, a struct field, a slice of functions, a returned starter, a function variable, a promoted method, a generic helper inferred and explicit, a method of a foreign value, a parenthesized call | the promoted method, generic, foreign method and parenthesized forms move to the init function; the interface value, the struct field, the slice, the returned starter and the function variable stay field initializers (the NIT: the first four were not listed among the disclosed forms; folded at 88d5e1c000) |
| method-value/c2mv-pa.go | 0, 6 | C2 `claude/c2-methodvalue-local-type` a8c6c68079 (base e36f85669b), post 20261201T154941Z | a `:=` local from a method value beside `type NF func() int` with a method: returned, stored in a field, a slice, a map, a channel and an array, passed to a variadic of NF, converted; two locals of one define, a closure, go and defer; then `mw := loud` beside `type Middleware func(Handler) Handler` | the NF forms read right; `Middleware mw = loud;` keeps the named delegate (the SHOULD-FIX); cured at 3c2da96457, where the line is `var mw = loud;` |
| method-value/c2mv2-pb.go | 0, 3 | C2 3c2da96457, post 20261201T163608Z, and master 4e3850f0b8 | the self-referential control: `st := lexStart` beside `type stateFn func(*lexer) stateFn`, shown with `%T` and a type switch, beside a variable declared as stateFn | the local is declared `stateFn st`, so by reading `%T` and the switch see the named type where Go sees the unnamed one (the NIT: a Known issues entry) |
| type-switch/hts2-pa.go | 0, 3 | H `claude/h-typeswitch-captured-addr` 11d091a60b, not posted (read with no finding) | a type-switch binding of a slice, func and map kind whose address feeds a ref-lowered call only, and beside a pointer-method call, a method value, a deferred call, a closure that writes it and a stored address | reads right at the tip: the ref-only binding stays a stack local, the others keep the box |
| method-value/p4dr3-pf.go | 0, 11 | P4 `claude/p4-closure-deep-receiver` ac71d0c3267 (base f4bb13661ad), post 20261201T163403Z | a promoted pointer method on an array element: deferred with an index that changes afterwards, as a method value, in a go literal, a method that stores its receiver, a package variable, a pointer to an array, pointer and slice fields, value and pointer receivers and parameters, a range over an array of arrays, a slice of structs that hold arrays, a copied element | reads right at the tip except the slice of structs (`s[1].mids[1].inc()`), which names a box that is not declared, at master too (FOUND 1c) |
| method-value/p4dr3-pg.go | 0, 5 | the same, and master | a method that stores its receiver called on a value receiver's array field and on an array parameter; the promoted call through a slice element, a map of pointers, a pointer and an unnamed struct local | the first two box the root and read right; the slice form is FOUND 1c; the unnamed struct local reads right at the tip |
| method-value/p4dr3-pi.go | 0, 5 | P4 ac71d0c3267 | the promoted call on copies: a range value of an array of arrays, `row := grid[1]`, a range value and a copy of a struct that holds an array, a map value, a call's result boxed into an interface, `p.b = p.a` | reads right at the tip: every copy is cloned before the call |
| address-of/p4dr3-ph.go | 0, 4 | master 4e3850f0b8 and P4 ac71d0c3267, post 20261201T163403Z | `&s[i]`, `&s[i].arr`, `&s[i].arr[j]`, `&s[i].arr[j].n`, a nested value field, a slice field of a struct local, of an array element, and a slice of arrays | the element and the whole array read right; every form that indexes an array inside a slice element names a box that is not declared (FOUND 1a), the same text at both |
| address-of/p4dr3-pj.go | 0, 1 | the same | `&rows[i].cells[j]` by root: a pointer receiver, a value receiver, a slice parameter, a pointer parameter, a package slice, a local slice, a range index | the pointer receiver and the package slice read right; the others are FOUND 1a and 1b |
| address-of/p4dr3-pk.go | 0, 1 | master 4e3850f0b8, post 20261201T163403Z | the pointer-rooted forms: the whole array, the element, a nested value field, a pointer local, a pointer to the slice | the whole array reads right; the element calls `at` on the array value (FOUND 1b) |
| generics/c1pt3-pf.go | 0, 5 | C1 `claude/c1-pointer-method-constraint` eb96e15c6a (base 05b4ba4466), post 20261201T163922Z | the idiom's go and defer forms with the receiver reassigned afterwards, for `PT(v)` and for a PT local; a PT parameter that is also dereferenced, compared, boxed and passed on; a PT local whose address is taken | reads right at the tip |

### Fourteenth batch, added 2026-12-01 (programs written from 17:00Z to 18:55Z)

Nine programs: named untyped integer constants past int64, comma-ok guards over a generic table and blank
named results, a generic body's array copies beside code that writes the source, an explicitly typed local of a
self-referential func type, and a pointer method on an array element of a clause variable. No new folder.
Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| constants/i9dc3-ph.go | 0, 6 | i9 `claude/i9-deferred-consts` 2c51d31684 (base 1fa7fcb9df), post 20261201T171939Z | a named untyped integer constant past int64 in generic bodies: a typed local, `x == ubig`, `ubig + 1`, an iota constant, a call argument, a slice literal, a struct field; the int64 maximum, a typed `uint64` constant and a constant below the int64 minimum beside them | reads right at the tip: each folds to the unsigned literal, the int64 maximum keeps its name, the constant below the minimum folds to a double |
| constants/i9dc3-pi.go | 0, 3 | the same, and master 4e3850f0b8 | `const m = 0xc6a4a7935bd1e995` shifted, divided and reduced into int, uint64, uint32 and float64 variables, an op-assign, a slice literal, a const declaration, type-parameter operands and constant comparisons | the variables, the op-assign, the slice, the const declaration and `m/3 > 1<<62` fold and read right; `x * (m >> 62)` keeps `ConvertToType<T>(m >> 62)` and `m>>60 == 12` is emitted as written, which the runtime's untyped integer computes on the signed value (FOUND 1, the same text at master) |
| constants/i9dc3-pj.go | 0, 4 | the same | the FOUND's forms alone: `m-1 > 0`, `m%2 == 1`, `m>>60 == 12`, an if condition, a constant-true switch case, `m%1000` and `m/(1<<62)` as type-parameter operands | the comparisons are emitted as written and the two operands kept (FOUND 1); `n < m>>60` folds; the switch case was not confirmed |
| generics/p6g274-pa.go | 0, 23 | P6 `claude/p6-array-type-arg-zero` 3911dc91fb (base 7f3490a478), post 20261201T181418Z | twelve comma-ok guards over a generic map table (`!ok \|\| x`, `ok && x`, `!ok && x`, `ok \|\| x`, mixed forms, with the value read or captured on a miss or not), then blank named results: an array, a nested array, a struct, a generic `_ T`, pointer, string, error, map, slice, func and interface kinds, a named array, two blanks of one type | reads right at the tip: the plain read stays where a miss cannot reach a read of the value and the miss factory is kept elsewhere; each blank result returns its type's zero value |
| generics/p6g274-pb.go | 0, 5 | the same | a blank named result of a named array type and of a struct that holds one, beside a named result and `var x NA` | reads right at the tip: the named array stays `default`, the form `var x NA` takes; the struct returns `new()` |
| array-copy/p2g1-pa.go | 0, 15 | P2 `claude/p2-generic-body-copies` 45cdd8944b (base 2d4d8ec7f3), post 20261201T183238Z | a generic body's array copies beside code that writes the source: a later argument of the call that holds the last read, a deferred last read, a bound local, a store whose later operand writes, six stores into an interface, twelve binding forms followed by a return, a concrete pointer or slice or an asserted pointer that writes between a bind and its read, a concrete pointer write in a parameter's window | the defer, the interface stores, var specs, deref, range values, tuple binds, reassignment, the if-statement bind and the parameter's window read right; the later argument and the later operand run before the copy (MUST-FIX 1), the bound local too (SHOULD-FIX 2), the concrete writes are unseen (SHOULD-FIX 3), the comma-ok, assertion and type-switch binds take no copy (SHOULD-FIX 4) |
| array-copy/p2g1-pb.go | 0, 6 | the same, and an S1-level converter | a goto back to a read after a call, iterator loop variables, the concrete forms of the three binds, a method argument and a func value argument after the last read, a later `&&` operand | the goto, the method and the func value forms are MUST-FIX 1; the iterators and the `&&` form read right; the concrete binds clone at the return |
| method-value/c2ki-pb.go | 0, 3 | master 4e3850f0b8 and C2 3c2da96457, post 20261201T185454Z | `var st func(*lexer) stateFn = lexStart` beside `type stateFn func(*lexer) stateFn`, shown with `%T` and a type switch, then driven by `for st != nil { st = st(l) }` | converts with exit 0 at both; the local is a `Func` of the unnamed signature and the loop converts each result back to it (the NIT: the explicit type may be a workaround for the Known issues entry) |
| loopvar/p4cl2-pa.go | 0, 4 | P4 `claude/p4-clause-method-write` 9972698e82c, not posted (read with no finding), and the union with P2 2d4d8ec7f3 | a pointer method on an array element of a three-clause loop variable captured by a closure: an array field, the variable itself an array, the write in the post statement through a variable index; a loop with no closure | the per-iteration copy and the copy back are written at the tip; alone they are plain struct copies that share the array, and with P2's seat in the union they are clones and read right; the loop with no closure keeps one variable |

### Fifteenth batch, added 2026-12-01 (programs written from 19:00Z to 20:30Z)

Eleven files, ten programs: keyed literals that omit an embedded struct, a deferred or spawned func value read
at the statement, method values of receivers that hold an array, and deferred and spawned calls on such
receivers. One new folder, `struct-literal/`; its program is two packages.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| struct-literal/p5ke-pa/ | 0, 12 | P5 `claude/p5-keyed-embed-array` 04a706386e, posts 20261201T190428Z and 20261201T192425Z | two packages: keyed literals that omit an embedded struct holding an array, with a foreign outer type, an outer of mixed visibility, an unnamed struct, an alias embed, a holder field, two embeds, the empty, `new` and zero forms, a named result, array and map-miss zero values, a passed zero, an embed with no array, a nested embed | reads right by the generator's template at the tip: an omitted embed is stored as its own zero value; the foreign outer, the mixed outer and the unnamed struct were named as missing row arms and added at 07e8f065ba |
| defer-spread/p4lc-pa.go | 0, 20 | P4 `claude/p4-local-callee-slot` 818a4204792, post 20261201T195210Z | a deferred or spawned call of a func value: a generic body's parameter, a self-referential local, a named result, a sole multi-value argument spread into a func-typed parameter under defer and go, a parameter and a boxed local under go, an argument that assigns the callee, a nil check, comma-ok, a shadowed name, loops, a method's parameter | reads right at the tip: the callee is read at the statement and passed as the first eager argument, and a spread component converts to the named func type |
| defer-spread/p4lc-pb.go | 0, 2 | the same, and master 4e3850f0b8 | a callee of sixteen parameters, as a parameter and as a boxed local | the parameter form reads right; the boxed local at exactly sixteen arguments names a capture copy of the box that is not declared (the NIT, the same text at master) |
| defer-spread/p4lc-pc.go | 0, 3 | the same | named func types of two and of fifteen parameters under defer and go | reads right at the tip |
| method-value/p1mv9-pa.go | 0, 4 | P1 `claude/p1-method-value-binding` 1a66a3aedc, post 20261201T203029Z | method values of receivers that hold an array: a local, a named array, a value embed, a deep field, a generic struct, a pointer, slice, array and map elements, an argument, a closure, a call result, a range value, a package-level var, an interface method value, a method expression | reads right at the tip: each binding clones the receiver where Go copies it; the interface method value and the method expression take no clone |
| method-value/p1mv9-pb.go | 0, 17 | the same | the same receivers in more positions: package-level map, slice and struct literals, a return beside a deferred write, a closure body, literals in a function, `&&` and loop-condition operands with a nil guard, an if-init, defer and go arguments, a deferred call through a pointer embed, a type-parameter receiver, a later argument, a two-value assignment | every method value reads right; the deferred call through the pointer embed takes no clone (MUST-FIX 1) |
| defer-receiver/p1mv9-pc.go | 0, 9 | the same, and P2 45cdd8944b, an S1-level converter and master 4e3850f0b8 | deferred value-receiver calls on a receiver that holds an array, reached through a pointer embed, a value embed, a deep embed, a pointer to the outer, a field, a pointer to a struct with a value embed, the embed named explicitly; a spawned call with a dereferenced argument; a method value through the pointer embed | at the P1 tip the pointer embed, the deep embed, the pointer to the outer and the pointer to a struct with a value embed take no clone (MUST-FIX 1), the rest read right; at P2's tips alone the last of those appends the clone to the pointer (FOUND F2) |
| defer-receiver/p1mv9-pd.go | 0, 3 | the same | `go` on the same receivers: a pointer embed, a pointer to a struct with a value embed, a plain local | the two embed forms are MUST-FIX 1; the plain local is left to the capture copy, which shares the array (FOUND F1, every level) |
| defer-receiver/p1mv9-pe.go | 0, 8 | P1 1a66a3aedc, P2 45cdd8944b and master | `go` on a local value receiver with a variable argument, no argument and a constant argument; on a slice element, a field and a pointer; an array and a struct passed to a spawned func literal | the three local forms share the array (FOUND F1); the element, the field, the pointer and the two arguments clone |
| defer-receiver/p1mv9-pf.go | 0, 5 | the same | `defer` on a local value receiver: a method that returns a result, a variadic method, a method of fixed arity, a method of no parameters, a receiver also written by a deferred closure | the result-returning and the variadic forms share the array (FOUND F1); the other three clone |

### Sixteenth batch, added 2026-12-01 (programs written from 20:35Z to 21:30Z)

Fourteen programs: the address of a pointer parameter or receiver, pointer methods on a named func type,
type-switch bindings whose address is taken, and var specs with several names. Two new folders,
`func-type-method/` and `var-spec/`. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| address-of/gcp-pa.go | 0, 14 | G `claude/g-closure-ptr-param` eade4d8c3b (base master 4e3850f0b8), posts 20261201T204142Z and 20261201T212252Z | `&p` of a pointer parameter: a field address beside it, named and alias pointer types, a generic `*T`, two parameters swapped through their addresses, a deferred closure read, a `**T` parameter, pointers to an array and an int, a whole-value store, and a receiver whose method also dereferences the address | reads right at the tip: each such parameter is a pointer-typed local boxed at entry |
| address-of/gcp-pb.go | 0, 8 | the same | a local pointer and a generic local whose address is taken, then func literals with pointer parameters (`q := &p; *q = other`, a loop that calls `advance(&n)`) | the locals read right; a literal's own pointer parameter is boxed over a copy at the tip and at master (FOUND F1): the store is lost and the loop does not end |
| address-of/gcp-pc.go | 0, 7 | the same | pointer receivers whose address is passed as `**T`, kept in a package variable, or stored through, and a named pointer result | the four methods keep the by-reference receiver and box a copy of the pointee (MUST-FIX 1): the `**T` uses do not compile by reading; the named result reads right |
| address-of/gcp-pd.go | 0, 7 | the same | pointer receivers whose address is only bound, compared or formatted, beside a write through the receiver | the write lands in a copy at the tip (MUST-FIX 1); master wrote the caller's value |
| address-of/gcp-pe.go | 0, 5 | the same | pointer parameters whose address is only bound, compared or formatted: an int, a struct, a slice, an array, two parameters with a store through the address | reads right at the tip |
| address-of/gcp-pi.go | 0, 4 | the same, post 20261201T212252Z | the smallest form of MUST-FIX 1 (`touch`, `hop`) beside a method that dereferences the address (`same`) | `touch` loses its write and `hop` does not compile by reading; `same` takes the direct-box receiver and reads right |
| func-type-method/gcp-pf.go | 0, 8 | the same, post 20261201T204142Z | pointer methods on a named func type: slice and array elements, a field through a pointer, an embedded func type, a method expression, an interface holding the pointer, a package variable, a generic func type, a nil receiver, a goroutine | reads right at the tip (CS8337 at master) |
| func-type-method/gcp-pg.go | 0, 3 | the same | the explicit dereference spelling `(*p).Wrap(1)` on a pointer to a named func type, beside `p.Wrap(1)` and a struct control | `(*p).Wrap(1)` passes a value where the method takes the pointer (SHOULD-FIX 2, a compile error by reading); `p.Wrap(1)` reads right |
| func-type-method/gcp-ph.go | 0, 2 | the same | the control: `(*p).Str()` on a pointer to a struct with a pointer method | reads right at the tip |
| type-switch/hts3-pb.go | 0, 9 | H `claude/h-typeswitch-captured-addr` 244f35da59 (base master 4e3850f0b8), not posted yet (read with no finding) | type-switch bindings whose address is taken: parentheses on the binding, a field chain and an array element under a struct binding, a pointer binding passed as `&v`, multi-type, nil and default arms, a binding stored into a receiver's field, a switch inside a func literal, defer and a goroutine beside `p := &v`, a loop, a nested switch that shadows, an init statement | reads right at the tip: one box per arm entry, and an address that only feeds a by-reference call stays a stack local |
| type-switch/hts3-pc.go | 0, 6 | the same, and P2 `claude/p2-generic-body-copies` 45cdd8944b | bindings of a named array, an array and a struct that holds an array, written through; the operand is read afterwards | at H's tip and at master the binding shares the operand's array; with P2's seat each binding is a copy and reads right |
| var-spec/p1tm-pa.go | 0, 10 | P1 `claude/p1-tour-multiname-spec` adfe3fcd84 (base master 4e3850f0b8), post 20261201T212923Z | var specs with several names: string and raw-string literals that hold `; //`, names that occur inside a literal, runes, struct and array copies, pointer, map, func, interface and channel types, a shadowing spec, comparisons, a tuple spec, a closure over the names, differing types | the literals that hold `; //` are cut as a comment and the merged line does not compile (MUST-FIX 1); every other spec reads right, one declaration per run of names with the same type |
| var-spec/p1tm-pb.go | 0, 12 | the same; converted with and without `-comments` | doc and trailing comments on multi-name specs at package level and in a block, exported beside unexported names, calls in the initializers, specs inside a deferred closure, a switch arm and a select arm | the two specs whose literal holds `; //` are MUST-FIX 1; the rest reads right, the initializers stay in order and a trailing comment ends the merged line |
| var-spec/p1tm-pc.go | 0, 12 | the same | specs whose values need an operand-order prelude, hoisted string literals, heap-boxed names, array copies, a generic body, a labeled loop, five names of alternating types | reads right at the tip |

### Seventeenth batch, added 2026-12-01 (programs written from 21:40Z to 22:15Z)

Seven programs: arithmetic, shifts and bitwise operators on named untyped integer constants, a generic
parameter read while its source is written, defer and go receivers whose variable is replaced later, and
parentheses on a receiver path. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| constants/i9u-pa.go | 0, 24 | i9 `claude/i9-untypedint-unsigned` 8b69edf9a8 (base master 4e3850f0b8), post 20261201T220139Z | named untyped constants beside typed variables (sums, products, quotients and comparisons that wrap at int64 or uint64), then a compound of named constants shifted by a variable: bound, divided, compared, shifted back, converted, stored in an interface, used as an index | the typed forms cast the constant first and read right; the shift by a variable is left to the wrapper: at a count that brings the result to 2^63, master is right at int and wrong at uint64 and the tip is the reverse (SHOULD-FIX 1); the interface holds the wrapper, not an int (FOUND F2) |
| constants/i9u-pb.go | 0, 12 | the same | `&`, `\|`, `^` and `&^` on a constant past MaxInt64 in constant comparisons and as type-parameter operands; the shift by a variable compared with int64 and uint64 values, with counts of 64 and more, in a type switch and under `%T` | the bitwise forms keep 32 bits of the constant (FOUND F1, the same at master): five comparisons read false where Go has true and two operands read 477 and 0 where Go has 493 and 198; a count of 64 or more reads 1024 at master and 0 at the tip |
| constants/i9u-pc.go | 0, 6 | the same, and master 4e3850f0b8 | the same operators on constants inside int64: past int32, inside int32, as type-parameter operands, in typed declarations, beside a uint64 variable, in an if and a switch | reads right: a result past int32 is folded to a literal, a result inside int32 is computed at int, and the typed forms cast the constant |
| array-copy/p2g1b-pg.go | 0, 13 | P2 `claude/p2-generic-body-copies` 869460f1e3 (the fold of 45cdd8944b), not posted (read with no finding) | a generic parameter read while or after code writes its source: an earlier argument, a method receiver with a later argument, a nested call, a loop, a func literal, a deferred func literal, an if header, a switch case, a range over an array-typed parameter by value and by index, a for-clause init, two reads around the write, and a control with a single read before it | reads right at the tip: each form copies the parameter on entry, except the nested call, whose inner callee copies, and the control |
| array-copy/p2g1b-ph.go | 0, 12 | the same | a call whose result could share the parameter, with a later operand that writes: a func value over a concrete function, a method that returns its receiver, a struct literal, a slice literal, an interface conversion, a variadic call; then the address of the parameter, a method value, a struct, an appended slice, a func value's result and a method's result read after the write | reads right at the tip: the literals, the conversion, the address and the method value copy the parameter; the func value, the method and the variadic call are left to the callee, which copies |
| defer-receiver/p4lc2-pe.go | 0, 12 | P4 `claude/p4-local-callee-slot` a26771d25d6 and master 4e3850f0b8, post 20261201T214407Z | defer and go receivers reached through a slice element, an array field, a struct field, a pointer field, map elements and a pointer local, each variable replaced by a later func literal | the receiver's variable is captured by copy and several of the deferred calls then name a box that copy does not have (FOUND F1, a compile error by reading, the same at master) |
| address-of/p6pm-pa.go | 0, 5 | P6 `claude/p6-pointer-method-operands` cdd0fb2326 (base master 4e3850f0b8), post 20261201T215110Z | parentheses around the receiver or a hop of its path: by-reference and value receivers, locals, method values and method expressions, a generic instance, closures, defer and go, a shadowed name, map and array elements, tuple assignment | reads right at the tip: each line that moves is the text master writes for the statement without its parentheses, which cures three boxes over a copy that master wrote |

### Eighteenth batch, added 2026-12-01 (programs written from 22:10Z to 22:50Z)

Four programs: a generic array parameter read in loop and statement headers and through slices and element
pointers of it while its source is written, and the address of an array element reached through a slice
element, a pointer embed or a pointer to an array. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| array-copy/p2g1b-pi.go | 0, 11 | P2 `claude/p2-generic-body-copies` 869460f1e3, post 20261201T222257Z (read with no finding) | a generic parameter in a range operand (converted, plain, sliced, behind a method that returns a slice), a loop that reads a generic struct's method result, a range over `len(x)` with indexed reads, a for condition and post statement, a switch tag, a select send and a labeled loop, each with a write to the source inside the body | reads right at the tip: each form copies the parameter on entry; the range over the method's slice takes no copy in the caller and the method copies its receiver |
| array-copy/p2g1b-pj.go | 0, 11 | the same | a slice or an element pointer of a generic array parameter that outlives a write to the source: kept in a local, passed through a call, ranged, passed beside a later argument that writes, returned, stored in a struct field, stored through an out pointer, and bound as a deferred call's argument | reads right at the tip: each form copies the parameter on entry, so the slice and the pointer reach the copy |
| address-of/hsea-pa.go | 0, 16 | H `claude/h-slice-elem-array-addr` 08eea315ba (base master 4e3850f0b8), post 20261201T225117Z | the address of an array element or of its field where the array is reached through a slice element, a pointer embed, a value embed that holds one, a parameter, a struct field, two index levels, a range index, a generic `[][2]T`, a re-sliced slice, a call result, a pointer to a slice, a map's slice value, an array of slices and a captured slice; pointer-method calls and a method value on such elements | the address forms read right at the tip, rooted on the nearest box with the root written once; the method value on an element of an unboxed array of pointer embeds names a box the array does not have (FOUND F1, a compile error by reading, the same at master) |
| address-of/hsea-pb.go | 0, 8 | the same | the same paths under defer and go and as a func value argument, a promoted pointer method on an array element of a slice element, the address of an element's array cell through a pointer to an array, a method value and a deferred call on an unboxed array of pointer embeds, three index levels, and element addresses passed, swapped and written through | the promoted method under defer is written as a method group over a value (SHOULD-FIX 1, a compile error by reading; master names a box that does not exist); the pointer to an array stops the walk (SHOULD-FIX 2, the same at master); the method values are FOUND F1; the other lines read right at the tip |

### Nineteenth batch, added 2026-12-01 (programs written from 23:05Z to 23:45Z)

Three programs: a pointer receiver whose own address the method takes and a method called through an explicit
dereference, parentheses that must stay on a receiver, and a multi-name `var` whose literals and comments hold
`; //`. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| address-of/gcp2-pj.go | 0, 5 | G `claude/g-closure-ptr-param` 4f76381d29 (the fold of eade4d8c3b), post 20261201T234614Z | a method that takes `&n` of its pointer receiver, called on a value, as a method value and a method expression, through an interface, from another method, on a nil pointer, on slice, array and map elements, on fields and promoted embeds, under defer and go, inside a returned func literal, on a generic type and on a named integer; a receiver reassigned through its own address; a pointer method called as `(*p).M()` on a local, a double pointer, a slice element and a call result, as a method value, under defer and on a nil pointer under recover | reads right at the tip: each such method takes its receiver as a pointer and boxes it as a local, and the explicit dereference calls through the pointer after a nil check; at eade4d8c3b the receiver forms boxed a copy of the pointee and the dereference forms did not compile (the two findings of post 20261201T212252Z) |
| address-of/p6pm-pb.go | 0, 3 | P6 `claude/p6-pointer-method-operands` 0cec2bfab2 (base master 4e3850f0b8), post 20261201T231749Z | parentheses that are part of the receiver expression (a dereference, an address, a receive, a sum, a negation, a composite literal, a type assertion, a call result, a conversion, a func literal), parenthesized bases of slice expressions, map and string indexes, a tuple swap and a type-switch binding, and parenthesized hops of a path through a pointer | reads right at the tip: the first group keeps its parentheses and converts as at master; a parenthesized identifier, selector or index base converts as the statement without its parentheses does, which cures one box over a copy that master wrote (`(pw).c.Inc()`) |
| var-spec/p1tm2-pd.go | 0, 7 | P1 `claude/p1-tour-multiname-spec` 7b1802b32c (the fold of adfe3fcd84), not posted (read with no finding); convert with `-comments` | multi-name `var` specs at package level and in a function whose string literals, raw strings, rune and trailing comments hold `; //`, with a block comment, a grouped declaration, a doc comment, three names of two types, a func literal that holds an inner spec, a boxed name and a two-result call | reads right at the tip: each literal stays whole and the spec's own comment moves to the end of the merged line; at adfe3fcd84 a literal holding `; //` was cut as if it were the comment (a compile error by reading). The same at master: the trailing comment of `var t, u = pair()` is not written |

### Twentieth batch, added 2026-12-02 (programs written from 00:15Z to 00:55Z)

Eight programs: addresses and method values on elements of nested slices and arrays, receivers reached through a
pointer embed under defer, go and closures, a multi-name `var` fed by one two-result call, and array-typed type
parameters in type switches and for-clause loops. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| address-of/hsea2-pc.go | 0, 10 | H `claude/h-slice-elem-array-addr` b62a5bd050 (the fold of 08eea315ba), post 20261202T002823Z | a deferred promoted pointer method on an array element of an element of a nested slice, with a shift and with a call in the outer index; a method value through an embedded pointer on an array element, on an element's field, on a map element, on an element of an array of arrays and on an array of pointers; go, method-value and plain calls of the same chain; a pointer-to-array root through a struct field, a parameter and a pointer to the pointer; defers in a loop followed by an append that reallocates; an array of value embeds deferred inside a func literal | reads right at the tip except two shapes: the shift in the outer index (`pss[i>>1][0]`) still takes the method-group-over-a-value form (a compile error by reading; finding 1 of the post), and the method value through an element's field (`r[0].in.Bump`) still names a box the unboxed array does not have (the same at master; FOUND 1 of the post). The array of value embeds inside a func literal names a missing box at master and at the tip; P4's deep-receiver seat ac71d0c3267 cures it |
| address-of/hsea2-pd.go | 0, 2 | the same tip and post | the shift shapes alone (`i>>1`, `i<<0`, a shift in a single index, a difference in the outer index) and the field-then-embed method value with the array captured by a closure | the two shifts in an outer index read wrong as above; the single index and the difference read right; with the closure the array is boxed and the method value reads right |
| defer-receiver/p4pr-pa.go | 0, 8 | P4 `claude/p4-deep-receiver-paren` 1b0c9445caf (on 34d11af9970, merges P6 0cec2bfab2), post 20261202T003410Z | a pointer method deferred, spawned, bound as a method value and called in a closure through a field reached by a pointer embed, with the embedded pointer and then the whole variable reassigned after the statement; a value-receiver method deferred beside a closure; the same in a loop body and on a pointer receiver with a parenthesized step | reads right at the tip: the variable is shared and the receiver is still taken when the statement runs, because the accessor through a pointer embed returns the inner pointer's own field box; at 34d11af9970 the spawned and looped forms named the box of a capture copy (a compile error by reading). The value-receiver defer beside a closure names a missing box at master and at this tip; P1's e36f85669b cures it |
| defer-receiver/p4pr-pb.go | 0, 6 | the same tip and post | a deferred value-receiver method on a field reached through a pointer embed: alone, beside a closure that captures the variable, with the variable addressed, as a go statement, and through a value embed | only the form beside a closure reads wrong (the missing box above), at master, at ac71d0c3267 and at this tip; P1's e36f85669b and P1's union row d25461e90f write the copy's field there |
| loopvar/p4pr-pc.go | 0, 3 | the same tip and post | range and for-clause variables of a struct that embeds a pointer, with a deferred call, a closure and a method value through the embedded field in each iteration; a variable rebound after a closure, a method value and a defer were made | reads right at the tip: one box per iteration, the closure re-reads and the method value and the defer bind; at master the for-clause header itself does not compile by reading |
| var-spec/p1tm2-pe.go | 0, 1 | P1 `claude/p1-tour-multiname-spec` 7b1802b32c, post 20261202T004256Z; convert with `-comments` | three multi-name `var` specs with trailing comments: one two-result call, zero values, two literals | the zero-value and literal specs merge and keep their comment at the tip; the trailing comment of `var t, u = pair() // c` is not written, at master and at the tip (FOUND 1 of the post) |
| generics/p1u2-pa.go | 0, 8 | P1 `claude/p1-typeswitch-defer-row` 995aa00c39 (method-value 42c62abc0b merged into the union row d25461e90f), post 20261202T005455Z | type-switch bindings of an array-typed type parameter: an element write, an addressed binding written through the pointer and by a closure, a whole-value store; the plain `[2]int` binding for comparison; a deferred method and a method value on a generic box; a for-clause loop over a type-parameter array | the whole-value store, the plain binding, the deferred call and the method value read right at the tip; the type-parameter binding is not copied in either form, so an element write reaches the array inside the interface value (the same emission at master and at P2's 869460f1e3; FOUND 1 of the post) |
| generics/p1u2-pb.go | 0, 12 | the same tip and post | for-clause loops whose body adds to an element and whose closure returns the variable: over a type-parameter array, over `[2]int`, over a generic struct stepped through a pointer, and with no closure; the unaddressed type-switch binding, generic and plain | the `[2]int` loop, the generic struct and the loop with no closure read right at the tip; the type-parameter loop takes its per-iteration copy and never copies back, so the element write does not reach the next iteration (at P2's 869460f1e3 and at this tip; at master the generic form takes no copy at all; FOUND 2 of the post); the generic binding is FOUND 1 again |

### Twenty-first batch, added 2026-12-02 (programs written from 01:35Z to 02:55Z)

Six programs: deferred pointer methods through map and slice elements whose keys hold brackets and quotes, and
for-clause variables and type-switch bindings of array type, generic and plain, written by element, through an
element or field address and through a slice. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| address-of/hsea3-pe.go | 0, 2 | H `claude/h-slice-elem-array-addr` 78af5ec62a, post 20261202T013914Z | deferred promoted pointer methods through a map of slices keyed by strings that hold a closing parenthesis, a comma and a closing bracket; shifts, a generic call and `len` in the outer index of a nested slice; method values through a field and an embedded pointer on array elements | the comma key, every index form and the method values read right at the tip; the keys holding a closing parenthesis or bracket take the method-group-over-a-value form (a compile error by reading; NIT 1 of the post; master does not compile there either). H's fd536f0224 cures both |
| address-of/hsea4-pf.go | 0, 1 | H `claude/h-slice-elem-array-addr` fd536f0224, post 20261202T025705Z | the same deferred call with nine keys: two Go raw strings holding double quotes, the empty string, a backslash, an escaped quote before a bracket, three rune keys and a call with a string argument | eight keys read right at the tip; the raw-string key that starts with a double quote is emitted as a verbatim string starting with a doubled quote, which the scan reads as a three-quote string, so that one takes the compile-error form (item 1 of the post). 78af5ec62a wrote that key right and four of the others wrong |
| loopvar/p2g1c-pa.go | 0, 11 | P2 `claude/p2-generic-body-copies` 602e2d76f1, post 20261202T015957Z | for-clause loops over a type-parameter array whose closure returns the variable and whose body writes it by `++`, by `copy` into a slice of it, through an element address, in a nested element, inside a called closure, by a tuple assignment and as a range key; a generic struct; the plain `[2]int` loop by element and through an element address | the element writes, the tuple, the nested element, the called closure and the generic struct copy back at the tip; the slice and the element address do not, so the write does not reach the next iteration (FOUND 1 of the post); the plain loop through an element address does not either (FOUND 2); the range key form `for a[1] = range n` does not compile by reading at this tip and reads right at the union of this tip with P1's 3be63727a9 |
| loopvar/p2g1c-pc.go | 0, 4 | the same tip and post; also read at master 4e3850f0b8 and at P1 `claude/p1-typeswitch-defer-row` 3be63727a9 | the plain forms alone: a `[2]int` clause variable written by `copy` into a slice of it and through an element address, a struct clause variable written through a field address, and a range that assigns an array element | the slice form reads right at P2's tip (a heap box and a copy back); the element address and the field address take no copy back at P2's tip and at P1's tip, and at master the closure also holds a copy made before the write (FOUND 2); the range form is a compile error by reading at master and reads right at P1's tip |
| generics/p2g1c-pb.go | 0, 7 | the same tip and post | type-switch bindings of an array-typed type parameter: a whole-value store through the binding's address, a switch over a converted parameter, a write inside a called closure, a method of a generic type, a struct type argument written through a pointer handed to a function, a read-only clause and a nested switch | reads right at the tip except the two forms that take the binding's address, which box a copy (master's form): the whole-value store and the struct field write do not reach the binding. The union of this tip with P1's 3be63727a9 reads both right (`heap` of the copied binding) |
| generics/p2g1c-pd.go | 0, 9 | the same tip and post | a second variable copied from the binding (`old := v`) followed by a write of either, through an element, a pointer, a function handed the address, a called closure and a slice; the binding appended to a slice and then written; a plain local for comparison | reads right at the tip in every form: the second variable takes its own copy |

### Twenty-second batch, added 2026-12-02 (programs written from 03:20Z to 05:00Z)

Nine programs: addresses, pointer-method calls, method values and deferred calls whose chain crosses a pointer
(an embedded pointer, a map's pointer value, a slice element), pointer receivers of named array, slice, map and
struct types indexed or dereferenced through parentheses, and an element's field of a type-parameter array
clause variable. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| address-of/gaph-pa.go | 0, 14 | G `claude/g-address-pointer-hop` c5e4410644, post 20261202T050322Z; also read at master 4e3850f0b8 | field addresses behind an embedded pointer from an array element, a slice element, a map value, a composite literal and a pointer-returning call; array, slice and pointer leaves behind the hop; parentheses; a pointer parameter, a pointer receiver, a value receiver through an array field, a wrapper and a holder; two embedded pointers; a closure; index operands evaluated once; a generic owner; nested slices, a map of slices and an anonymous struct | fifteen addresses that boxed a copy at master go through the hop at the tip; the generic owner is spelled in Go's syntax in the new form (FOUND 3 of the post; the union with P1's 3be63727a9 spells it right); the value receiver through an array field names a box the method does not declare, at master and at the tip (FOUND 4) |
| address-of/gaph-pb.go | 0, 6 | the same tip and post | pointer receivers of a named array, a named slice, an array of pointers, a nested array, a struct, a generic array and an array of anonymous structs, indexed plainly, through parentheses and through a parenthesized dereference; in a deferred call, a method value, a goroutine and a closure; a local that shadows the receiver; a value receiver | the parenthesized and element-call forms that named members the receiver alias lacks at master read as the receiver's element at the tip; the direct-box receiver keeps its form |
| address-of/gaph-pc.go | 0, 8 | the same tip and post | a parenthesized dereference of a pointer receiver in other positions: an element address, a copy, an element store, `len`, `cap`, two ranges, a whole-value assignment, `append`, a named integer and a map | each reads at the tip as the unparenthesized dereference does; master wrote a member of a box on the receiver alias in each |
| address-of/gaph-pd.go | 0, 1 | the same tip and post | on a pointer receiver of a struct type: a field address, an array-field element address and an element's field address through the receiver, a dereference, a parenthesized dereference and the parenthesized receiver; pointer-method calls on fields through the last two | the field address through the parenthesized dereference compiles at the tip and boxes a copy of the pointee (SHOULD-FIX 1 of the post; master names a member the alias lacks); the call on a field of the parenthesized receiver boxes a copy at master and at the tip, and reads right at the union with P1's 3be63727a9 |
| generics/gaph-pe.go | 0, 1 | the same tip and post | generic structs that embed a pointer to a generic struct, and one that embeds it by value: a promoted field's address and a deeper field's address from a boxed local, an unboxed local, a pointer parameter, a pointer receiver and a value parameter | the pointer parameter and pointer receiver spell the owner right; the boxed and unboxed value roots spell it in Go's syntax, at master for the boxed root and at the tip for both (FOUND 3) |
| address-of/gaph-pf.go | 0, 2 | the same tip and post | a promoted pointer method called, taken as a method value and deferred with its receiver behind an embedded pointer, a map's pointer value and a slice element; a promoted call on a boxed array element whose index takes an address through the hop | the promoted calls keep master's form; the call whose index takes a hop address changes its own receiver form with it (NIT 2 of the post), both forms writing in place by reading |
| address-of/gaph-pg.go | 0, 1 | the same tip and post; also read at H `claude/h-slice-elem-array-addr` 71cbb93bfa | method values and deferred calls of a promoted pointer method whose receiver sits behind an embedded pointer of a value parameter, a map of pointers, a slice behind a pointer and a plain slice | the method values take the hop address at the tip (a copy box at master); the deferred calls keep a method group over a value chain at master and at both tips (FOUND 4 of the post); a merge of the two tips that keeps the box outside a call writes three of the four deferred calls through the address |
| address-of/gaph-ph.go | 0, 1 | the same tip and post | a pointer method called on a field behind an embedded pointer through a parenthesized pointer receiver, the same field's address, and a field address through a parenthesized dereference of a struct receiver | the call boxes a copy at master and at the tip (the address-chain grid's one uncured cell) and reads right at the union with P1's 3be63727a9; the address reads right; the last form is SHOULD-FIX 1 of the post |
| loopvar/p2g1e-pe.go | 0, 8 | P2 `claude/p2-generic-body-copies` e5695eb8b0, post 20261202T033057Z | for-clause variables captured by a closure and then written: a field of an element of a type-parameter array, directly and through its address; a struct written through a field address, by `copy` into a slice of an array field and by a pointer method on a field; a read through an address; a write before a `continue` | the two type-parameter forms take no copy back, so the write does not reach the next iteration (FOUND 1 of the post); the five struct forms copy back at the tip |

### Twenty-third batch, added 2026-12-02 (programs written from 05:10Z to 07:30Z)

Eleven programs: slices of a type-parameter array and constants appended to a type-parameter slice, a
type-parameter array handed to deferred calls, method values and goroutines, binds of a type-parameter value to
locals and for-clause variables, and a for-clause variable handed on inside the loop body. No new folder. Every
program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/p5tas-pa.go | 0, 18 | P5 `claude/p5-typeparam-array-slice` 923e1d1491, post 20261202T055141Z; also read at master 4e3850f0b8 | eleven generic functions that slice a type-parameter array: a zero local with variable bounds, a boxed local, a pointer parameter, a struct field by value and through a pointer, an element of a slice, range and copy, a closure, three-index forms with append, a byte core type, an element type that is a type parameter, and a slice passed on | the emitted forms are the same at master and at the tip (an indexer for constant bounds, a slice call for the rest); the tip's library members make them share the array's storage; a generic struct variable with an array field reads without its elements at master and at the tip (not measured, outside the seat) |
| generics/p5tas-pb.go | 0, 10 | the same tip and post; also read at d0e4860e14 | untyped constants appended to type-parameter slices of int, float64, a named integer, byte, rune, string, bool, an element type parameter, any, pointers, complex128 and uint8; a spread and a mix with variables | at 923e1d1491 literals and constant names take the element cast, constant expressions do not (NIT 2 of the post) and string constants read as UTF-8 literals (FOUND 3); at d0e4860e14 every constant takes the cast |
| generics/p5tas-pc.go | 0, 4 | the same tips and post | constant expressions appended to a type-parameter slice: a shift, a sum, a parenthesized literal, a negation, a quotient, a conversion, a rune sum and `len` of a constant string; string constants; plain twins | the shift, the sum and the parenthesized literal stay uncast at 923e1d1491 as at master (NIT 2), the strings are FOUND 3; all are cast at d0e4860e14 |
| generics/p5tas-pd.go | 0, 11 | P5 923e1d1491, the same post | slices of a type-parameter array that leave the function: returned, appended to at length zero, copied into, sorted, stored into a field, sent on a channel, held in a literal and in a closure, ranged, with a variable bound, and in a multiple return | every function keeps its entry copy at the tip, so the caller's array stays its own |
| generics/p5tas-pe.go | 0, 3 | P5 d0e4860e14, no post (read after the fold, no finding) | named string constants, typed named integer constants, duration constants, large int64 constants, a rune difference, float32 quotients and string variables appended to type-parameter slices, with plain twins | each constant takes the element type's cast at the tip, the named string through its own conversion |
| array-copy/p2g1f-pf.go | 0, 2 | P2 `claude/p2-generic-body-copies` c5d8b7d226, no post (read after the fold, no finding) | a type-parameter array handed to a deferred call, a deferred closure, a method value, a go statement as argument and as receiver, a plain call after a write, a closure made before the write, and a deferred call that takes an element; the caller's callback writes the array in between | all eight keep or take a copy at the tip |
| array-copy/p1u4-pg.go | 0, 14 | P1 `claude/p1-typeswitch-defer-row` a418377749 (it carries P2 c5d8b7d226 and both P4 tips), post 20261202T072819Z; also read at P2 c5d8b7d226 and P1 3be63727a9 | a type-parameter parameter bound to a local or a for-clause variable that is captured and written: a short declaration, a var declaration, an assignment, an address, two clause variables, a range variable, a field of a parameter, a write before the capture, a whole replacement, the parameter written after the loop and the parameter captured beside it | every bind copies, or is the last use of a value that already has its own copy (a captured `var a T = start` hands over the entry copy) |
| array-copy/p1u4-ph.go | 0, 16 | the same tip and post; also read at P2 c5d8b7d226, P1 3be63727a9 and master | var declarations that bind a type-parameter value: with both names used afterwards, with a closure, from another local, from an element and a field, two in one declaration, an `any` type parameter holding a struct with an array, and a plain array twin | the last bind of a parameter that has an entry copy takes that copy over and every earlier bind copies; the combined tip reads line for line as P2's tip; master copies nothing in the generic functions |
| loopvar/p1u4-pi.go | 0, 11 | the same tip and post; also read at P2 c5d8b7d226 and P1 3be63727a9 | ten generic functions, most with a for-clause variable that is captured and then written: the parameter written after the loop, read after a loop that calls a callback, a callback inside the loop and before it, two clause variables, an address kept, the loop entered twice, and a boxed local outside a loop | at the combined tip each iteration gets its own boxed copy and the carrier copies back; the entry copy of the parameter stays wherever it is owed and is absent only where the loop's first statement is the parameter's one use |
| loopvar/p1u4-pj.go | 0, 8 | the same tip and post; the same at P2 c5d8b7d226; also read at master | a for-clause variable of type-parameter type handed to an outer local, to a local declared in the body and written, into an interface variable, and as a generic struct; the same with the write in the body; a plain array twin | the hand-over to an owned local takes no copy when the post statement is the only later write, so both names share one array (the SHOULD-FIX of the post): three functions are expected to print a wrong value; the body-write form, the interface variable and the plain twin copy; master shares in every generic function |
| loopvar/p1u4-pk.go | 0, 6 | the same tips and post | the same clause variable handed to an interface parameter that the callee keeps, to a variadic interface parameter, into a composite literal and through a conversion to an interface; a variable declared before the loop and a nested loop as controls | the interface parameter, the variadic one and the conversion pass the variable as it is (the same SHOULD-FIX); the literal and both controls copy |

### Twenty-fourth batch, added 2026-12-02 (programs written from 07:32Z to 07:40Z)

Seven programs: constraints that mix type terms with methods (a union of composite terms, one term, inline and
named spellings, methods that name the type parameter), a type-parameter value converted to an ordinary interface,
and the pointer-method idiom with its pointer term spelled through a generic alias. No new folder. Every program
is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/p6um-pa.go | 0, 12 | P6 `claude/p6-union-method-constraint` f384b51d12 (on C1 class C 751d2ae0e4), post 20261202T073741Z; also read at 751d2ae0e4 and master 4e3850f0b8 | twelve uses of a union of composite terms beside a method: the inline spelling, a generic type over the constraint, the constraint embedded with and without one more method, a method value, exact terms, `comparable` beside the union, a numeric term beside a composite one, a generic constraint, the method-free union, two type parameters and a Stringer method | ten bind the lifted interface with a record per type argument at the tip, where class C and master leave the constraint as a comment; the generic constraint and the method-free union read as before |
| generics/p6um-pb.go | 0, 8 | the same tip and post; also read at 751d2ae0e4 and master | a type-parameter value assigned to, passed as, returned as and stored as an ordinary interface that names the same method, under the union constraint, a methods-only constraint and a one-term constraint; an assertion back; a body that does not call the method; a zero value and a slice | the conversions are emitted as they are at all three bases (FOUND 3 of the post, not confirmed by a build); the rest reads right |
| generics/p6um-pc.go | 0, 1 | the same tip and post; also read at 751d2ae0e4 and master | a type parameter converted to a smaller interface that its methods-only constraint does not embed, implicitly and explicitly; the same under a one-term constraint; a `~int` constraint with a String method assigned to `fmt.Stringer` | no record pairs the type argument with the target interface at any base (FOUND 3) |
| generics/p6um-pd.go | 0, 1 | the same tip and post | the smallest pair for FOUND 3: an interface value converted to a smaller interface, and a type parameter converted the same way | the interface value takes an adapter and a record; the type parameter is emitted as it is |
| generics/p6um-pe.go | 0, 5 | the same tip and post; also read at 751d2ae0e4 and master | constraints whose method names the type parameter: a union beside it inline, the named generic twin, a method that returns the type parameter, one term beside it, and the methods-only inline and named twins | the inline union form reads with a doubled type-argument list at the tip and as a comment before (the NIT of the post); the one-term form reads doubled at master too (FOUND 2); the methods-only twins read right |
| generics/c1pt4-pa.go | 0, 2 | C1 `claude/c1-pointer-method-constraint` 3ef355fae6, post 20261202T074124Z; also read at eb96e15c6a | the pointer-method idiom with the pointer term spelled through `type Ptr[T any] = *T`: inline, in a named constraint, the plain spelling beside them, and a methodless alias parameter | the inline form is refused at eb96e15c6a and converts at the tip with the witness form, but its lifted interface names the alias as a base (the SHOULD-FIX of the post); the methodless alias parameter is not erased |
| generics/c1pt4-pb.go | 0, 3 | the same tip and post; also read at eb96e15c6a and master | the named alias constraint, the methodless alias parameter and the plain methodless parameter | the named form writes the alias as a base at all three bases and takes the witness form only at the tip; the methodless alias is unerased at all three; the plain form is erased |

### Twenty-fifth batch, added 2026-12-02 (programs written from 07:50Z to 08:10Z)

Three programs behind the closing read of G's address-through-a-pointer-hop seat: an embedded pointer that is
replaced while an address, a method value or a deferred call taken through it is still held, in one package and
across two, and the parenthesized receiver dereference in a struct that has a field named `Value`. No new folder.
`address-of/gaph2-pj/` is two packages (see Command); the other two are one `main.go` each.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| address-of/gaph2-pi.go | 0, 6 | G `claude/g-address-pointer-hop` b7847f0bea, post 20261202T081238Z; also read at c5e4410644 and master 4e3850f0b8 | a field promoted through an embedded pointer of the same package, with the embedded pointer replaced after a defer statement, a method value, a go statement and an address took the field; a value receiver's array element behind the hop; a deferred call in a loop | the deferred calls and the array element read through the hop at the tip, where master names a method group over a value; the accessor for a same-package embed takes the pointee at once, so each form keeps the old pointee as Go does (read from the generator's text, not run) |
| address-of/gaph2-pj/ | 0, 3 | the same tip and post; also read at master | the same replacement with the embedded pointer's type declared in another package: a deferred call, a method value and an address | the call sites read as in the one-package program, but the accessor for a foreign embed is the plain reference form, a view that is read at each use, so all three would follow the replaced pointer (FOUND 1 of the post, at master for the method value and the address; not confirmed by a build) |
| address-of/gaph2-pk.go | 0, 1 | the same tip and post; also read at c5e4410644 and master | `&(*(r)).c` in a pointer-receiver method of a struct that has a field named `Value` whose type also has a field `c`, beside the plain `&(*r).c` | the tip and master emit the dereference as `(r).Value`, which here names the field and would compile to a box over a copy (FOUND 2 of the post, not confirmed by a build); c5e4410644 emits the copy box for any struct, which the tip's fold removes |

### Twenty-sixth batch, added 2026-12-02 (programs written from 08:17Z to 08:22Z)

Four programs behind the early read of the i9 lane's untyped-integer tip: computed constants shifted by a
variable count in every context and spelling, and the bitwise operators beside a typed operand. No new folder.
Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| constants/i9u2-pd.go | 0, 8 | i9 `claude/i9-untypedint-unsigned` d7d5555fb8, post 20261202T082250Z; also read at master 4e3850f0b8 | a computed constant over named untyped constants shifted by an unbounded count: multiplicative and unary operands, uint8, int32, rune, uint32, int64 and uint64 contexts, a count past the width, a float-valued constant, an index, an argument and a named context | every predeclared context shifts at its own type at the tip, where master shifts the wrapper; the named context reads as at master (left to R's seat); a converted constant shifted past the width and a literal-only operand read wrong at both (FOUND 3 and FOUND 2 of the post, not confirmed by a build) |
| constants/i9u2-pe.go | 0, 6 | the same tip and post; also read at master | the same operands with a count the converter can bound; conversions of a constant shifted past the width; operands of literals alone; a unary plus on a constant past 32 bits | the parenthesized operand takes the cast; the converted named constant is not guarded (FOUND 3); the literal-only operands shift as a 32-bit int (FOUND 2); the unary plus has no operator (FOUND 4) |
| constants/i9u2-pf.go | 0, 5 | the same tip and post; also read at master | multiplicative operands with no parentheses of their own, bounded and unbounded; literal-only operands beside a uint64 and an int64 | bounded, the cast lands on the first factor only (the SHOULD-FIX of the post); unbounded, the whole operand is cast; the literal-only operands read as in the row above |
| constants/i9u2-pg.go | 0, 5 | the same tip and post; also read at master | the SHOULD-FIX's smallest lines (a comparison with zero and an interface box); `&`, `\|`, `^` and `&^` with one typed operand of four types, a type switch on the results, and the compound assignments | the first two statements keep the wrapper's shift (the SHOULD-FIX); every bitwise site beside a typed operand casts the constant, so the typed operator binds as before |

### Twenty-seventh batch, added 2026-12-02 (programs written from 08:26Z to 08:32Z)

Four programs behind the re-reads of two folds: the pointer term of a constraint spelled through generic aliases,
and an inline constraint that names another type parameter beside a union of type terms. No new folder. Every
program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/c1pt5-pc.go | 0, 2 | C1 `claude/c1-pointer-method-constraint` 1d7b8ee70e (the fold of post 20261202T074124Z), no post of its own; also read at 3ef355fae6 and master 4e3850f0b8 | the pointer-method idiom with its pointer term spelled through an alias of an alias, a two-parameter alias and the approximate form `~Ptr[T]` beside a method, with the plain `~*T` twin; methodless parameters through the same aliases | the conversion is refused at all three bases (GO2CS2005), for the approximate form with a method in both spellings alike; see the next row for the rest |
| generics/c1pt5-pd.go | 0, 2 | the same tip; also read at 3ef355fae6 | the same program without the two refused functions | the alias of an alias and the two-parameter alias take the witness form and the methodless ones are erased, as the plain spelling; the methodless approximate forms are unchanged by the fold |
| generics/c1pt5-pe.go | 0, 1 | the same tip; also read at master | a methodless `[P ~*T]` read, written and compared, with a named pointer type as the argument | not erased at either base, with the converter's own warning that the emission may not compile (a documented limit; not a finding) |
| generics/p6um2-pf.go | 0, 4 | P6 `claude/p6-union-method-constraint` f76a372b99, post 20261202T083348Z; also read at f384b51d12 and master | an inline constraint whose method names another type parameter, both parameters, or none, beside a union of composite terms, one term, and no term | the three forms with terms bind the lifted interface with one type-argument list at the tip, where f384b51d12 doubled the list and master left a comment (the SHOULD-FIX of the post: no row arm, not confirmed by a build); the methods-only form and the form that names none read as before |

### Twenty-eighth batch, added 2026-12-02 (programs written from 08:57Z to 09:00Z)

Seven programs behind the early read of the cure for a type-parameter value converted to an interface its
constraint does not reach. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/hic1-pa.go | 0, 4 | H `claude/h-typeparam-iface-conv` 04b10665a6, post 20261202T090426Z; also read at master 4e3850f0b8 | the conversion by return, by explicit conversion and by assignment, with a nil interface value, a non-nil one, a nil pointer and a struct value as the type argument | the three forms take the run-time assert at the tip; with an interface type argument holding nil the assert receives null and panics where Go returns a nil interface (MUST-FIX 2 (a) of the post; read from the emission and the runtime, not run) |
| generics/hic1-pb.go | 0, 1 | the same tip; also read at master | a type-parameter value kept as its own type: a local, a call to another generic, an append, a field, and a conversion to the constraint itself | byte-identical emission at both bases (a control) |
| generics/hic1-pc.go | 0, 1 | the same tip; also read at master and at P6 f76a372b99 | an explicit conversion from one type parameter to another, both under an inline constraint with a type term and a method | the tip emits a plain cast between the two type parameters where master and f76a372b99 emit the numeric conversion helper (SHOULD-FIX 3 of the post; not built) |
| generics/hic1-pd.go | 0, 4 | the same tip; also read at master | the conversion at an assignment, a slice, a map, a channel send, a struct field, an argument, a two-value return, an anonymous interface target and a generic interface target | every site takes the run-time assert at the tip (no finding) |
| generics/hic1-pe.go | 0, 3 | the same tip; also read at master | the zero value of the type parameter converted to the interface, instantiated explicitly with a pointer, a struct and an interface type and no value argument | the explicit pointer instantiation is emitted with the bare pointer type and no proxy record at both bases (FOUND 5 of the post; not built) |
| generics/hic1-pf.go | 0, 3 | the same tip | the same zero value where a value argument carries the type argument | the zero value of the pointer type argument is a null proxy, so the assert receives null (MUST-FIX 2 (b) of the post; not run) |
| generics/hic1-pg.go | 0, 3 | the same tip; also read at master | the program above with the constraint embedding the interface | the plain conversion at both bases returns the null proxy as a nil interface where Go holds a typed nil pointer (FOUND 4 of the post; not run) |

### Twenty-ninth batch, added 2026-12-02 (programs written at 09:54Z)

Three programs behind the early read of the fold that records an inline constraint naming another type parameter
over the whole instantiation. No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/p6um3-pg.go | 0, 4 | P6 `claude/p6-union-method-constraint` 0459641bc1, post 20261202T095549Z; also read at f76a372b99 | the constraint on a generic type with a method and a map keyed by the other parameter, a function value of the generic function, and an instantiation passed as an argument | each instantiation gets its record at the tip, where f76a372b99 wrote none (the NIT of the post asks a row arm for the generic-type form; not confirmed by a build) |
| generics/p6um3-ph.go | 0, 2 | the same tip; also read at f76a372b99 | a generic that forwards its type parameter to another generic with the same inline constraint (one type term and a method naming the other parameter), and a closure that instantiates it inside a generic caller's argument | the forwarding call names the callee with the caller's type parameter, whose lifted constraint is a different interface (FOUND 2 of the post; not built) |
| generics/p6um3-pi.go | 0, 1 | the same tip; also read at master 4e3850f0b8 | the methods-only twins: forwarding between two generics with the same inline constraint, once capturing nothing and once naming another type parameter | the capture-free lift is shared and forwards; the capturing lifts get one name each at both bases, so the forward cannot bind (FOUND 2 of the post; not built); the tip adds the record master lacks for the concrete instantiation |

### Thirtieth batch, added 2026-12-02 (programs written at 10:55Z)

Three programs behind the early read of the fold that adds a generic-type row arm and pins the forwarding shape.
No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/p6um3-pj.go | 0, 1 | master 4e3850f0b8; also read at P6 `claude/p6-union-method-constraint` 42343f04e4, post 20261202T105808Z | a named generic constraint over another type parameter of the same function, once with a type term beside the method and once methods-only | the form with a type term is written with the Go text of the instance as its C# constraint at both bases; the methods-only form gets no record for the defined type argument (item 3 of the post; not built) |
| generics/p6um3-pk.go | 0, 1 | the same two bases | the methods-only half narrowed: a constraint that names its own type parameter, and one that names another type parameter of the function, called with inferred and with explicit type arguments | the self-naming constraint gets its record; the one over another parameter gets none at both bases (item 3 of the post; not built) |
| generics/p6h-pl.go | 0, 1 | the union of P6 42343f04e4 and H `claude/h-typeparam-iface-conv` 4e244b389f, both added functions kept; also read at each tip alone | a type parameter under a constraint with a type term and a method, converted to an interface its method satisfies: by assignment, by return and by an explicit conversion, with the named and the inline spelling | the union writes the type-assertion route at all three sites, where P6's tip alone writes a plain assignment (item 2 of the post: a Known issue bullet the union cures; not built, not run) |

### Thirty-first batch, added 2026-12-02 (programs written at 11:09Z)

Two programs behind the verdict on the cure that spells a constraint generic itself without a second type argument.
No new folder. Every program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/c1cc4-pa.go | 0, 3 | C1 `claude/c1-approx-string-method-constraint` 9965bfc6ca, post 20261202T111318Z; also read at 751d2ae0e4 and master 4e3850f0b8 | a constraint generic itself with a numeric or string term beside a method naming the type parameter, whose body uses the term's operators: named, inline, and on a generic type | the tip spells the constraint as C# and records each type argument, but the constraint carries no operators for the body (SHOULD-FIX 1 of the post; not built); the two older bases write a second type argument |
| generics/c1cc4-pb.go | 0, 1 | the same tip | the controls: a methodless numeric term, and a non-generic constraint with the same term beside a method | both carry the term's operators, the first as an operator list and the second on the lifted interface |

### Thirty-second batch, added 2026-12-02 (program written at 11:55Z)

One program behind the read of the cure that gives a constraint generic itself its term's operators.
No new folder. The program is one `main.go`.

| File | Go | Base, post | What it holds | Result at the base |
|---|---|---|---|---|
| generics/c1cc5-pc.go | 0, 5 | C1 `claude/c1-approx-string-method-constraint` 1d02a51c54 (no post: the read found nothing); also read at 9965bfc6ca | constraints generic themselves over a union of two numeric terms, a slice term and a string-or-bytes term, each beside a method naming the type parameter, with the methodless numeric union as a control | the tip gives the numeric union the operator list its methodless twin has; the slice and string-or-bytes forms keep their surface and take no operators, as their twins do; 9965bfc6ca wrote no operators for the numeric union (not built) |

## Notes

- Where a row says "see the post", the per-row result was not copied here; the post has it.
- Names follow the scratch tree the program was converted in (`p2ac` is P2's array-copy tree, and so on).
  A program converted at more than one base is kept once, under its first base.
- Nothing here is third-party source, and no file names a machine path.
