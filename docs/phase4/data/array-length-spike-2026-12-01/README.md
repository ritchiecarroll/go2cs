# array<T, N> spike — notes as stopped (2026-12-01, G)

COORD ordered the spike at about 05:00Z on 2026-12-01 and stopped it soon after on the owner's ruling. If `array<T>`
and `array<T, N>` convert to each other automatically, the change waits for .6. P6 drafts the .6 design and G
reviews it; implicit conversions both ways are its first requirement. Nothing here is a design. These are the
first measurements only.

## What the census measured

`arraycensus/` loads the Go 1.26.11 standard library with `go/packages` and `go/types`. It counts every array type
expression `[N]T` written in the source.

| Load | Type expressions | Distinct lengths | Distinct (element, length) | Nested | `[0]T` | Exported names holding an array |
|:--|--:|--:|--:|--:|--:|--:|
| windows/amd64, non-test files | 1,820 | 149 | 504 | 52 | 11 | 49 |
| windows/amd64, with tests | 3,331 | 173 | 788 | 99 | 61 | 81 |
| linux/amd64, with tests | 3,380 | 173 | 784 | 99 | 62 | 86 |
| darwin/amd64, with tests | 3,361 | 170 | 772 | 99 | 60 | 86 |

Over non-test windows files:

| Most common lengths | Share of sites |
|:--|--:|
| 8 | 57.8% |
| 16 | 74.5% |
| 32 | 85.2% |
| 64 | 93.4% |
| 128 | 98.8% |

The most common lengths are 16, 32, 4, 2, 256, 64, 8, 1, 6 and 128. Lengths up to 256 cover 88.9% of sites. The
largest is 2^47-1, the `(*[1<<47-1]T)(unsafe.Pointer(p))` view idiom. Under a length-in-type scheme, that idiom is
a type whose length no backing ever has, so it is a seam the design must name. See
`census-windows-nontest.txt` for the full listing.

COORD's figure of about 1,369 distinct literal lengths does not match go/types. By go/types there are 149 to 173
distinct lengths. The larger number likely counts every integer literal passed to `new array<T>(...)` in the
emitted C#, which includes slice-to-array lengths and computed sizes. Nobody has checked which it counts.

## What `array<T>` is today (read, not changed)

`src/core/golib/array.cs`, at master 4e3850f0b8:

- **Representation.** A `readonly struct` over a shared `T[]` backing, plus a window (`m_low`, `m_length`). The
  window exists for Go's two array-pointer conversions, `Alias` and `AliasPointer`.
- **Zero value.** `default(array<T>)` has no backing and length 0. Every Go `[N]T` zero value is therefore
  constructed with its length, by the converter or by a factory for nested elements.
- **Copies share the backing.** A Go array value copy is an explicit `Clone` at the converter's call sites.

The spike prompt asked for a lazily allocated backing, so that `default` is Go's zero value. That would break the
last property: a write through a by-value copy of a default array, such as a property or method returning
`array<T>`, would allocate on the copy and be lost. This hazard is named here; nobody measured it.

## Not started

- The prototype of `array<T, N>` and its JIT/AOT benchmark.
- The two or three packages converted end to end.
- The consumer compatibility matrix.
- The 20 before-and-after lines.
