# What is left of Go's test programs, by root

These are the roots behind the programs that [README.md](README.md) marks as known, with the number of programs each one
clears. A silent difference comes first, then the roots by number of programs. The times are estimates for one fix with
its test, made before any of these fixes was started.

| Root | Programs | Kind | Estimate |
|---|---|---|---|
| `recover()` in a method deferred as `reflect.Type.Method(i).Func.Interface().(func(*T))` returns nil | 1: `recover` | silent | 1 hour |
| A type declared inside a generic function is one type for all its instantiations | 1: `typeparam/nested` | prints other text | over 2 hours |
| A pointer as the type argument of a constraint generic in it, `f[T I[T]]` | 3: `typeparam/issue47925b`, `c`, `d` | refused, GO2CS2013 | over 2 hours |
| Indexing a type parameter whose type set mixes a slice and an array | 2: `typeparam/index2`, `typeparam/issue49659b` | does not build, CS0021 | over 2 hours; an array argument must keep Go's copies |
| A struct literal of a type parameter, `T{…}` | 2: `typeparam/absdiff2`, `typeparam/absdiffimp2` | does not build, CS1003 | 2 hours |
| A defined slice type converted to a defined pointer to an array, and an index through it | 1: `convert4` | does not build, CS0030, CS1061 | 1 to 2 hours |
| A slice converted to a type parameter that is a pointer to an array | 1: `typeparam/issue49295` | does not build, CS0030 | 1 to 2 hours, near `convert4` |
| `{f: 1}` as an element of a slice of a defined pointer type, or of a type parameter over a pointer | 1: `typeparam/issue50833` | does not build, CS0144, CS0304 | 1 to 2 hours |
| A constraint that lists one unnamed slice type without `~`, `interface{ []byte }` | 1: `typeparam/issue51236` | does not build, CS0527 | 1 to 2 hours |
| A generic slice type met with a constraint that has both `~[]E` and a method naming `E` | 1: `typeparam/issue51303` | does not build, CS0315 | 1 to 2 hours |
| A generic struct as the type argument of an anonymous constraint with an unexported method | 1: `typeparam/issue54225` | does not build, CS0315 | 1 to 2 hours |
| Values returned as a generic interface in a generic function | 1: `typeparam/issue48306` | does not build | 1 to 2 hours |
| A generic interface returned as an interface written in place with the same methods, and back | 1: `typeparam/eface` | does not build, CS0266 | 1 to 2 hours |
| A generic struct converted to a generic interface at arguments built from its own | 1: `typeparam/cons` | does not build, CS1503 | 1 to 2 hours |
| A type parameter whose constraint is a func type | 1: `typeparam/issue48137` | refused, GO2CS2025 | over 2 hours |
