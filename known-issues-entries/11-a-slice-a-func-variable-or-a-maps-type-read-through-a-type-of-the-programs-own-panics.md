## <a id="a-slice-a-func-variable-or-a-maps-type-read-through-a-type-of-the-programs-own-panics"></a>With go2cs 1.26.12.3 or earlier, a slice, a func variable or a map's type read through a type of the program's own panics

**Symptom.** A program that reads one of these three through `unsafe` panics by name, "runtime error: dereference of a managed pointer
with no address (\*main.header over 0x8000000500000000 ...)":

```go
type header struct{ Data *byte; Len, Cap int }

h := (*header)(unsafe.Pointer(&b))                  // b is a []byte: a header whose Data is a *byte

g := *(*func(K) uintptr)(unsafe.Pointer(&hashWord)) // hashWord is a func(uint64) uintptr, K a type parameter

hash := (*mapiface)(unsafe.Pointer(&m)).typ.hasher  // m is an any with a map; mapiface repeats the runtime's own types
```

`github.com/alphadose/haxmap` v1.4.1 takes its hash functions the second way and `github.com/dolthub/maphash` v0.1.0 the third, so
the first map or hasher made of them panics. A header whose `Data` is a `uintptr` or an `unsafe.Pointer` works.

**Cause.** go2cs knew neither the header with a typed `Data` nor the other two. .NET lays none of these out as Go does, so each
such view has to be made by hand.

**Fix.** Use a go2cs after 1.26.12.3. These still panic by name there: a func read with a
parameter that Go passes in another register, and a type descriptor's list of fields, methods or parameters.

**Workaround.** For the first, declare `Data` as an `unsafe.Pointer`, or call `unsafe.SliceData`. For the second, call the func with a
converted argument: `func(k K) uintptr { return hashWord(uint64(k)) }`. For the third, use `maphash.Comparable` of the standard
library's `hash/maphash`.
<!-- 2026-12-28 (P2), J536. Found by the survey of modules with assembly (J507) and of go:linkname (J512). Measured with the published 1.26.12.2
     on linux/amd64: a program over maphash v0.1.0 (five key types) and one over haxmap v1.4.1 (eight key types) panic at the first use, and
     the shapes of the rows TypedSliceHeaders and FuncReadAsOtherFunc panic by name, none silent.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-j536-on-the-union, with its guards; J536. -->
