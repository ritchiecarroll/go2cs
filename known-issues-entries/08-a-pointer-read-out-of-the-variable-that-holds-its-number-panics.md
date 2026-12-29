## <a id="a-pointer-read-out-of-the-variable-that-holds-its-number-panics"></a>With go2cs 1.26.12.3 or earlier, a pointer read through the address of its number can panic

**Symptom.** A program keeps a pointer as a number, and makes the pointer again from the number's own address, which it holds in a
variable or a parameter:

```go
func fromWord(p *uintptr) *function { return *(**function)(unsafe.Pointer(p)) }

u := uintptr(unsafe.Pointer(f))
g := fromWord(&u)
```

The converted program panics with `cannot read native memory as *main.function: its CLR layout is not its Go layout (a managed reference where
Go stores words)`. It is the same for a number in a `uint64`, and for a store through such a pointer,
`*(**function)(unsafe.Pointer(&u)) = f`. wazero's interpreter calls the functions of a WebAssembly table this way, so a WebAssembly program
that calls through a table ends with it.

From 1.26.12.3 the read in one expression, `*(**function)(unsafe.Pointer(&u))` with a `uintptr`, works. Up to 1.26.12.2 it panics too.

**Cause.** The address route read the eight bytes as a .NET reference, which they are not, and golib refused.

**Fixed in the release after 1.26.12.3.** These are still refused by name there: a struct or an array of pointers over such numbers,
`*(*[2]*T)(unsafe.Pointer(&words))`, and `unsafe.Slice` over them.

**Workaround.** Convert the number itself, `(*function)(unsafe.Pointer(u))`.
<!-- 2026-12-29 (P2), found in wazero v1.12.0's own tests (functionFromUintptr, internal/engine/interpreter). Every form above and the way
     round run beside go1.26.12, linux/amd64, with the published 1.26.12.2 and with the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-pointer-from-a-kept-number, with its guards. -->
