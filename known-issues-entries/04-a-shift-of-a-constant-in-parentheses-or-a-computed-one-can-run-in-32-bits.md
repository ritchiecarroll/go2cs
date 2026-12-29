## <a id="a-shift-of-a-constant-in-parentheses-or-a-computed-one-can-run-in-32-bits"></a>With go2cs 1.26.12.3 or earlier, a shift of a constant like `(-5)` or `6 / 2` by a variable count can lose its high bits

**Symptom.** Two forms of a shift by a count that is not constant run in 32 bits where Go gives them 64, and nothing reports it. One is a
constant in parentheses, which is a single number or name, with a sign or without. The other is a constant computed from literals, where the
context gives the shift an integer type of your own and a mask or a remainder keeps the count below the width:

```go
type size int64
x := (-5) << n                 // n is 30: Go gives -5368709120; the converted program gave -1073741824
var a size = 6 / 2 << (n & 63) // Go gives 3221225472; the converted program gave -1073741824
```

An `any` can hold the wrong type as well: `size(6 / 2 << (n & 63))` is an `int32` there, and `(bias) << (n & 63)` or
`size((bias + 1) << (n & 63))`, with `const bias = 3`, is go2cs's own type for untyped constants. Over an unsigned type of 32 bits or more
some of these forms do not build (CS0029, CS0266, CS0019).

**Fix.** Convert again with a go2cs after 1.26.12.3.

**Workaround.** Leave out parentheses around a single constant, `-5 << n`, and write the type at a computed one: `size(6 / 2) << (n & 63)`,
`size(bias + 1) << (n & 63)`.
<!-- 2026-12-29 (P2, claude/p2-named-constant-shift), found by comparing random generated constant expressions with go1.26.12. The forms and
     the workarounds were run with the published 1.26.12.2.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-named-constant-shift, with its guards. -->
