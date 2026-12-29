## <a id="a-pointer-read-out-of-the-variable-that-holds-its-number-panics"></a>With go2cs 1.26.12.3 or earlier, a pointer read out of the `uintptr` that holds its number panics

**Symptom.** A program keeps a pointer as a number, and makes the pointer again from the number's own address:

```go
u := uintptr(unsafe.Pointer(f))
...
g := *(**function)(unsafe.Pointer(&u))
```

The converted program panics with `cannot read native memory as *main.function: its CLR layout is not its Go layout (a managed reference where
Go stores words)`. It is the same for the number in a `uint64`, a field, an element or a buffer, and for a store through such a pointer.
wazero's interpreter calls the functions of a WebAssembly table this way, so a WebAssembly program that calls through a table ends with it.

**Cause.** The address route read the eight bytes as a .NET reference, which they are not, and golib refused.

**Fixed in the release after 1.26.12.3.** These are still refused by name: a struct or an array of pointers over such numbers,
`*(*[2]*T)(unsafe.Pointer(&words))`, and `unsafe.Slice` over them.

**Workaround on 1.26.12.3 or earlier.** Convert the number itself, `(*function)(unsafe.Pointer(u))`.
<!-- 2026-12-29 (P2), found in wazero v1.12.0's own tests (functionFromUintptr, internal/engine/interpreter). The program above, with an
     []uintptr of three functions, and the way round run with the published 1.26.12.2 beside go1.26.12, linux/amd64.
     Cured on the branch claude/p2-pointer-from-a-kept-number, with its guards. -->
