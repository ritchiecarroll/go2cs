# Cross-assembly falsifier for the Dyn witness (DESIGN-shape-witness-scout section 11)

- `go/`: the repro module. `go run .` prints `expected.txt`. Each package converts to its own assembly.
- `cs/x/dyn.cs`, `cs/y/y.cs`, `cs/y/package_info.cs`: HAND-WRITTEN. What a cut would add to x (the Dyn witnesses and
  golib's binder) and what y would emit under the proposal. `cs/x/package_info.cs` is the converter's own output for x
  at 8a1de4be6c, unchanged, with the `x.cs` its position map names.
- `cs/bench/`: the per-call cost probe of section 11.4 and its project (Release build, beside the converted tree).
- `go-arm2/`: section 11.9's second arm, x and y only.
- `readings/`: the probe and bench runs, and the converter's refusal of y in both arms (paths made relative).
- `reserved-name/`: section 11.3's name probe. The converted package fails to build with the error recorded.

To rerun: convert z, x, y and main (deepest first) with the converter at the named commit, copy the hand-written files
over the converted x and y, and build main with `-p:GoTargetOS=linux` (or the host's target).
