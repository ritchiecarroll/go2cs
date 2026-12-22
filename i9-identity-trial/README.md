# i9's trial cure for pointer identity: NOT FOR MERGE

A trial on top of claude/g-array-pointer-identity 58253c1e47, for G to fold from. It was measured on Windows x64 only.
GolibTests and the behavioral rows were not run with it.

## The cure (4 files in src/core/golib)
- `DerivedPlaces.HashOf`: the root's hash is asked before the hold, and a source with no hold gives its own storage.
- `ArrayPointee.Is`: a property inlined at the use, with the same expression, in place of a static field.
- `StandardBox.Equals`: one read of the other box's address, then the array arm only for an array pointee.
- `SameArrayType`: the length rule, asked from `Equals(object)` and `IGoEquatable.GoEquals` only.

## The programs
- `bench/`: 25 timing cases. No argument runs each once and prints its name; a name as the argument times that case.
  The base arm crashes in `add-typed-to-elem` (a loop that never stops there), so that case has no base number.
- `pairs/`: 158 pairs of ways to make one pointer, each compared by `==`, `map[any]` and `sync.Map`. Compare the output
  with `go run`. The base matches Go in 102, the cure in 150. The other 8 are casts that keep the longer array's length.

## How it was run
1. Convert each program with `-recurse`, once per arm, and build it against that arm's own `src/core`.
2. JIT: `dotnet build -c Release`, then the exe. Default settings, so tiered compilation and dynamic PGO are on.
3. Native AOT: `dotnet publish -c Release -r win-x64 -p:PublishAot=true -m:4 -nodeReuse:false -p:UseSharedCompilation=false`,
   with GOMAXPROCS=4 for the build and no other AOT property set.
4. `time.sh`: affinity mask 0xF (4 of 24 CPUs) set on the shell, so every program inherits it. GOMAXPROCS was not set for the
   timed programs. One process per case, because dynamic PGO tunes shared code to the first types a process sees.
