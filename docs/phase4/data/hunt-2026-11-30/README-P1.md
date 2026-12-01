# Hunt programs: P1, method values, operand copies, defer arguments, alias receivers

Go programs from the P1 pre-freeze hunt of 2026-11-30, kept as regression cover. Each program was run with `go run`
(go1.26.11) and converted by go2cs at master `4e3850f0b8`. The base column is read from that converted C#, not built
or run, except where it says a build failed. The fix column names the P1 branch whose behavioral row now guards the
shape; each of those rows is output-compared with Go.

Command, for a program `<name>` in `<area>/`:

```
(cd <area> && go run <name>.go)
mkdir <dir> && cp <area>/<name>.go <dir>/main.go && printf 'module <name>\n\ngo 1.26\n' > <dir>/go.mod
go2cs -go2cspath <repo>/src <dir> <dir>
(cd <dir> && dotnet build -c Release -p:GoTargetOS=linux && ./bin/Release/net10.0/<name>)
```

The two census tools are not programs to convert. Each lists the shapes of one defect class across the packages named
on its command line, to size a converter change's corpus footprint before it is measured. They import
`golang.org/x/tools/go/packages`, so they need a module that requires it: `go run . std` from that module,
`TESTS=1` to include test files.

| Program | Exercises | Base `4e3850f0b8` | Fixed by |
|---|---|---|---|
| [`mv_promoted_paths`](method-value/mv_promoted_paths.go) | a value method promoted through a pointer embed, bound by `:=` | copies the outer value, which shares the embed: a later write reaches the call | `claude/p1-method-value-binding` |
| [`mv_package_init`](method-value/mv_package_init.go) | method values in package initializers (`var pf = gs[0].Val`) | read the receiver when called (`() => gs[0].Val()`) | `claude/p1-method-value-binding` |
| [`mv_deferred_copy`](method-value/mv_deferred_copy.go) | a deferred value-method call on a lambda's copy | names a box nothing declares (`Ꮡtʗ1.Value`), CS0103 | `claude/p1-method-value-binding` |
| [`mv_go_value`](method-value/mv_go_value.go) | the same shape under `go` and `defer` with a channel argument | CS0103, as above | `claude/p1-method-value-binding` |
| [`mv_left_calls`](method-value/mv_left_calls.go) | a call written left of a method value whose receiver is a call or a receive | `use4(h(), mk().Get)` calls `mk` at each call of the func value; the `:=` and `=` tuple forms run `mk` before `h` | `claude/p1-method-value-binding` |
| [`mv_closure_operand`](method-value/mv_closure_operand.go) | `a + f()` inside a func literal | the call is spilled into a temp; matches Go, kept as a control | - |
| [`oc_nil_guard`](operand-copy/oc_nil_guard.go) | a value-method method value under `&&` and `\|\|` behind a nil guard | the receiver copy is declared ahead of the `if`, so `~p` dereferences nil before the guard runs | `claude/p1-operand-receiver-copy` |
| [`oc_short_circuit`](operand-copy/oc_short_circuit.go) | the same copy nested, in a case, in loop conditions, with a left operand that writes the receiver | a loop condition's copy is taken once ahead of the loop; every copy is ahead of its guard | `claude/p1-operand-receiver-copy` |
| [`dm_defer_go_args`](defer-args/dm_defer_go_args.go) | a value-method method value passed as a `go` or `defer` argument | read the receiver when the deferred or spawned call ran (`() => Ꮡn.Value.Val()`) | `claude/p1-defer-methodvalue-arg` |
| [`pa_alias_receiver_names`](pointer-alias/pa_alias_receiver_names.go) | func-literal names under an alias receiver (`type NodePtr = *Node`) | `NodePtr.Namer.func1` where Go names `(*Node).Namer.func1` | `claude/p1-pointer-alias-reads` |
| [`census_method_values`](method-value/census_method_values.go) | tool: method-value selectors by receiver kind and position | - | - |
| [`census_operand_receivers`](operand-copy/census_operand_receivers.go) | tool: value-method method values in `&&`, `\|\|` and loop-condition operands | - | - |
