# Cross-assembly falsifier for the Dyn witness (DESIGN-shape-witness-scout section 11)

- `go/`: the repro module. `go run .` prints `expected.txt`. Each package converts to its own assembly. w and v are
  the open-T arm (section 11.3).
- `cs/x/dyn.cs`, `cs/y/`, `cs/w/`, `cs/v/`: HAND-WRITTEN. What a cut would add to x (the Dyn witnesses and golib's
  binder), and what y, w and v would emit under the proposal (w propagating its witness). `cs/x/x.cs` and
  `cs/x/package_info.cs` are the converter's own output for x at 9bb53811a1, unchanged.
- `cs/arm-dyn-always/`: HAND-WRITTEN, the rejected arm: w names Dyn for its open T always. Copy `w.cs` and
  `w-package_info.cs` (as `package_info.cs`) over `cs/w/`, and `v.cs` over `cs/v/`.
- `cs/bench/`: the per-call cost probe of section 11.4 and its project (Release build, beside the converted tree).
- `go-arm2/`: section 11.9's second arm, x and y only.
- `readings/`: the probe and bench runs, the rejected arm's run, and the converter's refusals of y (both arms), w and
  v (paths made relative).
- `reserved-name/`: section 11.3's name probe. The converted package fails to build with the error recorded.

To rerun: convert z, x, y and main (deepest first) with the converter at the named commit, copy the hand-written files
over the converted x, and w, v and y beside it, and build main with `-p:GoTargetOS=linux` (or the host's target).
