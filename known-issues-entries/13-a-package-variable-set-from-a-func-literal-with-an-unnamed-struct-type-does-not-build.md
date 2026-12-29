## <a id="a-package-variable-set-from-a-func-literal-with-an-unnamed-struct-type-does-not-build"></a>With go2cs 1.26.12.3 or earlier, a package variable set from a func literal that returns an unnamed struct does not build

**Symptom.** The C# build stops at the variable with `CS0029`, or, up to 1.26.12.2, with syntax errors, `CS1001` and `CS1003` among them:

```go
var table = func() []struct{ name string } {
    return []struct{ name string }{
        {"a"},
        {"b"},
    }
}()
```

It is the same without the slice, with a map or a pointer, and for a func literal that is not called there, `var table = func() struct{ … }
{ … }`. One that takes an unnamed struct stops with `CS1661`. In a function, `table := func() …` is right.

**Cause.** The converted code named the struct twice, once for the variable and once for the func literal's result.

**Fix.** Use a go2cs after 1.26.12.3.

**Workaround.** Give the struct a name, `type row struct{ name string }`, or write the variable's type,
`var table []struct{ name string } = func() []struct{ name string } {`.
<!-- 2026-12-28 (P2), found beside J543 in the tests of github.com/RoaringBitmap/roaring/v2 v2.37.0. The program above and the other
     forms named do not build with the published 1.26.12.2 nor with the rehearsal of 1.26.12.3 at f43c991f31, linux/amd64.
     Cured on the branch claude/p2-funclit-result-var, with its guards. -->
