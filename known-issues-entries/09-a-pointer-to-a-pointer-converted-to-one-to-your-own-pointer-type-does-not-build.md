## <a id="a-pointer-to-a-pointer-converted-to-one-to-your-own-pointer-type-does-not-build"></a>With go2cs 1.26.12.3 or earlier, `(*link)(&p)` does not build when `link` is your own type over a pointer or a channel

**Symptom.** The C# code has a compile error where a pointer to a pointer, or to a channel, is converted to a pointer to a type defined over it:

```go
type link *int

n, m := 1, 2
p := &n
q := (*link)(&p) // CS0030: Cannot convert type 'ж<ж<nint>>' to 'ж<link>'
*q = &m
```

The other direction, `(**int)(&l)` with a `link` in `l`, builds, and so does `*(*link)(&p)` in one expression.

**Cause.** The conversion was written as a C# cast, and there is none between the two pointer types.

**Fixed in the release after 1.26.12.3** for a type over a pointer or a channel. A type over a func, `(*handler)(&f)`, still does not build.

**Workaround.** Convert through `unsafe.Pointer`, `(*link)(unsafe.Pointer(&p))`; for a func, copy the value into a variable of your type.
<!-- 2026-12-29 (P2), found beside the store through a defined pointer type (claude/p2-pointer-from-a-kept-number). The program above, a channel in
     the same form, and the unsafe.Pointer form of both run with the published 1.26.12.2 beside go1.26.12, linux/amd64.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-pointer-from-a-kept-number, with its guards. -->
