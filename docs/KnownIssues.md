# Known issues

This page lists specific bugs, each with a workaround. For the limits that come with running Go on .NET, and
the rough spots real code hits today, see [Limitations](Limitations.md).

Each entry describes go2cs 1.26.12.2, the current release. Where an earlier release differs, the entry says so.
Issues fixed in 1.26.12.2 that remain only in earlier releases are at the end of the page, under
[Issues in older versions](#issues-in-older-versions).
<!-- 2026-12-11 (P4, VALUE-ADAPTER-IFACE-SOURCE-CLOSED-GENERIC): the sentence read "Issues fixed in 1.26.11.2 that
     remain only in earlier releases". The generic-source adapter entry is fixed on master after 1.26.11.2 and moves to
     the end by COORD 20261211T032235Z, so the sentence now says what every entry there shares.
     Re-derived at the T34 merge of master d9b1b9f4d5, whose sentence names 1.26.12.1: the entry is fixed in that
     release, so master's sentence is kept and the entry sits under it. -->
<!-- 2026-12-04 (G), the .5 release docs seat (claude/g-dot5-release-docs on master b84fd81611, COORD dispatch
     20261204T074925Z item 3): the page flips from "the master branch and 1.26.11.1" to 1.26.11.2, in the present
     tense. Moved under Issues in older versions, each with an explicit id so inbound links resolve: the Apple-silicon
     amd64 build (D6, merge 794356390d), the stale local root under -recurse=nuget (merge 6379495c3b) and the Native
     AOT error assertion (merges a9ee17b1eb, 82110652f9). New: the Native AOT func-type conversion entry (the owner's
     "C is fine, fix it in .6", relayed in the dispatch). Every "on the master branch" that described what 1.26.11.2
     ships now names that release. The package-initialization entry loses a first limit's dangling fragment, left by
     train 22's merge of claude/p5-m17-goroutine-init (absent at its tip 88d5e1c000, present from 9227361baa). -->
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2 (owner rule of 2026-11-22: lead with the current state in
     present tense; issues of older versions move to the bottom with their text and anchors). Every entry was read
     against master 97cca467a2 and the 1.26.11.1 tag (nuget-1.26.11.1, ec3e170e4b). Changes:
     - this paragraph, and a new last section "Issues in older versions";
     - moved there, text and comments unchanged: "With go2cs 1.26.10.2 or earlier, ... built Debug", "With the go.*
       1.26.10.1 packages, a Native AOT program that uses the network can exit with an error" and "With the go.*
       1.24.13.7 packages or earlier, a Native AOT publish can take hours or not finish" (each heading kept, so each
       anchor still resolves);
     - modernc sqlite seed: a -recurse run derives the seed on master (train 2, claude/c2-recurse-importer-seed, merge
       00b0dc37dd); 1.26.11.1 still needs the flag;
     - M:N: master only (no GO2CS_MN in golib at the tag); GO2CS_MN_PROCS's "goes away in a later release" restated;
     - stale local root and the Native AOT error assertion: "Fixed in the next go2cs release" restated as fixed on
       master (merges 6379495c3b, train 1, and 42d78181d4, train 3) and still present in 1.26.11.1 (UX-8);
     - Ubuntu .NET: "It becomes the default if ..." restated as the present rule (UX-8);
     - probe cache: master only (-probe-cache and GO2CS_PROBE_CACHE absent at the tag, merge dcfc9c99a1); 1.26.11.1
       probes into GOCACHE;
     - Δ-led names: the refusal is master only (merge e25362aedc, train 4); 1.26.11.1 converts them and drops the Δ
       silently; "Fix owed" restated as still open (the three golib projections are unchanged at 97cca467a2);
     - runtime.Caller: tests compiled unoptimized is master only (GoTestOptimize absent at the tag). -->

## <a id="an-interfaces-type-and-data-words-through-unsafe-have-four-limits"></a>An interface's Type and Data words through `unsafe` have four limits {#an-interfaces-type-and-data-words-through-unsafe-have-four-limits}

Reading an interface as Go's two words, `(*eface)(unsafe.Pointer(&i))`, and writing them back, whole or one at a time,
works as in Go, as protobuf and reflect2 use it. After 1.26.12.2 the Type word may also be declared as a pointer to a type,
`struct{ typ *rtype; ptr unsafe.Pointer }`, and an interface can be read out of a header that the program built,
`*(*any)(unsafe.Pointer(&eface{t, p}))`, and stored into one. Four things differ:

- **A store through a field's address is not committed.** A store to a field, `e.rtype = r; e.data = d`, writes the
  interface as in Go; between the two stores the interface keeps its old value where the two words name none. After
  `p := &e.data`, the store `*p = d` writes a copy of the header. The next access through `e` panics by name
  ("interface header written through a reinterpretation"), and if nothing touches it again the write is lost; the
  conversion warns where such an address is taken (`GO2CS2029`). A field store in the init or post clause of a `for`
  is lost in the same way, with the same warning, and so may be one in a statement that also assigns what may be the
  interface itself, `i, e.rtype = other, r`: store to the field in a statement of its own.
  Store to the field where the pointer is made, or write the header whole:
  `*(*eface)(unsafe.Pointer(&i)) = eface{rtype: r, data: d}`.

  Also lost, with no warning, is a store in a package that is only handed the header's pointer, or that makes it only
  from a pointer to an interface, `func viewOf(i *any) *eface { return (*eface)(unsafe.Pointer(i)) }`. There the whole
  store `*viewOf(&k) = *viewOf(&src)` is lost too, and leaves `k` as it was. One conversion of the address of an
  interface variable anywhere in the package, `(*eface)(unsafe.Pointer(&k))`, makes all its stores commit.

  A Type word stored alone over a value changes nothing: after `var i any = 7; e.rtype = typeWord(myint(0))`, Go's `i`
  is a `main.myint` 7 and here it stays the `int` 7. Store the Data word of a `myint` with it.

  A Data word stored alone, `h := (*eface)(unsafe.Pointer(&v)); h.data = unsafe.Pointer(&x)`, has to point at a value that
  fits the Type word: one of that type, a number of the same size, or a struct whose first field is of that type. Go reads
  the memory there as the type, whatever it holds. Here the interface keeps its old value, with no message, when `x` is two
  `int32` for a `float64`, a `uint8` for a `bool`, or a struct of another type with the same fields. A second such store
  through the same `h` panics by name ("interface header not committed"). Read the value yourself and store that:
  `v = *(*float64)(unsafe.Pointer(&x))`.
- **A value's Data word is new on each read.** For any dynamic type other than a pointer, `unsafe.Pointer`, map,
  chan or func, Data points to a fresh copy of the value, so two reads of one interface give two different words, where
  Go gives one. A store copies too: after `h.data = unsafe.Pointer(&page[0])`, a later `page[0] = 9.5` does not reach the
  interface, and `h.data` read back is not the pointer that was stored.
- **A live map, chan, func, one-pointer array or one-pointer struct reads as a pointer to a copy.** In Go such a value
  is its own Data word. The word of a nil one is nil, as in Go, and the word of a map, chan or func equals the word
  loaded from the variable. For a `map[string]int` and its Data word `p`, reading the word as the value,
  `*(*map[string]int)(unsafe.Pointer(&p))`, panics by name, also where the word is nil and Go reads a nil map; read
  through a live word instead, `*(*map[string]int)(p)`.

  reflect2's `LikePtr` tells its caller which of those two reads to make. reflect2 v1.0.2 decides it from the type
  alone, so for `map[string]int`, `map[int]bool`, `chan int`, `func()`, `[1]*int` and `struct{ P *int }` it answers
  true, as in Go. A caller that keeps the word in a variable and reads through that variable,
  `*(*unsafe.Pointer)(unsafe.Pointer(&p))`, gets the pointer, map, chan or func the interface holds, as in Go.
  json-iterator does, so its `Marshal` of each of these types, and of a slice of them, gives Go's output.
- **An itab's first word reads nil.** A non-empty interface's own header, `struct{ itab *itab; data unsafe.Pointer }`,
  reads and writes as in Go where `itab` is `struct{ inter, rtype unsafe.Pointer }`, as reflect2's `IFaceToEFace`
  declares it, except that `inter`, Go's description of the interface type, reads nil. An itab declared with other
  fields panics by name; read `reflect.NewAt(t, ptr).Elem().Interface()` instead.

A struct that holds such a header as a field, laid over a struct that holds an interface,
`(*outer)(unsafe.Pointer(&v)).e`, panics by name when the header is read or written. Point at the interface itself,
`(*eface)(unsafe.Pointer(&v.i))`.

An interface packed as a `*[]T` or a `*string` whose Data is the address of a header the program built, as reflect2's
`MakeSlice` packs one, points at the slice or string the header named then. A later store to the header does not change it.

The rule and its guards are in
[the conversion reference](ConversionStrategies-Reference/pointers.md#an-interfaces-type-data-header-read-through-unsafe--efaceunsafepointeri).

Tracked in [#67](https://github.com/ritchiecarroll/go2cs/issues/67).
<!-- 2026-12-06, claude/g-iface-header-box: the four limits of golib's InterfaceHeaderBox (COORD ruling, protobuf
     option 1; the field-store limit to be named here per COORD's acceptance of the converter arm).
     2026-12-19, claude/i9-likeptr-words (reflect2 (ii), COORD ruling (A): document LikePtr, do not change the words).
     The one-pointer array, the two reads, the nil words and the LikePtr paragraph are new. Measured on windows/amd64,
     converted -recurse, Release JIT, against go run (go1.26.12): the direct read panics and the read through the word
     gives Go's value for a map, chan, func, [1]*int and struct{ P *int }. json-iterator v1.1.12 over reflect2 v1.0.2
     (LikePtr true for all six types) and over the fork at e5d644beca (false for all six, where go run prints true:
     the fork's identity program's six LikePtr lines); the fork with the answer forced to true panics on all four
     Marshal calls. Guard: GolibTests InterfaceHeaderDirectKindTests, red when a Data word becomes direct.
     2026-12-20, same branch: the word of a nil one-pointer array or struct is nil too, and a nil func's header written back
     whole keeps its type; the same guard holds both. Measured as above, 122 rows over v1.0.2 and over the fork.
     2026-12-20, claude/i9-unsafe-word-followups: the read of a nil word and the slice of two or more, both measured as above
     (the slice over v1.0.2 only: []struct{ P *int }, []map[string]int of nil and of live maps).
     2026-12-19, claude/i9-type-word: the word of a map, chan or func has one number (limits 2 and 3). Guards:
     GolibTests InterfaceWordNumberTests, behavioral InterfaceWordNumbers.
     2026-12-21, claude/p6-reflect2-as-published: a field store commits (limit 1 read "A field store is not committed").
     Guards: GolibTests InterfaceHeaderBoxTests, the converter's TestInterfaceHeaderFieldStoresCommit, behavioral
     ReflectSliceLinknamePull.
     2026-12-22, same branch: limit 4 read "A non-empty interface's itab is not served", and the LikePtr paragraph said
     that json-iterator's Marshal panics on a live [1]*int, a live struct{ P *int } and a slice of two or more of these
     over reflect2 v1.0.2. Measured converted -recurse, Release JIT, linux/amd64, against go run (go1.26.12): both equal Go.
     2026-12-24 (the A reviewer's reading of claude/p5-header-named-data 099e241476, COORD; written by C2): the Data word
     stored alone, and the copy a store takes. Measured at 099e241476, linux/amd64, against go run: two int32 and a uint8
     (probe hdr1), a struct over its first field, which is right, and a struct of another type with the same fields, which
     is not (hdr4, hdr5), the second store (hdr3), the copy (hdr2), the workaround for both values of hdr1 (hdr5). The published 1.26.11.1
     panics at the first use of such a header in hdr1 to hdr3. -->

## <a id="a-number-read-as-an-unsafe-pointer-is-its-address-or-panics"></a>A number in a variable, read as an `unsafe.Pointer`, is the variable's address, or panics {#a-number-read-as-an-unsafe-pointer-is-its-address-or-panics}

**Symptom.** In Go `*(*unsafe.Pointer)(unsafe.Pointer(&n))` is the eight bytes of `n` taken as a pointer. Here:

- where `n` is an `int`, `uint`, `int64`, `uint64` or `float64`, a field of these types or an element, it is the address of `n`,
  with **no message**. A `uintptr` is right.
- where the variable is a struct that begins with a number and holds a string, a pointer or another reference further on, it panics with
  `unsafe.Pointer word: the slot is a native box over Go storage that nothing holds still`. So does the same load through a
  variable, `p := unsafe.Pointer(&s.n); *(*unsafe.Pointer)(p)`, for a number in such a struct.

**Workaround.** Read the number as a number: `unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&n)))`.
<!-- 2026-12-27 (P2, found while the limits of issue 155 were written down), linux/amd64, with 1.26.12.1's converter and packages and with
     the branch of issue 155: a program of 32 loads against go run. The workaround is equal in each of its four. -->

## <a id="some-stores-through-a-slice-or-string-header-are-lost"></a>Some stores through a slice or string header are lost {#some-stores-through-a-slice-or-string-header-are-lost}

Go code can view a slice as its header, `h := (*reflect.SliceHeader)(unsafe.Pointer(&b))`, and change the slice by
storing into the header; a string has `reflect.StringHeader`, and a struct of the same shape works the same way. A store
to a field (`h.Len = n`), of the whole header (`*h = other`), and one that reflection makes change `b`, as in Go. So does a
store through the address of a slice's length or capacity, `p := &h.Len; *p = n`, also when `unsafe.Add` computes the address
from `&b` or from `h`. These do not:

- a store through the address of another field: `p := &h.Data; *p = d`, and `&h.Len` of a string's header;
- a store or swap in a generic function that is handed header pointers, `func set[T any](p *T, v T) { *p = v }`. With the
  pointer itself as the type parameter, `func set[P ~*H](p P, v H) { *p = v }`, the store works.

After one of these the next use of `h` panics and says so. If nothing uses `h` again the store is lost with no word. The
conversion warns where that address is taken and where the pointer is handed to the generic function (`GO2CS2029`), when the
package it is in, or the package that declares the type, converts an `unsafe.Pointer` to that header, or to a struct that holds
it.

A header that is a field of a larger struct laid over another struct, `(*outer)(unsafe.Pointer(&v)).h.Len = n` or `.h = other`,
is stored as in Go, and so is an embedded one, `.Len = n` with `type outer struct { id int; header }`. The store panics by name
where the `*outer` is a function's parameter or a method's receiver, where the header is two structs deep, and where it is a
string's header. So do a store through a header in an array or a slice of headers laid over other memory, one through
`unsafe.Slice` of the header pointer, a slice read as an array of numbers, `(*[3]uintptr)(unsafe.Pointer(&b))`, and the length
of a string through an address that `unsafe.Add` computes.

A slice whose `Data` was stored through the header while its length was stored through `&h.Len` panics by name ("half stored
through the header") when the two did not make a whole slice on the way. Store all three words one way.

A header built through a new cast at each store, `(*reflect.SliceHeader)(unsafe.Pointer(&b)).Data = d` and then the same
for `Len` and `Cap`, has two more limits, and neither is reported. The goroutine that stored the first field must store the
others: when it ends before that, its words are dropped, and `b` keeps its old value. And at most sixteen variables
can be half built at once: a program that stores `Data` into twenty slices, then `Len` into all twenty, then `Cap`, has none
of the twenty right. Keep the pointer in a variable, `h := (*reflect.SliceHeader)(unsafe.Pointer(&b))`, and store through it.

A `Data` that is a number (`reflect.SliceHeader`, `reflect.StringHeader`) can be read into a `uintptr` and stored later.
The bytes stay in place for the last four such headers a goroutine read, and a read of any field counts, `h.Len` too. When
a fifth header is read before the number is stored, or the goroutine ends, the oldest is let go, and a store of its number
panics by name if a garbage collection ran in between.

A slice of arrays read as a slice of another type, `rows := [][4]byte{...}` with `h.Data = uintptr(unsafe.Pointer(&rows[0]))` in
the header of a `[]uint32`, panics by name: each `[4]byte` is an object of its own here. Keep the bytes in one flat `[]byte`.

A slice stored through a pointer to a header the program built, `h := reflect.SliceHeader{...}`, then
`p := (*[]byte)(unsafe.Pointer(&h)); *p = b`, stays with `p`: `h` keeps its words, and `h.Len` reads the old length with no
error. The conversion warns (`GO2CS2029`) at the store, and where `p` goes on to code that may store through it: `set(p, b)`,
`return p`, a field, an element, a channel, an interface, a package variable, or a method with a pointer receiver. When `&h` goes on as an
`unsafe.Pointer` or as a pointer to the header, `store(unsafe.Pointer(&h), b)`, it warns when that function is in the same
package and stores through it. The function can also be a literal, a method value (`f := h.set`), or the value of a
variable of the same file. It gives no warning when the function is in another package, is reached in another way (a
parameter, a field, an interface's method, a variable of another file), or takes the pointer as an element of a slice or of
a variadic parameter, nor where the pointer is made from an address it does not see `h` in, such as an `unsafe.Pointer` that
was a parameter. A variable that holds the header's address anywhere in the file is warned about at every store through it,
also one made while it holds another address. Reading the slice through `p`, and storing its elements, work. Set the header's own fields instead: `h.Data`, `h.Len`, `h.Cap`.

A slice or a string that is itself kept in native memory, `p := (*[]byte)(unsafe.Pointer(&mapped[0]))` over memory from
`mmap` or from C, panics by name when it is read or stored (`cannot read native memory as ...: a managed reference where Go
stores words`), and one that is all zeros too. The .NET garbage collector cannot see a reference kept there. Keep a header with
a `uintptr` `Data` there, or an offset and a length.

`unsafe.Slice`, `unsafe.SliceData`, `unsafe.String` and `unsafe.StringData` do the same work with none of these limits, and
Go recommends them: `b = unsafe.Slice(p, n)` instead of a header store. The rule is in
[the conversion reference](ConversionStrategies-Reference/pointers.md#a-field-reached-through-a-pointer-reinterpreted-from-unsafepointer-reads-at-its-go-offset--the-field-property).

Tracked in [#67](https://github.com/ritchiecarroll/go2cs/issues/67).
<!-- 2026-12-22, P6 (claude/p6-header-whole-store-fold2, COORD 20261222T065043Z, P3's close-check 20261222T064211Z: H2, H3,
     N2, N3). golib's SliceHeaderBox/StringHeaderBox commit on the generated property and on HeaderStore only; the words
     of a header half built through several views are HeaderPending's sixteen, per goroutine. Measured with a probe of the
     ten forms, each with and without a later use of h, against go run.
     2026-12-22, P6 (claude/p6-header-read-back, COORD 20261222T090154Z, P3 20261222T085739Z): the header that is a named
     field commits; it was lost with no word at fold 2 and refused by name before the seat.
     2026-12-27, P6 (claude/p6-i24-header-stores, issue 67): the address of a slice's length and capacity (golib's
     SliceWordBox), reflection, the pointer of a type parameter's type, and the embedded header. Lost in 1.26.12.1 and
     before. A string's length is an int in golib's @string and Data is a reference, so neither has a word to point at.
     Rows HeaderStoreCommits ("word", "reflection", "type parameter", "embedded in a viewed struct"); GolibTests
     SliceWordPointerTests.
     2026-12-22, P6 (claude/p6-header-read-back-fold, COORD 20261222T175432Z, P3 20261222T174949Z, findings 1 and 4): the
     warning where the converted pointer or the header's address is passed on (headerValueStore.go), and the slice or string
     kept in native memory, measured with an mmap probe against go run. -->

## <a id="a-few-stores-through-a-pointer-field-read-as-another-pointer-type-are-lost"></a>A few stores through a pointer field read as another pointer type are lost {#a-few-stores-through-a-pointer-field-read-as-another-pointer-type-are-lost}

Code that knows a field's offset can read a `*Enum` field, `type Enum int32`, through `vp := (**int32)(p)`, and a `[]*T`
field through `sp := (*[]unsafe.Pointer)(p)`, or as a slice of `struct{ p unsafe.Pointer }`. protobuf does both. Loads, stores
(`*vp = new(int32)`, `**vp = 3`, `*sp = append(*sp, q)`) and a nil test work as in Go. These stores do not reach the field:

- `*vp` as the target of a `range` or of a `select`'s receive;
- one made by a function of another package that is handed `vp`, unless that package converts to the same type itself
  (reflection stores as in Go);
- one made by generic code, `func set[T any](p *T, v T) { *p = v }` or a method of `type holder[T any] struct{ p *T }`, also of
  the same package;
- one to an element, `(*sp)[i] = q`, or by `copy` or a function of another package that is handed the slice.

The conversion warns at each of them (`GO2CS2029`), for the second and the third where `vp` is handed over. It does not see a
pointer that reaches generic code another way, through a channel of a type parameter or in a closure made there. The next use
of the same pointer, or the next load of the slice, panics by name. If there is none, the store is lost. Store through the
pointer in the package that converted it, or store the whole slice.

The first word of a slice, a string or an interface, `*(*unsafe.Pointer)(p)`, can be read and tested for nil. Storing that word
alone panics by name. So does reading through the word of an interface, Go's type pointer: it can only be compared. The
second word of an interface field, at its offset plus 8, panics by name as well.

Tracked in [#67](https://github.com/ritchiecarroll/go2cs/issues/67).
<!-- 2026-12-22, claude/g-protobuf-words (P5's build of the top 25 modules, COORD's order). golib PointerWordViews.cs, unsafe.cs
     OfWordValue and StoreVariable; converter headerStore.go isPointerWordPointee. Behavioral row PointerFieldWords; GolibTests
     PointerFieldWordTests. A *Enum and a *int32 are objects of two classes here, so a store has to be converted back. -->

## <a id="reflect-newat-over-a-pointer-rebuilt-from-a-uintptr-reads-another-type-as-a-zero-value"></a>`reflect.NewAt` over a pointer rebuilt from a `uintptr` reads another type as a zero value {#reflect-newat-over-a-pointer-rebuilt-from-a-uintptr-reads-another-type-as-a-zero-value}

`reflect.NewAt(t, p)` reads the variable `p` was taken from as `t`, as in Go, when `p` is `unsafe.Pointer(&x)` or
an interface's Data word: float64 bits as `uint64`, a struct as another struct with the same fields, and a write
through the result lands in `x`. Where the two types have no one representation, such as a string read as an `int`,
NewAt panics, naming both types, where Go reads the string header's first word as the `int`. A pointer to a byte
element read as a wider type, such as `reflect.NewAt(reflect.TypeOf(uint32(0)), unsafe.Pointer(&b[1]))` or a
`[4]byte` over it, is refused the same way, where Go reads the bytes from that element on. Read such bytes with
`encoding/binary` instead: `binary.LittleEndian.Uint32(b[1:])`.

A pointer rebuilt from a number, `unsafe.Pointer(uintptr(unsafe.Pointer(&x)))`, no longer carries the variable it
came from. NewAt over it still finds `x` when `t` is `x`'s own type. With any
other type it returns a pointer to a new zero value, with no panic, and a write through it does not reach `x`. Where `x` holds
a pointer, or is a field of a struct that holds one, it reads `x` as `t` or panics, naming both types. Keep the
`unsafe.Pointer` rather than going through a `uintptr`.

Where `x` is an `unsafe.Pointer` that holds the word of a map or a channel, reading the map or the channel through a pointer to
`x`, `*(*map[string]any)(p)` or `*(*chan int)(p)`, panics with `dereference of a managed pointer with no address`, and NewAt
panics, naming both types. `segmentio/encoding/json` does so when it marshals a map.

In 1.26.12.1 every load or store through the number of an `x` that holds a pointer, `*(*unsafe.Pointer)(p)`, panics with
`unsafe.Pointer word: this pointer was made from the uintptr of a Go variable that holds a pointer`. A package meets it when it
passes on the result of a helper that hides a pointer from Go's escape analysis, `x := uintptr(p); return unsafe.Pointer(x ^ 0)`,
as `segmentio/encoding/json` does when it marshals a pointer to a struct. In that version a number taken from a plain field and
moved by arithmetic to a pointer field beside it is not recognized: the load answers a wrong number, and a store overwrites a
.NET reference, both **with no message**, and NewAt over the number of a field beside a pointer reads a zero, **with no message**.
go2cs 1.26.11.1 also reads a wrong map through such a pointer **with no message**.

In 1.26.12.1 the pointer that reflect answers for a slice or a string carries its number only, so
`reflect.NewAt(v.Type().Elem(), v.UnsafePointer())` reads a zero element and loses a write, both **with no message**.
`unsafe.String((*byte)(v.UnsafePointer()), n)` over a `[]byte` ends the process with an `AccessViolationException`, and
`atomic.AddInt64` over such a pointer panics with a nil dereference. On that version take the element's own pointer,
`v.Index(0).Addr().UnsafePointer()`. From 1.26.12.2 on, `v.UnsafePointer()` reads and writes the element.

After 1.26.12.2, go2cs converts such a helper as what it is, a function that returns its argument, so the pointer still names
the variable, and `*(*map[string]any)(p)`, `*(*chan int)(p)` and a struct of one pointer are read from the word. A package that goes
through the number in another way still meets the panic.

Tracked in [#70](https://github.com/ritchiecarroll/go2cs/issues/70).
<!-- 2026-12-24 (P5, 20261224T041626Z, linux/amd64 at f335ab415f): Go 7; 1.26.11.1 panics by name; here 140065337509224. A refusal
     by the block of the heap (b5a190eace) was left out: the A reviewer measured that it refuses 12 of 18 loads and stores that
     are right, an element of a []uintptr among them. Then the exact rule (claude/p5-word-refusal, COORD 133002Z): the address
     of a variable that holds a reference is marked when it is taken as a number, and only a marked word is refused. The reverse
     rule, only a word marked plain is read, was tried and left (COORD 152855Z): it refused a right program's word by what else in
     the same 4 MB was taken as a number, and C's words. So the field beside a plain one stays open: the CLR does not keep Go's
     field offsets in a struct that holds references, so marking the struct by its layout would not find it either.
     2026-12-27 (P6, issue 72): the number of every place in a variable that holds a reference is that place (golib FieldPlaces.cs),
     so the loads and stores of the entry, also the one moved from the plain field, are right, and NewAt reads the place or
     refuses it. Probe: 20 forms, Go against 1.26.12.1 and against the cure. segmentio/encoding v0.5.4 json:
     a pointer to a struct marshals as in Go, a map panics as before.
     2026-12-27 (P2, issue 155): the helper and the word are cured (noEscapeIdentity.go; GoReflect.BoxOfWordSlot); held by the
     behavioral row UnsafeWordHeaders. The entry stays for the number. -->
<!-- 2026-12-07, claude/i9-newat-cross (I9-NEWAT-CROSS, COORD ruling): the reinterpret arm reads a carried source
     through GoReflect.TryConvertPointer; a bare number has no source to view, so NewAt's last arm is still the zero
     box. Filed by COORD as I9-NEWAT-BARE; the coordinator opens its issue on the release day that publishes it.
     2026-12-08, P3's read of 2a1c007880: the first-field shape is I9-NEWAT-FIRSTFIELD, measured both through an
     interface's Data word and through unsafe.Pointer(&p.A) (Go {3 4}, converted panic); the G2 arm is the found case.
     Cured before publishing, claude/i9-newat-firstfield (T33, COORD 2026-12-08): ReinterpretNewAtSource walks the
     field's first-field containers, exact type first, then the field viewed, then the nearest container viewed. Its
     visible paragraph read "A pointer to a struct's first field, read as the struct, finds the struct only after
     unsafe.Pointer(&s) has been taken for the struct itself."
     Widened on the same stack (T33, COORD 2026-12-08, one pointer family): the view is GoReflect.TryConvertPointer,
     which the interface header's store takes too, and it reaches every pair go2cs's own cast aliases (a struct read as
     its first field's defined type, a narrow view read at its root's type, a first-field view read as its container). -->

## <a id="a-struct-viewed-as-another-struct-of-another-field-order-reads-only-its-scalars"></a>A struct viewed as another struct of another field order is read field by field only {#a-struct-viewed-as-another-struct-of-another-field-order-reads-only-its-scalars}

`v := (*T)(unsafe.Pointer(&s))`, where `s` and `T` have the same fields in the same order but one of them wraps a
pointer that the other holds bare, reads and writes one field at a time as Go does. For `type PT *int`, it is
`withPT{a PT; b int}` read as `withIP{a *int; b int}`, or the reverse, from a variable, a `new` or a slice element: `v.b`,
`v.b = 6`, `&v.b`, `*v.a` and `v.a = &m` reach `s`, and so does a selector on the conversion itself,
`(*T)(unsafe.Pointer(&s)).b`. An embedded one-pointer struct in place of `PT` is the same. These panic with `runtime error:
dereference of a managed pointer with no address (*T over 0x… — the order token of a reference-bearing pointee at offset 0,
Q44 §10.3 arm 2a; …)`, where Go reads `s` through the view:

- the whole struct, `*v`;
- the view handed on, to a method with a pointer receiver or to a `func(*withIP)`, which then reads a field;
- the pointer field when one side declares it as a `type UP unsafe.Pointer`;
- a `[2]PT` read as `[2]*int`.

.NET places a defined pointer, a `type UP unsafe.Pointer`, or an embedded one-pointer struct after a scalar beside it, and a
bare pointer before it, so the two layouts disagree where Go's agree, and storage that holds a pointer has no address to read
the other layout at. A view whose fields sit at the same place on both sides works as in Go: two `PT` fields read as two
`*int` fields, or a lone `PT` read as a `*int`. Workaround: read the view by selector, or copy the fields by name,
`withIP{(*int)(w.a), w.b}`.

Tracked in [#103](https://github.com/ritchiecarroll/go2cs/issues/103).
<!-- 2026-12-18, claude/r-defined-ptr-struct fold 2 (COORD 005734Z item 4 and NIT 3a; the A-reviewer's RD7, RD8 and RD6s
     struct views): the fold's ReinterpretAliasing.LayoutCompatible requires equal CLR field offsets, so the view is a
     native box over the source's order token; before it, the view aliased and read the box's reference as b (the seat
     read's MUST-FIX 1). At 41db85fbc4 one view answered two texts by which field was read first: the field read
     (ж.NativeBox.cs FieldRef) tested the field's own layout before the token, and the whole-value read the struct's. Fold
     2 tests the token first in both, and a field of the view is the source's own field at the same Go offset where one
     of that type is there (ж<T>.TokenField, FieldRefBox.NativeFieldAt), the interior walk the token-arithmetic arm
     already takes; `&v.b` had read as the nil pointer. The unnamed view's field was emitted as a whole-value read
     (`.Value.b`), which this did not reach; since claude/r-unnamed-view-field (2026-12-21) it is emitted through the
     field property, as the named view's is, and the row's "struct view inline" arm holds it to Go. Pinned by GolibTests
     ReinterpretClrFieldOrderTests and by the row
     DefinedPointerStorageReinterpret's "struct view" arms (each prints "ok" for Go's reading or the refusal and reds when
     the offset test is lost) and its "struct view scalar" arm (= Go, red with TokenField disabled). -->
<!-- 2026-12-23 (C4, truth pass): the pointer field through a selector, read and stored, panicked before and is now right.
     Measured on linux/amd64 beside go run at 1.26.12. -->

## <a id="unsafe-pointer-slot-write"></a>A write through `(*unsafe.Pointer)(unsafe.Pointer(&p))` does not reach every `p` {#unsafe-pointer-slot-write}

`(*unsafe.Pointer)(unsafe.Pointer(&p))`, where `p` is a variable of another type than `unsafe.Pointer`, is a pointer to the
word that `p` begins with. Where that word is a pointer `*T`, a map, a channel or a func, or `p` is itself an integer of a
pointer's size, a read and a write reach `p` as in Go: in place, through a variable, a field, an element or a parameter that
keeps the pointer, by the functions of `sync/atomic`, under `defer` and `go`, and in a tuple assignment.
These do not, and each says so:

- The conversion stops with `GO2CS2027` at a write into a smaller integer, a string, a slice, an interface or a named pointer
  type (`type P *int`), or into a struct or an array that begins with one of these or with an integer.
- The program panics by name at a write through a kept pointer, `a := (*unsafe.Pointer)(unsafe.Pointer(&s)); *a = v`, into a
  string, a slice, an interface or a named pointer type, and at a write into a map, a channel or a func variable of a value
  that is not one.
- A generic function that is handed the pointer, `func set[T any](p *T, v T) { *p = v }`, panics by name when it reads or writes it.

A `*T` that was given the address of a struct of another type panics by name at the first
read through it when that struct holds a pointer and its fields do not line up with `T`'s, a string where `T` has a
pointer for example; Go reads the other struct's memory. A `uintptr` that was given the address of a pointer variable
and is read back as `**int` panics by name too.

Workaround: write `p` through its own type, `p = (*T)(v)`, or keep it in an `atomic.Pointer[T]`.

Tracked in [#68](https://github.com/ritchiecarroll/go2cs/issues/68).
<!-- 2026-12-27, P6 (claude/p6-i25-pointer-slot-view, issue 68): a conversion that is kept or written in a tuple names the
     variable (golib's PointerVariableView), and so does the first word of a struct or an array at every use. In 1.26.12.1 the
     kept write was lost with no word and the struct's word was the struct's own address. Row UnsafePointerKeptSlot, 57 forms
     against go run; unsafeSlotWrite_test.go. -->
<!-- 2026-12-21, claude/g-unsafe-slot-write (COORD's L1 seat, ruled a cure 2026-12-20): the conversion's carrying form
     (convCallExpr.go reinterpretManagedEmission) is a fresh box over the slot's word, so every write landed in that box;
     the cure writes the slot's own box (unsafeSlotWrite.go, golib sync/atomic doc_impl.cs's ж<ж<T>> overloads), and
     the refusal reads the same predicate. Pinned by the row UnsafePointerSlotWrite (each write arm red at e1e1c70955)
     and unsafeSlotWrite_test.go. The two uncaught writes were probed against go run (go1.26.12): Go reaches p in
     both, the converted program does not. The census over std and the top-25 module set found the refusal at no
     site and the cure at two, both protobuf (internal/protolazy's index store and internal/impl's presence CAS). -->
<!-- 2026-12-21, claude/g-unsafe-slot-write-followups (A's review of the seat, CLEAR WITH NITS, routed by COORD): a cured
     write under defer or go emitted empty argument slots (CS0839), and a cured plain store in a for post statement
     carried its statement's semicolon into the header (CS1003); both compiled at e1e1c70955 and lost the write. They
     now take the statement's temp-parameter form (slotCallEmission) and the post statement's form; the &x.field route's
     load and store under defer and go take the same form. unsafe.Pointer(nil) is now nil through a parameter too (it
     was refused there). Red at e6c152e290 in the row UnsafePointerSlotWrite and unsafeSlotWrite_test.go. The struct
     read, the func-value store and the CS1503 pair were probed with go run (go1.26.12) against the converted program
     at the follow-up tip, each beside a control that equals Go. -->
<!-- 2026-12-22, C1 claude/c1-unsafe-cast-store, composed with the two seats above under one table (COORD's ruling of
     2026-12-21: the cure writes every form it can and GO2CS2027 refuses only what is left). Any unsafe.Pointer value
     into a *T, the uintptr, map and chan stores are new; a write into a named pointer type through `&x.f`, CS1503 before,
     is refused by name. Pinned by the row UnsafePointerCastStore and unsafeSlotWrite_test.go. The std member of the
     saved-variable gap is runtime/stack.go's ppu, dormant raw-metal: a cure would carry the slot through the saved
     variable's lifetime, sized out of the seat. -->

## <a id="a-typed-pointer-stored-through-an-unsafe-pointer-variables-address-panics"></a>A pointer variable read as a pointer to a named array panics {#a-typed-pointer-stored-through-an-unsafe-pointer-variables-address-panics}

A read or a store through `(**arr)(unsafe.Pointer(&p))`, where `p` is a `*[3]int` variable and `arr` is
`type arr [3]int`, panics with `runtime error: dereference of a managed pointer with no address`. Workaround: convert `p`
itself, `q := (*arr)(p)`, and store with `p = (*[3]int)(q)`.

Tracked in [#68](https://github.com/ritchiecarroll/go2cs/issues/68).
<!-- 2026-12-27, P6 (claude/p6-i25-pointer-slot-view, issue 68): this entry also held `*(**T)(unsafe.Pointer(&up)) = &x` over an
     unsafe.Pointer variable, which works now (golib's PointerWordViews.cs) and moved to Issues in older versions. -->
<!-- 2026-12-22, claude/c1-native-memory-fast-path (COORD): the `(**arr)` sentence, measured on go1.26.12 against the
     converted probe at d061da9372 plus this branch: Go prints 2 and stores; the read and the store both panic by name, and
     the workaround reads and writes the one array. -->
<!-- 2026-12-21, claude/g-unsafe-slot-write (COORD's L1 seat): the entries above come from G's pointer-shape census
     (S1 narrowed to element 0 against the whole array, the reverse store and
     SetPointer, now under Issues in older versions), measured with a converted
     probe against go run (go1.26.12) at e1e1c70955, and each workaround probed the same way. The NewAt sentence on a
     byte element read as a wider type is the census's S2, a refusal by name. -->

## <a id="a-slice-read-as-elements-of-another-size-is-read-where-it-is-converted"></a>A slice read as elements of another size can only be read, and only where it is converted {#a-slice-read-as-elements-of-another-size-is-read-where-it-is-converted}

In Go, `(*[]byte)(unsafe.Pointer(&runes))`, for `runes` a `[]rune`, is a pointer to the variable `runes`. Here the slice can be
read through it in the conversion's own expression, and every other use panics by name (`go2cs: a []int32 variable was used
through a *[]uint8, whose elements have another size: …`):

```go
b := *(*[]byte)(unsafe.Pointer(&runes))        // works, and so does (*(*[]byte)(unsafe.Pointer(&runes)))[0]

p := (*[]byte)(unsafe.Pointer(&runes))
b = *p                                         // panics, and so does a *[]byte parameter given p
*p = b[:1]                                     // panics
*(*[]byte)(unsafe.Pointer(&runes)) = b[:1]     // panics
```

The slice that is read is right: it shares the array, and its `len` and `cap` are the variable's, now counted in bytes, as in
Go. A `[]byte` that was made this way can be cut and read back as runes. Two reads panic too (`its array does not hold
whole ones at its place`):
- a slice read as larger elements than its array was made with, `make([]byte, 16)` as a `[]rune`: Go reads past the array;
- most slices that do not start with their array, such as `runes[1:]`.

**Workaround.** Write the conversion at each read, as in the first line. To replace the variable's slice, assign the
variable itself. For `runes[1:]`, convert `runes` and cut the result. To see all the bytes of the elements, use
`unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(runes))), len(runes)*4)`.
<!-- 2026-12-27 (G, J508: fzf's util/chars.go, which keeps runes in a []byte field). Each line of the sample was run beside
     go run (go1.26.12, windows/amd64). A pointer kept in a variable is refused because the converter writes the read `*p` and
     the store `*p = b` through one member (ValueSlot), so golib cannot tell them apart; a store kept by the view would be
     lost silently. Guards: the row UnsafeSliceOfOtherSize and GolibTests' SliceElementViewTests. -->

## <a id="a-slice-of-pointers-or-a-map-read-as-one-of-another-type-is-refused"></a>A slice or a map of pointers read as one of another type is refused {#a-slice-of-pointers-or-a-map-read-as-one-of-another-type-is-refused}

`*(*[]*B)(unsafe.Pointer(&as))`, where `as` is a `[]*A`, and `*(*map[string]*B)(unsafe.Pointer(&am))`, where `am` is a
`map[string]*A`, panic even when `A` and `B` have the same fields, nil or not. So does a slice or a map of structs that hold
such a pointer. The text is `runtime error: dereference of
a managed pointer with no address (…)`, or `runtime error: unsafe pointer arithmetic on a managed pointer with no
address (…)` when the value is a struct field. Go reads the same storage under the other type. Here the elements are
typed .NET references, and a reference of one type cannot be read as another. A `[]*T` read as a slice of a struct that
holds an `unsafe.Pointer` is refused the same way, and so is a slice of structs whose pointers or strings sit at
different places in the two types. A struct holding a Go array read as one holding an array of another length is refused
too, read as a value, as a slice element or through a pointer: for `type K3 struct{ K [3]byte }` and
`type K4 struct{ K [4]byte }`, `v := (*K4)(unsafe.Pointer(&k3))` refuses `len(v.K[:])`, a range over it and `v.K[i]`.
An array of arrays is refused the same way when a length differs at any level: `[2][3]byte` read as `[2][4]byte`, and
`[3][2]byte` read as `[4][2]byte`. It is refused too when the lengths agree but the inner elements are of another type,
even of one size: `[2][3]int8` read as `[2][3]uint8`, or the other way. An array field of one level whose elements are
of another sign, `[3]int8` read as `[3]uint8`, works as in Go.
A slice of structs, strings or numbers read as a slice of another type works as in Go, sharing one array, when the two
element types have one size and the same fields at the same places. So does a map whose key types and element types are such
pairs, `map[v1.Name]Q` read as `map[core.Name]Q`. Some shapes of the same layout are still refused:
- a slice of arrays read as one of arrays of another element type: `[][2]int32` as `[][2]uint32`;
- elements of another size, except where the conversion is read at once ([the entry above](#a-slice-read-as-elements-of-another-size-is-read-where-it-is-converted));
- a defined array type on one side: for `type A3 [3]byte`, `struct{ K A3; N string }` read as
  `struct{ K [3]byte; N string }`, or the other way. Go reads and writes `v.K[0]`; here it panics, because a defined
  array type keeps its array in a separate object.

Workaround: build the other slice or map in a loop, converting each element.

Tracked in [#103](https://github.com/ritchiecarroll/go2cs/issues/103).
<!-- 2026-12-21, measured on Windows only (A's note on claude/i9-slice-elem-view-followups2, COORD ruling (a)): a probe
     against the golib at 169f678095, Release. For struct{ K [2][3]int8 } read through (*struct{ K [2][3]uint8 }), Go
     prints 251 3 for v.K[1][0] and len(v.K[0][:]), and -56 for m.K[0][1] after v.K[0][1] = 200; the reverse
     ([2][3]uint8 read as int8) prints -5. Here all three panic with "dereference of a managed pointer with no address":
     the field read's interior walk (ж<T>.TokenField) matches the inner array by its CLR element type. One level,
     struct{ K [3]int8 } read as struct{ K [3]uint8 }, prints 255 3 as Go does; so does a bare *[3]int8 read as
     *[3]uint8 (255), and the same-element control through another struct type (-1 9). -->

## <a id="a-generic-struct-read-as-another-instantiation-with-an-array-of-another-length-reads-the-wrong-length"></a>A generic struct read as another instantiation with an array of another length reads the wrong length {#a-generic-struct-read-as-another-instantiation-with-an-array-of-another-length-reads-the-wrong-length}

For `type G[T any] struct{ K T; N string }`, `v := (*G[[4]byte])(unsafe.Pointer(&g))` with `g` a `G[[3]byte]` gives
`len(v.K[:])` as 3, where Go gives 4; a range over `v.K` and an index read the same 3 elements. Nothing is refused: the
read is silently wrong. The shape is an `unsafe.Pointer` conversion between two instantiations of one generic struct
that differ only in the length of an array type argument. Both instantiations are one .NET type here, so nothing at run
time tells the two lengths apart.

Workaround: convert between structs that declare their array lengths, or copy the field into an array of the other
length.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).

## <a id="reflect-loses-the-direction-of-a-channel-inside-a-container"></a>`reflect` loses the direction of a channel inside a container {#reflect-loses-the-direction-of-a-channel-inside-a-container}

A directional channel keeps its direction as a value: `reflect.TypeOf(recv)`, where `recv` is a `<-chan int`, prints
`<-chan int` as in Go. The type of a container of such channels does not: `reflect.TypeOf(map[string]<-chan int{})` prints
`map[string]chan int`, and `[]<-chan int` and `[1]<-chan int` print `[]chan int` and `[1]chan int`. `reflect` also calls the
two container types equal. Two things follow. A cure is planned for a later release.

- **Reading, with no error.** A directional channel that `reflect` reads from a map, slice or array element, receives from a
  channel, or gets as a func's result reports `chan int`. `Convert`, `CanConvert`, `ConvertibleTo` and `AssignableTo` then
  accept a plain `chan int`, where Go refuses. So `e.Convert(reflect.TypeOf(ch)).Interface().(chan int) <- 5`, with `ch` a
  `chan int`, sends on a receive-only channel; Go panics at `Convert`.
- **Writing, with no error.** `SetMapIndex`, `Append`, `Index(i).Set` and `Send` take a directional channel of either
  direction, as in go2cs 1.26.11.1: `SetMapIndex` of a `chan<- int` into a `map[string]<-chan int` stores it, where Go
  panics. So does `Set` of a variable that `reflect.New` made for a type without a direction, `New(TypeOf(ch))` with `ch` a
  `chan int` among them, and `Convert` to such a type gives the directional channel back. `Call` does the same for a parameter of a func literal, of a method value (`reflect.ValueOf(x.M)`) and for a
  variadic one. For a declared func or method, one found with `Method(i)` or `MethodByName`, and a parameter of a defined
  channel type, `Call` refuses what Go refuses. The types of the func literal and the method value print `func(chan int)`.
- **A result of `MakeFunc`, with a panic.** For the type of a func literal or of a nil func that returns a `<-chan int`,
  a directional channel is refused as the result, where Go and go2cs 1.26.11.1 return it. The type of a declared func is
  right.

A struct field of a directional channel type, and a variable set through a pointer to it, answer as in Go; a field that
holds one below a pointer or in a func type, `*<-chan int` or `func(<-chan int)`, prints it as `chan int`. A nil
directional channel has nothing on it to ask: one that `reflect` reads from a slice, an array or a map, through a pointer
or as a func's result, or that a generic function makes or receives as its `T` and converts to `any`, prints as `chan int`.
As an interface value it equals a nil channel of each of the three directions, is found under each as a `map[any]` key, and
asserts to each. So the answer is Go's where Go says yes, and wrong, with no error, where Go tells two nil channels apart: a
type switch takes the first `case` of a channel type with that element, and a nil element of a `[]chan int` equals
`any((<-chan int)(nil))`, as in go2cs 1.26.11.1. Two places say no where Go says yes. A nil `<-chan int` that `reflect`
reads from a field of a generic struct whose type is its `T` counts as a `chan int`. And `reflect` says no for a nil
`<-chan int` that generic code converted to `any`, if it came from a func's result, a field, or an element of an array,
slice or map: with `func toAny[T any](v T) any { return v }` and `func none() <-chan int { return nil }`,
`reflect.DeepEqual(toAny(none()), none())` is false, with no error, and so is
`reflect.TypeOf(toAny(none())) == reflect.TypeOf(none())`. go2cs 1.26.11.1 says true to these two, and false where the
other side is a variable, `var nothing <-chan int`. Workarounds: compare such nil channels with `==`,
`toAny(none()) == any(none())`, or ask `reflect.ValueOf(v).IsNil()`. For reading, ask a
channel that is not nil again, `e = reflect.ValueOf(e.Interface())`, and its type and its answers are Go's. In generic code
compare the values themselves, `v == zero`, with `T` constrained by `comparable`. For a result of `MakeFunc`, take the type
from a declared func, or return the plain `chan int`.

Tracked in [#73](https://github.com/ritchiecarroll/go2cs/issues/73).
<!-- 2026-12-21 (C2, claude/c2-chan-direction-literals), replacing i9's 2026-12-20 entry "A channel converted to one direction is
     still bidirectional to `reflect`": its sources, a conversion, a literal's field or element and a value sent, now carry
     their direction (rows ChanDirectionLiveConversion and ChanDirectionLiterals), and reflect refuses each to `type C chan int`
     as Go does. What remains was found in A's review of claude/i9-unsafe-word-followups and re-measured here on the merged
     train tree against go run, each line above. The type loses it: abi Elem() hands a direction down only through a pointer
     or a channel, and a normalized chain drops Both, so a descriptor cannot tell "bidirectional" from "unknown"; a
     reflect-only widening breaks e.Convert(e.Type()). Owner ruling 2026-12-21: documented now, cured later.
     2026-12-24, C1 (claude/c1-day-reflect-call-chan-dir, COORD 14:41Z): the panics of SetMapIndex, Append, Index(i).Set,
     Send and Call were new since 1.26.11.1, where a converted channel did not carry its direction (row 47 gave it one).
     44 calls of a matrix of 296 ran in 1.26.11.1 and in Go and panicked in 1.26.12.1-ci.51582481836; all 44 run again.
     2026-12-26, C4 (claude/c4-reports, 02:56Z; program cg9 on claude/c4-probe-programs, linux/amd64 at a6dc9887b8): DeepEqual and
     TypeOf of a nil from a func's result through generic code: Go and 1.26.11.1 true, here false; both workarounds print Go's.
     Row ReflectCallChanDir. The same day, after COORD's reviewer ran 2,652 units: the type given as (*chan<- int)(nil) or
     TypeFor[chan<- int]() has its direction (ж<T>.NilBoxOfChan), MakeFunc's body gets its arguments in the parameters'
     directions, and a deep copy through New(v.Type()).Elem().Set(v) runs. MakeFunc's result stays strict for reflect's TestMakeFuncInvalidReturnAssignments.
     2026-12-25, COORD (J326): the equality of a nil one in generic code, from the A reviewer's 38 units beside 1.26.11.1,
     which counted no direction in interface equality; reflect's DeepEqual and a struct field are Go's since row 549.
     The same day, C2 and P5 (J333): such a nil channel carries a mark that its direction is not known (ChanCargo.Unknown, set
     by reflect's withoutChanDir and golib's OrTypedNilOf), so what 1.26.11.1 answered right is right again; an assertion of
     one to its own type panicked in between. Rows ChanDirectionAssert (generic.go) and ReflectChanDirection (elements.go). -->

## <a id="two-array-pointers-of-different-lengths-can-be-equal-in-an-interface"></a>Two array pointers of different lengths can be equal in an interface {#two-array-pointers-of-different-lengths-can-be-equal-in-an-interface}

**Symptom.** Go never calls a `*[2]T` and a `*[4]T` equal in an interface, since they are two types. go2cs does, for two
pointers to one place made through `unsafe.Pointer`, in two cases, and for two nil pointers in a third. **It is silent**,
and a `map[any]` takes the two for one key. In the second, the converted pointer also has the other array's length, so
`p[:]` is as long as that, and `*p = v` sets the elements past `v`'s to zero.
- The length passes the end of the slice: for `s` a slice of capacity 4, `(*[1 << 10]int)(unsafe.Pointer(&s[0]))` has the 4
  elements there are, and equals `(*[4]int)(s)`.
- The conversion is in a generic function, `(*T)(p)` with `T` a `[2]int`.
- Both pointers are nil, and generic code made one of them from its type parameter: with `func zero[T any]() any { var z T;
  return z }`, `zero[*[2]int]() == any((*[3]int)(nil))` is true. So are `*new(T)`, `make([]T, 1)[0]`, a map miss, and a nil
  `*E` with `E` a `[2]int`. A nil pointer that is passed to a generic function as its `T` is right.

**Cause.** An array's length is not part of its .NET type, so a pointer has the length of the storage it names, and a nil
one that generic code makes has none.

**Workaround.** Compare the pointers in their own types, or key the map by a struct that holds the length too. For the
shorter array, slice the longer one: `(*[2]string)(s[:2])`. For the nil pointers, give the array a name: with
`type Pair [2]int`, a nil `*Pair` equals no other pointer type's nil.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-22, claude/g-array-pointer-identity-fold. The account-A reviewer found the one-level form, which the seat had made
     true and this fold makes false again (ж<T>.PointeeArrayLength). Measured on windows/amd64 with a converted probe of 21
     pairs against go run, and with i9's 158 pairs (154 equal; the 4 left are the generic case). The first and third were so
     before the seat too: the conversion answers the same box. An array of numbers had it as well, `(*[2]int)(unsafe.Pointer(
     &a))` with a [4]int a, where `*p = v` zeroed two elements of a in silence; the fold cures it. The second is the seat's:
     before it, two boxes were unequal whatever they named. -->
<!-- 2026-12-23 (C4, truth pass): the case of elements that hold pointers is cured: `(*[2]string)(unsafe.Pointer(&s))` has
     its own length and is unequal. An array of arrays viewed at another length is refused by name when it is read.
     Measured on linux/amd64 beside go run at 1.26.12. -->
<!-- 2026-12-25 (C4, J337): the third case. In 1.26.11.1 two nil array pointers of any lengths were equal, but for the zero
     value beside one that was passed in, which is the regression: 3 of 9,145 random questions. Measured on linux/amd64. -->

## <a id="a-pointer-to-an-array-over-the-bytes-of-another-value-is-refused"></a>A pointer to an array over the bytes of another value is refused {#a-pointer-to-an-array-over-the-bytes-of-another-value-is-refused}

**Symptom.** `b` is a slice over the bytes of a value of another element size, or over C memory: for `k` a `uint64`,
`b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)`. Converting it to an array pointer, `(*[4]byte)(b)`, panics with
`s is a view of memory that is not a Go slice or array of uint8, and no array can point into it here`, and so does a
defined array type. `p := (*[4]byte)(unsafe.Pointer(&b[2]))` converts, but **no element can be reached through `p`**:
`p[0]`, `p[3]++`, `*p`, and a range over it, by index or by value, each panic with `a *[4]uint8 over memory that is not a
Go array has no array<T> to dereference`. Go reads and writes `k`. Each is a panic that `recover` catches.

So does an array of numbers in a struct that its own package converts whole through `unsafe.Pointer`, `(*rec)(p)`, when
**another** package makes the pointer: `imported.Sum(r.A[:])`, where `Sum` converts its slice, `(*[4]uint32)(s)`. Such a
struct holds its array as Go does, in its own memory. Where the pointer is made in the package that converts the struct,
the array stays outside it, and the pointer works as in Go.

**Cause.** go2cs keeps a Go array in a C# array of its element type, and the bytes of a `uint64` have none.

An array pointer converted from the slice and only read where it stands works: `*(*[4]byte)(b)` used as a value,
`(*[4]byte)(b)[i]` where `i` calls no function, and a method with a value receiver. A pointer that is kept,
`a := (*[8]byte)(b)`, is refused even when the program only reads through it: write `a := b[:8:8]` to share the memory, or
`a := [8]byte(b)` to copy it.

**Workaround.** Use a slice, which shares the memory: `b[:4:4]` for `(*[4]byte)(b)`, and `p[:]` for `p`,
as in `q := p[:]; q[0] = 1`. The value form
`[4]byte(b)` copies the elements, as in Go. A slice whose elements are the array's own size, such as an `[8]byte` read as
`int8`, converts as in Go.

Tracked in [#102](https://github.com/ritchiecarroll/go2cs/issues/102).
<!-- 2026-12-22, claude/g-unsafe-slice-array-pointer, i9's close-check of 57755d7f1e (items 1 and 2) and COORD's ruling
     (B now; array<T> over native memory is its own seat). At the base unsafe.Slice copied here, so these read right and
     lost their writes; sharing the memory made (*[4]byte)(b) throw a .NET IndexOutOfRangeException that ended the
     process. A slice over C memory did that before. Pinned by UnsafeSliceArrayPointerTests
     .KnownIssueAnArrayPointerOverAViewIsRefusedByNamePinned; a cure turns it red and retires this entry. The reads:
     claude/c1-array-copy-spelling, the row SliceToArrayPointerAlias ("view" lines).
     2026-12-27 (P6): the struct's own array, from the review of issue 100: a struct of one package, whose array main slices
     and a third package converts, run on 1.26.12.1's converter and golib and on the present ones, the same panic. Within the
     struct's own package the slice keeps the array outside (inlineArrayFaces.go). -->

## <a id="a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written"></a>A pointer moved from an array to the field beside it cannot be read or written {#a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written}

**Symptom.** For `type T struct { tag byte; arr [4]int; n int }` and `t` a `*T`, Go's
`(*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))` is `&t.n`. Here a read or a write through it panics with
`a *int that pointer arithmetic moved outside the Go array or variable it was made from cannot be read or written`. So does a
pointer moved the other way, from `&t.n` down into `t.arr`, and one moved from field to field in a struct that holds an array,
a string, a slice, a map or a pointer. The pointer itself works as in Go: it is compared, moved on and moved back in. Against
the pointer of the field that it has reached it is unequal, in silence: see
[the next entry](#a-pointer-moved-past-the-end-of-an-array-is-unequal-to-the-pointer-of-what-lies-beside-it).

The commonest case is a matrix walked flat. For `var m [3][4]int`, `*(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), i*8))` is
refused from `i` 4 on, since each row is an array with storage of its own.

**One case stays silent.** A struct found by rounding down from a byte of its own array field: for
`type Hdr struct { tag byte; pad [3]byte; n int32 }`, `h := (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(&hd.pad[2])) &^ 3))`
is `hd` in Go. Here the address is the start of `pad`'s own storage, so `h.tag` reads `pad[0]`, and `h == hd` is false. A
later field, `h.n`, panics. go2cs cannot tell this from a struct read over the first bytes of a buffer, which is right.

**Cause.** go2cs keeps every array in storage of its own, also one inside a struct, so the field beside it is not beside it in
memory. .NET may also lay out a struct that holds references in another order.

**Workaround.** Start from the struct: `(*int)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.n)))` works as in Go. In a
struct of numbers alone, pointers move from field to field as in Go. Walk a matrix row by row, from `&m[i][0]`, or declare it as
one array, `[3 * 4]int`. Keep the pointer to the struct rather than finding it from a field.

Tracked in [#101](https://github.com/ritchiecarroll/go2cs/issues/101).
<!-- 2026-12-22, claude/g-outside-its-array (the account-A reviewer's find at the close of claude/g-rounded-pointer, COORD's
     ruling: by name, and never the memory). Before, the read answered whatever lay there and the write damaged another object,
     in silence; GO2CS2009 warned at the conversion. golib NativeExtent; GolibTests OutsideItsArrayTests. Measured with a
     converted probe of 13 shapes against go run.
     2026-12-26 (P6): the entry said that every such pointer compares as in Go. A probe over T: from &t.arr[3] false with
     1.26.12.1 and with issue 71 cured; from &t.arr true in both. The element knows its array's storage, not the struct.
     2026-12-27 (P6, on COORD's note N1 to issue 71): the row-to-row, field-to-next-element and field-after-the-array forms. Two
     probes, 41 comparisons: 19 false where Go says true with issue 71 cured. A struct that does not begin with an array answers
     right from a field to the next element. -->

## <a id="a-pointer-moved-past-the-end-of-an-array-is-unequal-to-the-pointer-of-what-lies-beside-it"></a>A pointer moved past the end of an array is unequal to the pointer of what lies beside it {#a-pointer-moved-past-the-end-of-an-array-is-unequal-to-the-pointer-of-what-lies-beside-it}

**Symptom.** A pointer is made from an element of an array and moved with `unsafe.Add` past the array's last element. In Go
it then equals the pointer of the field that follows the array. Here the two are unequal. **It is silent**, and a map or a
visited set keyed by `unsafe.Pointer` misses it:

```go
type rec struct {
	A [4]int32
	B [2]string
	N int64
}

var v rec
end := unsafe.Add(unsafe.Pointer(&v.A[0]), 16) // one past A's last element
fmt.Println(end == unsafe.Pointer(&v.B), end == unsafe.Pointer(&v.B[0])) // Go: true true, go2cs: false false
```

The same holds for:
- a pointer moved from the last element: `unsafe.Add(unsafe.Pointer(&v.A[3]), 4)` against `unsafe.Pointer(&v.B)`;
- an array of any element type, and a field that is no array: `unsafe.Add(unsafe.Pointer(&v.B[0]), 32)` against
  `unsafe.Pointer(&v.N)`;
- the rows of an array of arrays: for `var aa [2][3]int16`, `unsafe.Add(unsafe.Pointer(&aa[0][0]), 8)` against
  `unsafe.Pointer(&aa[1][1])`, and `unsafe.Add(unsafe.Pointer(&aa[0][2]), 2)` against `unsafe.Pointer(&aa[1][0])`;
- the elements of a slice of arrays: for `xs` a `[][3]int16`, `unsafe.Add(unsafe.Pointer(&xs[0][0]), 6)` against
  `unsafe.Pointer(&xs[1][0])` and against `unsafe.Pointer(&xs[1])`;
- a pointer moved from a field to the next element, where the struct begins with an array: `unsafe.Add(unsafe.Pointer(&s[0].n), 4)`
  against `unsafe.Pointer(&s[1])`, for `s` a `[]struct{ a [2]int32; n int32 }`. So is one moved back from `&s[0].n` to `s[0].a`;
- a pointer moved from anywhere in the last element of an array field to the field after the array:
  `unsafe.Add(unsafe.Pointer(&o.rows[1].n), 4)` against `unsafe.Pointer(&o.tail)`, for `o` a `struct{ rows [2]row; tail int32 }`,
  also when `row` holds no array.

A pointer moved from the array field or from the struct is equal as in Go:
`unsafe.Add(unsafe.Pointer(&v.A), 16) == unsafe.Pointer(&v.B)` and `unsafe.Add(unsafe.Pointer(&v), 48) == unsafe.Pointer(&v.N)`.
So is one row against the next, `unsafe.Add(unsafe.Pointer(&aa[0]), 6) == unsafe.Pointer(&aa[1])`, from go2cs 1.26.12.1 on.
The moved pointer also comes back as in Go: `unsafe.Add(end, -4) == unsafe.Pointer(&v.A[3])`.

A read or a write through the moved pointer is not silent. It panics by name, as
[the entry above](#a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written) says.

**Cause.** go2cs keeps an array's elements in storage of their own, outside the struct or the array that holds it. A pointer
made from an element is a place in that storage. Moved past the last element it is a place behind that storage, and not the
place of the next field in the struct.

**Workaround.** Make the pointer from the struct, or from the array field:

```go
unsafe.Add(unsafe.Pointer(&v), unsafe.Offsetof(v.B))   // equals unsafe.Pointer(&v.B)
unsafe.Add(unsafe.Pointer(&v.A), unsafe.Sizeof(v.A))   // equals unsafe.Pointer(&v.B)
```

Both can be read and written through as well: `(*[2]string)(unsafe.Add(unsafe.Pointer(&v), unsafe.Offsetof(v.B)))` is
`&v.B`. In an array of arrays, move from one row to the next and not from an element.

Tracked in [#201](https://github.com/ritchiecarroll/go2cs/issues/201).
<!-- 2026-12-27 (P3, J476, COORD 20261227T135215Z; found in the last hunt before 1.26.12.2, with programs for issue 71).
     Run on linux/amd64 beside go1.26.12, three runs each, with the published 1.26.12.1 and 1.26.11.1 packages and with the
     source of b097a82c07: one program of nine lines holds every form of this entry. Lines 01 to 04 (the forms listed as
     unequal) are false where Go says true on all three; the forms listed as equal, the way back and the workaround with
     its read and write are Go's on all three, but for the row against the next row, which is false on 1.26.11.1.
     On b097a82c07 `unsafe.Add(unsafe.Pointer(&aa), 8) == unsafe.Pointer(&aa[1][1])` is true as well (issue 71's cure);
     on 1.26.12.1 it is false, which the entry for issue 71 above covers. On 1.26.11.1 a write through the moved pointer
     went to another place in silence; from 1.26.12.1 on it panics by name.
     The two last forms of the list were in the entry above (P6, 2026-12-27, measured there with issue 71 cured). -->

## <a id="the-distance-between-two-addresses-in-a-struct-that-holds-a-pointer-can-be-wrong"></a>The number of an array field's address is not the struct's plus the offset {#the-distance-between-two-addresses-in-a-struct-that-holds-a-pointer-can-be-wrong}

**Symptom.** For `type T struct { a int32; arr [4]int16 }` and `t` a `*T`, `uintptr(unsafe.Pointer(&t.arr)) - uintptr(unsafe.Pointer(t))`
is 4 in Go. Here it is a very large number, with no panic and no warning, and so is the distance to an element of the array. So a
`map[uintptr]string` whose key was made from the struct, `uintptr(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.arr)))`, has no
entry for `uintptr(unsafe.Pointer(&t.arr))`. The distances of the other fields are as in Go, and so are those within the array.

In 1.26.12.1 and earlier the same is true of every number field of a struct that holds a pointer, a string, a slice, a map, a
channel, a func, an interface or an array: `uintptr(unsafe.Pointer(&t.b)) - uintptr(unsafe.Pointer(t))` is not 8 for
`type T struct { a int32; b int64; p *int }`, and the first field's number is not the struct's.

The pointers themselves are right in every version: `unsafe.Pointer(&t.a) == unsafe.Pointer(t)` is true, they read and write the
field, and `unsafe.Offsetof` gives Go's numbers.

**Cause.** .NET may move a value that holds references and lays out its fields in its own order, and a Go array here holds one, to
storage of its own. The address of such a value is a number go2cs makes for it, while the address of the array is the place of that
storage.

**Workaround.** Compare pointers, not their numbers, and use `unsafe.Pointer` as the key of such a map. Use
`unsafe.Offsetof(t.arr)` for the distance. To reach a field, start from the struct:
`(*int64)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.b)))` works as in Go, and equals `&t.b`.
<!-- 2026-12-22, C1, COORD's ruling: an entry and no cure in this release. Measured on master 69fd4a1f5f, linux-x64 JIT, with
     a converted probe against go run (go1.26.12): field minus struct 9223512648745812424 for 8, second field minus first -8
     for 8, first field minus struct not 0, &a[2] minus &a over a [3]*int 9223512640156042200 for 16; right: a struct with no
     reference, &a[2] minus &a[0], &x[1] minus &x[0] over a slice of such structs, and Add or uintptr arithmetic with
     Offsetof. A second probe: two reference fields, a string and two pointers, 8 for 32 and a huge number for 16; each kind
     named above, field minus struct, huge for 8. The struct answers an order token (bit 63 set, ManagedPointerTokens).
     2026-12-27 (P6, issue 72): a number field beside a reference gives its place in the variable (golib FieldPlaces.cs), and the
     kernel and C are handed the field's address for it. The rows FieldNumberPlaces and FieldNumberSyscalls. Left: the array,
     whose elements know their own storage and not the struct, so that a place for `&t.arr` alone would make it unequal to
     `&t.arr[0]`. The entry said "a very large number" of every field. -->
<!-- 2026-12-22, P1 (COORD 20261222T224526Z, the account-A reviewer's find): the first field, the nested field and the map.
     Run beside go run at d6674f77b3 over the library of 3103e696db, linux: a struct with a pointer, one with a string and
     one with a [3]int32, each as new(T), a local, a package variable or a slice element: every number form false, every
     pointer form true. A struct of numbers with a nested struct, in the same places: all as Go. -->

Tracked in [#72](https://github.com/ritchiecarroll/go2cs/issues/72).

## <a id="reflect-unsafeaddr-is-another-number-than-the-uintptr-of-the-pointer"></a>`reflect.Value.UnsafeAddr` gives another number than `uintptr(unsafe.Pointer(&x))` {#reflect-unsafeaddr-is-another-number-than-the-uintptr-of-the-pointer}

**Symptom.** For `v := reflect.ValueOf(&x).Elem()`, `v.UnsafeAddr() == uintptr(unsafe.Pointer(&x))` is true in Go. Here it is false,
with no panic and no warning, when `x` holds no pointer: a number, a struct of numbers, a field of such a struct, an element of an
array or a slice of them. So a `map[uintptr]string` with the one number as its key has no entry for the other. When `x` is a string, or
a struct with a string or a pointer in it, or a number field of such a struct, the two are equal as in Go.

`v.Addr().Pointer()` does equal `uintptr(unsafe.Pointer(&x))`. In 1.26.12.1 both it and `UnsafeAddr` differ for a field without a
pointer in a struct that holds one, such as `A` in `struct { A int; B string }`; in 1.26.11.1 it differs wherever `UnsafeAddr`
does.

What is made from the number is right. `unsafe.Pointer(v.UnsafeAddr())` equals `unsafe.Pointer(&x)` and reads `x`,
`reflect.NewAt(t, unsafe.Pointer(v.UnsafeAddr()))` too, and the distance between the `UnsafeAddr` of a struct and of its field,
or of two elements, is as in Go.

**Cause.** .NET may move `x`. `UnsafeAddr` gives a number that go2cs makes for the variable, so that a pointer made from
it, also after adding an offset, still finds `x`. `uintptr(unsafe.Pointer(&x))` gives the place where `x` is.

This stays as it is. The number `UnsafeAddr` gives belongs to `x` for as long as `x` lives, and a program that marks what it has
visited by that number relies on it. The place belongs to `x` only until a garbage collection moves it: with the place in its
stead, more than 2,000 of 6,000 values that were all in use got a number that another one had been given.

**Workaround.** Compare pointers, `v.Addr().UnsafePointer() == unsafe.Pointer(&x)`, and use `unsafe.Pointer` as the key of such a
map. Where the numbers are needed, take both sides from `UnsafeAddr`.

Tracked in [#82](https://github.com/ritchiecarroll/go2cs/issues/82).
<!-- 2026-12-25 (i9, claude/i9-day-reflect-unsafe; COORD's order, J255, the cure is January's). Converted with the packages of
     1e78772c53 (ci.51687992725) and with 1.26.11.1, win-x64 JIT, beside go run (go1.26.12): ten kinds of x, each with
     UnsafeAddr, Addr().Pointer() and the two pointer comparisons, three distances, the map and both workarounds. reflect's value_impl.cs UnsafeAddr
     answers the order token on purpose, for go-cmp's NewAt over UnsafeAddr plus an offset.
     2026-12-27 (C3, issue 82): the address was built and measured where the whole allocation holds no reference (the equality
     held, and NewAt was taught to resolve an address plus an offset), and left for the reason above: 6,000 live []struct,
     the first element of each asked, a collection every 500; with the token 0. Guard: row ReflectUnsafeAddrDeref, "one number each". -->

## <a id="a-pointer-made-from-a-number-kept-in-a-variable-is-not-equal-to-the-variables-own-pointer"></a>A pointer made from a number kept in a variable is not equal to the variable's own pointer {#a-pointer-made-from-a-number-kept-in-a-variable-is-not-equal-to-the-variables-own-pointer}

**Symptom.** With `s` a `[]int64`, `n := uintptr(unsafe.Pointer(&s[0])) + 16` and `y := (*int64)(unsafe.Pointer(n))`, Go's
`y == &s[2]` is true. Here it is false, although `y` reads and writes `s[2]`. A `map[*int64]string` finds no entry for `y`
that was stored under `&s[2]`, and a loop that adds 8 to a `uintptr` until it reaches the pointer of an element never finds
it. Nothing reports it. It is the same with an array, and with a field of a struct of numbers.

**Cause.** A pointer here knows the variable it points to, and a `uintptr` is a number alone, as in Go. The pointer made from
it knows the place in memory and not the variable, so the two pointers compare unequal. Go's own rules do not allow a
`uintptr` kept in a variable to be converted back, and `go vet` reports it (`possible misuse of unsafe.Pointer`).

**Workaround.** Keep the pointer and not the number: `(*int64)(unsafe.Add(unsafe.Pointer(&s[0]), 16))`, or both conversions in
one expression, `unsafe.Pointer(uintptr(unsafe.Pointer(&s[0])) + 16)`, as Go's rules ask. Both equal `&s[2]`.

Tracked in [#70](https://github.com/ritchiecarroll/go2cs/issues/70).
<!-- 2026-12-22, P1 (COORD 20261222T224526Z, the account-A reviewer's find on a new([4]pt)). Run beside go run at d6674f77b3
     over the library of 3103e696db, linux: false for an array of structs, an array and a slice of int64, a slice element
     that is a struct, and two fields of a struct of numbers; the views of the array the reviewer kept alive make no
     difference. As Go: both workarounds, the numbers of the two pointers, and a number converted back unchanged from
     &arr[2].y. A walk from the struct's own number in a struct that holds a pointer is as Go too. -->

## <a id="the-number-of-a-go-variable-is-wrong-after-a-garbage-collection"></a>The number of a Go variable, kept as a `uintptr`, is wrong after a garbage collection {#the-number-of-a-go-variable-is-wrong-after-a-garbage-collection}

**Symptom.** `u := uintptr(unsafe.Pointer(&a[3]))`, a garbage collection, then `*(*int)(unsafe.Pointer(u))`, in a Release build:
the load answers a wrong number, and a store goes to other memory of the .NET heap, which can end the program later. Neither
gives a message. It is the same with `&x` of a local variable, and with a number stepped from `&a[0]`. In Go the number stays
right for as long as `a` is in use. Here it stays right while the program still uses the pointer it was made from, a
`p := &a[3]` read later on, unless the variable itself is a `uintptr` or an `unsafe.Pointer`. For such a variable the
collection can even fall between the two halves of `*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(p))))` when other
goroutines allocate: of 800,000 such stores in eight goroutines, one to three were lost. From 1.26.12.2 on, the
number of a field in a struct that holds a pointer, a string, a slice or an array stays right too, for as long as the struct is
in use; the number of an array field, or of its elements, does not.

Two numbers of one variable can differ for the same reason, taken before and after a collection, even in one expression, and
two variables that are both in use can have had one number in turn. Code that orders two locks by such numbers, or keys a map
by one, sees it.

**Cause.** The .NET garbage collector moves objects, and Go's does not move the heap. A `uintptr` is a number alone and does not
follow the variable. Go's own rules do not allow a `uintptr` kept in a variable to be converted back, and `go vet` reports
it (`possible misuse of unsafe.Pointer`).

From 1.26.12.2 on, a number whose pointer is gone changes more often in a program that converts the address of the same element
again and again while collections run. Keep the pointer for as long as you use the number.

**Workaround.** Keep the `unsafe.Pointer`: it follows the variable, and two of one variable are equal. Move it with
`unsafe.Add(p, n)`, or in one expression, `unsafe.Pointer(uintptr(p) + n)`. Where the program needs the number itself, hold the
variable with Go's `runtime.Pinner`: `var pin runtime.Pinner; pin.Pin(&a[3])`, and `pin.Unpin()` when the number is done with.
A system call holds its arguments itself.

Tracked in [#70](https://github.com/ritchiecarroll/go2cs/issues/70).
<!-- 2026-12-24 (P5): found while gating claude/p5-word-refusal. Beside go run at 1.26.12, linux/amd64, Release, 200 rounds, each with
     800 KB allocated and runtime.GC() between the number and its use. The published 1.26.11.1 and 5ec2ec8333 agree. []int: an
     element 198 or 199 rounds wrong, load and store, a number stepped from &a[0] 199, a local variable 119 to 131; an element or a new(int)
     whose pointer is read later, and a field, 0. []uintptr, a uintptr variable and a uintptr field: 198 or 199, the pointer
     read later or not (unsafe.Pointer.FromBox mints that number and does not pin; the other conversion pins for as long as the
     pointer's box lives). In a Debug build the box lives to the end of the function and all are right. Eight goroutines, one
     expression: int 0 of 800,000, uintptr 1 to 3. 0 of 200 with the unsafe.Pointer kept, and with runtime.Pinner at 5ec2ec8333
     (1.26.11.1: an element pinned so was wrong all the same). The A reviewer (COORD 164946Z), eight goroutines with collections: two
     numbers of one pointer variable differed 14 times of 672,000.
     2026-12-27 (C3, issue 167): from 1.26.12.2 on, pointers to one element share one pin (ж.SharedPin.cs). Eight goroutines that convert one
     address beside runtime.GC() in a loop, no pointer kept: the number changed in 23 of 60 runs, with the sharing switched
     off in 0 of 60, with the released 1.26.12.1 in 1 of 24. With the pointer kept, 0 of 80 runs. -->

## <a id="unique-make-takes-a-value-that-go-cannot-hash-and-slows-down-with-each-new-one"></a>`unique.Make` takes a value that Go cannot hash, and slows down with each new one {#unique-make-takes-a-value-that-go-cannot-hash-and-slows-down-with-each-new-one}

**Symptom.** Two, with one cause.
- A value that holds a slice, a map or a func in an interface gets a handle, with no message. Go panics:

  ```go
  unique.Make[any]([]int{1}) // panic: runtime error: hash of unhashable type []int
  ```

- Each new value takes longer than the one before. The first 10,000 different ints take about 20 seconds; Go makes 100,000 in
  a fifth of a second. A few hundred different values take a fraction of a second.

**Cause.** The map behind `unique` gives every value the same hash, so it looks through all of them, and never asks whether the
value can be hashed.

**Workaround.** Where there are many values, keep them in a map of your own: `m[v]`, with `m` a `map[T]*T`, gives one pointer for
equal values, and a map refuses what Go cannot hash. Unlike `unique`, it keeps a value until you delete it.

Tracked in [#213](https://github.com/ritchiecarroll/go2cs/issues/213).
<!-- 2026-12-27 (C3). Run on linux-x64 beside go1.26.12 with the released converters and packages of 1.26.11.1 and 1.26.12.1, the loop of
     10,000 with the union of 1.26.12.2 at 96f2d87eba. 1.26.11.1 panics for [1]any{func() {}}, with another message. Handles are right for
     equal and unequal values, zeros, NaN and structs. Cause, read: the Hasher that synthesizeMapType installs in
     src/core/internal/abi/type_impl.cs answers the seed. Go's unique has a map of its own (canonmap.go), which uses it. -->

## <a id="a-large-array-pointer-over-a-slice-of-another-type-kept-in-a-variable-cannot-be-sliced"></a>A large array pointer over a slice of another type, kept in a variable, cannot be sliced {#a-large-array-pointer-over-a-slice-of-another-type-kept-in-a-variable-cannot-be-sliced}

**Symptom.** For `data` a `[]byte`, `p := (*[1 << 29]uint16)(unsafe.Pointer(&data[0]))` converts, and `p[:n]` then panics
with `slice bounds out of range [:4] with length 0`. `p[i]` and a store panic too. Go runs them. The same conversion sliced
in one expression works as in Go, `(*[1 << 29]uint16)(unsafe.Pointer(&data[0]))[:n:n]`, and so does a kept pointer to
elements of the slice's own type.

**Cause.** The array is longer than the memory `data` holds, and a kept pointer has no way to say how much of it is there.

**Workaround.** Slice at once, or use `unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), n)`.

Tracked in [#102](https://github.com/ritchiecarroll/go2cs/issues/102).
<!-- 2026-12-22, P4's census of the shape in golang.org/x/sys/windows/registry and go-winio (x/sys v0.51.0 slices at once).
     Measured with a converted probe at cb4422509e and 4b93b6807c: the same at both, never silent. A window clamped to what is
     there would make p[:] short in silence; arrays over other memory (the next release) can say it. -->

## <a id="a-struct-with-an-array-field-that-is-addressed-cannot-be-read-over-a-byte-slice"></a>A struct with an array field that is addressed cannot be read over a byte slice {#a-struct-with-an-array-field-that-is-addressed-cannot-be-read-over-a-byte-slice}

**Symptom.** `tp := (*windows.Tokenprivileges)(unsafe.Pointer(&b[0]))` over a buffer the system filled converts, and
a method call `tp.AllPrivileges()` or a read of the whole struct `*tp` panics with `cannot read native memory as
windows.Tokenprivileges: its CLR layout is not its Go layout`. Go reads the buffer. A field read by itself,
`tp.PrivilegeCount`, is right. The converter warns with `GO2CS2009` when it converts the package.

**Cause.** The package takes the address of an element of the struct's array field, `&p.Privileges[0]`, so go2cs keeps the
array outside the struct, and the struct no longer has the layout of the bytes.

**Workaround.** Read `tp.PrivilegeCount` for the count, and
`unsafe.Slice((*windows.LUIDAndAttributes)(unsafe.Pointer(&b[4])), n)` for the elements.

Tracked in [#100](https://github.com/ritchiecarroll/go2cs/issues/100).
<!-- 2026-12-22, P4's census; measured with a copy of the x/sys types at cb4422509e and 4b93b6807c, the same at both. -->

## <a id="a-pointer-variable-that-a-windows-call-fills-with-an-address-cannot-be-read"></a>A pointer variable that a Windows call fills with an address cannot be read {#a-pointer-variable-that-a-windows-call-fills-with-an-address-cannot-be-read}

**Symptom.** Some Windows functions return a structure by storing its address in a variable of yours. With that variable a Go
pointer, `var p *T` and `uintptr(unsafe.Pointer(&p))` as the argument, the call works as in Go, and so do `p.Field` and `*p`
for numbers, structs of numbers and pointers. Two cases do not:

- Some uses of a `T` that holds a pointer or an array panic with a text that names them, such as `cannot read native memory
  as`: an array field, a pointer in a struct inside `T`, a list of such structs that is not empty, `*p = T{}`, a store through
  `&p.Name`, and storing a Go pointer in a field. A `T` declared in another package than the call has none of its pointer
  fields. `github.com/danieljoos/wincred` meets the list in `List`, and in a sign-in that was stored with attributes.
- The address of `p` was put in a variable before the call, `u := unsafe.Pointer(&p)`, or as a `uintptr`: afterwards
  `p != nil` can be false, and reading `p.Field` ends the program, with a nil dereference or **the .NET runtime's `Fatal error.
  System.AccessViolationException`, which `recover` does not catch**.

With go2cs 1.26.12.1 and earlier the second is so for every such call, however the argument is written, and no pointer field can
be read.

**Cause.** A Go pointer is a .NET object in converted code. The call hands Windows a word of its own and makes a pointer of the
address it finds there; a `T` that holds Go pointers has .NET objects where Windows wrote addresses. An address taken before
the call is that of the .NET reference itself, and Windows stores a plain address over it.

**Workaround.** Write `uintptr(unsafe.Pointer(&p))` in the call itself. For the other case, receive the address in a
`uintptr`, declare the pointer fields as `uintptr` too, and convert each where you read it:

```go
var addr uintptr
r, _, _ := syscall.SyscallN(proc.Addr(), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&addr)))
p := (*T)(unsafe.Pointer(addr))
kind := (*uint16)(unsafe.Pointer(p.Name))
```

Tracked in [#107](https://github.com/ritchiecarroll/go2cs/issues/107).
<!-- 2026-12-25 (H, January): gh 2.100.0's `auth token` (wincred v1.2.3, sysCredRead) and three programs over
     ConvertStringSidToSidW (plain fields) and NetWkstaGetInfo level 100 (two pointer fields), windows/amd64, packages of
     1e78772c53 and of 1.26.11.1, equal in both: the pointer variable fails in both forms, the uintptr with a plain T and the
     uintptr with uintptr fields equal go run, the uintptr with a pointer-holding T is refused by name.
     2026-12-26 (H, claude/h-i64-pointer-out-argument): the argument is now the variable's box, whose number is the token
     NativeStructMarshal.CallDeep resolves (converter markSystemCallPointers), where unsafe.Pointer.FromBox gave the address of
     the .NET reference. Row WindowsPointerOutArgument, TestSyscallPointerArgumentIsItsBox. The second case above is measured there.
     2026-12-27 (H, claude/h-i64-foreign-struct-fields): the pointer fields, by cgo's marker and accessors (converter
     foreignStructs.go). Row WindowsForeignStructFields, TestAStructASystemCallAllocatesIsMarked; wincred v1.2.3 builds, and
     Get of an entry that does not exist equals go run. -->

## <a id="unsafe-slice-outside-a-slice-or-array-of-its-element-type-is-refused-for-some-elements"></a>`unsafe.Slice` outside a slice or array of its element type is refused for some elements {#unsafe-slice-outside-a-slice-or-array-of-its-element-type-is-refused-for-some-elements}

`unsafe.Slice(p, n)` with `n` above zero panics by name in six cases. Go returns a slice that shares the memory.
- `n` passes the end of the array or variable `p` points into: `length 6 passes the end of the Go array or variable
  ptr points into`. The case Go allows is an array of arrays, `var m [3][2]int32; unsafe.Slice(&m[0][0], 6)`: Go lays
  the rows end to end, and go2cs keeps each inner array in storage of its own. A `[][8]byte` read as `uint64` elements is
  the same: one element shares the storage, and two are refused. Workaround: declare the storage flat, `var m [6]int32`,
  or take one slice for each row, `m[i][:]`. A pointer made from a number, `(*byte)(unsafe.Pointer(p))` with `p` a
  `uintptr`, is not refused: Go checks no length, and C code converted to Go views memory to the end of a page to find a
  string's end. The slice is then the memory from there on. With `p` the number of `&m[0][0]`, the elements past the first
  row are **not** `m`'s: they are the runtime's own record of the next object. **A write there damages the heap, in
  silence**, and the program may die later, at a garbage collection. Go's own rules do not allow a `uintptr` kept in a
  variable to be converted back, and `go vet` reports it (`possible misuse of unsafe.Pointer`). Workaround: one flat array,
  or `unsafe.Slice(&m[i][0], n)` with `n` no longer than a row, for each row.
- The element holds a pointer (a pointer, a string, a struct with a pointer field): `elements that hold references
  are viewed only in a Go slice or array of T here, and ptr points into none`. It is reached from a variable or a
  field, `x := &n; s := unsafe.Slice(&x, 1)` or `unsafe.Slice(&st.p, 1)`, and from elements of another type: when
  either element type is itself a pointer or a func (a `[]PT` with `type PT *int` read as `*int` elements, a `[]*int`
  read as `struct{ P *int }` elements), when the view's element type is an array, when one named interface type is read
  as another, or when the two do not hold the same fields in the same places (a `[]string` read as
  `struct{ p unsafe.Pointer; n int }`, or a struct that nests another read as the flat struct with the same fields).
- The element holds a pointer, and `p` was made from a number: for `ptrs` a `[]*int`, `p := uintptr(unsafe.Pointer(&ptrs[0]))`
  and then `unsafe.Slice((**int)(unsafe.Pointer(p)), 3)` panics with `a Go value that holds pointers has no fixed address
  here, so its uintptr cannot be converted back`. Workaround: keep the `unsafe.Pointer`, or `unsafe.Slice(&ptrs[0], 3)`.
- The element is an array, even one that holds no pointer: `var a [2]int; unsafe.Slice(&a, 1)` panics with
  `elements that are arrays are viewed only in a Go slice or array of [?]int here` (go2cs names an array type without
  its length).
- `p` views the bytes of a value that holds a reference: `ptr names Go storage that no slice can share here`. A struct
  with a string, a slice or a pointer, and a pointer variable itself, are such values, and so is **a struct with an array
  field**, a common shape for a hash key (`struct{ a uint64; b uint32; c uint16; d [2]byte }`), that go2cs does not hold
  inline. It holds the array inline, and the bytes read and write as in Go, when both are true: the struct's own package
  converts that struct type, by a cast such as `(*byte)(unsafe.Pointer(&k))` with `k` of the type, and nothing in the
  package uses the array field but by index, `len` and `range`. A cast inside a generic function, `unsafe.Pointer(p)` with
  `p` a `*T`, names no struct type and does not count. Passing the field whole (`f(k.d)`), slicing it (`k.d[:]`) or taking
  its address keeps the array outside the struct, and the conversion then warns with `GO2CS2009`, naming the use.
  Workaround: write the fields into a `[N]byte` or a slice, with `encoding/binary`'s
  `binary.LittleEndian.PutUint64` and its kin or `binary.Append` and `copy` for the array.
- `p` is a number field of a struct that also holds a pointer, a string, a slice or a map, and `n` passes the end of that
  **one field**: `length 8 passes the end of the field ptr points into`. The field's own bytes are shared as in Go,
  `unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)), 4)` with `seq` a `uint32`. A run over two fields is refused, because .NET
  may lay out such a struct in another order. A struct of numbers inside it, `w.in`, is viewed whole, from any of its fields.
  Through an embedded struct that is so when its name is written out: `unsafe.Slice(&e.inner.A, 2)` works, and
  `unsafe.Slice(&e.A, 2)` ends with `A`.
  Workaround: one slice for each field.
A slice or array of the element's own type works as in Go: `unsafe.Slice(&s[0], len(s))` over a `[]*int` shares the
elements. So do elements of another type of the same size outside the cases above, a `[]Named` over a `[]string` with
`type Named struct{ S string }`, and so does one variable or one field of a type that holds no pointer, in a struct
that holds none: `unsafe.Slice(&k, 1)` for an `int k` and `unsafe.Slice(&st.b, 1)` for `st := pair{1, 2}` share it, and
`&s[0]` and `unsafe.SliceData(s)` are `&k` and `&st.b`. So do the elements of an array reached by a cast,
`unsafe.Slice((*byte)(unsafe.Pointer(&a)), len(a))`, and the bytes of a slice's elements, an array or a variable that
holds no pointer. Any `unsafe.Slice(p, 0)` is Go's empty slice. Where a case names no workaround: keep such values in a
slice, `xs := []*int{&n}` and `unsafe.Slice(&xs[0], 1)`, or convert the elements one at a time,
`(*int)(s[i])`.
<!-- 2026-12-17/18, claude/r-defined-ptr-struct (COORD 165611Z / 173441Z / 005734Z, the A-reviewer's RD6 "slice view" and
     single-variable probes): at aa2ae8173b the other-type read panicked by name ("dereference of a managed pointer with
     no address"); at 5d3f9c0b92, where a defined pointer type became a struct over its box, unsafe.Slice's fallback built
     a span over reference-bearing elements and the CLR's ArgumentException ("Only value types without pointers or
     references are supported") ended the program, which no recover reaches. Fold 1 refused the shape by name; fold 2
     names the single-variable shapes in the text and here (a box holds a managed value inline, with no array to alias),
     makes n == 0 Go's empty slice for every element type, and aliases one variable of a reference-free type through its
     box's pinnable one-element slot, which had read a snapshot (`unsafe.Slice(&k, 1)`; s[0] = 9 left k at 7). Pinned by
     PointerWordViewTests .AnUnsafeSliceOverReferenceElementsOfAnotherTypeIsRefusedByName and the row's "slice of a
     variable" and "slice of a pointer, n 0" arms, each red with its code removed.
     2026-12-18, claude/r-unsafe-slice-field (COORD 063714Z, the A-reviewer's close-check SF1, NOTE 4 and NIT 2): one
     field of a reference-free struct still read a snapshot (st := pair{1, 2}; s := unsafe.Slice(&st.b, 1); s[0] = 9 left
     st.b at 2), a field of a struct that holds a pointer read one too (h.k stayed 1), and the variable's slice element was
     a pointer of its own, so &s[0] == &k and unsafe.SliceData(s) == &k read false. One element of a reference-free type
     whose storage can be held still is now viewed where it lies (the uintptr conversion's pin), the slice keeps its pointer
     as its root, and the element mint answers that pointer at its address (NativeSliceAnchors.SourceAt); a field of a
     struct that holds references, whose storage cannot be held still, is refused by name. An array element was refused
     with the "hold references" text; it now says arrays (a go2cs array is a value over storage of its own, so a slice
     beside the variable would share its elements and not the variable). The heading was renamed with the entry; no link
     named the old anchor. Pinned by GolibTests UnsafeSliceOneElementTests (all four red at 99cfd8774c) and the row's
     "slice of a field" arms. -->
<!-- 2026-12-21, i9 Note A seat (claude/i9-unsafe-slice-alias), COORD's ruling 2026-12-20 ("alias, not refuse"): a
     same-size cast of an element now shares the array where golib's layout rule admits the pair and both element
     types are value types (ReinterpretWindow), so `[]Named` over `[]string` stopped panicking and the "elements of
     another type" line narrowed to the pairs still refused. PT read as `**int` keeps the refusal, because a
     value-type array cannot be read as a reference-typed one; PointerWordViewTests still pins it. -->
<!-- 2026-12-21, the A-reviewer's close-check of claude/i9-unsafe-slice-alias-followups at 80c5848b5c, each shape against
     go run (go1.26.12) three times: `[]MM` read as map[string]int, `[]MC` as chan int and `[]any` as `[]ME`, each both
     ways, run as in Go, so maps, channels and `any` left the refused list. Pointers and funcs both ways, an array as the
     view's element type, one named interface read as another, and `[]Wrap` (Wrap{Inner Pair}) read as Twin panic by name.
     The silent sentence: `[][8]byte` read as uint64 and `[]Arr4` as uint32 lose the write, the same before that change.
     2026-12-22, claude/g-unsafe-slice-array-pointer: that sentence is retired. The copy is gone; one element shares the
     array's storage and more are refused, as is any length past the storage (`unsafe.Slice(&m[0][0], 6)` over a
     [3][2]int32 read other objects). Pinned by GolibTests UnsafeSliceArrayPointerTests.
     2026-12-22, claude/g-array-pointer-identity (the account-A reviewer's shape, COORD's ask): the bytes of a value that
     holds a reference. Measured with two converted probes on windows/amd64 at 684516f25b: the struct above is refused when
     the package slices `k.d`, with GO2CS2009 at the conversion, and reads as go run does when nothing does; a struct with a
     string and a pointer variable are refused; both rewrites equal Go. -->

<a id="the-packages-do-not-ship-linux-arm64"></a>

Tracked in [#101](https://github.com/ritchiecarroll/go2cs/issues/101).

## <a id="some-widely-used-modules-do-not-convert-yet"></a>goccy/go-json does not convert, nor does what imports it {#some-widely-used-modules-do-not-convert-yet}

**Symptom.** Converting one of the modules below, or a program that imports a listed package, ends with exit code 1.
The run names each refused package, and each converted package that imports one and so will not build. Every other
package is still converted. go-json stays refused: it is written against the layout of Go's own runtime. A program can use
`encoding/json` [in its place](#go-json-replacement).

| Module | What is refused | Code |
|:--|:--|:--|
| `github.com/goccy/go-json` | `internal/decoder` (after 1.26.12.2 `internal/encoder`), so the root package does not build, nor what imports it, such as `yq`'s `pkg/yqlib`: see the replacement below | `GO2CS2027`, after 1.26.12.2 `GO2CS2031` |
| `github.com/Azure/azure-sdk-for-go/sdk/storage/azblob` from v1.8.1 on | go-json, which it imports through `github.com/apache/arrow-go`, so the Azure Blob client does not build, nor what imports it, such as `restic`: see below | `GO2CS2027`, after 1.26.12.2 `GO2CS2031` |

**Cause.** `GO2CS2027` is a write through an unsafe pointer that would not reach the variable
([diagnostic codes](DiagnosticCodes.md)): go-json's decoder stores a decoded map into its variable that way. After 1.26.12.2 that store converts, and
go-json is refused by its name, with `GO2CS2031`, for what cannot be served: its encoder copies the values of a map as bytes into a
`[]byte` and reads them back as strings, pointers and interfaces, and .NET allows no reference in an array of bytes.

**What to do.** There is no switch that turns these refusals into warnings. A program that imports none of these
packages is not affected.

<a id="go-json-replacement"></a>

**go-json.** A program can take a replacement of one file, and it then uses `encoding/json`: the calls are go-json's, and what
go-json adds to `encoding/json` is not there, its speed above all. Put
[`json.go`](assets/go-json/json.go) and
[`go.mod`](assets/go-json/go.mod) into a folder `go-json` of your project, run
`go mod edit -replace github.com/goccy/go-json=./go-json` and `go mod tidy`, and convert again. What differs:

- `UnorderedMap` and `DecodeNoCopyString` are accepted and change nothing: a map is written with its keys sorted, and a decoded
  string is a copy. The texts of errors are `encoding/json`'s.
- The functions with a `context.Context`, colors, field queries, paths, and the options `Colorize`, `Debug`, `DebugWith`, `DebugDOT`,
  `DisableNormalizeUTF8` and `DecodeFieldPriorityFirstWin` are not in the file. `go build` names each one that your program uses.

`yq` v4.55.1 with this replacement converts and builds, and 24 commands over YAML, JSON and other files print what they print in Go with
go-json itself.

After 1.26.12.2 the Azure Blob client v1.8.4 converts, builds and runs as in Go with the go-json replacement above.
With 1.26.12.2 or earlier, use v1.8.0, which does not import go-json: `go get github.com/Azure/azure-sdk-for-go/sdk/storage/azblob@v1.8.0`.
It converts and runs as in Go. If another module of yours requires a later one, Go keeps the later one.
<!-- 2026-12-25 (R): azblob v1.8.4 (the newest) and v1.8.0 converted with the packages of 90b6bccf64, windows/amd64: v1.8.4 97 of 98
     packages, go-json's internal/decoder refused; v1.8.0 49 of 49, and a program that uploads, lists, downloads and meets a 404
     over a transport of its own prints what go run prints. go list shows go-json for v1.8.1 and v1.8.4, not for v1.7.0 and v1.8.0.
     With 1.26.11.1 v1.8.0 does not build (CS1503).
     2026-12-27 (P2, issue 155), linux/amd64, packages of 1.26.12.1: azblob v1.8.4 with the go-json replacement converts and does not
     build: 337 errors, all in arrow-go v18.7.0's arrow/array (CS0310 and others on a constraint decimal.Num[T]), so the advice stays
     v1.8.0. With the seat of issue 143 (J426) it builds, and a program that creates a container, uploads, lists, downloads and streams
     through a server of its own prints what go run prints. yq v4.55.1 with it: 24 commands equal in Go with go-json v0.12.0, Go with the replacement, and C#. go-json's own later
     stops, read with the store cured: v0.12.0 marshaler.go, a func value made from a method's code address (CS1929); map_collect.go,
     the values as bytes; v0.10.6 converts, builds and panics in its initializer (rtype_Size, a linkname into reflect's *rtype). -->

**The MCP SDK, `golang-set/v2`, `xsync/v3` and `bun`** do not work with 1.26.12.2 and do in the release after it:
[the MCP SDK](#the-mcp-go-sdk-does-not-convert), [the three others](#golang-set-v2-and-the-mapof-of-xsync-v3-do-not-work).
<!-- 2026-12-25: golang-set/v2 v2.9.0 and bun by P4 (20261224T225704Z, linux/amd64, packages of 2321e1c467), golang-set/v2 v2.9.0 again and
     golang-set v1.8.0 by COORD on windows/amd64 with the converter of 1e78772c53. Neither built with 1.26.11.1. The cures are J241 and J242.
     2026-12-25 (P4): bun v1.3.0 without migrate, and xsync/v3 v3.5.1 alone (int, string, struct and interface keys), linux/amd64,
     packages of 1e78772c53 (51687992725) and 1.26.11.1: MapOf panics at its first use, the same in both.
     2026-12-26 (P2, issue 155): these three are cured and have an entry of their own among the older versions; go-sdk and go-json
     are open. -->

**`ginkgo`.** A small program of three specs over `github.com/onsi/ginkgo/v2` v2.40.1, one of them failing, reports what it reports in
Go.

**Modules that convert and build.** These converted in full and built on Linux:
`testify`, `google/uuid`, `cobra`, `golang.org/x/crypto`, `google.golang.org/protobuf`, `pkg/errors`, `logrus`,
`golang.org/x/net`, `google.golang.org/grpc`, `viper`, `gin`, `zap`, `yaml.v3`, `yaml.v2`, `client_golang`, `k8s.io/apimachinery`, `k8s.io/api`,
`golang.org/x/sync`, `godotenv`, `golang/protobuf`, `gorilla/mux`, `golang.org/x/sys`, `lib/pq`,
`gorilla/websocket`, `antlr4-go/antlr/v4` and `k8s.io/client-go`. Building is not the same as behaving like Go: the modules whose own tests are verified are in
[Validated Modules](ValidatedModules.md).

**Modules that need care.** `golang.org/x/net` and `golang.org/x/sys` build, but some of their own tests for socket
addresses, socket control messages and BPF filters do not pass yet. If your program uses those on Linux, compare what it
does with what Go does before you rely on it.
<!-- 2026-12-22 (P4, COORD order 2026-12-22T17:00:39Z, T39 docs seat). Refusals: P4's linux/amd64 -recurse readings at
     coord/t39-assembly f006e61039 (antlr v4.13.0, ginkgo v2.32.1, samber/lo and entgo.io/ent v0.14.6, the latest
     releases that day). Converts and builds: P5's hosted linux/amd64 table (2026-12-22T20:10:21Z), 4ed7b24529 and
     later, at testify v1.12.1, uuid v1.6.0, cobra v1.10.2, x/crypto v0.55.0, protobuf v1.36.12, errors v0.9.1,
     logrus v1.10.2, x/net v0.58.0, viper v1.21.0, gin v1.12.0, zap v1.28.0, yaml.v3 v3.0.1, client_golang v1.24.1,
     apimachinery v0.37.0, api v0.37.0, x/sync v0.22.0, godotenv v1.5.1, golang/protobuf v1.5.4, mux v1.8.1,
     x/sys v0.47.0, yaml.v2 v2.4.0, pq v1.12.3, websocket v1.5.3. client-go v0.37.0: P5 2026-12-22T21:09:16Z (386 of 386,
     run 51125141926). controller-runtime v0.24.1: P4 at f006e61039, 877 of 878 converted; of its own 73 packages only
     pkg/metrics/filters reaches antlr (go list -deps). apiserver v0.37.1: P4 at f006e61039, 1274 of 1275 converted,
     antlr the one refusal; 72 of its own 249 packages reach it, pkg/server and pkg/admission among them.
     Need care: P5 2026-12-22T20:56:13Z, x/net and x/sys rows left
     for the next release. Re-read at the closing commit before the release.
     2026-12-24, R, windows/amd64 at 01843f26a1: antlr v4.13.0 refused at five sites, all the pointer form; at 464c3f097c
     there were two more (lines 25 and 32 of its comparators file, an interface that meets the constraint only by its methods), which
     claude/r-jan-inline-constraint serves. A program on ent v0.14.6
     and atlas v0.36.2: 35 of 36 converted, dialect/sql refused for GO2CS2025 alone. schemahcl was refused at 464c3f097c
     (line 583 of its extension file, an interface that meets the constraint only by its methods) and converts since
     claude/r-jan-inline-constraint; with the two lines of spec.cs written out, a program that reads and writes a
     schemahcl document prints what Go prints.
     2026-12-24, P6, linux/amd64 -recurse at ee5622bd2f: go-sdk v1.9.1, 29 of 30 packages of a server and client converted;
     mcp/server.go 923, 1046, 1097 and 1116, the calls of paginateList. go-json v0.12.0, read in yq v4:
     internal/decoder/map.go 114, 156, 193 and 229. With the go-sdk refusal cured (claude/p6-phantom-constraint, after this
     release) its 30 packages build, and a server's AddTool panics in segmentio/encoding/json, which reads a
     reflect.Value's pointer through a struct of its own.
     2026-12-24, R, windows/amd64, on 4fa527aad2: dialect/sql builds (the CS0246 on TxжTx no longer occurs), and a program over its builders,
     its driver, a transaction and a scan prints what Go prints. schemahcl's CS1503 is cured by claude/r-ent (ForeignUnnamedStructMove);
     both entries went out.
     2026-12-27 (P2, issue 155), linux/amd64: go-sdk v1.9.1 with segmentio/encoding v0.5.4: a program of a server and a client over
     NewInMemoryTransports equals go run (30 packages), and one of about 80 calls of the JSON library's Marshal, Unmarshal and Decoder.
     2026-12-27 (P2, issue 155, COORD 20261227T192525Z): go-json's refusal is a limit and no longer an open issue, so the entry is
     go-json's, under its old id; the MCP SDK has an entry among the older versions, and the library's limit the next one. -->

## <a id="segmentio-json-panics-at-two-shapes-of-map"></a>segmentio/encoding's `json` panics when it reads a `map[string][]string`, and when it writes a struct of one map {#segmentio-json-panics-at-two-shapes-of-map}

**Symptom.** With `github.com/segmentio/encoding/json`:

- `Unmarshal` into a `map[string][]string`, or into a struct with a field of that type, panics with `go2cs: reflect.NewAt: a pointer to
  json.slice read as *[]interface {}: the two types have no one representation in managed storage`.
- `Marshal` of a struct whose only field is a map, `struct{ D map[string]string }`, panics with `dereference of a managed pointer with
  no address`, also where the struct lies in another of one field. With a second field, or given by its address, `Marshal(&v)`, it is
  written as in Go.

The MCP SDK reads the arguments of a tool with this library, so a call of a tool whose input type has a `map[string][]string` panics.

**Cause.** The library fills the list as strings and then reads it as a `[]any`, a slip of its own that does no harm in Go. .NET keeps
a list of strings and a list of interfaces apart. In Go a struct of one map is one word, the map's, and the library reads
it as that.

**Workaround.** For the list, use a type of your own, `type Names []string` and `map[string]Names`, or `encoding/json`. For the
struct, give `Marshal` its address.
<!-- 2026-12-27 (P2, issue 155), linux/amd64, segmentio/encoding v0.5.4, against go run: about 80 calls of Marshal, Unmarshal and
     Decoder, then 28 over maps in structs of one field. The library's sliceStringType is reflect.TypeOf([]any(nil)). go-sdk
     v1.9.1 decodes a tool's input type with it (mcp/server.go 435); it writes with encoding/json, and jsonschema-go reads a
     schema with encoding/json. -->

## <a id="converting-modernc-sqlite-for-windows-needs-a-seed-for-libcs-largeinteger"></a>Converting modernc sqlite for Windows needs a seed for libc's `largeInteger` {#converting-modernc-sqlite-for-windows-needs-a-seed-for-libcs-largeinteger}

A converted `modernc.org/sqlite` program on Windows panics the first time it opens a database in WAL mode when
libc was converted without a seed for its `largeInteger` type. A `-recurse` conversion of the
sqlite module seeds libc by itself. With go2cs 1.26.11.1 or earlier, and for a libc converted on its own, the conversion needs
`"-inline-arrays=modernc.org/libc#largeInteger"`. The panic names both delegate types:

```text
panic: go2cs: func cookie 0x... holds a
  System.Func<ж<libc_package+TLS>, uintptr, libc_package+largeIntegerᴛ1, uintptr, UInt32, Int32>,
  which cannot be read as
  System.Func<ж<libc_package+TLS>, uintptr, sqlite.lib.sqlite3_package+TLARGE_INTEGERᴛ1, uintptr, UInt32, Int32>
```

Go calls sqlite's `TLARGE_INTEGER` and libc's `largeInteger` one type. sqlite converts its spelling whole through
`unsafe.Pointer`, so it holds that struct's arrays inline. libc never does, so without the seed its spelling keeps
golib's `array<T>`, and the two are different C# types. A function word that libc builds over its own type is
then called through sqlite's type, and the call fails. The seed makes libc lay the type out as sqlite does, so both
packages share one lift. A database that is never opened in WAL mode does not reach the call.

**To avoid it**, convert the sqlite module and libc together (`-recurse`). That is enough:
the run seeds libc's `largeInteger` because sqlite admits the same struct, and emits what the flag emits. With go2cs
1.26.11.1 or earlier, also pass `"-inline-arrays=modernc.org/libc#largeInteger"`; the same value is harmless on other targets,
where libc declares no `largeInteger`. A libc converted on its own (as a separate package) is seeded by neither
route, so it needs the flag on every release, or sqlite on Windows hits the panic again when built against it.

On Linux, an old libc stops a program at its start. `github.com/glebarez/sqlite` v1.11.0, a driver for gorm, asks for
`modernc.org/sqlite` v1.23.1 and `modernc.org/libc` v1.22.5. That program converts and builds, and then panics in libc's
own start, before `main`: `cannot read native memory as struct { F_flags int32; ...`. Run `go get modernc.org/sqlite@latest`
in the module before you convert it: with v1.64.0, and the libc v1.80.1 it brings, the program gives Go's output.
<!-- 2026-12-24 (P5), linux/amd64, converter and sources of 2321e1c467: a gorm v1.31.2 program (migrate, create, query, update,
     delete, a transaction) with the driver above. libc v1.22.5 libc_linux.go newFile lays its FILE struct, whose padding
     fields are arrays, over memory from its own allocator: exit 2, no output. Raised to sqlite v1.64.0: 21 lines equal to Go,
     exit 0. Windows and macOS were not run. go2cs 1.26.11.1 does not build the first form. -->
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the -recurse importer seed landed in train 2
     (claude/c2-recurse-importer-seed, merge 00b0dc37dd). Its rule: docs/ConversionStrategies-Reference/slices-and-arrays.md,
     "A struct read from native memory holds its arrays inline, and seeds make two packages agree" (a package converted
     on its own is not seeded by its future importers). Its census, the BOARD row of 2026-11-17 (C2, ruling C item 3):
     windows/amd64 derives 1 seed, libc#largeInteger, and recovers "the flag's, line for line". The text before this
     pass said the flag was always needed, which is 1.26.11.1's state (no inlineArrayImporterSeed.go at the tag). -->

<!-- Source: COORD ruling C, 2026-11-17 12:14Z (C2, claude/c2-c-inline-seed). G's windows WAL read at 6bcc05d11f
     (mailbox 01d7b332fe): delete pass equal to Go, WAL pass panics at _winHandleSeek <- _winHandleTruncate <-
     _winLockSharedMemory <- _winShmMap with the message above; it was ruling A's known limit. Census at bd2a09c423:
     sqlite/lib <- libc largeIntegerᴛ1 need=true have=false (valueclone record), so sqlite/lib kept its own lift.
     The seed's end-to-end arm is TestAdmittedUnionByValueCrossingWithTheSeedReadsAsGo (libc's union verbatim). -->

## <a id="a-program-built-on-a-mac-and-run-elsewhere-can-empty-files"></a>A program built on a Mac and run on Linux or Windows, or the other way round, can empty files {#a-program-built-on-a-mac-and-run-elsewhere-can-empty-files}

**Symptom.** You build a program on macOS without naming a platform, copy the output to Linux and run it there with
`dotnet app.dll`. It starts, with no warning, but opens files in another way than the code says. A file that exists loses its content.
On Linux, a program built on macOS does this:

| The flags of `os.OpenFile` | What happens |
|---|---|
| `os.O_RDWR` or `os.O_WRONLY` with `os.O_CREATE`, the file exists | the file is **emptied** |
| the same with `os.O_APPEND`, as for a log | the file is **emptied**, and then written |
| `os.O_APPEND` without `os.O_CREATE` | the new text **overwrites** the start of the file |
| `os.O_CREATE`, the file does not exist | error: no such file or directory |
| `os.O_CREATE` with `os.O_EXCL`, the file exists | no error, and the file is **emptied** |

`os.Create`, `os.ReadFile` and `os.WriteFile` are right, because the library itself opens the file there.

**Which platforms.**

| Built on, or for | Run on | Files |
|---|---|---|
| macOS | Linux or Windows | wrong |
| Linux or Windows | macOS | wrong: there `os.O_APPEND` empties a file |
| Windows | Linux, and the other way round | right, but for `os.O_SYNC` |
| one system | the same system with another processor (`linux-x64` and `linux-arm64`) | right |

A C# project of your own that uses `go.os` has the same fault as a converted program.

**Cause.** C# copies the value of a constant into the program when it compiles it, and these constants of `os` have other values on
macOS: `os.O_CREATE` is 512 there, which Linux and Windows read as `os.O_TRUNC`. The five are `O_APPEND`, `O_CREATE`, `O_EXCL`,
`O_SYNC` and `O_TRUNC`. At run time .NET loads the right `go.*` packages for the system, but the program keeps the values it was
built with. A constant that your module computes from Go's keeps its value too, `const flags = syscall.O_CREAT | syscall.O_EXCL`
for one. `runtime.GOOS` is not affected, nor are the names of `syscall`: they are no constants in C# and are read when the program runs.

**Workaround.** Build or publish for the system the program will run on: `dotnet build -r linux-x64`, or
`dotnet publish -r linux-x64`. A module that go2cs converted has to be converted for that system first, `go2cs -platforms linux/amd64`,
because the conversion also chooses the files your module has for one system, `store_linux.go` or `store_darwin.go`. The other
names are `win-x64` with `windows/amd64`, `linux-arm64` with `linux/arm64`, and `osx-x64` and `osx-arm64` with `darwin/amd64` and
`darwin/arm64`.

Tracked in [#64](https://github.com/ritchiecarroll/go2cs/issues/64).
<!-- 2026-12-27 (C5): the first table and the rows of Windows and linux-arm64 were measured on linux-x64 with go.* 1.26.12.1 from
     nuget.org: one program, compiled against each platform's build of the packages (-p:GoCompileRuntimeIdentifier=osx-arm64,
     win-x64, linux-arm64, linux-x64) and run there. A build on a Mac was not used. Runs on macOS and on Windows were not measured:
     their rows are read from the values in src/core/os/<system>/file.cs and src/core/syscall (1024, O_APPEND of Linux and
     Windows, is O_TRUNC on macOS). O_SYNC is 4096 on Windows and 1052672 on Linux. 1.26.11.1 has the same constants (read, not
     run). The other public constants of the library with a value by platform: none, counted over src/core. -->

## Platforms the packages do not ship

The go.* packages ship `win-x64`, `linux-x64`, `linux-arm64`, `osx-x64` and `osx-arm64`. A package
whose code differs by platform carries one folder per platform under `runtimes/`, and a platform without one gets
the Windows build in `lib/`. A build resolves its platform the way .NET does at run time, so `linux-musl-x64`
(Alpine) uses the `linux-x64` folder. For a platform that resolves to no folder, the build reports it:
- **`GO2CS3003`, an error**, on another operating system, or on Linux with another architecture: linux-riscv64 would
  run the Windows build, and the `linux-x64` build makes x64 system calls. The message names the platform and the
  first package without a folder for it.
- **`GO2CS3004`, a warning**, on a Windows platform the packages do not ship (`win-arm64`): the Windows build is
  that operating system's, so the program runs. What Go decides by architecture when the package was converted
  follows `amd64`.

A cross-build for a shipped platform from an unshipped host is not affected: it names its platform with
`-r <rid>` (`RuntimeIdentifier`), and that platform has its folder.

**To avoid it**, build for one of the five shipped platforms. A build that only needs to compile, and knowingly wants
the Windows build (a test harness that never runs the program, say), passes `-p:GoAllowReferenceFlavor=true`. The
program then runs the Windows build wherever it runs. The property counts only on the command line: set in a
project file it changes nothing, so a library cannot switch the check off for the projects that build it.

A portable app built on a shipped platform and then RUN on another one is out of the build's sight. At start-up
it prints a warning on standard error instead: for another operating system, and for the Linux build on another
architecture (`linux-x64` run on `linux-arm64`).

**Name the platform (`-r <rid>`) when the program will run on another operating system**, even when both are shipped:
[a program built on a Mac and run elsewhere can empty files](#a-program-built-on-a-mac-and-run-elsewhere-can-empty-files).

<!-- Source: DESIGN-linux-arm64-flavour.md section 0 (lane G, claude/g-la64-design 7831a23193), SEAT 0, cut by C2 as
     claude/c2-la64-seat0 on master 0c553534df, with REVIEW-linux-arm64-flavour.md F4 folded in (COORD ruling R2,
     2026-11-09: its own target, RID-split by runtimes/ presence, RID-graph aware, win-arm64 a warning, the run-time
     architecture check). Mechanism: src/core/golib/buildTransitive/go.lib.targets, GoRefuseUnshippedRid, over
     _GoResolveRidFlavors (a breadth-first walk of $(RuntimeIdentifierGraphPath); measured: linux-musl-x64 imports
     linux-musl and linux-x64, win-arm64 imports only win, in SDK 10.0.403's PortableRuntimeIdentifierGraph.json).
     Gate: src/tests/PackageTests/RidCompileAsset/test-rid-compile-asset.ps1, read red-first against go.* 1.26.10.3 on
     2026-11-09: against master's go.lib.targets the UNSHIPPED, swap-off, project-file opt-out, ALPINE and WIN-ARM64
     arms fail (the linux-arm64 build BUILT against lib/; the Alpine build failed CS0426 against lib/); with the change
     all ten arms pass, and each of the swap-off and project-file arms fails alone against a copy mutated in that one
     respect. The run-time check is GoHostOfRecord.Describe (src/core/golib/GoHostOfRecord.cs), called through
     Verify(GOOS, GOARCH) from src/core/runtime/hostofrecord_impl.cs, gated by src/tests/GolibTests/HostOfRecordTests.cs
     (red first: the linux/amd64-on-arm64 case failed before the architecture check). The linux-arm64 flavour itself
     is the design's seat S6, which turns the error into a no-op for that platform. -->
<!-- Amended 2026-11-10 (P2, seat S6 of DESIGN-linux-arm64-flavour.md, COORD ruling): the packages ship linux-arm64
     (push-nuget.ps1 builds the linux/arm64 flavour by its GOOS/GOARCH pair, branch claude/p2-la64-s6-packaging), so
     the heading, which named linux-arm64 as unshipped, became "Platforms the packages do not ship", and GO2CS3003's
     example moved to linux-riscv64, as S0's gate did. The old anchor is kept as an explicit id: go.lib.targets in the
     packages already published links to it. -->
<!-- The portable-build paragraph: C2, 2026-12-23, on 35cdde844d (COORD's question: does cobra's start-up crash wait in
     the go.* packages?). The crash does not: no go.* package declares the initializer. The constants do: they are C#
     `const`, so the compiler copies the value. Measured with one C# program over go.os, compiled for each platform with
     -p:GoCompileRuntimeIdentifier and run on linux-x64: O_CREATE 64 (linux), 64 (windows), 512 (darwin); O_TRUNC 512,
     512, 1024; O_APPEND 1024, 1024, 8; O_SYNC 1052672, 4096, 128. runtime.GOOS, os.PathSeparator and os.DevNull read
     linux in all three; nothing was printed on standard error. -->

## <a id="on-linux-arm64-15-standard-library-members-throw-when-called"></a>On arm64, a few standard-library members throw when called {#on-linux-arm64-15-standard-library-members-throw-when-called}

The arm64 builds of the standard library, linux-arm64 and osx-arm64, have a few members that Go
implements in arm64 assembly and that have no managed body yet, so each throws when called: `getisar0` and `getpfr0`
in `internal/cpu`; `getisar0`, `getisar1`, `getpfr0` and `getzfr0` in `vendor/golang.org/x/sys/cpu`; `load_g`,
`save_g`, `spillArgs`, `unspillArgs`, `asmcgocall_no_g`, `emptyfunc`, `panicBounds` and `panicExtend` in `runtime`;
and `rawVforkSyscall` in `syscall`. Most of them exist only in the arm64 builds; the rest are routines that the other
builds also leave without a body. On osx-arm64 the list is the same less `rawVforkSyscall`, which only linux has, plus
`getMIDR` in `internal/cpu`, which only linux calls.
<!-- 2026-11-29 (visitor docs audit, the arm64 entry): since D6 the shared arm64 folders (internal/cpu/arm64,
     vendor/golang.org/x/sys/cpu/arm64, runtime/arm64) compile into the darwin/arm64 flavour too, read at 3d30de24b9;
     rawVforkSyscall is in syscall/linux-arm64 only. The osx-arm64 list (less rawVforkSyscall, plus getMIDR) is P5's
     census, relayed by COORD 2026-11-29 194746Z (the audit's item (e)). -->
<!-- 2026-11-15 (P4, docs audit Q3): the heading and text no longer carry the census counts (15; nine and six), which
     no standing process re-measures; the explicit id keeps the old anchor, which published pages link. -->

**To avoid it**, do not call these members. All of them are internal to the standard library, so a program reaches
one only through a standard-library path; if yours does, report the call path.

Tracked in [#106](https://github.com/ritchiecarroll/go2cs/issues/106).
<!-- Added 2026-11-11 (P2, seat S6, COORD ruling Q2 of the S6 plan delta): the count and the names are the 15 stubbed
     rows of the complete linux-arm64 declaration table in docs/phase4/DATA-la64-s3-census.md ("Amendment, 2026-11-10",
     57 declarations, 42 bodied, 15 stubbed), re-read at master 50dd9a065c by G (docs/phase4/DATA-la64-s7-bank-plan.md
     section 9.2 on claude/g-la64-s7-e1, member for member). Six of the 15 are each architecture's own assembly and are
     stubbed at linux/amd64 too; nine exist only at linux/arm64. -->

## On macOS, a `go` statement past the system's thread limit ends the program

By default each goroutine is an operating-system thread, and macOS caps how many threads one process may run. When a
program already has nearly that many goroutines alive, the next `go` statement throws
`System.OutOfMemoryException`, and the program ends unless something catches it. On the macOS 15 machines measured
the limit was about 2,000 goroutines on Apple silicon and about 3,000 on Intel; a Mac's own limit is the
`kern.num_taskthreads` setting.

**To avoid it**, bound how many goroutines are alive at once, with a worker pool for example.
[Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go) has the details, under
*Goroutines are operating-system threads*. [Async twins](AsyncTwins.md), experimental and opt-in, lift the limit
for goroutines that wait in twinned code.

Tracked in [#165](https://github.com/ritchiecarroll/go2cs/issues/165).
<!-- Source: C1's run 42497561630 (claude/c1-darwin-threadcap a85e0cf11), on GitHub-hosted macOS runners: osx-arm64
     (macOS 15.8.2, kern.num_taskthreads 2048, first failure at 2,027 live goroutines) and osx-x64 (macOS 15.7.9, 3072,
     first failure at 3,051). The figures and their provenance sit beside the Limitations bullet. -->

## On Linux, a program with more than about 16,000 goroutines alive ends

By default each goroutine is an operating-system thread, and on Linux each .NET thread uses about four of the process's memory
mappings. Linux caps the mappings at the `vm.max_map_count` setting, 65,530 by default. When a program has about
16,000 goroutines alive (measured on `linux-x64`, Ubuntu 22.04 under WSL, at the default setting), the next `go` statement fails with `Fatal error. Failed to create RW mapping for RX memory`,
and the program ends; nothing can catch it. A Go goroutine is not a thread, so the limit does not apply to Go itself.

**To avoid it**, bound how many goroutines are alive at once, with a worker pool for example. Two settings may raise
the limit, but neither has been measured: `DOTNET_EnableWriteXorExecute=0` in the environment, which should cut the
mappings each thread uses, and a larger `vm.max_map_count` on the machine.

**Under [async twins](AsyncTwins.md)** (experimental: build with twins and run with `GO2CS_MN=1`), a goroutine parked in a twin holds no
thread, so the limit counts only the goroutines blocked in calls the twins do not cover: a `sync.RWMutex`, a
Lock reached through a `sync.Locker` interface (as when a `sync.Cond` wakes), a cgo or system call
([the list](AsyncTwins.md#waits-that-hold-a-thread)). About 16,000 of those blocked
at once end the program the same way (`PAL_SEHException`, then an abort); the same bound avoids it.

Tracked in [#165](https://github.com/ritchiecarroll/go2cs/issues/165).
<!-- Source (the M:N sentence): G's s_p convoy row, 2026-11-22, docs/phase4/DESIGN-mn-convoy.md section 7.
     MnBlockReturn (n goroutines blocked on one sync.WaitGroup), linux flavour, Ubuntu 22.04 under WSL, default
     vm.max_map_count 65530: n=20,000 aborted (PAL_SEHException, SIGABRT); a live n=10,000 run peaked at 40,427
     mappings with 9,985 threads (about 4 per thread), so the limit falls near 16,000. -->
<!-- Source: lane R's M:N R6 run, 2026-11-09, at master 0bbe3ab6e5: ParkStorm (DESIGN-mn-scheduler-sizing.md Appendix A),
     20,000 goroutines, linux flavour, Release, on R-WSL (Ubuntu 22.04, kernel 6.18, vm.max_map_count 65530). All six
     runs (bounded reserve 16 MiB and 1 MiB, three each) aborted at 16,226-16,229 threads. The record is the dated O1
     amendment in docs/phase4/DESIGN-mn-scheduler.md. -->

## <a id="on-linux-readv-and-writev-over-an-array-of-iovec-give-bad-address"></a>On Linux, `readv` and `writev` over an array of `syscall.Iovec` give `bad address` {#on-linux-readv-and-writev-over-an-array-of-iovec-give-bad-address}

**Symptom.** With `in := [2]syscall.Iovec{…}`,
`syscall.Syscall(syscall.SYS_READV, fd, uintptr(unsafe.Pointer(&in)), 2)` returns -1 and `bad address` (`EFAULT`), where Go reads
the bytes. `SYS_WRITEV` does the same. It takes the address of a whole array whose elements are structs with pointers. A slice of
them is right, and so are an array with no pointer in it and a struct that holds the elements.

**Workaround.** Give the address of the first element: `unsafe.Pointer(&in[0])`.

Tracked in [#192](https://github.com/ritchiecarroll/go2cs/issues/192).
<!-- 2026-12-27 (C5), beside go1.26.12 on linux/amd64 with the published 1.26.12.1: readv and writev over &in of a [2]syscall.Iovec
     fail, over &in[0] of a slice both are right. The other two right forms are the issue's words. -->

## <a id="on-linux-reading-a-socket-address-through-golang-org-x-sys-panics"></a>On Linux, reading a socket address through golang.org/x/sys panics {#on-linux-reading-a-socket-address-through-golang-org-x-sys-panics}

A call of `golang.org/x/sys/unix` that returns a socket address, `Getsockname`, `Getpeername`, `Accept`, `Recvfrom` and
`RecvmsgBuffers` among them, ends with this panic when the address is an IPv4, an IPv6 or a Unix one:

> `reflect: field RawSockaddr.Data is a Go array held inline (go.arrays); reflection does not read or address it`

With the `go.*` packages of 1.26.12.2 the panic reads `runtime error: invalid memory address or nil pointer dereference`.

So does a read of one UDP message through `golang.org/x/net`: `ReadFrom` on `ipv4.PacketConn` and `ipv6.PacketConn`.

The package reads the kernel's bytes as one struct type after another, by the address family, and go2cs keeps the arrays of
those struct types outside the struct. The converter warns with `GO2CS2009` when it converts the package. Calls that only
send an address (`Bind`, `Connect`, `Sendto`, `SendmsgBuffers`) work, and so does the whole `net` package.

**To avoid it:**

- with `golang.org/x/net`, read with `ReadBatch` and a list of one message. It works, address included;
- with `golang.org/x/sys/unix`, call the function of the same name in the standard library's `syscall` package.
  `RecvmsgBuffers` is `syscall.Recvmsg` there, with one buffer.

Tracked in [#100](https://github.com/ritchiecarroll/go2cs/issues/100).
<!-- 2026-12-22, P5: a converted program over x/sys v0.51.0 on linux/amd64 at 8739421969, IPv4 and Unix sockets, each call
     against go run; the same program over the syscall package equals Go. The ReadFrom rows are x/net v0.58.0's own tests
     (internal/socket TestUDP/Message, ipv6 TestPacketConnConcurrentReadWriteUnicast/UDP/ToFrom); its Messages rows pass.
     IPv6 by the same code path, not run (no IPv6 on the box). Cause: anyToSockaddr's (*RawSockaddrInet4)(unsafe.Pointer(rsa)),
     where RawSockaddr is admitted inline and RawSockaddrInet4 is not (its Addr is sliced and copied whole), so the view goes
     through GoReflect's interior walk. The cure is inline storage for arrays used that way. 2026-12-27 (P6): that cure was
     written (claude/p6-i57-inline-arrays, 00be36b86b) and taken out of 1.26.12.2, because another package's kept pointer to
     such an array, `p := &h.Addr; p[1] = 9`, stopped by name. x/sys v0.40.0 Getsockname at the union: the nil text. -->

## <a id="signals-that-net-keeps-do-not-reach-the-program"></a>SIGSEGV, SIGBUS, SIGFPE, SIGILL and SIGTRAP sent by another program do not reach a converted one {#signals-that-net-keeps-do-not-reach-the-program}

**Symptom.** `kill -SEGV` on a Go program prints its goroutines and ends it with status 2, and `signal.Notify(c, syscall.SIGSEGV)`
delivers the signal instead. A converted program does neither: the first SIGSEGV, SIGBUS, SIGFPE or SIGILL does nothing, the
second one ends it, and SIGTRAP ends it at once with an abort of .NET. A nil dereference or a division by zero in the program itself is not
affected: it panics as in Go.

**Cause.** .NET handles these signals for the faults of the code it runs.

Every other signal works as in Go, but for the real-time signal 34 on Linux, which .NET uses itself, and for one
case: a program that was started with SIGABRT ignored, as after `trap '' ABRT` in a shell, is ended by that signal, where Go
prints its goroutines and ends with status 2. **With go2cs 1.26.12.2 or earlier** SIGABRT is
like these five, and SIGALRM, SIGIO, SIGURG, SIGXCPU, SIGXFSZ, SIGVTALRM, SIGSYS, SIGPIPE, SIGEMT on macOS, and the real-time signals on Linux are not delivered
to `signal.Notify`, and those that end a program by default end this one, where Go ignores them. Re-convert with a later go2cs and
build with its packages.

**To avoid it**, send the program a signal it can receive, such as SIGTERM, SIGQUIT or SIGUSR1.
<!-- 2026-12-26 (P1, claude/p1-jan-inherited-signals): one program sends itself each signal from 1 to 64 in six states
     (nothing, Notify, Notify of all, Notify and Stop, Ignore, Ignore and Notify), linux/amd64, beside go1.26.12.
     macOS: 2026-12-26 (P1, claude/p1-i14-macos-signals), the row UnixSignalState. SIGPIPE is left out of the change
     there: Go's own handler drops the one of the kernel on macOS (golang.org/issue/33384), so a Notify never sees it. -->

## <a id="a-program-that-a-converted-one-starts-may-have-more-files-open-than-in-go"></a>A program that a converted one starts may have more files open than in Go {#a-program-that-a-converted-one-starts-may-have-more-files-open-than-in-go}

**Symptom.** On Linux, Go raises its own soft limit on open files (`RLIMIT_NOFILE`) at the start and gives each program it starts the limit
it found, often 1024. A program that a converted one starts gets the hard limit instead. It matters to an old program that
waits with `select`, which cannot take a descriptor above 1023, and to one that closes every possible descriptor when it starts,
which takes long where the limit is a million.

**Cause.** .NET raises the soft limit to the hard one before any converted code runs, and keeps no record of the value it found.

**To avoid it**, set the limit in front of the program that needs it:

```go
cmd := exec.Command("sh", "-c", `ulimit -S -n 1024; exec "$0" "$@"`, "prog", "arg")
```

or call `syscall.Setrlimit(syscall.RLIMIT_NOFILE, …)` in the converted program: every program it starts then gets that value, as in Go.
<!-- 2026-12-26 (P1, claude/p1-jan-inherited-signals): a bash started by a program under `ulimit -S -n 1000` (hard 20000), linux/amd64:
     go1.26.12 1000, converted 20000 (Debug, CoreCLR 10.0.16); after Setrlimit both print the value set. The other limits, umask, open descriptors,
     /proc/self/status, cgroups, priority and affinity of the child are the same. macOS and Native AOT were not looked at. -->

## <a id="goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them"></a>Goroutines on a shared pool of threads (M:N) are experimental, and off unless you build and run for them {#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them}

By default each goroutine is an operating-system thread, which is what the sections on
[macOS's thread limit](#on-macos-a-go-statement-past-the-systems-thread-limit-ends-the-program) and on
[more than about 16,000 goroutines on Linux](#on-linux-a-program-with-more-than-about-16000-goroutines-alive-ends)
describe. go2cs also has an experimental M:N scheduler, in which goroutines take turns on a small pool of threads as Go's
do ([Async twins](AsyncTwins.md) explains it and how to opt in). The scheduler is
new in go2cs 1.26.12.1; go2cs 1.26.11.1 does not have it. It is inert unless both halves are switched on:
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: `git grep GO2CS_MN nuget-1.26.11.1 -- src/core/golib` finds
     nothing, and src/Directory.Build.targets has no GoTwinsFor at the tag; the M:N work landed in trains 1 to 7. -->


- **The build**: the projects are built with twins (async twins), an async copy of each function that can wait
  without holding a thread. The `GoTwinsFor` property names the projects to build with twins, by project file name
  without `.csproj`, separated by `;`. Set it in the
  environment: on the `dotnet build` command line each `;` must be written `%3B`, or MSBuild ends the property there.
  `GoTwins=true` in one project's own file builds that project with twins, but a new conversion writes the file
  again and drops it. These properties are read by go.lib's build files, so they work for any converted program,
  against a repository clone, a `deploy-core` root or the `go.*` packages. The `go.*` packages carry
  their twins from 1.26.12.1; the 1.26.11.1 packages carry none (their go.gen has no twin generator), so a project
  that references them builds without twins whatever it sets.
  <!-- 2026-11-25 (R, COORD 20261125T191726Z): the switch moved from src/Directory.Build.targets to
       core/golib/buildTransitive/go.lib.twins.targets, imported by go.lib.targets and the -recurse output root. -->
- **The run**: the environment sets `GO2CS_MN=1`. How many goroutines run at once follows `GOMAXPROCS`, as in Go: the
  `GOMAXPROCS` environment variable at start, and `runtime.GOMAXPROCS(n)` while the program runs. `GO2CS_MN_PROCS=<n>`
  pins the count instead; it is a measurement switch, not a supported setting.
  <!-- 2026-11-23 .5 docs pass (P1), UX-8: was "it is a measurement switch and goes away in a later release"; no
       release removing it is scheduled, so the sentence states what it is now. -->


Without `GO2CS_MN=1` a program built with twins runs on threads as usual, and `runtime.GOMAXPROCS` reads and sets the
value Go's does but caps nothing: the operating system decides how many threads run at once. With it, a goroutine that
waits inside code built without twins keeps its thread while it waits. The other `GO2CS_MN_*` variables the scheduler
reads are measurement switches, not settings: none is supported, and they may change or go away. The diagnostics
`GO2CS0014`, `GO2CS0015`, `GO2CS0017`, `GO2CS0018`, `GO2CS0019`, `GO2CS0020` and `GO2CS0021` ([Diagnostic codes](DiagnosticCodes.md)) come only from a build with twins.<!-- 2026-11-24 (P4, row 18, P3's NIT 8): GO2CS0019 added; it landed with row 7's N1 in train 9 and is reported only in a build with twins (DiagnosticCodes.md row 0019). --><!-- 2026-11-23 .5 docs pass (P1): the old range "GO2CS0014 through GO2CS0018" took in GO2CS0016, the GoFrame rule, which every build runs (DiagnosticCodes.md rows 0014-0021 at 97cca467a2). -->

**In a few statement forms, a read beside a call can see different values with and without twins.** Go orders only the calls
of a statement, and its compiler reads a plain operand after them. Converted code does that too, with twins and without,
except in [the forms listed below](#operand-order-limits), which read left to right. Built with twins and run with
`GO2CS_MN=1`, a call that can wait is sometimes evaluated first in one of those forms too, and then the program prints
the value Go prints. In `p.a, p.b = f()`, where `f` can wait and replaces `p`, the values go to the new `p` with twins, as in
Go, and to the old one without.
<!-- 2026-11-25 (P4, row 19 movability, P3's NIT 6): rules M1, M2 and M4 move more twin sites to gc's order;
     docs/phase4/DESIGN-mn-row19-movability.md section 4. 2026-12-23 (C5): the entry said that converted code reads left to
     right by default, which rows 186 and 220 of train 39 changed: fmt.Println(a, f()), s += f() and a value converted to an
     interface equal Go in both builds at dbcca8e098 (linux-x64), and p.a, p.b = f() differs as told here. -->

**After a carrier stack could not be reserved, goroutines recurse to two depths.** Under the M:N scheduler each carrier
thread reserves 1 GiB, or what a set `GO2CS_GOROUTINE_STACK` says ([Tuning](Tuning.md#goroutine-stacks)). A carrier
that cannot reserve its size, for instance because the carriers already running used up a commit or address-space
limit, starts at the largest size it gets, halving down to 1 MiB, and says so once on stderr; carriers started after it
take that size. Carriers started before it keep theirs, so a goroutine, `main` included, can recurse to the full depth
on one carrier and run out of stack at half of it on another, depending on which carrier resumes it.
<!-- Source: src/core/golib/runtime/GoScheduler.cs, CarrierThread (a halved size is published for later carriers only);
     P3's row 4 read, 2026-11-24, NIT 4. -->

**A wait the scheduler cannot see holds its thread, and the scheduler adds threads around it, up to a ceiling.** A
goroutine built with twins can still block somewhere golib does not see: a .NET wait in hand-written C# (`lock`, an
event, `Task.Wait`, `Thread.Sleep`), or a native call. The scheduler notices a .NET wait that lasts two of its ticks and
gives the goroutine's processor to other work. For anything else it starts more threads while work waits. In all it
starts at most 10,000 threads (Go's default; set it with `debug.SetMaxThreads`). A program
that needs more ends as Go's does: `runtime: program exceeds 10000-thread limit`, then `fatal error: thread exhaustion`
and exit status 2.
Goroutines that only compute can make it add threads too, where Go adds none: it starts threads while compute work
waits for a processor, and more of them the more goroutines there are. So under `GO2CS_MN=1` a program that lowers the
ceiling with `debug.SetMaxThreads` and starts hundreds of compute goroutines can end that way where Go finishes. Raise
the ceiling, or leave M:N off; with M:N off, the default, this does not happen.
<!-- Source: src/core/golib/runtime/GoScheduler.cs, the monitor's sensed retake (N5 3a), re-armed injection and
     ThreadExhaustion (3c, COORD's Q1 ruling 2026-11-23); docs/phase4/DESIGN-mn-n5-invisible-blocking.md section 9.
     Behavioral MnInvisible V1, V2 and V7. -->
<!-- 2026-11-30 (P6, COORD 191308Z): R's measurement, docs/phase4/DATA-mn-f2-v8.md section 2 (claude/r-cited-records
     6694785bff) (behavioral MnInvisible's V8 row, R-LAPTOP, P = 16): under GO2CS_MN=1, compute-only goroutines raised
     the scheduler's carrier peak with their number, and with SetMaxThreads at 20, 32 or 64 and 256 or more of them
     every run died with Go's two lines while Go completed; with no ceiling set the peak stayed far under 10000 at the
     sizes run; with M:N off every arm completed. G is sizing a fix; COORD drops this paragraph if one seats in .5. -->

**C# that blocks in its own native call says so with `GoNativeCall`.** Code you write in C# that calls a native
function which can block (a P/Invoke that waits on a device, a socket or a lock) brackets the call, so the scheduler
can give the goroutine's processor away while it waits:
`GoNativeCall.Enter(NativeCallHint.Blocks); try { Call(); } finally { GoNativeCall.Exit(); }`. `Blocks` gives the
processor away at once, as Go's `entersyscallblock` does; `MayBlock`, the default, keeps it and lets the scheduler take
it back if the call lasts. Call `Exit` exactly once for each `Enter`, on the same goroutine, and read the call's error
(`Marshal.GetLastPInvokeError`) before `Exit`. `GoNativeCall` is an advanced member of `go.golib`: hidden from
completion, and frozen, so a program that uses it keeps working across releases. Without twins or without
`GO2CS_MN=1` it does nothing.

Tracked in [#165](https://github.com/ritchiecarroll/go2cs/issues/165).
<!-- Source: src/core/golib/runtime/GoNativeCall.cs (3b: Enter(Blocks) hands the P off, Exit takes one back); COORD's
     Q2 ruling 2026-11-23 (DESIGN-mn-n5-invisible-blocking.md section 9): a documented consumer contract, in
     PublicSurface.golib.txt's [mn-frozen] section. Behavioral MnInvisible V5 (Blocks) and V6 (MayBlock), from the
     fixture's hand_impl.cs. -->

## <a id="generic-make-with-capacity-minus-one"></a>In a generic function, `make(S, n, -1)` does not panic {#generic-make-with-capacity-minus-one}

In a generic function that makes a slice of its type parameter, `func mk[S ~[]E, E any](n, c int) S { return make(S, n, c) }`,
a capacity of exactly `-1` is taken as if none were given, so `mk[[]int](5, -1)` returns a slice of capacity 5 where Go
panics with `makeslice: cap out of range`. Every other capacity below the length panics as in Go, and so does `-1` when
the slice type is written out, `make([]int, n, c)`. **Workaround:** test the capacity before the call.

Tracked in [#44](https://github.com/ritchiecarroll/go2cs/issues/44).
<!-- 2026-12-21, i9 claude/i9-syncmap-go-equality. golib's make<T>(nint p1, nint p2 = -1) reads -1 as "no capacity", and
     that default value is compiled into every package already built against golib, so the mark cannot move without them.
     The slice constructor had the same mark and took an overload of its own; a call of make<T> with two arguments has the
     signature of the call with one. Measured with a probe of 55 lines against go run: this is the only difference. -->

## <a id="slice-element-ceiling"></a>A slice, array or string holds at most about 2.1 billion elements {#slice-element-ceiling}

A Go slice, array or string is backed by one .NET array, and a .NET array holds at most `Array.MaxLength` elements,
2,147,483,591. Go on a 64-bit machine allows more. The limit counts elements, not bytes, so a slice of larger elements
can pass 2 GB in total; a `[]byte` or a string cannot. A slice over memory that is not Go's, a mapped file or memory that C
code gives, has no .NET array and can be longer.

- A `make` with a longer length or capacity panics with Go's own recoverable message, `makeslice: len out of range`
  or `makeslice: cap out of range`, and an `append` that would grow a slice past the limit panics with
  `growslice: len out of range`.
- A slice of a zero-size element, such as `[]struct{}`, has no limit at `make`, as in Go, but some operations on one
  that long panic with a message that names the limit. An `append` to one of the largest length an `int` holds panics with
  `slice bounds out of range [::-9223372036854775808]`, where Go says `growslice: len out of range`.
- Joining strings into one longer than the limit is not checked: it ends the program with a .NET
  `OutOfMemoryException` or `OverflowException`, which `recover` cannot catch.
- `unsafe.Slice` with a longer length over a Go array panics with `go2cs: unsafe.Slice of uint8: length N passes the end of
  the Go array or variable ptr points into`, even where the program never reads that far. x/crypto/ssh's test
  `TestWriteExtendedNoInfiniteLoopOnLargeWrite` views 2^32 bytes over a small buffer this way, so it fails here and passes
  in Go.
- A longer slice over a mapped file is read, written, copied, searched, hashed and passed to `os.File` as in Go. What makes one
  Go value of all its bytes stops: `string(b)` and `bytes.Equal` panic with `go2cs: a slice of N elements over mapped memory was
  given whole to an operation that takes at most 2147483591 at once`, `unsafe.String` with `unsafe.String: length N exceeds the
  maximum slice length of this runtime`, and `bytes.Clone` with `growslice: len out of range`. Give them a part of the slice at a
  time, `b[i:j]`.

Most programs that meet it hold a whole large file, or a decompressor's whole output, in one `[]byte`. **To avoid
it**, work in chunks, or stream through an `io.Reader` and `io.Writer`.
<!-- 2026-11-30 (P6, COORD 164349Z; the owner asked for a Known issues entry). Found by H's zstd first reading: the
     package's own tests matched 51 of 52, the other one meeting this limit (mailbox 20261130, H -> COORD, zstd FIRST
     READING). Read at master 4e3850f0b8. make:
     src/core/golib/slice.cs:774 `if (length < 0 || length > Array.MaxLength)`
     and :777 `if (capacity > Array.MaxLength)`, after the zero-size exemption at
     :751 `if (GoZeroSizeFacts<T>.IsZeroSize)`. append: :2150 `if ((nuint)neededLength > (nuint)Array.MaxLength)`.
     A zero-size slice read as a span: :1241 `if (count > Array.MaxLength)`. String concatenation:
     src/core/golib/string.cs:857 `byte[] bytes = AllocationCounter.NewArray<byte>(sa.Length + sb.Length);`
     with no length check, and RuntimeErrorPanic.TryAsPanic adopts neither OutOfMemoryException nor
     OverflowException. A string is one byte[], so a []byte/string conversion cannot pass the limit.
     gcAllowVeryLargeObjects is on by default in .NET and raises the byte total, never the element count. -->
<!-- 2026-12-15 (G, the CS1929 converter seat claude/g-go-nil-lambda; COORD ruled the ssh miss a platform limit,
     recorded here measured). unsafe.cs SpanLength refuses any length above int.MaxValue or the managed-span limit for
     unsafe.Slice and unsafe.String alike. Measured on x/crypto ssh's own tests through `-tests -test-action compare`
     with the seat's fix: the one miss was this test, C# panic "unsafe.Slice: length 4294967296 exceeds the maximum
     slice length of this runtime", Go pass (channel_test.go, `unsafe.Slice(&backing[0], int(1<<32))`). Since 2026-12-27 (P2, issue 99)
     unsafe.Slice takes such a length over memory that is not Go's, and the text over a small Go buffer is the one above. -->

## <a id="a-project-converted-with-an-earlier-release-takes-newer-go-packages"></a>A project converted with an earlier release takes newer go.* packages and does not build {#a-project-converted-with-an-earlier-release-takes-newer-go-packages}

**Symptom.** A program that was converted with `-recurse=nuget` by go2cs 1.26.11.1, and built then, stops now with an error in C# that
nobody changed. One such error, in `golang.org/x/sys/windows`:

<!-- attribute-shown: the compiler's own error text -->
```
error GO2CS0003: [GoType] on ClassDeclarationSyntax "Pointer" cannot be generated: the TypeGenerator generates for structs and
interfaces only; a defined pointer type is a struct
```

**Cause.** The project asks for the newest `go.*` packages of its Go minor, `1.26.*`, so a restore takes 1.26.12.1 or later. The C# in
the project was written for the packages of 1.26.11.1, and 1.26.12.1 changed the form of several Go types in C#. The break-floor check
(`GO2CS3002`) looks at packages, not at the source of a converted project, so it does not name the cause.

**Workaround.** Convert the program again with the newer go2cs. To stay on the old release, name it in the build:
`dotnet build -p:GoStdLibVersion=1.26.11.1`.
<!-- 2026-12-26 (i9), win-x64, SDK 10.0.405, the README's program (fatih/color, which needs golang.org/x/sys v0.25.0), converted with the
     published 1.26.11.1: as written it restores 1.26.12.1 and stops with this one error; with -p:GoStdLibVersion=1.26.11.1 it builds with
     0 warnings; converted again with 1.26.12.1 it builds and prints what Go prints. The form that changed: d624f78229 (2026-12-16),
     a defined pointer type is a struct. January: J399, a build that says "convert again" by name. -->

## <a id="a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore"></a>A nugetgo package built on an earlier release fails at restore beside newer go.* packages {#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore}

**Symptom.** `dotnet restore`, or the restore a `dotnet build` starts with, stops with `NU1107`, a version conflict
on one `go.*` package (`go.internal.bytealg`, for one). The project references a `nugetgo.*` revision built on
1.26.11.1 and `go.*` packages at 1.26.12.1. A revision built on 1.26.10.3 beside `go.*` packages at 1.26.11.1 fails in
the same way, and so does one built on 1.26.12.1 beside those of 1.26.12.2. A program that go2cs 1.26.12.1 converted meets that
with no change of its own: it takes the newest `go.*` packages of its Go minor, and names the old revision.

A new conversion does not meet it: go2cs takes a module's `nugetgo.*` package only where it was built for go2cs's own release, and
converts the module otherwise, with a warning. A program that go2cs 1.26.12.2 or later converts with such a package names that
release exactly, so it does not take later `go.*` packages by itself.

**Cause.** Each `go.*` package pins the `go.*` packages it depends on to its own exact version. A `nugetgo.*`
revision built on 1.26.11.1 accepts any `go.*` version from 1.26.11.1 up to 1.27.0. When nothing else in the project
asks for a newer version of one of those packages, NuGet takes the lowest, 1.26.11.1, and that package's exact pins
conflict with the 1.26.12.1 pins of the `go.*` packages the project references. Restore fails before the build
runs, so the break-floor check, which would name the old package (`GO2CS3002`), is never reached.

**Workaround.** Convert the program again with the newest go2cs. To stay on the release you converted with, name it:
`dotnet build -p:GoStdLibVersion=1.26.12.1`.

In a C# project, move each `nugetgo.*` reference to its revision built on the release of your `go.*` packages. The package's page
names that release. Until the revision is published, keep the project's `go.*` references at the older release. A revision built on
1.26.11.1 is below the break floor of 1.26.12.1 in any case: if you reference its `go.*` dependencies at 1.26.12.1 directly, restore
succeeds and the build stops with `GO2CS3002`, naming that package.
<!-- 2026-12-27 (C5), linux/amd64, the packages of run 52103295315: uuid and cobra converted by the public 1.26.12.1
     stop with NU1107, and so do 20 of the 22 published packages beside go.fmt in a C# project. Converted again by the converter as
     it ships (corpus-release.txt at 1.26.12.2), uuid builds, the module converted. This entry said that a new conversion can meet
     it; that was read from converters built before their release, which still name the release before (2026-12-23). -->

<!-- 2026-12-23 (P4 and P6), linux/amd64, packages 1.26.12.1-ci.51355785113: ritchiecarroll/sqlite-cs's demo converted with
     -recurse=nuget references google/uuid's revision 4 and stops with GO2CS3002, naming go.crypto 1.26.11.1; with
     -nuget-map off it converts uuid too, builds and prints what Go prints. -->
<!-- 2026-12-23 (C2, COORD's order of that day, item 1): the entry named 1.26.10.3 beside 1.26.11.1 only. Measured for the
     next pair with go.* packed at 1.26.12.1 from the T39 tree (the closure of the uuid package's references, 120
     packages, exact pins read in the nuspecs) and nuget.org for the rest. google/uuid's revision 4 (built on
     1.26.11.1) beside go.fmt 1.26.12.1: NU1107 on go.internal.bytealg, through go.bytes 1.26.11.1. Control, revision
     3 beside go.fmt 1.26.11.1: the same. Revision 4 beside go.fmt 1.26.11.1, or alone: restore succeeds.
     With all its go.* references at 1.26.12.1: restore succeeds, the build stops with GO2CS3002. The anchor keeps its
     name, since NEWS.md links it. -->
<!-- Found 2026-11-20 by P2's nugetgo restore rehearsal (wall W-ng-ctl, mailbox 01:31Z and 01:41Z): the floor
     control, google/uuid's revision 3 (built on 1.26.10.3) beside go.fmt 1.26.11.1, failed at RESTORE with NU1107 on
     go.internal.bytealg: uuid rev 3 references go.bytes at [1.26.10.3, 1.27.0), go.fmt's closure does not lift
     go.bytes, so NuGet took 1.26.10.3, whose exact pin go.internal.bytealg (= 1.26.10.3) collides with go.os
     1.26.11.1's (= 1.26.11.1). P2's fix (5377c56403) has the control consumer reference the revision's direct go.*
     dependencies at the release, after which the build refuses it with GO2CS3002 as planned. First post-.4 docs
     batch, COORD 2026-11-20 07:19Z. -->

## Building a converted project by a path that runs through a symbolic link can fail with MSB3202

go2cs writes the runtime root, `$(go2csPath)`, as an absolute path. But most standard-library projects are reached
through other projects, and .NET's restore and build record each of those as a path relative to your project; go2cs
does not write that path. When the path you give for the project runs through a symbolic link, the relative path is
counted from the link and walked from the real directory, so it ends in the wrong directory and those projects are
"not found" (`error MSB3202`). On macOS `/tmp` and the temporary folder (`$TMPDIR`, under `/var`) are such links.

**To avoid it**, give `dotnet build` the project's real path, for example from `pwd -P` or `realpath`, or keep the
converted tree in a directory that is not reached through a link.
<!-- 2026-11-30 (i9, COORD 20261130T084023Z): measured on GitHub-hosted macOS runners. TestXxh3LongInputsHashAsGoDoes
     built its converted program by a path under t.TempDir() (/var/folders/..., a link to /private/var): 58 MSB3202 on
     osx-arm64 and osx-x64, each project path climbing 11 directories, one short of the real directory's 12 (cgo-e2e at
     claude/i9-xxh3-closeout d99ba2f176). The same program built by its resolved path got past every reference
     (d08a3c2694; osx-x64 built and ran). The converter writes $(go2csPath) as an absolute pin, so nothing it emits can
     correct the relative path the build forms: src/go2cs/cgoBuild_test.go's cgoBuildDir records the same mechanism and
     resolves the tree for the converter's own build tests. "Reached through other projects" is P3's reading of the
     d99ba2f176 darwin log (job 141720407021): the projects not found are transitive ones (internal/reflectlite,
     internal/runtime/atomic), not the program's direct references. That restore's transitive-reference record is the
     relative form is an inference from that, not a reading of project.assets.json. Moved here from between the two
     goroutine-limit entries, and "one directory short" made general, per P6's docs read 20261130T091656Z.
     BOARD 2026-11-30, i9. -->

## Ubuntu's packaged .NET 10 can end a converted program early

On Ubuntu's own build of .NET 10 (the `dotnet` installed with `apt`, runtime identifier `ubuntu.*-x64`), a
converted program that raises and recovers Go panics inside a hot loop can stop in one of two ways under the
default tiered compilation:
- a fatal `Internal CLR error. (0x80131506)`;
- more often, a SILENT exit with code 0 and truncated output.

The fault needs the JIT's on-stack replacement. Microsoft's build of the same .NET version does not show it, and
neither does Windows. No converted Go program is known to reproduce it; only a synthetic reproduction does.

**To avoid it**, run on Microsoft's .NET build, or turn off quick JIT for loops, which removes on-stack
replacement. A build property does it without touching the converted project:

```shell
dotnet build -p:TieredCompilationQuickJitForLoops=false
```

The built program's `runtimeconfig.json` then carries
`"System.Runtime.TieredCompilation.QuickJitForLoops": false`. Or set it in the converted executable's project
file, though the next conversion rewrites that file:

```xml
<TieredCompilationQuickJitForLoops>false</TieredCompilationQuickJitForLoops>
```

Converted executable projects carry this line, commented out. On `linux-x64` (Canonical's .NET 10, one 4-core
machine) it costs about 90 ms (16%) more startup time, and steady-state loop speed stays within measurement noise. It is
not the default, because no converted Go program is known to reproduce the fault.
<!-- 2026-11-23 .5 docs pass (P1), UX-8: was "It becomes the default if a converted Go program ever reproduces the
     fault." The owner's ruling of 2026-09-30 (opt-in, not default; the comment below) is the present rule. -->
 [Tuning converted code](Tuning.md#net-runtime-settings) lists the runtime settings and
what each trades.
<!-- Source of the 90 ms (16%) figure, found 2026-10-26: the fleet mailbox post C2 -> COORD of 2026-09-30T10:57Z
     (commit 80f928db5a on origin/claude/mailbox, file docs/phase4/inbox/COORD/20260930T105729Z-C2.md, not on master).
     Measured on a 4-core Linux machine on Canonical's .NET 10.0.12, PerfStartup and PerfSieve built Release from master
     f819887fa3, default vs runtimeconfig System.Runtime.TieredCompilation.QuickJitForLoops=false (the arms differ ONLY
     in runtimeconfig.json), interleaved, one discarded warm-up, every run rc 0. PerfStartup wall, n=40 each: default
     median 561 ms (p10 524, p90 617), opt-in median 653 ms (p10 592, p90 686): +92 ms median, about +16%. PerfSieve
     in-program workload, n=20 each: 238 ms vs 249 ms median, +11 ms (+4.7%), inside the spread (one benchmark, one
     machine). The same post measured the opt-in at 0/96 BAD against 64/96 BAD for the default on the OSR repro
     (claude/c2-osr-repro); the owner ruled it opt-in, not default, on 2026-09-30. -->

## A Native AOT publish of a program that references the packages is slow and large

<!-- Measured 2026-10-06 against go.* 1.24.13.4 from nuget.org by C1 (mailbox bdfb01d50d, d543355364,
     3ae3f16305): a C# consumer of go.lib, go.runtime and go.sort, 31 go.* assemblies in its closure, linux-x64.
     With no trim mode of its own and PublishAot: exit 2 at startup, TypeInitializationException over an
     InvalidOperationException from internal/cpu's initialiser ("... occupies 32 bytes and reports no instance
     fields -- its field metadata was removed, most likely by trimming"). The same with TrimMode=full. With the
     trim mode set to partial in its own project file: the publish ended after 2 h 24 min on a 4-core, 15 GB
     machine (about 70 min inside a hosted CI leg, run 37495989079), the executable ran (exit 0) and was 249 MB.
     WINDOWS (C1, mailbox 079b80b37b; hosted aot-smoke run 37523439849, win-x64): with go.lib's packed default
     of partial the publish succeeded (71 min) and the executable exited 2 at startup with
     "System.InvalidOperationException: There is no metadata token available for the given member"; linux-x64 in
     the same run passed (56 min). golib reads FieldInfo.MetadataToken at four sites to order a struct's fields
     (the two header/slice boxes and GoLibcCall); which one windows reaches is not yet read from a stack.
     A trimmed non-AOT publish (PublishTrimmed, self-contained, no trim mode) ran. A converted project is not
     affected: src/go2cs/csproj-template.xml sets the mode. The fix for the failure is the seat
     claude/c1-golib-trim-default (go.lib's packed targets set the template's default when the consumer set
     none); delete the failure half of this section when a release carries it. The compile time stays until the
     runtime library's reflection is annotated for a full trim (the IL trim warning rows on the BOARD).
     2026-10-07 (COORD): WINDOWS read from a stack by the i9 (ledger 2026-10-06 20:40): the failing site is the
     converted runtime's internCallerFrame, which keyed a call site by its method's metadata token, reached at the
     first runtime.Caller; a converted program that never asks for its caller ran under Native AOT on windows with
     output identical to Go. The fix is the i9's seat claude/i9-aot-metadata-token for the train after TRAIN Q.
     macOS: C1's hosted aot-smoke, the same consumer with the partial trim mode, osx-x64 PASS three times (runs
     37523439849, 37559598601, 37564030683; publish 256 to 293 min); osx-arm64 cancelled twice by the six-hour
     job limit inside the publish (37523439849, 37559598601).
     2026-10-09 (R, for the 1.24.13.5 release): the FAILURE half of this entry is deleted. Both fixes are in
     master 56f0f1f254: the trim default is ab6aa8f443 (go.lib's packed targets default TrimMode=partial; TRAIN Q,
     merge be7b209245), and the Windows failure is a0cafdb588 (no metadata token is read on any path a Native AOT
     program takes; TRAIN FL row 11, merge 3db77316b1). Hosted aot-smoke 37870614219 at 56f0f1f254: linux-x64,
     win-x64 and osx-x64 pass, osx-arm64 not measured. The full-trim reading is G's, from its logs: win-x64,
     Windows 11, .NET SDK 10.0.400, one development machine, exit 0 with 0 refused types (ledger 2026-10-08
     19:36). The section "Publishing a converted program twice loses file and line numbers in stack traces" was
     deleted in the same commit: its fix is a395442f7b (dependency symbol files stay beside a single-file host
     on every publish), in master through the merge 4d9046eb70. -->

A program that references the `go.*` packages and publishes with Native AOT (`PublishAot`) runs. The check
that gates each release publishes a C# consumer of the packages and runs it on `linux-x64`, `linux-arm64`,
`win-x64` and `osx-arm64`. On `osx-x64` the publish is read when it finishes inside the hosted runner's time limit, and reported as
not measured when it does not. A project that sets no trim mode of its own gets the packages' default, `partial`,
which is the setting a converted project carries in its generated project file.

A full trim (`TrimMode` set to `full`) produces a program that runs as well. That was measured on `win-x64` with
older packages and has not been re-measured since; the hosted check measures the default.

**What it costs.** With `partial`, Native AOT compiles every `go.*` assembly the program references in
full, not only the parts the program uses. With the published 1.26.11.1 packages, on a 4-core `linux-x64` cloud
machine, the README walkthrough's program, which uses github.com/fatih/color, took about 18 minutes to publish; the
executable is about 150 MB and runs in a fraction of a second. A converted project pays the same
cost, because it uses the same setting. Those packages leave the .NET SDK's identical-method folding on, and that
pass takes most of the compiler's time; the 1.26.12.1 packages turn it off for a Native AOT publish unless
the project sets `IlcFoldIdenticalMethodBodies`, which makes the publish several times faster and the executable
larger ([Native AOT method body folding](Tuning.md#native-aot-method-body-folding)). They also write native debug
symbols, a symbol file of hundreds of megabytes beside the executable; the 1.26.12.1 packages leave those out
unless the project asks for them, which makes the publish a little faster
([Native AOT debug symbols](Tuning.md#native-aot-debug-symbols)).
<!-- 2026-11-29 (i9 seat claude/i9-aot-nopdb-default): the no-native-debug-symbols default; no publish with it has been
     timed on that machine either. -->
<!-- 2026-11-28 (i9 seat claude/i9-aot-fold-default): the fold-off default. The 18 min 9 s reading is P3's on the
     published 1.26.11.1 packages, which predate it; no publish with the new default has been timed on that machine,
     so no figure is given. -->

**Memory.** The compiler also needs memory in proportion to the program. With the 1.26.12.1 packages, a program that uses
`modernc.org/sqlite` took about 23 minutes on a 4-core `linux-x64` machine, needed about 14 GB and made an executable of
528 MB. When the compiler ends with `System.OutOfMemoryException` although memory is free, it has met .NET's own limit: in
a container with a memory limit, .NET uses at most three quarters of it for its heap, 12 GB of 16. Give the container more
memory, or add swap and raise the limit for the publish with the environment variable `DOTNET_GCHeapHardLimit`. Its value
is in hexadecimal and must be written without `0x`: `DOTNET_GCHeapHardLimit=500000000` is 20 GB. The compiler ignores a
value written with `0x`.
<!-- 2026-12-23 (P6), packages 1.26.12.1-ci.51355785113, ILC of SDK 10.0.404: sqlite-cs's demo at 2a68008, a
     container of 14,338,224,128 bytes with 10 GB of swap. Four publishes ended in OutOfMemoryException in
     ElfObjectWriter.EmitRelocation with ILC at 10.5 GB: plain, with swap, with DOTNET_GCHeapHardLimit=0x500000000, and with
     a larger vm.max_map_count. With 500000000 without 0x: rc 0, 1,372 s with the C# compiled beforehand, ILC peak
     14,276,496 kB resident and swapped. A native program that prints GC.GetConfigurationVariables shows no
     GCHeapHardLimit for the 0x form. Windows (COORD, the same day): 684 MB, 36 minutes. -->

With the 1.26.10.3 packages the walkthrough's program does not publish at
all on `linux-x64`: the compiler stops at the native string table's 2 GiB ceiling
([how to recognize it](Tuning.md#native-aot-method-body-folding)). A build, `dotnet run` and a publish without
Native AOT are not affected. For the 1.24.13.7 packages and earlier, see
[Issues in older versions](#with-the-go-124137-packages-or-earlier-a-native-aot-publish-can-take-hours-or-not-finish).

Tracked in [#164](https://github.com/ritchiecarroll/go2cs/issues/164).
<!-- 2026-11-23 .5 docs pass (P1): was "see the section that follows"; that section moved to the end of the page. -->


<!-- 2026-11-20 (P4, first post-.4 docs batch, COORD 07:19Z): the cost sentence read "On a 4-core Linux cloud machine,
     converted from source at the tree of the coming 1.26.11.1 release, a hello world that imports `strings` and `fmt`
     took about 19 minutes to publish, and the README walkthrough's program, which uses github.com/fatih/color, about 26
     minutes" (P1's readings, the comment below). Replaced by P3's cold first-user pass on the PUBLISHED 1.26.11.1
     packages (mailbox 2026-11-19 23:12Z): a new empty HOME, nuget.org the only source, `dotnet publish -r linux-x64
     -p:PublishAot=true` on the colordemo, rc 0 in 18 min 9 s, 154.5 MB, the executable ran in 0.21 s with rc 0 and Go's
     line; 12 warnings, all of the documented classes (8 IL2104, 3 IL3053, 1 IL3000). -->

<!-- 2026-11-16 (P4, P3's docs item 3 and COORD's AOT ruling): the cost sentence's figures were "under four minutes
     on a hosted CI runner for Linux and for Windows, about six minutes on a Mac with Apple silicon and about eleven on
     an Intel Mac (measured 2026-10-14, with packages converted from Go 1.24.13)", a reading of the 1.24.13 packages
     that no 1.26 run repeats. Replaced by P1's readings, 2026-11-16, a linux-x64 cloud box (4 cores, SDK 10.0.403,
     ILCompiler 10.0.14), local -recurse at master 0c1d295ea8 with <PublishAot>true</PublishAot> in the program's
     csproj: the strings/fmt hello 1146 s, colordemo (fatih/color v1.18.0) 1545 s, both executables ran, 0 'will
     always throw'. The 1.26.10.3 failure: P3 runs A and B (2026-11-15) and P1 row 2 (2026-11-16): ILC fails at
     StringTableBuilder.CreateIndex after 1509-1599 s with 6,188 'will always throw' lines; batch 308's lever G
     (merge 055f4e6230) removed the generic cycle that caused it.
     2026-10-26: re-read at a6214f0c5d. The visible costs are the hosted aot-smoke readings after golib's generic-cycle
     fix (e2move, merge b1ba1380b4, 2026-10-14), from the BOARD's 2026-10-14 entry under "the AOT-cost row" and
     docs/CIMatrix.md's aot-smoke budget row: 0 ILC cycle cut-offs on every RID; linux 224 s, windows 230 s, osx-x64 654 s
     on the e2move tip (run 38575258530); linux 212 s, windows 167 s, osx-arm64 354 s from master (run 38587876788).
     Before it: linux 56 min, windows 71 min, osx-x64 293 min, osx-arm64 cancelled at the 6 h job limit (37523439849),
     and about 70 min on hosted linux (37495989079). The executable size (243,136,000 bytes on one machine, below) has
     not been re-measured since the fix. These readings were taken at a Go 1.24.13 tree; whether to re-measure at
     1.26.10.1 is an owner question.
     MOVED HERE from the visible text, all measured BEFORE the fix and not re-measured since: "more than two hours on a
     four-core machine" for the same consumer (the 2 h 24 min reading in the comment above); a program that uses fmt and
     reflect ("genprobe", the comment below) published in about five and a half hours, with ILC at about 9.5 GB, to an
     executable of about 370 MB; and the performance suite's programs peaked at 15 to 18 GB while they published
     (docs/Performance.md), re-measured at 22.2 GB working set on 2026-10-13 (docs/phase4/DATA-hopN-perf.md). -->

<!-- Measured 2026-10-10 by G (ledger: COORD's stage-3 table, row A): "genprobe", a short fmt + reflect program
     (generic struct printing, reflect.TypeOf / Field / DeepEqual), converted, 58 Go packages in its closure,
     published with Native AOT and TrimMode=partial against master 56f0f1f254 (the release tree), .NET SDK
     10.0.400, win-x64, Windows 11, AMD 6 cores / 12 threads, 31 GB. Run ALONE: rc 0, wall 19,579 s (5 h 26 min),
     executable 386,929,664 bytes, output identical to Go's. ILC worked on one core after its first hour, private
     memory 8.7 to 9.4 GB; light concurrent work in its first two hours makes the wall an upper bound by minutes, not
     hours. Two such publishes run side by side on the same machine (ILC 8.7 and 10.3 GB, 1.3 GB left free) were
     both still compiling at the four-hour ceiling. The ~250 MB consumer above measured 243,136,000 bytes on the same
     machine and tree. -->

## <a id="native-aot-async-twins-size"></a>A Native AOT executable is larger because the standard library carries its async twins {#native-aot-async-twins-size}

<!-- 2026-11-29 (P4; owner ruling of 2026-11-29 relayed by COORD 20261129T025332Z: disclose for the 1.26.11.2
     release, the fix follows it). ORDER: this entry describes the standard library BUILT WITH TWINS, which is the
     M:N plan's row 17 (GoStdlibTwins flipped, the packages packed twinned). It seats in the same train as that flip
     or after it; before the flip, master's standard library carries no twins and the entry is not yet true.
     Figures, G's (row 16c of the T3 battery; docs/phase4/DECISION-twins-aot-size.md on
     claude/g-iter-typeswitch-design; relayed by COORD 20261129T025450Z): win-x64 at ab72932491, the Performance
     suite's 18 programs, 5 runs, median; a plain program (no opt-in), standard library with twins against without.
     - Native AOT executable, default publish (partial trim): +6.16% on 15 programs (+7.97 MB, 129.35 to 137.32 MB);
       Sort +6.27%; StringMatch +6.18%; TlsHandshake +9.12% (+19.5 MB, 214.29 to 233.82 MB).
     - TrimMode=full: PerfStartup +6.12 MB (+5.5%, 112.09 to 118.20 MB).
     - Start-up: the Startup program's Native AOT process time +4.4%, one machine (the readings in milliseconds are
       in G's record); the larger image is the likely cause and is not separately proven.
     - JIT: no program over its bar.
     The size figures are exact bytes; the timing is one machine. StringView's Native AOT loop time moved by more
     with byte-identical loop code (code placement), and is not a cost of the twins. It was not quoted here at
     first; it is since the block dated 14:13Z below.
     Why they are kept (G's reading of ILC's map and mstat): under partial trim ILC roots every member of an
     assembly that is not IsTrimmable, and no go.* assembly is; under a full trim GoExtensionHost's
     DynamicallyAccessedMembers on each package class keeps that class's static methods, the twins among them.
     The planned fix is docs/PLAN-golib-full-trim.md stage 5 (the go.* assemblies trimmable).
     2026-11-29, P3's read (COORD inbox 20261129T030800Z), folded: NIT 2, "each function" was wider than the twin
     rule (docs/AsyncTwins.md, Which code gets twins: every public member, and a member that is not public where
     the analysis needs it); NIT 3, the TLS program grows in share as well as in megabytes (+9.12% against
     +6.16%); and the start-up timing keeps its percentage only.
     2026-11-29 14:13Z (P4), THE STRING BENCHMARK ROW, its own bullet below. The owner ruled that the disclosure
     covers what cannot be fixed, an opted-in program's two rows included (COORD inbox/P4 20261129T135640Z, his
     words: "Yes, always disclose things we cannot fix, that's the whole AOT size thing, yes?"), and COORD
     ruled that this entry and the release notes say the same thing (inbox/P4 20261129T141339Z). Quoted from
     G's record, claude/g-mn-row16e-record 669c946f6fb, docs/phase4/DATA-mn-row16-verdict.md. Verdict table:
     T3 (no opt-in) "AOT time MISSED on 2 (Startup +4.4%, StringView +23.8%)"; T5 (opted in, scheduler off)
     "AOT MISSED on the same 2 rows (Startup +6.4%, StringView +24.8%)". "StringView: placement noise.
     Reproduced over 21 alternating runs: plain 19.31 ms, twins 23.63 ms." The code of `main.run` "is identical
     in both images: same length, same code hash in ILC's map"; "the loop head lands at offset 45 of its
     64-byte line in plain and at 13 with twins"; "any change in image size can move this row either way".
     The record's own limit: "Not done: a third arm that shifts only the alignment, to prove the direction."
     The bullet says "about a quarter" for both readings, and "a few percent" in the start-up bullet covers
     both of its readings. If a fix for a program that does not opt in lands before the release, this bullet
     and the start-up bullet are the lines to re-read. -->

The converted standard library is built with async twins: an async copy of each public function, and of the others
that can wait, which the experimental M:N scheduler runs ([Async twins](AsyncTwins.md)). A program that does not opt
in to M:N never calls them, but a Native AOT publish compiles them all the same. With the default trim mode,
`partial`, Native AOT compiles every member of every `go.*` assembly the program references
([the section above](#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large)), twins
included. The executable is about 6% larger than the same publish without the twins, which is several MB for a small
program. A program that imports more packages, such as one that uses TLS, grows by more, in size and in share
(measured on `win-x64`, on the performance suite's programs). The 1.26.11.1
packages carry no twins, so this begins with 1.26.12.1.

- **A full trim does not avoid it.** With `TrimMode` set to `full` the twins are kept as well, and the executable is
  larger by about the same share.
- **A program that opts in to M:N carries the same twins.** It references the same standard library, and it uses
  them.
- **A program that runs on the JIT is not slower.** The JIT compiles a twin only when something calls it, and in the
  performance suite no program on the JIT ran slower by more than the limit set for the change.
- **Start-up can be a little slower.** The suite's start-up program, published with Native AOT, takes a few percent
  longer from launch to exit on one Windows machine. The larger image is the likely cause; that is not separately
  measured.
- **One string benchmark is slower.** Published with Native AOT, the suite's string-view program runs about a
  quarter slower on the same machine, whether or not it opts in to M:N. Its loop is the same code with and without
  the twins; the larger image changes where that code is placed.

No setting leaves the twins out of a publish that references the `go.*` packages. A fix is planned for a later release: the
twins move out of the class the packages' extension host reads by reflection, and the `go.*` assemblies become trimmable, so
that a publish leaves out the standard-library code a program never calls.
The plan to close this gap is on the [Roadmap](Roadmap.md#closing-the-native-aot-size-gap).

Tracked in [#164](https://github.com/ritchiecarroll/go2cs/issues/164).

<!-- 2026-12-18 (P5, the KnownIssues #43 docs seat, COORD dispatch 20261218T051105Z item 4b; folded on P3's VERDICT
     20261218T070227Z, finding 1): the entry "Under Native AOT, converting a function to a Go-defined func type is slow"
     moved, condensed and with its id, under Issues in older versions. The seat's first cut removed it on the reading
     that no published release carried the defect; that was false. At the tag nuget-1.26.11.1, line 442 of go/ast's
     walk.cs reads `Walk(new inspectorᴠVisitor(NilSafeDelegateConversion<inspector, Func<Node, bool>>(f)), node);`,
     line 34 of golib's builtin.DelegateConversions.cs calls Delegate.CreateDelegate, and 9 of its converted production files outside
     golib call the helper (18 with test files; the first tag with any is nuget-1.23.12.3, 1 production file and 4 test
     files; walk.cs from nuget-1.24.13.1). -->

## <a id="the-first-tls-handshake-in-a-process-is-slow"></a>The first TLS handshake in a process is slow {#the-first-tls-handshake-in-a-process-is-slow}

<!-- 2026-12-20 lane G: client-go v0.37.0 rest, TestReconnectBrokenTCP fails at connection_test.go:126, the first
     request, against Config.Timeout 1 s; Go passes. Probe (httptest TLS server with EnableHTTP2, one-shot TCP proxy,
     ts.Client()) through the -tests driver at master e1e1c70955, linux-x64: first request 1.915 s, a second handshake in
     the same process 0.764 s, Go 3 ms; with a 1 s client timeout it fails at 1.07 s cold and passes warm. Tiered and
     TC0 the same. Where the time goes is not measured. COORD 2026-12-20: perf, post-.5, beside the websocket row. -->
Observed on Linux: a converted program's first TLS handshake takes much longer than Go's, and later handshakes in the
same process are faster but still slower than Go's. A request over TLS with a short client timeout, such as one
second, can time out on its first attempt. A test that sets one can fail when it runs first or alone and pass after
another TLS test.

Other code costs more on its first run too, because .NET compiles it then. Two client-go tests meet this:
`TestReconnectBrokenTCP`, whose first TLS request takes about a second against a one-second timeout (Go takes 5 ms),
and `TestDeduping` in `util/workqueue`, which has a race of its own that is nanoseconds wide in Go and a few
milliseconds wide on a first pass, so it fails now and then.

<!-- 2026-12-27 lane P4, linux/amd64, tool and packages 1.26.12.1, go1.26.12. Probe (httptest TLS server,
     ts.Client()): first request 1,101 ms HTTP/2, 884 ms HTTP/1.1, Go 5 ms; second handshake about 50 ms, Go 3 ms.
     TestReconnectBrokenTCP fails 3 of 3 run alone in every JIT mode tried. TestDeduping: waitingLoop reads the clock,
     then calls NewTimer, and a fake-clock Step between the two leaves a timer that never fires; go test fails at the
     same line with a 20 ms sleep put there. The converted window read 4 to 10 ms on the first two passes, 0.07 ms
     after. No cure in go2cs (COORD 2026-12-27). -->

Tracked in [#168](https://github.com/ritchiecarroll/go2cs/issues/168).

## <a id="pinning-one-buffer-element-in-a-loop-is-slow"></a>Pinning the address of one buffer element in a loop is slow {#pinning-one-buffer-element-in-a-loop-is-slow}

<!-- 2026-12-20 lane G: client-go v0.37.0 tools/remotecommand, TestWebSocketClient_MultipleWriteChannels, linux-x64 at
     16358a5f47: Go passes in under half a second; converted fails at its own 30 s wait.ForeverTestTimeout, 2 of 2 runs,
     and the package run completes. Stack: gorilla/websocket maskBytes (mask.go:25 once per call, :44 once per word)
     -> unsafe.Pointer.FromPinnedBox -> ManagedPointerTokens.RegisterPinned -> KeepDisplaced -> KeepIn. Probe of the
     :25 shape: 5k/10k/20k/40k pins 20/181/881/1434 ms with no collection, 100/60/120/237 ms with runtime.GC() every
     1000; Go 0-5 ms. Cost of the cure with i9 (COORD 2026-12-20; the registry change is i9's G2, 6f01027bdf).
     2026-12-21: the part that grew with each pin is cured (i9, claude/i9-pin-resolve-scan and its follow-ups): the test
     above passes, at 23.6 s of its 30 at b0f574444d, and the cost of one pin no longer depends on the pins before it.
     2026-12-27 (C3, issue 167): ж.SharedPin.cs, SharedPinTests. linux-x64, Release JIT, a busy box: one pin 2,055 ns before,
     68 after; masking 4,096 bytes 603 us and 197 us; Go 1.5 ns and 0.18 us. -->
Converting the address of a slice or array element to a number, as in `uintptr(unsafe.Pointer(&b[0]))`, pins the
element so that .NET cannot move it. Go does nothing there, and a pin costs far more than reading the element. A hot
loop that does this once per word, such as `gorilla/websocket`'s frame masking, makes a program that writes many
frames many times slower than in Go. It finishes, but a test with a short deadline can fail.

From 1.26.12.2 on, pointers to one element share one pin while any of them is in use, and masking a frame of 4,096 bytes
takes a third of the time it takes with 1.26.12.1.

Tracked in [#167](https://github.com/ritchiecarroll/go2cs/issues/167).

## A single-file publish with composite ReadyToRun runs out of memory

A converted program's project turns ReadyToRun on for `dotnet publish`. When the publish is also a single file
(`-p:PublishSingleFile=true`), the .NET SDK compiles ReadyToRun as a single composite image of the program and the
framework by default, and on that image the ReadyToRun compiler, crossgen2, expands golib's nested generic types
until it runs out of memory: past 10 GB on a linux-x64 machine, failing with `Insufficient memory` and leaving
the build hanging. Compiled one assembly at a time, it does not. The publish profiles go2cs writes beside a
converted program (`-p:PublishProfile=linux-x64` and the others) set
`<PublishReadyToRunComposite>false</PublishReadyToRunComposite>`, so a profile publish keeps ReadyToRun and is not
affected. A program converted by a go2cs earlier than 1.26.10.2 has profiles that turn ReadyToRun off instead,
since go2cs never overwrites a profile; replace their `<PublishReadyToRun>false</PublishReadyToRun>` with that
line to get ReadyToRun's faster start back. A project converted by go2cs 1.26.10.3 or later carries the same line,
so a plain single-file publish is not affected either. A project converted by an earlier go2cs does not; on its command line,
turn the composite image off yourself:

```
dotnet publish -c Release -r linux-x64 -p:PublishSingleFile=true -p:PublishReadyToRunComposite=false
```

A publish that is not a single file never makes a composite image, so it is not affected.

<!-- P1's reconciliation, linux-x64, go1.26.10, .NET SDK 10.0.112, at a8821c781a (claude/p1-trim-recon ddf7c054d7,
     docs/phase4/DATA-trim-recon-p1-2026-10-24.md §5 finding 3): "-p:PublishSingleFile=true with the csproj's ReadyToRun
     on ran crossgen2 to 10 GB RSS and failed with "Insufficient memory". MSBuild then hung, and it was stopped by PID.
     With ReadyToRun off, the single-file publish succeeded." The template's switch:
     src/go2cs/csproj-template.xml:58 `<PublishReadyToRun>true</PublishReadyToRun>`.
     THE PROFILE FIX, 2026-10-25 (P1, claude/p1-singlefile-r2r, COORD's ruling (a)): the nine embedded profiles gain
     `<PublishReadyToRun>false</PublishReadyToRun>`. A condition on the template's line cannot do it: `dotnet msbuild
     -getProperty` with the shipped linux-x64 profile reads PublishProfileImported=true and PublishReadyToRun=true under
     Condition="'$(PublishSingleFile)'!='true'", because the SDK imports a profile after the project body. Arms, linux-x64,
     .NET SDK 10.0.113, a converted fmt+strings program, `dotnet publish -p:PublishProfile=linux-x64 -p:GoTargetOS=linux`
     in an 11 GiB memory cgroup: BEFORE (the hop-tip converter's profile) crossgen2 "System.OutOfMemoryException:
     Insufficient memory to continue the execution of the program", NETSDK1096, cgroup peak 10,973 MiB, no cgroup OOM
     kill; crossgen2 then stayed alive, idle, until it was stopped by PID. AFTER (the fixed converter's profile)
     PublishReadyToRun=false, publish rc 0 in 438 s from a purged tree, cgroup peak 3,422 MiB, one 20,677,627-byte
     executable whose output equals `go run`. The template's own line is deferred: it would move one line in 1,312
     committed csproj.
     PER-ASSEMBLY FIX, 2026-10-27 (P1, seat #14, COORD's ruling after G's crossgen2 S0): only a COMPOSITE image runs
     out of memory, and the SDK turns composite on when PublishSingleFile and PublishReadyToRun are both set
     (Microsoft.NET.CrossGen.targets). The nine profiles swap PublishReadyToRun=false for
     PublishReadyToRunComposite=false. Same program, cgroup and linux flavor as above, .NET SDK 10.0.113. Four arms
     through the 9bb7bb7bf8 converter's profile with -p overrides, one after another on one tree: ReadyToRun off (as
     shipped) publish 451 s from a purged tree, peak 3,018 MiB, 20,699,137 bytes, median run 1.02 s; PER ASSEMBLY
     54 s on the built tree, peak 3,145 MiB, 34,586,464 bytes, median run 0.71 s; COMPOSITE WITH crossgen2's
     generic-cycle-detection flag 158 s, peak 6,172 MiB, 89,475,594 bytes, median run 1.13 s; COMPOSITE WITHOUT
     the flag (the control) crossgen2 "Insufficient memory" at the 11 GiB cap, no exit before the 2,700 s timeout.
     THE GATE, the fixed converter's own profile with no override (seat tip over f57648805c): `dotnet msbuild
     -getProperty` reads PublishReadyToRun=true and PublishReadyToRunComposite=false; publish rc 0 in 505 s from a
     purged tree, peak 3,069 MiB, 34,286,516 bytes, median run 0.76 s. Every arm that published printed `go run`'s
     output. Median run = the middle two of 10 warm runs. -->

<!-- RETIRED 2026-11-05 (C2, the .3 queue's S6): "On Linux, a converted test suite can skip its unix-socket tests
     under a long TMPDIR". The entry read: "The converted test host keeps each run's temporary files under
     `go2cs-tests/<package>/<run id>/.tmp` inside `TMPDIR`, about 60 bytes deeper than Go's own `t.TempDir`. Linux
     limits a unix socket's path to 108 bytes, so a test that binds a socket there can fail to bind under a long
     `TMPDIR` and is reported as skipped where Go passes it (`bufio`'s `TestCopyUnixpacket`, for example). Run
     converted test suites with a short `TMPDIR`, such as `/tmp`; 10 bytes or fewer leaves every socket path in
     range."
     The host's run root is now `go2cs-t/<8 hex>` (src/core/testing/TestHost.cs, RunRootParentName), so a
     t.TempDir's parent sits 21 bytes below the temp path, against 50 bytes plus the package name before.
     Measured on linux/amd64 at master 1e99f5bb44, bufio -tests -test-action all under the 19-byte
     TMPDIR=/tmp/c2s6-tmpdir-xx: the old host SKIPPED TestCopyUnixpacket ("bind: invalid argument", socket path
     116 bytes) and the package did not match; the new host PASSED it (82 bytes) and validated bufio at 81 + 1,
     the banked linux row. GolibTests' HostRunRootLengthTests is the guard (red at the old host: 55 bytes).
     Census of GOROOT's tests at go1.26.10: bufio's TestCopyUnixpacket is the only test that binds a socket inside
     t.TempDir; net, os and nettest bind theirs under os.MkdirTemp(""), which the run root does not touch, and
     unixpacket does not exist on darwin or windows. Residual, stated: the socket path is now 63 bytes plus TMPDIR
     against Go's 42, so a linux TMPDIR of 45 to 65 bytes still skips that one test where Go passes. -->

## A conversion keeps a Go build cache of its own

<!-- Measured 2026-11-20 on linux/amd64, go1.26.11, converter 47ce71a520, github.com/yuin/goldmark v1.7.13 with
     -recurse=module (11 packages): first run 33.0 s and 227 MB of cache, second run 7.3 s and no growth; the
     standard-library closure under the probe's flags is about 60 MB per target. A -recurse conversion of a 97-package
     module filled about 12 GB. Ruled by COORD 2026-11-20 09:41Z (board hh): a dedicated persistent cache, separate
     from GOCACHE.
     Measured the same day on one very large package of another module: its probe entries took about 2,273 MB
     (about 200 MB of compiled object per target). Plain-statement ask from COORD 10:19Z. -->
When `-stack-append` is on, go2cs runs `go build` (and `go test -c` for test files) with `-gcflags=-m` for each
target the standard library ships, for each package it converts, so it emits the same stack-append buffers Go makes. The option is on by
default only for `-stdlib` and `-tests`; a plain or `-recurse` conversion runs none of these builds and never
creates the cache unless you pass `-stack-append=on`
([`-stack-append`](CommandLine.md#option-stack-append)). Those builds go into their own cache, not your `GOCACHE`:
`go2cs/probe-cache` under the user cache directory, or the directory named by `-probe-cache` or `GO2CS_PROBE_CACHE`.
The first conversion builds the standard library there for each target, about 60 MB each, and later conversions of
any module reuse it. Each converted package adds its own entries, which grow with the size of its compiled code: about 5 MB
for a goldmark package, and about 2.3 GB for one very large package. The separate cache moves this cost out of
your `GOCACHE`; it does not make it smaller. The first conversion of a large module needs that much free disk
once (a 97-package module needed about 12 GB), and later conversions reuse it.

Go removes entries unused for five days. To reclaim the space at once, delete the directory; the next conversion
rebuilds what it needs:

```
rm -rf ~/.cache/go2cs/probe-cache
```

On Windows, the directory is `%LocalAppData%\go2cs\probe-cache`; on macOS, `~/Library/Caches/go2cs/probe-cache`.

If an entry in the cache is damaged, `go build` can replay no compiler output for a package and still succeed. go2cs
checks each answer for the output it must hold; when it is missing, or the build fails for any reason but the target
compiling none of the package's files, go2cs builds that package again with `go build -a`, which rewrites the entry,
and prints a WARNING that names the cache. If that build fails where the first one answered, the cache cannot be
trusted, and the conversion stops with an error asking you to clear the cache or pass `-probe-cache <dir>`. A package
that does not build for some target, which a `-recurse` module can have and the standard library does not, pays the
`go build -a` on every conversion, because the go command caches no failed build: several seconds for a large
package. In go2cs 1.26.11.1 and earlier, where these builds use your own `GOCACHE`, a damaged entry removed that
package's stack-append buffers with no warning.
<!-- 2026-12-11, seat PROBE-CACHE-SILENT-DROP (T34), claude/p4-probe-cache-silent-drop: stackAppendHarvestAnswer in
     src/go2cs/stackAppendHints.go; .claude/rules/converter.md route #9 has the measurements.
     The release named: 1.26.11.2 at the seat, 1.26.12.1 after the T34 merge of master d9b1b9f4d5, and 1.26.11.1 after
     P3's full read (20261211T210037Z): 1.26.11.2 never ships and 1.26.12.1 carries the fix, as the ISG entry rules.
     Read at nuget-1.26.11.1: its stackAppendHarvest returns "" on any cmd.Run error and sets no GOCACHE, so the
     same drop applies there through the user's cache. The cost sentence is P3's measurement of -a on net/http
     (8.5 s go build, 14.4 s go test -c, 4 cores). P4 kept one rule for every non-exclusion failure rather than skip
     -a on an error positioned inside the package: an import error is positioned there too, and whether a damaged
     dependency entry can surface that way is not measured, so the cost is disclosed instead. -->

With no user cache directory (neither `HOME` nor `XDG_CACHE_HOME` set), the cache is `go2cs-probe-cache-<uid>` under
the temporary directory, created with mode 0700. Because that directory is shared, go2cs uses it only while it is a
directory owned by you that no other user can open; otherwise the run stops before its first probe and asks for
`-probe-cache`. A run that does not probe, such as `-test-action build`, never needs the directory.

The separate cache is new in go2cs 1.26.12.1. go2cs 1.26.11.1 runs the same builds in your own `GOCACHE`, so they take
the same space there, and it has neither `-probe-cache` nor `GO2CS_PROBE_CACHE`.
`-stack-append` is new in 1.26.12.1: go2cs 1.26.11.1 runs these builds for every conversion.
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the probe cache landed in train 1 (claude/p4-probe-cache,
     merge dcfc9c99a1). At nuget-1.26.11.1, src/go2cs has no probe-cache flag or GO2CS_PROBE_CACHE, and the escape
     probe's go build runs with the caller's environment, so its entries go to the default GOCACHE. -->
<!-- 2026-11-24 (P5, train 12): the owner ruled the stack-append hint on by default only for -stdlib and -tests and off
     for plain and -recurse conversions, with -stack-append=on|off|auto (COORD 2026-11-24 17:50Z, on P5's scout). With
     the hint off, collectStackAppendHints returns before any harvest, so no probe build runs and the cache directory is
     never created (TestStackAppendOffRunsNoProbe, with the gate removed it reads 4 harvests and the cache created). -->

## <a id="by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go"></a>By default, `cap()` after appending to a slice that does not escape can differ from Go {#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go}

**Symptom.** In a program converted without `-stdlib` or `-tests`, `cap()` of a slice built by `append` inside one
function can read lower than Go's. Go 1.25 and later give the first `append` to an empty slice that does not escape a
32-byte buffer, so after `var x []int64; x = append(x, 1)` Go reads `cap(x)` as 4 where the converted program reads 1.
The slice's contents and length are always the same; only its capacity, and code that reads the capacity, differ.

**Cause.** Reproducing the buffer needs the Go compiler's escape decision for each `append`, which go2cs reads from a
`go build -gcflags=-m` per package and target. `-stack-append` controls it, and its default `auto` turns it on only for
`-stdlib` and `-tests`, where converted tests compare against Go's own, because those builds cost time and disk (see
[A conversion keeps a Go build cache of its own](#a-conversion-keeps-a-go-build-cache-of-its-own)). The buffer is a
heap array in the converted program, so turning it on changes what a program can observe, not its speed or its
allocations.

**Workaround.** Convert with `-stack-append=on` ([`-stack-append`](CommandLine.md#option-stack-append)) to reproduce
Go's capacities. A single standard-library package converted without `-stdlib` takes the same default; convert it with
`-stdlib <package>` or `-stack-append=on` to get the standard library's emission.

The default is new in go2cs 1.26.12.1. go2cs 1.26.11.1 emits the buffer for every conversion.
<!-- 2026-11-24 (P5, train 12), P3 review of 57f318f4b0 finding 3 and NIT 4, COORD 19:52Z: the owner's ruling
     (COORD 17:50Z) made the hint off by default for plain and -recurse conversions, and only the reference page said
     what that changes. Measured on P5's scout (COORD 2026-11-24 17:43Z, P5): of 42 behavioral projects with a buffer,
     41 printed identically with the hint off, and StackAppendBackingStore's 11 differing lines were all cap(). -->

## <a id="in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function"></a>In optimized code, `runtime.Caller` can report an earlier line of the calling function {#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function}

<!-- Measured 2026-11-22 on linux-x64 (.NET 10), go1.26.11, converter/generator at claude/c2-m1-test-noopt, with a
     converted program whose function keeps runtime.Caller(0)'s line in a local across a three-line method chain and
     then reads its own line from a slice literal; Go answers line+5. Release, default tiering: +5 on the first call
     and after 500 calls, 0 after 200,500 calls and a pause (tiered up). Release with DOTNET_TieredCompilation=0: 0 from
     the first call. Debug build: +5. Release with DOTNET_JITMinOpts=1: +5. Cost, crypto/sha256 over 64 MiB in the same
     program, two runs each: Release default 0.71 s, Release TieredCompilation=0 1.4-1.6 s, Release JITMinOpts=1
     23.4-23.9 s, Debug 26.7-27.1 s (Go: 63 ms). COORD 211538Z and the owner (212210Z) ruled: test functions only are
     compiled unoptimized; production keeps its optimizations, with these routes documented.
     Same-name calls, measured 2026-11-22 with a C# probe (three chained calls of one method, each callee reading its
     caller's StackFrame.GetILOffset): Release gives 5, 5, 5 under the tiered JIT, TieredCompilation=0 and JITMinOpts
     alike; Debug 7, 13, 18; Release IL in an assembly marked DisableOptimizations 5, 11, 16. A converted test chain
     read [23 23] under JITMinOpts and [23 24], Go's answer, with its test assembly compiled Optimize=false (COORD
     23:57Z, option 2: the test assembly switch, go.lib.symbols.targets). -->
A function compiled with optimizations can lose the exact position of a call it makes. A `runtime.Caller` that reads
that function's frame, from a function it calls, then reports the line of the function's first statement instead of
the line of the call. Go always reports the call's line. This is measured on `linux-x64` and follows from how .NET's
optimizing JIT records positions, so it is expected on every platform.

The loss needs a particular shape, measured here as a function that keeps `runtime.Caller`'s result in a variable
across a method chain written over several lines. Most functions report Go's lines. Under the default runtime
settings a converted program reports the right line until the JIT recompiles the function with full optimization,
which happens after it has run many times. With `DOTNET_TieredCompilation=0` it is compiled optimized from the start.

A `Release` build also gives every call in one statement the position of the statement. Two calls to the same function
in one statement, such as a method chain written over several lines (`b.On(1).` then `On(2)` on the next line), then
both report the line of the first call. This holds under every JIT setting, because the positions a frame can report
are fixed when the assembly is compiled.

With go2cs 1.26.11.1 or earlier a third case reports the statement's first line: a call that stands below that line and passes a string
literal to an `any` parameter, such as `entry("one", 1)` in an argument list written over several lines. Fixed in go2cs 1.26.12.1.

The lines of a panic's traceback and of `debug.Stack()` are read the same way, so they can be earlier ones too, in a function
that runs for the first time. For a panic in `*q = 12` below two other statements, the traceback of a `Release` build can
name the first of the three. In a function that ends in `_ = w.get(3)`, a call whose result is not used and whose method
panics, it can leave out the method and name its caller.
<!-- 2026-12-26 (R): three programs of Go's test/fixedbugs, issue4562, issue22083 and issue34123, differ from Go in this way
     only (docs/phase4/DATA-fixedbugs-conformance-2026-12-23.md). Measured in a small program at 41428c7ddc, windows/amd64, JIT,
     Release: line 57 for Go's 59 (the store) and 63 for 65 (a load); a Debug build answers Go's lines. -->

An index, a division or a nil dereference that panics on a later line of its statement is reported at the statement's first
line, in every build. The same holds for one behind a `/*line*/` comment inside an expression: Go reports the comment's file
and line there. Calls in these places have Go's position.
<!-- 2026-12-27 (P1): `_ = id(1) +`, `id(2) +`, `a[id(5)]` on three lines, and the three operations behind a comment, linux/amd64,
     Debug, with the cure of issues 188 and 54. -->

Converted Go tests are not affected. The test assembly go2cs writes for a package's tests is
compiled without optimization, so `t.Logf`, testify's failure locations and every other line read from test code match
Go, while the package under test stays optimized. To build a test assembly optimized, for a benchmark run, set the
MSBuild property `GoTestOptimize` to `true` (`-p:GoTestOptimize=true`). go2cs 1.26.11.1 compiles test assemblies
optimized and has no `GoTestOptimize`, so lines read from test code can show the same loss there.
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: GoTestOptimize (go.lib.symbols.targets) is in src at
     97cca467a2 and nowhere at nuget-1.26.11.1; it landed in train 6 (the C2 stack, claude/c2-m2-test-switch). -->


To get Go's lines in a program, use one of these, at a large cost in speed:
- a `Debug` build, which reports both cases as Go does: in the measurement above, about 38 times slower than the
  default `Release` build on a `crypto/sha256` workload;
- `DOTNET_JITMinOpts=1` in the program's environment, which keeps a `Release` build but turns off JIT optimization: it
  reports the call's line instead of the function's first statement, but not two calls of one function in one
  statement apart; about 33 times slower on the same workload.

<!-- Measured 2026-11-24 on linux-x64 (.NET 10), go1.26.11, P2's Δ cure seat at 27691240dc: Native AOT publishes of
     DeltaNameProjection (Go `frame: main.Δf 78`, AOT `frame: main.Δf 0`) and CallerLineCallSite (9 of 9 rows false
     against Go's true) under PublishAot=true. COORD 2026-11-24T05:20:52Z: same class as the 11-22 ruling; BOARD row
     "caller line under Native AOT reads 0". Measured 2026-12-23 (i9) on win-x64, go1.26.12: CallerLineCallSite 14 of 14
     lines false, CallerViaInterface 9 of 9 `.:0`, the same with DebugType=portable and NativeDebugSymbols=true, the
     symbol file beside the executable; a scratch program at 49aa7c3c2f reads file "", line 0, ok true and the right
     function name, and its log.Lshortfile line starts `:0:`. -->
Under Native AOT, `runtime.Caller` reports line 0 instead of the call's line, measured on `linux-x64` and `win-x64`;
on `win-x64` the file name it reports is empty too. A program that prints `filepath.Base(file)` and the line shows
`.:0` where Go shows `main.go:61`, and a line that `log` writes with `log.Lshortfile` starts with `:0:`. The function
name matches Go. No publish setting brings the position back: .NET 10's Native AOT compiler has no option for it, and
a program published with its debug symbols reports the same. Neither route above applies to a Native AOT program, so
for Go's lines run the program under the JIT with one of them.

## <a id="converted-tests-that-check-collection"></a>A converted test that checks an object was collected can fail {#converted-tests-that-check-collection}

<!-- 2026-12-20, lane G, client-go v0.37.0 converted at 16358a5f47 and run on linux-x64 with the -tests driver's host
     environment (DOTNET_TieredCompilation=0). transport: 7 TLS-cache tests (TestCacheLeak and kin) fail as built and
     the package passes whole with its host built GoTestOptimize=true. tools/cache: TestReflectorListExtract waits on
     a finalizer that never runs in both arms; full dumps and SOS gcroot name the holder, the test function's own frame,
     and the FullOpts JIT listing names the slots: the hidden return buffers of its two store.GetByKey calls
     (ValueTuple<object, bool, error>). COORD ruled 2026-12-20: the first case is a go2cs build choice and gets
     -test-optimize; the second is CLR liveness, disclosed in the object-lifetime class
     (docs/phase4/DESIGN-object-lifetime-disclosure.md). The helper-function workaround
     was measured the same day with a three-test probe module run through the driver on linux-x64: Go passes all
     three; as built the C# host fails all three; with -test-optimize a dropped local and the call moved into a
     helper pass, and the same call made in the test function still fails.
     A's read of 39100ebcae (COORD 2026-12-20): on windows-x64 a two-result call returning (*Thing, error) also stays
     live optimized, and so does `_, ok, _ := s.Get("k")` with the pointer discarded; observed behaviour, no JIT
     listing read, so the second case names multi-result calls and the platform it was seen on. The admission rule
     reads _test.go files only: a runtime.Caller helper in a non-test file or another package, or a log.Lshortfile
     line whose expected text is built at run time, is admitted, and optimized code then reports a call spread over
     several lines at the statement's first line (`two(\n Where(),\n Where(),\n)` reads 39 39 where Go reads 39 40). -->
Go's collector can take an object as soon as the running function stops using it. .NET can keep a reference alive in
a function's frame until the function returns. A test that drops its last reference to an object, runs `runtime.GC()`
and then waits for the object's finalizer, or counts what a cache still holds, can then wait until its deadline or
count one object too many. Two cases are known.

**A converted test function keeps its variables alive.** The test assembly go2cs writes for a package's tests is
compiled without optimization, so that lines read from test code match Go (see the section above), and a function
compiled without optimization keeps every variable alive until it returns. If a package's tests check that objects
are collected, build its test host optimized with [`-test-optimize`](CommandLine.md#option-test-optimize). go2cs
refuses the option for a package whose test files call `runtime.Caller`, `Callers` or `CallersFrames`, or hold a
`_test.go:NN` literal. It cannot see a test that reads caller lines through a helper elsewhere, such as in a non-test
file or another package, or that builds the expected text as it runs: do not list such a package, since optimized
code can report a call written over several lines at the line it starts on. The standard library's tests that need
the option are already built this way.

**A call with several results keeps them alive in the caller.** Even in optimized code, a call that returns more
than one result can keep its pointer results alive in the caller's frame until the calling function returns, also when
the caller discards them. This was seen with three results on Linux and Windows, as from
`func (s *Store) Get(key string) (any, bool, error)`, and with two results, such as `(*Thing, error)`, on Windows. In Go code you control, move the call into a small helper function that returns only what the caller needs: the
results then live in the helper's frame, which ends when the helper returns.

## <a id="inside-a-range-over-func-loop-kept-as-a-foreach-runtimecaller-names-the-enclosing-function"></a>Inside a range-over-func loop kept as a `foreach`, `runtime.Caller` names the enclosing function {#inside-a-range-over-func-loop-kept-as-a-foreach-runtimecaller-names-the-enclosing-function}
<!-- 2026-11-30 (P4): COORD inbox/P4 20261130T081124Z, from P4's pre-freeze inventory (COORD inbox
     20261130T080938Z-P4.md, item 4): the departure was written only in the Reference's Limits paragraph. The row
     RangeFuncFrameNames (behavioral, output compared with Go) prints the name runtime.FuncForPC reads in each converted
     body, and its keptFirst and keptOuter functions hold a kept loop whose body is not printed, since it reports the
     enclosing function. BOARD row 2026-11-30, P4.
     2026-12-28 (P4, issue 78): cured after 1.26.12.2. The conversion records each kept body's Go lines and name in the
     file's GoPositionMap record, and RangeFuncFrameNames now prints inside the kept bodies too. -->
**Fixed in the release after 1.26.12.2.** A frame on a kept loop body's lines takes the body's Go name. Under Native
AOT, which reads [no source line](#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function),
such a body still reports the enclosing function. What follows describes 1.26.12.2 and earlier.

**Symptom.** Inside the body of a `for … range` loop over an iterator function that converts to a `foreach`, such as
a loop with a `defer` in its body, `runtime.Caller` and `runtime.FuncForPC` report the function that holds the loop,
for example `main.f`. Go reports the loop body's own name, `main.f-range1`.

**Cause.** go2cs converts most of these loops to a call of the iterator, with the loop body as a function that takes
Go's name, so `runtime.Caller` inside it reports what Go reports. A loop with a `defer` in its body, a body that can
block, or one of the other forms the
[Reference](ConversionStrategies-Reference/labels-and-loop-variables.md#a-range-over-func-loop-converts-to-a-call-of-its-iterator)
lists, keeps the `foreach` form, and its body runs in the enclosing function's own frame. The loop bodies that do take
a name are numbered as Go numbers them, kept loops included, so only the kept body's own frame differs.

**Workaround.** None that keeps the program's behavior: moving the body into a function of its own changes when its
`defer` runs. Code that reads frame names sees the enclosing function's name for such a body.

In go2cs 1.26.12.1, only the kept loops differ. In go2cs 1.26.11.1 every range-over-func loop takes the `foreach`
form, so every loop body reports the enclosing function.

Tracked in [#78](https://github.com/ritchiecarroll/go2cs/issues/78).

## <a id="caller-depth-through-an-inlined-local-function"></a>A caller depth counted through inlined functions can land one or more frames off {#caller-depth-through-an-inlined-local-function}

<!-- 2026-12-20 lane G: client-go v0.37.0 rest, TestRequestLogging (io-reader, output, truncate, warnings), linux-x64,
     converted at 16358a5f47, -tests driver host environment (DOTNET_TieredCompilation=0). klog's WithCallDepth(7) from
     transformResponse names testing.go:2036 where Go names request_test.go:4226. A probe module mirroring the chain at
     master e1e1c70955: (*Request).request.func1.1, a local function called through a func value, is absent from
     runtime.Callers at TC0 and present under DOTNET_JITMinOpts=1, where the probe passes. No frame in the chain is
     marked NoInlining. COORD 2026-12-20: call-depth class (P4's A4' window), post-.5 unless sized small; BOARD entry
     of the same date. A's read of claude/g-sr-docs c8fceac7ec (COORD 2026-12-20) mirrored the chain on windows-x64:
     Go, Debug, Release under default tiering on first calls, and Release TC0 with JITMinOpts=1 list 8 frames; Release
     TC0 lists 5, with f, the done closure and the method request itself gone, so Caller(6) and Caller(7) run off the
     stack and answer line 0. The linux probe lost one frame (f). -->
`runtime.Caller(skip)` and a logger's call depth, such as klog's or logr's `WithCallDepth`, count frames. With
`DOTNET_TieredCompilation=0` the optimizing JIT can inline one or more small functions in the chain, such as a local
function called through a func value, the closure that calls it, or the method that calls that closure. The count then
lands as many frames further out than in Go: a log line names a caller further up, or a line in Go's `testing`
package, and when the count runs past the outermost frame it answers no line at all (line 0). Under the default tiered
JIT a function's first calls keep every frame; once .NET has compiled a busy function again with optimization, its
frames can be inlined in the same way. Code built without optimization keeps every frame, so a converted test's own
functions are not affected; a library it calls, built optimized, can be.

**Workaround.** The routes in
[the entry on optimized code above](#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function),
building without optimization or running with `DOTNET_JITMinOpts=1`, keep these frames too, at the cost it states.

## <a id="operand-order-limits"></a>In a few statement forms, a variable read beside a call can see its value from before the call {#operand-order-limits}

**Symptom.** A statement has an operand and also calls a function, and the converted program evaluates the operand before the
call where Go evaluates it after. It can then use the value of a variable from before the call, or panic before the call runs.

**Cause.** Go's specification fixes the order of the calls in a statement but not when the statement's other
operands are read against them. Go's compiler runs every call of the statement first and reads the other operands
after, and C# reads every operand left to right. go2cs moves a statement's calls ahead of it where a call can change
something an earlier operand reads, so most statements match Go
([Multi-Assignment and Evaluation Order](ConversionStrategies-Reference/multi-assignment.md#a-call-runs-before-the-plain-operands-of-its-statement)).
These forms keep C#'s left-to-right order:
- a comparison of two interface values that panics because their type has no `==`: `f(a == b, bump())` runs `bump` first in
  Go, and in the converted program it panics first. The conversion of a slice to an array, `[4]int(s)`, does the same;
- any other statement whose calls the converter cannot fully order: such a statement keeps C#'s left-to-right order
  as a whole, and none of its calls moves.
<!-- 2026-12-02 (P5, the pin census, COORD 20261201T235612Z MUST-FIX 1): retired the bullet "a statement in which a
     call whose several results pass straight into another call, such as `sum(two())`, would have to move, as in
     `x := g + sum(two())`." C2's spread chain (769bb7ecd3, which this branch carries through its merge of H 244f35da59) moves
     the spread call ahead of the read: the converted `y := g + sum(two())` prints 5 as Go does, held by the
     RetiredLimitationShapes behavioral row and by the control in TestKnownIssueOperandOrderKeptFormsStayUnhoisted
     (src/go2cs/knownIssueEmissionPins_test.go). The row's new arm prints 4 under the converter before that chain. -->
<!-- 2026-12-26 (P5, claude/p5-i32-case-and-package-order, issue 75): the bullets for a case expression and a package variable's
     initializer, and the paragraph for a division, moved to
     #a-case-expression-or-a-package-variable-reads-a-variable-before-the-call with their cure. The row
     CaseAndPackageOperandOrder holds them; TestKnownIssueOperandOrderKeptFormsStayUnhoisted pins the
     comparison that stays. -->

The opposite can happen in a generic function, to a value of a type parameter that becomes an `any` beside a call. With
`m` a `map[string]T`, `T` a `bool` and an `f` that sets `m["k"]`, `append([]any{}, m["k"], f())` holds the new value, and
Go holds the old one. A `return m["k"], f()` of a function literal does the same. Take the value into a variable first:
`v := m["k"]`.
<!-- 2026-12-23, P3's read of claude/c4-append-literal-results (finding 1, 20261223T064146Z), beside go run at 1.26.12 on
     linux/amd64; the same before that change. operandCopies.go takes a bare type parameter as not boxed by address. -->

**Workaround.** Make the call its own statement first, then read the variable: `b := bump()` and then
`x := pick(g, b)` reads `g` after the call in both languages.

Tracked in [#75](https://github.com/ritchiecarroll/go2cs/issues/75).

## <a id="a-multiple-assignment-that-panics-can-leave-other-values-than-in-go"></a>An assignment that panics can leave other values than in Go {#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go}

**Symptom.** An assignment panics part way, and the program recovers and then reads one of its targets, or returns one as
a named result. It can find another value there than in Go, and nothing reports it. An assignment that does not panic is
right. There are two forms, with `x` a slice of three elements:

- **A target panics.** In `x[1], x[3] = 4, 5` Go stores `x[1]` and then panics, so `x[1]` is 4. In the converted program
  `x[1]` keeps its old value, and so does `total` in `total, p.x = 9, 1` with `p` nil. A store to a nil map is right. In
  `v, x[3] = f()`, where `f` returns two results, the converted program can panic before it calls `f`: then `v` keeps its old
  value, and what `f` does is missing.
- **One target that panics.** In `x[k] = bump()` with `k` past the end, `p.x = bump()` through a nil pointer and
  `*p = bump()` through a nil `*int`, Go calls `bump` first and then panics on the target. The converted program can panic
  before the call, and then what `bump` does is missing. Where the right side panics as well, `x[k] = 7 / zero`, the
  program recovers the target's panic and not the division's.

**Cause.** Go evaluates the right side first, and then stores the targets from left to right. go2cs writes the first form
as one C# assignment, which finds the location of every target before it stores any of them. That form stays because a swap,
`a[i], a[j] = a[j], a[i]`, reads as it does in Go. In the second, C# finds the target before it evaluates the right side.

**Workaround.** Use separate statements in the Go: `x[1] = 4` and then `x[3] = 5`; `a, b := f()`, then `v = a` and
`x[3] = b`; `r := bump()` and then `x[k] = r`.

go2cs 1.26.12.2 or earlier also differs where
[a later value panics](#a-later-value-that-panics-leaves-an-earlier-target-stored), `n, v := 2, x[9]`.

Tracked in [#76](https://github.com/ritchiecarroll/go2cs/issues/76).
<!-- 2026-12-22, P1, from P3's verdict on claude/p1-order-and-address (its note 1, COORD 20261222T215026Z): the second
     form's list. Run beside go run at that seat's tip, linux: a named result reads 7 for Go's 1 with an index, 10/zero,
     i.(string), *p and p.v; a captured x, _ = 7, s[k] the same; a package variable with i.(string) and _ reads 9 for 1.
     As Go: x, y = 7, s[k] with two existing targets, a call that panics, and the workaround.
     2026-12-23 (C4's truth pass, COORD 20261223T024549Z): the target before `_` as a map element, a slice element and a
     field, linux at 6c4e43450c: the map gains 0:1 with *p, x[k], 7/zero and i.(string); x[0] and r.v are stored. As Go:
     two targets that both take a value, m[0], n = 1, *p and m[0], x[1] = 1, x[k]. -->
<!-- 2026-12-22 (C4 finding 13, COORD's ruling: a documented difference). C# evaluates every target of a deconstruction,
     `(x[1], x[k]) = (4, 5)`, before it stores the first value, and the targets are refs. The form stays because
     `a[i], a[j] = a[j], a[i]` has to read as it does in Go. Measured on linux/amd64 against go run at 1.26.12: the slice
     index and the nil pointer differ, the nil map and the separate statements match.
     The single assignment: 2026-12-22, COORD 20261222T185751Z. 41 forms run beside go1.26.12 at 7ccae01acc. Late there:
     an array or slice element whose index is a call, a nil pointer to an array, and a field or a dereference through a
     nil pointer that is a local variable; also `a[idx(k)] += bump()` on an array and `a[k], b = two()`. As Go: an index
     that is a plain variable, a package-level pointer, a nil map, and the two-statement form. -->
<!-- 2026-12-22, P1 (COORD 20261222T224526Z): one entry of two, this one and "A parallel assignment that panics leaves the
     variables before the panic unassigned". Neither was published and no page linked to the second, so its anchor is gone.
     The third form run again beside go run at d6674f77b3, bump a package function: late for a slice and an array with an
     index that is a plain local variable too, which the note above lists as right. As Go: a package-level slice or pointer,
     and bump a func literal in a local variable. -->

## <a id="two-goroutines-writing-one-map-are-not-always-caught"></a>Two goroutines writing one map are not always caught {#two-goroutines-writing-one-map-are-not-always-caught}

**Symptom.** A program writes one map from two goroutines without a lock. Go usually stops it with `fatal error:
concurrent map writes` and exit status 2. The converted program prints the same report and exits 2 most of the
time, but a race can also go unnoticed: the program finishes, and the map can be left missing entries or with a
damaged table. Now and then the damaged table fails first, and the program prints .NET's
`System.IndexOutOfRangeException` report instead of Go's text (still exit 2). A goroutine reading a map while another writes it is reported the same way, as Go's `fatal error:
concurrent map read and map write`, when the read notices it and its frame is still in the trace; with every
frame inlined, it reads as two writers do.

**Cause.** A Go map is a .NET `Dictionary` in the converted program, and golib reports Go's text when `Dictionary`
notices the race, or when the table the race damaged fails on its next resize. Go checks a flag on every map write.
That flag catches the race every time in our measurements, but it costs up to 5 percent on a map store under Native
AOT, so go2cs does not carry it. Go's own check is best effort too: it notices a race when it sees one, and does not
promise to see every one. Eight goroutines writing one map a million times each are reported in every run of a
program built for the JIT, and in none of a Native AOT build of the same program, which finishes with the map
damaged.
<!-- Measured 2026-12-01 (G, claude/g-map-race-text), Windows x64, H3 `concmap` (8 goroutines x 1M writes): at
     811b29ec79's classifier, Release JIT, 9 of 10 runs report Go's text, 1 completes; at the P3 033003Z fold, Release
     JIT 20 of 20 report it, and Native AOT (dotnet publish -p:PublishAot=true) 0 of 20: Dictionary noticed nothing and
     every run exited 0. GolibTests' shape (8 threads, distinct growing keys, 12 cores, Release JIT): 100 of 100 runs
     caught in the first round; 97 report Go's text, 3 end in an IndexOutOfRangeException whose every map and
     Dictionary frame was inlined away, which keeps .NET's text (FatalReport.ConcurrentMapFault). At 8dd2f46c34's
     classifier, the writer in a `_package` class as the GolibTests row has it: 13 of 300 runs end that way; the row
     keeps only Dictionary's own report (G, 2026-12-01, scratch racecatch2; P3 093048Z). The same shape under Native
     AOT with StackTraceSupport=false: 20 of 20 caught, every frame printed as `module!<BaseAddress>+0x...` (racecatch3),
     so AOT's 0 of 20 above is H3's shape, not every race. With a hashWriting
     flag on the store (an uncommitted arm), H3 10 of 10. RaceBench, best of 3, step a -> flag: JIT map[int]int store 6.52 -> 6.51 ns,
     lookup 4.81 -> 4.83; AOT store 8.06 -> 8.49 (+5.3%), lookup 9.39 -> 9.62 (+2.4%), map[string]int store
     35.6 -> 36.0 (+1.1%), lookup 35.8 -> 35.9. COORD's bar was 1 percent on JIT and AOT; the flag was not seated. -->

**Workaround.** Guard a map that more than one goroutine writes with a `sync.Mutex`, or use `sync.Map`, as Go
requires. To look for such races, run the Go program under `go run -race`.

## <a id="a-func-value-replaced-by-its-own-arguments"></a>A func variable called with arguments that replace it runs the old function {#a-func-value-replaced-by-its-own-arguments}

**Symptom.** A call through a func variable, a func field or an element has an argument whose call assigns that same
variable, as in `h.f(h.reset())` where `reset` sets `h.f`. Go calls the new function; the converted program calls the
old one.

**Cause.** gc reads a func value that runs no call itself after the arguments, and C# reads it before them. Moving the
arguments ahead of every call through a func field would make common code harder to read for a shape that is very rare.
A callee that runs a call, `runs()[0](one())`, keeps gc's order
([A spread call's callee or receiver runs before the spread](ConversionStrategies-Reference/multi-assignment.md#a-spread-calls-callee-or-receiver-runs-before-the-spread)).

**Workaround.** Evaluate the argument first: `n := h.reset()` and then `h.f(n)`.

Tracked in [#75](https://github.com/ritchiecarroll/go2cs/issues/75).
<!-- C3, 2026-12-22, found beside claude/c3-callee-value-order (Go's test/fixedbugs/issue50672.go). The Go specification
     orders the calls and leaves the read of the variable open; go1.26.12 reads it last. docs/DESIGN-operand-order.md
     already ruled that a func variable stays in place. Pinned by TestAFuncVariableStaysAheadOfItsArguments. -->

## <a id="a-method-named-like-its-struct-through-a-hidden-embed"></a>A method named like its own struct cannot be called from another package through an unexported embedded interface {#a-method-named-like-its-struct-through-a-hidden-embed}

**Symptom.** A package declares an unexported interface and an exported struct named like one of its methods, which
the struct gets by embedding it: `type writer interface{ Write() string }` and `type Write struct{ writer }`. Another
package that calls `w.Write()` on that struct, or puts the struct in an interface of its own and calls `Write`
through that, does not build. Go calls the promoted method.

**Cause.** A C# member cannot share its enclosing type's name, so go2cs-gen implements the promoted method
explicitly: interface dispatch reaches it, but a call by name does not. The embedded field that holds the method is
unexported, so it is internal to the declaring package's assembly, and another package cannot call through it either.
Either half alone converts: a promoted method named like its struct through an exported embed, or any other promoted
method through an unexported one.

**Workaround.** None in the calling package. The declaring package can add an exported method of another name that
calls the promoted one.

Tracked in [#148](https://github.com/ritchiecarroll/go2cs/issues/148).
<!-- G, 2026-12-15, the atlas #1/#8/#9 seat (claude/g-atlas-hops), P3's NIT2 on its shape read, ruled a Known issue
     entry by COORD. Measured on a throwaway probe (deleted): lib declares the interface `writer` and `struct Write`,
     main calls w.Write(). At the seat's base the call hops through the field, CS0122; with the seat the call names
     the struct's explicit member, CS1501. Through main's own interface, the generated value adapter forwards
     through the field at base (CS0122) and, with the seat, names the struct's own member, which is the explicit one
     (CS1501 in the adapter); both measured. Each half alone is pinned by the seat's rows,
     PromotedMethodNamedLikeStruct and PromotedThroughHiddenEmbed. -->

## <a id="an-unnamed-struct-behind-a-pointer-that-another-packages-function-makes-is-another-type"></a>An unnamed struct behind a pointer that another package's function makes is another type {#an-unnamed-struct-behind-a-pointer-that-another-packages-function-makes-is-another-type}

**Symptom.** Package `lib` has `func Ptr() any { return &struct{ X int }{1} }`, and package `main` asks
`lib.Ptr().(*struct{ X int })`. Go answers true. The converted program answers false, or panics where the assertion has no second
result. A slice or a map of such a struct, `[]struct{ X int }`, reads false in the same way, and so does a `case` of a type switch.
The struct itself, `lib.Val().(struct{ X int })`, is right, and so is a type that an exported function, variable or field of `lib`
names (`func Rows() []struct{ X int }`).

With go2cs 1.26.11.1 or earlier the pointer reads false inside one package too, where one function makes it and another asks. That
is fixed in go2cs 1.26.12.1. Where the struct names a type parameter, a generic function that returns `&struct{ X T }{v}` and another
that asks for `a.(*struct{ X E })`, it is fixed in a program (`package main`) that has no array among its type arguments, and
anywhere under a constraint of basic types (`~int | ~string`). Elsewhere the two still disagree, because C# writes `[2]int` and `[3]int`
as one type. They also disagree, in a program too, where the struct holds another unnamed struct or interface:
`struct{ In struct{ Y T } }`.
The struct written out with the type argument, `a.(*struct{ X int })` for `T` = `int`, reads false for the generic
function's value everywhere. The other way round is the same: a value written out, `&struct{ X int }{1}`, that a
generic function asks for as `a.(*struct{ X T })`, reads false.

**Workaround.** Give the struct type a name.

Tracked in [#84](https://github.com/ritchiecarroll/go2cs/issues/84).
<!-- 2026-12-24 (C3, J173). Measured on linux/amd64 beside go run at 1.26.12, at cc63af27b8 with the row PointerToLiteralAssert; one
     package with the published 1.26.11.1 too. The type parameter: found by P3, 2026-12-24 13:40Z (program D), J184, row
     GenericPointerToLiteralAssert and TestAssertedPointerLiftIsSharedWithoutArrays. -->

## <a id="a-value-method-through-a-nil-pointer-panics-with-the-wrapper-text"></a>A value method called through a nil pointer can panic with Go's wrapper text where Go prints the nil-pointer text {#a-value-method-through-a-nil-pointer-panics-with-the-wrapper-text}

**Symptom.** A struct `T` declares a value method `M`, a nil `*T` is converted to an interface that has `M`, and
`M` is called through that interface in the same function (`var s I = p; s.M()`). Both programs panic, but Go's
message can be `runtime error: invalid memory address or nil pointer dereference` where the converted program's is
`value method pkg.T.M called using nil *T pointer`. The panic value is a `runtime.Error` in both programs.

**Cause.** Go raises the `value method ...` text from the method wrapper it generates for `*T`, and go2cs raises the
same text wherever a nil `*T` reaches a declared value method through an interface: the adapter for a conversion in
the source, whether `T` is the package's own type or another package's (`time.Time` through `fmt.Stringer`), the
shells a type assertion or type switch builds, and `reflect`. When Go's compiler can see the dynamic
type at the call, as it can when the conversion and the call are in one function, it calls `T.M` on `*p` directly
and prints the nil-pointer text instead, so Go's message depends on its optimizer. A call in another function, such
as one taking the interface as a parameter that Go does not inline, prints the wrapper's text in both programs.

**Workaround.** Test a recovered panic as a `runtime.Error` rather than by its text.

Tracked in [#208](https://github.com/ritchiecarroll/go2cs/issues/208).
<!-- P4, 2026-12-16, class N of the client-go unit-test scout (COORD 161940Z ruling 3, option c; revised COORD
     204548Z after the reviewer measured that a //go:noinline callee taking the interface prints panicwrap in Go 3 of 3,
     so the nil-pointer text needs the call devirtualized inside one function). All three routes follow the rule:
     route 1, go2cs-gen ImplementGenerator's pointer adapter (ImplementGenerator.cs:1206 (`ValueMethodRecvCall`), and
     :1318 (`ValueMethodRecvCall`) for a struct of another package, fold 2 after the reviewer's MUST-FIX 235126Z);
     route 2, InterfaceShellEmitter's typed shell; route 3, golib GoShellBinding.Invoke (the Native AOT tier); and
     golib error<T>. Measured with go1.26.12, 3 runs each: NilPointerValueReceiverCall's conversion and call in one
     closure prints the nil-pointer text under Go, so that arm prints only that the panic is a runtime.Error.
     Pinned by NilValueMethodDynamicShell (routes 1 and 2; its nvlib sibling package and time.Time for a foreign
     struct), NilPointerValueReceiverCall (route 1), GolibTests NilValueMethodShellTests (route 3) and GenTests
     PointerAdapterValueMethodNilTests and ForeignPointerAdapterValueMethodNilTests (route 1). klog v2.140.0
     -tests: 12 verdicts failed on this text, all through route 2. -->

## <a id="package-initialization-outside-the-standard-library"></a>Package initialization outside the standard library: the limits {#package-initialization-outside-the-standard-library}
A package outside the standard library initializes as Go does: package `main`'s entry point
initializes every package of the program in Go's order before `main`
([Package-Level Variable Initialization Order](ConversionStrategies-Reference/variable-initialization-order.md)).
go2cs 1.26.11.1 initializes such a package when .NET first touches it. These limits remain.
**A package variable whose initializer starts a goroutine indirectly, and waits for it, hangs.**
*Symptom.* `var ready = start()`, where `start` reaches a goroutine only in one of the ways listed under Cause, and
that goroutine reads another variable of the package while `start` waits for its answer, never returns.
*Cause.* The converter moves an initializer out of the class's type initializer when it, or a function of the
package it calls directly, holds a `go` statement, hands a function to a package outside the standard library, or
hands one to a standard-library function that runs it on a goroutine (`sync.WaitGroup.Go`, `time.AfterFunc`,
`context.AfterFunc`, `iter.Pull`, and a few more). It does not move an initializer that reaches the goroutine only
through one of these:
- a call through an interface method, or through a function variable;
- a function handed to the other package inside another value: a struct field (`runner.Task{F: two}`), or a slice of
  functions (`[]func() int{two}`);
- a value of the package whose method the other package's goroutine calls (`runner.RunJob(job{})`);
- a function that a call returns, called at once (`runner.Starter()(two)`).

An initializer it does not move runs as a C# static field initializer,
inside the type initializer, and a second thread that reads a static field of the class waits until the type
initializer finishes. A goroutine that reads only its own arguments is not affected. *Workaround.* Do the work in an
`init` function (`var ready bool` and `func init() { ready = start() }`): `init` functions run outside the type
initializer. Or pass the goroutine the values it needs as arguments.
**With tiered compilation off, a package whose `init` starts a goroutine and waits for it hangs.**
*Symptom.* A program published or run with `DOTNET_TieredCompilation=0`, `DOTNET_TC_QuickJit=0`, or the same setting in its
project file or `runtimeconfig.json`, prints nothing and never ends. It needs a package outside the standard library whose
`init` function starts a goroutine and waits for it. `github.com/prometheus/client_golang` is one: its
`init` registers collectors that way. With .NET's defaults the program runs, in a Debug build and published with ReadyToRun
too. *Cause.* The optimizing compiler, when it compiles the program's own initializer, already loads the packages that
initializer names. So they initialize before the program has taken their initialization over, each inside its module
initializer, whose lock the goroutine waits on. *Workaround.* Leave tiered compilation and quick JIT on, as
[Tuning converted code](Tuning.md#net-runtime-settings) advises.
<!-- 2026-12-25 (H, for January), win-x64, packages of 90b6bccf64. caddy v2 stops at its start with TieredCompilation=0, 4 of 4
     runs, with and without ReadyToRun: dotnet-stack shows prometheus's init in Registry.Register's receive, under
     the module's static constructor and initPackageOnce, and the goroutine's worker thread in native frames. A 40-line module of the same shape
     hangs with TieredCompilation=0 (3 of 3) and TC_QuickJit=0; runs with the defaults, TC_QuickJitForLoops=0, TieredPGO=0,
     Debug and ReadyToRun. 1.26.11.1 hangs with the defaults and with TieredCompilation=0. Tried by hand in the emission: NoInlining on
     the [GoInit] import initializers of package_info.cs makes the module run with tiering off. -->
**Without a converted Go program, packages initialize in .NET's order.**
*Symptom.* In a library used from C#, in a converted program run from a host other than its own entry point (a C#
host, or the test host of a package `main`), and in the host that runs a package's converted tests (`-tests`), an imported
package still initializes before its importer, but two packages that do not import each other initialize in the
order .NET loads them, where Go sorts them by import path. An `init` function, or a package variable's
initializer, that starts a goroutine which calls the package and waits for it hangs there; in a converted test host,
only one that a test file declares does. *Cause.* With no Go `main`, each package runs its initialization from its
own module initializer, and a module initializer holds a lock that the goroutine waits on. *Workaround.* Do not
depend on the order of two packages that do not import each other; import the one that must come first. Start such
a goroutine on first use rather than from `init`.
**A dependency converted by an older go2cs initializes earlier than Go.**
*Symptom.* A package converted by go2cs 1.26.11.1 or earlier, referenced by a program converted by 1.26.12.1, runs its
`init` functions when the program's module initializers force it, before the program's other packages and so
before Go would. *Cause.* Such a package has no `ᴛᴛinit` for the program to call, so the program falls back to
forcing its module, as before. *Workaround.* Convert the dependency again with the same go2cs as the program.
**In a converted test package, a test file's relocated initializers run after the package's `init` functions.**
*Symptom.* A package variable declared in a `_test.go` file, whose initializer reads a variable declared later or in
another file, is assigned only after the package's own `init` functions have run; Go assigns it before them. An
`init` function in a production file that reads such a test variable sees its zero value. *Cause.* The test files
compile into the test assembly, which runs their relocated initializers from its own module initializer after the
production package's initialization. *Workaround.* Have the `init` function read the variable through a function
called later, or declare the variable in the file that reads it.

Tracked in [#105](https://github.com/ritchiecarroll/go2cs/issues/105) and [#161](https://github.com/ritchiecarroll/go2cs/issues/161).
Tracked in [#105](https://github.com/ritchiecarroll/go2cs/issues/105).
<!-- 2026-11-30, P5 W1+W2 seat (claude/p5-package-var-init), COORD 230247Z term 5. The first limit is hunt program
     m17 (a var initializer whose goroutine reads `limit`): seat converter rc 124 (timeout) where Go prints and exits
     0; the init-function form matches Go. The second is the library and -tests form of design B (hunt m21 and
     P3's depth-first note). The third is term 2's fallback (InitImportsGenerator). The fourth is P3's item 7.
     2026-12-01, P3 SHOULD-FIX 3: each limit's emitted shape is pinned. The first two by the converter test
     TestInitChainKnownLimitShapes, the third by GenTests InitImportsGeneratorTests, the fourth by
     TestPackageInitIsIdenticalFromEitherMode. 2026-12-01, m17 seat (claude/p5-m17-goroutine-init, COORD 123420Z): the
     first limit narrowed to an indirect start; a direct one relocates (row PackageVarGoroutineWaitInit, rc 124 before).
     P3 140035Z item 1, narrowed by COORD 141454Z: a function handed to a package outside GOROOT, or to a listed std
     function (goroutineStartingStdFuncs, from a census of GOROOT 1.26.11), also relocates (row
     PackageVarGoroutineForeignStart, rc 124 before); item 2: the interface-method start that stays is pinned in
     TestInitChainKnownLimitShapes beside strings.Map and slices.SortFunc, which must not relocate. P3 153956Z NIT:
     the four ways of handing code over inside another value (probe p3/p5m172/pa a-d) are named in the Cause; they
     fall outside the rule as COORD ruled it (a function-valued argument), so the interface-method pin covers the class.
     Since P3 MUST-FIX 1, a converted program's own test host and a C# host
     of a program run the program's initialization at once from its module initializer (initProgram), so the second
     limit now covers them too, as its Symptom line says: .NET's order, and the goroutine that waits from `init`. -->

## <a id="another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused"></a>Another package's unexported interface method, met through an embedded struct, is refused {#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused}

**Symptom.** Converting a package stops with error `GO2CS2016` at a conversion such as `lib.CallM(u)` or
`var j J = U{}`, where `U` embeds a struct from another package (`type U struct{ lib.T }`) and the interface declares
an unexported method of that package (`lib.I` with `m()`). Most such conversions work; three shapes are refused:

- `m` is not `lib.T`'s own, and comes from an unexported field that holds an interface: `type T struct{ impl }` in `lib`,
  where `impl` is an interface with `m`. A value of `lib.T` itself, converted in your package, is refused with it. One
  struct further down, `type T struct{ inner }` over `type inner struct{ impl }`, both work, but for a type
  of yours declared over it, `type D lib.T`;
- `U` embeds a generic type and `m`'s signature names that type's parameters: `type U struct{ lib.Box[int] }` with
  `func (Box[E]) m() E`;
- another package's generic type, or its generic function that takes a
  [shape witness](ConversionStrategies-Reference/generic-constraints.md#another-packages-witness-declaration-takes-its-pair-or-its-dynamic-witness-iδshapedyn),
  is instantiated at a type over a type parameter of the function or type around it: `lib.Holder[*box[E]]` inside
  `func build[E any]`. `lib.Holder[*box[int]]` converts.

A type argument checked against such an interface (`lib.F(u)` with `func F[X I](x X)`) is refused the same way. Where the
type argument is a pointer that takes a [constraint proxy](ConversionStrategies-Reference/generic-constraints.md#a-pointer-under-a-generic-in-place-or-another-packages-constraint-takes-the-proxy-too),
so is a `*lib.Box[int]` itself when `m`'s signature names `Box`'s parameters, and so it is as the type argument of
`lib`'s generic type.

**Cause.** Go names an unexported method by its package, so `U` can hold two methods `m`: `lib.T`'s, promoted, and one
`U` declares itself. `lib.I` is met by `lib.T`'s, which is internal to `lib`'s assembly. The converter records the fields
that lead to it, and the generated adapter reads them and calls that method through .NET's `UnsafeAccessor`
([how](ConversionStrategies-Reference/struct-embedding.md#another-packages-unexported-method-is-called-on-the-embed-that-has-it)).
It cannot read a field `lib` does not export. Where that field holds a struct, `lib`'s assembly has a method of `T`'s own to
call instead; for an interface it has none. And the generated code does not yet spell a method's signature over the type
parameters of a generic type in another assembly. For the third shape the converted program finds the adapter at run time
by the closed type, and only the types the source names in full are registered. The refusal cannot be downgraded with
`-warn`.

A `lib.Box[int]` that your package itself converts to such an interface of `lib`'s is not refused, since `lib` may supply the
adapter. When it does not, the conversion warns (`GO2CS2030`), and a call of `m` answers a zero value.

.NET looks the method up when the call first runs, so `lib` and the package that embeds its type have to come from matching
conversions. With a `lib` built from another one, which may have renamed or dropped the method, the call throws a
`MissingMethodException` that names the Go method and the assembly. Convert and build both again.

**Workaround.** Where you can change `lib`, let it convert the value: a function `func AsI(t T) I { return t }` in `lib`,
called as `lib.CallM(lib.AsI(u.T))`.

A type assertion or type switch can miss such a type, with no message, because it is decided when the program runs. For a
struct declared as a type that embeds another package's struct, the assertion to an exported interface of the package that
declares the method (`v.(lib.I)`) works from go2cs 1.26.12.1. These still read false where Go reads true:

- an assertion to an unexported interface, an interface literal (`v.(interface{ m() string })`) or a generic interface of
  `lib`'s, or to an interface over `lib.I` of a package that yours does not import, directly or not. `net.Buffers.WriteTo`'s `w.(buffersWriter)` is one: for a
  type that embeds `*net.TCPConn`, Go uses the connection's vectored write and the converted program takes the plain write
  loop. The bytes written are the same;
- any such assertion of a struct with no name (`struct{ lib.T }{}`);
- a type that reaches one of the interface's exported methods two or more embeds down, beside an embed of another package's
  struct that has a method of that name still further down, from an interface: `struct { lib.DecodesBelow; own }`, where `own`
  embeds the type that has `Decode`, and in `lib` are `type DecodesBelow struct{ Decodes }` and
  `type Decodes struct{ Decoder }`, with `Decoder` an interface;
- one of the three refused shapes above.

A value of the first refused shape is worse off when your type has a method `m` of its own: the assertion is true and calls
that one, where Go calls `lib`'s. It needs two unexported steps down to the interface: `type T struct{ lib.Outer }` over
`type Outer struct{ inner }` and `type inner struct{ I }` in `lib`. The pointer `&T{}` reads false.
<!-- 2026-12-24 (P2's finding, COORD's probe p2v at 2f38cb506a, windows/amd64): value "main's own", pointer "no I"; one step
     down (`type Direct struct{ I }`, `type Plain struct{ impl }`) is right for both. 1.26.11.1 calls main's own in all six.
     January, J146. -->

For a named type, a conversion in the package that declares it, `var _ lib.I = U{}`, makes the assertion to an exported
interface work where that conversion compiles. A pointer takes its own: `var _ lib.I = &U{}`.
<!-- 2026-12-24 (P2, claude/p2-jan-sealed-behind-field): a shape dropped, cured: one of the interface's unexported methods from
     an embedded interface, beside a struct's or below a field of the interface's name. The converter's
     TestSealedPairsThroughEmbed and row SealedInterfaceThroughEmbed (behind.go) hold it. 2026-12-24 (P2,
     claude/p2-jan-hidden-interface-field): what was left of it, cured too: `T`'s own m beside the one of an interface below
     an embed lib does not export. The value's assertion ran T's own m, silently, the pointer's read false, and a
     conversion was refused (GO2CS2016). Same row, beside.go. -->
<!-- 2026-12-23 (R, claude/r-sealed-two-depths, COORD 20261223T015134Z): two shapes dropped, both cured: several embeds with
     an exported method of the name, at different depths, and a pointer to a generic type (on the JIT; Native AOT not
     measured). The entry "An assertion can miss a pointer to a struct with unexported methods of one name from two other
     packages" went with them: the record is written at the declaration now. Rows SealedInterfaceThroughEmbed and
     UnexportedNameIdentity. What is left of the first shape is the third of the list: a record for it stopped a build
     (CS1929, P3's review of c46a7cd6f6). Converter besideUnrankedInterfaceMethod, TestSealedPairsThroughEmbed. -->

The refusal is new in go2cs 1.26.12.1. go2cs 1.26.11.1 converts such a conversion and calls the wrong method, or fails to
build with CS1929.

Tracked in [#148](https://github.com/ritchiecarroll/go2cs/issues/148).
<!-- 2026-12-23 (C2, COORD's order of that day, item 2): a sentence dropped that no release bears out. It said that 1.26.12.1
     refused every method m that returned a value or had a rival on U, with etcd's client as an example; that was a state
     of the branch before the refusal was narrowed. -->
<!-- 2026-12-22 (P2, claude/p2-foreign-unexported-promotion, COORD 20261222T003228Z): the refusal narrowed to a path the
     assembly cannot follow and a signature the accessor cannot spell. Record: foreignPromotionRecord.go; generator:
     ForeignPromotions.cs; row ForeignUnexportedPromotion, compared with go run. -->
<!-- 2026-12-22 (P2, claude/p2-sealed-interface-value, COORD 20261222T030904Z): two paragraphs dropped, both cured. (1) A
     method that returns nothing is recorded where its Go body holds a statement (methodActs), so a marker with an effect
     runs; the empty marker of generated gRPC code keeps its stand-in and its text. (2) lib's own value, converted in
     main to an interface lib has no record for (an unexported interface, a func or generic type, a deep embed), answered
     a zero value with no message: 20 of 27 conversions on a probe. Row SealedInterfaceForeignValue. The refusal of a
     path through an unexported STRUCT field went with it: lib's forwarder on the outer type is called. -->
<!-- 2026-11-27 (P4, fold of COORD 060053Z on P3's read 055910Z): the predicate narrowed to a rival or a returned value,
     so the sealed-marker idiom converts as it did before the refusal (behavioral row ForeignEmbedSealedMarker, compared
     with go run); the gate also reads multi-value sources, switch cases, map keys and delete, range assignment, and type
     arguments (unit table in foreignUnexportedPromotionRefusal_test.go). The first workaround was dropped: a forwarding
     method of U's own does not lift the refusal, since U still meets lib.I only through lib.T's m. -->
<!-- 2026-11-27 (P4, .5 seat, COORD 041242Z, ruled 042410Z). Census before the cut (go/types, every named type whose
     method set meets an interface's unexported method through a method of another package): std production + tests on
     linux, windows and darwin, 4 pairs, of which the one RECORDED conversion is crypto/internal/rand's reader ->
     drbg.DefaultReader through an INTERFACE field (correct, not refused); the behavioral corpus, 14 pairs, 0 recorded
     through a struct embed. The refusal: src/go2cs/foreignUnexportedPromotionRefusal.go. The full fix (the promotion
     path in the GoImplement record and a hidden accessor in lib) is post-.5 and G's. The bytes-written claim for
     net.Buffers.WriteTo: its fallback loop writes each buffer in order (net.go). The false assertion is read from the
     emission (no adapter for the pair implements buffersWriter; the test package records only testMockTCPConn -> net.Conn),
     not from a run. -->

## <a id="an-interface-with-unexported-methods-of-one-name-from-two-packages-does-not-build"></a>An interface with unexported methods of one name and different signatures, from two packages, does not build {#an-interface-with-unexported-methods-of-one-name-from-two-packages-does-not-build}

`type Both interface { lib.A; Sealer }`, where `lib.A` has an unexported `seal() string` and your package's `Sealer` a
`seal(n int) (int, bool)`, has two methods in Go, since each belongs to its own package. The converted interface's helper
classes have one method per name, and the build stops with CS0535, or with CS0738 where only the results differ. It makes no
difference whether your package's method comes from an embedded interface or is declared in `Both` itself. **Workaround:** give
the method in your package another name.

With go2cs 1.26.12.1 or earlier, two methods of the same signature do not build either (CS0111) when both come from embedded
interfaces. That is fixed on master after go2cs 1.26.12.1, in the converter; on 1.26.12.1, declare the method in the interface
itself (`interface { lib.A; seal() string }`).

Tracked in [#112](https://github.com/ritchiecarroll/go2cs/issues/112).
<!-- 2026-12-22 (C4, claude/c4-unexported-name-identity): measured on linux/amd64, before that seat and with it. A STRUCT with
     both methods is right (row UnexportedNameIdentity). -->
<!-- 2026-12-27 (C4, claude/c4-fix-two-unexported-of-one-name; issue 112): the interface declares its own package's method, and the
     other package's stays where it is declared (writeMergedEmbeddedMethods). Row UnexportedNameIdentity, twomethods.go. The two
     signatures: the shells of InterfaceShellEmitter.cs take one method per name, and without a shell an assertion would be false
     with no message, so they stay loud. Measured on linux/amd64 beside go run at 1.26.12. -->

## <a id="a-method-bound-on-a-nil-pointer-panics-at-the-call"></a>A method bound on a nil pointer to a struct that embeds the method's type panics at the call, not where it is bound {#a-method-bound-on-a-nil-pointer-panics-at-the-call}

**Symptom.** With `type inner struct{ n int }`, `func (i *inner) Name() string` and `type outer struct{ inner }`, a nil
`p` of type `*outer` and `f := p.Name`, Go panics with a nil pointer dereference at that line, because the method's
receiver is the address of the field `p.inner`. The converted program binds `f` and panics when `f` is called. A program
that binds the method and never calls it runs on. A direct call, a deferred call and a `go` statement panic where Go does.

**Workaround.** Test `p != nil` before you bind the method.
<!-- 2026-12-26 (P6, J378): `var f = () => pʗ1.Name();` for a plain pointer variable. A checked temporary in front of it would
     stand before every `f := t.Errorf` on a *testing.T. A path through an embedded POINTER has the temporary already, and
     takes the check there. -->

## <a id="method-value-past-unexported-embed-refused"></a>A method value bound past another package's unexported embed is refused {#method-value-past-unexported-embed-refused}

**Symptom.** Converting a package stops with error `GO2CS2026` at a method value such as `read := p.Read`, a deferred
call such as `defer p.Show()`, or a `go` statement's call, where `p`'s method is a value-receiver method promoted
through a pointer embed that lies past an unexported embed of another package: `type h struct{ *lib.In }`, with
`type In struct{ *counter }` in `lib` and `Read` declared on `counter`. The diagnostic names the binding, the method,
the unexported embed and the pointer embed. A deferred or `go` statement's call of a POINTER-receiver method promoted
through a pointer embed past such an embed is refused the same way: `defer h.Inc()` over `type h struct{ *lib.PtrIn }`,
with `type PtrIn struct{ *counter }` in `lib` and `Inc` declared on `*counter`, and so is one that returns a result,
`defer h.N()`, whose earlier closure form built but read the pointer when the deferred call ran. So is a method value
of such a pointer method, `f := h.Inc`, and a deferred, spawned or bound pointer method declared on a value embed
below another package's unexported POINTER embed: `defer x.Add()` over `type x struct{ *lib.Row }`, with
`type Row struct{ *cell }` and `type cell struct{ Tally }` in `lib` and `Add` declared on `*Tally`.

**Cause.** Go binds a copy of the value the method is declared on, reached through the pointers when the binding
runs, so a later write through the pointer does not change what the bound method reads. That value is reached only
through `lib`'s unexported embed `counter`, which C# keeps `internal` to `lib`'s assembly, and stopping the walk at
`lib.In` would copy the pointer and share the value Go copies. So no binding the converting package can write takes
Go's copy, and the package is refused rather than written to fail at the C# build (CS0122). A plain call (`p.Read()`)
converts and runs as in Go. A binding converts too when the path past the unexported embed reaches an exported field
that Go promotes onto the struct (`ch.Total` through `type Chain struct{ link }`, `type link struct{ *Tally }`), or
holds only value embeds from there on (`type Plain struct{ counter }`). For a deferred or spawned pointer method Go
binds the pointer embed itself, `*counter`, when the statement runs; the walk to it names the unexported embed, and the
generated forwarder on `lib.PtrIn` would read the pointer when the deferred call runs instead, so a later `Swap` of the
embed would move the call. The same holds for a method value, and for a method on a value embed below that pointer,
whose final receiver lies inside the pointee the unexported embed points at. It converts where Go promotes an exported
pointer embed past the unexported one (`defer h.Plus()` through `type Chain struct{ link }`, `type link
struct{ *Tally }`), and where the unexported embed is a VALUE below the last pointer, which the generated forwarder
walks inside the pointee the statement already read (`bump := p.Bump` over `type Plain struct{ counter }`).

**Workaround.** Call the method inside a func literal, `func() int { return p.Read() }`. It reads the value at each
call, not at the binding, so bind it where no write follows, or copy what it needs first. For a deferred pointer method,
`defer func() { h.Inc() }()` likewise reads the pointer when the deferred call runs, and `func() { h.Inc() }` does for
a method value.

**Cure.** go2cs-gen could emit, in `lib`, a binder on the struct that holds the unexported embed, which copies the
value where the embed can be named. That is planned for a later release.

Tracked in [#148](https://github.com/ritchiecarroll/go2cs/issues/148).
<!-- 2026-12-16, P2, seat AL2 claude/p2-method-value-past-pointer (COORD 002741Z; ruling 011028Z: class B is refused
     by name for .5 because the atlas census found no site). Census by the converter's own predicate
     (pointerPromotedValuePath, then nameablePromotionPath keeping the whole path; a measurement harness, never
     committed; positive control the row PromotedPointerEmbedUnexportedTail at its red commit, 3 sites found of 3):
     0 sites in std on linux, windows and darwin, 0 in std with tests on linux, 0 in client-go v0.37.0, and 0 in the
     package closure of each of the target atlas's top 100 modules (modules.tsv ranks 1-100; 29,589 package loads;
     docker/docker loads only with cloudflare/cfssl pinned to v1.6.5, and 16 of its 2,077 packages kept load errors;
     its 2 plain calls of the shape are not this route and convert). The row was
     red at its base with CS0122 x4. Refusal in src/go2cs/methodValuePastPointerRefusal.go, pinned by
     TestMethodValuePastPointerSites (9 refused shapes, 4 converting) and the command-line test. -->
<!-- 2026-12-16, P2, NOTE 2 seat claude/p2-promoted-pointer-defer fold (P3 170100Z SF1): the deferred and spawned
     pointer-method form joined the refusal. Census by the converter's own predicate (pointerPromotedBoxPath with a
     foreign unexported hop; a measurement harness, never committed; positive control a probe module, 2 converting
     and 4 refused sites found of 2 and 4): 0 sites in std on linux, windows and darwin, 0 in std with tests on linux.
     At the seat tip the refused forms were CS0122 (`hʗ1.PtrIn.Value.counter.Inc`) or CS1503. Pinned by
     TestMethodValuePastPointerSites (4 refused shapes added, 3 converting) and TestDeferredPointerMethodPastPointerText. -->
<!-- 2026-12-16, P2, uniform-rule cut claude/p2-promoted-value-embed-defer (COORD 191851Z, 195716Z): a method value
     of a pointer method past such a hop, and a pointer method on a value below another package's unexported pointer,
     joined the refusal. Census by the converter's own predicate (refuseMethodValuesPastPointer at the cut; a
     measurement harness, never committed; positive control a probe module, 3 refused sites found of 3): 0 sites in
     std on windows, linux and darwin, and 0 in std with tests on all three. Pinned by TestMethodValuePastPointerSites
     (5 refused shapes added, 3 converting) and TestPointerMethodValuePastPointerText. -->

## <a id="a-method-promoted-through-hidden-fields-of-two-other-packages"></a>A method promoted through hidden fields of two other packages cannot be called from a third {#a-method-promoted-through-hidden-fields-of-two-other-packages}

**Symptom.** A package declares an exported struct over an unexported interface it embeds:
`type Inner struct{ decI }` in lib2. A second package holds that struct inside an unexported struct of its own and
exports a struct over that: `type chainHolder struct{ lib2.Inner }` and `type Chain struct{ chainHolder }` in lib.
Go promotes `Decode` to `Chain`. A third package that calls `c.Decode()` on a `lib.Chain`, embeds `lib.Chain` and
calls `Decode` through it, or converts a `lib.Chain` to an interface with `Decode`, does not build (CS1061 at the
call, CS0117 in the interface adapter).

**Cause.** The middle package cannot name the first package's unexported interface, so it records nothing that
ties `Chain` to the promoted method, and go2cs-gen writes `Chain` no member for it. The caller cannot walk to
`Inner` either: the field between them is unexported, so it is internal to the middle package's assembly.

**Workaround.** None in the calling package. The middle package can declare an exported method that calls the
promoted one, `func (c Chain) Decode() string { return c.chainHolder.Decode() }`; with it, the third package's
call, embed and interface conversion build and run as in Go.

Tracked in [#148](https://github.com/ritchiecarroll/go2cs/issues/148).
<!-- 2026-12-16 (G, NOTE2 seat, COORD's order to disclose and pin the chain found in the SF1-NOTE1 read). Measured
     on a three-package row, plain and with the workaround, against go run: at the SF1-NOTE1 converter and
     go2cs-gen the plain row fails in main (CS1061 x2, CS0117 x2) and the workaround matches go run. Before
     SF1-NOTE1 the middle package recorded the promotion through lib2's decI and failed to build itself (CS0122),
     with or without the workaround; this entry describes the shape once both seats land. Pinned by
     TestPromotionChainThroughThreePackagesPinned (src/go2cs/promotionChainThreePackagesPin_test.go), which holds
     on either side of SF1-NOTE1 and turns red when lib records the chain through something it can name. -->

## <a id="struct-load-cycle-refused"></a>A struct that reaches itself through an embedded generic type is refused {#struct-load-cycle-refused}

**Symptom.** Converting a package stops with error `GO2CS2021`, naming the types in a cycle and the field that closes
it. The package declares a struct that holds, by value, another struct, which holds the first one, and the field that
closes the cycle EMBEDS a generic type, of the package or of another one, instantiated with a type in the cycle:

```go
type Wrap[T any] struct{ items []T }

type A struct{ b B }
type B struct{ Wrap[A] }
```

A named field, `kids Wrap[A]`, converts. It is refused only where the generic type's constraints admit no other type in place of
`A`: one that names another type parameter (`[S ~[]E, E any]`), or the parameter itself (`[T Less[T]]`).

Every other such cycle converts: go2cs stores the slice, array, map, channel or generic type that closes it in a form .NET loads,
and the value reads, writes, copies, compares and reflects as Go's does. That covers a named field of any struct
(named, generic or anonymous; one named like its own struct too) and the value of a named slice or channel type, so
the ordinary tree converts:

```go
type Node struct{ kids Nodes }
type Nodes []Node
```

So do protobuf's descriptors (`type Messages struct{ List []Message }`, with `Message` holding a `MessageL1` that
holds a `Messages`) and `k8s.io/kube-openapi`'s `spec.Schema` and `spec.SchemaProps`.

**Cause.** Go allows the cycle, since a slice or map holds its elements by reference. go2cs emits each of those types
as a C# struct, and a slice, array, map or channel as one of golib's generic structs. .NET's type loader refuses a
value type that reaches itself through another value type and a generic struct, whatever the generic struct holds,
with a `TypeLoadException` that names no reason, the first time the type loads. For a converted package that is its
first use, before `main` runs. go2cs refuses the conversion rather than write a package that cannot load. .NET 11
behaves the same; the runtime's tracking issue is
[dotnet/runtime#130068](https://github.com/dotnet/runtime/issues/130068).

A struct that reaches only itself loads, so `type Node struct{ kids []Node }`, a slice held directly, is not affected,
and neither is a cycle through a pointer, an interface or a function. A named map or array type is not affected
either: go2cs already holds a named array's value, and a named map whose value holds the map itself, by reference.

Of a generic type .NET refuses the field's declared type, `Wrap<A>`, itself. go2cs stores a named field as the same generic type
over another type, which has the same layout. An embedded field keeps its own type, since the methods and fields that Go promotes
are generated from it.

Only a true cycle is refused. Each instantiation of a generic struct is its own type to .NET's loader, so a package
that holds one generic struct at several unrelated instantiations, with no type reaching itself, converts:

```go
type Expected[T any] struct{ Valid bool; Value T }

type Options struct{ Exec Expected[[]string]; Dynamic Expected[bool] }
type Fields struct{ Content Expected[Options] }
```

<!-- 2026-12-13 (G, claude/g-cycle-generic-inst): the refusal keyed every instantiation by its generic definition, so
     the shape above was refused (typescript-go's internal/packagejson, found by i9 on the TypeScript conversion at
     master 88a8e5dd5c). A plain C# probe on .NET 10 loads it, and a cycle through those instantiations still throws.
     Pinned by the UnrelatedInstantiationsLoad behavioral row (Output compared with Go) and TestStructLoadCycleRefused's
     three admitted and two refused generic-instantiation cases. -->

**Workaround.** Give the embedded field a name, `kids Wrap[A]`, and select through it. Or make one link of the cycle a pointer
(`*Wrap[A]`), or hold the slice in the struct directly (`kids []A` in place of `Wrap[A]`).

Tracked in [#149](https://github.com/ritchiecarroll/go2cs/issues/149).

<!-- 2026-12-27 (C4, claude/c4-fix-struct-load-cycle): a named field of a generic type is stored over a stand-in, Wrap<EmptyStruct>
     for Wrap<A> (structStandIn.go, GoTwin.Shape), and a blank field as a twin. A C# probe on .NET 10, linux/amd64, one shape beside
     the other: Wrap<A> throws, the stand-in loads, with the same size and field offsets, under Native AOT as well; reading and
     copying cost the same. An embed was tried and taken out: the interface adapters, the pointer accessors and the promotion through
     another package's struct each look for a field of the embed's own type. Row StructLoadCycleGeneric. -->

<!-- 2026-12-10 (G, O2 restack fold of P3's read of 332abce09a, COORD's ruling (b)): a blank field closing the cycle
     was counted as a twin by the refusal's simulation (twinEligible) while emission never twins it (structFieldTwin),
     so a shape the earlier refusal named converted to a plain field the loader refuses at first load; it is refused
     again, pinned by TestStructLoadCycleRefused "through a blank field". A twin whose field takes the collision
     rename (Go Kids in struct Kids, C# ΔKids) now stores behind its C# name (ᵂΔKids): go2cs-gen named the twin's
     members from the attribute's Go name and golib closed a generic twin's type by it, so neither found the renamed
     property; both now read the storage. The twin storage also carries the field's dims comment, and a twinned
     map's key dims are read from its property. Behavioral StructLoadCycleFieldTwins gains the renamed twin (plain,
     generic, promoted into a struct of its name) and the two dims lines. -->

<!-- 2026-12-07 (G, O2b, claude/g-clr-named-wrapper-twin; COORD's ruling on G's mechanism post): a named slice or
     channel type's own value closing such a cycle is stamped [GoTwinValue] and go2cs-gen stores the wrapper's m_value
     as its layout twin behind a private ref property; a field of a generic struct is a twin field whose
     [GoTwinField] names the unbound generic (CS0416), closed through the Go-named property; a field of an anonymous
     struct is keyed by its lift; a named array is no by-value link (its wrapper holds a StrongBox), which the
     simulation had refused falsely. What stays refused is the generic-type hop, split as O2c (a shape twin of the
     generic struct, valid only for a T-layout-free one). Behavioral NamedWrapperLoadCycle prints go run's output in
     all four phases; TestStructLoadCycleRefused and TestStructTwinFieldsChosen pin the shapes. -->

<!-- 2026-12-06 (G, O2a, claude/g-clr-struct-twin-fields): a field of a non-generic named struct closing such a cycle is
     stored as golib's layout twin (GoSliceCell, GoArrayCell, GoMapCell, GoChanCell: non-generic, the same fields in
     the same order as slice<T>, array<T>, map<K,V>, channel<T>), reached as a get/set property of the Go name; the
     refusal keeps only what a field twin cannot cure. Behavioral StructLoadCycleFieldTwins prints go run's output byte
     for byte (writes through every addressable form, copies sharing the backing array, reflect, DeepEqual,
     Comparable, %v and %+v, a JSON round trip, an array of slices, a channel). protobuf v1.36.12 converts with no
     GO2CS2021 and passes package initialization; its next wall is ProtoReflect's message-state view (W10). Target
     Atlas top 25: the 3 refused packages (7 types) are all field-cured; O2b takes the named-slice shape. -->

<!-- 2026-12-06 (G, W9; OWNER ruled "Diagnose now + fix in .5", COORD dispatch 2026-12-06): the refusal is
     src/go2cs/structLoadCycleRefusal.go (GO2CS2021), pinned by TestStructLoadCycleRefused (8 refused shapes, 8
     admitted). The loader rule was measured one shape per process (19 shapes, .NET 10.0.11 and .NET 11.0 RC3
     11.0.0, identical verdicts): an EMPTY generic struct Phantom<A> throws, so instantiation, not layout, is the
     trigger; the direct form S{G<S>} was fixed in .NET 8 (dotnet/runtime#6924). Emission control: 6 one-case Go
     programs through go2cs at 589366068f, the 3 predicted to throw threw TypeLoadException and the 3 predicted to
     load loaded. Census (go/types, tests loaded, after the map-holder cure): std 0 on windows/amd64, linux/amd64 and
     darwin/arm64 (32,671 named types); behavioral 0 of 1227 rows (SelfContainingMapHolder 3 raw, 0 cured); Target
     Atlas top 25 @latest, 3 distinct cycles: protobuf v1.36.12 filedesc (reached by 7 of 25 modules),
     kube-openapi spec.Schema|SchemaProps (via apimachinery v0.37.3 and client-go), and apimachinery's own
     strategicpatch test types. protobuf's runtime wall: TypeLoadException on filedesc_package+Message in package
     initialization. The cure (O2, a non-generic layout twin per closing field, exposed as ref slice<T>) is the .5
     seat stacked on this one. -->

## <a id="a-defined-type-over-another-packages-func-or-struct-alias-is-refused"></a>A defined type over another package's func or struct alias is refused where the alias has unexported names {#a-defined-type-over-another-packages-func-or-struct-alias-is-refused}

**Symptom.** Converting a package stops with error `GO2CS2023`, naming each declaration of a defined type over another
package's alias of a func or struct literal type, where that literal has a field, a method or a type that the other package does
not export:

```go
// package lib
type STA = struct{ M, count int }
type FA = func(hidden) bool

// package main
type DST lib.STA
type DF lib.FA
```

**Cause.** go2cs declares a defined type over an alias as it declares the type over the literal the alias names: `type DF
func(int) bool` is a delegate, `type DST struct{ M int }` a struct with its field. The names above cannot be written in this
package, in Go as in C#, and a wrapper of the alias could not be called or have its fields read. So go2cs refuses it.

**Workaround.** Declare the type in the package of the alias, or export the names.

With go2cs 1.26.12.1 or earlier, every defined type over another package's func or struct alias is refused, unexported names or
not. That is fixed on master after go2cs 1.26.12.1, in the converter; on 1.26.12.1, declare the type over the literal
(`type DF func(int) bool`), or declare the alias in the package that defines the type.

Tracked in [#116](https://github.com/ritchiecarroll/go2cs/issues/116).

<!-- 2026-12-11 (P2, DEFINED-ALIAS seat, COORD ruling 133807Z option 3): the refusal is
     src/go2cs/definedOverAliasTargetRefusal.go, pinned per kind by TestDefinedOverAliasTargetRefused. Census of
     `type T A` over an alias of a literal, std / behavioral / the client-go closure: 0 for every kind (P2 032536Z),
     so no package converted today is refused. P3's full read (205455Z) found the pointer was never this class: base
     already declared `type LP lib.PA` as `partial class LP /*ж<nint>*/` through visitIdent's definedOverNamedPointer,
     written through; it left the refusal, and the row's LP line pins it. -->
<!-- 2026-12-27 (C4, claude/c4-fix-defined-over-foreign-alias; issue 116): the literal is written from the go/types type
     (aliasTargetLiteral.go) and takes the alias's place before the conversion. Row DefinedOverForeignLiteralAlias;
     TestDefinedOverAliasTargetRefused has the refusals that are left. -->

## <a id="an-interface-method-that-writes-an-unnamed-struct-out-does-not-build-in-every-package"></a>An interface method that writes an unnamed struct out can fail to build in another package {#an-interface-method-that-writes-an-unnamed-struct-out-does-not-build-in-every-package}

**Symptom.** Package `lib` has an interface with a method that writes an unnamed struct out:

```go
type Face interface{ Get() struct{ A int } }
```

Two uses of it in another package do not build:

- A type of that package that has the method is given to the interface: `func (x impl) Get() struct{ A int }` and
  `var f lib.Face = impl{5}` (CS0029).
- A generic struct of that package, `type Box[T lib.Face] struct{ V T }`, with a pointer as its type argument,
  `Box[*lib.P]` (CS1056, "Unexpected character '«'", in `package_info.cs`). go2cs 1.26.11.1 refuses this one with GO2CS2005.

A type of `lib` itself builds in the interface, in a generic function and, by value, in `Box`.

**Cause.** Each package gives an unnamed struct a C# type of its own, and the two packages do not use the same one here.

**Workaround.** In the package of the interface, give the struct a name with an alias, and use that in the method and in the
types that have it: `type Un = struct{ A int }`, `Get() Un`, and `func (x impl) Get() lib.Un` in the other package. It
stays the same type for Go, so callers do not change.

Tracked in [#158](https://github.com/ritchiecarroll/go2cs/issues/158).
<!-- 2026-12-25 (P6, with the cure of J289 and J291, whose two entries this one replaces: an `unsafe.Pointer` and an alias
     of an unnamed type in a constraint of a generic struct build now, row WitnessFuncMapTypes). What is left of J291's entry
     is this form, which 1.26.11.1 does not build either. Run on linux/amd64 beside go1.26.12 with the cure and with the
     converter and packages of 1.26.11.1: the type in main and in lib; the interface, a generic function and a generic struct;
     a value and a pointer. The workaround run with a value and a pointer in the interface and in the generic struct; with
     1.26.11.1 with a value, because it refuses the pointer. -->

## <a id="another-packages-constraint-handed-to-a-narrower-one-does-not-build"></a>A type parameter under another package's constraint, handed to a function of your own that asks for less, does not build {#another-packages-constraint-handed-to-a-narrower-one-does-not-build}

**Symptom.** The converted package fails to build with CS0314 at the inner call:

```go
type namer interface{ Name() string }

func own[T namer](t T) string    { return t.Name() }
func two[T lib.Wide](t T) string { return own(t) } // lib.Wide has Name and Size, and does not embed namer
```

Two constraints of one package that are each handed to the other fail in the same way, at the second call. With a constraint of
your own in place of `lib.Wide` the call builds, and so does a call of another package's function.

**Cause.** Go compares the methods. C# asks that the interface `lib.Wide` names `namer`, and go2cs can add that name to an interface
of the package it converts, not to another package's, and in one direction only.

**Workaround.** Embed the other package's constraint in one of your own: `func two[T interface{ lib.Wide }](t T) string`. For the
pair, use one constraint in both places.

<!-- 2026-12-27 (C4, found beside issue 152): converted and built on linux/amd64 at claude/c4-fix-mixed-constraints, beside
     go1.26.12; the workaround was built and run. -->

## <a id="a-few-generic-shapes-declared-inside-a-function-do-not-build"></a>A few generic shapes declared inside a function do not build {#a-few-generic-shapes-declared-inside-a-function-do-not-build}

**Symptom.** The converted package fails to build (CS0234, CS0246, CS0314, CS1503, CS1061 or CS0029) at one of these Go shapes:

- a type declared inside a generic function that holds a package-level generic type over the function's type parameter,
  where that type's constraint has methods: `func wrap[S labeler](v S) { type loc struct{ h holder[S] } }` with
  `type holder[S labeler] struct{ v S }`;
- a local alias of an anonymous struct over the function's type parameters:
  `type pair = struct{ K K; V V }` inside `func f[K comparable, V any]`;
- a value of an anonymous struct returned by a generic function passed where the same struct is spelled with
  concrete types: `plain(r[0])` with `r := pairs("a", 1)` and `func plain(e struct{ Key string; Val int })`;
- a map, slice or generic type over an unnamed struct, written with concrete types and stored in a generic struct's field:
  `g.M = map[string]struct{ E int }{}` with `type G[T any] struct{ M map[string]struct{ E T } }` and `var g G[int]`;
- a slice or map of an unnamed interface over the type parameter, returned by one generic function and written again in
  another: `func d[T any](v T) []interface{ Len() T } { return c(v) }` with the same result type in `c`;
- a pointer to a generic struct's field of an unnamed struct type, or a slice, array or map of such structs, where the
  struct is written with concrete types: `var p *struct{ X int } = &u.F` with `type U[T any] struct{ F struct{ X T } }`
  and `var u U[int]`. The struct itself converts: `u.F = struct{ X int }{3}` builds.

**Cause.** go2cs gives an anonymous or local type in a generic function a C# name of its own with the function's
type parameters (`pairs_R0<K, V>`). Go treats the struct as one type whatever its spelling; in C# the lifted
type and the same struct written with concrete types are two types, and a local alias cannot carry type
parameters at all.

With go2cs 1.26.12.2 or earlier a generic type that is declared inside a generic function and names one of that function's type
parameters does not build either: `func run[T any](v T) { type L[K any] struct{ k K; t T }; l := L[int]{1, v} }`.

**Workaround.** Declare the type at package level, as a named generic type (`type pair[K comparable, V any]
struct{ K K; V V }`), and use it in every place the anonymous struct appeared.

Each shape fails at build time; none builds and then runs differently.

Tracked in [#146](https://github.com/ritchiecarroll/go2cs/issues/146).
<!-- 2026-12-01 (H, generic-impl seat claude/h-generic-impl, COORD 042038Z ruled the first four Known issues; P3's verdict
     062649Z named the fifth and asked for this entry and a pin per shape). Shapes, as P3 and H read them at 52ee693b1d:
     (1) FOUND B, the instantiation written `new L<nint>` against the lift `main_L<K>`; (2) the local alias emitted as a
     `global using` that names the function's parameters; (3) P3's NIT 2, the declaration's walk descends into a named
     type's underlying type and the field-rename rule's walk (liftedTypeParams.go) does not; (4) P3's NIT 3, a lift reused
     through the signature registry takes the reading function's parameter order (`new ga_R0<V, K>(k, v)`, CS1503);
     (5) P3's FOUND, the lift `pairs_R0<@string, nint>` against the closed `plain_e`. Each is pinned on its emission by
     TestGenericLiftKnownIssuesArePinned (src/go2cs/genericLiftKnownIssuesPin_test.go); a cure moves the pin and
     retires its line here. None of them built at the base either, so no consumer can rely on the current emission.
     2026-12-15 (P5, L4d seat claude/p5-clientgo-l4d): the nested-path render moved pin 2 without curing it. The alias
     read `go.example.com.main_package/swapped_pair<go.K, go.V>` (the path left in) and now reads
     `go.example.com.main_package.swapped_pair<go.K, go.V>`; it still names the function's parameters, so the shape
     still does not build and its line here stands.
     2026-12-27 (P2, linux/amd64): the two shapes with a map or a slice read CS0029, `Box[struct{ X, Y int }]{…}` for a field
     of type `Box[struct{ X, Y T }]` CS1503. 1.26.12.2 and earlier refuse the conversion of the two.
     2026-12-18 (P1, pair A fold 2 on claude/p1-pair-a): shape (3) is cured and its line retired. The field-rename
     walk (liftCapturedTypeParams, liftedTypeParams.go) now descends through a function-local named type, so outer's
     field K is renamed ΔK and the lift declares K once. CS0102 left the symptom list with it. Pin 3 is removed; the
     row GenericLiftAndDeepEmbed carries the shape (fieldThroughLocal), output-compared against go run.
     2026-12-22 (P5, claude/p5-local-generic-type): shape (1) is cured for a local generic type that names only its own
     parameters, in any function (row LocalGenericTypes); the entry and pin 1 now state the case left.
     2026-12-24 (C5, claude/c5-generic-call-literal-address): shape (4) is cured and its line retired. A lift's parameters
     stand in the order in which the struct mentions them. Pin 4 is removed; the row GenericCallOfLiteralAddress carries
     the shape, output-compared against go run. -->

## <a id="a-local-pointer-or-generic-type-in-a-generic-function-is-one-type"></a>A pointer type declared in a generic function is one type for every instantiation {#a-local-pointer-or-generic-type-in-a-generic-function-is-one-type}

**Symptom.** `func f[T any]() any { type ptr *int; return ptr(nil) }`: Go says that `f[int]()` and `f[string]()` hold values
of two types, so they are not equal; the converted program says they are equal, and `%T` prints `main.ptr` where Go prints
`main.ptr[int]`. The same holds for two kinds of type with parameters of their own, when they name none of `f`'s: an interface,
`type getter[E any] interface{ Get() E }`, and a struct with an embedded field that gives it a method over its parameter,
`type wrap[K any] struct{ base[K] }` with `func (b base[K]) Key() K`. Every other type declared in a generic function is a type of its own for each instantiation.

With go2cs 1.26.12.2 or earlier it is so for a type with parameters of its own too: `type box[K any] struct{ k K }` in `f`,
with `%T` printing `main.box[int]` for Go's `main.box[int;int]`. Where such a type names a type parameter of `f`, the C# build
stops with `CS0246`.

**Workaround.** Declare the type at package level with the function's type parameter as one of its own:
`type box[T, K any] struct{ k K }`.

Tracked in [#50](https://github.com/ritchiecarroll/go2cs/issues/50).
<!-- 2026-12-22 (C3, claude/c3-conformance-4): src/go2cs/liftedTypeParams.go localBoundTypeParams. Go's
     test/typeparam/nested.go.
     2026-12-26 (P1, claude/p1-i7-local-generic-type): the lift of a type with parameters of its own binds the enclosing
     function's ahead of them (liftedTypeParams.go, localGenericOuterParams). Guard: the behavioral row
     LocalGenericTypeIdentity. The pointer type is left: C# has no generic form for a named pointer here
     (genericNamedPointerRefusal.go). -->

## <a id="the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array"></a>The zero value of a type parameter whose type argument is an array {#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array}

**Symptom.** A program panics with `go2cs: the zero value of a type parameter whose type argument is an array has no
length in C#`, where Go runs. Or a conversion prints warning `GO2CS2019` at a generic struct used with an array type
argument, such as `var c Cell[[2]int]` with `type Cell[T any] struct{ V T }`, and the converted program then reads
`len(c.V)` as 0 where Go reads 2.

You meet it with a generic container of arrays: a cache, a stack or a queue such as `Cache[string, [3]int]`, whose
methods hand back a zero value when they have nothing to return:

| In a method of `Cache[K, V]`, with `V` an array such as `[3]int` | What happens |
|---|---|
| a cache miss, `v, ok := c.m[k]; return v, ok` or `return c.m[k]` | right once the map holds an entry; panics while a map that generic code made is empty |
| `var zero V; return zero`, `new(V)` | panics |
| a named result, `func (c *Cache[K, V]) Get(k K) (v V, ok bool)` | right when the first statement assigns it, `v, ok = c.m[k]`; panics otherwise, on entry, even if a later statement assigns it before the return |
| a receive from a closed channel, `v, ok := <-c.ch` | right once a value was sent, or when the channel was made outside generic code; panics otherwise. `for v := range c.ch` is always right |
| a failed type assertion, `v, ok := x.(V)` | an array of length 0, with no message |

**Workaround.** Put the array in a struct and use the struct as the type argument:

```go
type row struct{ v [3]int }

c := NewCache[string, row]() // not NewCache[string, [3]int]()
```

Every form in the table is then right, and so are `make([]V, n)` and `iter.Pull`: a struct's constructor knows the
length of its array. A named array type (`type row [3]int`), a pointer (`Cache[string, *[3]int]`) and a slice
(`Cache[string, []int]`) work too.

If you cannot change the code, for example in a module you use, and the program never reads such a zero (it looks at
the `ok` or the `err` beside it, or stores over it), run it with `GO2CS_SHORT_ARRAY_ZERO=1` in its environment. The zero
is then what go2cs 1.26.11.1 built, an array of length 0, with no message. A program that does read it gets a wrong
result, so prefer the struct.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- src/core/golib/builtin.cs ShortArrayZeroAllowed; read once, at the start, and only for an array type argument. It
     does not bring back a call the converter refused (an exported generic function, GoArrayZero.Refuse).
     GoZeroArrayRefusalTests pins both. -->

**Cause.** C# spells every Go `[N]E` as the one `array<E>`, so the length of an unnamed array is held in the array
value and not in its type. A zero value built from the type alone has no length to build from. go2cs carries the
length into an unexported generic function (see
[the array-dims companion](ConversionStrategies-Reference/generic-constraints.md#an-unnamed-array-type-argument-carries-its-length-through-an-array-dims-companion)),
and nowhere else:

- In a method of a generic type, the zero value of a type parameter (`var z T`, a named result, blank or not, `new(T)`, a map miss
  that returns a value), or of a struct that holds one by value (`var c Cell[T]`, a miss of `map[K]Cell[T]`), panics
  with the message above when the type argument is an unnamed array. It is right for every other type argument. In a
  generic function, the zero value of a generic struct that holds the function's type parameter by value panics the
  same way (`var w wrap[A]` with `type wrap[A ~[2]T] struct{ arr A }`), though the function's own `var a A` is right. As
  an element (`make([]Cell[T], n)`, `var a [2]Cell[T]`) such a struct is not refused: its array has length 0. A
  miss of `map[K]T` itself (a cache's `v, ok := c.m[k]; return v, ok`) is right when the map knows the length: it holds
  an entry, or it was made outside generic code. A miss of an empty map that generic code made panics. A
  comma-ok map read whose value a miss never shows (`_, ok := m[k]`; `if v, ok := m[k]; ok { ... }`, or
  `ok && ...`, that does not read `v` in an `else`; `if v, ok := m[k]; !ok || ... { ... }` that does not read `v` in
  its body, as `maps.Equal` and `maps.EqualFunc` do) does not panic. Nor does a `new(T)` that the next statement overwrites (`p := new(T); *p = v`), which
  builds no zero at all. Any other zero panics where it is declared, even when Go never shows it: a stack's
  `var zero T` returned only when the stack is empty panics on a non-empty `Pop` too. A named result that the first
  statement assigns before anything reads it (`func (c *Cache[K, V]) Get(k K) (v V, ok bool) { v, ok = c.m[k]; return }`,
  in a function with no `defer`) builds no zero. Refusing
  only where the zero is read would put a test on every length read of every array, sized ones included. In the
  standard library, `iter.Pull` and `iter.Pull2` with an array element type panic when called: their state holds a
  zero of the element, and the closing `next()` returns it. `ArrayTypeArgZeroRefusals` pins both.
- Outside generic code, there is no type parameter left to test when the program runs, so the conversion warns
  instead: `GO2CS2019` at each instantiation of a generic struct that holds its type parameter by value with an
  unnamed array type argument. The zero value of that struct (a `var`, `new`, `make`, a map miss, or a literal that
  leaves the field out) holds a length-0 array.

A named array type (`type A2 [2]int`) converts to a type that knows its length, and is not affected by either. Nor is a
struct that holds an array (`type S struct{ id [3]int }`): its constructor knows the length, and golib runs it for the
zero values of generic code too, the elements of `make([]T, n)` included.

These forms are not covered yet and build a length-0 array silently: a failed type assertion to the type parameter in a method or an exported function, a composite literal that leaves a type-parameter field out, also
where it resets a value that was filled (`*o = Option[T]{}` in a `Take` method, `s[i] = Option[T]{}` to clear a slot), and, in a
method of a generic type or an exported generic function of a package another imports, an element that nothing assigned:

- of `make([]T, n)`, and of `make([]T, n, c)` past its length, which a re-slice shows;
- of an array of a type parameter, `var a [2]T`, `[2]T{}` or `new([2]T)`, and of a slice of those, `make([][2]T, n)`;
- of the array a miss of `map[K][2]T` returns;
- that a literal leaves out, `[...]T{1: x}`, `[3]T{x}` or `[]T{2: x}`;
- of an empty literal of a type parameter that stands for an unnamed array, `A{}` with `[A ~[2]T]`, except where it is assigned
  to an array that exists (`b.a = A{}`), whose elements keep their length. One that lists elements
  is right or refused by name: `A{x}` gives the elements that it leaves out the length of `x`, and a literal in which no element
  has the length (`A{ {}, {} }` with `[A ~[2][2]T]`), or that leaves out a struct or a named generic array holding a `T`, panics
  with the message above, in any generic function;

whether it is read by index, through its address (`&xs[1]`) or by a range. A comparison of such a value with one that has
the length is right after go2cs 1.26.12.2 ([below](#comparing-with-the-zero-value-of-an-array-of-a-type-parameter-is-false)). So is
the zero value of
a generic struct that holds both its type parameter and an array field of its own. A slice or an array whose elements
are all assigned before they are read is right, and so is every one of the listed element forms in any other generic
function, which the length reaches, unless an exported function of an importable package calls it with its own type
parameter: that caller has no length to hand on.

In every generic function, that one included, these elements have length 0:

- of an array of a type parameter in a struct declared in the function, `var s struct{ a [2]T }`;
- of an array of a type parameter received from a closed channel, `chan [2]T`;
- of a generic named array, `var p pair[T]` with `type pair[T any] [2]T`;
- the array inside an element of a generic struct, `make([]Cell[T], n)`, as above.

`ArrayTypeArgZeroRefusals` pins `make([]T, n)` and `[2]T` in methods, and these four in a function.

A `[0]E` type argument panics too, where Go's zero value (an empty array) would be right. It cannot be told from
any other length when the program runs: `Table[string, [0]int]` and `Table[string, [2]int]` are one C# type,
`Table<@string, array<nint>>`, so a method sees the same type argument for both. Use a named type
(`type Empty [0]int`) or a slice.

For a generic struct such as `Cell[T]`, giving the field a value (`Cell[[2]int]{V: [2]int{}}`) is right too, but the
conversion still warns at that site, and a map miss has no field to set.

The panic and the warning are new in go2cs 1.26.12.1. go2cs 1.26.11.1 builds the length-0 array silently, so a zero
that is never shown, as in the stack above, ran there and panics now.
<!-- 2026-12-01, P6, COORD 132432Z on P3 123531Z item 1: a refusal where the zero is READ was built and measured
     (golib array<E>.Unsized; every member of array<E> covered by GolibTests, red control named the dropped guard) and
     declined: on a sized array<nint> of 16, best of 7 ms, base vs cut, Length 16.8/34.7, ToSpan 36.9/86.8, a len loop
     52.3/68.2, a [0]int's Length 16.7/137.7. The declaration panic stays; ArrayTypeArgZeroRefusals pins both shapes
     (stack pop, cache hit) as refusals. The measured cut is kept on claude/p6-g27-read-refusal-cut. -->
<!-- 2026-12-01, P6 (claude/p6-array-type-arg-zero), COORD ruling 033453Z (refuse A and B at the zero, warn C).
     The hunt's g27 family: g27/g27a (method zero), g27b (a struct holding T), g27c/g27d (concrete instantiations),
     g27e (named array). Workarounds measured against go run with probe g27w (set field, pointer, slice, named array
     all give Go's length). The copy compile failure reproduces at the master converter (g27c, g27e) and is not
     cured by this change. Census of C before the warning: std + cmd 3067 packages, 1150 behavioral and performance
     module dirs, 28 module-cache roots, 0 sites. Census of [0]E type arguments (any instantiation, tests included),
     COORD 042025Z: std + cmd 3095 packages, behavioral and performance 1151 module dirs, module cache 30 roots, 0
     (control: probe g27z reads 1; the same walk counts 59 non-zero array type arguments). Guards: ArrayTypeArgZeroRefusals, TestArrayTypeArgZero,
     GolibTests.GoZeroArrayRefusalTests. -->

## <a id="some-assertions-to-a-type-that-holds-an-array-ignore-its-length"></a>Some assertions to a type that holds an array ignore its length {#some-assertions-to-a-type-that-holds-an-array-ignore-its-length}

**Symptom.** An assertion or a type-switch case succeeds for an array of another length, where Go's fails. **Nothing
reports it**: the program takes the wrong branch. The usual forms are right: `v.([4]int)`, `v.([][2]int)`,
`v.(*[2]int)`, `v.(map[string][2]int)` and their type-switch cases refuse another length. These do not:

- An assertion to a type parameter, `v.(T)` or `case T:`, in a method of a generic type or in an exported generic
  function, when T is an unnamed array type or holds one. `lib.As[[4]int](v)` accepts a `[3]int`. In an unexported
  generic function `v.(T)` is right, but a type built from T is not: `v.([]T)`, `v.(*T)`, `v.(map[string]T)` and
  `v.(G[T])` ignore the length there too.
- An instantiation of a generic type: `v.(G[[3]int])` accepts a `G[[2]int]`.
- A zero value of a type parameter that a method of a generic type or an exported generic function makes:
  `make([]T, 1)[0]` with T a `[3]int`. It passes for an array of any length, and the assertion gives the zero value of the
  length asked.
- An empty or nil slice or map, a nil pointer, or a channel that generic code makes from T: `[]T{}`, `map[string]T{}`,
  `(*T)(nil)` or `make(chan T)`. It has no element to read the length from. A nil slice or map passed to a generic function
  and converted to an interface there, `func toAny[T any](v T) any`, is one too. Outside generic code these are right.
- A channel of slices of arrays: a `chan [][3]int` passes for a `chan [][2]int`.
- The key of a map that is itself inside a map's value, such as `map[string]map[[2]int]bool` against
  `map[string]map[[3]int]bool`.
- A func type whose signature holds an array, when the value is a typed nil func or a func made without the lengths.
- Two struct literal types that differ only inside a struct literal type nested in them.

**Cause.** C# spells every Go `[N]E` as the one `array<E>`. The length is in the array value, or in a record go2cs
keeps beside a container of arrays. Where a value has neither, the assertion cannot see a difference, and it accepts:
refusing would fail assertions that Go accepts.

**Workaround.** Give the array type a name (`type Key [4]int`) and use the name on both sides. A named array type has a
C# type of its own, so every one of these forms is exact.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-21, P5 (claude/p5-assert-exact-types; COORD 20261221T221627Z: "cure what the value can prove, and put the
     rest in Known issues, plainly marked silent"). The cured forms are in the AssertExactType row. The workaround
     relies on the named array wrapper being its own C# type, which the row's quad lines pin. -->
<!-- 2026-12-23 (C4, truth pass): in plain code a receive from a closed channel, `make`, a nil or empty slice or map, a
     nil pointer and `[][][3]int{nil}` now refuse another length; the bullets name what is left. Measured on linux/amd64
     beside go run at 1.26.12. -->

## <a id="slices-grow-on-a-nil-slice-of-an-unnamed-array-type-gives-elements-of-length-0"></a>`slices.Grow` on a nil slice of an unnamed array type gives elements of length 0 {#slices-grow-on-a-nil-slice-of-an-unnamed-array-type-gives-elements-of-length-0}

**Symptom.** After `var s [][2]int`, `s = slices.Grow(s, 4)[:2]` holds two arrays of length 0, and the first index
into one (`s[0][1] = 5`) panics with `index out of range [1] with length 0`. The elements that a later `append` stores
are right; only the slots reached by re-slicing past them are not. Your own generic function that runs
`append(s, make([]E, n)...)` on a nil slice does the same.

**Cause.** C# spells every Go `[N]int` as one `array<nint>`, so the length travels with a value. Inside a generic
function, a nil slice has no element and no record of its element's length to read it from.

**Workaround.** Start from a slice that is not nil: `s := [][2]int{}`, `make([][2]int, 0)`, or
`make([][2]int, 0, 4)` in place of the `Grow`. A named array type (`type Pair [2]int`) or a struct element that holds
the array is right from a nil slice too.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-22, C3 (claude/c3-append-spare-arrays). Measured with go run against the converted program: nil then
     Grow then re-slice panics, and nil, Grow, append, re-slice past the element panics; Go prints the zeros. The three
     non-nil forms, the named array and the struct element match Go. Growth of a slice that is not nil is covered by
     AppendSpareArrayElements. -->

## <a id="reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value"></a>Reflection refuses the length of an unnamed array type built without a value {#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value}

**Symptom.** A program panics with a runtime error such as

```
runtime error: the length of [?]int is not known (the length of [?]int is not carried for an unnamed array type argument)
```

(or `the size of [?]int is not known`), where Go answers. The `?` marks each array length the type lacks.

**Cause.** C# spells every Go `[N]E` as the one `array<E>`, so an unnamed array's length travels with a value or
with what the conversion records beside it, never with the C# type. Reflection refuses a length it cannot see,
rather than answer 0. These types carry no length:

- an array type that reaches `reflect.TypeFor` through a type parameter, `reflect.TypeFor[T]()` inside
  `func f[T any]()` called as `f[[4]int]()`, and an array of a named array type, `reflect.TypeFor[[2]quad]()` with
  `type quad [4]int32` (`reflect.TypeFor[[4]int]()` written out carries its length);
- the element of a nil slice of arrays taken from its value when the slice reaches `any` through a type
  parameter, `reflect.TypeOf(v).Elem()` inside `func f[T any](v T)` called with a nil `[][4]int32`, or by a
  route with no conversion to an interface written in the program, and the pointee of a nil slice of array
  pointers (`[]*[4]int`) reached the same ways;
- the pointee of a slice of array pointers whose backing a growing `append` replaced, with no live element,
  `reflect.TypeOf(append([]*[4]int{}, nil)).Elem().Elem()`, and of an array of array pointers with no live
  element, `reflect.TypeOf([2]*[4]int{}).Elem().Elem()`;
- the key or element of a nil map of arrays taken from its value by the same routes, `reflect.TypeOf(v).Elem()`
  for a nil `map[string][4]int` passed as `v T`;
- the key of a map with an array key reached through a slice, an array, a channel or another map's value,
  `reflect.TypeFor[[]map[[2]int]bool]().Elem().Key()`, and the key of
  the nil map `new(map[[2]int]bool)` makes, read in the same expression, `reflect.TypeOf(new(map[[2]int]bool))`
  (through a variable, `q := new(map[[2]int]bool)`, `reflect.TypeOf(q)` answers);
- the inner array of an array whose elements are slices or maps, taken from a value or an address,
  `reflect.TypeOf(&a).Elem().Elem().Elem()` for `var a [2][][3]int`;
- the key under a nil defined pointer to a map with an array key, `reflect.TypeOf(pm).Elem().Key()` for `var pm PM`
  and `type PM *map[[2]int32]bool`;
- a struct field whose type is a type parameter with an unnamed array type argument,
  `reflect.TypeOf(Plain[[3]int]{}).Field(0).Type` for `type Plain[T any] struct{ V T }`, whether or not the field
  holds a value, and the element of a field that is an array of such a parameter, `Field(0).Type.Elem()` for
  `A [2]T` (`[2][?]int`: the outer length is known);
- an array parameter of a func-typed struct field, `reflect.TypeOf(S{}).Field(0).Type.In(0)` for a field
  `F func([7]byte)`;
- an array parameter of a func type reached through a pointer, `reflect.TypeOf(&g).Elem().In(0)` for
  `var g func([8]byte)`;
- an array parameter or result of a method value, `reflect.TypeOf(s.M).In(0)` for a method
  `func (S) M([2]int) [3]int`, and of a method bound by reflection, `reflect.ValueOf(s).Method(0).Type().In(0)`, although
  the method expression `reflect.TypeOf(S.M)` and `reflect.TypeOf(s).Method(0).Type` carry them;
- an array of length 0 whose elements are unnamed arrays, `reflect.TypeOf([0][2]int{}).Len()`, and a value made from that type,
  `reflect.New(t).Elem().Interface()`; go2cs 1.26.11.1 answered both as Go does. The length of the value, `reflect.ValueOf(a).Len()`,
  is right, and so is a defined type, `type D [0][2]int`;
- the element of a slice, map or channel parameter or result, `reflect.TypeOf(f).In(0).Elem()` for
  `func f([][2]int)`, and the same position of a func type built by `reflect.FuncOf`;
- the element of a variadic parameter, `reflect.TypeOf(f).In(0).Elem()` for `func f(...[2]int)`;
- the key of a map parameter, `reflect.TypeOf(f).In(0).Key()` for `func f(map[[2]int]bool)`;
- an array parameter or result of a nil func value, `reflect.TypeOf(f).In(0)` for `var f func([2]int)` left nil.

`String()` and `%T` spell an array at these positions as `[?]T`: a method value's type prints as
`func([?]int) [?]int` where Go prints `func([2]int) [3]int`, and a nil `func([2]int)` value's type as `func([?]int)`.
A program that makes the argument from the func's type, `reflect.ValueOf(f).Call([]reflect.Value{reflect.MakeSlice(t.In(0), 2, 2)})`
for `func f([][2]int)`, panics with `the length of [?]int is not known`. go2cs 1.26.11.1 made arrays of length 0 there and went on.

A directional channel used as a type argument loses its direction in the same way, though not its length: the
static type prints and reflects as a two-way channel. For `type Plain[T any] struct{ V T }`, `%T` of a
`Plain[<-chan *Item]` prints `main.Plain[chan *main.Item]` where Go prints `main.Plain[<-chan *main.Item]`, `%#v`
prints `V:(chan *main.Item)(nil)`, and `reflect.TypeOf(p).Field(0).Type` and `reflect.ValueOf(p).Field(0).Type()`
print `chan *main.Item` with `ChanDir()` answering `chan` (Go `<-chan`); `chan<- int` reads as `chan int` the same
way. A live channel value keeps its direction: `reflect.TypeOf(p.V)` and `%T` of `p.V` print `<-chan *main.Item`.

A func type loses the direction of a channel parameter or result, with no error, in these places: a func literal, a nil
func value, a struct field, `reflect.TypeFor`, a method value, a method bound by reflection
(`reflect.ValueOf(s).Method(0).Type()`), a promoted method, and a func type that is itself a parameter. For
`func(<-chan int)` they print `func(chan int)`, and `In(0).ChanDir()` answers `chan`. A declared func, a method's
`reflect.TypeOf(s).Method(0).Type` and its method expression keep the direction, so `==` and `AssignableTo` between one of
these and one of the types above answer false where Go answers true.
<!-- 2026-12-19, C1 (claude/c1-note2-chan-dir), COORD ruling 20261219T011139Z: documented as a known issue for .5;
     the cure (a direction attribute beside the type-argument marker, kept roomy for the array lengths above) is
     queued for .6. Measured at 2fee9c02ae with a 13-line probe (Plain[<-chan *Item], Plain[chan<- int],
     Plain[chan string]) converted and run against go run on go1.26.12: 8 lines differ, every one a directional arm's
     static type; the two-way arm and the live-value arms match. The probe is kept on an unpushed branch because the
     behavioral harness's expected-output mechanism expresses only a refusal panic. -->

`Type.Len`, `Type.Size`, `reflect.New`, `reflect.Zero`, and `Value.CanConvert` or `Value.Convert` from a slice to
such an array type then panic, and so does package code that reads the length. `reflect.Value.SetLen` and
`reflect.MakeSlice` panic where they would expose an element of such a type, so `encoding/json` panics when it
decodes into a nil `[][2]int` that reaches it through a type parameter (`func f[T any](v T)` passing `&v`), or into
a `[2][][2]int` as a whole (`&a`; `&a[0]` decodes). In `encoding/gob`, encoding a
nil slice of arrays that reaches `Encode` through a type parameter panics where Go encodes it; passed directly
(`enc.Encode(s)` for `var s [][4]int32`) it encodes as in Go.

The name of such a type prints `?` for each length it lacks, where Go prints the length: `reflect.TypeFor[[2]quad]()`
prints `[?]main.quad`, and `%T` of a nil `[][4]byte` that reaches `any` through a type parameter prints `[][?]uint8`
where Go prints `[][4]uint8`. Every shape listed above prints that way. Printing the name never panics.
In go2cs 1.26.11.1 the name dropped the length and printed `[]int` and `[][]uint8`, the names of slice types.

Decoding into a slice of arrays through its address (`dec.Decode(&s)`), into a struct field of one, or into a
named slice of arrays fills it as in Go, whatever nil or empty value the slice held. In go2cs 1.26.11.1 and
earlier, `encoding/json` filled a nil or an empty one with arrays of length 0, and reported no error, and
`encoding/gob` returned an error, `gob: decoding into local type *[][]int32`.
<!-- 2026-12-23 (C2, COORD's order of that day, item 5): 1.26.11.2 never shipped, and the narrower list of json shapes was
     that branch's. Run with the published 1.26.11.1 packages (linux-x64), converted by that release: json gives inner
     length 0 for a declared nil, a conversion, a parameter, a result, a later nil, a struct field, a named slice type, an
     empty literal, make(.., 0) and an array under two containers, and is right for a slice that holds an element; gob
     returns the error for each it was given, a slice of three elements included. A message header with one buffer is
     refused there with the text quoted in the Linux message header entry. At the T39 tree every line equals go run's. -->

Types taken from a value (`reflect.TypeOf([4]int{})`), a struct field or `reflect.ArrayOf` carry their lengths and
are not affected, and so does the pointee of a nil written as a conversion (`p := (*[4]int)(nil)`) or returned,
passed or assigned, declared with its zero value or with `= nil`, inside a function or at package level, or read
from a struct field, an element or a channel into `any`, or converted from a nil `unsafe.Pointer` or a zero number to
any other unnamed array pointer (`(*[4]byte)(unsafe.Pointer(nil))`). So does the key or element of a map of arrays
made empty, `reflect.TypeOf(map[string][4]int{}).Elem()`, and the element of a slice of arrays reached through a
pointer to its variable, `reflect.TypeOf(&s).Elem().Elem()`, however `s`
was declared, and `new([][4]int)`. So does the pointee of a slice of array pointers made by a literal, `make` or a
reslice, nil elements included (`reflect.TypeOf([]*[4]int{nil}).Elem().Elem()`, a named slice type of them, and
`reflect.ValueOf(s).Index(i)`). So does the key of a map reached through pointers alone, whether the type is
named as a type argument (`reflect.TypeFor[map[[2]int]bool]().Key()`), written as a nil pointer
(`(*map[[2]int]bool)(nil)`, declared, or read from a field into `any`) or read through a pointer to a live map
made by `make` or a literal (`reflect.TypeOf(&m).Elem().Key()`). So does a nil slice or map of arrays the program
converts to an interface itself: passed as an `any` argument (`reflect.TypeOf(s)`, `fmt.Printf("%T", s)`,
`enc.Encode(s)`), assigned, declared, returned or sent as `any`, or written as an `any` field or element. A named array type (`type A4 [4]int`) knows its length. So does an array parameter or result
of a declared function, a func literal, a method expression or `Method(i).Type`, a pointer to an array in that
position, an array parameter or result of a func-typed parameter at any depth (`reflect.TypeOf(f).In(0).In(0)`),
and the same positions of a func type built by `reflect.FuncOf`, except the positions listed above. `String()` and
`%T` spell those lengths as Go does.

Two func types are equal only when both carry the length. For a method with an array parameter or result,
`t.Method(i).Type == reflect.TypeOf(f)` is right when `f` holds a func, and false where Go answers true when `f` is a nil
func variable or the other side is `reflect.TypeFor[func(*S, [2]int) int]()`. `AssignableTo` answers false in the same
two cases, and `ConvertibleTo` panics. Compare with a func value that is not nil. For a promoted method and for most
pointer methods this is new since go2cs 1.26.11.1, where neither side had the length: the comparison with a nil func and
with `TypeFor` answered true there, and the one with a func that is not nil answered false.

A program that looks up a func type with an unnamed array in it by `reflect.Type`, such as `func([]byte) [32]byte`, may
not find it; a container for dependencies, as go.uber.org/dig is, looks up that way. The type of a func value that is not
nil, of a parameter or result of a declared function, and of a parameter of a func literal has the length. These have not,
and are not equal to it: `reflect.TypeOf(T{}).Field(i).Type`, the element type of a slice of such funcs, a parameter or
result of a method value or of `Value.Method(i)`, `Type()` of a value that `Value.Call` returned or that was read from a
struct field by reflection, a nil func, `reflect.TypeFor`, and the element of a pointer to the func type. `AssignableTo` answers
false between them too, and so does a comparison of their parameters one by one, `m.Type.In(i) == want.In(i)`: a program that
checks a method's type against a struct field's before it stores the method there does not store it. Where the array
is in the result, or inside a func-typed parameter or result, this is new since go2cs 1.26.11.1, which dropped the length
on both sides and found them equal. `Call`, `Set`, `Append`, `SetMapIndex` and `MakeFunc` accept such funcs. Give the func
type a name (`type Sum func([]byte) [32]byte`) or the array (`type Digest [32]byte`): either makes the types equal in
every place above.

In go2cs 1.26.11.1, `Type.Len` reads these lengths as 0 instead of panicking. That answer is wrong for every
array that is not empty: `CanConvert` from a slice of three to `[5]int` answers true, and `Convert`, `reflect.New`
and `reflect.Zero` build a 0-length array.
<!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy, COORD 20261221T203511Z). The three "In go2cs ..." sentences of this
     entry named 1.26.11.2, which never shipped, and 1.26.12.1, whose behavior the entry describes. They now name
     1.26.11.1, run on 2026-12-21 against the published release (the tag's converter, the go.* 1.26.11.1 packages,
     linux): TypeFor[[4]int]().Len() reads 0 and prints []int, a nil [][4]byte through a type parameter prints
     [][]uint8, and decoding a [][4]int32 into `var s [][4]int32` returns "gob: decoding into local type *[][]int32,
     received remote type [][4]int". A second probe ran every form of the list above on master 69fd4a1f5f: each refuses
     by name except TypeFor[[4]int](), which reads 4 since the TypeFor seat (NEWS.md, "reflect.TypeFor describes an
     array type with its length"), so the first bullet names the two TypeFor forms that still refuse. The name
     paragraphs print [?]T and not []T since 20d027bbff, measured for the method value and the nil func value. -->
<!-- 2026-12-24, C1 (claude/c1-jan-method-type-note, COORD's J154): the two bullets on methods and the paragraph on the
     direction in a func type. Measured at 2f38cb506a and with the published 1.26.11.1 against go run on go1.26.12: 35
     types printed. The same day 70e214429c gave the method set's form of a pointer method its lengths, and
     claude/c1-jan-method-lengths a promoted method and the lambda of a method expression (row MethodTypeArrayLengths);
     the paragraph on == is the price of both, measured with a cut that held both. A cure for the bound method is on
     claude/c1-jan-bound-method-type, not merged: until a nil func value, TypeFor and a method value carry the same, it
     makes comparisons false that are true now. Later the same day, after a question of COORD's reviewer: the paragraph on
     any func type with an unnamed array. Measured at 4fa527aad2, with the published 1.26.11.1 and with go run on
     go1.26.12, over fourteen places a func type comes from: with func([]byte) [32]byte 1.26.11.1 finds all fourteen
     equal, the day branch four; a named func or array, all of them. The container was a program of the shape of dig's,
     not dig itself. The lengths of results came with 0cfecfb64c of 2026-12-06. The check before a store: the A reviewer,
     12:49Z, eight checks over a promoted method: 1.26.11.1 seven as Go, with row 452 one; storing itself is as Go in all. -->

**Workaround.** Take the type from a value (`reflect.TypeOf([4]int{})`) or use a named array type. Take the
element type of a nil slice of arrays through its address (`reflect.TypeOf(&s).Elem().Elem()`), or pass the slice
to `any` itself rather than through a type parameter. To send a nil slice of arrays through a type parameter with
`encoding/gob`, encode an empty one (`[][4]int{}`), which decodes to the same nil slice.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-06, i9 G5 (claude/i9-g5-nil-array-dims), COORD rulings G5 = A + B and the uniform refusal; the gob
     error-to-panic sentence is COORD's request of the same day ("name this one explicitly in KnownIssues beside the
     dims-less-array refusal, with what triggers it"). Two converted probes, Go 1.26.11 against the G5 converter and
     core. g5lenprobe, B on against B off: TypeFor[[4]int]().Len() 0 -> refusal; TypeOf(map[string][4]int{}).Elem().Len()
     0 -> refusal; an empty [][4]int32 gob round trip decoded into `var o [][4]int32` returned "dec err: gob: decoding
     into local type *[][]int32, received remote type [][4]int" -> uncaught refusal; CanConvert from a len-3 slice to
     TypeFor[[2]int] true -> refusal, and to TypeFor[[5]int] true (Go false) -> refusal. g5kiprobe, B on: TypeFor Size
     refuses; New and Zero of TypeFor[[4]int] answer Len 0 (Go 4), no refusal; `var p *[4]int` and `var p2 *[4]int =
     nil` refuse, `p3 := (*[4]int)(nil)` answers 4; TypeOf(&s).Elem().Elem() refuses for both `var s [][4]int32` and
     `s2 := [][4]int32{}`, and gob decoding into either panics. A struct field of [][4]int32 decodes empty data and
     panics on non-empty data ("reflect.Value.Set using unaddressable value", QUEUED HIGH as finding 3), so it is no
     workaround either. The var/zero-value position is queued after G5 (finding 1); the empty map literal and the
     String() spelling ("[]int" for a dims-less array) fold into queued item C (finding 4). New and Zero answering
     Len 0 was finding 5, folded into G5 by COORD ruling the same day ("reflect.New and reflect.Zero of a dims-less
     array type refuse by name, exactly as Len now does ... KnownIssues then names no silent case in this family"):
     they now refuse, so the entry names no silent case. The unsafe.Pointer bullet is P5's BOARD row of 2026-11-14
     ("a nil array pointer made from a number carries no length", OPEN, cure in door A), confirmed at the Go level by a
     converted probe (g5nilnumprobe): unsafe.Pointer(nil), a nil unsafe.Pointer variable and a zero uintptr each read
     Len 4 under go run and refuse by name converted, while a pointer to a live array and the language's nil answer 4;
     its GolibTests pin (NativeArrayViewFloorTests) was re-pinned from 0 to the refusal by COORD ruling the same
     day. Guards: GolibTests.ReflectArrayLenRefusalTests,
     GolibTests.AbiUnknownArrayLengthTests, and the New and Zero section of ReflectNilArrayDimsThroughContainers. -->
<!-- 2026-12-06, i9 P1 (claude/i9-g5-sig-dims-nested), COORD rulings that day: a func-typed parameter's own
     signature is carried (ReflectNestedFuncSigDims, byte-identical to go run), so TestReflectMakeFuncCallABI's
     In(0).In(i) answers Go's length. The three bullets added beside it are the positions still refused: results
     (P2, the next seat, owed for .5), a func-typed struct field (P3) and a func var behind a pointer (P4, a separate
     mechanism). Each refuses by name in the guard's last section; census: 0 func-typed struct fields with an
     array in std on five flavours or in the behavioral tree. -->
<!-- 2026-12-07, P5 door A (claude/p5-door-a-nil-dims), COORD order 211822Z: unsafe.Pointer.ToArray<E>(p, N), the
     converter's emission for an unnamed array pointer whose element holds no reference (keptArrayDoor.go), answers a nil
     p with NilBoxOfDims(N), so (*[4]byte)(unsafe.Pointer(nil)), a nil variable and a zero uintptr read Len 4 as under go
     run (GolibTests ANilArrayPointerThroughTheArrayDoorCarriesItsLength and behavioral NilArrayPointerFromUnsafePointer, red at 235de739d3). The bullet keeps the forms
     emitted as To<T>, which is not handed N, measured with go2cs at 235de739d3: (*[4]*int)(p), (*[2]string)(p) and
     (*[2][3]int32)(p) refuse where go run reads 4, 2 and 2 (pinned in ANilArrayPointerFromANumberCarriesNoLength...). -->
<!-- 2026-12-10, i9 (claude/i9-func-sig-string), COORD rulings that day (FINDING A cure, FINDING C folded in as
     disclosure, the cure staying with item C): rtype.String now passes the carried funcParamDims and funcSig to the
     speller, so a func type's array parameters and results print their lengths (ReflectFuncTypeStringDims, 20 lines
     byte-identical to go run; 18 differed at master 85f14bbaf4). The four bullets added above are the positions a
     37-line probe found carrying no length, converted at that cure against go run on go1.26.12: a method value's
     Len refuses on In(0) and Out(0) and String prints func([]int) []int; a declared slice, map or chan parameter's
     element, a declared result's slice element and the same positions of reflect.FuncOf print []int (Len refuses on
     each element measured); a declared variadic prints ...[]int and its element refuses; a map parameter's key
     prints map[[]int]bool and refuses. The method EXPRESSION and Method(0).Type carry both lengths, so the method
     value's asymmetry is the likely cheap first cure. Pins: the last section of ReflectFuncTypeStringDims, one line
     per position, each "ok" for Go's length or the named refusal and "WRONG" for any other length; a control with a
     wrong want printed WRONG and an unrelated runtime error printed its own text.
     Folded the same day on P3's read of 306d56a380 (inbox/COORD/20261210T154052Z-P3.md): a fifth position, a nil
     func value. go2cs emits reflect.TypeOf(f.OrTypedNilFunc()), and golib's NilFuncValue carries only the delegate
     Type; measured on i9, Len refuses (a want of 3 still printed ok) and String prints func([]int) where go run
     prints func([2]int). Pinned as "nil func value In(0)". internal/reflectlite's String of an unnamed func type
     still spells []T, since its rtype.String (internal/reflectlite/type_impl.cs) passes no func cargo to
     GoTypeName; that is pre-existing, and no Go-visible caller is known. -->
<!-- 2026-12-06, i9 P2 (claude/i9-g5-sig-dims-results), COORD ruling 2026-12-06T21:45Z: a signature's own array
     results are carried (a declaration's per-result comments recorded at position -1, a func literal's
     [return: GoSigDims]), and reflect.FuncOf composes parameter and result dims, so the results bullet is gone. The
     field (P3) and the pointer route (P4) stay here, ruled KnownIssues rather than code. -->
<!-- 2026-12-07, i9 (claude/i9-slice-array-addr-dims, M1 + M3 + M2 stacked on P2 0cfecfb64c), COORD ruling
     2026-12-07T07:20Z. M1: a pointer to a slice, map or pointer reports what its pointee's value carries. M3:
     reflect.MakeSlice and the grow tail build array elements at the type's length (the struct-field gob decode,
     finding 3). M2: a zero-value variable's heap box carries the arrays its type reaches (heap<T>(out ж<T>,
     params long[]) and @newOfDims), and a local or named-result `var p *[N]T` takes NilBoxOfDims(N). So the
     `var p *[4]int` half of the zero-value bullet and the whole "reached through a pointer to a variable" bullet
     are gone, and gob decoding into &s, a struct field or a named slice matches go run (the
     SliceArrayAddrDims guard, 23 lines output-compared). BOUNDARY, ruled to this entry rather than code: the
     type of a nil slice VALUE and gob Encode of a nil [][4]int32 refuse by name; growing the slice header to
     carry it is a design call with an every-slice cost, queued as a design scout after .5 unless real code hits
     it. Measured by the boundary probe g5sadprobe3, prediction written before its run and MET at 7 of 11 lines
     equal to go run: `var p2 *[4]int32 = nil` and a package var still refuse (not M2's emission sites, kept in
     the first bullet); the nil slice value and the nil gob Encode refuse; gob Encode of an empty [][4]int32
     answers "0 true" exactly as Go's nil encode does, which is the workaround. -->

<!-- 2026-12-07, P2 I9-NILPTR-DIMS (claude/p2-nilptr-dims on df695f89bd), COORD ruling 2026-12-07T21:50Z: a local or
     package `var p *[N]T = nil` and a package `var p *[N]T` take NilBoxOfDims(N); the empty-interface boundary
     names the lengths (OrTypedNil(dims)) for a nil read from a field, an element, a map miss or a receive; a map
     literal or make records its key and value lengths on the store. So the empty-map and the `= nil`/package
     bullets are gone. Guard: NilPtrArrayDimsProducers, 22 lines output-compared, 17 red at df695f89bd. Filed for
     after the seat, still refusing: the nil element of a []*[N]T read as TypeOf(s).Elem().Elem() (a type, not a
     value, so no boundary), a nil inside a non-empty interface, a defined pointer type, and a nil map. -->
<!-- 2026-12-08, P2 P2-DIMS-FOLLOWON step 1 (claude/p2-dims-followon on b53e211ee3 + i9 G2 d3cd00b55d), COORD ruling
     2026-12-08T05:45Z: a map KEY's lengths ride a typed nil pointer to the map in their own slot
     (ж<T>.NilBoxOfKeyDims, OrTypedNilKeyDims at the boundary), and a live pointer asks the map it points at
     (GoReflect.PointeeMapKeyDims); abi.TypeOf fills a pointer descriptor's key cargo, which Elem() hands down through
     pointers only. So the TypeFor, nil-pointer and live-pointer routes to a map key are in the carry paragraph. The new
     bullet names what stays refused: a map under a slice, array, channel or map value (no key cargo on those
     descriptors; adding it would split TypeFor from TypeOf identity) and the key of a nil map in a box reflect.New made
     (the nil-map design call, step 2). Measured at the merge before the fix, probe fo-probe: the non-empty-interface
     and defined-pointer shapes the I9-NILPTR-DIMS block filed ("a nil inside a non-empty interface, a defined pointer
     type") read go run on all 11 lines, so they are no longer open; they are guarded now. Guard:
     ReflectArrayDimsCarriers, 34 lines output-compared, 13 red at 6983c808c9; GolibTests MapKeyDimsCarrierTests,
     whose two Pinned arms hold the new bullet's two shapes refusing by name. -->
<!-- 2026-12-08, P2 P2-DIMS-FOLLOWON step-1 fold, COORD ruling 2026-12-08T13:36:56Z on P3's verdict (125655Z, CLEAR WITH
     NITS): a live pointer asks the map it points at, and only a map made by make or a literal recorded its key lengths,
     so the carry paragraph says "a live map made by make or a literal". The address of a NIL map (`&m` for
     `var m map[[2]int]bool`) and `new(map[[2]int]bool)` refuse like the reflect.New box (no store to record on), so the
     bullet names all three; GolibTests MapKeyDimsCarrierTests pins the two new shapes refusing by name. FOUND 3,
     pre-existing: a defined map type with an array key carries no key lengths on its declaration, so
     `reflect.TypeFor[*M]().Elem().Key().Len()` (Go 2) refuses, and so do `reflect.TypeOf(M{}).Key()`,
     `reflect.TypeOf(&dm).Elem().Key()` for `var dm M`, and a nil `type PM *map[[2]int32]bool`; measured with probe
     fold-probe, 7 of 8 lines red against go run (the control, `&m2` of a live unnamed map literal, reads 2). Its cure
     is a declaration stamp, a later step of this seat after E2; the converter unit test
     TestDefinedMapTypeCarriesNoKeyLengthsYet pins today's emission. 2026-12-11, P2 (E2 restack onto T33): P1's
     R-NADIM-ELEM declaration stamp `/*key[2]*/` cures the defined map type M: fold-probe a3 TypeFor[*M], a4
     TypeFor[M], a6 TypeOf(&dm) and a7 TypeOf(M{}) read 2 at the restack. Three lines still refuse, each under a
     bullet: a1 `&m` of a nil unnamed map and a2 `new(map[[2]int32]bool)` under the NIL-map-behind-a-pointer bullet,
     and a5 the nil PM under the narrowed bullet. The pin, renamed TestDefinedPointerToMapCarriesNoKeyLengthsYet,
     keeps PM's declaration and takes M's stamp as its control.
     2026-12-22 (C3, claude/c3-nil-slice-array-length): the address of a nil map and a variable holding
     `new(map[[2]int]bool)` answer, since the pointer names the lengths where it enters any; the two GolibTests arms
     flipped. Measured with a probe against go run: only `reflect.TypeOf(new(map[[2]int]bool))` still refuses. -->
<!-- P2-DIMS-FOLLOWON E1, 2026-12-08 (COORD rulings 2026-12-08T08:55Z and 09:42Z, i9's reflect2 probe table relayed
     08:38Z): reflect.New of a type whose zero value cannot say its array lengths -- a nil slice, map, pointer or
     channel -- mints a box that carries them (GoReflect.NewPointerBox with dims, an ArrayDimsBox with key dims), and the
     Value it answers takes the key dims too. So `reflect.New(sa).Interface()` reads *[][2]uint8, and the key of a map in
     a box reflect.New made keeps its length: that clause left the bullet above, and its GolibTests pin flipped to a
     green arm (MapKeyDimsCarrierTests.TheKeyOfANilMapInAReflectNewBoxKeepsItsLength). Guard: ReflectNilSliceDims rows
     7, 8 and 7m, red at 43232038925. An array pointee keeps the plain box: its own value says its length. -->
<!-- P2-DIMS-FOLLOWON c type level, 2026-12-08 (COORD ruling 2026-12-08T08:55Z, item iv): a slice whose element is a
     pointer reaching an unnamed array records the flat pointer-through lengths where it is made (the converter's
     sliceElemArrayDims takes nilPointeeDims for a pointer element; a literal, make or reslice gets the
     GoReflect.WithElemDims wrap), a named slice type's wrapper hands its record to TypeOf at any length when its
     element is such a pointer, and Value.Index's slice arm passes the slice's dims to the element. A pointee reached
     only through named arrays needs no record and takes none. So the carry paragraph gains the slice of array
     pointers. Still refused, a new bullet: a growing append's fresh backing (GoReflect.TypeLayout.cs's recorded
     boundary) and an array of array pointers with no live element; a NIL slice of array pointers joins the nil-slice
     bullet (E2). Guard: ReflectSliceArrayPtrDims, 22 lines output-compared, 16 red at 914ef0eabc. Each shape still
     refused is pinned (COORD 2026-12-08T20:14Z): GolibTests SliceArrayPointerDimsTests, three Pinned arms. -->
<!-- 2026-12-09 (COORD 2026-12-09T03:06Z): the nil slice and nil map lines a red ReflectNilSliceDims carried (1c, 1d,
     14, b3, b4, b7, c4) left its compared output until E2 lands, so the row is green; each shape is pinned instead,
     GolibTests NilSliceAndMapDimsPinTests (a nil slice of arrays, a nil map with an array key) and
     SliceArrayPointerDimsTests (a nil slice of array pointers). -->
<!-- 2026-12-09, P2-DIMS-FOLLOWON E2 (COORD 2026-12-09T08:46Z GO, 09:35Z prediction accepted), branch
     claude/p2-dims-e2: those seven lines are back in ReflectNilSliceDims and equal go run (red at 20d027bbff,
     red row 5a8b25a3c6). The converter appends OrTypedNil(dims) / OrTypedNilKeyDims(keyDims, dims) where a nil-able
     slice or map of arrays reaches an empty-interface slot, and the interned box carries the lengths (golib
     NilContainerBoxOfDims). Converted probe at the E2 converter and core, linux, against go run: gob Encode of a nil
     [][4]int32 passed directly encodes and decodes as Go; %T of a nil [][4]byte prints [][4]uint8; a nil map's
     element and key lengths read 4 and 3; assignment, var spec, return, send, keyed field and map value all read 4;
     through a type parameter TypeOf(v).String() prints [][?]int32 (Go [][4]int32) and gob Encode panics with the
     refusal (Go encodes). The pins stay as E2's limit: a nil boxed with no conversion written in the program. -->

<!-- 2026-12-08, P5 P5-DEFINED-NAMEDPTR (claude/p5-defined-namedptr), COORD 213938Z (the pin rule): `type P2 P` over
     `type P *[4]int` is emitted as P's pointer class without P's `/*[4]*/` dims stamp. Converted probe at 78cd0aa80d
     against Go 1.26.11: a nil P2's Elem().Len() refuses by name where Go prints 4, its Elem() prints `[]int` where Go
     prints `[4]int`, and a live P2(&a) and a nil P answer 4. Census 0: no std package or test file and no atlas module
     declares a defined type over a named pointer-to-array, so it is disclosed rather than cured. Pin:
     TestDefinedTypeOverNamedPointerToArrayCarriesNoDims (a planted stamp in visitIdent turns it red). -->

## <a id="two-reflecttype-values-of-one-go-type-differ-where-one-does-not-know-an-arrays-length"></a>Two `reflect.Type` values of one Go type differ where one does not know an array's length {#two-reflecttype-values-of-one-go-type-differ-where-one-does-not-know-an-arrays-length}

**Symptom.** New in go2cs 1.26.12.1, and silent: two `reflect.Type` values that are one type in Go are not equal,
`AssignableTo` is false, and a `map[reflect.Type]…` has no entry. The first program to meet it makes a type from `T` inside a
generic function and compares it with the same type written outside:

```go
func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

names := map[reflect.Type]string{reflect.TypeFor[[3]int](): "vec"}
t := typeOf[[3]int]()
fmt.Println(t, t == reflect.TypeFor[[3]int](), names[t])
// Go: [3]int true vec    go2cs: [?]int false
```

One of the two types has an unnamed array in it (`[3]int`, `[][3]int`, `*[3]string`) and comes by one of these ways:

- `reflect.TypeFor[T]()`, `(*T)(nil)`, `[]T(nil)`, a struct, a func or a channel made from `T`, in a generic function or
  in a method of a generic type;
- `In` or `Out` of a func or a method whose parameter or result is a slice, a map, a channel or a func with an array in it,
  `reflect.TypeOf(func([][3]int) {}).In(0)`; an array and a pointer to one are right;
- the type of a result of `reflect.Value.Call`, an array too;
- `Elem` of a channel type with a slice, a map or a pointer to an array in it (`chan [][3]int`, `chan *[3]int`; `chan [3]int` is
  right), and of an array type with a slice, a map or a channel in it (`[1][][3]int`).

It also happens where `v` is one of these and the type is `reflect.TypeOf(v)`:

- a nil pointer, map or channel with an unnamed array in its type (`*[3]string`) that `reflect` read out of a slice or a map;
  a pointer or a channel also out of a struct field;
- any nil value with such a type, a slice `[][3]int` too, that a generic function of your own turned into an `any`;
- an array of pointers to unnamed arrays whose first element is nil.

```go
type Row struct{ Name *[3]string }

v := reflect.ValueOf(Row{}).Field(0).Interface()
fmt.Println(reflect.TypeOf(v), reflect.TypeOf(v) == reflect.TypeFor[*[3]string]())
// Go: *[3]string true    go2cs: *[?]string false

a, b := [2]*[3]string{}, [2]*[3]string{new([3]string)}
fmt.Println(reflect.TypeOf(a) == reflect.TypeOf(b)) // Go: true    go2cs: false
```

go2cs 1.26.11.1 answered true in nearly all these places, since it knew the length in neither type. So it also answered true for
`*[3]string` and `*[4]string`.

**`reflect.DeepEqual` is right for two of these values of one type**: a length that one side does not know is no difference. So
it is also true where the two types differ in that length only, `*[3]string` and `*[4]string`, and both values are nil or
empty: a pointer, a slice, a map, a channel, or a slice of nil pointers. Go says false, and so did go2cs 1.26.11.1 for part of
them. Where the lengths are known, and for arrays with elements, it compares them as Go does.

**Cause.** As in the entry above, a C# type does not say an array's length. A type takes it from a live array or from the
place in the program that made it, and these values have neither. The type prints with a `?` for the length.

**Workaround.** Give the array a type of its own, `type Vec [3]int`: `typeOf[Vec]()`, `func([]Vec)`, `chan []Vec`, `[1][]Vec` and a
result of `Call` are then right in every place above. Where the type has to stay, take the `reflect.Type` from outside the generic
function as an argument, or fill the map by the same generic function that reads it (`names[typeOf[[3]int]()] = "vec"`). For a
value, ask for the declared type and not for the type of the value: `reflect.ValueOf(r).Field(0).Type()` in place of
`reflect.TypeOf(v)`, and `reflect.TypeFor[[2]*[3]string]()` for the array. A type assertion or a type switch, `v.(*[3]string)`,
accepts the value too, but it also accepts it as a `*[4]string`. A slice that is not nil, `[][3]int{}`, has its type everywhere.

Tracked in [#90](https://github.com/ritchiecarroll/go2cs/issues/90).
<!-- 2026-12-27, P5, COORD 20261227T015829Z: the generic, func, Call, channel and array routes, found by a probe of 40 types by 63
     routes, docs/phase4/DATA-array-length-routes.md; 588 of its 2,400 marks were true in 1.26.11.1 and are false in 1.26.12.1.
     Each example and workaround was run beside go run on go1.26.12 and the published 1.26.11.1, linux-x64. -->
<!-- 2026-12-25, P6 (J335). Found with random programs: 40 and 60 ways to make a value of a random type, compared with ==, as
     map[any] keys, by DeepEqual, type switch, assertion and TypeOf, beside go run on go1.26.12 and the published 1.26.11.1,
     linux-x64. DeepEqual was false too until the same change (sameType in src/core/reflect/deepequal_impl.cs); guard: the
     behavioral row DeepEqual, lengths.go. Its price, from the A reviewer's 50 lines: 22 pairs of one type repaired, and the
     same 22 with another length true as well; 1.26.11.1 answered false for both in 13 of them and true for both in 7.
     The symptoms and each workaround were run there and with 1.26.11.1. For the array,
     the length comes from the first element alone: ArrayDimsOfValue, src/core/golib/GoReflect.TypeLayout.cs. -->

## <a id="an-empty-map-made-under-an-alias-or-a-longer-type-written-in-typefor-is-not-the-type-the-other-side-answers"></a>An empty map made under an alias, or a longer type written in `TypeFor`, is not the type the other side answers {#an-empty-map-made-under-an-alias-or-a-longer-type-written-in-typefor-is-not-the-type-the-other-side-answers}

**Symptom.** `reflect.TypeOf(v) == reflect.TypeFor[T]()` is false for a `v` of type `T`, `AssignableTo` is false, and a
`map[reflect.Type]…` has no entry, with no error, where one of the two does not know an array's length:

- `v` is an empty map that a literal or a `make` made under the name of an alias, with an unnamed array as its key or its element:
  `Set{}` and `make(Set)` for `type Set = map[[16]byte]bool`, and `Sizes{}` for `type Sizes = map[string][2]int`;
- `T` is a map written out with one more length inside than its first key or its first element: another map with an array key
  (`map[[3]int]map[[2]byte]string`, `map[string][5]map[[8]byte]int`) or a defined array type (`map[[3]int]quad` and
  `map[string][2]quad` for `type quad [4]int32`);
- `T` is a slice or a channel of a map with an array key: `[]map[[2]int]string`, `chan map[[2]int]string`;
- `T` is an array of a defined array type, or of a map with an array key: `[2]quad`, `[2]map[[2]int]string`, and a pointer to one.

```go
type Set = map[[16]byte]bool

names := map[reflect.Type]string{reflect.TypeFor[Set](): "a set"}
fmt.Println(reflect.TypeOf(Set{}) == reflect.TypeFor[Set](), names[reflect.TypeOf(Set{})])
// Go: true a set    go2cs: false

t := reflect.TypeFor[[]map[[2]int]string]()
fmt.Println(t, t == reflect.TypeOf([]map[[2]int]string{}))
// Go: []map[[2]int]string true    go2cs: []map[[?]int]string false
```

The side that does not know the length prints a `?` for it, and panics where the length is read: `reflect.TypeOf(Set{}).Key().Len()`,
`t.Elem().Key().Len()`, and `AssignableTo` with `reflect.TypeFor[[2]quad]()`. A map that has an entry is right, and so is a nil one
of an alias. `reflect.DeepEqual` is not affected.

go2cs 1.26.11.1 answered true for all but the arrays: it knew the length on neither side, printed `map[[]uint8]bool`, and gave 0 for
it. For the arrays it answered as go2cs does now.

**Cause.** As in the two entries above, a C# type does not say an array's length, so the place in the program that names the type
records it. An alias's name at a literal or a `make` records none. `TypeFor` leaves a type out where it has no place for one
of the lengths, and a value of the type records those it can.

**Workaround.** Give the map a type of its own in place of the alias, or in place of the map inside: `type Set map[[16]byte]bool`,
`type M map[[2]int]string` with `[]M`, `chan M`, `[2]M` and `map[[3]int]M`. Where the alias has to stay, write the type out where the
empty map is made, `map[[16]byte]bool{}`. In place of `TypeFor`, ask an empty value for its type, `reflect.TypeOf([2]quad{})` or
`reflect.TypeOf(map[[3]int]quad{})`: it is the type of every other value made so.

Tracked in [#90](https://github.com/ritchiecarroll/go2cs/issues/90).
<!-- 2026-12-25, P5 (J343, J344 and two notes of J348), COORD 20261225T224655Z: page now, cure in January (branch
     claude/p5-day-alias-map-lengths). J343: withMapDims in src/go2cs/convSliceExpr.go took the record from `new map<` alone, and an
     alias writes `new Set(`. The other three: typeForCarriesArrayDims in src/go2cs/typeForArrayDims.go. The cure was held back
     because it makes `reflect.TypeOf(v) == reflect.TypeFor[T]()` false inside a generic function that gets an alias's empty map,
     true today since neither side knows the length. Each line here, with the workarounds, was run beside go run on go1.26.12 and
     beside the published 1.26.11.1, linux-x64: 41 pairs of a value and a TypeFor, 199 lines. -->

## <a id="a-same-type-array-view-of-a-struct-field-has-three-limits"></a>A same-type array view of a struct field has two limits {#a-same-type-array-view-of-a-struct-field-has-three-limits}

Reading struct fields as an array of their own type, `(*[2]int)(unsafe.Pointer(&p.A))` for a
`p *struct{ A, B int }`, works as in Go when the element type is a number: the view reads `A` and `B`, a write
through `ar[1]` lands in `B`, it equals `(*[2]int)(unsafe.Pointer(p))`, a range and a whole-array read or write
work, `&ar[1] == &p.B` is true, and a view that would pass the end of the struct panics by name. Two things differ:

- **A struct that holds a reference ends the view at the field.** For `struct{ A, B int; Name string }`,
  `(*[2]int)(unsafe.Pointer(&s.A))` panics ("the view is 16 bytes and the field holds 8"), where Go reads `A` and
  `B`. A one-element view of the field can be indexed, and read or written whole; a slice of it, a range over its
  values and the address of an element panic by name.
- **A non-numeric element, a promoted field, a field of a slice or array element or of a call's result, or a
  named array type keeps the old route.** For `(*[2]bool)(unsafe.Pointer(&f.A))`,
  `(*[2]int)(unsafe.Pointer(&e.Promoted))` or `(*[2]int)(unsafe.Pointer(&ps[0].A))` an index panics
  (`index out of range [1] with length 0`, or a nil dereference for the `bool` element); for
  `q := (*A2)(unsafe.Pointer(&p.A))` with `type A2 [2]int` the conversion panics by name ("cannot view native memory
  as A2"), though an index in the same expression, `(*A2)(unsafe.Pointer(&p.A))[1]`, is right. Go reads the fields in each case.

**Workaround.** Read and write the fields by name, or keep the struct free of references and take the view from
the struct itself, `(*[2]int)(unsafe.Pointer(p))`.

The rule and its guards are in
[the conversion reference](ConversionStrategies-Reference/pointers.md#a-same-type-array-view-of-a-struct-field).

Tracked in [#102](https://github.com/ritchiecarroll/go2cs/issues/102).
<!-- 2026-12-09, P5 ARRAY-ALIAS-SCALAR-FIELD (claude/p5-array-alias-scalar-field on master 1053fcf9ce), COORD
     dispatch 012941Z, from i9's probe. The same-type numeric field view moved from array<T>.AliasPointer (no window
     over a field: length 0) to the field-view door, @unsafe.ArrayPointer<T>.Of. Census before the cut: std 0 on
     windows/amd64, linux/amd64, darwin/amd64 and linux/arm64, golang.org/x/sys 1 (linux), the rest of the atlas 0,
     behavioral goldens 0. Guards: behavioral ArrayAliasScalarField (10 lines output-compared, red at 919b6afe6a);
     converter TestNativeFieldArrayViewTakesASameTypeField (its controls are the third bullet's shapes); GolibTests
     FieldArrayViewOverGoStructTests ASameTypeViewPastTheStructsEndIsRefusedByName and the pin
     PinASameTypeViewOfAStructThatHoldsAReferenceEndsWithTheField. A third limit, `&ar[1] == &p.B` false, was retired by
     claude/g-array-pointer-identity on 2026-12-22; AnElementOfTheViewIsTheFieldsPointer asserts Go's answer.
     P3 072507Z (CLEAR WITH NITS) folded: the named array target and an array element's field joined the third bullet
     (measured with the cut converter: the named target refuses by name, the array element's field panics on index),
     and the one-element view's served forms are named. -->

## <a id="an-array-view-passed-to-a-parameter-is-read-in-place-only-within-its-own-package"></a>An array view passed to a parameter is read in place only within its own package {#an-array-view-passed-to-a-parameter-is-read-in-place-only-within-its-own-package}

A pointer to an array taken over other memory, `(*[25]uint64)(unsafe.Pointer(&d.a))`, has no array value of its own,
so the converted function that receives it as a `*[25]uint64` reads and writes its elements in place, as Go does:
an index, a store of the whole array, a load, a range, a slice and an element's address. The converter finds those
functions by following the calls a package makes to its own functions and methods, including calls at a `defer` or
`go` statement, calls with explicit type arguments, method expressions and methods of generic types. These shapes are
not followed:

- **A call from another package.** An exported `func F(a *[N]E)` that only another package calls with such a view
  panics on entry ("... over memory that does not start a Go array of its own has no array<T> to dereference"), where Go reads the array.
- **An indirect call, or a view stored first.** A call through a function value, a method value or an interface,
  and a view that reaches the function through a struct field, panic the same way.
- **A view returned by a function, a copy the function makes, or an element's address through the dereference.**
  `f(d.view())`, `c := a; c[1] = 7` inside the function, and `&(*a)[i]` inside the function panic by name. Write
  `a[i]` and `&a[i]`, and pass a variable that is assigned the conversion itself
  (`v := (*[N]E)(unsafe.Pointer(&d.f))`). A variable assigned a view that a function returns (`v := d.view()`) is not
  followed and panics the same way.
- **A view of a field whose bytes are inside a struct that holds a reference.** When the field is not an array of its
  own (a struct of words, a scalar) and the struct around it holds a reference (a string, a slice, a pointer), the
  function can index the view, load it, store it and range it, but a slice of it and the address of one element panic
  by name, as they do for the view itself (see
  [the same-type view entry](#a-same-type-array-view-of-a-struct-field-has-three-limits)). A field that is an array,
  such as `[200]byte`, has storage of its own and has no such limit.

**Workaround.** Pass the view to a function of the same package, called by name, or copy the array, work on the
copy and store it back (`v := *p; f(&v); *p = v`).

The rule and its guard are in docs/phase4/DESIGN-array-pointer-doors.md, section 24.

Tracked in [#102](https://github.com/ritchiecarroll/go2cs/issues/102).
<!-- 2026-12-16, P6 sha3 seat (claude/p6-sha3-native-array off master 2fee9c02ae), COORD ruling 20261216T082307Z, P5
     design read 20261216T083100Z (the three limits). Census before the cut: one live site in the atlas,
     golang.org/x/crypto/sha3 legacy_hash.go:117 (5 C#-only failures), the standard library 0 live on three GOOS.
     Guards: behavioral ArrayViewParameter (output-compared, red at 2fee9c02ae: panic at permute's call), converter
     TestArrayViewParameterReadsThroughItsBox. -->

## <a id="a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile"></a>A non-literal array stored into another package's inline array does not compile {#a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile}

**Symptom.** A converted package fails to build (CS1929 on `Assign`) when it stores an array value other than a
literal into an array field of a struct that another package holds inline: a variable (`m.Multiaddr = arr`), a call
result (`m.Address = four()`), another such field (`o.Multiaddr = m.Multiaddr`), or a swap of two of them.
Comparing such a field, and reading it into a variable of your own (`d := m.Multiaddr`), work as in Go.

**Cause.** A package that converts a struct whole through `unsafe.Pointer` (x/sys/unix's `IPMreqn` is one) holds its
array fields inline, as `array4<byte>` and its kin, so the struct has Go's layout. go2cs writes a store into such a
field as an in-place copy (`.Assign`, and `.Clone()` for each side of a swap), and the inline array types declare
neither. A literal store converts and runs: it is written as the field type's constructor,
`m.Multiaddr = new array4<byte>(...)`.
**Workaround.** Store a literal, `m.Multiaddr = [4]byte{arr[0], arr[1], arr[2], arr[3]}`, or copy element by
element, `for i := range arr { m.Multiaddr[i] = arr[i] }` or `copy(m.Multiaddr[:], arr[:])`. All three build and
print what Go prints.

The rule is in
[the conversion reference](ConversionStrategies-Reference/slices-and-arrays.md#an-array-literal-stored-into-an-inline-array-is-the-members-constructor).

Tracked in [#120](https://github.com/ritchiecarroll/go2cs/issues/120).
<!-- 2026-12-12, P6 x/net roots (claude/p6-xnet-roots), COORD 013704Z item 1 from P3's full read 002532Z (SHOULD-FIX:
     a disclosed shape owes a Known issue and a pin). The literal store was cured for x/net ipv4 (sys_asmreqn.go); COORD
     204118Z ruled the non-literal stores stay unspelled. Not a regression: the same .Assign at d9b1b9f4d5. Census: the
     x/net v0.58.0 closure has 26 .Assign stores, one into an admitted inline field, and it is the literal. Pin:
     TestInlineArrayForeignNonLiteralStorePinned (P3's probe shapes: a variable, a call result, another inline field,
     the swap; the literal store is its control). The three workarounds (a literal, an element loop, copy into a
     sub-slice) were built and run against the cut converter, output equal to go run. -->

## <a id="func-type-parameter-refused"></a>Some type parameters constrained to a func type are refused {#func-type-parameter-refused}

**Symptom.** Converting a package stops with error `GO2CS2025` where a generic function or type declares a type parameter whose
constraint has a func term beside a method (`interface{ ~func() int; M() }`), a union that holds a func type and another type
(`int | func()`), or a func type over a struct or interface written in place (`~func(struct{ N int })`). It stops too where such a
type parameter's value and its func type meet in an assignment of several values at once:

```go
func set[F ~func()](f F) F { _, f = two(); return f } // func two() (int, func())
```

Every other type parameter constrained to a func type converts: `func poll[F ~func() (bool, error)](f F)`,
`func Filter[T any, I ~func(func(T) bool)](seq I, keep func(T) bool) I`, a union of func types.

**Cause.** go2cs writes such a type parameter as a C# type parameter that any delegate satisfies, and writes out each conversion Go
makes between it and the func type. A C# delegate has no methods of its own and shares no constraint with another type, a struct written in
place has no name at the constraint, and one value among several has no expression to write its conversion on.

**Workaround.** Use the func type in place of the type parameter, `func poll(f func() (bool, error))`, or a named func type,
`func poll(f ConditionFunc)`. For several values, declare variables with `:=` first and assign them after.

Tracked in [#141](https://github.com/ritchiecarroll/go2cs/issues/141).

## <a id="a-constraint-that-is-an-array-type-with-no-tilde-does-not-build"></a>A constraint that is an array type with no tilde does not build {#a-constraint-that-is-an-array-type-with-no-tilde-does-not-build}

**Symptom.** `type Quad interface{ [4]byte }`, or an interface whose one term is a struct type with an array in it, fails to
build with CS0527. A slice, a map, a channel, a func and a struct type without an array build there.

**Cause.** go2cs takes the array for an interface that `Quad` embeds. It does so on purpose for now: C# has no length for an array
that is a type argument, and a few zero values of such a type parameter would be arrays of length 0 with no message
([The zero value of a type parameter whose type argument is an array](#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array)).

**Workaround.** Write `interface{ ~[4]byte }`, which takes `[4]byte` too, and put the array in a struct, or name its type, where a
generic type holds a value of the parameter.

Tracked in [#154](https://github.com/ritchiecarroll/go2cs/issues/154).
<!-- 2026-12-24 (COORD, row 519, on C3's 2025c3bcd4): exprIsTypeConstraint; TestAnArrayAloneInAConstraintIsNoTerm. The second
     reader's ZzN15: `s := set[K]{n: 1}; return s.last` printed [] for Go's [0 0 0 0], where the program did not build before. -->

## <a id="in-generic-code-x--b-on-a-target-whose-index-is-a-call-can-divide-complex-values-by-nets-rule"></a>In generic code, `x /= b` on a target whose index is a call can divide complex values by .NET's rule {#in-generic-code-x--b-on-a-target-whose-index-is-a-call-can-divide-complex-values-by-nets-rule}
**Symptom.** In a generic function whose type parameter allows `complex128`, `xs[next()] /= b` divides by .NET's
rule for complex numbers, so a zero divisor gives `(NaN+NaNi)` where Go gives `(+Inf+NaNi)` for `(1+0i)/0`. A finite,
non-zero divisor gives the same value in both.
**Cause.** go2cs divides `complex128` values with a port of Go's runtime division
([A complex128 division calls golib's `quo`](ConversionStrategies-Reference/native-and-narrow-integers.md#a-complex128-division-calls-golibs-quo-gos-runtime-division)).
For `x /= b` on a type parameter it writes `x = quo(x, b)` where `x` can be read twice without repeating a call, a
map element included. Any other target keeps C#'s `/=`, which takes .NET's operator. This is new in 1.26.12.1; in
1.26.11.1 every `complex128` division takes .NET's operator.
**Workaround.** Read the index once: `k := next()` and then `xs[k] /= b`.

Tracked in [#51](https://github.com/ritchiecarroll/go2cs/issues/51).
<!-- 2026-12-01, i9 (claude/i9-constant-fidelity, P3's early read 20261201T003704Z NIT 2): complexDivision.go's
     complexCompoundAssign declines a type parameter's target that isSideEffectFreeLvalue rejects, because the
     `ref this` QuoAssign twin needs a struct constraint on a type parameter. P3's probe: `xs[next()] /= b` over a
     `T Cplx` emits `xs[next()] /= b;`. -->

## <a id="a-type-parameter-with-the-name-of-its-own-type-does-not-build"></a>A type parameter with the name of its own type does not build {#a-type-parameter-with-the-name-of-its-own-type-does-not-build}

**Symptom.** `type Box[Box any] struct{ v Box }` stops the C# build with CS0694, "Type parameter 'Box' has the same name as the
containing type, or method". In Go the parameter hides the type's name inside the declaration. A function with such a parameter,
`func Same[Same any](x Same) Same`, builds and runs as in Go.

**Workaround.** Give the parameter another name: `type Box[T any] struct{ v T }`. The package `vdaf/prio3/arith` of
`github.com/cloudflare/circl` v1.6.5 is written so (`Vec` and `Poly`), and its `prio3` packages import it.

Tracked in [#194](https://github.com/ritchiecarroll/go2cs/issues/194).
<!-- 2026-12-27, found by P2 while measuring issue 143's branch over 25 modules. Read by C2 with the published 1.26.12.1, linux/amd64: a
     struct and a constraint interface (`type Vec[Vec ~[]E, E any] interface`), one CS0694 each; the renamed form equals go run of
     go1.26.12. circl itself was read by P2, not here. -->

## <a id="three-uses-of-the-pointer-method-constraint-idiom-are-refused"></a>One use of the pointer-method constraint idiom is refused {#three-uses-of-the-pointer-method-constraint-idiom-are-refused}
The idiom `func F[T any, PT interface{ *T; M() }]`, in its inline spelling or through a named constraint such as
`type Setter[T any] interface{ *T; Set(string) }`, converts and runs as in Go: `PT` becomes `ж<T>` and its methods
are called through a shape witness (see
[the reference](ConversionStrategies-Reference/generic-constraints.md#the-pointer-method-idiom-t-any-pt-interface-t-m--erases-pt-and-calls-its-methods-through-a-shape-witness)).
That is go2cs 1.26.12.1; go2cs 1.26.11.1 has no shape witness and does not convert the idiom to working C#.
One use is refused by name with [`GO2CS2013`](DiagnosticCodes.md), and the package is not converted (a `PT`
converted to a non-empty interface converts, through its dynamic type): a type argument whose pointer is not to a named
type the converted package can name (its own, or an exported one of a package it imports), such as another package's
unexported type, reached by inference. A pointer to a generic named type (`F[Pair[int]]`) converts, and so does `PT`
passed on to a generic function under another constraint
(see [the reference](ConversionStrategies-Reference/generic-constraints.md#a-generic-type-takes-the-witness-of-its-own-constraint)).

A function its own package never instantiates with a pointer, one written only for its importers, converts too
wherever it calls a method through `PT`: it is witnessed from its own source, and an importer's pointer names the
declaring package's dynamic witness (`shape.IdentInline_PΔshapeDyn<ж<elem.Item>, elem.Item>`). One whose body calls
no method through `PT` keeps the erased form. A method called through a `PT` whose constraint mentions `PT` itself
(`interface{ *T; Next() PT }`) is still refused ([`GO2CS2013`](DiagnosticCodes.md)), since that constraint takes no
witness; converting `PT` to the interface and calling the method on the interface value converts there:
`var q Positioner = p; q.Pos()`. A method of a generic type that calls a method through its receiver's `PT`
(`func (b Box[S, P]) Do() string { return P(&b.s).Name() }`) is refused the same way where the type's own package never
instantiates the type with a pointer: the type's methods are not witnessed there, so write the operation as a generic
function under the same constraint. Where the package does, the method converts, for the package's importers too. The
type's other methods convert.
**Workaround**: instantiate over a named type of the package that declares the method itself.

Tracked in [#142](https://github.com/ritchiecarroll/go2cs/issues/142).
<!-- 2026-12-26 (G, 20261226T195738Z; beside go run at the converter of a6dc9887b8, windows/amd64, go1.26.12): zap's shape in
     three packages (the constraint in zap, ObjectMarshaler in zapcore, the pointer in main), a method called through P in its
     place, and the inline spelling are as in Go now, so the paragraph about a caller of `ObjectValues` is out. Box in a
     library: refused where the library never instantiates it, as in Go where it does. The note below is older. -->
<!-- 2026-12-05 (G, COORD on the zap layer B READY; claude/g-zap-ptcore-dynamic 049160dbff, seated train 29).
     refusesPointerCorePlusMethods (src/go2cs/nonSelfConstraintProxyRefusals.go) refuses a pointer type argument
     against a GENERIC named constraint whose type set holds a pointer to a type parameter beside methods, unless the
     shape witness takes the site (an in-package instantiation). Probe at the seat converter, a library generic and
     a main-package importer, go run printing the same line in each arm:
     - named constraint `P MPtr[T]`, P passed as the interface: GO2CS2005 at the importer, not converted;
     - inline constraint, P passed as the interface in a plain function body: converts, build CS1503;
     - inline constraint, P's method called in a plain function body: converts, build CS1061.
     The two plain-function arms are what train 29's function refusals name; the first of them is the ruled
     follow-up. The working shape, a function that hands P to a generic type whose methods use P as a value, is the
     behavioral row PointerCoreTypeDynamic, which lands with the seated branch. -->

## <a id="an-interface-compared-with-a-nil-pointer-variable-gives-the-wrong-answer"></a>With the go.* 1.26.12.2 packages or earlier, an interface compared with a nil pointer variable gives the wrong answer {#an-interface-compared-with-a-nil-pointer-variable-gives-the-wrong-answer}

**Symptom.** An interface that has methods, compared with a variable that holds a nil pointer, gave the opposite of Go's
answer, and nothing reported it:

```go
var s Shape  // an interface with a method
var p *Square

fmt.Println(s == p) // Go prints false, the converted program printed true

s = p
fmt.Println(s == p) // Go prints true, the converted program printed false
```

`!=` is wrong in the same way, and so is `err == p` with an `error`. The pointer can also be a field or a call's result. A nil
pointer of another type than the interface holds was unequal, as in Go, except that a nil interface was equal to it.

In a `switch` over an interface, a nil interface took the first `case` that holds a nil pointer, and an interface that holds
a nil pointer did not take its case. This is so for a `switch` over `any` too, where the plain comparison was right.

Right before: a comparison with the word `nil` or with a pointer that is not nil, `==` of two structs or two arrays that hold
such interfaces, and a map with such a key.

**A program that uses `go/types` can stop at its start for this reason**, with
`panic: double declaration of predeclared identifier`. It does so when its `go.mod` says Go 1.22 or older, because Go then
sets `gotypesalias=0`, and `go/types` makes such a comparison while it starts. `github.com/swaggo/swag` is such a module: its
`go.mod` says `go 1.18`.

**Cause.** The pointer reached the comparison as a plain `null`, without its type. Go converts it to an interface first, and an
interface that holds a nil pointer is not a nil interface.

**Fixed in the release after 1.26.12.2.** The cure is in the `go.lib` package, so a new build with the newer packages is
enough. On an older release, convert the pointer yourself, `s == Shape(p)`. For `go/types`, write `go 1.23` or later in
`go.mod`, or `//go:debug gotypesalias=1` in the file with `main`.

One form is left: in a `switch` over an `any` that holds a nil `unsafe.Pointer`, a `case` with a nil `unsafe.Pointer` variable is
not taken. The plain comparison is right.
<!-- 2026-12-27 (P5, claude/p5-interface-nil-pointer-compare; found by the tests of github.com/swaggo/swag v1.16.6 on the
     sealed 1.26.12.2, 0 of 394 run: go.mod says go 1.18, and Scope.Lookup compares a nil Object with universeAnyAlias before
     that is set). The public 1.26.12.1 gives the same. Cured by builtin.AreEqual(interface, pointer) and its mirror.
     Guard: behavioral row AnyFromInterfacePointerCompare, nilpointers.go (8 of 15 lines wrong before) and nilholders.go (15 of 33),
     and InterfacePointerCompareTests. -->

## <a id="value-holder-of-a-generic-interface-at-a-pointer"></a>A generic interface used only as a constraint, met at a pointer {#value-holder-of-a-generic-interface-at-a-pointer}
**Symptom.** `func size[E key, D holder[E]](d D) int`, with `type holder[E key] interface{ Key() E }`, does not work
where `E` is a pointer such as `*smallKey`:
- `D` is a value type (`func (p pocket) Key() *smallKey`): the converted call does not compile
  (CS0311: `ж<smallKey>` does not implement `key`).
- The function also needs a shape witness for `E`, as an unexported `fill[E key, D holder[E]](dst map[string]E, d D)`
  does: the package is refused with [`GO2CS2013`](DiagnosticCodes.md).

Where `D` is a pointer too, the call does not compile either (CS0311).
**Cause.** A function that names `holder` only in its own type parameter list keeps its C# constraints and is called at
the interface forms, `size<key, holder<key>>`. A value type has no such form, and a witnessed `E` does not meet
`holder`'s own constraint.
**Workaround.** Take the interface as the parameter's type: `func size[E key](h holder[E]) int`, called as
`size[*smallKey](pocket{k})`. That converts and runs as in Go.

Tracked in [#142](https://github.com/ritchiecarroll/go2cs/issues/142).
<!-- 2026-12-22, P3 030952Z (P3I4, N4, N7) on the fold ea90f4d0be. Pin: TestShapeWitnessConstraintOnlyInterfaceKnownIssue. -->

## <a id="generic-named-pointer-refused"></a>A generic named pointer type is refused {#generic-named-pointer-refused}

**Symptom.** Converting a package stops with error `GO2CS2022` where it declares a generic named pointer type,
`type G[T any] *T`, a type defined over an instantiation of one, `type G2 G[pair]`, or, inside a generic function or
method, a pointer type over its type parameters, `type pt *T` in `func f[T any]`. The diagnostic names the
declaration.

**Cause.** go2cs emits a named pointer type as a struct over the pointer, and that struct takes no type parameters, so
`G[pair]` would name a struct that does not exist and the package would not build. A type declared inside a generic
function is lifted with the type parameters it names, so `type pt *T` there is a generic named pointer too. The
conversion is refused rather than written to fail at the C# build. A named pointer type that is not generic converts, and so does a type defined
over one, in the same package or another (`type P2 P` over `type P *pair`, `type B lib.P`).

**Workaround.** Declare the pointer type for each type argument the package uses, `type GPair *pair`, or use the
pointer type `*T` directly.

Tracked in [#150](https://github.com/ritchiecarroll/go2cs/issues/150).
<!-- 2026-12-08, P5, seat P5-DEFINED-NAMEDPTR (COORD ruling 20261208T153623Z: generic named pointers out, refused by
     name when reached, with a known-issue line for that remainder). Measured at the seat's converter before the
     refusal: `type G[T any] *T; type G2 G[pair]` emitted `partial class G /*ж<T>*/;` and `partial struct G2 /*G<pair>*/;`
     with uses spelled `G<pair>`, a class of arity 0 (CS0308). Census before the cut (go1.26.11 GOROOT and the 100-module atlas, by a source grep): no std package or test file and no atlas module declares
     a generic named pointer type (go/types' api_test.go spells one inside a source string only). The seat retired the entry it replaces here, "A defined type over
     a named pointer type does not compile", which it cured (behavioral DefinedNamedPointer). Refusal in
     src/go2cs/genericNamedPointerRefusal.go (GO2CS2022), pinned by TestGenericNamedPointerRefused (3 refused shapes,
     4 admitted). 2026-12-17, P1 pair A: the local form joined when the other local kinds began to bind the enclosing
     type parameters; before, `type pt *V` in a generic function lifted as a non-generic `partial class f_pt /*ж<V>*/`
     (CS0246). The test now has 7 refused shapes and 7 admitted. Census (GOROOT go1.26.12 and the behavioral corpus, a
     source grep for function-local `type X *...`): no such declaration is in a generic function. The pair A fold
     walks the whole type rather than eight levels deep: 9 refused shapes, 7 admitted. -->

## <a id="generic-defined-interface-refused"></a>A generic defined type over a named interface is refused {#generic-defined-interface-refused}

**Symptom.** Converting a package stops with error `GO2CS2024` where it declares a generic defined type over a named
interface, `type Gen[V any] Lookup[string, V]` or `type G[V any] fmt.Stringer`, or declares a type inside a generic
function over an interface instantiated with that function's type parameters, `type L Lookup[string, T]`, directly
or through a local alias that carries one (`type A = []T; type L Lookup[string, A]`), or with a type the function
declares (`type E struct{ v int }; type L Lookup[string, E]`). The diagnostic names the declaration.

**Cause.** go2cs declares a defined type over a named interface as a `using` alias of that interface, so the two are
one C# type with one method set, as they are in Go. A `using` alias takes no type parameters, so these declarations
have no C# form, and the package would not build. The conversion is refused rather than written to fail at the C#
build. A defined type over a closed instantiation converts (`type Limiter TypedLimiter[any]`), in the same package or
another, and so does a generic interface literal (`type G[V any] interface{ M(V) }`) and a generic type over the empty
interface (`type G[V any] any`).

**Workaround.** Declare it as a generic alias, `type Gen[V any] = Lookup[string, V]`, which converts, or use the
interface directly.

Tracked in [#151](https://github.com/ritchiecarroll/go2cs/issues/151).
<!-- 2026-12-14, P2, seat claude/p2-defined-generic-iface-alias (COORD 122235Z), from P3's SHOULD-FIX 1 of 153930Z:
     the seat's cure makes a closed instantiation a `global using` (interfaceAliasRHS), which cannot carry type
     parameters. Measured at base 523b7d87e0 (probe, convert only): `type Gen[V any] Lookup[string, V]` emitted
     `partial struct Gen<V> /*Lookup<@string, V>*/;` (the wrapper whose conversions are CS0552), `type G2[V any]
     fmt.Stringer` emitted only a `// type` comment while its uses named `G2<nint>`, and `type L Lookup[string, T]`
     inside `func open[T any]` emitted `internal partial struct open_L /*Lookup<@string, T>*/;` naming an undeclared T.
     Census of the refused shapes (go/types, scratch tool): 0 in std with tests on linux, windows and darwin (Go
     1.26.12 GOROOT), 0 in the behavioral corpus, 0 in the client-go v0.37.0 module; a source grep of every k8s.io
     module in the closure found none either. So no package converted today is refused.
     Refusal in src/go2cs/genericDefinedInterfaceRefusal.go (GO2CS2024), pinned by TestGenericDefinedInterfaceRefused
     (10 refused shapes, 13 admitted) and TestInterfaceAliasRHSClosedInstantiation.
     2026-12-15, P2 fold of P3's close-check 001336Z (COORD 004649Z): a local alias or local defined type carrying the
     type parameter is refused too (it emitted `global using f_L = ...Unused<go.slice<go.T>>`, naming go.T), and a
     selector's Sel, a struct field's name and a func parameter's name spelled like a type parameter no longer refuse. -->

<!-- 2026-12-18, P5 (claude/p5-uid-generic-defined-basic; COORD 20261218T053442Z): the entry "A generic defined type
     over another generic defined type does not build when converted to its basic type" (added 2026-12-16 by the NOTE 4
     fold, 3659ec995a) is removed: the converter now writes `type UID[T any] ID[T]` as `partial struct UID<T> /*num:nint*/;`,
     over the basic underlying, as it writes `type PUID Plain`, so int(u) and ID[T](u) build. No published release carried
     the entry; before cure A (f0a5c7c05c) `ID<T>` itself was CS0308. Guarded by GenericDefinedForeignShapes (UID, UKey,
     IntID, MID, MIntID) and genericNamedBasicBase_test.go. -->

## <a id="defined-interface-reflect-name"></a>Reflection names the interface, not a defined type over it {#defined-interface-reflect-name}

**Symptom.** For a defined type over a named interface, `reflect.TypeFor[Limiter]().Name()` answers the interface's
name where Go answers the defined type's: with client-go workqueue's `type RateLimiter TypedRateLimiter[any]`, C#
reports `TypedRateLimiter[interface {}]` where Go reports `RateLimiter`. `String()` and `PkgPath()` follow it, and
`reflect.TypeOf((*RateLimiter)(nil)).Elem()` answers the same. For the same reason a pointer to the defined type and
a pointer to the interface are one type: with `n` a `RateLimiter`, `any(&n).(*TypedRateLimiter[any])` succeeds where
Go's fails, and a type switch with both pointer cases takes the first.

The same holds for a defined type over an unnamed interface, `type Any interface{}`, inside another type: `%T` of a
`[]Any` is `[]interface {}`, and `any(s).([]interface{})` succeeds for it. The type of a struct field `A Any` does have its
name, so a type that reflection makes from the field's type is not the one that the program writes: with `at` the
field's type, `reflect.SliceOf(at) == reflect.TypeOf([]Any{})` is false where Go says true, and so is `AssignableTo`
between the two. `Interface()` of the made value holds a `[]Any` all the same.

**Cause.** go2cs declares such a type as a `using` alias of the interface, so the two are one C# type, as their
method sets are one in Go, and an alias leaves no name behind at run time. Renaming the type at a direct
`reflect.TypeFor[X]()` alone would break what Go guarantees and std's reflect `TestTypeFor` checks: that
`TypeFor[X]()` and the type reached through a pointer to X are one `reflect.Type`.

**Workaround.** Compare reflected types with each other rather than by name, or declare the type as an interface
literal (`type RateLimiter interface{ TypedRateLimiter[any] }`), which is a real C# interface with its own name.
For an empty interface, write an alias: `type Any = interface{}`.

Tracked in [#151](https://github.com/ritchiecarroll/go2cs/issues/151).
<!-- 2026-12-14, P2, seat claude/p2-defined-generic-iface-alias: measured by the row DefinedTypeOverGenericInterface
     at cure b03e209dc0 (C# printed `TypedLimiter[interface {}] Lookup[string,int] gilib.TypedLimiter[int]`
     where go run printed `Limiter Names main.Ints`); the non-generic `type source io.Reader` shares the cause
     (interfaces.md, "reflection reports the interface's name"). A direct-TypeFor carrier arm was drafted and
     dropped: std reflect's TestTypeFor (`type myiface any`, `new(myiface)` against `TypeFor[myiface]()`) passes
     today because both sides name the interface, and would fail with only one side renamed. Census of direct
     reflect.TypeFor / TypeOf((*X)(nil)).Elem() over such an X (go/types, scratch tool): std x3 with tests 2 sites,
     both in reflect's own tests (myiface, structFieldType); behavioral 3, all in this row; client-go 0.
     The pointer sentence is by reading (P3 NIT 2, 2026-12-14 21:29Z): `ж<X>` over the alias is `ж<I>`; not run.
     2026-12-26 (P1, claude/p1-i55-defined-empty-interface): the paragraph on `type Any interface{}` was run beside go run. -->

## <a id="a-slice-or-map-over-a-defined-interface-type-has-the-type-over-the-interface"></a>`[]Any` and `[]any` are one type when `Any` is `type Any interface{}` {#a-slice-or-map-over-a-defined-interface-type-has-the-type-over-the-interface}

**Symptom.** For `type Any interface{}` or `type Rd io.Reader`, a slice, map, array, channel, func or pointer type that names it
is the type over the interface itself, **which is silent**. `reflect.TypeOf([]Any{1})` is `[]interface {}`, and so is the
type of a struct field `S []Any`, where Go says `[]main.Any`. `reflect.DeepEqual([]Any{1}, []any{1})` is true, and
`any([]Any{1}).([]any)` succeeds, where Go answers false to both. The `Value` of a field `A Any` has the right type.

A type that `reflect` builds over such a field's type, `reflect.SliceOf(field.Type)`, `MapOf`, `ArrayOf`, `ChanOf`, `FuncOf`,
`PointerTo` or `StructOf`, is right and has the name. An assertion and a type switch on a value of it answer as in Go, but
where the program cannot know which of the two types is asked for, they panic:
`go2cs: a value of type []main.Any met the type []interface {}, and the converted program does not tell the two apart`. That is
so in generic code (`x.(T)`, `x.([]T)`; one that calls `reflect.TypeFor[T]()` takes a value of its own type), in `reflect.TypeAssert`, for `x.(chan any)`, for a comparison with `==`, and in a
package that go2cs 1.26.12.1 or earlier converted and compiled. C# source that such a release converted, compiled again with a
newer golib, answers false to `x.([]Any)` on such a value, as it did. `ConvertibleTo` from its `*main.Any` to `*interface {}` is false, where Go
says true. A field `P *Any` or `S []Any` does not take such a value either: `v.Field(i).Set(reflect.New(anyType))` panics with
`value of type *main.Any is not assignable to type *interface {}`.

**Cause.** go2cs keeps such a variable as the interface itself, a plain C# `object` or `io.Reader`, so `[]Any` and `[]any` are one
C# type. Only the struct field remembers the name.

**Workaround.** Read a built value through `reflect`, or declare the element as a struct with one field. To fill a field `P *Any`,
make the value from the field's own `Value`, `reflect.New(v.Field(i).Type().Elem())`, and `reflect.MakeSlice(v.Field(i).Type(), n, n)`
for `S []Any`.

Tracked in [#151](https://github.com/ritchiecarroll/go2cs/issues/151).
<!-- 2026-12-27 (G, claude/g-i98-built-types; COORD's J474, from the reviewer's reading of 38f8d9099f): measured on windows/amd64 beside go run
     (go1.26.12), 174 lines: 59 as Go with 1.26.12.1, 168 here, 1 the refusal above, 5 the silent lines above. With 1.26.12.1 a
     value of most built types could not be made. A package compiled by 1.26.12.1 beside new code: 77 lines, each the answer of Go
     or the refusal, but for the declared values above. Guard: behavioral row ReflectDefinedInterfaceSlot, `built over` and `asserted`. -->

## <a id="a-recover-in-a-literal-passed-to-a-deferred-literal-can-stop-the-panic"></a>A `recover` in a function literal passed to a deferred literal can stop the panic {#a-recover-in-a-literal-passed-to-a-deferred-literal-can-stop-the-panic}

**Symptom.** In `defer func(g func()) { g() }(f)`, where `f` is a function literal that calls `recover`, that `recover`
stops the panic once the code is optimized: after the function has run some dozens of times, or in a program published
with ReadyToRun or Native AOT. In Go it returns nil and the panic goes on, because `f` is not the deferred function. The
same holds for every literal deferred with arguments that ends by calling `f`, such as `g := func(n int) { f() }` with
`defer g(1)`. In a Native AOT program published with `StackTraceSupport` set to `false`, it holds for every function
literal that calls `recover` and is called by a deferred function, and for every named one that a deferred func value calls
(`f := helper; defer f()`, where `helper` calls a function that recovers).

So does a named function that calls `recover`, when the deferred function calls it, does not recover itself, and is deferred
in one of four ways: as a method value kept in a variable (`f := t.clean; defer f()`), as a func value of a defined type, as
a func value with a result, or as a func made by `reflect.MakeFunc`. It does so too when the two have the same name, as when a
deferred `A.handle`, kept in a variable, calls `B.handle`.

**Cause.** go2cs reads from the stack which function called the literal. When the call is the last thing the deferred
literal does, optimized code leaves no frame for that literal. go2cs then compares the literal with the function that was
deferred, and it does not know that function when it was deferred with arguments. Without stack-trace data it has no name
to compare. A named function is compared by its name, and in the four ways above a small function
that go2cs or reflect makes is deferred, which hides that name.

**Workaround.** Call `recover` in the deferred function itself. To let the panic go on, do not call `recover` in `f`.

Tracked in [#77](https://github.com/ritchiecarroll/go2cs/issues/77).
<!-- 2026-12-22 (i9), claude/i9-aot-recover-frame. Found by the Native AOT pass at a9131cf867: row DeferRecoverInDeferred,
     its valueCalled case. A probe of 31 cases, each also on a goroutine, against go1.26.12 on win-x64 at 3103e696db: before,
     8 of 62 wrong on the JIT as it starts (a literal in a func value of a defined type, or with a result, lost its
     recover) and 28 of 62 with DOTNET_TieredCompilation=0; after, 0 and 2, the two being this entry's case. The
     row RecoverThroughFuncValue pins the cure, each case run 160 times so that the JIT optimizes it; it has no case of
     this entry's shape. GolibTests RecoverModelTests.ALiteralPassedToADeferredLiteralRecoversWhenOptimized pins today's
     wrong answer. defer g(1): P3's review of d3352034de. Without stack-trace data, win-x64: 30 of the 62 answer wrong,
     each a recover too many, none lost. -->

## <a id="a-deferred-func-value-can-lose-its-recover"></a>A deferred func value can lose its `recover` {#a-deferred-func-value-can-lose-its-recover}

**Symptom.** A `recover` that works in Go returns nil, and the panic goes on, when the deferred func was made by
`reflect.MakeFunc` from a function literal that calls `recover`:
`f := reflect.MakeFunc(t, func(...) {...}).Interface().(func())` and then `defer f()`. A named function or a method in place of the literal recovers as in Go, if the package also has a named
function of `f`'s own type that calls `recover`. Without one, it loses its `recover` too.

**Cause.** go2cs decides at run time whether the function that calls `recover` is the deferred one. Here reflect's own code
stands between the two.

**Workaround.** Defer a function of your own that recovers.

Tracked in [#77](https://github.com/ritchiecarroll/go2cs/issues/77).
<!-- 2026-12-22, P3's review of claude/i9-aot-recover-frame d3352034de (20261222T232424Z, items 1 and 3), linux-x64; both
     are older than that branch. Measured again on win-x64 at d3352034de against go1.26.12: me(t) loses the recover on the
     JIT, plain and with DOTNET_TieredCompilation=0, with GO2CS_MN=1 and without; defer t.rec(), defer (*T).rec(t) and a
     method value agree with Go. Native AOT not measured. The review's other case, a literal that waits, in a program
     built with async twins, is cured with claude/i9-recover-twin-pair: the generated pair's Invoke stood between the
     literal and its caller. A method expression kept in a variable, also one of an interface, and a func value taken from
     a slice or a map were cured on 2026-12-23 (COORD, coord/masked-shift-width): row RecoverThroughFuncValue. -->

## <a id="a-panic-raised-by-a-deferred-call-prints-a-short-stack-trace"></a>A panic raised by a deferred call prints a short stack trace {#a-panic-raised-by-a-deferred-call-prints-a-short-stack-trace}

**Symptom.** A panic that nothing recovers ends the program. Where a deferred call raised it, the stack trace lists the
functions of that call alone: the function that deferred it and its callers are missing. The same happens to a panic in
the body of a `for range` loop over a function, where the body has a `defer` statement of its own: the loop's functions
are missing.

```go
func low() { defer func() { panic("end") }() }
func mid() { low() } // Go: main.low.func1, main.low, main.mid, ...; converted: main.low.func1
```

The message and the exit code are Go's, and the lines that are there are Go's. A handler that recovers sees all the
functions, in `runtime.Callers` and in `debug.Stack`.

**Workaround.** Recover in `main` and print the stack there; do the same in a function that `go` starts:

```go
defer func() {
	if r := recover(); r != nil {
		fmt.Fprintln(os.Stderr, "panic:", r)
		debug.PrintStack()
		os.Exit(2)
	}
}()
```
<!-- 2026-12-27 (P4, issue 59). What is left after the cure for several deferring functions. Measured on linux/amd64 beside
     go1.26.12, with DOTNET_JITMinOpts=1 so that no frame is inlined: a deferred literal that panics, a deferred named call
     that defers and panics, and a range-over-func loop with a defer in its body. With the optimizing JIT, small functions
     such as sort.Slice or (*sync.Once).Do can also be absent, as under "A caller depth counted through inlined functions". -->

## <a id="on-windows-timeloadlocation-finds-no-time-zone-unless-the-program-brings-the-zone-data"></a>On Windows, `time.LoadLocation` finds no time zone unless the program brings the zone data {#on-windows-timeloadlocation-finds-no-time-zone-unless-the-program-brings-the-zone-data}

**Symptom.** On Windows, `time.LoadLocation("Europe/Berlin")` returns the error `unknown time zone Europe/Berlin`.

**Workaround.** Import `time/tzdata` (`import _ "time/tzdata"`), which embeds the zone data in the program. This is Go's
own answer for a machine without Go, and it works on every machine. Without a change to the code, set `ZONEINFO` to a
`zoneinfo.zip`, such as the one in `lib/time` of a Go installation, or set `GOROOT` to a Go installation.

**Cause.** Windows has no time-zone database of its own, so Go also looks in the Go installation that built the program.
`go build` records its place in the program; `go build -trimpath` doesn't, and that program fails the same way. go2cs
converts as `-trimpath` does unless told otherwise. From the release after go2cs 1.26.12.1, a program converted with
[`-trimpath=false`](CommandLine.md#option-trimpath) records it too, and finds the zone where that installation exists.

Linux and macOS have zone files of their own and are not affected.

Tracked in [#93](https://github.com/ritchiecarroll/go2cs/issues/93).

<!-- 2026-12-02 (R drafted, COORD measured; COORD 20261202T085930Z). MEASURED on windows/amd64 with go1.26.11, the
     program `l, err := time.LoadLocation("Europe/Berlin"); fmt.Println(l, err)` converted at master 815d07ca4a and
     built Release, GOROOT and ZONEINFO unset unless named:
     - converted, bare: `UTC unknown time zone Europe/Berlin`;
     - converted, ZONEINFO set to a Go installation's lib/time/zoneinfo.zip: `Europe/Berlin <nil>`;
     - converted, GOROOT set to a Go installation: `Europe/Berlin <nil>`;
     - converted, with `import _ "time/tzdata"`: `Europe/Berlin <nil>`.
     Go controls, same machine and environment: `go build` finds the zone (the linker records the build-time GOROOT,
     which runtime.GOROOT() falls back to); `go build -trimpath` records none and prints the converted program's
     error, `UTC unknown time zone Europe/Berlin`. That control is the cause: the fallback, not the zone lookup.
     2026-12-26 (H, claude/h-i50-default-goroot; COORD 20261226T195620Z, choice A): -trimpath=false records the GOROOT of
     the conversion (src/go2cs/defaultGorootStamp.go, golib's GoDefaultGorootAttribute, runtime's GoLinkTimeRoot); the
     default stays as go build -trimpath. The entry is shorter and leads with time/tzdata.
     Measured on windows/amd64 with go1.26.12, GOROOT and ZONEINFO unset: with -trimpath=false the program, and a child
     process of it, print the zone and the GOROOT that go build's print; by default both print what go build -trimpath's do. -->

## <a id="an-anonymous-struct-or-interface-over-a-type-parameter-is-refused"></a>An unnamed struct or interface over a type parameter is refused in a type assertion and beside one {#an-anonymous-struct-or-interface-over-a-type-parameter-is-refused}

**Symptom.** Converting a package with one of these shapes is refused by name (the converter reports that an unresolved
dynamic type was emitted as raw Go source, names the file and line, and stops before the build):

- a type assertion or a type-switch case whose type holds, inside a slice, map, pointer or another type, an
  unnamed struct or interface that names a type parameter: `v.([]struct{ V T })`;
- a generic declaration or a generic function that writes an unnamed struct or interface over a type parameter inside another
  type, `type G[T any] map[string]struct{ V T }` or `map[struct{ A T }]struct{ B T }{}`, in a package that also asserts a value
  to a type with an unnamed type of the same field or method names, `x.(map[string]struct{ V int })`. Without the assertion it
  converts and runs as in Go;
- a generic type declaration with a func type that writes an unnamed struct over the type parameter,
  `type G[T any] []func(struct{ V T }) T`. In a field, `type H[T any] struct{ f func(struct{ V T }) T }`, the conversion passes
  and the C# build stops with CS0246.

A call that passes a defined struct for a parameter written as such a struct, `show(p)` with `func show[T any](v struct{ x, y T })`
and `type pt struct{ x, y int }`, stops the C# build with CS1503; so does a result assigned to a `pt` (CS0029).

**Cause.** Go has one type for `struct{ V T }` at `T = int` and `struct{ V int }`. In the converted program they are two C#
types, so the assertion would answer false where Go answers true. The converter refuses the package rather than emit that.

**Workaround.** Declare the struct or interface at package level as a named generic type (`type entry[T any]
struct{ V T }`, `type getter[T any] interface{ Get() T }`) and use the name in every place, the assertion too:
`x.(map[string]entry[int])`. With `type pair[T any] struct{ x, y T }` the call is `show(pair[int](p))`.

Tracked in [#146](https://github.com/ritchiecarroll/go2cs/issues/146).
<!-- 2026-12-27 (C2, J451): the call with a defined struct, read with the published 1.26.12.1, linux/amd64; the workaround, for a call, a
     result and defer, equals Go. The pointer and slice forms of such a parameter do not build with an unnamed struct either. -->

<!-- 2026-12-16, P6 item D fold (P3 SEAT READ D 015045Z SHOULD-FIX 1 and 2; COORD 015456Z: keep the refusal for a
     literal that mentions a type parameter, pin both shapes, disclose the older equal-emission CS0246 sites, pin and
     disclose the func-typed component and the generic named map). Measured with the fold binary on linux: the four
     refused shapes read rc 1 with the gate naming `struct{Y int}`, `struct{V T}` (both map shapes) and
     `interface{Get() T}`; at the D tip 087662ad9f the function-local map and the conversion read rc 0 and failed the
     C# build (CS0246 'T'), and at 6d105ec583 they were refused as now. The two older sites emit `gen_Lᴛ1
     /*[2]gen_L<T>*/` and `gv_d<T> d = b;` at both refs. Pinned by TestKnownIssueDefinedComponentLiftRefusalsPinned and
     TestKnownIssueGenericLocalComponentEmissionPinned (src/go2cs/definedComponentLiftPins_test.go); a cure turns its
     shape red and retires the line here.
     2026-12-26 (G, 20261226T195738Z; beside go run at the converter of a6dc9887b8, windows/amd64, go1.26.12): the last
     shape of the list, a local `var d interface{ Get() T } = b`, builds and runs as in Go, from a generic struct by value and
     by pointer, assigned later, in a method of a generic type and from a parameter of the same interface; it is out. The
     emission `gv_d<T> d = b;` did not move, so the second test stays green.
     2026-12-27 (P2, claude/p2-j395-unnamed-struct-keys): cured and out of the list: the defined map, slice, array and channel,
     at package level and in a generic function, the interface as a conversion's target, and the func type in a defined map.
     The conversion of 1.26.12.2 and earlier refuses them. Row UnnamedTypesInTypes, generic_containers.go and aliases.go. What
     is left is pinned by TestKnownIssueAssertedUnnamedTypesAreRefusedPinned (src/go2cs/assertedUnnamedPins_test.go), which
     replaces the two tests above. -->

## <a id="a-struct-conversion-to-or-from-an-unnamed-struct-inside-a-generic-function-does-not-build"></a>A struct conversion to or from an unnamed struct inside a generic function does not build {#a-struct-conversion-to-or-from-an-unnamed-struct-inside-a-generic-function-does-not-build}

**Symptom.** Three shapes of a struct conversion fail to build:

- inside a generic function, a value of an unnamed struct converted or assigned to a generic struct, or the reverse,
  when the unnamed struct names the function's type parameter (CS0030, CS0029):
  `func back[T any](v T) A[T] { return A[T](struct{ V T }{v}) }` with `type A[T any] struct{ V T }`;
- a conversion between two struct types, at least one generic, that have a field of an unnamed struct type (CS0030),
  where that unnamed struct names the type parameter, `U2[int](u)` with `type U1[T any] struct{ F struct{ X T } }` and
  `U2` the same, or where the conversion is to the function's own type parameter, `W2[T](w)` in a generic function.
  `W2[int](w)`, with `struct{ X int }` as the field, builds;
- in any function, a value of an unnamed struct converted to a type you define over another package's struct (CS0030):
  `own(v)` with `type own dom.PostUser`. Convert through the package's type: `own(dom.PostUser(v))`.

**Cause.** go2cs gives an unnamed struct a C# name of its own. A C# conversion operator is declared by one of its two
operand types, and no record can declare one at a function's type parameter. A conversion between named types needs
none, but the call that replaces it is not used for an unnamed struct, because each declaration can give one a C# type
of its own.

**Workaround.** Name the struct (`type pair[T any] struct{ V T }`), or convert field by field: `A[T]{V: v}`. Between two
generic types, name the field's struct: `type in[T any] struct{ X T }`.

Tracked in [#146](https://github.com/ritchiecarroll/go2cs/issues/146).
<!-- 2026-12-22, P5 (claude/p5-generic-struct-conv, the seat that made the named pairs build; COORD 000717Z). Measured on
     linux at the seat's converter: `struct{ V T }(a).V` CS0030, `A[T](struct{ V T }{v})` CS0030, `var a A[T] = x` CS0029;
     W2[int](W1{}) CS0246 'nint_S', from the record written for the field's pair. The second shape's cast is pinned by
     TestGenericStructConversionTakesNoOperator (src/go2cs/genericStructConversion_test.go), the U2 line; a cure turns
     it red and retires that line here.
     2026-12-26 (G, 20261226T195738Z; beside go run at the converter of a6dc9887b8, windows/amd64, go1.26.12): `W2[int](w1)`,
     `W1(w2)` and their %T are as in Go now; `U2[int](u)` and `W2[T](w)`: CS0030; the workaround for the two: as in Go. -->

## <a id="an-assertion-to-a-slice-or-map-of-an-anonymous-type-is-false-for-another-packages-value"></a>An assertion to a slice or map of an anonymous type is false for another package's value {#an-assertion-to-a-slice-or-map-of-an-anonymous-type-is-false-for-another-packages-value}

**Symptom.** One package returns a `[]struct{ N int }` in an `any`, and another asserts it: `lib.Load().([]struct{ N int
})` answers false, or panics in the one-value form, where Go answers true. A type-switch case does the same. So does
any type that holds an anonymous struct or an anonymous interface with methods, such as `map[string]struct{ N int }` or
`[]interface{ Name() string }`. Inside one package the assertion is right.

**Cause.** go2cs gives an anonymous type a C# name in each package that writes it, and a C# `slice<A>` is not a
`slice<B>`. A package takes over the name another one published only where that name is public, as when an exported
function's result type spells the struct (`func Rows() []struct{ N int }`).

**Workaround.** Name the type in the package that makes the value and use that name in both. An alias is enough:
`type Row = struct{ N int }`, then `lib.Load().([]lib.Row)`.

Tracked in [#79](https://github.com/ritchiecarroll/go2cs/issues/79).
<!-- 2026-12-22 (C4 finding 1, seat claude/c4-anon-slice-assert): measured on linux/amd64 with a two-package module, the
     slice of a struct, the slice of an interface, the exported result type, the alias and a defined type. Before the
     seat the converter refused every such assertion by name. -->

## <a id="a-defined-containers-inner-array-reports-length-0-through-reflect-when-a-type-parameter-a-func-or-another-map-holds-it"></a>A defined container's inner array has no length through `reflect` when a type parameter, a func or another map holds it {#a-defined-containers-inner-array-reports-length-0-through-reflect-when-a-type-parameter-a-func-or-another-map-holds-it}

**Symptom.** Through `reflect`, a defined slice, map or channel type does not know the length of an array inside it in
three shapes. `Len()` panics with `the length of [?]int is not known`, and the type's name prints `[?]int`:

- the array's element is a type parameter: `reflect.TypeFor[GS[int]]().Elem().Len()` with `type GS[T any] [][3]T`, 3 in Go;
- the array is a func parameter inside the element: `reflect.TypeFor[SF]().Elem().In(0).Len()` with
  `type SF []func([2]int)`, 2 in Go;
- the array is the key of a map reached through another map's value: `reflect.TypeFor[MV]().Elem().Key().Len()` with
  `type MV map[string]map[[2]int]bool`, 2 in Go.

**Cause.** C# spells every Go `[N]T` as one `array<T>`, so the length travels beside the type. A defined container
carries the lengths of its element chain, and the key lengths of the first map that chain reaches, on its own
declaration. That record cannot spell a length that depends on the type argument, has no place for a func
parameter's lengths, and a map's key slot holds its own key's lengths, not those of a map in its value.

**Workaround.** Read the type from a value (`reflect.TypeOf(GS[int]{})` answers `3`), or name the inner type
(`type Pair [2]int`), whose length its own declaration carries.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-08, P1 (R-NADIM-ELEM seat). P3's review of 9d911bb779: finding 2 (no entry for the type-parameter
     shape) and finding 3 (a map key or a func inside the element chain). COORD 175851Z ruled finding 3 in-seat:
     the map-key shape is fixed (a defined slice, array or channel carries the key dims of the first map its chain
     reaches, and golib hands them down, abi.Elem and reflect's Elem; row ReflectDefinedContainerDims, SM lines).
     The func shape needs a type-level slot for a nested func's parameter lengths, which the walk alone cannot
     give, so it is pinned here as COORD allowed. Measured at 9d911bb779: GS TypeFor 0 (Go 3), GS TypeOf 3, SF In(0)
     0 (Go 2). Pinned by TestDefinedContainersCarryTheirOwnArrayDims (src/go2cs/definedContainerDims_test.go), which
     asserts the GS, SF and MV emissions with no dims comment (made red once by expecting a stamp on SF, and on MV);
     a cure turns the matching line red and retires this entry. -->

## <a id="a-nil-slice-of-maps-or-an-array-of-nil-maps-names-a-different-type-through-reflect-than-its-struct-field"></a>A nil slice of maps, or an array of nil maps, names a different type through `reflect` than its struct field {#a-nil-slice-of-maps-or-an-array-of-nil-maps-names-a-different-type-through-reflect-than-its-struct-field}

**Symptom.** For a slice or array whose element, at any depth, is a map with an array key, the type `reflect` takes
from a nil slice (`var s []map[[2]int]bool`), from a pointer to one (`reflect.New(t).Interface()`), from an
array whose maps are all nil (`[2]map[[4]int]bool{}`), or from a slice whose maps are all nil and whose storage the
slice's own creation did not make (grown by `append`, as in `s = append(s, nil)` on an empty slice, or sliced from
an array) is not the type a struct field of the same Go type has.
With `type PF struct { F []map[[2]int]bool }`, `reflect.TypeOf(s) == reflect.TypeOf(PF{}).Field(0).Type` is
false where Go reports true, `reflect.TypeOf(s).String()` reads `[]map[[?]int]bool` where Go reads
`[]map[[2]int]bool`, and `reflect.TypeOf(s).Elem().Key().Len()` panics where Go prints `2`. Assigning the value
to the field through `reflect` still works.

**Cause.** C# spells every Go `[N]T` as one `array<T>`, so an array's length travels with a value or with what
the conversion records beside it, never with the C# type. A slice records its map's key lengths where it is
created, an array or slice reads them from its first non-nil map, and a channel carries them, but a nil slice has
no storage to record on, storage `append` or slicing made carries no record, and a nil map has nothing to read. Carrying the length in the C# type itself (`array<T, N>`) is planned
work, not part of this release.

**Workaround.** Take the type from the struct field (`reflect.TypeOf(PF{}).Field(0).Type`) or from an empty
slice (`[]map[[2]int]bool{}`), which carry the lengths, or name the type (`type FM []map[[2]int]bool`).

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-09, P1 (P1-FIELD-ELEM-MAPKEY-DIMS), P3's CHANGES on d722efebc1 item 1 and COORD's ruling of 08:46Z:
     the cure gives a slice, array or channel FIELD the key dims of the map its element chain reaches, and the value
     route reads them back (a slice's creation record, a channel's cargo, the first element of an array or slice
     that answers, a pointer's pointee). Measured at the tip by the ReflectFieldElemMapKeyDims row: the empty, made and literal slices, the
     literal array, the nested slice, the pointers, the made channel and reflect's Zero, New, MakeSlice, MakeMap and
     MakeChan all name the field's type, as Go does; the nil slice, the array of nil maps, the [][2][3] nil slice and
     reflect.New(t).Interface() of a slice type read false (the four lines kept out of the row). Pinned by
     ANilSliceAndAnArrayOfNilMapsCarryNoKeyDims (src/tests/GolibTests/FieldElemMapKeyDimsTests.cs), made red once by
     answering key dims for a nil slice; a cure turns it red and retires this entry. The named-type workaround is
     the R-NADIM-ELEM row's PFM.F line.
     P3's re-review of 59736aa59c (14:37Z) found two near-misses: an array whose FIRST map is nil (cured, the walk
     takes the first element that answers; row line "A second", Go-equal) and a slice append grew past capacity
     whose maps are nil (append's new storage carries no creation record; added to this entry and to the pin). The
     pin also holds a slice of an array of nil maps (a[:]). Cost: for a sequence with no record the walk reads
     elements until one answers, so an all-nil one is read to its end (nested ones multiply) on every TypeOf, where
     Go's TypeOf is constant-time; only types ElemChainReachesArrayKeyedMap admits walk (std and atlas census: 0
     creation sites). -->

## <a id="reflect-pointerto-of-a-type-that-holds-a-map-with-an-array-key-is-not-the-type-of-its-pointer"></a>`reflect.PointerTo` of a type that holds a map with an array key is not the type of its pointer {#reflect-pointerto-of-a-type-that-holds-a-map-with-an-array-key-is-not-the-type-of-its-pointer}

**Symptom.** For an unnamed map type with an array key, a slice of one, or a generic defined type that gets its array from a type
argument (`type Table[K comparable] map[K]string` as `Table[[2]int]`), a pointer, slice or channel type that `reflect` builds is
often not equal to the same type taken from a value, with no error:

```go
t := reflect.TypeOf([]map[[2]int]string{})
reflect.PointerTo(t) == reflect.TypeOf((*[]map[[2]int]string)(nil))  // false, true in Go
```

So a `map[reflect.Type]` registry filled with the type of a typed nil pointer can find nothing when it is asked for
`reflect.PointerTo(t)` or `reflect.New(t).Type()`, most often when the value reached `reflect` through a type parameter. The values
are right: assigning them and `encoding/gob`'s own registry work as in Go. A struct with such a field is not concerned, and neither
is a map whose key is a named array.

A defined type that is not generic answers as in Go (`type Sum map[[2]int]string`, `type Sums []map[[2]int]string`), and so does a
defined channel type with a direction (`type Done <-chan struct{}`). go2cs 1.26.11.1 missed these comparisons for `Done`, and most of
them for a `Sum` with an entry.

**Cause.** C# spells every Go `[N]T` as one `array<T>`, so the key's length travels beside the type. The types `reflect` builds
bring it along, a typed nil or an address does not, and `reflect` takes the two for different types. A defined type that is not
generic states the length itself, and `reflect` uses that one.

**Workaround.** Name the key type: with `type Pair [2]int`, `map[Pair]string` answers as in Go everywhere. Or compare and
register the element types: `reflect.New(t).Type().Elem() == reflect.TypeOf(&v).Elem()` is right for a defined type that is not generic.

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-25 (P5), COORD 20261225T040925Z: page now, cure in January (J275, branch claude/p5-key-lengths-past-name: synthType
     cuts key lengths past a named element that states them, as GoReflect.OwnArrayDims cuts array lengths). Measured on
     linux/amd64 beside go run at 1.26.12, Release, with the packages of release-smoke run 51687992725 (1e78772c53) and with
     1.26.11.1: Sum, Sums and a defined channel miss PointerTo, New, SliceOf and ChanOf now; ArrayOf, MapOf, the struct, the named key,
     gob and the element comparison are right. COORD's program of 135 lines: 23 went from right to wrong, 16 from wrong to right.
     2026-12-25 (P5, J275): narrowed with the cure, GoReflect.OwnKeyDims in abi.synthType, row ReflectPointerToKeyedMap.
     Measured at the cure beside go run at 1.26.12, linux/amd64, Release: Sum, Sums, a defined channel of one right in all
     comparisons; Gen[T], Table[K] and the unnamed map and slice still miss them. The channel types: GoReflect.OwnChanDirs, row
     ReflectPointerToKeyedMap (channels.go); a program of 24 types missed 18 of them with the packages of 1.26.12.1, none at the cure. -->

## <a id="reflection-refuses-the-length-of-a-func-types-array-result-without-a-func-value"></a>Reflection refuses the length of a func type's array result without a func value {#reflection-refuses-the-length-of-a-func-types-array-result-without-a-func-value}

**Symptom.** For an unnamed func type whose result is an array, `reflect` reads the result's length only from a func value.
Reached any other way, the length panics with a runtime error such as

```
runtime error: the length of [?]int is not known (the length of [?]int is not carried for an unnamed array type argument)
```

where Go answers. `reflect.TypeOf(f).Out(0).Len()` gives `3` for `f := func() [3]int { … }`, as Go does, and every
route to a defined type, `type FR func() [3]int`, gives `3` too. These panic:

- `reflect.TypeFor[func() [3]int]().Out(0).Len()`, and any other unnamed func type named only as a type argument;
- the type of a nil func value, `reflect.TypeOf(g).Out(0)` for `var g func() [3]int`;
- a func-typed struct field, `reflect.TypeOf(S{}).Field(0).Type.Out(0)` for a field `F func() [4]int16`;
- the element of a slice, map or pointer of funcs, `reflect.TypeOf(s).Elem().Out(0)` for `s []func() [2]int`;
- a func result that is itself a func, `reflect.TypeFor[func() func() [2]int]().Out(0).Out(0)`;
- the result a `reflect.MakeFunc` function builds from such a type with `reflect.Zero(t.Out(0))`.

The two types are also not equal, with no panic. For a field `F func() [4]int16`,
`reflect.TypeOf(s).Field(0).Type == reflect.TypeOf(s.F)` is false where Go says true, and a map keyed by `reflect.Type`
that has the one does not find the other. `AssignableTo` between the two is true, as in Go. 1.26.11.1 said the two are
equal.

A generic defined type over an array has the same fault. For `type K[T any] func(T) T`, only a func value knows the 3 of
`K[[3]int]`. A struct field of that type is not equal to the type of its own value, where Go says they are equal, and
two fields of types `K[[3]int]` and `K[[4]int]` have equal types, where Go says they differ.

The parameter side has the same cause: `reflect.TypeFor[func([3]int)]().In(0).Len()` panics the same way, for an
unnamed func type named only as a type argument.

The type's name also drops the length, with no panic, where the type is reached without a func value:
`reflect.TypeFor[func() [3]int]().String()` and a func-typed struct field's `Type.String()` print `func() [?]int`
where Go prints `func() [3]int`. Through a func value, `fmt.Sprintf("%T", f)` and `reflect.TypeOf(f).String()` print
Go's `func() [3]int`.

**Cause.** C# spells every Go `[N]T` as one `array<T>`, so an array's length has to travel beside the type. A func
value carries its result lengths in what the conversion records on the func itself; a func type named only as a
type has nowhere to carry them, so `reflect` refuses the length rather than answer 0, and the type's name is spelled
from the C# type. A defined func type has them on its declaration.

**Workaround.** Define the func type (`type FR func() [3]int`, not generic) and use that name, take the type from a func value
(`reflect.TypeOf(f)`), or read the length from a value the func returns (`len(f())`).

Tracked in [#104](https://github.com/ritchiecarroll/go2cs/issues/104).
<!-- 2026-12-08, P1 (R-NADIM-ELEM seat; COORD 20261208T071944Z files it as R-FUNCRESULT-DIMS). Measured in the seat's
     probe at the G1 tip c6a8f377c5: `type FR func() [3]int`, TypeOf(FR(f)).Out(0).Len() and TypeFor[FR]().Out(0).Len()
     both 0 (Go 3). The converter emits `public delegate array<nint> FR();` with no result dims, and golib's
     FuncParamDims / DelegateTypeParamDims read parameters only. Pinned by TestDefinedContainersCarryTheirOwnArrayDims
     (src/go2cs/definedContainerDims_test.go), which asserts that emission; a cure turns it red and retires this
     entry. -->
<!-- 2026-12-09, P6 (R-FUNCRESULT-DIMS, COORD 20261209T084617Z: no cut before .5, every disclosed shape pinned; this
     amends P1's entry above). Re-measured with probe row ReflectFuncResultTypeDims (21 shapes) at master 1053fcf9ce
     and at P1's tip d722efebc1, byte-identical output: no shape prints 0. TypeOf(FR(f)) and every func-value route read
     Go's length (the value carries [return: GoSigDims]); every route with no value panics by name, the refusal of
     the unknown-length entry above; %T and String print func() []int. At P2's 3b tip 20d027bbff, TypeNaming's array
     arm spells an unknown length "[?]", so the name there reads func() [?]int; whichever lands second updates the
     spelling pin. Census of reachers: std production 0 sites on five targets; std tests on linux/amd64 12 result
     sites, all value-stamped; module atlas 1-25 0 sites. Pinned by GolibTests FuncResultDimsPinTests (result and
     parameter refusals by name, the value route's length, and the spelling) beside the converter pin above. The cure
     ([return: GoSigDims] read through the delegate's Invoke.ReturnParameter for a defined type) is post-.5 work with
     array<T, N>. 2026-12-11, P2 (E2 restack onto T33): 3b lands second, so the type-argument and struct-field arms
     and the sentence above read func() [?]int; Go's func() [3]int there waits for the same cure.
     2026-12-23, C1 (claude/c1-defined-func-result-dims): the defined half is cured, [return: GoSigDims] on the
     delegate, read by GoReflect.DelegateTypeDims; the entry keeps the unnamed half. Found as a silent difference: a
     struct field of `type HashFunc func([]byte) [32]byte` was not the type of its value (true in 1.26.11.1), since a
     value's descriptor had the length and the field's had none. The unnamed half has the same difference. -->

## <a id="under-native-aot-reflect-new-makechan-and-makemap-can-exit-for-a-type-built-at-run-time"></a>Under Native AOT, `reflect.New`, `MakeSlice`, `MakeChan` and `MakeMap` can panic for a type built at run time {#under-native-aot-reflect-new-makechan-and-makemap-can-exit-for-a-type-built-at-run-time}

**Symptom.** In a Native AOT executable (`PublishAot`), these calls can panic with "go2cs: this Native AOT program holds
no compiled code for the types this operation needs: ...", where Go and the JIT run them. `recover` can catch it. With
the go.* 1.26.11.1 packages or earlier, `recover` cannot, and the program ends with exit status 2 and a
`System.NotSupportedException` ("... is missing native code or metadata"). A "defined type" below is one declared over a
number, string, pointer, slice, map or channel, such as `type Celsius int` or `type P *T`; a defined func type is not
affected:

- `reflect.New` of an array type made with `reflect.ArrayOf`, for a struct or defined element type;
- `reflect.MakeSlice(reflect.SliceOf(t), n, n)`, for a defined element type;
- `reflect.MakeChan(reflect.ChanOf(dir, t), n)`, for a struct, string or defined element type;
- `reflect.MakeMap(reflect.MapOf(k, v))`, for a struct or defined key or value type, or a pointer key.

It happens when no compiled code in the program uses that pointer, array, slice, channel or map type itself. Building
the type alone works: `reflect.PointerTo`, `ArrayOf`, `SliceOf`, `ChanOf` and `MapOf` return Go's answer, and
`reflect.New(t)` of a struct type `t`, `reflect.NewAt`, `MakeSlice` of a struct element, `Append`, `Value.Slice` and
`Value.Slice3` run. The same calls over an unnamed pointer type (`reflect.New` of a `*T`, an array or channel of
`*T`, a map from string to `*T`) run.

**Cause.** Each of these calls makes a .NET generic type at run time: golib's `array<T>` for the array, or
`slice<T>`, `channel<T>` or `map<K, V>`. The JIT compiles such a type when it is first used. A Native AOT image has
only the code compiled into it, and when one of the type arguments is a .NET value type and nothing in the program
used that exact type, there is none. A Go struct is a .NET value type, and so are a Go string, which golib
represents as a struct, and a defined type, which go2cs makes a struct over the value it holds.

**Workaround.** Publish without Native AOT: the converted project's default `dotnet publish` (ReadyToRun) and a
framework-dependent build run the same code under the JIT. Where Native AOT is required, use the type the call makes
somewhere in the program (`make(chan T)`, `map[K]V{}`), so the compiler has the code. That does not reach
`reflect.New` of an `ArrayOf` type: using `[N]T` in the program compiles the array but not the type operations
`reflect.New` asks for, and the call still fails (measured for a defined-pointer element).

Tracked in [#163](https://github.com/ritchiecarroll/go2cs/issues/163).
<!-- 2026-12-22, C1 (claude/c1-recoverable-refusals): a probe published Native AOT linux-x64 calls reflect.New of an
     ArrayOf struct, MakeChan of a struct and of a string, and MakeMap of struct to struct, each under a deferred recover:
     all four recover a Go string with the text above, and the program goes on. RuntimeErrorPanic.TryAsPanic. -->
<!-- 2026-12-09, P5 (seat P5-AOT-DEEPEQUAL, COORD rulings 20261209T121551Z (b): a limitation line in this seat, pinned by
     the probe cases, Native AOT only). Measured at master 1053fcf9ce with a 21-case probe published Native AOT linux-x64
     (ILC from the .NET 10.0.400 SDK, partial trim), one case per process, every case equal to go run on the JIT. With
     `type qt struct { X float32; Y int8 }` and `type pt struct { A int32; B int16 }`, four cases exited 2: New(TypeOf(qt{}))
     on GoTypeOps`1[qt], New(ArrayOf(3, qt)) on GoTypeOps`1[array`1[qt]], MakeChan(ChanOf(BothDir, qt), 1) on channel`1[qt],
     MakeMap(MapOf(qt, pt)) on map`2[qt, pt]. Passed: PointerTo, ArrayOf, SliceOf+MakeSlice, ChanOf and MapOf as types,
     NewAt, Value.Slice/Slice3 over [4]pt, Append over []pt, TypeOf([3]pt). The workaround's "create one value" is the
     mechanism the cause names (the instantiation exists once compiled code makes it), NOT measured row by row. The reach
     into encoding/json, gob, xml and text/template decoding is being measured by i9 (COORD routes the result); if a
     realistic consumer reaches this, COORD rules it a defect, and this entry becomes a fix. SliceAt over such a type
     also exits 2 at that master (case 15, sliceAtOverPointerT via MakeGenericMethod) and is a separate seat
     (P5-AOT-SLICEAT), so it is not listed here. Not pinned in GolibTests: the JIT always has the code, so the defect is
     visible only in a Native AOT image.
     i9's reach table (win-x64 at 1053fcf9ce, COORD 20261209T124149Z) widened the list: exit 2 on MakeChan of a string
     element (channel<@string> is a value-type instantiation) and on MakeMap with a pointer key and string value (map<ж<T>,
     @string>); passes on New and ArrayOf of a pointer type, MakeChan of a pointer element, and MakeMap from string to
     pointer. Its decoder rows: encoding/json into a struct and gob round trip exit 2 through reflect.New over a DECLARED
     struct (P6's seat cuts that route); xml and text/template pass. COORD's reading, an inference not measured: a run-time
     map or channel type passes only when its canonical form was compiled somewhere.
     2026-12-10, P5 (P3's SHOULD-FIX 1 and 2 on 8f0dabab0ef, COORD 20261210T010026Z and 014638Z): re-measured at the
     union of this seat (5a1d6bc185) with P6's typeops seat (a56d28e48e), which the release carries, with the probe now
     in the tree at src/tests/GolibTests/testdata/aotprobe-reflect (nine cases, one per process; its expected.txt holds
     go's line and the Native AOT result for each, and its main.go header gives the steps to run it by hand). linux-x64,
     ILC from the .NET 10.0.400 SDK, partial trim: cases 2 to 6 exit 2, on array`1[qt], channel`1[qt],
     channel`1[string], map`2[qt,pt] and map`2[ж`1[qt],string]; cases 1, 7, 8 and 9 print go's line, and under the JIT
     all nine do. Case 1, New(TypeOf(qt{})), passes there because P6's seat gives every converted struct the face
     reflect.New reads; it exits 2 on GoTypeOps`1[qt] without that seat, as at master 1053fcf9ce above. So bullet 1 no
     longer lists New of a struct, and the cause no longer names the heap box's operations: New of an ArrayOf type fails
     in GoReflect.MakeSizedArray, whose Activator.CreateInstance needs array<qt>'s constructor. Nothing runs the probe
     automatically: wiring it into a gate is P5-AOTPROBE-WIRE, filed post-.5. The probe sits under GolibTests/testdata,
     where no gate transpiles it (under src/tests/Behavioral every .go is); GolibTests.csproj compiles none of its
     files.
     2026-12-16, R (option A, the defined-pointer storage reinterpret, COORD 234513Z; P3's hole 6, AOT smoke over the
     reflect constructors; ruled (a) here by COORD 132608Z): option A makes a defined pointer type a struct over its
     box, so its array, slice, channel and map are value-type instantiations. The defined-pointer element, the
     MakeSlice line and the workaround's ArrayOf limit are new. Measured win-x64 with the probe
     src/tests/GolibTests/testdata/aotprobe-definedptr (twelve cases, one per process; JIT == go run in all of them),
     first as a scratch copy at the cut 84c17acabd and then as committed at 0b8b1f2541, with the same result. Exit 2
     for PT (type PT *int) on array`1[PT], slice`1[PT], map`2[PT,System.IntPtr], map`2[string,PT] and
     channel`1[PT], and for PB (type PB *pair) on array`1[PB]. Passed: the *int controls (array New, map key, chan).
     With [2]PW, chan PW and map[PW]int used in compiled code, map and chan passed, while New of ArrayOf(2, PW) still
     exited 2 on GoTypeOps`1[array`1[PW]]. The struct element's [N]T workaround stays unmeasured, as above. The
     probe's expected.txt is that program's own measurement.
     BASE ARM MEASURED, A REGRESSION: the same probe, converter and core at the cut's base 918ef457b3, where a defined
     pointer type was a class, one ILC publish: all twelve cases print go's line. So option A moves seven cases (1-6
     and 12) from running to exit 2: a reference-type argument took the shared canonical code, a struct argument
     needs its own instantiation.
     The per-type AOT roots that would cure one level are a separate seat (COORD 132608Z (b)).
     2026-12-22 (i9): "defined pointer" widened to "defined type", and the line about recover added. Measured win-x64 at
     fba4b3c04f with a scratch program, one case per process, its main holding a deferred recover; the JIT == go run in
     every case. Exit 2 for a map value, channel, slice and array element of type chan int, map[string]int, []int, int and
     string, each defined (20 of 20), and for a map key of the defined chan and string. A defined func type passed all
     four. The workaround, with map[int]T{} and make(chan T, 1) in compiled code: the map value and the channel passed for
     the defined chan, map and slice, and so did map[T]int{} for a defined chan key; not measured for a slice type. A
     defined bool, float or array type is by the cause, not measured. The row InterfaceWordNumbers reaches the entry at
     MakeMap(MapOf(int, namedChan)); a copy of it with the two map types in compiled code prints Go's 109 lines.
     recover missed it at that commit because RuntimeErrorPanic.TryAsPanic did not know NotSupportedException; since
     claude/c1-recoverable-refusals it does (the C1 note above). -->

## <a id="under-native-aot-a-generic-function-of-another-package-can-panic-for-a-slice-of-your-own-type"></a>Under Native AOT, a generic function of another package can panic for a slice of your own type {#under-native-aot-a-generic-function-of-another-package-can-panic-for-a-slice-of-your-own-type}

**Symptom.** In a Native AOT executable (`PublishAot`), this program panics where Go and the JIT run it:

```go
package lib

func DecodeGroups[T any](s string) (map[string][]T, error) {
	var v map[string][]T
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}
```

```go
package main

type item struct{ N int }

groups, err := lib.DecodeGroups[item](`{"a":[{"N":1}]}`)
```

```
go2cs: this Native AOT program holds no compiled code for the types this operation needs: 'go.GoTypeOps`1[go.slice`1[go.main_package+item]]' ...
```

`recover` can catch it. It needs three things together: the generic function is in another package than the call, it
writes a slice, map or array type over its type parameter itself (`[]T` here), and reflection makes a new value of that
type: `encoding/json` for a map whose values are slices, or `reflect.New`. These run: `json.Unmarshal` in `Decode[T]` of
another package, called as `lib.Decode[map[string][]item](s)`; a `map[string]T` there; and all of it in a generic
function of your own package.

**Cause.** Making the value needs compiled code for the type's operations. A Native AOT image has it only for the types that
a source generator found on their way into an interface when each package was built. The other package is built without
knowing `item`, and in your package only the type arguments of the call are written, not `[]item`. The JIT compiles the
code when it is needed.

**Workaround.** Turn the type that your type makes of it into an interface once, in the package that defines your type. A
declaration is enough:

```go
var _ any = []item(nil)
```

Publishing without Native AOT also avoids it: the converted project's default `dotnet publish` (ReadyToRun) runs the same
code under the JIT.

Tracked in [#162](https://github.com/ritchiecarroll/go2cs/issues/162). The other forms of that issue are
[fixed after 1.26.12.1](#under-native-aot-a-generic-decode-reflectnew-and-json-iterator-can-panic-for-a-slice-of-your-own-type).
<!-- 2026-12-24, P6 (claude/p6-escape-registry on 2f38cb506a), one Native AOT program, linux-x64, go1.26.12, SDK 10.0.404,
     26 cases, each with element types of its own; every line that did not panic equals go run. Panic, four, each a generic
     function of another package that writes a slice over T: json into map[string][]T, the map returned or kept inside; json
     into a struct{ map[string][]T; *[]T }; reflect.New of []T. Equal: that package's json into T with T = map[string][]X,
     into map[string]T with T = X and with T = []X; the 16 cases of decode[T] in the program's own package (json, gob, xml),
     nine of which panicked before; reflect.New of a slice and a map from a literal's any field and of a slice from a pointer
     method's argument. The entry that listed those is under Issues in older versions
     since 2026-12-26 (H, claude/h-i119-escape-registry). The workaround was measured for the own-package form
     (2026-12-23, `var _ any = T23{}`); for this one it is by the cause: it registers the one type the panic names. The limit
     is in the remarks of go2cs-gen's EscapeRegistryGenerator. -->

## <a id="under-native-aot-reflect-cannot-read-the-methods-of-a-generic-type-defined-over-a-function"></a>Under Native AOT, `reflect` cannot read the methods of a generic type defined over a function {#under-native-aot-reflect-cannot-read-the-methods-of-a-generic-type-defined-over-a-function}

**Symptom.** With `type Fn[V any] func(V)` that has a method `Fun`, `reflect.TypeOf(new(Fn[int])).Method(0)` panics in a Native AOT
executable: `go2cs: cannot close method Fun of main.Fn[int] over its type arguments`. Go and the JIT run it. Generic types defined
over a struct, a number, a string, an array, a slice, a map or a channel have their methods there.

**Workaround.** Put the function into a struct, `type Fn[V any] struct{ f func(V) }`, or publish without Native AOT.

Tracked in [#196](https://github.com/ritchiecarroll/go2cs/issues/196).
<!-- 2026-12-27 (C5), linux-x64 with the published 1.26.12.1: a program with Fn and a Box over a struct, published with PublishAot: Box
     answers, Fn panics with this text; under the JIT both answer as go1.26.12. The other kinds are the issue's words. -->

## <a id="under-native-aot-reflectmakefunc-panics-for-a-func-type-that-only-reflectfuncof-built"></a>Under Native AOT, `reflect.MakeFunc` panics for a func type that only `reflect.FuncOf` built {#under-native-aot-reflectmakefunc-panics-for-a-func-type-that-only-reflectfuncof-built}

**Symptom.** In a Native AOT executable (`PublishAot`), `reflect.MakeFunc` panics when its type comes from
`reflect.FuncOf` and no code in the program declares that func type, if any parameter or result is a value type
(a number, a bool, an array, a struct, a string), variadic or not. The panic names the type, for example "go2cs:
reflect cannot make the func func(main.mfPair) (main.mfPair, uint8): no compiled code constructs this func type and
this runtime cannot create it", and `recover` can catch it. Without Native AOT every such func type works.

**Cause.** A Go func type is a .NET delegate type, a generic type over the parameter and result types.
`reflect.FuncOf` asks .NET for that generic type at run time. Native AOT compiles every type a program uses ahead of
time and cannot create a generic type over value types at run time, so the type `reflect.FuncOf` returns has no
code, and no function of that type can exist. With the go.* 1.26.11.1 packages the program instead exits with
status 2 and a `System.NotSupportedException` ("... is missing native code or metadata").

**Workaround.** Declare a variable of the func type in code the program runs, for example
`var f func(int8) (int16, bool, error)`. The program then carries the type's code, and `reflect.MakeFunc` over the
type `reflect.FuncOf` builds for that signature works under Native AOT.

Tracked in [#163](https://github.com/ritchiecarroll/go2cs/issues/163).
<!-- 2026-12-10, P5 (seat P5-AOT-FUNCOF-UNDECLARED, COORD 20261210T083516Z; i9's MAKEFUNC re-check probe, cases 6-9).
     Behavioral row ReflectFuncOfUndeclared: cases 6 func(float64) ([2]int, bool, error), 7 func(mfPair) (mfPair,
     uint8), 8 nine results, 9 func(string, ...int16) (int16, string) with no family registered, 0 the workaround
     func(int8) (int16, bool, error) with a declared variable. JIT (linux, Debug and Release): all match go run.
     Native AOT linux-x64 at the red row 3c8055d5183's library code (before case 0 was added): 6, 7 and 8 exit 2
     with System.NotSupportedException for Expression`1 over the func type; 9 exits 2 with golib's variadic family
     refusal. No cure: the runtime's own
     object-array delegate (System.Private.CoreLib DynamicDelegateAugments.CreateObjectArrayDelegate, what the
     expression interpreter uses) was tried and fails at RuntimeTypeInfo.get_TypeHandle for the same type, so no
     delegate of it can exist by any route. At the refusal: 6, 7, 8 and 9 exit 2 with the named Go panic above from
     reflect.MakeFunc (a recoverable panic); 0 prints go run's two lines, rc 0; executable 145,645,488 bytes
     (+16,496 against the red row's 145,628,992), IlcCompile 1,068 s, no IL3050 at makefunc_impl. GolibTests
     DelegateArityMintTests pins the golib refusal (a delegator whose TypeHandle throws as Native AOT's does) and the
     JIT shape. Range: reflect.MakeFunc reaches the same expression path at nuget-1.26.11.1, inferred from the code,
     not run on that release. -->

## <a id="go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal"></a>reflect2's `TypeByName` finds no type {#go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal}

**Symptom.** `github.com/modern-go/reflect2` v1.0.2 converts as published, and `github.com/json-iterator/go`, which uses
it for every type, gives Go's results wherever reflection knows
[the length of an unnamed array type](#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value). Two
of reflect2's functions do not: `TypeByName` and `TypeByPackageName` return nil for every name, including the types Go finds.

**Cause.** They read the table of a program's types that Go links into it, through `reflect.typelinks`. .NET has no such
table, so the call answers an empty one.

This stays as it is. A table made from what .NET knows of the program would also name types that Go's linker leaves out, those
the program never puts into an interface, so a name that Go does not find would be found. In a Native AOT build it would lack
the types that the trimmer has removed, so a name that Go finds would still be missing there.

**Workaround.** Take the type from a value, `reflect2.TypeOf(T{})`, and keep your own map where you need to find it by
name.

Tracked in [#81](https://github.com/ritchiecarroll/go2cs/issues/81).
<!-- 2026-12-22, P6 (claude/p6-reflect2-as-published; COORD 003318Z): the entry read "json-iterator needs go2cs's copy of
     reflect2 to decode into a slice", with a replace line for src/forks/github.com/modern-go/reflect2@v1.0.2 as the
     workaround. No release shipped that state. Measured converted -recurse, Release JIT, linux/amd64, against go run
     (go1.26.12), 119 programs over reflect2 v1.0.2 and json-iterator v1.1.12: 117 equal; TypeByName; and one on the array
     length, Unmarshal into a [][2]int that reaches it through a type parameter. -->
<!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy; COORD 203511Z and 211023Z): rewritten for 1.26.12.1 as it ships from
     the T39 union. The entry described 1.26.12.1 as it stood before trains 33 to 39 and carried a "Fixed on the master
     branch for the next release" paragraph; what 1.26.12.1 cures moved to Issues in older versions, below
     (with-go2cs-126111-or-earlier-go-toml-unmarshal-panics). Measured: json-iterator v1.1.12, reflect2 v1.0.2 and
     go-toml/v2 v2.2.4 in one module, 54 cases, one process per case, converted -recurse on linux/amd64, Release JIT,
     against go run (go1.26.12), on the T39 union with claude/p6-header-whole-store. With the original reflect2 47 of
     54 equal Go: into-slice cases (three) and MakeSlice end at the unsafe_NewArray stub, RawMessage's Marshal panics
     at the offset arithmetic, reflect2's New at the interface header's field store (InterfaceHeaderBox, limit L1), and
     TypeByName prints nil. With the repository's copy 53 of 54, TypeByName alone differing. Native AOT was not run. -->
<!-- 2026-12-18, i9 (claude/i9-typelinks-forward, the reflect2 (iii) seat; COORD 2026-12-18 ruling (A)). The
     typelinks sentence is new. Before the seat the pull was a throwing stub (go2cs-gen's typelinks2 stub file), so
     TypeByName ended the program with NotImplementedException, exit 2. The fork of reflect2 states the empty answer
     as its contract (src/forks/github.com/modern-go/reflect2@v1.0.2/FORK.md row 5, on claude/i9-reflect2-fork).
     Pinned by the fork's identity program, converted -recurse and run Release on windows/amd64: its TypeByName lines
     for main.outer, main.inner and reflect.Value read "not found" where go run prints the type; main.nosuch reads
     "not found" on both. Guarded by TestRecurseLinknameMapBridgeShapes (the forward) and
     TestLinknameForwardTargetsMatchGoSource (the bridge row). -->
<!-- 2026-12-14, P5 (claude/p5-field-word-view, json-iterator step 2; COORD 20261214T113219Z and 20261214T122302Z,
     T37). The pointer-and-map-field sentences replace "json-iterator also still stops by name on a pointer field,
     and on a map field of a struct, which its encoder reads as *unsafe.Pointer at the field's offset (unsafe pointer
     arithmetic on a managed pointer with no address)." Source: P5's json-iterator v1.1.12 + reflect2 v1.0.2
     -recurse probe, 21 cases, reconverted with this seat's converter (stacked on the T36 map forwards) and run on
     the JIT against go run: Marshal of {N int64; P *int64} prints {"N":1,"P":5}; Marshal of {N int64; Attrs
     map[string]string}, with the default config and with ConfigCompatibleWithStandardLibrary, prints
     {"N":1,"Attrs":{"k":"v"}}; Unmarshal into it prints {1 map[k:v]}; 18 of 21 cases print Go's value and the 3
     slice Unmarshal cases still end at unsafe_NewArray. A pointer field's Unmarshal was not run. On
     master alone (no T36 forwards) the pointer field already prints Go's value and the map field cases end at
     mapiterinit and makemap. Guarded by ReflectPointerWordView (fieldWords) and AtlasNamedRefusals. The Native AOT
     reading is owed, with T36's.
     Amended 2026-12-14 on P3's read of 117e55ae6c (SF1, NIT2; COORD 20261214T160438Z): the named map type and the
     measured/unmeasured wording. The same probe gained four cases over {N int64; Labels Labels} with type Labels
     map[string]string: Marshal with both configs, Unmarshal, and Unmarshal into a value whose map is already set
     print Go's value on the JIT at the seat tree; with IsPointerShapedVariable's Map/Chan kind test disabled all
     four end at the offset arithmetic, and the unnamed map field case still prints Go's value. Guarded by
     ReflectMapLinknamePull lines 11-13 (iterate, assign and make-and-store through a named map field's word). The
     two map-word stops are pinned in AtlasNamedRefusals for a map and a named map field alike. -->
<!-- 2026-12-14, P5 (claude/p5-map-forwards, the reflect2 map linkname forwards seat; COORD FLEET 20261213T160321Z,
     T36). The map sentence replaces "A map passed to Marshal or Unmarshal itself still ends the program through
     makemap and mapiterinit." Source: P5's json-iterator v1.1.12 + reflect2 v1.0.2 -recurse probe, 21 cases,
     reconverted with this seat's converter and run on the JIT against go run: Marshal of a top-level map[string]int
     with one and with two keys, and Unmarshal into a map[string]int, print Go's value; the other 18 cases read as
     before. Guarded by the ReflectMapLinknamePull behavioral row and GolibTests MapLinknameForwardTests. The map
     field of a struct still stops at the offset arithmetic before any map function is called (its word view is a
     later seat). The Native AOT reading is owed: i9's 20-case run at this seat's tip. Narrowed to map[string]int
     on P3's read of afbc821fe3 (NIT1/NIT2, 20261214T070439Z): no other key or value type was run. -->
<!-- 2026-12-13, P5 (claude/p5-slice-header-cure, the slice-header view seat; COORD 20261212T164831Z, T35). The
     slice sentence replaces "In the next release json-iterator still stops by name at any slice ... So a struct with
     an int field and a slice field still stops, at the slice." Source: P5's json-iterator v1.1.12 + reflect2 v1.0.2
     -recurse probe, reconverted with this seat's converter and run on the JIT against go run, 17 cases: Marshal of
     IntRef{ID int; Tags []string}, a slice field at offset 0 and at offset 8, and a top-level []int all print Go's
     JSON; Unmarshal of the three slice cases ends with unsafe_NewArray's NotImplementedException (exit 2), and
     IntRef's Unmarshal of a document with no Tags key prints Go's value. The pointer field and the map cases read
     as before. The view: golib's SliceHeaderBox, reached from unsafe.To's three entrances (SliceHeaderViews).
     The map sentence covers two shapes (COORD 20261213T091557Z, from i9's atlas 20-case run at 6ab7391d6f): P5's
     probe Marshals and Unmarshals a top-level map[string]int, which reaches makemap and mapiterinit; i9's struct
     case, a Tags []string field (now served) followed by an Attrs map[string]string field, panics recoverably in
     sortKeysMapEncoder.Encode (reflect_map.go:286, *(*unsafe.Pointer)(ptr) == nil) with unsafe.cs's FromNumber
     refusal, before any map function is called. -->
<!-- 2026-12-12, P5 (claude/p5-c45-interior-reach, the fold of its train-33 master merge; COORD 20261211T224629Z and
     20261212T110941Z). The fixed paragraph replaces "Cures ... are scheduled for the next train". Its sources: the
     AtlasNamedRefusals row at this branch's tip, run under C# with each refuse-or-equal line told apart (served or
     refused, Go serves all eight): go-toml's Stride, json-iterator's int field read through *int64 and its MyInt field
     read through *int64 are SERVED, so the row now pins those three as served lines; the pointer field through
     *unsafe.Pointer and the slice through sliceHeader still REFUSE by name. go-toml Unmarshal end to end: P5's
     -recurse probe (case t1) equal to go run on the JIT and under Native AOT at C45's tip b813d5731cc. json-iterator's
     int field (case j12) equal on the JIT; its Native AOT reading needed P6's AOT-TYPEOPS, which landed in train 33
     and has not been re-measured on the union. typedmemmove: the linkname forward (seat TYPEDMEMMOVE-FORWARD), whose
     golden the row now pins, guarded by the ReflectTypedmemmovePull row. The heading and Symptom still describe
     1.26.12.1; the cured parts move to Issues in older versions when the next release ships. -->
<!-- 2026-12-12, P5 (claude/p5-jsi-ki-docs, stacked on 05e6a9f6c4; COORD 20261212T164831Z rulings 1 and 3 on P5's
     inbox/COORD/20261212T163750Z-P5.md and its 164120Z addendum). Four edits, each from a measurement at 05e6a9f6c4:
     a json-iterator v1.1.12 + reflect2 v1.0.2 -recurse probe of 17 cases, Release JIT and Native AOT (linux-x64),
     read case by case and identical on both. (a) The int and defined-int fields are served under Native AOT too:
     this probe's AOT run and i9's atlas reduced-14 AOT reading (COORD 20261212T163156Z). (b) The slice stop is
     named as measured: reflect2's UnsafeIsNil (line 57 of the module's own unsafe_slice.go, (*sliceHeader)(ptr).Data == nil) through
     unsafe.To, at a slice field at offset 0 or 8 and on a top-level slice; IntRef{ID int; Tags []string} stops
     there in both directions while IntStr{ID int; S string} runs. (c) The slice Cause is corrected: golib serves a
     slice header over a slice for the direct cast (SliceHeaderBox, which accepts reflect2's header struct), and
     unsafe.To's three entrances (token arithmetic, the offset-0 order token, a carried source) never reach it;
     the cure is P5's header seat after T34. The nine further linkname pulls are read from the probe's generated
     stub files (go2cs-gen PartialStubGenerator, one per name), as ruling 3 asks; their forwards are a later seat.
     (d) is the matching DRAFT-news-next T34 line. The 1.26.12.1 pointer-field message is unchanged: unmeasured. -->
<!-- 2026-12-10, i9 (claude/i9-atlas-named-refusals-ki, COORD ruling ATLAS-NAMED-REFUSALS-KI). Measured in AOT reach
     batch 6 (a local consumer probe over the atlas top 25's TLS-free reflection cores, master 85f14bbaf4, go1.26.12,
     win-x64, 4 of 24 CPUs), each case identical on the JIT and under Native AOT: go-toml/v2 v2.2.4 stops at
     unstable/ast.go:98 (*Node).Child, via internal/tracker/seen.go:280 and unmarshaler.go:277; json-iterator v1.1.12
     at reflect_native.go:281 (*int64Codec).Encode, via reflect_struct_encoder.go:110 and config.go:299 Marshal, on a
     struct whose first field is an int; reflect2 v1.0.3-0.20250322232337-35a7c28c31ee at UnsafeStructField.Set,
     through its typedmemmove linkname (line 8 of the module's own unsafe_link.go). The stub's exception is not adopted as a Go panic by
     design (GoFrame's foreign-unwind rule), which is why recover does not see it.
     Pinned without the modules by the AtlasNamedRefusals behavioral row: go-toml's Stride over a []node, and
     json-iterator's read of an int field through a *int64 at a reflect offset from an interface's data word, each
     print "ok" when the value is Go's or the operation stops with its own refusal; a *int read of the same field
     and a *int64 read of an int64 field are kept as the served boundary; a silent wrong value prints WRONG (made
     red once by hand on two lines). The typedmemmove declaration is kept and its stub is pinned by the golden, but
     it is not called, since the throw would end the row.
     BurntSushi/toml v1.6.0, three cases (Decode into a struct, Decode into a map, Encode): convert 3/3 packages,
     JIT 3/3 equal to Go; Native AOT at 85f14 2 of 3 (the two struct cases miss GoTypeOps`1 for the program's
     struct, the class P6's a56d28e48e cures: at a56d28e48e all 3 pass under Native AOT). Whether the header-view
     train (C45 option A) can serve go-toml and json-iterator is a pricing question COORD holds.
     Folded 2026-12-10 on P3's read of 1bf9f56606 (inbox/COORD/20261210T180655Z-P3.md), with P5's pricing
     (inbox/COORD/20261210T162729Z-P5.md and its 163041Z addendum) as the source for json-iterator's walls: W1 int
     and defined-integer fields read through *int64, W2 pointer fields, W3 slices, W4 maps (makemap, mapiterinit),
     and P5's PASS list (a flat struct of int64, string and interface fields; go-toml Marshal). The row gained three
     refuse-or-equal lines, each measured here with go2cs at 1bf9f56606 against go run: a MyInt field read through
     *int64 (arm 2a), a pointer field read through *unsafe.Pointer (the unsafe.Pointer word refusal), and a slice
     element read through reflect2's sliceHeader view of an interface's data word (the not-Go-layout refusal). The
     makemap and mapiterinit linknames are declared beside typedmemmove and not called. The boundary lines now pin
     SERVED: their helper has no refusal arm, so only Go's value prints ok (a boundary changed by hand to the
     refused *int64 read printed its panic, and the Output phase went red). Library reach, read from the module
     cache: viper v1.21.0 (internal/encoding/toml) and gin v1.12.0 (binding/toml.go, render/toml.go) import go-toml
     unconditionally; gin imports json-iterator only under -tags=jsoniter; client-go v0.37.0 and apimachinery
     v0.37.0 list json-iterator as an indirect dependency, whose run-time reach is not measured, so the entry does
     not name them. The scheduled cures are P5's T34 items; the W1 text is amended when they land. -->

## <a id="a-slice-of-another-packages-unnamed-interface-with-an-unexported-method-is-refused"></a>A slice of another package's unnamed interface with an unexported method is refused as an argument of a generic function {#a-slice-of-another-packages-unnamed-interface-with-an-unexported-method-is-refused}

**Symptom.** A package returns a slice of an interface that it writes in place, without a name, and that has an unexported method:

```go
package lib

type Sealed = interface{ Name() string; sealed() }

func Place() []interface{ Name() string; sealed() } { … }
func Join[T Sealed](s []T) string                   { … }
```

`lib.Join(lib.Place())` in another package stops the conversion with [`GO2CS2013`](DiagnosticCodes.md): "satisfies Sealed only
structurally, and Sealed has an unexported method". go2cs 1.26.12.1 converted this call and it was right. `lib.Items()` with
the result type `[]Sealed` converts, and so does the call inside `lib`.

**Cause.** The generic function takes the slice as it is now, and the call has to spell its element type in C#. The interface
has a C# name in its own package only. Go allows no other package to write the type down either, since the method belongs to `lib`.

**Workaround.** Give the interface a name in its package, or an alias, and use that in the function's result.
<!-- 2026-12-27 (C3, issue 80; COORD's ruling of the same day: the one form that 1.26.12.1 had right and that may stay refused, because
     no other package can write the type, it is refused by name, and the library has a way round). Pin: TestASliceOfAnotherPackagesUnnamedSealedInterfaceIsRefused. -->

## <a id="a-generic-function-value-over-an-anonymous-struct-is-two-functions-across-packages"></a>A generic function value over an anonymous struct is two functions across packages {#a-generic-function-value-over-an-anonymous-struct-is-two-functions-across-packages}

**Symptom.** A function value of a generic function instantiated with a type argument that mentions an anonymous
struct, such as `lib.Pick[*item, struct{ A int }]`, is two functions in the converted program, where Go has one, when
it is taken in two packages, or in two functions that each infer the struct from a variable of their own:
`reflect.ValueOf(f).Pointer()` differs between the two, and a map keyed by that pointer holds two entries. Within one
function every value of it is one function, as in Go. So are the values taken in two functions of one package that
write the struct in the type argument (`id[struct{ C int }]`) or pass a literal of it (`apply(id, struct{ D int }{})`).
Calling it gives Go's result everywhere.

**Cause.** go2cs declares an anonymous struct as a C# type in each package that spells it, and in each function that
declares a variable of it, so the two values instantiate the function with two different C# types. The conversion warns
at each such function value (`GO2CS2028`, new in go2cs 1.26.12.1), written or inferred, because it cannot see how
another package takes it; a call is not warned.

**Workaround.** Give the struct a name (`type pair struct{ A int }`) and use the name in both packages.

Tracked in [#79](https://github.com/ritchiecarroll/go2cs/issues/79).
<!-- 2026-12-18 (C1, NOTE 2 identity fold, COORD 20261218T045300Z): Go 1.26.12 reads lib.One[T] taken in two
     packages as one PC, measured in row ConstraintFuncValue for a named argument. The warning is
     warnFuncValueIdentityAcrossPackages (nonSelfConstraintProxyFuncValue.go), pinned by
     TestFuncValueWarnsAnAnonymousStructTypeArgument (made red once by removing the call). COORD
     20261218T070506Z: the plain path (`id<use_type>`, a per-package lift, read from the emission, not measured)
     warns too, from one per-file pass (reportFuncValueAnonymousStructTypeArgs); red once with the pass off. Census before the
     warning: std on 5 targets 2 generic func values, 0 with an anonymous struct; client-go 63, 0; behavioral
     1429 in 1420 modules, 0. The cure, one lifted type shared across packages, is queued for the release after
     .5 (Roadmap). -->
<!-- 2026-12-21 (COORD, train 39 union): the NestedAnonStructLift seat publishes the lift of a struct written in an
     uncalled instantiation, so two functions of one package now share it. Read from the emission of a probe at the
     union, not run: both functions render one type for the written form and for a literal argument, one type each for
     a struct inferred from a local variable, and the second package renders its own. The written form is pinned by
     TestFuncValueWarnsAnAnonymousStructTypeArgument. -->

## <a id="the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface"></a>The same anonymous struct written in two packages is two types to `reflect`, and behind a pointer, slice, map, channel or func {#the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface}

**Symptom.** Functions of two packages each write the anonymous struct type `struct{ X, Y int }`, and values of it are kept
in `any` (or in another interface). Go has one type there. The converted program treats the values as two types here, with
no error (two functions of one package are right):

- `reflect.TypeOf` gives two types, and `reflect.DeepEqual` is false;
- a type assertion or a type-switch case for a pointer, slice, map, channel or func over the struct, such as
  `*struct{ X int }`, `[]struct{ X int }` or `map[string]struct{ X int }`, does not match.

A type assertion or a type-switch case for the struct itself, `v, ok := a().(struct{ X, Y int })`, compares the fields'
names, order, types, tags and embedding, and matches a value from either package. So do `a() == b()` and a map with
interface keys, which compare the fields of the two values. Two cases of the assertion differ from Go:

- **It stops where a field refers to another anonymous struct and the value comes from another package.** `[]struct{ N int }`,
  `*struct{ N int }` or `[]interface{ M() }` has a C# type in each package. A nil field is carried across, and so is an array, element
  by element. A slice, map, pointer, channel or func that is not nil cannot be: a copy would no longer share what the
  original refers to. The assertion panics there, in the comma-ok form as well, with `go2cs: cannot assert to an
  anonymous struct that another function wrote: its field ...`. Name the struct type in the package that makes the value.
- **It matches where C# does not record the difference.** The assertion succeeds, with no error, where Go's fails
  because the two structs differ only in
  - an array length in a func's signature: `func([2]int)` and `func([3]int)`;
  - an array length in a map inside another map: `map[string]map[string][2]int` and `map[string]map[string][3]int`;
  - a channel's direction inside another type: `[]chan<- int` and `[]chan int`, or `chan (<-chan int)` and
    `chan chan int`;
  - a defined type over `any` inside another type: `[]T` with `type T any`, and `[]any`.

**Cause.** go2cs writes a C# struct for an anonymous struct in each package that spells it. An assertion to the struct
and an interface comparison compare the two types field by field; `reflect` and an assertion to a type built from the
struct do not.

**Workaround.** Name the struct type once (`type point struct{ X, Y int }`, or the alias `type point = struct{ X, Y int }`
to keep it anonymous) in one package, and use that name in both.

Tracked in [#79](https://github.com/ritchiecarroll/go2cs/issues/79).
<!-- 2026-12-22 (C4, seat claude/c4-anon-struct-assert): measured on linux/amd64 with a probe of 11 such uses in two
     functions; every line above is a line of it. The alias form is in the probe too and compares equal. The assertion
     and the case label are row AnonStructAssertIdentity. Fields that refer to another anonymous struct (C3, seat
     claude/c3-anon-struct-assert-fold, 2026-12-22): row AnonStructAssertFieldTypes for what is carried, GolibTests
     AnonymousStructAssertTests for the panic. `==` and interface map keys (C3, claude/c3-anon-struct-equality,
     2026-12-22): row AnonStructEquality; both were listed here before. The four matches Go refuses were measured on linux/amd64 beside go run. -->
<!-- 2026-12-23 (C4, truth pass): the entry said two functions. Inside one package the assertions to a pointer, slice,
     map, channel and func, the type switch, reflect.TypeOf and reflect.DeepEqual are right now; from another package
     each still differs. The four matches Go refuses are so in one package too. Measured on linux/amd64 beside go run
     at 1.26.12. -->

## <a id="printing-a-sync-type-shows-other-fields-than-go"></a>Printing a `sync` type, or a struct that holds one, shows other fields than Go {#printing-a-sync-type-shows-other-fields-than-go}

`fmt.Println` of a struct that holds a `sync.Mutex` prints another text than Go, with no error, and so do `%v`, `%+v` and
`%#v` of the types below. `reflect` lists the same other fields. The types work as in Go; go2cs writes them by hand, and
their unexported fields differ.

| Zero value | `%+v` in Go | `%+v` here |
|---|---|---|
| `sync.Mutex` | `{_:{} mu:{state:0 sema:0}}` | `{state:0 sema:0}` |
| `sync.RWMutex` | `{w:{_:{} mu:{state:0 sema:0}} writerSem:0 …}` | `{w:{state:0 sema:0} writerSem:0 …}` |
| `sync.Once` | `{_:{} done:{_:{} v:0} m:{_:{} mu:{state:0 sema:0}}}` | `{_:{} done:{_:{} v:0} m:{state:0 sema:0}}` |
| `sync.WaitGroup` | `{noCopy:{} state:{_:{} _:{} v:0} sema:0}` | `{st:<nil>}` |
| `sync.Pool` | `{noCopy:{} local:<nil> localSize:0 victim:<nil> victimSize:0 New:<nil>}` | `{state:<nil> New:<nil>}` |
| `sync.Map` | `{_:{} m:{inited:{_:{} v:0} …}}` | `{_:{} m:{store:<nil>}}` |

`sync.Cond` and the types of `sync/atomic` print as in Go, except that `%#v` of an `atomic.Pointer[T]` names its field
`(*T)(nil)`, where Go has `(unsafe.Pointer)(nil)`. `encoding/json` gives Go's answer for all of them.

A used `sync.WaitGroup` prints an address, `{st:0xc000…}`, where Go prints numbers. A text that a test compares, or that a
program hashes, can therefore change from run to run.

**Workaround.** Print the fields you mean, or give your struct a `String` method.

Tracked in [#65](https://github.com/ritchiecarroll/go2cs/issues/65).
<!-- 2026-12-23 (C5; COORD asked for it), linux/amd64, 906f4ea721 beside go1.26.12, one program with 25 values: %v, %+v, %#v,
     NumField with the field names, encoding/json and reflect's Size. The published 1.26.11.1 answers the same but for
     RWMutex, which prints {st:<nil>} there. Size through reflect is 8 for WaitGroup (Go 16), 16 for Pool (40) and 8 for Map
     (48); unsafe.Sizeof is Go's. src/core/sync/mutex.cs, waitgroup.cs and pool.cs and internal/sync/hashtriemap.cs are
     hand-written; mutex.cs says at its struct that it is one level flatter. -->

## <a id="a-copy-of-a-used-waitgroup-shares-its-count"></a>A copy of a used `sync.WaitGroup` shares its count {#a-copy-of-a-used-waitgroup-shares-its-count}

After `a.Add(1)` and `b := a`, a call of `b.Done()` ends `a.Wait()`, with no error. In Go the copy counts for itself, and
`a.Wait()` keeps waiting. The same holds when a struct with a `WaitGroup` in it is copied. Go's documentation says that
a `WaitGroup` must not be copied after its first use, and `go vet` reports such a copy.

A comparison also differs. `==` on two used `WaitGroup`s, or on two structs that hold one, is false where Go compares
the counts, also when both counts are zero.

**Workaround.** Do not copy a `WaitGroup` that has been used: pass a pointer to it. Compare the fields you mean.

Tracked in [#66](https://github.com/ritchiecarroll/go2cs/issues/66).
<!-- 2026-12-23 (C5), linux/amd64, 906f4ea721 and the published 1.26.11.1 alike, beside go1.26.12: the struct copy's Done lets
     a.wg.Wait return within 300 ms, Go still waits. A WaitGroup here holds a reference to its state, made at its
     first use (src/core/sync/waitgroup.cs, WaitGroupState). A copied Mutex and RWMutex are locks of their own, as in Go. -->

## <a id="issues-in-older-versions"></a>Issues in older versions {#issues-in-older-versions}

These issues are fixed and affect only the releases each entry names.
<!-- 2026-12-09 (G, W12, claude/g-w12-retire-fromref-span; P3's CHANGES item 2): the first sentence read "fixed in go2cs
     1.26.11.2 or earlier". The array-view entry below is in the last release and fixed in the next, so the sentence
     again says only what every entry here shares, and it names no release that a later hop would make stale. Every
     word of it is the release branch's wording too (claude/r-release-1.26.12.1 reads "fixed in go2cs 1.26.12.1 or
     earlier and affect only the releases each entry names"): at that seam this sentence is the union (COORD's ruling
     on P3's CLEAR WITH NITS, 2026-12-09). -->
<!-- 2026-12-09 (G, W12; same ruling): 1.26.11.2 never ships, and W12 rides 1.26.12.1, so the array-view entry names
     1.26.11.1 or earlier and its fix 1.26.12.1. Read at the tag, not run: nuget-1.26.11.1's arrayPointerViewDoor.go
     admits only a basic unsafe.Pointer operand and its convSliceExpr.go lowers every other high-bound view to the
     copying span, the paths master 1053fcf9ce measured below. -->
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the three entries below moved here unchanged, in their old
     order, by the owner rule of 2026-11-22. Each fix is in nuget-1.26.11.1: the no-solution local-reference output
     (1.26.10.3), golib's AOT-safe system-call marshalling (1.26.10.2, seat #18) and golib's generic-cycle fix (e2move,
     merge b1ba1380b4, an ancestor of nuget-1.26.10.1). -->
<!-- 2026-12-02 (R, claude/r-named-shift; COORD 20261202T061653Z): the first sentence read "affect only go2cs and go.*
     releases before 1.26.11.1". The named-context shift entry below is in 1.26.11.1 itself (its Limitations bullet is
     at nuget-1.26.11.1, line 236 of that tag's Limitations page) and cured on master, so the sentence now says what every entry here
     shares. -->

## <a id="a-type-parameter-handed-to-a-function-that-asks-for-some-of-its-methods-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a type parameter handed to a function that asks for some of its methods does not build {#a-type-parameter-handed-to-a-function-that-asks-for-some-of-its-methods-does-not-build}

**Symptom.** The converted package fails to build with CS0314 where a generic function hands its type parameter to another generic
whose constraint has some, or all, of the same methods and is not embedded in its own:

```go
type wide interface { Name() string; Size() int }

func show[T interface{ Name() string }](t T) string { return t.Name() }
func pass[T wide](t T) string                       { return show(t) }
```

Two functions with the same constraint written out, `[T interface{ Name() string }]` on both, fail as well.

**Cause.** C# checks the inner constraint against the interfaces that the outer one names, and each constraint became an interface
of its own.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again. One shape is
[still open](#another-packages-constraint-handed-to-a-narrower-one-does-not-build).

**Workaround on 1.26.12.2.** Name the narrower constraint and embed it in the wider one, or use one named constraint in both places.

<!-- 2026-12-27 (C4, claude/c4-fix-mixed-constraints, found beside issue 152): the published 1.26.12.1 stops with CS0314 in both
     shapes on linux/amd64. constraintBases.go; row ConstraintHandedOn, handed.go and inplace.go. -->

## <a id="constraints-that-mix-methods-with-types-can-fail-to-build"></a>With go2cs 1.26.12.2 or earlier, constraints that mix methods with types can fail to build {#constraints-that-mix-methods-with-types-can-fail-to-build}

**Symptom.** The converted package fails to build at one of these Go shapes:

- a constraint with a `*T` or `comparable`, and with two interfaces that each declare the same method (CS0121, the call is
  ambiguous): `type fresh[T any] interface { *T; one; two }`, where `one` and `two` both list `Close() error`;
- a constraint that embeds `cmp.Ordered` and also asks for a method, used with `<`, `slices.Sort` or a generic type over
  `cmp.Ordered` (CS0019, CS0314): `slices.Sort(xs)` in
  `func sorted[T interface{ cmp.Ordered; fmt.Stringer }](xs []T)`. The same holds for a constraint of number types and a
  method, where the function names a generic type that asks for the method alone.

go2cs 1.26.11.1 builds neither.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2.** For the first, give the shared method an interface of its own and embed that in both:
`type closer interface{ Close() error }`. For the second, ask for the method alone and let the caller pass the comparison:
`func sorted[T fmt.Stringer](xs []T, compare func(a, b T) int)`, called with `cmp.Compare[id]`. A constraint that lists
the types itself, `interface{ ~int | ~string; String() string }`, has `<`.

<!-- 2026-12-24 (C4): linux/amd64 beside go1.26.12, at 2f38cb506a and with the published 1.26.11.1. The first: the plain
     interface declares a merged method again only where it is a method set (writeMergedEmbeddedMethods), and its generic
     witness calls through it. The second: the C# clause of the wider constraint does not carry the operators of
     cmp.Ordered. The workarounds were built and print what Go prints. -->
<!-- 2026-12-27 (C4, claude/c4-fix-mixed-constraints; issue 152): a constraint redeclares a merged method as a method set does
     (writeMergedEmbeddedMethods); the terms of another package's constraint count (getConstraintTypeSetFromExpr); and a constraint
     inherits the interface that its type parameter is handed to (constraintBases.go). Row ConstraintHandedOn. -->

## <a id="leak-checkers-that-read-goroutine-dumps"></a>With go2cs 1.26.12.2 or earlier, a leak checker that reads goroutine dumps, such as goleak, fails {#leak-checkers-that-read-goroutine-dumps}

**Symptom.** A converted test that calls `goleak.VerifyNone` or `goleak.VerifyTestMain` (`go.uber.org/goleak`) panics with
`Failed to parse stack trace`, even when it leaks nothing.

**Cause.** A dump of all goroutines, from `runtime.Stack(buf, true)` or the goroutine profile, shows all frames for the calling
goroutine only. For every other one it printed the line `[stack unavailable: go2cs does not capture another goroutine's
frames]`, which a program that takes the dump apart cannot read.

**Fix.** Fixed in the release after go2cs 1.26.12.2: under each header stands the function that the goroutine started in, in
Go's form, and goleak's checks answer as in Go. The calls in progress are still missing, so a filter on a function in the
middle of another goroutine's stack, such as `goleak.IgnoreAnyFunction` with one, does not find it
([Limitations](Limitations.md)).

**Workaround.** Do not call goleak's checks in the converted tests.

Tracked in [#92](https://github.com/ritchiecarroll/go2cs/issues/92).
<!-- 2026-12-20 lane G: client-go v0.37.0 tools/record, TestBroadcasterShutdown and
     TestStartEventWatcherExitsOnDirectShutdown, linux-x64 at 16358a5f47: goleak v1.3.0 VerifyNone panics "Failed to
     parse stack trace: parse function: no function found" on the placeholder line (runtime ForeignStackPlaceholder,
     managed_impl.cs). Go passes both.
     Cured 2026-12-26 (P2, issue 92; draft 49): runtime appendForeignFrames. goleak v1.3.0's VerifyNone, VerifyTestMain, a leak,
     IgnoreTopFunction, IgnoreAnyFunction and IgnoreCurrent end as in go test, linux/amd64. Guard: behavioral row
     GoroutineDumpParses, which has goleak's parser. -->

## <a id="two-unnamed-structs-that-embed-local-aliases-of-one-name-are-one-type"></a>With go2cs 1.26.12.2 or earlier, two unnamed structs that embed local aliases of one name are one type {#two-unnamed-structs-that-embed-local-aliases-of-one-name-are-one-type}

One function declares `type C = int32` in one block and `type C = uint32` in another, and writes `struct{ C }{}` in both. Go
has two types there. The converted program had one, so the two values in an `any` compare equal and share one map key, with
no error. `struct{ F C }` is the same, and a value stored in a field of the second one often does not build (CS1503). Both blocks
have to be in one function. Any unnamed struct that embeds an alias or a generic type also prints another type name: `%T` of `struct{ Base }{}`
with `type Base = lib.Meta` gives `struct { Base lib.Meta }`, where Go gives `struct { lib.Meta }`. Named structs are right.

**Fix.** Convert again with a later release.

**Workaround.** Give the two aliases different names, or declare the struct as a named type.
<!-- 2026-12-23 (C4, truth pass): Go's test/fixedbugs/issue50190.go. Measured on linux/amd64 beside go run at 1.26.12.
     2026-12-26 (P1, claude/p1-i5-unnamed-type-identity): the lift is keyed by where the function declares the alias too
     (liftText). Guard: row LiteralTypeSpellings, aliases.go. The printed name of the type is the cure of J310 (row
     AnonStructTypeText). -->

## <a id="an-unnamed-interface-that-embeds-another-and-one-that-writes-its-methods-out-are-two-types"></a>With go2cs 1.26.12.2 or earlier, an unnamed interface that embeds another, and one that writes its methods out, are two types {#an-unnamed-interface-that-embeds-another-and-one-that-writes-its-methods-out-are-two-types}

**Symptom.** With `type mover interface{ M(any) }`, the types `[]interface{ mover }` and `[]interface{ M(any) }` are one type in
Go. In the converted program they are two: an assertion or a type switch from one to the other reads false, with no message,
and an assignment between them does not build (CS0266). The same for a map's element, a func's parameter, and
`[]interface{ io.Reader }` beside the slice of the interface that spells `Read` out. The two interfaces themselves, not inside a
slice, a map or a func, are right.

**Fix.** Convert again with a later release. They are still two types where the embedded interface is declared in a function, and
where one package writes the interface one way and another package the other: see [the same anonymous struct written in two packages](#the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface).

**Workaround.** Give the interface type a name, or write it one way.
<!-- 2026-12-24 (P3, reading row 414; the same answer at 84bc0bf84d and with the row). What row 414 cured is in "With go2cs
     1.26.11.1 or earlier, an unnamed struct or interface type spelled in two ways is two types".
     2026-12-26 (P1, claude/p1-i5-unnamed-type-identity): one lift with the embeds of every spelling in the package
     (unitedInterfaceLifts.go). A spelling that embeds an interface declared in a function keeps a lift of its own. Guard: row
     LiteralTypeSpellings, embeds.go. -->

## <a id="two-embeds-with-one-method-implement-the-interface-if-one-is-another-packages-func-type"></a>With go2cs 1.26.12.1 and 1.26.12.2, two embeds with the same method implement the interface if one is another package's func type {#two-embeds-with-one-method-implement-the-interface-if-one-is-another-packages-func-type}

**Symptom.** A struct embeds two types that both have a method `Name`. Go promotes neither, so the struct does not
implement an interface with `Name`. If one of the two is a func type of another package, an assertion on the converted struct
succeeds, and the method of the first of the two embeds is called. Nothing reports it:

```go
// package lib: type Func func() int, with the method Name

type local struct{}

func (local) Name() string { return "local" }

type both struct {
    local
    lib.Func
}

_, ok := any(both{}).(interface{ Name() string })
fmt.Println(ok) // Go: false, go2cs 1.26.12.1: true
```

A pointer to the struct and a generic func type of another package are the same. An embedded struct, map, slice, array,
channel, string or number type of another package answer as Go does, and so does a func type of your own package.
go2cs 1.26.11.1 does not build such a struct.

**Fix.** Build with the packages of a later release.

**Workaround.** Embed a func type of your own that calls the other's method: `type myFunc lib.Func` with
`func (f myFunc) Name() string { return lib.Func(f).Name() }`.
<!-- 2026-12-25 (P5; COORD 20261225T185503Z; the cure is J324, January). Found and run as the entry above; 1.26.11.1 stops with
     CS0149. Fourteen structs of two embeds with one method: a func type, a generic func type, either order, and a func type beside
     a map type of the same package are wrong; a map, slice, array, chan, string, int, a pointer to a struct, time.Duration beside a
     String method, and the workaround are right. Cause not read.
     2026-12-26 (P1, claude/p1-i46-embedded-func-method): the generator ranks the methods of another package's embed beside this
     package's (StructTypeTemplate.ForeignMethodsBelow) and looked the embed up as a struct; a defined func type is a delegate.
     Guards: behavioral row EmbeddedFuncTypePromotion (tie.go), GenTests EmbeddedFuncTypePromotionTests. -->

## <a id="blank-array-field-prints-empty"></a>With go2cs 1.26.12.2 or earlier, a blank field that holds an array prints empty in a `var` declaration {#blank-array-field-prints-empty}

**Symptom.** `var x T` for `type T struct{ a int; _ [2]int }` prints `{0 []}` where Go prints `{0 [0 0]}`, when every
field of `T` that holds an array is blank. A named result of type `T` prints the same, and so does a field of type `T` in
another struct, `struct{ p T }{}`; `reflect` gives that array the length 0. `T{}`, `new(T)`, an element of a slice, an array or a
map and a literal with fields print as in Go, and `==` and `reflect.DeepEqual` answer as in Go.

**Fix.** Build with the packages of a later release.

**Workaround.** Write `x := T{}` for `var x T`.
<!-- 2026-12-22 (lane R, claude/r-promoted-field-address; COORD 20261222T070525Z ruled it a line here): the converter
     declares such a variable as `default`, which runs no field initializer; the generator's constructors build the
     field. Behavioral row GenericStructEquality (blank.go) holds the constructed forms.
     2026-12-26 (P1, claude/p1-i13-blank-array-field): golib's projection of the field builds the zero when reflect reads it
     (GoReflect.FieldAccess.cs, IsBlankOverArray); the emitted code is the same. Guard: the row's blankzero.go. -->

## <a id="t-of-a-generic-type-over-a-function-local-type-leaves-out-gos-number"></a>With go2cs 1.26.12.2 or earlier, `%T` of a generic type over a function-local type leaves out Go's number {#t-of-a-generic-type-over-a-function-local-type-leaves-out-gos-number}

With `type loc struct{ n int }` declared inside `main`, `%T` of `G[loc]{}` prints `main.G[main.loc]`, where Go prints
`main.G[main.loc·1]`. The same holds for `reflect.Type.String`. Only a program that compares the text can tell.
<!-- 2026-12-23 (C4, truth pass): truth pass finding N3. Measured on linux/amd64 beside go run at 1.26.12.
     2026-12-26 (P1, claude/p1-i7-local-generic-type): the converter stamps the number on the type
     (localTypeNumbers.go, GoLocalNameAttribute.Number). Guard: the behavioral row LocalGenericTypeIdentity. -->

## <a id="an-interface-type-declared-in-a-function-is-the-unnamed-interface-with-its-methods"></a>With go2cs 1.26.12.2 or earlier, an interface type declared in a function is the unnamed interface with its methods {#an-interface-type-declared-in-a-function-is-the-unnamed-interface-with-its-methods}

With `type near interface{ N() }` declared inside a function, `any([]near{}).([]interface{ N() })` succeeds, where in Go it
fails: a slice, map, pointer, channel or func of the declared type and one of the unnamed interface are different types. So are those of
two functions that each declare such a type. **To avoid it**, declare the interface type at package level.
<!-- 2026-12-26 (P1, claude/p1-i7-local-generic-type): the converter wrote one C# interface for all of them
     (visitInterfaceType.go looked for an earlier lift of the same methods before it asked whether the type is declared).
     Guard: the behavioral row LocalGenericTypeIdentity (forms.go, declared). -->

## <a id="after-the-build-of-its-tests-a-programs-executable-runs-the-tests"></a>With go2cs 1.26.12.2 or earlier, a converted program's executable runs its tests once they are built {#after-the-build-of-its-tests-a-programs-executable-runs-the-tests}

**Symptom.** You convert a module with `-recurse -tests`, and one of its programs, a `package main`, has tests of its own.
After `dotnet build` of the test project `<name>.tests.csproj`, the program's executable starts the test host: it prints test
results, or stops with `GO2CS_MODULE_ROOT is not set`. Another build of the program says that all is up to date and leaves it so.
The program's assembly itself is right: `dotnet <name>.dll` runs the program.

**Cause.** The program and its test project lie in one folder, and the `Directory.Build.props` that `go2cs -recurse` writes gave
the two one folder for what they build. Each puts a small starter there under one name, and the program's executable is a
copy of it. Later versions give the test project a folder of its own, once you convert the module again.

**Workaround.** Build the program with `dotnet build <name>.csproj --no-dependencies --no-incremental` after each build of its
tests.
<!-- 2026-12-27 (P1), found while the library output (J475) was tested. Run at 20d186e143 on linux/amd64 with a program of one
     test: right after the build of the tests the executable stops with the GO2CS_MODULE_ROOT text, a second build of the
     program changes nothing, the command above gives the program back. Guard: testProjectFolders_test.go. -->

## <a id="mapping-over-2-gb"></a>With go2cs 1.26.12.2 or earlier, a mapped file of more than about 2 GB is refused, as etcd's server asks for by default {#mapping-over-2-gb}

**Symptom.** A program that maps a file into one `[]byte` of 2,147,483,592 bytes or more panics at the mapping, on the
[limit of a slice](#slice-element-ceiling):

```
panic: unsafe.Slice: length 10737418240 exceeds the maximum slice length of this runtime
```

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages. A few operations still take
no more than 2,147,483,591 bytes [at once](#slice-element-ceiling).

**Workaround.**

- **etcd's server** maps 10 GB at its start, so it stops there. **Start it with a quota**, `--quota-backend-bytes=970000000`
  or less. With a quota of 1,000,000,000 bytes it maps 2 GB and stops too.
- **bbolt** maps in steps of 1 GB from that size on, so it opens a database of up to 1 GB and not a larger one. Keep the
  database below 1 GB, or divide the data over several files. `InitialMmapSize` must not be above 1 GB either.

**Pointers to a longer array.** Such code often holds the mapping as a pointer to an array of a size that no file has,
`data := (*[0xFFFFFFFFFFFF]byte)(unsafe.Pointer(&b[0]))`. The address `&data[i]` is right, and what is read or written
through it too. A slice of that pointer, `data[i:j]`, and an element read as a value, `x := data[i]`, panic with a message
that names the array's length. **Write** `unsafe.Slice(&data[i], j-i)` for the slice and `p := &data[i]; x := *p` for the
value, or give the array a length below 2,147,483,591.

Tracked in [#99](https://github.com/ritchiecarroll/go2cs/issues/99).
<!-- 2026-12-23 (P1, the release hunt on etcd server/v3 v3.7.5 and bbolt v1.5.1; COORD 20261223T225522Z asked for the entry).
     Measured on linux/amd64 with golib and unsafe at 14da7f0cfd: etcd healthy with the quota 970000000, the panic with
     1000000000 (etcd maps the quota and a tenth, bbolt's DB.mmapSize rounds up to 1 GB steps above 1 GB) and without the
     flag; bbolt opens with InitialMmapSize 1<<30 and not with 1<<30 + 1. The array forms by a probe against go run: `&d[i]`,
     `*p` and unsafe.Slice(&d[i], 8) as Go; `d[i:j]`, `d[i:j:k]` "native-backed slice: length 281474976710655 exceeds the
     2147483591-element window"; `d[i]` as a value "has no array<T> to dereference" (its advice, `p[:]`, is refused for this
     length). GolibTests AnElementOfAnArrayLongerThanASpanIsTakenAtItsAddress.
     Cured 2026-12-27 (P2, issue 99, draft 56): slice<T>'s native window is as long as Go's, an operation over it that needs a span
     goes in pieces, and the converter reads an element of an array longer than any here at its address. Measured on linux/amd64:
     bbolt v1.5.1 with InitialMmapSize 10 GB, and an embedded etcd server v3.6.10 with its default quota, print what Go prints.
     Held by the behavioral rows MappedOverTwoGB and MappedCopyOverTwoGB and by GolibTests NativeWindowSpanCeilingTests. The list of
     what still stops is from a program over a mapping of 5 GB: bytes.Equal, string, unsafe.String and bytes.Clone panicked with
     these texts; sha256, sha1, md5, sha512, adler32, crc64, maphash, slices.Equal, os.File.Write, bytes.Reader and reflect gave
     Go's results. -->

## <a id="two-local-structs-with-equal-unnamed-structs-inside-can-stop-the-conversion"></a>With go2cs 1.26.12.2 or earlier, two local structs with equal unnamed structs inside can stop the conversion {#two-local-structs-with-equal-unnamed-structs-inside-can-stop-the-conversion}

**Symptom.** Converting a package fails when one function declares two variables of unnamed struct types that differ outside
and hold equal unnamed structs two levels down, and takes the address of a field in there through the second one. The converter
reports that an unresolved dynamic type was emitted as raw Go source, names the file and line, and the project does not build:

```go
var a struct{ Removed struct{ Item struct{ node } } }
var b struct{ Added struct{ Item struct{ node } } }
return &b.Added.Item.node
```

The GitHub command line `gh` 2.100.0 has one such place, in `pkg/cmd/discussion/client`. go2cs 1.26.11.1 stops there too.

**Cause.** go2cs gives each unnamed struct a C# name. The second variable shares the name of the first one's inner struct, and
the structs inside that one are not found under it.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it.

**Workaround.** Name the inner structs: `type item struct{ node }`, `type holder struct{ Item item }`, and then
`var a struct{ Removed holder }` and `var b struct{ Added holder }`.

Tracked in [#133](https://github.com/ritchiecarroll/go2cs/issues/133).
<!-- 2026-12-25 (H, January): gh's editDiscussionLabels, and a program of the shape above, windows/amd64, packages of 1e78772c53 and of
     1.26.11.1: both refuse; with the inner structs named both equal go run. With that one line of gh's C# corrected by hand
     all 894 projects build, and 37 commands against a local server equal Go's.
     Cured 2026-12-26 (P2, issue 133; draft 90): the converter finds the inner lift by its text within the function. Guard: behavioral
     row EqualInnerUnnamedStructs, which also holds a type declaration whose struct repeats a package variable's. -->

## <a id="a-named-field-of-a-generic-type-that-closes-a-struct-cycle-is-refused"></a>With go2cs 1.26.12.2 or earlier, a struct that reaches itself through a named field of a generic type is refused {#a-named-field-of-a-generic-type-that-closes-a-struct-cycle-is-refused}

**Symptom.** Converting a package stops with error `GO2CS2021` where a struct holds another by value and that one has a field of a
generic type over the first, `type B struct{ kids Wrap[A] }` with `type A struct{ b B }`, or a blank field that closes the cycle,
`_ []A`.

Fixed on master after go2cs 1.26.12.2, in the converter, the generator and the runtime: take the next release of all three. An
embedded field is [still refused](#struct-load-cycle-refused).

**Workaround on 1.26.12.2 or earlier.** Make one link of the cycle a pointer (`kids *Wrap[A]`), or hold the slice directly (`kids []A`). Give a
blank field a name.

## <a id="a-field-promoted-from-another-packages-struct-that-reaches-itself-is-missing"></a>With go2cs 1.26.12.2 or earlier, a field promoted from another package's struct that reaches itself is missing {#a-field-promoted-from-another-packages-struct-that-reaches-itself-is-missing}

**Symptom.** Package `lib` declares `type PubIn struct{ Kids []Pub }` and `type Pub struct{ In PubIn }`, and your struct embeds
`lib.PubIn`. `e.Kids` fails to build with CS1061, and `&e.Kids` with CS0117.

**Cause.** `Kids` closes a cycle that .NET cannot load, so go2cs stores it in another form, and the generator did not know that form
in another package's struct when it wrote the promoted fields.

Fixed on master after go2cs 1.26.12.2, in the generator.

**Workaround on 1.26.12.2 or earlier.** Select through the embedded struct, `e.PubIn.Kids`.

<!-- 2026-12-27 (C4, claude/c4-fix-struct-load-cycle, found beside issue 149): run with the published 1.26.12.1 on linux/amd64. The
     promoted accessor goes through the struct's own, `PubIn.ᏑKids` (TwinFields.Of). Row StructLoadCycleGeneric, packages.go. -->

## <a id="a-defined-func-type-converted-to-an-alias-of-a-func-type-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a defined func type converted to an alias of a func type does not build {#a-defined-func-type-converted-to-an-alias-of-a-func-type-does-not-build}

**Symptom.** With `type Handler = func(string) string`, an alias, and `type MyH func(string) string`, the conversion `Handler(h)` of
a `MyH` fails to build with CS0030, `Cannot convert type 'MyH' to 'System.Func<...>'`, whichever packages declare the two. An
alias with type parameters, `G[int](f)`, fails with CS1955. Passing `h` where a `Handler` is wanted, and
`(func(string) string)(h)`, both build.

**Cause.** The two are two C# delegate types, and the converter wrote a cast between them, which C# does not have.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Write the func type out, `(func(string) string)(h)`.

<!-- 2026-12-27 (C4, claude/c4-fix-func-alias-conversion; COORD's row J495, found by the read of issue 116): the published 1.26.12.1
     stops with CS0030 and CS1955 on linux/amd64. The conversion is the nil-safe copy that the written-out type takes
     (funcAliasConversion). Row FuncAliasConversion. -->

## <a id="a-type-parameter-over-a-struct-is-never-equal-to-an-unnamed-struct-value"></a>With go2cs 1.26.12.2 or earlier, a value of a type parameter over a struct is never equal to an unnamed struct value {#a-type-parameter-over-a-struct-is-never-equal-to-an-unnamed-struct-value}

**Symptom.** In a generic function whose type parameter stands for a struct type, `v == struct{ X, Y int }{1, 2}` is false and
`!=` is true, whatever `v` holds. The program builds and gives no other sign:

```go
type pt struct{ X, Y int }

func origin[T pt | vec](v T) bool { return v == struct{ X, Y int }{} } // Go: true for pt{}
```

go2cs 1.26.12.1 and 1.26.12.2 do so under a constraint `~struct{ X, Y int }` as well; with 1.26.11.1 that constraint does not build. A
comparison of two values of the type parameter, and one outside a generic function, are right.

**Cause.** The unnamed struct type is a C# type of its own, and the runtime compares two values of different types as unequal.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Name the struct type and convert the value: `v == T(pt{1, 2})`.

<!-- 2026-12-27 (C4, claude/c4-fix-struct-type-parameter, found beside issue 145): run on linux/amd64 with the published 1.26.12.1
     and 1.26.11.1, converter and packages, beside go1.26.12. Both answer false for `[T pt | vec]`; 1.26.11.1 stops at `~struct`
     with CS1031. The unnamed operand moves to the parameter's type now (namedUnnamedStructComparison). Row
     StructTypeParameterForms, moves.go. -->

## <a id="a-struct-literal-or-conversion-of-a-type-parameter-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a struct literal or conversion of a type parameter does not build {#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build}

**Symptom.** A generic function whose type parameter is constrained to a struct type, `[T ~struct{ X, Y int }]`, does
not build where its body

- writes a literal of the parameter, `T{X: 5}` or `T{1, 2}` (CS1003);
- converts between the parameter and an unnamed struct type, `struct{ X, Y int }(v)` or `T(struct{ X, Y int }{1, 2})`
  (CS0030);
- converts between the parameter and a named struct type that holds an array, `type grid struct{ Cells [3]int }`, or has
  a field of an unnamed struct or interface type (CS0030);
- moves a value between the parameter and an unnamed struct type with no conversion written,
  `return struct{ X, Y int }{1, 2}` for a result `T` (CS0029).

Every other use of such a parameter builds, including the zero value `T{}` and a conversion to or from a named struct
type without an array, `point(v)` and `T(p)`.

**Cause.** go2cs writes `T` as a C# type parameter. C# constructs a type parameter only with no arguments, and has no
conversion between one and a struct, whatever the `where` clause says. A conversion to or from a named struct type goes
through a function of the go2cs runtime. An unnamed struct type can become a C# type of its own at each place it is written,
and an array would be shared between the two values, where Go copies it.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Name the struct type, `type point struct{ X, Y int }`, and convert a literal of it: `T(point{X: 5})` in
place of `T{X: 5}`, and `point(v)` in place of `struct{ X, Y int }(v)`. For a struct that holds an array, write the
function for the struct type itself and convert at the call: `celsiusGrid(double(grid(v)))`.

<!-- 2026-12-22 (C4, seat claude/c4-small-builds): measured on two probes at 6c373a4ac8 plus the seat, where the
     declaration itself first builds (before, its `where` clause was a syntax error, CS1031). 0 struct-typed constraints
     in std at Go 1.26.12 (grep, tests included). -->
<!-- 2026-12-27 (C4, claude/c4-fix-struct-type-parameter; issue 145): each form is golib's structcast. A literal is the literal of
     the constraint's struct type (typeParamStructNode), and a struct that may hold an array is copied (structcastOf). Row
     StructTypeParameterForms. -->

## <a id="a-generic-struct-used-for-a-constraint-whose-methods-leave-out-its-type-parameter-may-not-build"></a>With go2cs 1.26.12.2 or earlier, a generic struct used for a constraint whose methods leave out its type parameter may not build {#a-generic-struct-used-for-a-constraint-whose-methods-leave-out-its-type-parameter-may-not-build}

**Symptom.** A package declares a generic constraint and none of its methods uses the constraint's type parameter
(`type Marker[U any] interface{ Name() string }`). The package converts, and its project fails to build with CS0695 on
a generic struct that meets the constraint, in two cases:
- a call infers the type arguments of a function declared `func NameOf[T Marker[U], U any](t T, u U)`, and `t` is
  that struct (`NameOf(Far[int]{...}, 1)`). CS0246 names `U` too;
- the struct has the method only through an embedded type of another package (`type Far[E any] struct { base.Tag; E E }`),
  and the package names a type at it twice, once with the struct's own type argument for the constraint
  (`Marked[Far[bool], bool]`) and once with another (`Marked[Far[bool], string]`). Either of the two alone builds.

**Cause.** go2cs records that the struct has the constraint's methods. In the first case one record names `U`, which is
the function's and means nothing outside it. In the second there are two records, `Marker<E>` and `Marker<string>`, and
C# does not let one generic struct implement both.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again. A pointer under such a constraint, which was
refused with `GO2CS2005`, converts as well.

**Workaround on 1.26.12.2 or earlier.** In the first case, write the type arguments in the call: `NameOf[Far[int], int](Far[int]{...}, 1)`. In
the second, declare the method on the struct: `func (f Far[E]) Name() string { return f.Tag.Name() }`.

<!-- 2026-12-23, found by P3 in the read of claude/p1-witness-home-instance (note 3); older than that seat, same at its
     base. Programs built and run at d0b013ade0's converter on linux/amd64. Call form: fails with the struct's own
     method and with an embed of the same or of another package; builds with the type arguments written, with a struct
     that is not generic, with a constraint that has no type parameter, and with one whose method uses it. The record
     comes from convertToInterfaceType, which records the argument against the callee's constraint unsubstituted.
     Two-instantiation form: fails with CS0695 (package_info.cs), either alone builds, the same embed of the package's
     own type takes no record, and the workaround builds. All that build print what Go prints. No pin yet. -->
<!-- 2026-12-27 (C4, claude/c4-fix-unnamed-constraint-parameter; issue 144): the struct implements the constraint at its first
     choice (takesFirstInterfaceChoice) and takes the constraint's dynamic witness at every other, and a pointer takes it at all
     (shapeWitnessBeyondFirstChoice, shapeWitnessUnsettledPointer). A func type's pair is generic over the parameter that no
     method names. Built on P1's cure of issue 175. Row UnnamedConstraintParameter. -->

## <a id="under-native-aot-a-generic-decode-reflectnew-and-json-iterator-can-panic-for-a-slice-of-your-own-type"></a>With go2cs 1.26.12.2 or earlier, under Native AOT, a decode in a generic function, `reflect.New` and json-iterator can panic for a slice, map or array of your own type {#under-native-aot-a-generic-decode-reflectnew-and-json-iterator-can-panic-for-a-slice-of-your-own-type}

**Symptom.** In a Native AOT executable (`PublishAot`), this program panics where Go and the JIT run it:

```go
type item struct{ N int }
type page struct{ M map[string][]item }

func decode[T any](s string) (T, error) {
	var v T
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

p, err := decode[page](`{"M":{"a":[{"N":1}]}}`)
```

```
go2cs: this Native AOT program holds no compiled code for the types this operation needs: 'go.GoTypeOps`1[go.slice`1[go.main_package+item]]' ...
```

`recover` can catch it. With the go.* 1.26.11.1 packages it cannot, and the program ends with exit status 2. There
[a map of structs stops too](#with-the-go-126111-packages-or-earlier-under-native-aot-decoding-a-map-whose-values-are-structs-can-exit-2).

It needs two things together. The first is a call that makes a new value of a slice, map or array type whose elements are of
a type that your program defines, or of an array of strings such as `[2]string`:

- `encoding/json`, `encoding/gob` or `encoding/xml` decoding into a map whose values are slices, maps or arrays (json, gob),
  or into a pointer to a slice or a map (json, xml). A slice, a slice of slices, a map of structs and a map of pointers decode;
- `reflect.New` of such a type;
- json-iterator, which makes one for `Marshal` too.

The second is that the program turns that type, or the type that contains it, into an interface value only in these ways:

```go
decode[page](s)                      // inside a generic function or a method of a generic type, as `&v` above
r := reply{200, []item{one}}         // an interface field in a literal of your package's struct
s.put([]item{one})                   // an argument to a method of your package, called through a pointer
```

Outside a generic function, `json.Unmarshal(data, &p)` is a conversion that counts, and so are `fmt.Println(p)` and
`var v any = p`. One of them anywhere in the program is enough.

The generic function can be in another package too. Where it writes the slice, map or array over its type parameter itself
(`var v map[string][]T` in `lib.DecodeGroups[T]`, called with `item`), the type to name is the one that your type makes of
it, `[]item`.

**Cause.** Making the value needs compiled code for the type's operations. A Native AOT image has it only for the types that
a source generator found on their way into an interface when the package was built. In a generic function that type was
still `T`. The generator also did not see the constructors and the pointer methods that other generators write for the same
package. The JIT compiles the code when it is needed.

**Fix.** Fixed in the release after go2cs 1.26.12.2, but for
[a generic function of another package that writes the slice, map or array over its type parameter itself](#under-native-aot-a-generic-function-of-another-package-can-panic-for-a-slice-of-your-own-type).
Build with its packages.

**Workaround on 1.26.12.2 or earlier.** Turn the type into an interface once, in the package that defines it. A declaration is enough, and for a
struct it covers the types of its fields:

```go
var _ any = page{}
var _ any = []item(nil)
var _ any = map[string]item(nil)
var _ any = [2]item{}
```

Publishing without Native AOT also avoids it: the converted project's default `dotnet publish` (ReadyToRun) runs the same
code under the JIT.

Tracked in [#162](https://github.com/ritchiecarroll/go2cs/issues/162).
<!-- 2026-12-23, P6 (claude/p6-native-field-entry, COORD 20261223T053028Z). Two programs converted with -recurse at 906f4ea721
     and published Native AOT, linux-x64, go1.26.12, SDK 10.0.404, each case with element types of its own; every line that did
     not panic equals go run. (1) 19 cases with json-iterator v1.1.12 (254,127,888 bytes). Panic: reflect.New of a slice, a map
     and an array from a literal's any field, of a slice from a pointer method's argument and from a generic function's
     argument, and json-iterator's Marshal of a slice from a literal. Equal: the same six with `var _ any = ...` in the
     package or the value first in a variable of type any (the array and the map measured for the literal only),
     encoding/json's Marshal of the literal, json-iterator's Marshal of a slice passed directly, and its Unmarshal and
     Marshal of a struct with a slice and a map. (2) 16 cases of decode[T] (247,775,200 bytes). Panic, nine: json into
     map[string][]X in a struct and as T, map[string][2]X, map[string]map[string]X, *[]X, *map[string]X and through a method of
     client[T]; gob into map[string][]X; xml into *[]X. Equal, seven: json into []X, struct{[]X}, [][]X, map[string]X and
     map[string]*X; map[string][]X outside a generic function; and in decode[T] with `var _ any = T23{}`. A third program:
     json, xml, gob, text/template, fmt and reflect.DeepEqual over a literal's any field all equal go run.
     Program (2) with the published go.* 1.26.11.1 packages and that release's converter, one case per process: the same nine
     and map[string]X in decode[T] exit 2 with System.NotSupportedException; the other six, the workaround among them, equal
     go run (150,317,520 bytes).
     The containers are registered by go2cs-gen's EscapeRegistryGenerator, whose remarks list the conversion inside generic
     code. claude/p6-escape-registry (6b6a932aac, after 1.26.12.1) cures the literal and the pointer method; the generic
     function is open.
     2026-12-26 (H, claude/h-i119-escape-registry, which is P6's claude/p6-escape-registry-2, 38b55afeb3, on master): the generic
     function of the program's own package is cured too (go2cs-gen GenericCalls), and the one of another package that takes
     the type as its argument. Moved here from the open issues with its id; what is left has an entry of its own. -->

## <a id="the-mcp-go-sdk-does-not-convert"></a>With go2cs 1.26.12.2 or earlier, the MCP SDK for Go does not convert {#the-mcp-go-sdk-does-not-convert}

**Symptom.** A conversion of `github.com/modelcontextprotocol/go-sdk`, or of a program that imports its package `mcp`, ends with
exit code 1: `mcp` is refused with `GO2CS2013`.

**Cause.** The package gives a pointer to a constraint that has a type parameter which none of its methods names,
`type listResult[T any] interface { nextCursorPtr() *string }`.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages. A server with a tool, a client,
the list of tools and a call then print what they print in Go. One type of a tool's input still
[panics](#segmentio-json-panics-at-two-shapes-of-map).

**Workaround.** There is none.

Tracked in [#155](https://github.com/ritchiecarroll/go2cs/issues/155).
<!-- 2026-12-27 (P2, issue 155), linux/amd64, go-sdk v1.9.1 in 30 packages, over NewInMemoryTransports. The refusal was read by P6 on
     2026-12-24 at ee5622bd2f: mcp/server.go 923, 1046, 1097 and 1116, the calls of paginateList. -->

## <a id="a-slice-bound-of-a-uint64-past-the-largest-int-is-named-as-a-negative-number"></a>With go2cs 1.26.12.2 or earlier, a slice bound held in a `uint64` past the largest `int` is named as a negative number {#a-slice-bound-of-a-uint64-past-the-largest-int-is-named-as-a-negative-number}

`s[:h]`, `s[h:]`, `s[0:1:h]` and `"abc"[h:]` with `var h uint64 = 1<<63 + 5` panic as in Go, with another text:
`slice bounds out of range [:-9223372036854775803]` where Go says
`slice bounds out of range [:9223372036854775813] with capacity 3`. The same for a `uint` and a `uintptr`. The panic is a
`runtime.Error` in both, and no bound that Go accepts is refused. In a generic function over `S ~[]E` the text of `s[a:]`
and `s[:b]` has a place too many as well, for a bound of any type: `[-3::]` where Go says `[-3:]`.

**Fix.** Convert the module again with a later release. **Workaround.** Do not compare the text; `recover` and a test for
`runtime.Error` work.
<!-- 2026-12-26 (R): from Go's test/fixedbugs (docs/phase4/DATA-fixedbugs-conformance-2026-12-23.md); measured at 41428c7ddc,
     windows/amd64, JIT. 2026-12-27 (P1): cured with golib's SliceBound; row UnsignedSliceBounds. -->

## <a id="a-pointer-made-from-the-number-of-a-slice-reads-zero"></a>With go2cs 1.26.12.2 or earlier, a pointer made from `reflect.Value.Pointer` of a slice or a string does not reach the elements {#a-pointer-made-from-the-number-of-a-slice-reads-zero}

**Symptom.** Go allows the number that `reflect.Value.Pointer` returns to be converted back in the same expression:

```go
v := reflect.ValueOf([]int{1, 2, 3})
p := reflect.NewAt(v.Type().Elem(), unsafe.Pointer(v.Pointer()))
fmt.Println(p.Elem().Int()) // Go prints 1
p.Elem().SetInt(9)          // Go writes the first element
```

Here `p` points to a new zero value: the read gives 0 and the write does not reach the slice, **with no message**. The same holds for a
slice of any element type and for a string. Without `reflect.NewAt`, `*(*int)(unsafe.Pointer(v.Pointer()))` panics with a nil dereference
or a refusal, and so does `unsafe.Pointer(v.Pointer() + unsafe.Sizeof(int(0)))`. The number of a pointer, `reflect.ValueOf(&x).Pointer()`,
and `v.Index(1).UnsafeAddr()` do reach the variable.

**Cause.** The number that `Pointer` returns for a slice or a string was not registered as the place of its first element.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, take the element's own pointer: `reflect.NewAt(v.Type().Elem(), v.Index(0).Addr().UnsafePointer())`. For the bytes of a
string `s`, use `unsafe.StringData(s)`.

Tracked in [#209](https://github.com/ritchiecarroll/go2cs/issues/209).
<!-- 2026-12-27 (J484, COORD 20261227T153150Z; 17 lines of a probe of C3's), measured by P6. go2cs 1.26.12.1 as published, linux-x64,
     go1.26.12: []int, []byte, []float64, []string, a slice of structs with a string, a slice of arrays and a string: 0 or empty, and the
     write lost; the direct conversion and the one with an offset panic. The way round equals go run for int, byte, string and struct.
     2026-12-27 (P6): cured. The number finds the storage while something in the program holds the slice, as Go asks. Row
     ReflectArrayOverSlice, GolibTests SliceNumberGivenBackTests. -->

## <a id="reflect-newat-with-an-array-type-over-a-slices-element-reads-zeros"></a>With go2cs 1.26.12.2 or earlier, `reflect.NewAt` with an array type over a slice's elements reads zeros or panics {#reflect-newat-with-an-array-type-over-a-slices-element-reads-zeros}

**Symptom.** A pointer to a slice's element, read as an array through `reflect.NewAt`, does not view the slice:

```go
s := []int{1, 2, 3}
a := reflect.NewAt(reflect.TypeOf([2]int{}), reflect.ValueOf(s).Index(0).Addr().UnsafePointer()).Elem()
fmt.Println(a.Interface()) // Go prints [1 2]
a.Index(1).SetInt(9)       // Go writes s[1]
```

With 1.26.12.1 this prints `[0 0]` and the write is lost, both **with no message**, for every element type, and so does
`reflect.ValueOf(s).UnsafePointer()` in place of the element's pointer. From 1.26.12.2 on, the slice's own pointer panics with
`go2cs: reflect.NewAt: a pointer to int read as *[?]int`, and so does an element's pointer when the element is a string, a pointer or a struct
that holds one. The pointer of an element that is a number still reads zeros.

`(*[2]string)(reflect.ValueOf(s).UnsafePointer())` over a slice of strings panics too. Without reflect, `(*[2]string)(unsafe.Pointer(&s[0]))`
is right.

**Cause.** An array in go2cs is a view of an array object, and `reflect.NewAt` did not find the slice's storage behind the pointer to an
element.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, convert the slice to an array pointer, as Go allows since 1.17: `(*[2]int)(s)`, or through reflect
`reflect.ValueOf(s).Slice(0, 2).Convert(reflect.TypeFor[*[2]int]())`. Both read and write the slice.

Tracked in [#210](https://github.com/ritchiecarroll/go2cs/issues/210).
<!-- 2026-12-27 (J485, COORD 20261227T153150Z), measured by P6, linux-x64, go1.26.12. go2cs 1.26.12.1 as published: int, byte, string and a
     struct with a string: zeros and a lost write over both pointers; a slice of pointers, a nil dereference. The same program at the tree
     of the release after 1.26.12.2: the panics above; int and byte over the element's pointer, zeros. Convert equals go run in both.
     2026-12-27 (P6): cured, with it the pointer of a [4]int read as a *[2]int through NewAt, which had four elements, and
     whose Set of a [2]string emptied the other two. Row ReflectArrayOverSlice. -->

## <a id="a-constraint-that-has-a-method-and-another-packages-type-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a constraint that has a method and a type of another package does not build {#a-constraint-that-has-a-method-and-another-packages-type-does-not-build}

**Symptom.** A generic type or function whose constraint lists a type of another package, and also has a method, converts, and
its C# build stops with `CS0315`, or with `CS0310` and `CS0311`. For example, with `D32` and `D64` of a package `dec`, each with the
method `Add`, and `type Types interface{ D32 | D64 }` there:

```go
type column[T interface {
	dec.Types
	Add(T) T
}] struct{ values []T }

func (c column[T]) Sum() (sum T) {
	for _, v := range c.values {
		sum = sum.Add(v)
	}
	return
}

func main() {
	fmt.Println(column[dec.D32]{[]dec.D32{1, 2}}.Sum())
}
```

It is the same where the method comes from an interface of the other package, `dec.Number[T]`. The Azure Blob client from v1.8.1 on
is written this way: it imports `github.com/apache/arrow-go`, which lists the types of its package `decimal` so.

**Cause.** In C# a type has to name each interface it meets where it is declared, and `D32` is in a package that is compiled first.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, leave one of the two out of the constraint. With the method alone, declare `type adder[T any] interface{ Add(T) T }` and
write `column[T adder[T]]`. With the types alone, write `column[T dec.Types]`, and keep the method beside the values as a func value,
`dec.D32.Add`.

Tracked in [#202](https://github.com/ritchiecarroll/go2cs/issues/202).
<!-- 2026-12-27 (P6, J466; COORD 20261227T120442Z). go2cs 1.26.12.1 as published, linux-x64, go1.26.12: the program above, CS0315; the
     same with dec.Number[T] in place of the method, CS0310 and CS0311. Both workarounds build and print what go run prints.
     2026-12-27 (P6): cured, each method of the constraint is called through a witness of the type argument (the reference,
     "A constraint with a type term and methods takes its implementer as a type argument"). Row ForeignTermMethodConstraint. -->

## <a id="a-struct-that-embeds-a-pointer-to-a-generic-struct-of-another-packages-type-can-fail-to-build"></a>With go2cs 1.26.12.2 or earlier, a struct that embeds a pointer to a generic struct of another package's type can fail to build {#a-struct-that-embeds-a-pointer-to-a-generic-struct-of-another-packages-type-can-fail-to-build}

**Symptom.** The C# build stops in a generated file, with `CS0117` (`does not contain a definition for 'D32'`) and `CS1525`, for a
struct converted to an interface when it embeds a pointer to a generic struct, one of the type arguments is a type of another
package, and an interface method comes from a struct that the generic one embeds:

```go
type refs struct{ n atomic.Int64 }

func (r *refs) Retain() { r.n.Add(1) }

type base[T any] struct {
	refs
	values []T
}

type D32Builder struct{ *base[dec.D32] }

type retainer interface{ Retain() }

func main() {
	var r retainer = D32Builder{&base[dec.D32]{}}
	r.Retain()
}
```

It takes a method that uses the address of one of its receiver's fields, as `r.n.Add(1)` does.

**Cause.** The generated code cut the name of the generic struct at the last dot, which is inside the type argument.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, declare the method on the outer struct: `func (b D32Builder) Retain() { b.base.Retain() }`. A type argument of your own
package builds too.

Tracked in [#203](https://github.com/ritchiecarroll/go2cs/issues/203).
<!-- 2026-12-27 (P6, J481), found behind J466 in github.com/apache/arrow-go's Decimal128Builder. go2cs 1.26.12.1 as published, linux-x64,
     go1.26.12: the shape above, by value and by pointer, and with two type arguments; both ways round equal go run.
     2026-12-27 (P6): cured in go2cs-gen, the name comes from the type itself. Row EmbeddedGenericPromotion. -->

## <a id="a-method-promoted-from-an-unexported-struct-can-be-missing-in-another-package"></a>With go2cs 1.26.12.2 or earlier, a method promoted from an unexported struct can be missing in another package {#a-method-promoted-from-an-unexported-struct-can-be-missing-in-another-package}

**Symptom.** The C# build stops with `CS1061` or `CS1929` where a package calls a method of another package's exported struct, when the
struct has it from an unexported struct that it embeds, and the method's parameters or results name an unexported type:

```go
package arr

type builder struct{ days []int }

func (b *builder) Append(v int) *builder { b.days = append(b.days, v); return b }

type DayBuilder struct{ *builder }

func NewDayBuilder() DayBuilder { return DayBuilder{&builder{}} }
```

A program that imports `arr` and calls `arr.NewDayBuilder().Append(1)` does not build. It builds where an exported function of `arr`
names the same type, as `func New() *builder` does, and calls inside `arr` are right.

**Cause.** An unexported type is `internal` in C#, and so is a method that names it. go2cs made such a type public where an exported
function, field or method names it, and did not look at the promoted methods.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, in the package that declares the struct, declare the method on it:
`func (d DayBuilder) Append(v int) *builder { return d.builder.Append(v) }`.

Tracked in [#204](https://github.com/ritchiecarroll/go2cs/issues/204).
<!-- 2026-12-27 (P6, J482; COORD 20261227T145713Z), found beside J466. go2cs 1.26.12.1 as published, linux-x64, go1.26.12: the program
     above, CS1061; an embed by value whose method returns the embedded type, CS1061; both beside a type that an exported function
     names, CS1929 for the pointer. The way round equals go run.
     2026-12-27 (P6): cured, the types that a promoted method names are public too. Row PromotedThroughExportedForeignEmbed. -->

## <a id="a-pointer-method-past-an-unexported-pointer-embed-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a pointer method past another package's unexported pointer embed does not build {#a-pointer-method-past-an-unexported-pointer-embed-does-not-build}

**Symptom.** The C# build stops with `CS0122` ("inaccessible due to its protection level") where a package calls a pointer method that another
package's exported struct has from an embedded pointer to an unexported struct, when the method is declared deeper than that struct:

```go
package arr

type Base struct{ n int }

func (b *Base) Add(v int) { b.n += v }

type builder struct{ Base }

type DayBuilder struct{ *builder }

func NewDayBuilder() DayBuilder { return DayBuilder{&builder{}} }
```

A program that imports `arr` and calls `days.Add(1)` on a `DayBuilder` does not build. When the method is declared on `builder` itself the
call builds, except on a value that has no address: `arr.NewDayBuilder().Add(1)` stops with `CS1510` and `m["a"].Add(1)`, for a map
`m`, with `CS0206`. An unexported struct that is embedded by value is right, and so are calls inside `arr`.

**Cause.** go2cs wrote the call through each embedded field, and an unexported field is `internal` in C#.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, in the package that declares the struct, declare the method on it:
`func (d DayBuilder) Add(v int) { d.builder.Add(v) }`.

Tracked in [#211](https://github.com/ritchiecarroll/go2cs/issues/211).
<!-- 2026-12-27 (P6, J486; COORD 20261227T154116Z), found behind J466 in the shape of arrow-go's builders. go2cs 1.26.12.1 as published,
     linux-x64, go1.26.12: the program above, CS0122; the same with a generic unexported struct and with an alias as its embed; the method
     on the pointer embed itself over a call's result, CS1510, and over a map's element, CS0206. The way round equals go run.
     2026-12-27 (P6): cured, the call goes to the forwarder that the outer struct has. A method value and a deferred call past
     such an embed stay refused by name (GO2CS2026). Row PromotedUnexportedEmbedChain. -->

## <a id="a-generic-type-converted-to-one-generic-interface-by-two-choices-of-its-type-parameters-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a generic type converted to one generic interface by two choices of its type parameters does not build {#a-generic-type-converted-to-one-generic-interface-by-two-choices-of-its-type-parameters-does-not-build}

**Symptom.** A package converts a generic type to a generic interface over the type's own parameters, choosing a
different parameter in two places (`func AsA[A, B any](s string) Named[A] { return &pair[A, B]{s} }` and
`func AsB[A, B any](s string) Named[B] { return &pair[A, B]{s} }`), and the converted project fails to build: CS0246
for the pointer adapter `pairжNamed<,>` at both sites, or CS0029 at both sites when the type is converted by value.

**Cause.** go2cs records such a type once, by its definition, with the positions of the parameters the interface
takes, and one record serves every instantiation. Two different choices cannot share one record, so the type is
not recorded and no adapter is generated for it.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Give one of the two conversions a type of its own that forwards the methods the interface needs,
so each type is converted with one choice.

<!-- 2026-12-14, P1 adapter-classes seat, NIT1 fold (P3 verdict 065845Z, COORD 073443Z). The record-neither rule is
     recordGenericInterfaceImplementation in interfaceConversion.go. Measured at the fold tip with a built probe
     (compiled on linux, the converter unit test's program): CS0246 on pairжNamed<,> at main.cs(34,58) and
     other.cs(5,58), CS0029 at main.cs(36,54) and other.cs(7,54); go run prints `a b 1 2 c`. Master fails too and the
     workaround builds, both by reading, not measured: master records no such pair at all. Pinned by
     TestGenericInterfaceRecordWithTwoChoicesRecordsNeither (src/go2cs), which asserts neither pair is recorded and a
     one-choice control keeps its record; a cure turns it red and retires this entry. -->
<!-- 2026-12-27 (C4, claude/c4-fix-fixed-type-as-generic-interface; issue 147): the first choice that the type implements the
     interface at has the class (takesFirstInterfaceChoice), any other takes golib's run-time adapter. The pin is
     TestGenericInterfaceRecordKeepsTheFirstChoice now. Row FixedTypeAsGenericInterface, choices.go. -->

## <a id="a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build"></a>With go2cs 1.26.12.2 or earlier, a few values returned as a generic interface in a generic function do not build {#a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build}

**Symptom.** With `type Option[T any] interface{ Name() string }`, a function generic over `T` can return a value whose
type does not mention `T` as an `Option[T]`. The converted package fails to build (CS0246) when that value is:

- one instantiation of a generic type: `func f[T any]() Option[T] { return Some[int]{3} }`;
- a value of a type that implements the interface for some type arguments only: `return One{}` as a `Getter[K, int]`,
  where `Getter[K, V]` has `Get() V` and `One` has `Get() int`.

A call that gives a literal `nil` to a method of an interface constrained by itself does not build either (CS1503):
`w.Same(nil)`, with `w` an `I[*S]` and `type I[T I[T]] interface{ Same(T) bool }`, in your own package or another. Write
`w.Same((*S)(nil))`.

A type with no type parameters that implements the interface for every `T`, such as `None{}`, converts and runs as in Go.

**Cause.** The C# class that carries the value behind the interface is generic over the interface's type parameters. In
these shapes it would need the parameters of the value's own type, or a fixed argument, as well.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** For the first, embed the value in a struct type of your own and return that:
`type someInt struct{ Some[int] }` and `return someInt{Some[int]{3}}`. For the second, make the type generic over the
argument it fixes, `type One[V any] struct{ v V }`, and return `One[V]{v}` as a `Getter[K, V]`.

Each shape fails at build time; none builds and then runs differently.

<!-- 2026-12-22 (C3, claude/c3-generic-interface-return). Measured on linux/amd64, Release: CS0246 on the record
     `GoImplement<Some<nint>, Option<T>>`, CS0266 at the interface source, CS0246 on `Getter<K, nint>`; the self-constrained
     shape is Go's test/typeparam/issue48306 (CS0246 on the unqualified package name in the record). The workarounds were
     converted and run against go run.
     2026-12-26 (G, 20261226T195738Z; run beside go run at the converter of a6dc9887b8, windows/amd64, go1.26.12): `return n`
     for a Namer of the package, of another package and with more methods than Option, by value and by pointer, is as Go
     now, and so are `var _ a.I[*S] = &S{}`, `w.Same(s)`, `use(s, s)` and `w.(*S) == s`. `w.Same(nil)`: CS1503. -->
<!-- 2026-12-27 (C4, claude/c4-fix-fixed-type-as-generic-interface; issue 147): the value takes the adapter that golib builds for an
     assertion (runtimeAdapter in convertToInterfaceTypeSlot); a literal nil is cast to the pointer type
     (proxiedMethodParameterBox). Row FixedTypeAsGenericInterface. -->

## <a id="method-value-code-pointers-differ"></a>With go2cs 1.26.12.2 or earlier, two method values of one method can report different code pointers {#method-value-code-pointers-differ}

**Symptom.** In Go, every method value of a method, such as `t.M`, runs through one wrapper, so
`reflect.ValueOf(t.M).Pointer()` and `fmt.Sprintf("%p", t.M)` give the same number wherever `t.M` is written and whatever the
receiver. In a converted program two method values of a value-receiver method could report different numbers. So could two
method expressions of an interface type, `opener.Open`, and a pointer-receiver method promoted from an embedded field beside
the field's own. Code that compares func pointers to decide that two func values are the same method could decide differently,
with no error.

**Fix.** Fixed in the release after 1.26.12.2; convert again with it.

**Workaround on 1.26.12.2 or earlier.** Take the func value once, keep it in a variable, and compare or register that variable. In a
program that runs under the JIT, comparing `runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()` works too.
<!-- 2026-12-20: A's read of claude/g-func-pointer-token 157db31efa (NOTE A). 2026-12-22 (i9): MEASURED on windows/amd64, JIT and
     Native AOT alike: false for a.Name and b.Name, Name a value-receiver method, and for opener.Open twice; go1.26.12 prints
     true for both. Under Native AOT the names differed too (main.main.func15 and main.main.func16).
     Cured 2026-12-27 (R, issue 53): the lambda carries Go's wrapper name ([GoWrapper("T.M-fm")]), and golib keys the number
     by it. The promoted pointer method was found then. Row FuncPointerIdentity. -->

## <a id="under-native-aot-json-panics-for-a-type-defined-over-a-struct-with-an-embedded-struct"></a>With the go.* 1.26.12.2 packages or earlier, under Native AOT, decoding JSON can panic for a type defined over a struct with an embedded struct {#under-native-aot-json-panics-for-a-type-defined-over-a-struct-with-an-embedded-struct}

**Symptom.** In a Native AOT executable (`PublishAot`), the usual `UnmarshalJSON` that decodes into a second type panics where
the struct embeds another one. Go and the JIT run it:

```go
type Meta struct{ Source string }

type Event struct {
	Meta
	Name string `json:"name"`
}

func (e *Event) UnmarshalJSON(b []byte) error {
	type Alias Event
	return json.Unmarshal(b, (*Alias)(e))
}
```

The panic is `go2cs: reflect: a pointer to the field Meta of main.Alias needs an accessor generated at run time, which a
Native AOT program cannot do`. A type declared at package level, `type alias Event`, panics in the same way. So does any
other code that takes the address of the embedded field through `reflect`. `MarshalJSON` written this way works.

**Cause.** `reflect` takes a pointer to a field from a table that is generated for each struct type. The table of a type
defined over another struct left out the embedded structs.

**Fix.** Fixed in the release after 1.26.12.2.

**Workaround on these versions.** Write the struct out in the method, with the same fields and tags. Go converts the pointer as before:

```go
func (e *Event) UnmarshalJSON(b []byte) error {
	type plain struct {
		Meta
		Name string `json:"name"`
	}
	return json.Unmarshal(b, (*plain)(e))
}
```

The compiler refuses the conversion when a field is added to one of the two structs and not to the other. Or publish without
Native AOT.

Tracked in [#195](https://github.com/ritchiecarroll/go2cs/issues/195).
<!-- 2026-12-27 (H, J445, issue 195; COORD 20261227T064717Z saw the panic in a native program on win-x64, with 1.26.12.1). Run by H on win-x64 with the
     released converters and packages of 1.26.12.1 and 1.26.11.1, beside go1.26.12: on the JIT, and on the JIT with
     System.Runtime.CompilerServices.RuntimeFeature.IsDynamicCodeSupported set to false, which takes golib's Native AOT
     routes. There the local and the package-level type panic with the message above, and the workaround equals Go, through
     the pointer and through a value (`p := plain(*e)`), and MarshalJSON equals Go. Not run as a native program: the
     workaround. InheritedTypeTemplate.FieldBoxNames left out the embeds.
     Cured by claude/h-j445-embed-field-box; row AotDecodeStructValues, groups 18 and 19, GenTests DefinedTypeOverEmbedTests. -->

## <a id="a-publish-with-a-composite-readytorun-image-leaves-out-the-programs-own-dll"></a>With go2cs 1.26.12.2 or earlier, a publish with a composite ReadyToRun image leaves out the program's own dll {#a-publish-with-a-composite-readytorun-image-leaves-out-the-programs-own-dll}

**Symptom.** With the .NET 11 SDK, `dotnet publish -p:PublishReadyToRunComposite=true` of a converted program reports success,
and the program does not start: `The application to execute does not exist: '...\<program>.dll'`. A single file says `Failed to
locate managed application`. With the .NET 10 SDK the program starts, but its own code is compiled into the image too, which can
make its loops slower ([Tuning](Tuning.md)). A publish without that switch is not affected.

**Fix.** Fixed in the release after 1.26.12.2; convert again with it.

**Workaround on 1.26.12.2 or earlier.** Add `-p:GoReadyToRunUserCode=true`. The program's own code is then compiled ahead of time
too, which can make its loops slower ([Tuning](Tuning.md)).
<!-- Cured 2026-12-27 (R, J457). The project's GoKeepOwnCodeOutOfReadyToRun target excludes the program's assembly. For a
     composite image SDK 11.0.101's CreateReadyToRunImages still takes the main assembly out of ResolvedFileToPublish
     (Microsoft.NET.CrossGen.targets: Remove="@(_ReadyToRunCompileList)", whose one entry is the main assembly); the new target
     GoKeepOwnAssemblyInPublish puts it back when it is gone. SDK 10.0.404 keeps it, and does not read
     PublishReadyToRunExclude for a composite image, so the first target also clears PostprocessAssembly on the excluded files.
     C1 found the difference (NETSDK1152 from the first cure). Guard: the composite arm of
     TestReadyToRunPublishLeavesTheProgramsOwnCodeILOnly, run with both SDKs. -->

## <a id="a-constant-expression-inside-complex-can-differ-from-go"></a>With go2cs 1.26.12.2 or earlier, a constant expression inside `complex(...)` can have a slightly different value from Go {#a-constant-expression-inside-complex-can-differ-from-go}

**Symptom.** Where the parts of a call of `complex` are written as constant expressions, a part can come out other than in Go.
The program builds and says nothing:

```go
var z complex128 = complex(0.1+0.2, 1-.999)
fmt.Println(z) // Go (0.3+0.001i), C# (0.30000000000000004+0.0010000000000000009i)
var s complex64 = complex(0.1*8*0.3, 0)
fmt.Printf("%x\n", math.Float32bits(real(s))) // Go 3e75c28f, C# 3e75c290

var b complex128 = complex(0.1*(6&^2), 0.1*(6|1))
fmt.Println(b) // Go (0.4+0.7i), C# (0.4000000059604645+0.699999988079071i)
var w complex128 = complex((1<<24+1)<<0, (1<<24+1)<<0)
fmt.Println(real(w) == 16777217) // Go true, C# false

var n complex128 = complex(0.0*-(1<<3), 0.0*-8)
fmt.Println(n) // Go (0+0i), C# (-0-0i)
```

A part that is one number, a named constant or a variable is right, and so is a call of `complex` in a `const` declaration.

**Cause.** Go evaluates a constant expression exactly and rounds the result once. go2cs wrote each part as it stands, so C#
computed it step by step and rounded at every step. With a bit operation in a part, or a shifted whole number in both, C# also took
the `complex64` form of `complex`, and a `complex128` then held `float32` values. Go's constants have no negative zero.

**Fix.** Fixed in the release after 1.26.12.2; convert again with it.

**Workaround on 1.26.12.2 or earlier.** Give the parts names, `const re, im = 0.1 + 0.2, 1 - .999`, and write `complex(re, im)`, or declare the whole
value as a constant.
<!-- 2026-12-26 (R, J409, COORD 20261226T233512Z; found by the A reviewer of issue 52). Run on windows/amd64 with the converter and
     library of 41428c7ddc (1.26.12.1) beside go1.26.12: the values above, and the workaround for each of the five equals
     Go. Old: not a change of 1.26.12.1. literalFloatConstFold.go folds a scalar constant expression whose C# steps miss
     Go's value; the arguments of complex did not reach it. Cured 2026-12-27 (R, issue 173): foldedComplexArgument (complexParts.go).
     Row ComplexConstantParts and TestConstantExpressionInComplexIsGosValue hold it. -->

## <a id="a-program-stops-in-goid-get-with-no-implementation-reached-this-compilation"></a>With go2cs 1.26.12.2 or earlier, a program stops in `goid.Get` with `getg: no implementation reached this compilation` {#a-program-stops-in-goid-get-with-no-implementation-reached-this-compilation}

**Symptom.** The program converts and builds, and ends with exit code 2 the first time it asks for a goroutine's number through
`github.com/petermattis/goid`:

```
System.NotImplementedException: getg: no implementation reached this compilation (assembly, cgo, or a linkname whose push did not arrive)
   at go.github.com.petermattis.goid_package.getg()
   at go.github.com.petermattis.goid_package.Get()
```

You may never have imported that module: another one often brings it in. `lazygit` calls it each time it opens its screen, so it
stops there, though `lazygit --version` works. `github.com/sasha-s/go-deadlock` calls it at the first `Lock` of a
`deadlock.Mutex`. `go mod why github.com/petermattis/goid` names the packages that lead to it, and the conversion warns of it
with `GO2CS2012`, naming `goid.getg`.

**Cause.** `goid.Get` reads the number out of the Go runtime's own memory with a few lines of assembly, which go2cs does not
convert. The module also has a way in plain Go, which reads the number from the first line of a stack trace, but it picks
between the two by processor, and no `-tags` setting selects the plain one.

**Fix.** Re-convert with a later go2cs: `Get` takes the plain way. [The next entry](#a-module-whose-assembly-only-the-processor-selects-stops-at-its-first-call)
is the same for other modules. The numbers are Go's, and each call costs a stack trace.

**Workaround on 1.26.12.2.** Let `Get` take the plain way yourself. Copy the module's folder, whose path is the `Dir` that
`go list -m -json github.com/petermattis/goid` prints, into your project as `goid`, and make the copied files writable. In
`goid/goid_go1.5.go` change one line:

```go
func Get() int64 {
	return getSlow() // was: return getg().goid
}
```

Point your module at the copy with `go mod edit -replace github.com/petermattis/goid=./goid`, then convert again. In a project
with a `vendor` folder, change the line in `vendor/github.com/petermattis/goid/goid_go1.5.go` instead; `go mod vendor` undoes
it. The change is valid Go and gives the same numbers there.

Two cases need no copy:

- If `go-deadlock` is the only user, set `deadlock.Opts.Disable = true` before the first lock. Its locks then work as plain ones,
  without its deadlock checks. Do this even with the line above changed: the checks stop again when a goroutine takes a lock
  while it holds another, with `dereference of a managed pointer with no address (*deadlock.eface ...)`, because they read an
  interface's memory in a form go2cs does not follow.
- If your own code uses the number only to tell goroutines apart, give each goroutine a value of its own when you start it, as a
  parameter or in its `context.Context`.

Tracked in [#97](https://github.com/ritchiecarroll/go2cs/issues/97).
<!-- 2026-12-24, lane H (claude/h-known-goid; COORD's order). Measured on windows/amd64, go1.26.12. Probe over goid
     v0.0.0-20261222111400-54e79c568818 and go-deadlock v0.3.9, converted at 77188116e5: unchanged, goid.Get and
     deadlock.Mutex.Lock each end with the text above, exit 2; with the one line changed through a replace directive, 50 goroutines
     have 50 numbers, each equal to the one in the goroutine's own runtime.Stack and to a second read, the main goroutine 1, all as
     in go run, and the lock works. With Opts.Disable, unchanged goid, 100 goroutines over a Mutex and an RWMutex end as in Go.
     go-deadlock's build tag deadlock_disable is no way round: deadlock.Mutex still reaches goid.Get. Its checks: ptrFromInterface
     (beforeafter_go124.go:17-23) views an interface through struct{ _ uintptr; data unsafe.Pointer }. go2cs follows that view with
     an unsafe.Pointer in the first field and refuses it with a uintptr there, blank or named, local type or not; 1.26.11.1 refuses
     all four. Met in lazygit's integration tests, which run it in debug mode. lazygit v0.67.0 (goid
     v0.0.0-20250813065127-a731cc31b4fe), converted at 5a6af47cd0, stops in gocui.NewGui (gocui/gui.go:363) in a real terminal;
     its go-deadlock is switched off outside debug mode. 1.26.11.1 gives the same GO2CS2012 warning for goid.getg; the probe was not
     run there, for go-deadlock does not build with it (CS0120). -->

## <a id="a-module-whose-assembly-only-the-processor-selects-stops-at-its-first-call"></a>With go2cs 1.26.12.2 or earlier, a module whose assembly only the processor selects stops at its first call {#a-module-whose-assembly-only-the-processor-selects-stops-at-its-first-call}

**Symptom.** The conversion warns with `GO2CS2012` that functions of a module have no Go body, the program builds, and it ends with
`NotImplementedException` and `no implementation reached this compilation` as soon as one of them is called. In fzf and
wazero that is while the program starts, in `github.com/dchest/siphash` at the first hash.

**Cause.** The functions are written in assembly, which go2cs does not convert. The module has them in Go too, in a file for
the processors it has no assembly for (`//go:build !amd64`), and no `-tags` setting selects that file.

**Fix.** Re-convert with a later go2cs, which takes the module's Go files for other processors
([Build tags for a module](ConvertingAModule.md#build-tags-for-a-module)).

**Workaround on 1.26.12.2.** Copy the module's folder, whose path is the `Dir` that `go list -m -json <module>` prints, into your
project and make the files writable. In the copy, delete the `.s` files and the Go files that declare the functions without a
body, and delete the `//go:build` and `// +build` lines of the Go files that have the bodies: for siphash, delete `blocks_asm.go`,
`hash_asm.go` and `hash_arm.go`, and the lines in `blocks.go`, `hash.go` and `hash128.go`. Point your module at the copy with
`go mod edit -replace <module>=./<folder>`, check it with `go build ./...`, and convert again.
<!-- 2026-12-26 (P1, claude/p1-jan-wazero-cpuid; J253). Measured on linux/amd64 beside go1.26.12, base a6dc9887b8: siphash v1.2.3
     throws at its first hash, wazero v1.8.0 and fzf v0.76.0's src/algo in their init. With the branch these equal Go:
     siphash (its own 8 tests too, -recurse -tests), wazero (runtime.NewRuntime, a module's function called), fzf's algo and
     util beside ristretto's z/simd and lukechampine.com/blake3, petermattis/goid, zeebo/xxh3. gmsm v0.45.7 and decred's
     blake256 v1.1.0 equal Go at the base already, by `purego`. The workaround was run on the base with siphash. Held by
     portableFiles_test.go and TestAsmCpuInstructionForwards. -->

## <a id="a-program-that-imports-runtime-cgo-and-has-no-c-code-does-not-restore"></a>With go2cs 1.26.12.2 or earlier, a program that imports `runtime/cgo` and has no C code does not restore {#a-program-that-imports-runtime-cgo-and-has-no-c-code-does-not-restore}

**Symptom.** A Go program without `import "C"` uses `cgo.NewHandle` to pass a Go value as a number. It converts, and `dotnet build`
stops with `error NU1101: Unable to find package go.runtime.cgo`. A blank import, `import _ "runtime/cgo"`, does the same.

**Cause.** The standard library is converted without cgo, and `go list std` leaves `runtime/cgo` out there, so there was no such
package. Where the program has C code, go2cs says so itself and refuses it with `GO2CS2001`
([Limitations](Limitations.md#cgo)); without C code it did not check.

**Fix.** Fixed in the release after 1.26.12.2, which has the package `go.runtime.cgo` with `cgo.Handle`. A program with C code is still
refused with `GO2CS2001`.

**Workaround on 1.26.12.2 or earlier.** Remove a blank import. In place of a `cgo.Handle`, keep the values in a table of your own:

```go
var (
	handles sync.Map
	last    atomic.Uintptr
)

func newHandle(v any) uintptr { h := last.Add(1); handles.Store(h, v); return h }
func value(h uintptr) any     { v, _ := handles.Load(h); return v }
func deleteHandle(h uintptr)  { handles.Delete(h) }
```
<!-- 2026-12-25 (C3, on COORD's word). Measured on linux/amd64 with the packages of 90b6bccf64: NewHandle, NewHandle beside an import
     of runtime, and the blank import, NU1101 each; the same with 1.26.11.1 (NewHandle). With import "C", GO2CS2001 with -cgo. The table was
     run beside Go. From a source tree (-go2cspath) the build fails too, CS0246 at `using cgo = runtime.cgo_package;`. 2026-12-26 (P6, issue 137): `-stdlib` converts
     runtime/cgo with handle.go alone (stdLibPartialPackages). Guard: behavioral test RuntimeCgoHandle. -->

## <a id="sha-256-and-sha-512-take-twice-the-time"></a>With the go.* 1.26.12.1 or 1.26.12.2 packages, SHA-256 and SHA-512 take twice the time {#sha-256-and-sha-512-take-twice-the-time}

Those two releases need about twice the time of 1.26.11.1 for `crypto/sha256` and `crypto/sha512`, a quarter more for
`crypto/sha1` and a fifth more for `crypto/sha3`. What hashes a lot is slower with them: TLS, git, container images, checksums of
files. The results are right.

**Cause.** In `math/bits`, a rotation computes `n - 1` from the constant `const n = 64`. Those releases compute arithmetic on untyped
constants in 128 bits, for constants above the largest `int64`, and they did so for every constant.

**Fixed in the release after 1.26.12.2.** Take its `go.*` packages. Constants that fit in 64 bits are computed in 64 bits again.

**Workaround on 1.26.12.1 or 1.26.12.2.** There is none for the hashes of the library. In a hot loop of your own, give the constant
a type: `const n uint = 64`.
<!-- 2026-12-28 (P6, J503): 64 KB on linux/amd64, microseconds with 1.26.11.1, before the cure and with it:
     SHA-256 698, 1306, 692; SHA-512 411, 828, 412; SHA-1 552, 699, 550; SHA-3 488, 588, 497.
     36 other loops of the library (ciphers, math/bits, rand, compress, image, encoding, strconv, math, big) read the same before
     and with the cure. Cause: golib UntypedInt's operators through Int128 since 2026-12-22. Guard of the values:
     UntypedIntUnsignedArithmeticTests.EveryOperatorAgreesWithBigIntegerOnBothSidesOfEachBorder. -->

## <a id="a-write-through-the-address-of-a-func-literals-pointer-parameter-is-lost"></a>With go2cs 1.26.12.2 or earlier, a write through the address of a function literal's pointer parameter is lost {#a-write-through-the-address-of-a-func-literals-pointer-parameter-is-lost}

**Symptom.** In a function literal with a pointer parameter `p`, a pointer stored through `&p` does not change `p`. **Nothing
reports it.** For the program below Go prints `2`, and those versions print `1`:

```go
type node struct {
	v    int
	next *node
}

func main() {
	skip := func(head *node, v int) *node {
		for pp := &head; *pp != nil && (*pp).v == v; {
			*pp = (*pp).next
		}
		return head
	}
	fmt.Println(skip(&node{1, &node{v: 2}}, 1).v)
}
```

It is the same when a function that the literal calls writes through `&p`, as `json.Unmarshal(data, &p)` does for a nil `p`. A
declared function or method, a parameter that is not a pointer, and the address of a field, `&p.next`, are right.

**Cause.** `&p` made a pointer to a copy of the parameter there.

**Fix.** Fixed in the release after 1.26.12.2; convert again with it.

**Workaround on 1.26.12.2 or earlier.** Take the address of a local variable: `first := head`, then `&first`, and use `first` from there on.
<!-- 2026-12-27 (P6, J460; COORD 20261227T103609Z). The same with 1.26.11.1 and 1.26.12.1, run on linux-x64 beside go run of the same Go
     release (1.26.11.1 with the released converter and packages): stored in the literal, by a function it calls, by a literal inside it,
     through unsafe, in a package variable's literal, and in a literal called at once, deferred or started by go: each lost. The
     workaround equals Go. addressTakenPointerParams boxed such a parameter of a declaration only.
     Cured the same day (P6, claude/p6-j460-literal-pointer-param): the literal declares a variable for it at entry, as a declaration
     does. Row PointerParamAddressOf (literals.go), red before. -->

Tracked in [#197](https://github.com/ritchiecarroll/go2cs/issues/197).

## <a id="reflects-slice-and-bytes-of-an-array-over-part-of-a-buffer-return-a-copy"></a>With go2cs 1.26.12.2 or earlier, `reflect.Value.Slice` of an array over part of a buffer returns a copy {#reflects-slice-and-bytes-of-an-array-over-part-of-a-buffer-return-a-copy}

**Symptom.** A write through `Slice` or `Bytes` of a `reflect.Value` does not reach the buffer, when the value is an array that a pointer
conversion laid over part of a slice or of a larger array. **Nothing reports it.** For the program below Go prints `7`, and those
versions print `0`:

```go
func main() {
	buf := make([]byte, 64)
	v := reflect.ValueOf((*[8]byte)(buf[40:])).Elem()
	v.Slice(2, 5).Index(0).SetUint(7)
	fmt.Println(buf[42])
}
```

It is the same with `(*[8]byte)(unsafe.Pointer(&buf[40]))`, with `&buf[0]`, and with other element types. Reading is right, and so are
`v.Index(2).SetUint(7)`, `v.Set`, `reflect.Copy`, an array that covers the whole buffer, an element of an array of arrays, and the same code
without `reflect`.

**Fix.** Fixed in the release after 1.26.12.2; build with its packages.

**Workaround on 1.26.12.2 or earlier.** Give `reflect` a slice, not the array: `reflect.ValueOf(buf[40:48]).Slice(2, 5)`.
<!-- 2026-12-27 (J462, found by the A reviewer; P6's program, COORD 20261227T104952Z). The same with 1.26.11.1 and 1.26.12.1, run on
     linux-x64 beside go run of the same Go release (1.26.11.1 with the released converter and packages): 17 forms, 8 of them lost.
     Cured the same day (P6, claude/p6-j462-array-window-slice): golib's slice of an array copied an array that is a window over a longer
     backing, and now shares it. Row SliceToArrayPointerAlias (reflected.go), red before; GolibTests ArrayWindowSliceTests. -->

Tracked in [#198](https://github.com/ritchiecarroll/go2cs/issues/198).

## <a id="a-method-that-names-its-receivers-type-parameters-otherwise-than-the-type"></a>With go2cs 1.26.12.2 or earlier, a method that names its receiver's type parameters otherwise than the type does may not build {#a-method-that-names-its-receivers-type-parameters-otherwise-than-the-type}

**Symptom.** A build error CS0246 for the method's name of the type parameter, beside CS0314, in a generic type whose constraint has
a method that takes the type parameter:

```go
type Adder[T any] interface{ Add(T) T }

type List[V Adder[V]] struct{ v []V }

func (l *List[W]) First() W { return sum(l.v[0], l.v[0]) } // sum[T Adder[T]](a, b T) T
```

The type is declared over `V`, the method calls it `W`, and the method hands a `W` to another generic function or type with that
constraint.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it.

**Workaround.** Use the type's own names in the method: `func (l *List[V]) First() V`.
<!-- 2026-12-27 (P2, with the seat of issue 143), found while building the programs of the entry on unions. Read at dd25611c55,
     linux/amd64: List as above and a Keyed[K, V] whose method calls them X and Y, CS0246 for W and Y. shapeWitnessForwards gives
     each forward the declared type parameter of a method's own copy. Pin: TestShapeWitnessRenamedReceiverTypeParams; behavioral
     row EqualInlineConstraints. -->

## <a id="a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build"></a>With go2cs 1.26.12.2 or earlier, a few calls that give another package's generic a value type do not build {#a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build}

A generic function with a method constraint takes a func type, or a value type of another package, as its type
argument (`lib.Describe(time.Second)` against `func Describe[S fmt.Stringer](s S) string`). Some calls fail to
build with CS0315 or CS0311, where the generic function is in another package. These are the known forms, each where the body
also calls a method of the constraint:

- Its signature puts the type parameter inside a func type: `func each[S fmt.Stringer](f func(S), s S)`.
- Up to go2cs 1.26.12.2, its body gives another generic a type built from the type parameter: `slices.Contains(ks, k)` or
  `slices.Index(ks, k)` with `ks` a `[]K`.
- Its body takes a method expression from the type parameter: `f := K.String`.
- Its body has a type switch with the type parameter as a case: `switch v.(type) { case K: }`.
- Its body calls a helper of a third package that declares a zero value of the type parameter: `util.Zero[K]()`.

In any package, a constraint with a type term beside its method does not take another package's value type. With
`type StringerInt interface{ ~int64; String() string }` and `func Tag[T StringerInt](x T) string` in `lib`,
`lib.Tag(time.Duration(3))` fails to build with CS0535 in generated code.

An argument of an interface type that has the constraint's methods, but does not lead to it by name in C#, fails to build
with CS0311 where another package's generic has `comparable` beside the method: `lib.C(st, st)`, `st` a `fmt.Stringer`,
against `func C[T interface { comparable; String() string }](a, b T) bool`.

A struct that has the method from an interface it embeds, `type named struct{ fmt.Stringer }`, builds as the type argument and
panics at the call where the function has the forms above: `has no method String in its generated method set`.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages. An exported function of one of these forms
has one C# type parameter more than before, so C# code that names its type arguments names one more.

**Workaround.** Name the constraint as the type argument, `lib.Describe[fmt.Stringer](time.Second)`, where the function
only calls the methods. Otherwise, give the function a type of your own package: `type seconds time.Duration` with a
`String` method satisfies the clause.

Tracked in [#143](https://github.com/ritchiecarroll/go2cs/issues/143).
<!-- 2026-12-22 (P2, seat claude/p2-value-constraint-proxy, COORD 20261222T003228Z finding 1). The rest of the family is
     fixed: see "With go2cs 1.26.11.1 or earlier, a func type or another package's value type under a method constraint
     does not build" below. The callee was compiled with `where S : fmt.Stringer`, so a caller cannot add a witness; the
     interface instantiation is used only where the body cannot tell S from the interface (foreignValueBodyAgrees,
     src/go2cs/foreignGenericValueCall.go). Pin: TestForeignValueConstraintWitness.
     The same day (P1, seat claude/p1-generic-constraint-forms): a body that observes a zero value, an assertion to S or a
     named result, and a signature with S in a map, a pointer or a channel, take a shape witness now, so they build.
     The same day (P2, seat claude/p2-xpkg-value-types, COORD 20261222T160347Z): a type parameter named in a func literal,
     as a map key, in a slice that starts empty or as a type argument, and comparable beside a method, build (row
     ForeignValueConstraintBody). The Tag program is COORD's B4; `type wait time.Duration` with a `String` method was
     built for it and compared with Go.
     The same day (P1, claude/p1-value-slice): a body that makes a []S, a map or a channel of S, or converts what holds S to
     an interface, itself or through another generic, takes the witness too, and the generic as a value renders a func value
     that makes the call. Row ForeignValueSlice.
     The same day (P1, the A reviewer's NIT 3 at 29d2c7bb15): the four body forms are named here. Each was built alone on
     linux, `type Keyed interface { comparable; String() string }` against time.Duration: CS0315 at the call. With
     `type seconds time.Duration` and a `String` method in the program all four build and equal Go. Pin: the same test.
     The same day (P2, claude/p2-param-handoff-entry, COORD 20261222T230708Z): the two hand-offs of a type parameter, P3's
     note of 230103Z. Built on linux at 7cc3e2bd64, each form with its error, each way round it compared with Go.
     2026-12-23 (P2, claude/p2-param-handoff, COORD 20261223T013733Z): both build, and so does an interface argument whose
     C# type does not name the constraint; the paragraph is out. Row ForeignValueTypeConstraint (lib/hand, middle.go).
     A Text given a pointer stays refused by name, GO2CS2005 (P1, 6c4e43450c, beside go run).
     The same day, P3's read of that seat (20261223T043450Z, points 4 and 5): the two interface arguments above, built on
     linux with P2's converter, and both ways round the second one compared with Go.
     2026-12-26 (G, 20261226T195738Z; beside go run at the converter of a6dc9887b8, windows/amd64, go1.26.12): without a call of
     a method of the constraint the first two forms build; the other forms call one by themselves (`util.Zero` was not run).
     With the call: CS0315; `lib.C(st, st)`: CS0311.
     2026-12-27 (P2, the seat of issue 143): each form builds and prints what go run prints. A function whose signature or body
     can tell its type parameter from the interface takes a shape witness from its own declaration (the selection in
     src/go2cs/shapeWitness.go), an interface satisfies comparable (types.Satisfies), and golib finds a method that a struct has
     from an embedded interface (GoReflect.GoMethodFuncNamed). Rows ForeignValueConstraintBody (forms.go) and
     TermMethodForeignType. -->

## <a id="a-constraint-with-a-union-and-a-method-that-takes-the-type-parameter"></a>With go2cs 1.26.12.2 or earlier, a constraint that has a union of unlike types and a method that takes the type parameter does not build {#a-constraint-with-a-union-and-a-method-that-takes-the-type-parameter}

**Symptom.** With two types of unlike underlying types, `type Small int32` and `type Wide struct{ hi, lo int64 }`, each with a method
`Add` of its own type, these do not build:

- `type Num[T any] interface { Small | Wide; Add(T) T }` and `func sum[T Num[T]](a, b T) T { return a.Add(b) }`: CS1929 at the
  call of `Add`. Written in place, `[T interface{ Small | Wide; Add(T) T }]`, a function builds, and a generic struct with that
  constraint does not where a function with the same one uses it: CS0314 or CS0315.
- The union in one interface and the method in another that is generic over it, `type Kinds interface{ Small | Wide }` and
  `type Num[T Kinds] interface{ Add(T) T }`, and both in one constraint, `[T interface{ Num[T]; Kinds }]`: CS0310.

`github.com/apache/arrow-go/v18` writes its decimal arrays in this way, so its package `arrow/array` does not build. A union of types
with `~`, such as `~int32 | ~int64`, builds with such a method, and so does the union with a method that does not name the type
parameter, such as `Name() string`.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.

**Workaround.** Leave the union out of the constraint and keep the methods: `type Num[T any] interface{ Add(T) T }`. Every type
argument that has the methods is then accepted. For arrow-go there is none.
<!-- 2026-12-27 (P2, J426), found while converting the Azure Blob client v1.8.4 for issue 155, whose module list has arrow-go
     v18.7.0. Each form was converted with the published 1.26.12.1 and built on linux/amd64: the generic interface with the union (a
     function, and the methods of a generic struct), the constraint in place on a function and on a struct, the two interfaces in
     one package and in two, and the forms that build. With the workaround a generic struct over an int32, an int64 and a
     struct prints what go run at 1.26.12 prints.
     The same day (P2, with the seat of issue 143): cured. Two inline constraints that Go reads as one type share one lift
     (src/go2cs/equalInlineConstraints.go), and a union whose terms share no surface leaves its methods in the clause. Rows
     EqualInlineConstraints and TermMethodForeignType. -->

## <a id="a-constraint-with-a-method-and-a-type-term-does-not-compile"></a>With go2cs 1.26.12.2 or earlier, a constraint with a method and a type term may not compile {#a-constraint-with-a-method-and-a-type-term-does-not-compile}

**Symptom.** With go2cs 1.26.11.1 or earlier, a converted package fails to build (CS0305, CS0246, CS0535 in generated
files) when a generic function or type is constrained by an interface that lists both a method and a non-pointer type term, such as
`interface{ ~string; String() string }` or `interface{ ~int; String() string }`, and is instantiated with a defined
type that has the method (`type Mode string` with `func (m Mode) String() string`).

**Cause.** go2cs turns such a constraint into a generic C# interface that takes the type argument as a parameter. The
record that says `Mode` implements it, and the implementation go2cs-gen generates from that record, are written
without that parameter, so neither compiles. A constraint with a method and no type term, or a type term and no
method, converts and runs as in Go.

**Fixed in go2cs 1.26.12.1**: the record names the interface with its type argument, in the named and the inline
spelling, and a constraint generic itself (a method naming the type parameter) is named without a second type
argument, recorded per type argument and checked with its term's operators; a string, string-or-bytes, slice or map term keeps the surface it has
without methods beside the method interface; and go2cs-gen writes no pointer proxy for such a constraint, so both examples above convert, compile and
run as in Go. The record is
written for every instantiation, however the type parameter is bound, by the package that instantiates; and a
package that declares such a constraint, exported or not, records each of its own types that satisfies it, so an
importer can bind that type too (`lib.Join([]lib.Level{1, 2})`).
go2cs 1.26.11.1 still has the issue; with that release, use the
workaround below.

**In go2cs 1.26.12.1 and 1.26.12.2**, a type of another package with the method does not build (CS0535):
`func hours[T interface{ ~int64; String() string }](v T)` called as `hours(3 * time.Second)`, or with the constraint spelled
`interface{ ~int64; fmt.Stringer }`. With those releases, declare a type of your own over it with the method, or drop one half of
the constraint. Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.
An exported function that calls a method of such a constraint, and an exported generic type with one, have one C# type parameter
more than before.
<!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy, COORD 20261221T203511Z: 1.26.12.1 ships from master). Removed an
     "Amended 2026-12-10" paragraph: it limited the fix "in 1.26.11.2" to a type parameter bound from an argument of
     its own type, with CS0315 for any other binding, and named the rest "fixed on the master branch for the next
     release". 1.26.11.2 never shipped, and both halves of the fix are in 1.26.12.1, so no release has the half-fixed
     state. Its workaround (one more direct call) applied to that state alone. Run on 2026-12-21 against the published
     go2cs 1.26.11.1 (the tag's converter, the go.* 1.26.11.1 packages, linux): `interface{ ~string; String() string }`
     bound by `show(Mode("a"))` fails with CS0246, CS0305 and CS0535, as the symptom says. -->
<!-- 2026-12-10, P1 (seat TERMMETHOD-INDIRECT-BINDING, COORD 20261210T025129Z, found by the AOT reach batch at
     85f14bbaf4). The record was minted only by convertToInterfaceType from the argument whose parameter type is T
     (convExprList.go); the instantiation hook recordValueConstraintImplementation returned early for a term.
     The cure walks go/types' Info.Instances per file (src/go2cs/implementerConstraintInstances.go). Row
     TermMethodIndirectBinding (15 named types, one per route, CS0315 at 85f14bbaf4; kInt direct, mInt and qInt
     direct-plus-indirect are controls); converter pin TestImplementerConstraintRecordedForEveryInstantiation
     (made red once by removing the walk's call). P3's review of db7fd466cd (finding 1): a type declared beside the
     constraint and bound only from an importer was recorded in the importer, which cannot implement it; the
     declaring package now records it (samePackageImplements.go, recordSamePackageImplementerConstraints). Row arm
     lib.Mark; pin TestImplementerConstraintRecordedByTheDeclaringPackage (made red once the same way). P3's review
     of 2fc0ac5448: the declaring package gathered only EXPORTED constraints, though an importer binds an unexported
     one through an exported generic function; row arm lib.Tally, the pin's U arm (each red once). -->

**Workaround.** Keep the type term in the constraint and pass the method as a function value:
`func show[T ~int](t T, str func(T) string)`, called as `show(l, Level.String)` for a `type Level int`. Or constrain on
the method alone (`fmt.Stringer`) where the body does not need the type term. A `~string` term needs the second form:
in 1.26.11.1 it does not compile without the method either (CS0315).
<!-- 2026-12-21, P6: both forms converted, built and run with the published 1.26.11.1 on linux, output equal to go run.
     The example read `func show[T ~string](t T, str func(T) string)` with `Mode.String`, which fails there with CS0315
     (no boxing conversion from Mode to ISlice<byte>). -->

An alias of the constraint used as a constraint (`type S2 = Stringer`, `[T S2]`) converts, compiles and runs as in
Go in go2cs 1.26.12.1: see [a constraint written through an alias](#with-go2cs-126111-or-earlier-a-constraint-written-through-an-alias-of-comparable-does-not-compile).
<!-- 2026-12-17 (P1, NOTE1): retired from Still open. A probe of `type S2 = Stringer` and `type N2 = Number` as
     constraints, built for linux and run, prints Go's `mode a mode b 5 3.5`; TestApproxConstraintOpenShapesPinned
     pins the cured form and is red at 6726efdc13. -->

**In go2cs 1.26.12.1 and 1.26.12.2**, a type parameter passed from one generic function to another where both spell the same
inline constraint and its method names another type parameter (`[K comparable, T interface{ ~[2]int; Key() K }]` on both, the outer
one calling `inner[K](v)`) does not compile (CS0314), with or without the type term. With those releases, take the method as a
function value rather than naming it in the constraint: `func inner[K comparable, T ~[2]int](v T, key func(T) K) K`, or `T any`
where there is no type term, called as `inner(v, Pair.Key)`. Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.

Fixed in go2cs 1.26.12.1:

- a named generic constraint given another type parameter nested inside a type (`[K any, T into[[]K]]`, called as
  `nested(Many{2}, []int{1})`), which did not compile (CS0315);
- a pointer type argument under a constraint naming another type parameter (`func ptr[K any, T into[K]](v T, k K) K`,
  called as `ptr(&Box{7}, 1)` with a pointer-receiver `Into`), which did not compile (CS0311);
- a pointer type argument under an instantiated generic interface (`func tpRecv2[S TSink[any]](s S, item any)`,
  called as `tpRecv2(si, 1)` with `si` a `*sinkImpl`), which did not compile (CS0311).

In go2cs 1.26.11.1 and earlier, take the method as a function value (`func nested[K, T any](v T, k K, into func(T, K) K) K`),
or for the last shape pass an interface value (`var ts TSink[any] = si`, then `tpRecv2(ts, 2)`). See
[the reference](ConversionStrategies-Reference/generic-constraints.md#a-pointer-under-a-generic-in-place-or-another-packages-constraint-takes-the-proxy-too).

Tracked in [#143](https://github.com/ritchiecarroll/go2cs/issues/143).

<!-- 2026-11-30 (C1, CS0315 seat, COORD ruling 20:32Z (ii)): found beside the ~string fix and kept out of it. Probe:
     ApproxStringMethodConstraint at claude/c1-approx-string-method-constraint (773d5f7f30); solution-build at that probe
     read 21 errors in the family. Census (go/types, a constraint with methods and a non-pointer type term, instantiated):
     none in the standard library on windows, linux or darwin amd64, and none in the nine nugetgo modules. Seat post-.5. -->
<!-- 2026-12-02 (P6, P3 EARLY READ 095549Z FOUND 2, COORD 104133Z: fold if small, else a Known issue with a pin). Measured on
     claude/p6-union-method-constraint: `return innerK<K, T>(v);` under `where T : outerK_T<K>` against `where T : innerK_T<K>`,
     CS0314; the methods-only spelling reads the same lifts (P3 105808Z NIT, probe pi, at master too). A cure shares a capturing lift by text and captured parameters by
     position, which reaches lift publication across packages, so it is not folded. Pin:
     TestForwardedInlineLiftNamingAnotherParameterPinned (src/go2cs/approxStringMethodConstraintPin_test.go).
     2026-12-27 (P2, the seat of issue 143): both open parts are cured. The two lifts are one interface
     (src/go2cs/equalInlineConstraints.go; the pin is now TestForwardedInlineLiftNamingAnotherParameter), and a constraint with a
     term and a method takes a shape witness where another package's value type can reach it. Rows EqualInlineConstraints and
     TermMethodForeignType. -->
<!-- 2026-12-02 (C2, COORD train-22 follow-up for P6's claude/p6-generic-constraint-record 7161aeefe1). The nested
     sibling is P3's NIT on that seat (the generic-constraints.md paragraph names it; P6's census found none in the
     standard library); the pointer argument is P3's FOUND 2 (probe pn), at master and at 7161aeefe1. Measured by C2 on a
     throwaway probe at 7161aeefe1: Go prints `[1 2]` and `8`; the emission is `where T : into<slice<K>>` with
     `nested(new Many(...), slice<nint>([1]))`, and `ptr<nint, ж<Box>>(Ꮡ(new Box(7)), 1)` under `where T : into<K>`,
     with no record for `Many` or `Box`; the base converter cd88f320ed writes the same. Workarounds measured on a second
     throwaway probe at 7161aeefe1 (built for linux, run): `bare(Many{2}, []int{1})` with `[K any, T into[K]]`,
     `viaFunc(Many{2}, []int{1}, Many.Into)`, `viaFunc(&Box{7}, 1, (*Box).Into)` and `bare(ValBox{7}, 1)` print
     `[1 2]`, `[1 2]`, `8`, `8`, as Go does. Pin:
     TestSiblingConstraintOpenShapesPinned (src/go2cs/approxStringMethodConstraintPin_test.go).
     2026-12-22 (P1, pair F): both cured; the pin is now TestSiblingConstraintNestedAndPointerArguments, and the row is
     GenericConstraintProxy. -->
<!-- 2026-12-16 (P2, the GO2CS0005 seat's owed probe; COORD 082307Z item 3: census, then a Known issue with a pin if 0).
     Probe arm on the GenericInterfaceAnyLiteral row at 94db49e78d: `tpRecv2(si)` CS0311 at main.cs(91,5); with an
     interface value the row builds and its output matches Go. Census (go/types, a pointer-to-named type argument at
     a type parameter whose constraint is, or embeds, an instantiated generic interface with methods and names no
     other type parameter; tests included): standard library 0 on windows, linux and darwin amd64 (969, 972, 970
     packages); target atlas top 100 0 (100 of 100 modules loaded, 75,368 package loads, 41 with errors). Positive
     control 3 of 3. P3's read of the seat (094215Z): a value-receiver method, an explicit instantiation and
     `TSink[int]` fail the same way, and the workaround builds and prints Go's lines at master when the generic body
     passes a parameter; with a string literal in the instantiated interface's `any` slot it is GO2CS0005 at master,
     which the GO2CS0005 seat cures (its row arm at 94db49e78d is where the literal form was measured). Pin:
     TestClosedGenericConstraintPointerArgumentPinned.
     2026-12-22 (P1, pair F): cured; the pin is now TestClosedGenericConstraintPointerArgument
     (src/go2cs/closedGenericConstraintPointer_test.go). -->

## <a id="golang-set-v2-and-the-mapof-of-xsync-v3-do-not-work"></a>With go2cs 1.26.12.2 or earlier, golang-set/v2 does not build, and the `MapOf` of xsync/v3 panics, so `bun` does too {#golang-set-v2-and-the-mapof-of-xsync-v3-do-not-work}

**Symptom.**

- `github.com/deckarep/golang-set/v2` stops the C# build with `GO2CS0003`, at its two methods `Iter`, each of which returns a
  one-way channel. So does any package in which two generic types have a method of one name that returns such a channel.
- The `MapOf` of `github.com/puzpuzpuz/xsync/v3` panics at its first use with a `dereference of a managed pointer with no
  address`. `github.com/uptrace/bun` keeps its tables in one, so it panics at its first model query.
- `bun` also stops the build with `CS0311`, in its package `migrate`.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.

**Workaround.** Version 1 of golang-set, `github.com/deckarep/golang-set`, builds and runs. A `sync.Map` or a `map`
under a `sync.RWMutex` takes the place of a `MapOf` of your own. For bun there is none.

**What stays different.** A `MapOf` whose key type is an array, `MapOf[[3]string, V]`, panics by name when it is made
([why](#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array)).

Tracked in [#155](https://github.com/ritchiecarroll/go2cs/issues/155).
<!-- 2026-12-26 (P2, issue 155, draft 112). golang-set: the generator took the method bodies of two generic receivers
     (Iter⁔) for one key, since only the methods themselves are extension methods; GenTests ChanDirSigGeneratorTests and the row
     GenericReceiversSameMethod. xsync: an interface header whose Type word is a uintptr (InterfaceHeaderBoxTests) and a forward for
     runtime.typehash (RuntimeLinknamePull). Read on linux/amd64 beside go1.26.12: a program over MapOf with 19 key types,
     and one over bun v1.3.0 with its Postgres dialect and migrate, print what go run prints. CS0311 in migrate was gone on
     5540164f97 already. -->

## <a id="the-first-word-of-a-struct-read-as-an-unsafe-pointer-is-its-address"></a>With go2cs 1.26.12.2 or earlier, the first word of a struct or an array read as an `unsafe.Pointer` is its address {#the-first-word-of-a-struct-read-as-an-unsafe-pointer-is-its-address}

**Symptom.** `*(*unsafe.Pointer)(unsafe.Pointer(&s))`, where `s` is a struct or an array, answers the address of `s` instead of
the pointer, the map or the number that `s` begins with. There is **no message**: the program compares or keeps a wrong
pointer, and panics only when it reads through it. The same load through a variable or a parameter of type `unsafe.Pointer` is
right.

**Cause.** go2cs wrote the load in one expression as the address of the variable, which is right for no source of these types.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.

**Workaround.** Name the field: `*(*unsafe.Pointer)(unsafe.Pointer(&s.P))`, or `unsafe.Pointer(s.P)`.

Tracked in [#177](https://github.com/ritchiecarroll/go2cs/issues/177).
<!-- 2026-12-27 (P2), found while writing the behavioral row UnsafeWordHeaders for issue 155. Read with 1.26.12.1, linux/amd64: a
     struct of a pointer, of a pointer and an int, a struct in a struct, a [2]*int, a struct of a map and one of an int, all wrong. The
     case is in 1.26.11.1's converter as well. convCallExpr.go, reinterpretManagedEmission. A struct that begins with a number and
     holds a pointer further on panics by name now, as the load through a parameter does. -->

## <a id="a-slice-type-parameter-indexed-by-a-wide-integer-or-put-in-a-literal"></a>With go2cs 1.26.12.2 or earlier, in a generic function over `S ~[]E`, an index of a wide or unsigned type, or the slice in a literal, does not build {#a-slice-type-parameter-indexed-by-a-wide-integer-or-put-in-a-literal}

**Symptom.** Two uses of a value whose type is a type parameter such as `S ~[]E` do not build. 1.26.11.1 fails in the same way.

- An index or a slice bound that is an `int64`, `uint`, `uint32`, `uint64` or `uintptr`, or of a type defined over one of them:
  `func at[S ~[]E, E any](s S, i uint64) E { return s[i] }`, `s[i] = e` and `s[1:i]` (CS1503). An `int` and the integers of
  8 and 16 bits build, and so does `int32`.
- The value as an element of a literal whose element or field is the slice type written out: `box[E]{v: s}` with a field
  `v []E`, `[][]E{s}`, `map[int][]E{1: s}` (CS1503 or CS0029). An assignment, an argument and a `return` build.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.

**Workaround.** Convert: `s[int(i)]` and `s[1:int(i)]`, and `box[E]{v: []E(s)}`. The converted slice still shares its elements
with `s`, as in Go.

Tracked in [#128](https://github.com/ritchiecarroll/go2cs/issues/128).
<!-- 2026-12-24 (P2, claude/p2-day-generic-slice-note), found in pgregory.net/rapid 1.3.0. Thirteen index types, each read, set
     and sliced, and nine places for the slice, built on linux/amd64 beside go run at 1.26.12, at e4bcd6b25e and with the
     published 1.26.11.1: the same failures. Both workarounds, over six index types and seven places, build and print Go's
     text in both. An `int(i)` of a value past the length panics as an index does. The cure is J240, January.
     Cured 2026-12-26 (P2, issue 128, draft 85): golib's IArray<T> and IByteSeq<T> have the unsigned indexer their implementers
     had, the converter casts an index over a type parameter as it does over a slice, and a literal or a send converts the value.
     Held by TypeParamWideIndex and UnsignedIndexOverTypeParameterTests. -->

## <a id="a-type-named-view-m_value-or-materializevalue-does-not-build"></a>With go2cs 1.26.12.2 or earlier, some defined types named `view`, `m_value` or `materializeValue` do not build {#a-type-named-view-m_value-or-materializevalue-does-not-build}

go2cs writes private members of these names into the C# type of a defined type, and a C# member may not have the name of
its type (CS0542). `view` does not build over a named array (`type grid [4]int`, `type view grid`), `materializeValue`
over an array, and `m_value` over anything but a struct or a func type. Every other use of the three names builds.

**Workaround.** Give the type another name.
<!-- 2026-12-27 (P1, J463): 42 names, each over ten kinds of type, converted at f44c9bc1fa and built on linux/amd64: these
     are all that do not build. Row TypeNamedAsWrapperMember; GenTests NamedWrapperValueMemberTests. -->

## <a id="a-type-of-about-100-nested-slices-keeps-the-c-compiler-busy-without-end"></a>With go2cs 1.26.12.2 or earlier, a literal of more than 63 nested slices keeps the C# compiler busy without end {#a-type-of-about-100-nested-slices-keeps-the-c-compiler-busy-without-end}

The build of a program converted with these versions does not come back when it has a composite literal of slices nested more
than 63 deep, `[][][]…[]int` with a literal in each literal: the C# compiler keeps one processor core busy and writes nothing.
The type alone, without the literal, builds. go2cs writes the inner literals as C# collection expressions without a type, and it
is those that the compiler does not come back from. Later versions name the type again every 32 levels.

**Workaround.** Give inner parts of the type names of their own, `type row [][]int`: 100 levels in four named types of 25
build at once.
<!-- 2026-12-23 (R): from Go's test/fixedbugs, two programs (docs/phase4/DATA-fixedbugs-conformance-2026-12-23.md). Not run
     again since, and the depth at which it begins was not looked for. The four named types: 2026-12-27, windows/amd64.
     2026-12-27 (P1): issue29264.go and issue29312.go. csc of .NET SDK 10.0.404 alone, against golib, linux/amd64:
     `slice<…>([[…42…]])` of depth 63 1.3 s, of depth 66 and more not done after 15 s (100: 60 s); 251 levels with the type named
     every 32nd 2.6 s; the type alone, 100 deep, 1 s. Cured in collectionExpressionTargets.go; row NestedSliceLiterals. -->

## <a id="a-line-comment-inside-one-expression-does-not-change-the-line-that-is-reported"></a>With go2cs 1.26.12.2 or earlier, a `/*line*/` comment inside one expression can leave the reported line as it was {#a-line-comment-inside-one-expression-does-not-change-the-line-that-is-reported}

Go's `/*line file.go:9:1*/` comment gives the code after it another position, also in the middle of an expression. In a
program converted with these versions `runtime.Caller` and a panic's traceback report the statement's own line for a call that
stands behind such a comment, unless the comment names a greater line than the statement's. Later versions report the
comment's file and line for the call.

**Workaround.** Put the comment, or a `//line` comment, before the statement. Generated code, which is where these comments
are found, does so.
<!-- 2026-12-26 (R): Go's test/fixedbugs/issue29504.go; measured in a small program at 41428c7ddc, windows/amd64, JIT.
     2026-12-27 (P1): cured with the entry below in lineCommentPositions.go; row LineComments. -->

## <a id="line-comment-names-another-file"></a>With go2cs 1.26.12.2 or earlier, `runtime.Caller` reports the real file with the comment's line number after a `//line` comment {#line-comment-names-another-file}

Go's `//line gram.y:123` comment, which code generators such as goyacc write, renames the lines after it: a
`runtime.Caller`, a stack trace or a panic there reads `gram.y:123`. A program converted with these versions takes the line
number from the comment and keeps the name of the Go file it was converted from, `parser.go:123`. The program itself runs as
in Go. Later versions report the name the comment gives, as Go does. Read the number against the file the comment names.
<!-- 2026-12-22 (lane R; COORD 20261222T092610Z ruled it one line here): Go's test/fixedbugs/issue18149.go and
     issue22662.go, at c166309560. The position map recorded one Go file per converted file.
     2026-12-27 (P1): cured in lineCommentPositions.go; row LineComments. -->

## <a id="a-constant-past-float64-that-is-not-whole-or-is-very-large-ends-the-program"></a>With go2cs 1.26.12.2 or earlier, an untyped constant past `float64` that is not whole, or is very large, ends the program {#a-constant-past-float64-that-is-not-whole-or-is-very-large-ends-the-program}

Go computes with constants larger than any `float64`, as long as the value that is stored fits. A program converted with these
versions that declares such a constant, `const n = 1e1300` or `const n = 1e400 / 3`, builds, and ends where the declaration
stands with `System.FormatException: The value could not be parsed.` `recover` does not catch it. Whole constants below about
`1e1230`, and constants closer to zero than a `float64` can be, work. Later versions leave a comment where the declaration
stands, and write each expression that uses the constant as its value.

**Workaround.** Write the value of the expression that uses the constant: `x := 10.0` for `x := n / d` with `n = 1e1300` and
`d = 1e1299`.
<!-- 2026-12-26 (R): from Go's test/fixedbugs (docs/phase4/DATA-fixedbugs-conformance-2026-12-23.md, 1e646456992). Measured
     2026-12-27 at 41428c7ddc, windows/amd64, JIT: 1e400/1e399, 1e1200/1e1199, 1e-10001 and 1<<500 equal Go; 1e1300 and
     1e400/3 end the program. go/constant leaves its exact fractions past 4096 bits (its maxExp), about 1e1233.
     2026-12-27 (P1): the declaration was GoBigConst.Parse of go/constant's text, 0x.…p+4319 or 1000…/3. Cured in
     constPastFloat64.go; row ConstantsPastFloat64. -->

## <a id="runtime-stack-leaves-out-the-offset-after-the-line"></a>With go2cs 1.26.12.2 or earlier, `runtime.Stack` leaves out the offset after the line {#runtime-stack-leaves-out-the-offset-after-the-line}

Go ends each position in the text of `runtime.Stack`, `debug.Stack` and a crash with the offset of the call in its function:
`main.go:28 +0x1d`. These versions write `main.go:28`, so code that takes a line apart at ` +0x`, and requires it, does not find
the position. Later versions write the offset of the call in the .NET code of the function: it is there wherever Go has one, but the
number is not Go's.

**Workaround.** Take the line apart at the last `:`, and cut at a space if there is one. `runtime.Callers` with
`runtime.CallersFrames` gives the file and the line without any text.
<!-- 2026-12-26 (R): from Go's test/fixedbugs (docs/phase4/DATA-fixedbugs-conformance-2026-12-23.md); measured at 41428c7ddc,
     windows/amd64, JIT. 2026-12-27 (P1): cured in appendPosition of src/core/runtime/managed_impl.cs; row StackPositionOffsets. -->

## <a id="a-type-named-error-or-string-can-fail-to-build"></a>With go2cs 1.26.12.2 or earlier, a type named `error` or `string` can fail to build {#a-type-named-error-or-string-can-fail-to-build}

**Symptom.** A package that declares its own type or alias under a predeclared name converts, and its C# project does not
build. Most such names are affected (`string`, `error`, `bool`, `byte`, `uintptr` and the sized number types):

- `type error interface{ Fail() string }`, when a type of the package is used as that `error`: CS0104, `'error' is an
  ambiguous reference`, in `package_info.cs`;
- `type string []byte`: CS0539, `TryGetString` in the type's generated part, and CS0030 at a conversion of a literal,
  `string("abc")`;
- `type int64 = int8`: CS1537, the alias appeared previously.

**Cause.** The runtime library or the project has the same names, and the package's type is written with them. The converter
renames such a type now (`Δstring`), as it does one named `any` or `rune`; `%T` and reflection keep Go's name.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Give the type another name (`failure`, `text`).

<!-- 2026-12-22, H (claude/h-odd-names), COORD's list from a reviewer's syntax hunt at 3f7dca663b, shapes 4 and 5;
     reproduced at f006e61039 with one program each. The four other shapes of the list are cured by the same branch
     (PredeclaredNameShadows). -->
<!-- 2026-12-23 (C4, truth pass): a local `iota`, variable or constant, builds and is right in the seven forms tried, Go's
     test/const8.go among them. Measured on linux/amd64 beside go run at 1.26.12. -->
<!-- 2026-12-27 (C4, claude/c4-fix-names-of-golib; issue 123): row PredeclaredTypeNames; ten random programs with their types
     renamed to predeclared names, none of which built before. -->

## <a id="generic-element-named-like-a-net-generic-type"></a>With go2cs 1.26.12.2 or earlier, a generic element named like a .NET generic type is ambiguous {#generic-element-named-like-a-net-generic-type}

**Symptom.** A test project fails to build with CS0104 (an ambiguous reference) when an internal `_test.go` file
declares a named slice, array, map, channel or pointer type whose element is a generic type of the package under
test named like a generic type of System.Collections.Generic or System.Numerics: production `type List[T any]
struct{...}` and, in the test file, `type lists []List[int]`. The same holds for `Stack`, `Queue`, `Dictionary` and
`Vector`.

**Cause.** The generated part for the named type spells an element from the production package in full only when the
element's name is not generic. A generic name keeps its spelling, and the part's own `using
System.Collections.Generic;` and the project's `global using System.Numerics;` bring in a type of the same name and
arity at the same level as the production package. A non-generic name (`type DecimalSlice []Decimal`) is spelled in
full and builds.

Fixed on master after go2cs 1.26.12.2, in the packages: converted code need not be converted again.

**Workaround on 1.26.12.2 or earlier.** Give the generic type a name that System.Collections.Generic and System.Numerics do not declare
(`ItemList` for `List`).


<!-- 2026-12-09, P4 seat 5 fold (P3 000534Z SHOULD-FIX 2): QualifyOtherPackageClassNames' regex skips a name followed
     by `<`, so the rule in ConversionStrategies-Reference/source-generators.md ("A wrapper spells an element from
     another package class in full") stops at generic names; P3 read the tie from TemplateBase.cs's usings and the
     project's global usings. Census at Go 1.26.11 (internal _test.go named slice, array, map, chan or pointer types
     instantiating a generic production type of the same package; positive-controlled on a planted List[int]): std 0
     (894 dirs), module cache 0 (3570 dirs, toolchain copies skipped), so none named like a .NET generic type
     either. -->
<!-- 2026-12-27 (C4, claude/c4-fix-names-of-golib; issue 123): the lookup takes a generic name at its number of type arguments.
     GenTests ATestClassWrapperOverAProductionGenericNamedLikeADotNetGenericCompiles. -->

## <a id="a-struct-that-embeds-two-pointers-and-another-packages-type-may-not-convert-to-an-interface"></a>With go2cs 1.26.12.2 or earlier, a struct that embeds two pointers and another package's type may not convert to an interface {#a-struct-that-embeds-two-pointers-and-another-packages-type-may-not-convert-to-an-interface}

`type T struct { *A; lib.Str; *B }`, where Go promotes the interface's methods from inside `*B` and that method is declared in
`lib`, does not build when a T is converted to the interface: CS1501, "No overload for method 'Dec' takes 1 arguments". The
generated forward goes to `lib.Str`, which does not have the method. Fixed on master after go2cs 1.26.12.2, in the packages: converted code need not be
converted again. **Workaround on 1.26.12.2 or earlier:** declare the methods on T,
`func (t T) Dec() string { return t.B.Dec() }`.

<!-- 2026-12-23 (C4, truth pass): found by a random-module generator (seed 39), reduced to the shape above. Measured on
     linux/amd64 beside go run at 1.26.12. -->
<!-- 2026-12-27 (C4, claude/c4-fix-two-pointer-embeds; issue 111): the generator listed the methods that a pointer embed's type
     declares, not those it promotes. Row PromotedForeignDepth, twopointers.go. -->

## <a id="an-assertion-misses-a-method-through-another-packages-hidden-embedded-interface"></a>With go2cs 1.26.12.2 or earlier, an assertion misses a method that comes through another package's unexported embedded interface {#an-assertion-misses-a-method-through-another-packages-hidden-embedded-interface}

**Symptom.** Package `lib` has a struct with an unexported interface in it, and an exported interface with the same method:

```go
type wer interface{ W() string }
type Wer interface{ W() string }
type K struct {
	wer
	N int
}
```

Your struct embeds it, `type T struct{ lib.K }`. In Go a T has the method `W`. Here `t.W()` is right, but
`_, ok := any(t).(lib.Wer)` sets `ok` to false, **with no message**, for `t` and for `&t`, and a type switch takes its
`default`. `fmt` asks in the same way: where the method is `String` or `Error`, `fmt.Println(t)` prints the fields. An
assertion on the `lib.K` itself is right.

The same happens by value, and not for `&t`, where `lib`'s struct embeds a pointer to a struct that has the method:
`type J struct{ *Ptr; N int }` and `type T struct{ lib.J }`. go2cs 1.26.11.1 fails in the same ways.

**Fix.** Fixed on master after go2cs 1.26.12.2. For the unexported interface convert again with it: the struct declares the
promoted method now. The embedded pointer is cured by the packages alone.

**Workaround on 1.26.12.2 or earlier.** Declare the method on your struct: `func (t T) W() string { return t.K.W() }`. Or, for the unexported
interface, name each conversion once in your package, and the assertions find it: `var _ lib.Wer = T{}` for the value and
`var _ lib.Wer = (*T)(nil)` for the pointer. For the embedded pointer, the method, or put `&t` in the `any`.

Tracked in [#87](https://github.com/ritchiecarroll/go2cs/issues/87).
<!-- 2026-12-25 (P6, J317; January). Found by a look at row 545 with random programs. Run on linux/amd64 beside go1.26.12
     with the converter of 094c687c2f and with 1.26.11.1: the value and the pointer, an assertion, a type switch and
     fmt.Println with a String method; both workarounds with 1.26.12.1's state only. The method does not build with
     1.26.11.1 (CS0122). `var _ lib.Mer = T{}` for the embedded pointer does not build (CS1620). -->
<!-- 2026-12-27 (C4, claude/c4-fix-missed-promotions; issue 87): unwrittenPromotions.go for the interface; for the pointer the
     generator passed on a value-set method as a pointer method, and a conversion lacked a `ref` (CS1620). Row
     ForeignInterfaceFieldPromotion, missed.go. -->

## <a id="an-assertion-misses-a-method-beside-another-packages-struct-that-has-it-from-an-interface"></a>With go2cs 1.26.12.2 or earlier, an assertion misses a method that another package's struct also has, from an interface further down {#an-assertion-misses-a-method-beside-another-packages-struct-that-has-it-from-an-interface}

**Symptom.** Package `lib` has `type Decoder interface{ Decode() string }`, `type Near struct{ Decoder }`,
`type Far struct{ Near }`, and a struct `V` that declares `Decode`. In your package:

```go
type mine struct{ lib.V }
type S struct {
	lib.Far
	mine
}
```

Go gives S the `Decode` of `V`, which is one level nearer than the interface in `lib.Far`, and `s.Decode()` calls it here
too. But `_, ok := any(s).(lib.Decoder)` sets `ok` to false, **with no message**, for `s` and for `&s`, and a type switch
takes its `default`. It is the same for every interface that asks for that method, also one with an unexported method, and
for `fmt`: with `String` in place of `Decode`, `fmt.Println(s)` prints the fields and does not call `String`. A
conversion, `var d lib.Decoder = s`, does not build (CS1929). go2cs 1.26.11.1 fails in the same way, and in more forms.

It takes all three: `lib.Far` has the method from an embedded interface, not from a struct; you embed `lib.Far` itself; and
the method Go selects sits behind another embed (`mine`), not in a struct that S embeds directly.

**Fix.** Fixed on master after go2cs 1.26.12.2; convert again with it. The struct declares the promoted method now.

**Workaround on 1.26.12.2 or earlier.** Declare the method on S, `func (s S) Decode() string { return s.mine.Decode() }`, or put `lib.Far` in a struct
of your own, `type far struct{ lib.Far }`, and embed that. Either one also makes the conversion build. If the struct with
the interface sits behind an unexported embed, see also
[the entry on such an interface](#a-method-promoted-behind-another-packages-hidden-fields-beside-a-deeper-local-one-is-refused).

Tracked in [#83](https://github.com/ritchiecarroll/go2cs/issues/83).
<!-- 2026-12-25 (R, claude/r-sealed-note; J268): found by claude/r-probe-programs cases/promotion/g14. Each form and both
     workarounds were built and run beside go run at 1.26.12, windows/amd64, with the packages of 1e78772c53 and with
     1.26.11.1; the workarounds hold for 1.26.12.1 only. -->
<!-- 2026-12-27 (C4, claude/c4-fix-missed-promotions; issue 83): unwrittenPromotions.go. Row ForeignInterfaceFieldPromotion, missed.go. -->

## <a id="the-stack-trace-of-a-panic-that-ends-the-program-can-stop-early"></a>With go2cs 1.26.12.2 or earlier, the stack trace of a panic that ends the program can stop early {#the-stack-trace-of-a-panic-that-ends-the-program-can-stop-early}

**Symptom.** A panic that nothing recovers ends the program, and its stack trace lists fewer functions than Go's. It is so
when two or more of the functions that were running have a `defer` statement: the trace ends at the first of them, counted
from the panic, and the callers of that function are missing.

```go
func low()  { mu.Lock(); defer mu.Unlock(); panic("end") }
func mid()  { low() }
func main() { defer fmt.Println("bye"); mid() } // Go: main.low, main.mid, main.main; converted: main.low
```

**Fixed in the release after 1.26.12.2.** A panic that a deferred call raises can still print a short trace: see
[A panic raised by a deferred call prints a short stack trace](#a-panic-raised-by-a-deferred-call-prints-a-short-stack-trace).
With optimized code a small function can also be absent from a trace, as described in
[A caller depth counted through inlined functions can land one or more frames off](#caller-depth-through-an-inlined-local-function).

**Workaround.** Recover in `main` and call `debug.PrintStack()` there.

<!-- 2026-12-25 (C3, COORD's J274). Measured on linux/amd64 at 209f10ca70 beside go run (go1.26.12), scheduler off and on, and with
     1.26.11.1, which answers the same: 20 small programs. Cut with two deferring functions, next to each other or not, a
     recursion that defers, a runtime error, a goroutine, and a panic recovered and raised again; whole with one, wherever it
     stands, and with two defers in one function. Found by 80 random programs (src/tests/Probes/c3/generators/pafuzz.py on
     claude/c3-probe-programs). The workaround was run: every function with Go's lines. In the same programs, 2 of 77: a panic
     raised while another runs, then recovered and raised again, prints its own line without the first panic's above it. -->

## <a id="an-unnamed-struct-as-a-type-argument-or-beside-another-in-one-type-stops-the-conversion"></a>With go2cs 1.26.12.2 or earlier, an unnamed struct as a type argument, or beside another one in one type, stops the conversion {#an-unnamed-struct-as-a-type-argument-or-beside-another-in-one-type-stops-the-conversion}

**Symptom.** Converting a package fails when it writes an unnamed struct, or an unnamed interface, in one of these places. The
converter reports that an unresolved dynamic type was emitted as raw Go source, names the file and line, and stops before the build:

- as the type argument of a generic type that is a field, an embedded field, a parameter or a result:
  `type Page struct{ Rows []Box[struct{ N int }] }`, `func f(b Box[struct{ N int }])`;
- as the second unnamed struct in one written type, the key and the value of a map or two type arguments:
  `m := map[struct{ A int }]struct{ B int }{}`, or a field `F Two[struct{ A int }, struct{ B int }]`. The map stops the
  conversion as a variable, a field, a parameter, in `make`, in `new` and as a literal.

A single unnamed struct in a map, slice, array, pointer or channel converts, and so does `type D map[struct{ A int }]struct{ B int }`.
go2cs 1.26.11.1 stops in the same places.

**Cause.** go2cs gives each unnamed struct a C# name where it converts the type that holds it. In these places it does not look
inside the type arguments, or it stops at the first unnamed struct.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it.

**Workaround.** Name the types, `type row struct{ N int }` and `Rows []Box[row]`. Where the unnamed type has to stay, because
another package's values are assigned to it, declare a package variable of each one: `var rowShape struct{ N int }`. The conversion
then finds the name. The variable needs a name of its own; `var _ struct{ N int }` does not do.

Tracked in [#174](https://github.com/ritchiecarroll/go2cs/issues/174).

<!-- 2026-12-26 (P2, J395; COORD's yes 20261226T212118Z). 30 programs, one shape each, linux/amd64, converted at master
     41428c7ddc: 27 refused, and the three others (the defined map, a field of a func type over such a map, a map with an unnamed
     interface as its key) built with the published 1.26.12.1 and equal go run. Eight of the 27 with the converter of tag
     nuget-1.26.11.1: refused too. Both workarounds built with 1.26.12.1 and equal go run, the map and the field. The cure of
     #133 (claude/p2-i90-equal-inner-structs) does not change these. Places: the field loop of visitStructType.go, which does not
     call liftDeclaredAnonStructTypeArgs, and extractStructType, which takes the first struct only.
     2026-12-27 (P2, claude/p2-j395-unnamed-struct-keys): cured, with the package that holds only `var _ = struct{ N int }{}` (J398, CS0102
     before). The 30 programs convert, build and equal go run. Row UnnamedTypesInTypes. -->

## <a id="alias-anonymous-struct-type-argument"></a>With go2cs 1.26.12.2 or earlier, an alias of a generic type instantiated with an anonymous struct is refused {#alias-anonymous-struct-type-argument}

**Symptom.** Converting a package that declares an alias whose target instantiates a generic type with an anonymous
struct, such as `type BS = Box[struct{ X int }]`, fails: the converter reports that unresolved dynamic types were
emitted as raw Go source (`struct{X int}`), names each file and line, and stops before the build.

**Cause.** The alias becomes a `global using` whose target is rendered from Go's type text, and that rendering keeps
the anonymous struct's Go text in place of the C# type the converter would lift for it. The converter's
dynamic-type gate catches the raw text and refuses the package by name, so nothing builds silently wrong.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it.

**Workaround.** Name the struct and instantiate with the name: `type point struct{ X int }` and
`type BS = Box[point]`. An anonymous struct as a type argument outside an alias target converts.

Tracked in [#146](https://github.com/ritchiecarroll/go2cs/issues/146).

<!-- 2026-12-09, P4-ALIAS-ANONSTRUCT-ARG (P3 FOUND 2 on seat 3c, COORD 20261209T000001Z item 3 and 004613Z item 2: a
     census of 0 takes a Known issue plus a pin over the refusal). Measured at master 235de739d3: the refusal names
     two sites, main.cs and package_info.cs, both `struct{X int}`; the named-struct form converts with no refusal.
     Census at Go 1.26.11 (go/parser; a generic instantiation any of whose type arguments holds an anonymous struct,
     inside an alias target): std 0 alias sites (894 dirs; 14 outside alias targets), module cache 0 (3570 dirs,
     toolchain copies skipped; 13 outside alias targets). Pinned by
     TestKnownIssueAliasAnonStructTypeArgumentRefusedPinned (aliasAnonStructArgPin_test.go), which asserts the refusal
     and its control; a cure turns it red and retires this entry.
     2026-12-27 (P2, claude/p2-j395-unnamed-struct-keys): cured, the pin is gone. Row UnnamedTypesInTypes, aliases.go. -->

## <a id="a-generic-function-given-a-func-that-returns-its-type-parameter-may-not-build-at-a-pointer"></a>With go2cs 1.26.12.2 or earlier, a generic function given a func that returns its type parameter may not build at a pointer {#a-generic-function-given-a-func-that-returns-its-type-parameter-may-not-build-at-a-pointer}

**Symptom.** A generic function takes a func whose result is a type parameter, the constraint has a method, and the type argument is a
pointer. The build fails with CS1503, `cannot convert from 'method group' to 'slice<...>'`:

```go
type Backend interface{ Name() string }

func Wrap[B Backend](f func(n string) B) func(n string) Backend {
	return func(n string) Backend { return f(n) }
}

func Create(n string) *Local { return &Local{n} } // *Local has the method Name

f := Wrap(Create)
```

It depends on the func's parameters and results:

| The func | Result |
|:--|:--|
| `func() B`, `func() (B, error)`, `func(n string) (B, error)` | builds; a type switch on `B` in it [can take another type](#a-type-switch-on-a-type-parameter-given-through-a-func-result-takes-another-type) |
| `func(n string) B`, or several parameters with `(B, error)` | CS1503 |
| `func(c C) (B, error)`, where `C` is a type parameter too | CS0246 on `C`; it builds when the call names its type arguments, `Wrap[*Local, string](Create)` |

With a type argument that is not a pointer, the failing forms build too. The restic backup program has the form with
several parameters, in its local and SFTP backends.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it, and build with its packages.

**Workaround.** Give the function a func literal that returns the interface. It fits every form:

```go
f := Wrap(func(n string) Backend { return Create(n) })
```

Where the func returns an error too, return a plain `nil` with it, not the nil pointer:

```go
f := Wrap(func(n string) (Backend, error) {
	l, err := Create(n)
	if err != nil {
		return nil, err
	}
	return l, nil
})
```

Tracked in [#157](https://github.com/ritchiecarroll/go2cs/issues/157).
<!-- 2026-12-25 (R, COORD 20261225T090126Z; the cure is row J299, January). Found with restic 0.20.0 without its Azure client,
     internal/backend/local and sftp, limiter.WrapBackendConstructor(Create). Each form built and compared with go run on
     windows/amd64, with the packages and the converter of 90b6bccf64 and with 1.26.11.1: the same results, but that
     1.26.11.1 did not build the program of the first row (CS0266). By read: funcResultWidening (constraintOperations.go)
     has a form for func() (B, error) and for func(A) (B, error), and writes A as declared; every other func gets the
     two-argument builtin.widen, which fits func() B. The programs: branch claude/r-probe-programs.
     Cured 2026-12-26 (P2, issue 157; draft 114): golib's widenResult has a form for every number of parameters, for a
     variadic func, and for a func with several results; a func literal that takes and returns the type parameter
     states the constraint proxy as its result. Guard: behavioral row FuncResultShapes. -->

## <a id="a-struct-that-embeds-an-interface-panics-in-another-packages-generic-type"></a>With go2cs 1.26.12.1, a struct that embeds an interface panics as the type argument of another package's generic type {#a-struct-that-embeds-an-interface-panics-in-another-packages-generic-type}

**Symptom.** A struct has a method only from an interface that it embeds, and the struct is the type
argument of a generic type that another package declares with a method constraint. The program builds, and the first call of
the method through the generic type panics:

```go
package lib

type Decoder interface{ Decode(x int) string }

type Text string

func (t Text) Decode(x int) string { return string(t) }

type Box[T Decoder] struct{ Held T }

func (b Box[T]) Say(x int) string { return b.Held.Decode(x) }
```

```go
package main

type W struct{ lib.Decoder }

func main() {
	w := W{lib.Text("text")}
	fmt.Println(lib.Box[W]{Held: w}.Say(8)) // Go: text
}
```

```
panic: shape witness: main.W has no method Decode in its generated method set
```

go2cs 1.26.11.1 printed `text`.

A pointer to the struct, `lib.Box[*W]`, panics in the same way, and so does a struct that has the interface from a struct of
the other package that it embeds, also as a pointer in a generic type of its own package. go2cs 1.26.11.1 refused the pointer
forms by name ([`GO2CS2005`](DiagnosticCodes.md)).
The struct by value is right in a generic type of its own package, and in a generic function of either package.

**Cause.** The generic type of the other package calls the method through the method set that go2cs generates for the type
argument. That set holds the methods the struct declares and the ones it has from embedded structs, and none that it has from
an embedded interface.

**Fixed in 1.26.12.2.** Convert again with it.

**Workaround on 1.26.12.1.** Write the method out on the struct:

```go
func (w W) Decode(x int) string { return w.Decoder.Decode(x) }
```

With it `lib.Box[W]`, `lib.Box[*W]` and the generic functions give Go's output, and so does the struct that has the interface
from an embedded struct.

Tracked in [#175](https://github.com/ritchiecarroll/go2cs/issues/175).
<!-- 2026-12-27 (P3, J414, COORD 20261227T011058Z; found reading the first seats for the next release). Run on linux/amd64 with
     the converter of 591e2f7899 and the published 1.26.12.1 packages, and with the published 1.26.11.1, beside go1.26.12,
     three runs each: the program above panics on 1.26.12.1 and prints text on 1.26.11.1. Around it on 1.26.12.1:
     lib.Box[*W], lib.Box[O] and lib.Box[*O] with `O struct{ lib.Open }` over `Open struct{ Decoder }`, and the package's own
     box[*O] panic (1.26.11.1: GO2CS2005 for the pointers, CS1501 for lib.Box[O]); box[W], lib.Say(w, 2) and say(w, 3) are
     right on both. The workaround was built and run for W and for O, by value and by pointer. The cure is P1's
     claude/p1-jan-proxy-embedded-iface 66e54469b8 (the generated method set calls the interface value in the field), which
     prints Go's for all of these when merged onto 591e2f7899. -->

## <a id="a-type-switch-on-a-type-parameter-given-through-a-func-result-takes-another-type"></a>With go2cs 1.26.12.1 or earlier, a type switch on a type parameter that is given through a func's result takes another type {#a-type-switch-on-a-type-parameter-given-through-a-func-result-takes-another-type}

**Symptom.** A generic function whose type parameter `E` has a method constraint, or `error`, gets `E` only from a func that
returns it, `func() E` or `func() (E, error)`, and the func returns a pointer. `case E:` takes every value that has the
constraint's methods, with no message:

```go
type failure interface{ Error() string } // *APIError and *other have the method

func kind[E failure](f func() E, x any) string {
	switch x.(type) {
	case E:
		return "E"
	}
	return "no"
}

newAPI := func() *APIError { return &APIError{} }
kind(newAPI, &APIError{}) // Go: E, go2cs 1.26.12.1: E
kind(newAPI, &other{})    // Go: no, go2cs 1.26.12.1: E
```

In such a function `_, ok := x.(E)` is true for `&other{}` too, where the function calls no method of `E`. `errors.As(err, &e)`
with an `e` of type `E` finds another error type, and `%T` of a zero `E` prints `<nil>`. go2cs 1.26.11.1 differs in the type
switch alone: there `case E:` takes no value at all, not even the `*APIError`.

With the type argument written out, `kind[*APIError](newAPI, x)`, the call does not build, in either release (CS1503).

**Cause.** C# does not convert a func that returns `*APIError` to one that returns the constraint's interface, so the call
hands the function a func that does, and `E` is the interface inside the function.

**Fix.** Fixed in 1.26.12.2; convert again with it.

**Workaround.** One of these:

- Where the function calls no method of `E`, make the constraint `any`: `func kind[E any](f func() E, x any) string`.
- Give the function a value of the type too: `func kind[E failure](_ E, f func() E, x any) string`, called as
  `kind(newAPI(), newAPI, x)`. In place of `error`, declare the interface yourself, `interface{ Error() string }`.
- Take the test from the caller: a parameter `is func(any) bool`, given
  `func(x any) bool { _, ok := x.(*APIError); return ok }`.

Tracked in [#91](https://github.com/ritchiecarroll/go2cs/issues/91).
<!-- 2026-12-26 (P1, claude/p1-jan-func-result-type; guards: behavioral rows
     UnneededConstraintFuncResult and TypeParamValueTests). Small programs run beside go1.26.12 on linux/amd64, Debug, with the
     converter and tree of a6dc9887b8 and of 1.26.11.1. kind above: Go E and no, a6dc9887b8 E and E, 1.26.11.1 no and no.
     The same with `error`, with func() (E, error) and with a case that calls the method. x.(E): true for *other in both
     releases, where the body calls no method; where it calls one, 1.26.11.1 is wrong and a6dc9887b8 right. The three
     workarounds print Go's output at a6dc9887b8. By read: the call emits builtin.widen / widenResult
     (constraintOperations.go, funcResultProjectionLocal). -->

## <a id="a-generic-type-does-not-build-where-its-constraint-embeds-another-packages-interface"></a>With go2cs 1.26.12.1 or earlier, a generic type can fail to build where its constraint embeds another package's interface {#a-generic-type-does-not-build-where-its-constraint-embeds-another-packages-interface}

**Symptom.** With 1.26.12.1 the C# build stops with `CS0314`, `The type 'EΔEntity' cannot be used as type parameter 'SΔStringer'`.
The constraint of a generic type embeds an interface of another package, such as `fmt.Stringer`. A method of the type hands
its `[]E` or its `E` to a generic function whose constraint is that interface alone, and the type is used with a pointer:

```go
type Entity interface {
	ID() int
	fmt.Stringer
}

func (s *Store[E]) String() string { return join(s.items) } // type Store[E Entity] struct{ items []E }

func join[S fmt.Stringer](xs []S) string { … }
```

With 1.26.11.1 the conversion stops at such a type with `GO2CS2005`.

**Cause.** The type's constraint is handed on through a small C# interface, which left out the embedded one.

**Workaround.** Write the method in the constraint in place of the interface: `String() string` for `fmt.Stringer`. Or give the
embedded interface a name in your package, `type text interface{ fmt.Stringer }`, and use it in both places.

**Fixed in 1.26.12.2**, which builds it as it is written.
<!-- 2026-12-27 (C3). Run on linux-x64 with the released converter and packages of 1.26.12.1: both workarounds equal Go. The cure is
     claude/c3-witness-of-a-foreign-embed, in the union of 1.26.12.2. -->

## <a id="a-struct-named-as-its-embedded-interface-embedded-through-an-alias"></a>With go2cs 1.26.12.1 or earlier, a struct that has the name of the interface it embeds, embedded in another package through an alias, can give the wrong method {#a-struct-named-as-its-embedded-interface-embedded-through-an-alias}

**Symptom.** A call goes to a deeper embed of the same interface, and nothing reports it:

```go
// package lib
type ReadWriter struct{ io.ReadWriter }
type Other struct{ io.ReadWriter }

// package main
type Alias = lib.ReadWriter
type T1 struct{ lib.Other }

func (T1) Write(p []byte) (int, error) { return len(p), nil }

type T struct {
	Alias
	T1
}

t := T{Alias{near}, T1{lib.Other{deep}}}
t.Read(p) // Go reads near, go2cs reads deep
```

An assertion of the T to an interface with `Read` finds the wrong one as well. Where there is no deeper embed of the interface
(`type T struct { Alias; W }`, W with a `Write`), the program does not build (CS1061, `'T' does not contain a definition for
'ReadWriter'`).

It takes all of it: another package's struct with the name of the interface it embeds, a way to embed it under another name, and a
second embed or method of yours that supplies some of the interface's methods, but not all. The other name can come from

- an alias, `type Alias = lib.ReadWriter`;
- a type defined over the struct, `type def lib.ReadWriter`, or a chain of such types and aliases.

It is the same for another package's generic struct with a type parameter that has the name of the interface it embeds:
`gen.Wrap[string]`, with `type Wrap[Speaker any] struct { lib.Speaker; V Speaker }`.

**Fixed in 1.26.12.2.** Convert again with it.

**Workaround on 1.26.12.1.** Embed the struct by its own name, `lib.ReadWriter` in place of `Alias`.
<!-- 2026-12-27 (C4, claude/c4-ki-j469; J469). Found by a generator of structs that reach one struct of another package by two paths.
     Run on linux/amd64 beside go1.26.12 with the converter and packages of 1.26.12.1 from nuget.org, and with b097a82c07 from
     source: the program (`f10`, claude/c4-probe-programs), the one without the deeper embed (`f1`), and the workaround. The
     forwarder names the field `ReadWriter`; go2cs-gen has the near one as ΔReadWriter, since its struct has that name.
     2026-12-27 (C5): the wider forms are the A reviewer's. A program with an alias, a defined type, a chain and Wrap[string], each
     beside a deeper embed, on linux/amd64 beside go1.26.12: all four call the deeper one with the published 1.26.12.1, and all four
     are as in Go with the converter of the union fbcdb32b6e. The cure: 89b8a3f010, row PromotedMethodNamedLikeStruct. -->

## <a id="on-linux-a-nul-in-a-childs-name-arguments-environment-or-directory-cuts-the-text-off"></a>With go2cs 1.26.12.1 or earlier, on Linux a NUL in a child's name, arguments, environment or directory cuts the text off {#on-linux-a-nul-in-a-childs-name-arguments-environment-or-directory-cuts-the-text-off}

**Symptom.** On Linux, `os.StartProcess`, `exec.Cmd` and `syscall.ForkExec` start a program whose name, argument, environment
entry or directory holds a NUL byte. The system ends the text at the NUL, so the child gets less than the program passed: the
argument `"a\x00b"` arrives as `a`, and the directory `"/\x00x"` is `/`. Go starts nothing and answers `invalid argument`. A
program that checks a text and then passes it on can start something else than what it checked. Two cases were refused as in Go: a
NUL in `exec.Cmd`'s environment, and one in the directory when no `SysProcAttr` is set.

Windows and macOS refuse the text as Go does. Fixed in 1.26.12.2. Workaround on earlier versions: refuse a text for which
`strings.IndexByte(s, 0) >= 0` before it goes to a child.
<!-- 2026-12-27 (G, J458; cured by P1): forkExec of src/core/syscall/linux/exec_unix.cs, a hand-written file, had none of the checks
     Go's forkExec makes with BytePtrFromString and SlicePtrFromStrings; the macOS file has them. Red before the cure on linux/amd64,
     and in the published 1.26.12.1 (G): row ChildProcessNulInText. -->

## <a id="a-pointer-to-a-struct-that-embeds-an-alias-of-a-struct-can-skip-that-structs-own-method"></a>With go2cs 1.26.12.1 or earlier, a pointer to a struct that embeds an alias of a struct can skip that struct's own method {#a-pointer-to-a-struct-that-embeds-an-alias-of-a-struct-can-skip-that-structs-own-method}

**Symptom.** A struct embeds an alias of a struct of its own package. That struct embeds an interface and declares one
of the interface's methods itself. A pointer to the outer struct, held as the interface, calls the embedded
interface's method, where Go calls the struct's own. Nothing reports it:

```go
type namer interface{ Name() string }

type over struct{ namer }

func (over) Name() string { return "over" }

type alias = over

type viaAlias struct{ alias }

a := viaAlias{over{inner{}}} // inner's Name returns "inner"
var p namer = &a
fmt.Println(p.Name()) // Go: over, go2cs: inner
```

It is the same where `Name` has a pointer receiver. The value `a` held as the interface and the direct call
`(&a).Name()` answer as Go does. So do an alias of another package's struct, and an alias of a struct that embeds a
struct, or nothing, in place of the interface.

A struct that embeds the type by its own name has it where the method is declared through an alias, `func (alias) Name()`.

**Fix.** Fixed in 1.26.12.2, in the packages: converted code need not be converted again.

**Workaround on 1.26.12.1.** Embed the type by its own name, `type viaName struct{ over }`, and declare its methods through that name.
<!-- 2026-12-27 (C4, claude/c4-fix-alias-embeds; issue 60). go2cs-gen looked for the embed's declaration and methods by the name
     the embed is written with; its index knows the package's aliases now. The declared-through-an-alias form was found with the
     cure. Rows: AliasReceiverForms (embeds.go), GenTests AliasEmbedMethodTests. -->

Tracked in [#60](https://github.com/ritchiecarroll/go2cs/issues/60).
<!-- 2026-12-25 (P3, claude/p3-ki-j304; COORD 20261225T105847Z; the cure is J305, January). Found by the short look at
     the final packages; first seen in a two-package form on 12-22. Run on linux/amd64, Release, three runs each beside
     go1.26.12, with the converters of 90b6bccf64 and of 79df89493f and packages 1.26.12.1-ci.51720193366, and with the
     converter and packages of 1.26.11.1: the program above (`over inner` for the value and the pointer, Go
     `over over`, the same on all three); the pointer passed to another package's function and through
     `any(&a).(namer)`, which are wrong too; the forms named as right, and the workaround, which print Go's. The
     alias of another package's struct prints Go's on the final packages and does not build with 1.26.11.1 (CS1929).
     The emission of the wrong line is `new viaAliasжnamer(Ꮡa)`; the cause was not read. -->

## <a id="a-struct-that-embeds-a-pointer-to-an-alias-can-answer-with-a-deeper-embeds-method"></a>With go2cs 1.26.12.1 or earlier, a struct that embeds a pointer to an alias can answer with a deeper embed's method {#a-struct-that-embeds-a-pointer-to-an-alias-can-answer-with-a-deeper-embeds-method}

**Symptom.** A struct embeds a pointer to an alias of a struct (`*intBox`, where `type intBox = box[int]`), another
pointer, and a struct that has a method of the same name one level further down. The struct's value, held as an
interface, calls the method further down, where Go calls the alias's. Nothing reports it. go2cs 1.26.11.1
does the same, for a pointer to the struct too:

```go
type namer interface{ Name() string }

type base struct{}

func (base) Name() string { return "base" }

type mid struct{ base }
type empty struct{}

type box[T any] struct{ V T }

func (*box[T]) Name() string { return "box" }

type intBox = box[int]

type outer struct {
    mid
    *empty
    *intBox
}

v := outer{intBox: &intBox{}}
var n namer = v
fmt.Println(n.Name()) // Go: box, go2cs: base
```

It takes all three embeds; the alias can be of a struct without type parameters too. It is the same through
`any(v).(namer)` and in a generic function called with `v`. A pointer to the struct, held as the interface, and the direct
call `v.Name()` answer as Go does.

**Fix.** Fixed in 1.26.12.2, in the packages: converted code need not be converted again.

**Workaround on 1.26.12.1.** Embed the type by its own name, `*box[int]` in place of `*intBox`.
<!-- 2026-12-27 (C4, claude/c4-fix-alias-embeds; issue 88): the cure of the entry above. -->

Tracked in [#88](https://github.com/ritchiecarroll/go2cs/issues/88).
<!-- 2026-12-25 (P5; COORD 20261225T185503Z; the cure is J323, January). Found by a generator of structs with fields named as their
     types (claude/p5-probe-programs-2, generators/exn.py), reduced to the program above. Run on linux/amd64, Release, beside
     go1.26.12, with the converter of 094c687c2f and the packages of run 51720193366, and with 1.26.11.1: the program, the pointer,
     the generic call, the workaround; an alias of a struct without type parameters and of one with value receivers (wrong too); two
     of the three embeds, the third as an ordinary field, mid by pointer, empty by value, and the method on the struct itself (all
     right). Cause not read. -->

## <a id="under-native-aot-an-assertion-to-another-packages-sealed-interface-can-panic-for-a-pointer-to-a-generic-struct"></a>With go2cs 1.26.12.1 or earlier, under Native AOT, an assertion to another package's interface with an unexported method can panic for a pointer to a generic struct {#under-native-aot-an-assertion-to-another-packages-sealed-interface-can-panic-for-a-pointer-to-a-generic-struct}

**Symptom.** Package `lib` has a type `V` with an unexported method and an interface `Sealed` that asks for it. Your
generic struct embeds `V`:

```go
type box[T any] struct {
	lib.V
	value T
}

func isSealed(x any) bool {
	_, ok := x.(lib.Sealed)
	return ok
}
```

In a Native AOT executable (`PublishAot`), `isSealed(&box[string]{})` panics with "go2cs: this Native AOT program holds no
compiled code for the types this operation needs: 'go.main_package+boxжSealed`1[go.string]' is missing native code or
metadata", where Go and the JIT answer true. A type switch with that case panics the same way, in your code or in `lib`.
`recover` can catch it. It happens for a pointer to the generic struct, when its type argument is not a pointer and no code
in the program converts `*box[string]` to `lib.Sealed`. A value `box[string]{}` works, and so do `fmt.Println` of the
pointer and assertions to other interfaces. An assertion to an interface of a third package whose unexported method has the
same name panics in the same way, where Go answers false.

**Cause.** go2cs meets such an interface with a small generic adapter type, and .NET must compile it for each type argument
that is not a pointer. A Native AOT image holds only the forms the program's code names; an assertion of an `any` named
none.

**Fix.** Fixed in 1.26.12.2: each generic struct now names its own forms of the adapter. Build again with
its packages.

**Workaround on 1.26.12.1.** Convert a pointer of that type to the interface once in the program's code, for each type argument:
`var _ lib.Sealed = &box[string]{}` at package level, or `var s lib.Sealed = &box[string]{}` in a function that runs. Or
publish without Native AOT.

Tracked in [#160](https://github.com/ritchiecarroll/go2cs/issues/160).
<!-- 2026-12-23 (i9): row SealedInterfaceThroughEmbed, native on win-x64 at 35cdde844d: exit 2 at its line "*box" after 27 of
     65 lines. Measured beside it with a copy of the row that converts its four such pointers first, against go1.26.12: all
     65 lines equal Go, natively and on the JIT. The workaround line itself, measured natively in a program of its own: a
     package-level var _ and a local variable both cure their type, and a third type without either panics.
     Eight more assertions in the copy of the row, over instantiations no code converts, each under a recover:
     *box over int32, a defined string and []int, *twiceBox[int32] and *counterBox[int32] panic, on every try; *box[*int] and
     the value box[int32] answer true, as Go does; fmt.Sprint(&box[int32]{}) and an assertion to error work. The adapter is
     closed in AdapterRegistry.TryCloseAdapter (cfcabadd4e, 2026-12-22): MakeGenericType and GetConstructor succeed, and
     constructor.Invoke has no code. Before that commit the same assertion was a silent miss. COORD, 2026-12-23: loud is the
     better of the two; an entry for 1.26.12.1.
     2026-12-26 (H, claude/h-i117-generic-adapter-source): cured in go2cs-gen and golib. The struct implements golib's
     go.golib.IGoPointerAdapterSource, which names each adapter registered open, closed over the struct's type arguments, and
     AdapterRegistry.TryCloseAdapter asks it first. Moved here from the open issues with its id. GenTests
     OpenMarkerAdapterTests, GolibTests OpenAdapterSourceTests; the row equals Go on the JIT. No Native AOT build was made
     for it. -->

## <a id="under-native-aot-a-type-assertion-can-panic-for-a-method-a-generic-struct-promotes"></a>With go2cs 1.26.12.1 or earlier, under Native AOT, a type assertion can panic for a method a generic struct promotes from an embedded field {#under-native-aot-a-type-assertion-can-panic-for-a-method-a-generic-struct-promotes}

**Symptom.** In a Native AOT executable (`PublishAot`), take a generic struct that embeds a type with methods:

```go
type cache[K comparable, V any] struct {
	sync.Mutex
	M map[K]V
}
```

Asking such a value at run time for one of the promoted methods panics: `any(&c).(sync.Locker)`, a type switch with that
case, `reflect.Type.Implements`, or `reflect.Value.MethodByName("Lock")`. The panic reads "go2cs: cannot close method Lock
of main.cache[string,int] over its type arguments: the type has no generated method source (IGoMethodSource) and this
runtime cannot generate code", and `recover` can catch it. An embedded interface gives the same panic for an interface
that is not the embedded one but asks for one of its methods. An assertion panics also where Go answers false, when the
interface asks for a promoted method by name but with another signature. Calling `c.Lock()`, giving `&c` to a
`sync.Locker` variable, and assertions to interfaces that ask for other methods work.

`fmt` and `encoding/json` make such assertions themselves. `fmt.Println(&c)` and `json.Marshal(&c)` work for the struct
above, because `sync.Mutex` has none of the methods they ask for. They panic when the embedded type has one, as
`time.Time` has:

```go
type timed[T any] struct {
	time.Time
	Value T
}
```

For a `timed[string]`, `fmt.Println` panics for the method `Format`, `json.Marshal` for `MarshalJSON` and
`json.Unmarshal` for `UnmarshalJSON`. Under the JIT, and so with the default publish, all of it works.

**Cause.** A .NET method of a generic type must be compiled for each type it is used with. For Native AOT, go2cs writes a
table of these methods beside each generic struct. The methods that Go promotes from an embedded field are written by
another step and were missing from that table. A struct that is not generic is not affected.

**Fix.** Fixed in 1.26.12.2, whose table has the promoted methods too. Convert again and build with
its packages. One form still panics so: a pointer to a generic struct that embeds a pointer to a generic type, `struct{ *box[T] }`.

**Workaround on 1.26.12.1.** Use one of these:
- Declare the promoted methods on the generic struct yourself, each calling the embedded field's. Declare every one that
  the code or package asks for: for `timed`, `MarshalJSON` and `UnmarshalJSON` are enough for `encoding/json`, but
  `fmt` needs `Format` as well as `String`.

  ```go
  func (t timed[T]) Format(layout string) string      { return t.Time.Format(layout) }
  func (t timed[T]) String() string                   { return t.Time.String() }
  func (t timed[T]) MarshalJSON() ([]byte, error)     { return t.Time.MarshalJSON() }
  func (t *timed[T]) UnmarshalJSON(data []byte) error { return t.Time.UnmarshalJSON(data) }
  ```

- Pass the embedded field instead of the struct: `fmt.Println(v.Time)`, `json.Marshal(v.Time)`.
- Convert the value to the interface in the code that knows its type (`var l sync.Locker = &c`) and call the methods
  through that interface. This does not help with `fmt` or `encoding/json`, which ask the value again.
- Use a struct without type parameters, or publish without Native AOT.

Tracked in [#159](https://github.com/ritchiecarroll/go2cs/issues/159).
<!-- 2026-12-23 (i9), found by the Native AOT pass: row GenericInterfaceBelowEmbeds. Measured at this
     branch with one scratch program, 46 cases, one per process, against go1.26.12: the JIT is right in all; Native AOT
     win-x64, and the JIT with RuntimeFeature.IsDynamicCodeSupported=false, stop in the same 5, each an assertion,
     Implements or MethodByName that asks for the promoted method. A 47th, the workaround with sync.Locker, passes on
     both JIT arms. Before this cure, which is
     golib's (the refused method stays in the candidate list, open, and only its use refuses), any read of the method set
     refused: 21 of 29 cases stopped at 3103e696db, fmt.Println and json.Marshal of the cache above among them. The declared
     method is measured for an interface with one method. The cause: go2cs-gen MethodSource sees the converter's methods, not
     the promoted ones ImplementGenerator writes. The cure in the generator is planned after 1.26.12.1 (COORD).
     The time.Time part and the workarounds: one scratch program at 49aa7c3c2f, 32 cases, each struct a type of its own,
     go1.26.12 and win-x64; the JIT is right in all. Native AOT stops in the 6 cases of the plain struct (Println of the
     value and of its pointer, Marshal, Unmarshal, an assertion to fmt.Formatter, which Go answers false, and one to
     fmt.Stringer), in Println and Marshal with only String declared, in Println with only the JSON pair declared, and in
     json.Marshal(json.Marshaler(v)), json.Unmarshal(data, json.Unmarshaler(&v)) and Println(fmt.Stringer(v)). It is
     right with all four declared (7 cases), with the JSON pair for encoding/json, with the field passed, with a named
     field, with a struct that is not generic, and for String called through the converted interface.
     2026-12-26 (H, claude/h-i116-promoted-method-source): cured in go2cs-gen, whose MethodSource now reads the promoted
     forwarders MethodSet reads (MethodSet.Forwarders); a method promoted from an embedded INTERFACE is ImplementGenerator's,
     and its class answers for it through golib's IGoPromotedMethodSource. Moved here from the open issues with its id.
     Held by GenTests' AMethodPromotedFromAnEmbeddedFieldIsInTheSource and AMethodPromotedFromAnEmbeddedInterfaceIsInItsClasssSource
     and GolibTests' AMethodPromotedFromAnEmbeddedInterfaceClosesWithoutDynamicCode. The row EmbeddedGenericPromotion, and
     a scratch program of 17 cases (an embedded sync.Mutex and time.Time, an embedded pointer, error and io.Reader, a
     reader two embeds down, a generic interface embedded, a struct that embeds both kinds) equal go run on the JIT and with
     RuntimeFeature.IsDynamicCodeSupported=false on it, where the row and 13 of the first 14 cases stopped before. No
     Native AOT build was made for it. -->

## <a id="a-write-through-a-kept-unsafe-pointer-to-a-variable-is-lost"></a>With go2cs 1.26.12.2 or earlier, a write through a kept `*unsafe.Pointer` to a variable is lost {#a-write-through-a-kept-unsafe-pointer-to-a-variable-is-lost}

**Symptom.** After `a := (*unsafe.Pointer)(unsafe.Pointer(&p))`, where `p` is a `*T`, a map, a channel, a func or a `uintptr`,
`*a = v` does not change `p`. **It is silent.** So does a function that is handed `a` and writes `*a`, and
`atomic.StorePointer` called through a func value. A read of a struct's first pointer that way,
`*(*unsafe.Pointer)(unsafe.Pointer(&s))`, answers the address of `s`. The reverse, `*(**T)(unsafe.Pointer(&up)) = &x` with `up` an
`unsafe.Pointer` variable, panics with `runtime error: dereference of a managed pointer with no address`.

**Fix.** A later go2cs, with the `go.*` packages of its release. With an older one, write `p` through its own type,
`p = (*T)(v)`, and `up = unsafe.Pointer(&x)`; read a struct's field by name.
<!-- 2026-12-27, P6 (claude/p6-i25-pointer-slot-view, issue 68): the program of row UnsafePointerKeptSlot at 1.26.12.1's behaviour
     (cf82c89f2b): 2 of the first 24 forms answer as Go does, 13 lose the write or read the wrong word, 9 panic. The next
     release's number goes in when it is known. -->

## <a id="an-array-inside-a-struct-or-an-array-and-its-own-first-element-are-unequal-as-unsafe-pointer"></a>With go2cs 1.26.12.1 or earlier, an array inside a struct or an array, and its own first element, are unequal as `unsafe.Pointer` {#an-array-inside-a-struct-or-an-array-and-its-own-first-element-are-unequal-as-unsafe-pointer}

**Symptom.** For `x` a struct with a `[4]int` field `arr`, `unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0])` is
false where Go says true. **It is silent**, and a map or a visited set keyed by `unsafe.Pointer(&x.arr)` misses a pointer
made from `x.arr[:]`. The same holds for:
- every element, not only the first: `unsafe.Add(unsafe.Pointer(&x.arr), 8)` against `unsafe.Pointer(&x.arr[1])`;
- an array that is an element of an array or of a slice: `unsafe.Pointer(&xs[0])` against `unsafe.Pointer(&xs[0][0])`, for
  `xs` a `[][3]int`;
- the struct itself, when the array is its first field: `unsafe.Pointer(&x)` against `unsafe.Pointer(&x.arr[0])`;
- `unsafe.Pointer((*[4]int)(x.arr[:]))` against `unsafe.Pointer(&x.arr)`.

Both pointers reach the right memory, and typed pointers are equal as in Go.

**Cause.** go2cs keeps such an array's elements in storage of their own, outside the struct, and the field and the element
each counted from their own.

**Fix.** Fixed in 1.26.12.2.

**Workaround on 1.26.12.1.** Compare the typed pointers, `(*[4]int)(x.arr[:]) == &x.arr`, or key the map by them.

Tracked in [#71](https://github.com/ritchiecarroll/go2cs/issues/71).
<!-- 2026-12-21, G seat claude/g-array-pointer-identity (COORD ruling 23:06Z: cure the array pointers that compare
     unequal). The seat keys typed equality and hash on where the array starts, for every box kind, and gives an array
     variable's or a window's box its element 0's order token. A field's box keeps the struct's token plus the field's
     offset: giving it the element's would break `unsafe.Pointer(&x) == unsafe.Pointer(&x.arr)`, arr the first field,
     which is right. Census (P4): 0 sites in the standard library, the atlas top 25 and client-go.
     2026-12-26 (P6, issue 71): cured in unsafe.Pointer's own identity (GoReflect.ArrayPlaces.cs): the place is found by
     walking Go's layout from what the pointer names into the array's elements, so a struct, its first array field and the
     array's first element are one place. Typed pointers keep their tokens. Guards: row ArrayPlaceIdentity, GolibTests
     ArrayPlaceTests. -->

## <a id="a-pointer-to-an-arrays-first-element-compares-unequal-to-the-arrays-pointer"></a>With go2cs 1.26.11.1 or earlier, a pointer to an array's first element compares unequal to the array's pointer converted to it {#a-pointer-to-an-arrays-first-element-compares-unequal-to-the-arrays-pointer}

`&arr[0] == (*E)(unsafe.Pointer(&arr))` is false, where Go says true, and so is the same comparison made as
`unsafe.Pointer`, for an array variable, an array on the heap or a slice's backing array. The same holds inside
`atomic.CompareAndSwapPointer`: with the slot holding `&arr[0]`, an old of
`unsafe.Pointer((*E)(unsafe.Pointer(&arr)))` does not swap, where Go swaps. Only element 0 against the whole array
differs: a read or a write through the converted pointer reaches `arr[0]`.

**Fix.** Fixed in 1.26.12.1.

**Workaround on 1.26.11.1.** Compare element pointers with element pointers, `&arr[0] == &pa[0]` for `pa := &arr`.

Tracked in [#71](https://github.com/ritchiecarroll/go2cs/issues/71).
<!-- 2026-12-26 (P6, issue 71): the entry stood under the current issues after its cure. One program, each of the four
     shapes: false with the packages of 1.26.11.1, equal to go run with those of 1.26.12.1. Guard: row ArrayPlaceIdentity,
     variables(). -->

## <a id="a-recovered-refusal-of-a-system-calls-argument-ends-the-program-at-the-next-one"></a>With go2cs 1.26.12.2 or earlier, a system call on Linux refuses a struct with an `unsafe.Pointer` field {#a-recovered-refusal-of-a-system-calls-argument-ends-the-program-at-the-next-one}

`syscall.Syscall`, `unix.Syscall` and the functions over them refuse a struct that has a field of the type `unsafe.Pointer`
that is not nil:

> `syscall: the Go request passed to native code holds a non-nil unsafe.Pointer in field data, which has no native image`

In `golang.org/x/sys/unix`, `IoctlGetEthtoolDrvinfo` and `IoctlGetEthtoolTsInfo` end this way.

A pointer to a whole array of structs that hold pointers, `&iov` of a `[2]unix.Iovec`, is not refused, but the call answers
`EFAULT`. `&iov[0]` works.

**In 1.26.12.1 and earlier**, a goroutine whose system call go2cs refused stays marked as inside the call, also when the
program recovers the panic. A deferred function that closes a file, or the first system call after the `recover`, then ends
the program with a text that does not name the cause: `runtime: entersyscall on goroutine 1 whose status is 3, not
_Grunning (2)`.

**Fix.** Fixed in the release after go2cs 1.26.12.2: the field and the array cross as in Go. Build with its packages.

**Workaround.** Declare the field with the type it points at. go2cs then copies the struct behind it for the call and back:

```go
type request struct {
	name [16]byte
	data *drvinfo // not unsafe.Pointer
	_    [16]byte
}
```

Tracked in [#214](https://github.com/ritchiecarroll/go2cs/issues/214), the array in [#192](https://github.com/ritchiecarroll/go2cs/issues/192).
<!-- 2026-12-26, P2 (J400): x/sys v0.47.0's own tests with the published 1.26.12.1, linux/amd64, and a program that asks the
     ethtool ioctl for eth0's driver with both forms of the field. Go prints the driver for both; 1.26.12.1 prints it for the
     typed one and ends with "status is 3" after recovering the other; claude/p2-j400-refused-syscall goes on after it. The
     mark is taken off in golib's NativeStructMarshal.Call (GoNativeCall.Refused); guard: GolibTests
     ARefusedArgumentLeavesTheSystemCall.
     Cured 2026-12-27 (P2): such a field crosses by its number, as an unsafe.Pointer argument does (NativeStructMarshal.Deep.cs,
     encodeNumber), and a pointer to an array as the run from its first element (Crossing). x/sys v0.51.0's two ethtool
     functions answer as in Go, and the program of issue 192 (writev and readv with a [2]syscall.Iovec).
     Guards: behavioral row UnsafePointerFieldSyscall, GolibTests NativeStructMarshalDeepTests. -->

## <a id="linux-message-header-beside-its-buffer-list"></a>With go2cs 1.26.12.1 or earlier, a message header that shares a struct with its buffer list is refused on Linux {#linux-message-header-beside-its-buffer-list}

`recvmsg`, `sendmsg`, `recvmmsg`, `sendmmsg`, `readv` and `writev`, called through `golang.org/x/sys/unix` or `syscall.Syscall`,
take a struct that names other structs. go2cs copies them to native memory for the call, and two arrangements that
work in Go end the program with a panic:

- **The header and the buffer list it names are fields of one struct**, as in `type reader struct { msg unix.Msghdr;
  iov unix.Iovec }` with `r.msg.Iov = &r.iov`. The message ends "so the two cannot be copied to native memory
  independently".
- **Two headers name elements of one buffer list, and a later header names an earlier element**, as when message 0 uses
  `&iov[2]` and message 1 uses `&iov[0]`. The message ends "an earlier element cannot join it".

In 1.26.12.1 and earlier, do not rely on `recover` here: a program that recovers the panic can end at its next system call
([why](#a-recovered-refusal-of-a-system-calls-argument-ends-the-program-at-the-next-one)).

**Fix.** Fixed in 1.26.12.2.

**Workaround on 1.26.12.1.** Allocate the header and the buffer list as separate variables, and give the messages of one call
their buffer lists in ascending order. The standard library's own network calls, and those of `golang.org/x/net`, do neither. In
1.26.11.1 and earlier, every header and buffer list was refused, with "whose field Name holds a managed reference".
<!-- Source: R's review of claude/p5-linux-message-arguments (COORD 20261222T195412Z-R.md), eight programs on the real
     kernel. The panic was raised after runtime.entersyscall, so the recovered goroutine was still marked as in a system call
     ("status is 3"). 2026-12-26 (P6, issue 94): NativeStructMarshal.Deep.cs finds a copy by the Go address of what it
     holds, and starts over with the wider pointer first. Pinned by NativeStructMarshalDeepTests; seven recvmsg, sendmsg,
     readv, sendmmsg and recvmmsg calls through x/sys v0.40.0 equal go run on linux/amd64. -->

Tracked in [#94](https://github.com/ritchiecarroll/go2cs/issues/94).

## <a id="another-packages-struct-that-embeds-a-generic-struct-does-not-give-all-its-methods"></a>With go2cs 1.26.11.1 or earlier, another package's struct that embeds a generic struct does not give you all of its methods {#another-packages-struct-that-embeds-a-generic-struct-does-not-give-all-its-methods}

**Symptom.** Package `lib` has `type Gen[T any] struct{ Name string; Val T }` with `func (g Gen[T]) Get() string`, and
`type Outer struct{ Gen[string] }`. In your package, `o.Get()` on an `Outer` does not build (CS0411 or CS1929), and neither does the
method value `f := o.Get` or the call through a pointer. For a method with a pointer receiver, `func (g *Gen[T]) Tag() string`,
the call `o.Tag()` builds and the method value `f := o.Tag` does not (CS1061).

**Fix.** Fixed in go2cs 1.26.12.1; convert the module again and build with its packages.

**Workaround on 1.26.11.1.** Name the embed: `o.Gen.Get()`, `f := o.Gen.Tag`.

Tracked in [#139](https://github.com/ritchiecarroll/go2cs/issues/139).
<!-- 2026-12-23 (account A's reviewer): sixteen small programs, windows/amd64, with the generator of row 314 and at the tag
     nuget-1.26.11.1 beside go1.26.12, the workarounds and the forms that build too. Found by the generator of embeds over
     three packages: 43 of its 48 selectors that do not build are of this kind. For the release after 1.26.12.1. -->
<!-- 2026-12-27 (C5), linux/amd64 beside go1.26.12: the entry's forms and more (row ForeignGenericEmbedMethods) are as Go with the
     published tool and packages of 1.26.12.1 and at master, and do not build with those of 1.26.11.1 (CS0411, CS0103, CS1061).
     The merge that cured it was not looked for. Issue 139. -->

## <a id="on-linux-and-macos-lines-in-os-net-syscall-and-runtime-can-be-wrong"></a>With go2cs 1.26.12.1 or earlier, on Linux and macOS, a traceback gives wrong lines in `os`, `net`, `syscall` and others {#on-linux-and-macos-lines-in-os-net-syscall-and-runtime-can-be-wrong}

**Symptom.** In a program that references the `go.*` packages and is built with `dotnet build` or `dotnet run`, the lines that a
traceback, `runtime.Caller` or `runtime.CallersFrames` gives inside a package with a build of its own for each platform are another
function's: `os.Expand` is reported at `env.go:66`, where Go has `env.go:35`, and a frame of `syscall.Syscall` can name a C# file of the
Windows build. There is **no message**. These packages are `os`, `net`, `syscall`, `runtime`, `time`, `path/filepath` and others: 43 in
all. The names of the functions are right, and so are the lines of your own code and of the other packages.

**Cause.** The build puts the symbol file of the Windows build beside the program, and the runtime read it for the Linux or macOS
build of the same package.

**Fix.** Fixed in 1.26.12.2; build with its packages.

**Workaround on 1.26.12.1.** Name the platform: `dotnet build -r linux-x64`, or `dotnet run -r linux-x64`. A `dotnet publish` of a
converted program names it by itself, and its lines are right.

Tracked in [#178](https://github.com/ritchiecarroll/go2cs/issues/178).
<!-- 2026-12-27 (P2, issue 178, found by P3: a frame of syscall.Syscall at line 1405 of the Windows build's syscall_windows.cs). A program that
     prints the frames above a callback of os.Expand, filepath.WalkDir, io.WriteString, time.AfterFunc, net/http and io.Copy, beside
     go run at 1.26.12 on linux/amd64 with the published 1.26.12.1: os.Expand, os.genericWriteTo and os.(*File).WriteTo wrong; with
     -r linux-x64, with dotnet publish and with the cure every line is Go's; the cure on macOS: hosted run 52049706535, both RIDs. Two halves:
     go.lib.targets (GoCopyPlatformSymbols) copies the platform's .pdb files beside their assemblies, and managed_impl.cs reads a
     .pdb beside the program only when its id is the assembly's. The gate is test-package-symbols.ps1's RUN arm, which read only the
     folder of the program before: with the published 1.26.12.1 and 1.26.11.1, 0 of 14 assemblies under runtimes/linux-x64 have their
     .pdb; with the cured go.lib, 14 of 14. -->

## <a id="a-testing-t-asked-for-testing-tb-at-run-time-answers-no"></a>With go2cs 1.26.12.1 or earlier, a `*testing.T` in an `any` asked for a `testing.TB` answers no {#a-testing-t-asked-for-testing-tb-at-run-time-answers-no}

**Symptom.** `tb, ok := v.(testing.TB)`, where `v` is an `any` that holds a `*testing.T`, `*testing.B` or `*testing.F`, gives `ok` false,
and a type switch does not take its `testing.TB` case. Go answers true. The same goes for a pointer to a struct that embeds a `testing.TB`.
The answer is right where the program also passes that type to a `testing.TB` parameter or variable, as `helper(t)` does.
With 1.26.12.1, an interface of the program's own that embeds `testing.TB` answers no in every case; 1.26.11.1 answers that one as Go does.

**Cause.** `testing` is written by hand in go2cs, and its `TB` had no code for a type that the converter had not seen in a conversion to it.
In 1.26.12.1, `TB` also has Go's unexported method `private`, which `T`, `B` and `F` lacked.

**Fix.** Fixed in 1.26.12.2; build with its packages.

**Workaround on 1.26.12.1.** Name the type in the switch or the assertion, `v.(*testing.T)`, or ask for an interface with the methods you
use, `v.(interface{ Helper(); Errorf(string, ...any) })`.

Tracked in [#170](https://github.com/ritchiecarroll/go2cs/issues/170).
<!-- 2026-12-26 (P2, J389). Run on linux/amd64 beside go1.26.12 with the published 1.26.11.1 and 1.26.12.1: *T, *B, *F, a struct that
     embeds TB, *T, or nothing, each asked for TB, for an interface that embeds TB, and for one with Run too. The change of 1.26.12.1 is
     b0cf25273a, which gave TB its private(). Cure: [GoType] on TB, so go2cs-gen writes its shell, and private on T, B and F.
     Guard: behavioral row TestingTBAssert. Another package's interface that embeds TB (J433) was cured by the change for a promoted
     unexported method over a package border (J415), and row TestingTBEmbed holds it. -->

## <a id="a-struct-that-holds-a-testing-t-by-value-does-not-build"></a>With go2cs 1.26.12.1 or earlier, a struct that holds a `testing.T` by value does not build {#a-struct-that-holds-a-testing-t-by-value-does-not-build}

**Symptom.** `type mockT struct{ testing.T }`, or a struct with a field of type `testing.T`, `testing.B`, `testing.M` or another struct
type of `testing`, stops the C# build with `CS0019`, "Operator '==' cannot be applied to operands of type 'testing_package.T'".

**Cause.** The generated code compares structs field by field, and the hand-written structs of `testing` had no `==`.

**Fix.** Fixed in 1.26.12.2; build with its packages.

**Workaround on 1.26.12.1.** Hold a pointer: `type mockT struct{ *testing.T }`, made with `mockT{&testing.T{}}`.
<!-- 2026-12-26 (P2, beside J389). Run on linux/amd64 beside go1.26.12: CS0019 with the published 1.26.12.1, the same and CS0117 with
     1.26.11.1; the workaround is the case holdsPointer of the guard. Cure: [GoType] on the structs of src/core/testing/testing.cs. Guard:
     behavioral row TestingTBAssert, which also holds that comparing two of them in interfaces panics as in Go.
     Left, by COORD 2026-12-27 a note alone (J434): any(testing.BenchmarkResult{N: 1}) == any(testing.BenchmarkResult{N: 1}) is true,
     and Go panics: Go's struct holds a map (Extra), and go2cs's has N and Nanoseconds alone. -->

## <a id="a-float32-constant-written-with-a-shift-can-round-differently-from-go"></a>With go2cs 1.26.12.1 or earlier, a float32 constant written with a shift can round differently from Go {#a-float32-constant-written-with-a-shift-can-round-differently-from-go}

**Symptom.** A float constant expression of literals that includes a shift or a remainder can have a slightly
different value: `var s1 float32 = 0.1 * (1 << 3) * 0.3` prints `0.24000001` where Go prints `0.24`, and
`float32(1 + 1.0/(1<<24) + 1.0/(1<<60))` prints `1` where Go prints `1.0000001`.

**Cause.** Go evaluates a constant expression exactly and rounds the result once. go2cs wrote such an expression as it
stands, and C# computes it one operation at a time and rounds at each step.

**Fix.** Fixed in 1.26.12.2; convert again with it.

**Workaround on 1.26.12.1.** Write the shifted operand as its value (`8` for `1 << 3`).

Tracked in [#52](https://github.com/ritchiecarroll/go2cs/issues/52).
<!-- 2026-12-01, i9 (P3's read of 2f58bed471, item 5; COORD 20261201T093842Z and 150553Z): the shift alone. The fold
     admitted + - * / only, identical at nuget-1.26.11.1. Measured at the i9 deferred-consts tip with a built probe:
     C# 0.24000001 1 0.24 against Go 0.24 1.0000001 0.24, the last without a shift.
     Cured 2026-12-26 (lane R, claude/r-i9-shift-float32-constant): literalFloatConstFold.go's isLiteralConst admits
     Go's integer operators, and the expression folds where C#'s steps miss Go's value. Row LiteralFloatConstFold and
     TestLiteralFloatConstWithIntegerOperationFolds hold it; the pin of the open entry is gone with it. -->

## <a id="on-windows-fsnotify-v19-or-older-stops-at-its-first-event"></a>With go2cs 1.26.12.1 or earlier, on Windows, fsnotify v1.9 or older stops at its first event {#on-windows-fsnotify-v19-or-older-stops-at-its-first-event}

**Symptom.** A program that watches files with `github.com/fsnotify/fsnotify` v1.9.0 builds and starts, and ends at the first
change it sees, with a panic that names `backend_windows.go`:

```
panic: slice header not committed: a SliceHeader stored over a []uint16 names no slice the managed runtime can build,
because its Data names an element of a Byte[] (uintptr)
```

The panic is on fsnotify's own goroutine, so the program can't recover it. go2cs 1.26.11.1 stops at the first event too, with
another panic, and does so with v1.10 as well.

**Cause.** fsnotify v1.5 to v1.9 make the file's name by storing the address of a byte in their buffer into the header of a
`[]uint16`. go2cs did not build a slice of one element type over an array of another that way. fsnotify v1.10 uses
`unsafe.Slice`, which works.

**Fix.** Fixed in 1.26.12.2; build with its packages. Such a slice now views the array's own memory,
as in Go, when neither element type holds a reference. One that does, such as a string or a pointer, is still refused by name.

**Workaround on 1.26.12.1.** Update the module before you convert: `go get github.com/fsnotify/fsnotify@v1.10.1`. It is often there through
another module, such as viper; `go list -m github.com/fsnotify/fsnotify` shows the version in use.

Tracked in [#109](https://github.com/ritchiecarroll/go2cs/issues/109).
<!-- 2026-12-25 (H, January): one program (watch a folder, write a file, print the event) beside go run on go1.26.12,
     windows/amd64, Release. v1.9.0: the panic above with the packages of 1e78772c53 and of 90b6bccf64, "cannot read native
     memory as fsnotify.watch" with 1.26.11.1. v1.10.1: equal with 90b6bccf64, the 1.26.11.1 panic with 1.26.11.1. v1.5.4 to
     v1.8.0 read, not run: the same reflect.SliceHeader; v1.4 casts to an array pointer and was not run. The program is
     windows-overlapped-06 of the branch claude/h-probe-programs.
     2026-12-26 (H, claude/h-i66-header-over-bytes): cured in golib's SliceHeaderBox.OnHeaderStore, moved here from the open
     issues with its id. The program equals go run with v1.9.0 and with v1.10.1, five runs each, and so does one that writes
     300 files while another goroutine collects (names equal in five runs). Held by GolibTests' HeaderWriteThroughTests
     (ANumberInAnArrayOfBytesIsViewedAsUint16s, red before with the message above) and the row HeaderStoreCommits. -->

## <a id="on-windows-a-native-aot-program-that-makes-a-callback-while-a-package-initializes-stops-at-its-start"></a>With go2cs 1.26.12.1 or earlier, on Windows, a Native AOT program that makes a callback while a package initializes stops at its start {#on-windows-a-native-aot-program-that-makes-a-callback-while-a-package-initializes-stops-at-its-start}

**Symptom.** In a Native AOT executable, `syscall.NewCallback`, or `NewCallback` of `golang.org/x/sys/windows`, panics with
"compileCallback: no native code for callback type" when an `init` function or a package variable's initializer of a package
outside the standard library calls it. On the JIT it works, as in Go. `modernc.org/libc` makes such a callback in an `init`,
so a program that uses `modernc.org/sqlite` stops at its start when it is published with Native AOT for Windows.

**Cause.** A Native AOT executable ran each package's initialization from the package's own module initializer, before `main`'s
entry point could, and the native code for the callback was registered by a later one.

**Fix.** Fixed in 1.26.12.2: the packages wait for the entry point, which initializes them in Go's order,
as on the JIT. Build with its packages; what go2cs 1.26.12.1 converted need not be converted again.

**Workaround on 1.26.12.1.** Publish without Native AOT, or make the callback on first use rather than while the package
initializes: a call from `main`, or from a function it calls, works.

Tracked in [#161](https://github.com/ritchiecarroll/go2cs/issues/161).
<!-- 2026-12-23 (COORD), win-x64, packages 1.26.12.1-ci.51355785113: ritchiecarroll/sqlite-cs's demo publishes (684 MB) and
     exits 2 from modernc.org/libc.init.2. A small module, the callback in an init: exit 2; the same call from main: works,
     and so do the order of three packages' init functions and a type assertion in one. go-sqlite3's demo, native with cgo,
     prints what Go prints. golib's builtin.initLibrary runs a package at once when no program has registered yet, and ILC
     runs the libraries' module initializers before the program's. 1.26.11.1 initializes from module initializers on the JIT
     too. For the release after 1.26.12.1 (J66).
     2026-12-26 (H, claude/h-i118-aot-init-order): cured in golib, builtin.initLibrary, which now asks whether the entry
     assembly holds a Go program (GoProgramAttribute, on it since 1.26.12.1) and then leaves the initialization to
     runProgramInit. Moved here from the limits of package initialization. Row WindowsCallbackInInit, run on
     the JIT with a startup hook that runs the imported package's module initializer first, as Native AOT does, and with
     RuntimeFeature.IsDynamicCodeSupported=false: the panic above before the cure, Go's output after it. The native proof
     is TestSyscallNewCallbackNativeAot's line "made in another package's init", which runs hosted only. -->

## <a id="a-windows-callback-that-takes-a-pointer-gets-a-wrong-one"></a>With go2cs 1.26.12.1 or earlier, a Windows callback that takes a pointer gets a wrong one {#a-windows-callback-that-takes-a-pointer-gets-a-wrong-one}

**Symptom.** On Windows, a func given to `syscall.NewCallback`, or to `NewCallback` of `golang.org/x/sys/windows`, has a parameter
that is a pointer: `*uint16`, a pointer to a struct, or `unsafe.Pointer`. Go hands it the address that Windows passed:

```go
cb := syscall.NewCallback(func(name *uint16) uintptr {
	if name == nil {
		return 1 // Go does not come here, C# does
	}
	fmt.Println(*name)
	return 1
})
enumSystemLocales.Call(cb, 1)
```

The program builds. A comparison with `nil` can give the wrong answer with no error, as here. Any other use of the parameter
stops the program with "Fatal error. System.AccessViolationException", which `recover` cannot catch. A parameter of another
kind, such as `uintptr`, `int32` or `windows.Handle`, is right.

**Cause.** A Go pointer is an object in C#. The code that passes a callback's arguments on took the address from Windows for a
reference to such an object, which it is not.

**Fix.** Fixed in 1.26.12.2: the pointer is made from the address, and a kind of parameter that cannot be
made is refused by name where `NewCallback` is called. Build again with its packages.

**Workaround on 1.26.12.1.** Declare the parameter as `uintptr` and make the pointer inside:

```go
cb := syscall.NewCallback(func(arg uintptr) uintptr {
	name := (*uint16)(unsafe.Pointer(arg))
	fmt.Println(*name)
	return 1
})
```

Tracked in [#205](https://github.com/ritchiecarroll/go2cs/issues/205).
<!-- 2026-12-27 (H, J416, COORD 20261227T011954Z; found while curing issue 161). Old: run on windows/amd64 beside go1.26.12 with the
     published go2cs 1.26.11.1 and 1.26.12.1 and their packages, and with master d8482508bf, all three the same. Three
     programs, exit 0 in Go: func(name *uint16) from EnumSystemLocalesW, where `name != nil` reads false and `*name` ends the
     program; func(f uintptr, q *pair) from EnumTimeFormatsEx, whose q is a Go struct passed as the LPARAM: `q != nil` reads
     true and `q.a` ends it; the same with q an unsafe.Pointer, where the comparison with nil ends it. The workaround equals
     Go in a program with the first two, on all three. The cause is goCallbackFromWord in syscall_windows_callback_impl.cs:
     Unsafe.ReadUnaligned<T> of the native word with T a class.
     2026-12-27 (H, claude/h-j416-callback-pointer): cured there (GoCallbackPointer<T>) and in go2cs-gen
     (NewCallbackShapeGenerator, which names each pointee type for Native AOT). Moved here from the open issues with its id.
     Row WindowsNewCallback, GolibTests CallbackPointerRefusalTests, TestSyscallNewCallbackNativeAot's "pointer parameters"
     line. No Native AOT build was made for it. -->

## <a id="on-linux-arm64-x-sys-unix-getpid-stops-the-program"></a>With go2cs 1.26.12.1 or earlier, `Getpid` and similar calls of `golang.org/x/sys/unix` stop a Linux arm64 program {#on-linux-arm64-x-sys-unix-getpid-stops-the-program}

**Symptom.** A program converted for `linux/arm64` builds, and ends with a `NotImplementedException` that names `RawSyscallNoError`
or `SyscallNoError` where it, or a module it uses, calls one of the functions of `golang.org/x/sys/unix` that cannot fail:
`Getpid`, `Getppid`, `Getuid`, `Geteuid`, `Getgid`, `Getegid`, `Getresuid`, `Getresgid`, `Gettid`, `Umask`, `Sync` and `Exit`. The conversion warns of both names with
`GO2CS2012`. On `linux/amd64` the calls work.

**Fix.** Fixed in 1.26.12.2; convert again with it.

**Workaround on 1.26.12.1.** Call the standard library's: `os.Getpid()`, `os.Getuid()`, `syscall.Umask(mask)` and the others of
those names in `os` and `syscall`.
<!-- 2026-12-26 (P1, claude/p1-jan-arm64-noerror). x/sys v0.36.0, unix/asm_linux_arm64.s: the two functions issue SVC themselves,
     and only amd64's form was known (asmRawSyscallNoErrorBlocks, src/go2cs/asmTrampolines.go). Seen as the warning of a conversion
     for linux/arm64 at a6dc9887b8; held by TestAsmNoErrorBlocksForwardOnArm64. -->

## <a id="rawsyscallnoerror-of-a-call-that-fails-gives-minus-one"></a>With go2cs 1.26.12.1 or earlier, `RawSyscallNoError` of `golang.org/x/sys/unix` gives another number for a call that fails {#rawsyscallnoerror-of-a-call-that-fails-gives-minus-one}

**Symptom.** A program that calls `unix.RawSyscallNoError` or `unix.SyscallNoError` itself, with a system call that fails, reads the
first result -1 and the second 0, with no error. Go gives the kernel's answer: `r1, r2 := unix.RawSyscallNoError(unix.SYS_CLOSE,
^uintptr(0), 0x77, 0x88)` is -9, the negated error number, and 0x88 on `linux/amd64` or 0x77 on `linux/arm64`. A call that succeeds
is right, and so are the functions of `unix` that use the two, such as `Getpid`.

**Fix.** Fixed in 1.26.12.2; convert again with it.

**Workaround.** Call `unix.RawSyscall` or `unix.Syscall`, and read the error from the third result.
<!-- 2026-12-26 (P1, claude/p1-jan-noerror-failure; J402, found by the A reviewer of claude/p1-jan-arm64-noerror by reading). The
     forwarder dropped the errno (writeAdaptedForwarder, src/go2cs/visitFuncDecl.go). Guards: TestAsmTrampolinesForwardByShape and
     TestAsmNoErrorBlocksForwardOnArm64; GolibTests LinuxRawSyscallR2Tests for syscall's own rawSyscallNoError. arm64's 0x77 is
     the reviewer's reading of the kernel's registers; no program ran there. -->

## <a id="a-generic-function-with-the-constraint-error-does-not-take-a-pointer"></a>With go2cs 1.26.12.1 or earlier, a generic function with the constraint `error` does not take a pointer {#a-generic-function-with-the-constraint-error-does-not-take-a-pointer}

**Symptom.** A generic function whose constraint is the built-in `error`, `func show[T error](e T) string`, fails to
build with CS0311 where it is given a pointer, such as `show(&APIError{})` or `parse[*APIError](raw)`, and its body
uses the value as an error: it calls its `Error` method, or returns or passes it as an `error`. The function's own
package and another package's call are alike. A type that is not a pointer builds, and so do the usual lookup helpers,
`errors.AsType[*APIError](err)` and an `As[T error](err error) (T, bool)` over `errors.As` or a type assertion.

**Fix.** Fixed in 1.26.12.2; convert again with it: a pointer works there as a type argument under `error`, as under any other interface.

**Workaround on 1.26.12.1.** Where the value is an argument, name `error` as the type argument: `show[error](&APIError{})`. Where the
type itself matters, as in `parse[*APIError](raw)`, give the constraint a name in the function's package,
`type failure interface{ error }`, and declare the function with `[T failure]`.

Tracked in [#131](https://github.com/ritchiecarroll/go2cs/issues/131).
<!-- 2026-12-24 (P1, COORD 20261224T230821Z; the cure is J239). Found in traefik v3.7.16: lego v5.5.2's DNS provider rage4,
     parseErrorNEW[T error]. Built on linux at e4bcd6b25e with small programs: show, parse and a library's Show and Wrap
     are CS0311; a value type at show and the library's Show, errors.AsType, As, Find and Is in the program, As and Find in
     a library, and both workarounds in the program and through a library equal Go. 1.26.11.1's converter and packages
     fail the same way on show and parse. shapeWitnessConstraint (src/go2cs/shapeWitness.go) admits a named interface of a
     package only. Of the 471 modules in the module cache of traefik and etcd, three declare such a function outside
     tests: lo's ErrorsAs and sacloud's asType, which build, and rage4.
     2026-12-26 (P1, claude/p1-jan-error-constraint; J239): cured. A package declares error's witnesses for its own
     generics, since no package declares error (shapeWitness.go, nonSelfConstraintProxy.go). Row ErrorConstraint, red with the
     converter of a6dc9887b8. The entry moved here from the open ones, its cause left out. -->

## <a id="the-address-of-a-field-behind-a-nil-pointer-does-not-panic"></a>With go2cs 1.26.12.2 or earlier, the address of a field behind a nil embedded pointer does not panic {#the-address-of-a-field-behind-a-nil-pointer-does-not-panic}

**Symptom.** With `type leaf struct{ n int }`, `type branch struct{ leaf }` and `type tree struct{ *branch }`, a zero
`tree` named `t` and `func (l *leaf) IsNil() bool { return l == nil }`, `t.IsNil()` is false. In Go the call panics with
a nil pointer dereference, because the receiver is the address of a field behind the nil `t.branch`. It is silent where
the method never reads its receiver. The same holds for `&t.leaf` and `&t.n`, for `f := t.IsNil`, for a method
expression, and for a call through an interface that holds `&t`. `go t.IsNil()` panics in the new goroutine and not at
the statement, so a `recover` around the statement does not see it.

**Fix.** Fixed in the release after 1.26.12.2, except for [a method bound on a nil pointer
variable](#a-method-bound-on-a-nil-pointer-panics-at-the-call).

**Workaround on 1.26.12.2 or earlier.** Test the embedded pointer, `t.branch != nil`, before the call or before you take the address.
<!-- 2026-12-26 (P6, J378): a struct's constructor sets a nil pointer field to a box that is nil, and `of` gave a view of it.
     `of` on such a box now panics, and a bound, deferred or spawned method takes `.nilcheck()` on the pointer its value embed
     lies behind. Pinned by the row PromotedNilEmbedded, red at 41428c7ddc. -->

## <a id="reflect-gives-a-nil-unsafe-pointer-as-a-nil-interface"></a>With go2cs 1.26.12.2 or earlier, `reflect` gives a nil `unsafe.Pointer` as a nil interface {#reflect-gives-a-nil-unsafe-pointer-as-a-nil-interface}

**Symptom.** `reflect.ValueOf([]unsafe.Pointer{nil}).Index(0).Interface() == nil` is true, and `%T` of the result prints
`<nil>`. In Go the interface holds an `unsafe.Pointer` that is nil: the comparison is false, and `x.(unsafe.Pointer)`
succeeds. It is silent. The same holds for a field, a map's value, `reflect.Zero`, the result of `Call`, and for a store
by `reflect` of such a value into an interface. A defined type, `type handle unsafe.Pointer`, is right.

**Fix.** Fixed in the release after 1.26.12.2.

**Workaround on 1.26.12.2 or earlier.** Test `v.IsNil()` before `v.Interface()`, and use `any(unsafe.Pointer(nil))` where it is true.
<!-- 2026-12-26 (P6, J377): GoReflect.CanonicalNilPointer looked for a NilInstance on the unsafe.Pointer class, which has none.
     Pinned by section 11 of the row ReflectTypedNilInterface, red at 41428c7ddc. -->

## <a id="a-package-named-like-the-directory-below-it-is-taken-for-the-package-there"></a>With go2cs 1.26.12.2 or earlier, a package named like the directory below it is taken for the package there {#a-package-named-like-the-directory-below-it-is-taken-for-the-package-there}

**Symptom.** A program imports two packages, one in the directory of the other, and both have the inner directory's name. In
`k8s.io/client-go`, `discovery/cached` is `package memory` and holds a directory `memory` that is `package memory` too. The build
stops with `error CS0433: The type 'memory_package' exists in both`, or with errors that say one package has no such member. A
program that imports one of the two builds.

**Cause.** go2cs keeps the directory of a package named unlike it, so the outer package was the class `memory_package` in the
namespace `discovery.cached`. That is where the inner one is.

**Fix.** Fixed in the release after 1.26.12.2: the namespace of the outer package is marked, `discovery.cachedΔ`. C# code that names the
outer package has to say the new name. One case stays: an inner directory that is a Go module of its own, with its own `go.mod`,
is not seen from the outer package, and the two still clash.

**Workaround on 1.26.12.2 or earlier.** Import one of the two in each program. Where the module is yours, rename one of the packages.
<!-- 2026-12-27 (P4 found it; P6, J412). client-go-cs, 55 modules, 1,107 packages: 28 are named unlike their directory, one of them
     has such a directory below, discovery/cached. The standard library has none. Guards: behavioral test ParentNamedAsChild,
     TestAPackageNamedLikeItsChildDirectoryIsMarked (which pins the module of its own). -->

## <a id="a-type-with-thousands-of-methods-takes-the-c-compiler-very-long"></a>With go2cs 1.26.11.1 or earlier, a type with thousands of methods takes the C# compiler very long {#a-type-with-thousands-of-methods-takes-the-c-compiler-very-long}

**Symptom.** The build of a converted module seems to hang on one project, with the C# compiler busy on one processor core
and no message. The known case is `service/ec2` of the AWS SDK for Go, version 1 (`github.com/aws/aws-sdk-go`), whose
client type has more than two thousand methods. It does finish, without an error, but that one package takes about an hour
on a four-core machine. A type with a few hundred methods adds seconds.

**Cause.** For each type, go2cs generates a lookup from a method's name to the method, written as one `switch` with a case
for every method. The C# compiler checks each case against the others, and the time this takes grows much faster than the
number of cases.

**Fix.** Fixed in go2cs 1.26.12.1; build with its packages. The same package takes a few minutes on that machine.

**Workaround on 1.26.11.1.** Let the first build run: a later build in the same configuration compiles the package again
only when it changes.
<!-- 2026-12-23 (P2, row 7 of the .5 proof): aws-sdk-go converted at 65e2f23e4c, cloud box, 4 cores, 846 projects;
     service/ec2 (2,227 methods) ended by itself after 60 minutes with 0 errors, one thread at 100 %, three stacks the same:
     SwitchBinder -> CheckRedundantPatternsForSwitchStatement -> CheckOrAndAndReachability -> DecisionDagBuilder.
     Go2cs-gen's MethodSet.cs wrote `switch ((method, pointer))` with `case ("Name", true):`, two tests a case. The same
     switch in one file: 125 cases 2.6 s, 250 5.2 s, 350 10.3 s, 500 27.2 s; as `switch (method)` with `case "Name" when
     pointer:`, 500 cases 1.3 s, 1,000 2.0 s, 2,300 4.9 s. 1.26.11.1 writes the same switch (read, not timed). Next in
     Go's sources: sagemaker 1,183 (built), connect 891, iot 883; the library's largest set has 158 cases.
     Cured by train 39, merges 9ebf56a538 (row 345) and 050431475d (row 344): ec2 in 211 s on that box
     (20261223T221836Z-P2). Moved here from the open issues with its id, 2026-12-23 (C2). -->

## <a id="a-float-that-does-not-fit-the-integer-type-converts-to-another-value-than-in-go"></a>With go2cs 1.26.12.2 or earlier, a float that does not fit the integer type converts to another value than in Go {#a-float-that-does-not-fit-the-integer-type-converts-to-another-value-than-in-go}

**Symptom.** `uint32(f)` with a negative `f`, or a conversion of a float that is too large, infinite or NaN, can give another
value than Go, **with no message**: the nearest value of a type of 32 or 64 bits, the low bits of the nearest `int32` for a
type of 8 or 16 bits, and 0 for NaN. For `f := -1.0`, `uint32(f)` is 0; Go on amd64 gives 4294967295.

**Fix.** Fixed in the release after 1.26.12.2; convert again with it. The value is then the one Go gives on the machine the
program runs on. Go's specification leaves it to the compiler, and Go on arm64 gives other values than on amd64, so a program
that depends on it is not portable in Go either.

**Workaround on 1.26.12.2 or earlier.** Convert a value that fits `int64` through it, `uint32(int64(f))`, which gives what Go gives on
amd64. Test for NaN, infinity and larger values before you convert. Leave `uint64(f)` as it is where `f` can be 2^63 or more.

Tracked in [#47](https://github.com/ritchiecarroll/go2cs/issues/47).
<!-- 2026-12-23 (C4): Go's test/convert5.go, linux/amd64 at 35cdde844d and with the published 1.26.11.1 beside go1.26.12: -1.0 to
     uint32, uint64, uint and uintptr; 5e9 to types of 32 bits and fewer; 1e300, infinity, NaN to int, int32, int64. Cured
     2026-12-26 (R, issue 47): golib's trunc for the cast, which .NET saturates, and in reflect's Convert. -->

## <a id="a-pointer-to-a-struct-that-embeds-an-interface-does-not-meet-a-constraint"></a>With go2cs 1.26.12.1 or earlier, a pointer to a struct that embeds an interface does not build as a type argument {#a-pointer-to-a-struct-that-embeds-an-interface-does-not-meet-a-constraint}

**Symptom.** A generic function or type with a method constraint, `func show[T Namer](x T) string`, fails to build with
CS1929 where its type argument is a pointer to a struct that has the constraint's method only from an interface it
embeds: `show(&item{n, 1})` with `type item struct { Namer; id int }`. Depending on the shape, the error is in the
project's `package_info.cs` or in a generated file, and a struct that is generic itself may be refused with
[`GO2CS2013`](DiagnosticCodes.md) instead. The struct's value as the argument builds, and so does a pointer to a struct that
gets the method from an embedded struct.

**Fix.** Fixed in 1.26.12.2; convert again with it: the pointer calls the method on the embedded interface, as Go does.

**Workaround on 1.26.12.1.** Declare the method on the struct, `func (i *item) Name() string { return i.Namer.Name() }`. Where
the type argument need not be the pointer type, pass the value, `show(item{n, 1})`, or name the interface,
`show[Namer](&item{n, 1})`.
<!-- 2026-12-26 (P1, claude/p1-jan-proxy-embedded-iface). Found while the converter's own witness probes were widened; no
     module is known to have it. Built on linux at a6dc9887b8: the proxy, the pair witness and the dynamic witness each called
     the method on the box (CS1929), and the three workarounds equal Go for a plain argument, a slice, a function that
     returns its slice, and a generic type over a slice. 1.26.11.1's converter and runtime stop with CS1929 too. Cured in
     go2cs-gen (ImplementGenerator.cs ProxyReceiver, MethodSet.cs) and in shapeWitness.go. Row
     ConstraintStructEmbeddedInterface. -->

## <a id="a-func-literal-in-a-type-switch-guard-loses-its-writes"></a>With go2cs 1.26.11.1 or earlier, a func literal called in a type switch guard loses its writes to a captured variable {#a-func-literal-in-a-type-switch-guard-loses-its-writes}

**Symptom.** A type switch's guard calls a func literal that assigns a variable of the enclosing function, as in
`switch v := func() any { i = 2; return C{i} }().(type)`. After the switch starts, the converted program still sees
the old value of `i`: printing `v.n, i` in the case prints `2 1` where Go prints `2 2`.

**Cause.** go2cs emits the assignment inside the func literal as a new declaration (`nint i = 2;`), so the write goes
to a local of the lambda instead of the captured variable. A func literal outside a type switch guard converts as it
should.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The same loss in the init of an `if`, `switch` or type switch that is a call
(`if use(func() { i = 2 }); i == 2`), and in a type switch's `:=` init, is fixed with it.

**Workaround on 1.26.11.1.** Call the func literal in its own statement first: `x := func() any { i = 2; return C{i} }()` and then
`switch v := x.(type)`.
<!-- P1, 2026-12-01: found while writing the type switch guard rows on claude/p1-method-value-binding (COORD
     065120Z MUST-FIX 1), present at base ca02500c74. COORD 065120Z: new finds in this area go to Known issues unless
     they regress master. Measured: the converted probe prints 2 1, go run 2 2. Pinned by
     TestClosureInATypeSwitchGuardDeclaresItsAssignment (refRootedMethodValueHoist_test.go), made to fail once by
     changing its wanted line. -->
<!-- 2026-12-22: cured, moved here from the open issues with its id; the entry's text is P1's
     (claude/p1-statement-known-issues), the walk (visitInit) came with claude/c2-shadow-literal-assign. Held by
     TestClosureInATypeSwitchGuardAssignsTheCapturedVariable and the ShadowInitializerAssign and ClauseFuncLiterals rows. -->

## <a id="a-self-referential-func-local-reports-the-named-type"></a>With go2cs 1.26.12.2 or earlier, a local from a function of a self-referential func type reports the named type {#a-self-referential-func-local-reports-the-named-type}

**Symptom.** A `:=` local takes a function or method value whose signature leads back to a package func type, as
`st := lexStart` does beside `type stateFn func(*lexer) stateFn`, or `pp := pingStart` beside `type ping func(*lexer)
pong` and `type pong func(*lexer) ping`. Go gives the local the unnamed func type. The converted program gives it the
named one, so once the local is put in an interface it reports the wrong type: `fmt.Printf("%T", st)` prints
`main.stateFn` where Go prints `func(*main.lexer) main.stateFn`, and `switch any(st).(type)` takes the `case stateFn`
arm where Go takes `case func(*lexer) stateFn`. Nothing reports it. A program that returns such a local as
`func(*lexer) stateFn`, puts it in a slice of that type or assigns a variable of that type to it does not build (`CS0029`).

**Fix.** Fixed in the release after 1.26.12.2; convert again with it. A local that is only called, assigned and compared
with `nil`, as in a state machine's loop, is still declared with the named type, which no use of it can show
([Value-Receiver Delegates](ConversionStrategies-Reference/value-receiver-delegates.md)).

**Workaround on 1.26.12.2 or earlier.** Declare the local with its type written out: `var st func(*lexer) stateFn = lexStart`, or
`var pp func(*lexer) pong = pingStart`. Calls through the local and reassignments into it behave as in Go either
way; only the `:=` local's dynamic type differs, so the symptom needs the local itself in an interface.

Tracked in [#46](https://github.com/ritchiecarroll/go2cs/issues/46).
<!-- C2, 2026-12-01. Found by P3 (163608Z NIT on claude/c2-methodvalue-local-type; probe c2mv2/pb), ruled a Known issue
     entry on this branch by COORD 171322Z. Measured by C2 on a throwaway probe (deleted): go run printed
     `func(*main.lexer) main.stateFn` / unnamed arm and `func(*main.lexer) main.pong` / unnamed arm; the converted
     program, built for linux, printed `main.stateFn` / `case stateFn` and `main.ping` / `case ping`. Emission:
     `stateFn st = lexStart;` and `ping pp = pingStart;`, the same before and after the method-value cure.
     Pins: TestMethodlessFuncTypeNameNeverTypesALocal (methodlessFuncTypeLocal_test.go, `stateFn state = `) and, on
     claude/c2-methodvalue-local-type, TestMethodValueLocalTakesTheUnnamedDelegate (`stateFn state = ` and
     `ping pp = pingStart;`).
     Workaround measured by C2 2026-12-01 (COORD 185318Z, after P3's 185456Z NIT), throwaway probes deleted: with the
     explicit type, go run and the linux-built C# both print `func(*main.lexer) main.stateFn` / unnamed arm / 3, and
     `func(*main.lexer) main.pong` / unnamed arm / 4. Emission: `Func<ж<lexer>, stateFn> st = lexStart;` and
     `st = builtin.NilSafeDelegateConversion<Func<ж<lexer>, stateFn>, stateFn>(st(l));`, the same from the
     converters at master 4e3850f0b8 and at 3c2da96457. An earlier note that this form made the conversion exit 1 was
     the probe's environment: that run used the host's go 1.24.7 against the probe's `go 1.26` go.mod, and
     the package load refused it ("go.mod requires go >= 1.26"). Rerun the same way, it fails the same way, and
     under the 1.26.11 toolchain it converts with exit 0 on three converters.
     Cured 2026-12-26 (R, issue 46): stateFuncLocalType (typeNameResolution.go) keeps the named delegate only where
     each use calls it, assigns it, compares it with nil or discards it. Guard: row
     DefinedFuncTypeIdentity, statelocal.go. -->

## <a id="on-macos-a-system-call-by-its-number-ends-the-program"></a>With go2cs 1.26.12.2 or earlier, a system call by its number ends the program on macOS {#on-macos-a-system-call-by-its-number-ends-the-program}

**Symptom.** On macOS the program ends with exit code 139 and no message at

```go
_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, arg)
```

The same for `Syscall6`, `Syscall9`, `RawSyscall` and `RawSyscall6`, with any number, and for the functions of these names in
`golang.org/x/sys/unix`. `pty.Open` and `pty.Start` of `github.com/creack/pty` make such a call. Linux is not affected.

**Cause.** On macOS go2cs reaches the system through the C library, and these functions took the number for the address of a C
function.

**Fix.** Build with the packages of a later release; no new conversion is needed. `SYS_FORK` and `SYS_VFORK` are refused there with a
message, because .NET cannot continue in a process made by `fork`: use `os/exec`, `os.StartProcess` or `syscall.ForkExec`.

**Workaround.** Call the function that has the system call's name: `syscall.Kill(pid, sig)` for `SYS_KILL`, and for `SYS_IOCTL`
the ones of `golang.org/x/sys/unix`, such as `unix.IoctlGetTermios(fd, unix.TIOCGETA)`. Those go to the C library by name.

Tracked in [#180](https://github.com/ritchiecarroll/go2cs/issues/180).
<!-- 2026-12-27 (P1, J432; COORD 20261227T041312Z). Found by the row UnixChildAttributes, whose first step is an ioctl by number:
     exit code 139 with no output on osx-x64 (run 52052332504). go2cs 1.26.11.1 has the same lines, read, not run. The
     relatives, x/sys/unix's names (its assembly jumps to syscall's) and creack/pty v1.1.18 (ioctl.go:14, pty_darwin.go) are read
     too. The workaround: the README walkthrough's program asks unix.IoctlGetTermios through fatih/color, and release-smoke ran
     it with the packages of 1.26.12.1 on osx-x64 and osx-arm64, equal to go run (run 51875726870, arm D-walkthrough).
     The cure (P1, claude/p1-i14-macos-signals): callTrap in src/core/syscall/darwin/syscall_darwin_impl.cs; GolibTests
     DarwinSyscallBracketTests (ASystemCallByNumber, ForkByNumberIsRefused) and LibcCallDispatchTests. -->

## <a id="on-linux-an-inherited-ignored-sigquit-stays-ignored"></a>With go2cs 1.26.12.2 or earlier, a program that a shell script starts with `&` ignores SIGQUIT {#on-linux-an-inherited-ignored-sigquit-stays-ignored}

**Fixed in the release after 1.26.12.2.** As in Go, an inherited ignore is now kept for SIGHUP and SIGINT only: `kill
-QUIT` ends the program with status 2, `signal.Ignored` answers false for the other signals, and on Linux a program
started with SIGTERM ignored ends on SIGTERM. On macOS that last case is unchanged. What follows describes 1.26.12.2 and
earlier.

A shell script starts a command with `&` so that it ignores SIGINT and SIGQUIT. A Go program takes SIGQUIT back: `kill
-QUIT` prints the goroutine stacks and ends it with status 2. A converted program goes on ignoring SIGQUIT:

```go
package main

import ("fmt"; "time")

func main() { fmt.Println("up"); time.Sleep(8 * time.Second); fmt.Println("still here") }
```

With `prog & sleep 1; kill -QUIT $!; wait $!` in a script, Go ends after one second with status 2, and the converted
program prints `still here` and ends with status 0. SIGINT is ignored by both, and a program started without `&` behaves
as in Go.

A later go2cs does as Go does: re-convert with it and build with its packages.

**To avoid it**, put `set -m` before the command in the script, or handle the signal in the program with `signal.Notify(c,
syscall.SIGQUIT)`. Both work.

Tracked in [#57](https://github.com/ritchiecarroll/go2cs/issues/57).
<!-- 2026-12-23, C1, linux-x64 at dbcca8e098 (the signal.Notify form at 6c4e43450c), each against the Go binary; found when
     os/exec's TestWaitInterrupt/SIGQUIT waited for ever in a run started with `&`. Cause: .NET installs SIGINT, SIGQUIT and
     SIGCONT at start-up and leaves one that is ignored alone; src/core/runtime/linux/signal_posix_impl.cs kept the ignore
     until Notify for all three, and Go does so for SIGHUP and SIGINT only. macOS not run: its own file
     (runtime/darwin/signal_posix_darwin_impl.cs) reads the same. Linux: 2026-12-26 (P1, claude/p1-jan-inherited-signals), the row
     InheritedSignalDispositions equals Go, SIGQUIT included. macOS: 2026-12-26 (P1, claude/p1-i14-macos-signals), the row
     UnixSignalState. Both ways round: row
      InheritedIgnoredSignals (P4). -->

## <a id="a-command-started-on-a-terminal-of-its-own-is-refused"></a>With go2cs 1.26.12.2 or earlier, a command started on a pseudo-terminal or as another user is refused {#a-command-started-on-a-terminal-of-its-own-is-refused}

**Symptom.** `cmd.Start` returns `fork/exec /usr/bin/sh: posix_spawn seam: SysProcAttr.Setctty is not supported`, and
nothing is started; `errors.Is(err, errors.ErrUnsupported)` is true. You meet it with `pty.Start` of
`github.com/creack/pty`, and with what is built on it: terminal programs, and tests that drive a command through etcd's
`expect` package or one like it.

These fields of `syscall.SysProcAttr` are refused the same way, each by its name: `Credential` (a command run as another user),
`Chroot`, `Ptrace`, `Setctty` and `Noctty`, and on Linux `Pdeathsig`, `Cloneflags`, `Unshareflags`, the user and group ID mappings,
`AmbientCaps` and `UseCgroupFD` too. `Setpgid` and `Setsid` work.

**Cause.** .NET cannot continue in a process made by `fork`, so go2cs starts commands with `posix_spawn`, which has no
form of these requests. It refused them rather than start the command without them. In a later go2cs the new process makes Go's own
system calls without any .NET code: re-convert with it and build with its packages.

**Workaround.** Start the command on the pseudo-terminal without making it the command's controlling terminal:

```go
f, err := pty.StartWithAttrs(cmd, size, &syscall.SysProcAttr{Setsid: true}) // not pty.StartWithSize(cmd, size)
```

The command then sees a terminal of that size, and reads and writes it as in Go. It has no controlling terminal, though: it cannot
open `/dev/tty`, and a Ctrl-C written to `f` does not interrupt it. For the other fields on Linux, let a system
program make the change: `setpriv --reuid=65534 --regid=65534 --clear-groups cmd` for `Credential`, `setpriv --pdeathsig TERM cmd` for
`Pdeathsig`, `unshare` for the namespaces. A module that calls `pty.Start` itself, as etcd's `expect` does, has no
workaround but a change in its code.

Tracked in [#108](https://github.com/ritchiecarroll/go2cs/issues/108).
<!-- 2026-12-25 (P1, claude/p1-fri-two-entries; COORD 20261225T061044Z). The refusals: unsupportedSysProcAttrField in
     src/core/syscall/linux/exec_unix.cs and src/core/syscall/darwin/exec_libc2_impl.cs, the same in 1.26.11.1.
     Run on linux/amd64 against go run: creack/pty v1.1.18 with packages 1.26.11.1 and 1.26.12.1-ci.51720193366,
     pty.StartWithSize refused, StartWithAttrs with no attributes and with Setsid equal to Go (size, input, end of
     file), /dev/tty and Ctrl-C as said here; Credential, Chroot, Noctty, Pdeathsig, Cloneflags and Unshareflags refused,
     Setpgid and Setsid right. macOS, Ptrace, the ID mappings, AmbientCaps and UseCgroupFD are read in the source, not
     run. Found by the own tests of go.etcd.io/etcd/pkg/v3 v3.7.5: every test of expect that starts a command fails.
     Linux: 2026-12-26 (P1, claude/p1-jan-child-attrs), the child makes its own system calls
     (src/core/syscall/linux/exec_child_linux_impl.cs; DESIGN-linux-clone-stepper.md). Run on linux/amd64: the row
     ChildProcessAttributes, and Go's own suites of syscall, os/exec and crypto/x509. arm64 has not run. macOS: 2026-12-26 (P1,
     claude/p1-i14-macos-signals), src/core/syscall/darwin/exec_child_darwin_impl.cs and the row UnixChildAttributes. -->

## <a id="with-go2cs-126122-or-earlier-a-program-that-syscall-exec-starts-ignores-other-signals-than-in-go"></a>With go2cs 1.26.12.2 or earlier, a program that `syscall.Exec` starts ignores other signals than in Go {#with-go2cs-126122-or-earlier-a-program-that-syscall-exec-starts-ignores-other-signals-than-in-go}

The program that `syscall.Exec` puts in the place of the converted one starts with SIGPIPE ignored: `yes | head -1` run that way
prints an error where it should end silently. And it does not ignore the signals that the caller ignored with `signal.Ignore`, or was
started with ignored, as in Go it does. The same held for a program started through `os/exec`. Re-convert with a later go2cs
and build with its packages.

**To avoid it**, let a shell start the program: `syscall.Exec("/bin/sh", []string{"sh", "-c", `trap '' TERM; exec "$0" "$@"`, "prog"}, env)` for
the signals to ignore. A shell cannot undo the ignored SIGPIPE; `env --default-signal=PIPE prog` of GNU coreutils can.
<!-- 2026-12-26 (P1, claude/p1-jan-inherited-signals), linux/amd64 beside go1.26.12: after signal.Ignore(SIGTERM, SIGPIPE, SIGALRM) the new
     program's SigIgn was 3000 for 7000, after nothing 1000 for 0, and with SIGHUP inherited as ignored 1000 for 1. The CLR ignores SIGPIPE, and an
     ignored signal has a handler here that drops it, which execve resets. exec_child_linux_impl.cs, execWithSignals. macOS is read in the source of 1.26.12.1, not run.
     Guard: the row InheritedSignalDispositions. -->

## <a id="with-go2cs-126111-or-earlier-an-assignment-inside-a-new-variables-initializer-is-lost"></a>With go2cs 1.26.11.1 or earlier, an assignment inside a new variable's initializer is lost {#with-go2cs-126111-or-earlier-an-assignment-inside-a-new-variables-initializer-is-lost}

**Symptom.** A function literal in the statement that declares a new variable assigns an outer variable of the same
name, and the outer variable keeps its old value. **Nothing reports it**:

```go
x := 1
if x := do(func() { x = 5 }); x > 0 {
	// ...
}
fmt.Println(x) // Go prints 5, the converted program 1
```

The same happens in a plain `x := do(…)` in a nested block, in `var x = …`, and in the header of a `for` or a `switch`.
Where the outer variable is boxed, as an `err` whose address is taken is, the project does not build instead. `x++` and
reads are right.

A header statement that declares nothing used the outer variable too: `if s[i] = 5; …` and `if put(s); …`, where the block
has an `s` or `i` of its own.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Give the new variable another name, or move the assignment in the header to a line before the
statement.
<!-- 2026-12-22, C2 (claude/c2-shadow-literal-assign, found by the A reviewer's random statement programs). -->

## <a id="with-go2cs-126111-or-earlier-an-assertion-to-a-type-parameter-misses-a-pointer"></a>With go2cs 1.26.11.1 or earlier, an assertion to a type parameter misses a pointer {#with-go2cs-126111-or-earlier-an-assertion-to-a-type-parameter-misses-a-pointer}

**Symptom.** In a generic function whose type parameter has a method constraint, and that calls one of the methods, an
assertion or a type-switch case for the type parameter does not find a pointer. There is no message:

```go
func pick[T namer](v T, x any) string {
	if y, ok := x.(T); ok { // Go: true for pick(&plain{"a"}, &plain{"b"}), go2cs: false
		return y.Name()
	}
	return v.Name()
}
```

**Cause.** A pointer is passed to such a function in a generated C# class that implements the constraint, and the
assertion compared the pointer in `x` with that class.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it, with the 1.26.12.1 packages.

**Workaround.** Assert to the constraint, `x.(namer)`, where any type that has the methods will do.
<!-- 2026-12-24 (P2, claude/p2-day-assert-to-type-param). Row GenericConstraintProxy (assert.go), compared with Go; the
     1.26.11.1 reading is a small program converted and built with that release. -->

## <a id="with-go2cs-126111-or-earlier-a-type-assertion-accepts-an-array-of-another-length"></a>With go2cs 1.26.11.1 or earlier, a type assertion accepts an array of another length, or a related func type {#with-go2cs-126111-or-earlier-a-type-assertion-accepts-an-array-of-another-length}

**Symptom.** The program runs and takes a wrong branch, with no message:

- `v.([4]int)` succeeds when `v` holds a `[3]int`, and the result has length 3. So does the same assertion through a
  type parameter (`v.(T)`), or inside another type: `v.([][2]int)` of a `[][3]int`, and pointers, maps, channels, arrays of
  arrays and struct literal types the same way. In a type switch, `case [][2]int:` takes a `[][3]int`.
- `v.(func() any)` succeeds when `v` holds a `func() error`, and `v.(func(error))` when it holds a `func(any)`.
- After an assertion to an array type does fail, the zero value it returns has length 0.

A type switch with two cases that differ only in such a length (`case [][2]int:` and `case [][3]int:`) does not
build: CS8120. `case [2]int:` beside `case [3]int:` builds and is right.

**Cause.** C# spells every Go `[N]E` as the one `array<E>`, and the assertion tested the C# type alone. .NET also lets
a delegate stand in for one of a related signature, which Go does not.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The assertion states the lengths and compares them with the value's, and a
func type must be the same type. A few forms still ignore the length: see
[the open entry](#some-assertions-to-a-type-that-holds-an-array-ignore-its-length).

**Workaround on 1.26.11.1.** Give each array or func type a name (`type ID [16]byte`, `type Handler func() error`) and
use the name both where the value is stored and in the assertion. Or test the length after the assertion:
`if a, ok := v.([4]int); ok && len(a) == 4`.
<!-- 2026-12-21, P5 (claude/p5-assert-exact-types; COORD 20261221T221627Z). Found while writing the
     GenericDefinedForeignShapes seat's rows. The func-type half is
     .NET delegate variance on Func and Action. Guarded by the AssertExactType behavioral row and TestAssertedArrayDims. -->

## <a id="generic-func-type-parameter-called-with-a-func-literal"></a>With go2cs 1.26.11.1 or earlier, a generic function over a generic func type, called with a func literal, does not build {#generic-func-type-parameter-called-with-a-func-literal}

**Symptom.** A generic function whose type parameter is constrained by another package's interface takes a generic
named func type, and is called with a func literal:

```go
type listFunc[T api.Object] func() (T, error)

func checkNamed[T api.Object](list listFunc[T]) string { v, _ := list(); return v.Kind() }

checkNamed(func() (*item, error) { return &item{}, nil })
```

Go infers `T` from the literal. The C# build fails with CS0411 at the call: C# cannot infer `T` from a lambda for
the parameter type `listFunc<T>`. Writing the type argument, `checkNamed[*item](…)`, fails with CS0311 instead, and
converting the literal, `listFunc[*item](…)`, is refused with GO2CS2005.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The three calls build and are right.

**Workaround on 1.26.11.1.** Declare the parameter with the func type itself, `list func() (T, error)`. That form builds and
runs as in Go.
<!-- 2026-12-20 (C2, claude/c2-r5-followups, the A reviewer's NOTE on R5 at 85291e20f5; COORD 20261220T152700Z: add
     it to KnownIssues, post-.5). Measured on linux with the converter at this branch: a -recurse module (api, main)
     converts, and the build fails CS0411 x2 at the checkNamed call (main.cs:
     `checkNamed(builtin.widenResult<ж<item>, api.Object>(…))`); with `checkNamed[*item]` CS0311 x2; with
     `listFunc[*item](…)` the package is refused, GO2CS2005. The workaround (`check[T api.Object](list func() (T,
     error))`) builds and prints go run's "item". Neither signature takes a witness parameter here. -->

## <a id="a-package-that-holds-arrays-inline-and-imports-a-package-whose-path-begins-with-go-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a package that holds arrays inline, and imports a package whose path begins with `go.`, does not build {#a-package-that-holds-arrays-inline-and-imports-a-package-whose-path-begins-with-go-does-not-build}

**Symptom.** A package that converts one of its own structs with an array whole through `unsafe.Pointer`
(`(*node)(unsafe.Pointer(&buf[i]))` for `type node struct{ next [4]uint32 }`) failed to build when a package under a domain such
as `go.uber.org` or `go.opentelemetry.io` is among its dependencies, or when its own path begins with `go.`:

```
error CS0234: The type or namespace name 'arrays' does not exist in the namespace 'go.go'
error CS0246: The type or namespace name 'array4<>' could not be found
```

pebble v1's `internal/batchskl` in a program that also uses OpenTelemetry was one.

**Cause.** The file named go2cs's own namespace `go.arrays` from inside `namespace go`. The package `go.uber.org/atomic` becomes
the namespace `go.go.uber.org`, and C# then looked for `arrays` in `go.go`.

**Fix.** Fixed in the release after go2cs 1.26.12.2; re-convert with it.

**Workaround on 1.26.12.2.** Turn the rule off for the package: `-inline-arrays=-example.com/m/skl`. The example then builds and runs as in Go. A
struct that C code or mapped memory fills still needs the rule.

Tracked in [#130](https://github.com/ritchiecarroll/go2cs/issues/130).
<!-- 2026-12-25 (P5, January): found in the hosted reading of go-ethereum v1.17.5 (run 51683018948). Program: a package skl with the
     conversion above and an atomic.Int64 of go.uber.org/atomic; linux/amd64, Release, packages of 1e78772c53 and of 1.26.11.1: both
     CS0234 or CS0246; without the import both equal go run; with the option it builds and equals go run. The usings are
     written by visitStructType.go and inlineArrayEmission.go; they start at global:: now (J278, row GoPrefixedModule). -->

## <a id="a-promoted-method-or-field-of-a-struct-from-a-package-named-like-a-c-keyword-can-fail-to-build"></a>With go2cs 1.26.12.2 or earlier, a promoted method or field of a struct from a package named like a C# keyword can fail to build {#a-promoted-method-or-field-of-a-struct-from-a-package-named-like-a-c-keyword-can-fail-to-build}

**Symptom.** For a package whose name is a C# keyword and not a Go one (`params`, `event`, `base`, `lock`), a call of a pointer
method promoted through an embedded struct, or the address of a promoted field, could fail with a syntax error (CS1041, CS1002,
CS1055) when it was reached from a variable and not through a pointer: `config.Add("x")` or `&config.Forks` for
`var config params.ClientConfig` and `type ClientConfig struct{ ChainConfig }`. go-ethereum's `beacon/blsync` was one.

**Cause.** The conversion wrote the package's name without the `@` that C# asks for in this one position.

**Fix.** Fixed in the release after go2cs 1.26.12.2; re-convert with it.

**Workaround on 1.26.12.2.** Give the import another name: `import cfg "example.com/m/params"`.

Tracked in [#132](https://github.com/ritchiecarroll/go2cs/issues/132).
<!-- 2026-12-25 (P5, January): same reading. Seventeen shapes over a package params, linux/amd64, packages of 1e78772c53: three
     lines lack the @ (a package variable and a struct's field calling the promoted method, the address of a promoted field of a
     parameter); with the import renamed the program of eight shapes builds and equals go run. Cured: J279, row KeywordPackageFieldPointers. -->

## <a id="three-shapes-that-controller-runtime-uses-do-not-build"></a>With go2cs 1.26.12.2 or earlier, three shapes that `sigs.k8s.io/controller-runtime` uses do not build {#three-shapes-that-controller-runtime-uses-do-not-build}

**Symptom.** Of the 72 packages of controller-runtime v0.24.1 that go2cs converts, 55 built with 1.26.12.1. The others have one of these
three shapes, or need a package that has one.

- **A type named `not`, `from`, `partial` or `where`.** C# reads the name as a keyword where the type is used:
  `type not[T any] struct{ … }` in a type assertion fails with CS0103 or CS8781. An unexported type so named that another package
  uses through an exported alias, `lib.Not[int]` with `type Not[T any] = not[T]`, does not build either.
- **A struct that embeds a pointer to another package's struct, for a method that comes from a third package.** With
  `type review struct{ *v1.Review }`, where `Review` embeds `meta.TypeMeta` and the pointer method `GetObjectKind` of `TypeMeta` returns
  its receiver, the conversion of `&review{}` to an interface with that method fails with CS1929.
- **A pointer to a generic type over another package's type, converted to a plain interface, in a module whose domain ends in the other package's
  domain.** In `sigs.k8s.io/app`, `var h Handler = &forType[runtime.Object]{}` with `runtime` from `k8s.io/apimachinery` fails with CS0234.

**Cause.** In the first, go2cs did not rename these four contextual keywords, as it does the others. In the second, the generated code called
the method on the struct instead of on its pointer. In the third, the type argument was written as `k8s.io…`, and inside the namespace
`go.sigs.k8s.io` C# took `k8s` for `go.sigs.k8s`.

**Fix.** Fixed in the release after go2cs 1.26.12.2; re-convert with it.

**Workaround on 1.26.12.2.** In your own code: give the type another name. Declare the method on the outer struct,
`func (r *review) GetObjectKind() schema.ObjectKind { return r.Review.GetObjectKind() }`. Convert in a generic function,
`func wrap[T runtime.Object](f *forType[T]) Handler { return f }`, and call `wrap(&forType[runtime.Object]{})`. For controller-runtime itself there was none.

Tracked in [#156](https://github.com/ritchiecarroll/go2cs/issues/156).
<!-- 2026-12-25 (P5, January): hosted reading of controller-runtime v0.24.1, run 51683018948 (1e78772c53): 55 of 72 packages build, 14
     errors, these three causes. One program for each shape, linux/amd64, Release, with the packages of 1e78772c53 and of
     1.26.11.1: neither builds; with the workaround (the second and the third run at 90b6bccf64) equal to go run. All three are cured
     (J286, J287, J288), rows ContextualKeywordTypeNames, ForeignEmbedPromotedPointer and NearerNamespaceRoot. The use through an
     alias: found by the reviewer of the seat (P3, 2026-12-27, CS0426), row TypeParamKeywordNames. -->

## <a id="with-go2cs-126121-or-earlier-a-method-value-of-a-type-defined-over-another-packages-struct-can-fail-to-build"></a>With go2cs 1.26.12.2 or earlier, a method value of a type defined over another package's struct can fail to build {#with-go2cs-126121-or-earlier-a-method-value-of-a-type-defined-over-another-packages-struct-can-fail-to-build}

**Symptom.** `f := h.Decode` with `type myHandle lib.Handle`, where `Handle` has `Decode` from an interface below an unexported field
(`type Handle struct{ holder }`, `type holder struct{ decoder }`), stopped the C# compiler with `CS1113`. A call, `h.Decode()`, builds.

**Cause.** The method of such a type is a C# extension method of a value type, and C# makes no delegate from one.

**Fix.** Fixed in the release after go2cs 1.26.12.2; re-convert with it.

**Workaround on 1.26.12.2.** Write a function literal over a copy: `c := h; f := func() string { return c.Decode() }`.
<!-- 2026-12-25 (P5): program of 19 lines, linux/amd64, Release, with the packages of 90b6bccf64: 26 times CS1113 and once CS8175. Row
     DefinedTypeHiddenMethodValue. -->

## <a id="an-assertion-misses-a-struct-with-a-method-of-its-own-named-like-an-interfaces-unexported-one"></a>With go2cs 1.26.12.1 or earlier, an assertion misses a struct that has a method of its own with the name of the interface's unexported method {#an-assertion-misses-a-struct-with-a-method-of-its-own-named-like-an-interfaces-unexported-one}

**Symptom.** An interface of another package has an unexported method, and your struct embeds it and has a method of the same
name, as with go.opentelemetry.io's `trace.Span`, which has an unexported `span` from its package `embedded`:

```go
type Wrap struct{ trace.Span }
type Over struct{ Wrap }

func (Over) span() string { return "own" }
```

In Go the two `span` are different methods, since each belongs to its package, and an `Over` is a `trace.Span`. Here
`_, ok := any(&Over{}).(trace.Span)` sets `ok` to false, **with no message**, a type switch takes its `default`, and
`reflect`'s `Implements` answers false. This happens for the pointer, with any signature of your method, and also where the
method comes from another struct that yours embeds or where yours embeds `trace.Span` itself. The value, `any(Over{})`, is
right, except where the struct that `Over` embeds is named like the interface, `type Span struct{ trace.Span }`: then the value
reads false too. A field with that name does no harm.

**Workaround.** Give your method another name, or name each conversion once in the package that declares the struct, and the
assertions find it: `var _ trace.Span = (*Over)(nil)` for the pointer, and `var _ trace.Span = Over{}` for the value. A program
converted by 1.26.12.2 needs neither, for an exported interface of a package that the struct's package imports, directly or
not. The interfaces that still read false are listed in
[the entry on another package's unexported method](#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused).

Tracked in [#176](https://github.com/ritchiecarroll/go2cs/issues/176).
<!-- 2026-12-27 (A's reviewer, J415; P1): nine structs, value and pointer, an assertion, a type switch and Implements, beside
     go1.26.12, linux/amd64, converter of a6dc9887b8 over master d8482508bf: 9 of 18 read false; with the nine conversions
     all 18 are equal to Go. The converter leaves out the forwarder for the other package's method where C# has no room for a second
     method of the name (promotedFromMark, src/go2cs/visitStructType.go).
     Cured on claude/p1-own-method-hides-iface: the converter records the pair at the struct's declaration also for an interface
     of a package between the struct's and the method's (importersOf, src/go2cs/sealedThroughEmbed.go), and the conversion's
     adapter calls the other package's method. Row SealedInterfaceBesideOwnMethod. -->

## <a id="with-go2cs-126111-or-earlier-a-promoted-method-can-be-the-deeper-one-of-two"></a>With go2cs 1.26.11.1 or earlier, a method that a struct promotes can be the deeper one of two {#with-go2cs-126111-or-earlier-a-promoted-method-can-be-the-deeper-one-of-two}

**Symptom.** `type S struct { lib.Far; M }`, where another package's `lib.Far` promotes `Dec` from a struct it embeds, and
your own `M` has another `Dec` one field further down. `s.Dec()` is right, but `lib.Ask(s)`, which takes an interface with
that method, calls the deeper one, **with no message**.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. One form was left, and refused: see
[its entry](#a-method-promoted-behind-another-packages-hidden-fields-beside-a-deeper-local-one-is-refused).

**Workaround on 1.26.11.1.** Declare the method on S: `func (s S) Dec() string { return s.Far.Dec() }`.
<!-- 2026-12-23 (C4, truth pass): row PromotedForeignDepth (claude/c4-promoted-depth-foreign). Each line was built and run
     with the published go2cs 1.26.11.1 and with the code of 1.26.12.1, on linux/amd64 beside go run at 1.26.12. -->

## <a id="with-go2cs-126111-or-earlier-a-field-that-another-packages-struct-promotes-can-be-taken-for-a-shallower-one"></a>With go2cs 1.26.11.1 or earlier, a field that another package's struct promotes can be taken for a shallower one {#with-go2cs-126111-or-earlier-a-field-that-another-packages-struct-promotes-can-be-taken-for-a-shallower-one}

**Symptom.** Your struct embeds another package's struct that itself promotes a field, beside another embed with a field of
the same name. Go takes the field with the fewest embeds above it. There are seven forms:

- **It reads and writes the wrong field, with no message**, where the other embed is a struct of your package that promotes
  the field too. Package `lib` has `type Args struct{ Name string }`, `type MapArgs struct{ Args }` and
  `type Far struct{ MapArgs }`; yours has `type inner struct{ Name string }`, `type near struct{ inner }` and
  `type both struct { lib.Far; near }`. `b.Name` is `near`'s in Go, and was `Far`'s.
- **It does not build**, where the other embed declares the field. With `type Meta struct{ Name string }` in `lib` and
  `type plugin struct { lib.Meta; lib.MapArgs }` in yours, `p.Name` stops with CS1061 or CS1929, "does not contain a
  definition for 'Name'". `sigs.k8s.io/kustomize/api` has this form, so a program that imports its `krusty` package, or
  `k8s.io/kubectl/pkg/cmd`, does not build.
- **Through a pointer, a field of a defined type is not seen.** With `type Base struct{ Name string }` and `type Def Base` in
  `lib`, `type low struct{ Name string }`, `type deep struct{ low }` and `type a struct { deep; lib.Def }` in yours, and `q` a
  `*a`, `q.Name` is `Def`'s in Go, and read and wrote `low`'s, **with no message**. In `struct{ lib.Def }` alone, `q.Name` does
  not build (CS1061 or CS1929).
- **Another package's unexported field is taken for yours, with no message.** With `type Base struct{ id int }` and
  `type Def Base` in `lib`, `type low struct{ id int }`, `type mid struct{ low }` and `type b struct { mid; lib.Def }` in
  yours, `v.id` is `low`'s in Go, and read and wrote `Def`'s.
- **A type defined over a type defined over another package's struct has none of its fields.** With `type d1 lib.Base` and
  `type d2 d1`, a field of a `d2` does not build (CS1061).
- **Through a pointer, a field past an embed that the other package does not export does not build.** With
  `type low struct{ ID int }` and `type Top struct{ low }` in `lib`, and `q` a pointer to a `struct{ lib.Top }`, `q.ID` stops
  with CS1061.
- **Where that unexported embed is a defined type, its fields are not seen.** With `type base struct{ low }`, `type hid base`
  and `type Pub struct{ hid }` in `lib`, `v.ID` in a `struct{ lib.Pub }` stops with CS1929, and a deeper `ID` under another
  embed of yours is read and written in its place, **with no message**.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Name the embed: `b.near.Name`, `p.Meta.Name`, `q.Def.Name`, `v.mid.id`, `q.Top.ID`. For a type
defined twice over, define it over the struct itself, `type d2 lib.Base`. The last form has none in your package: `lib` can
write the embed as a struct, `type hid struct{ low }`.
<!-- 2026-12-23 (P2, claude/p2-promoted-field-entry; COORD 20261223T095213Z): row PromotedShallowestSelection
     (claude/p2-promoted-field-depth). Found in the C# build of k8s.io/kubectl v0.37.1. Both programs and both workarounds
     were built and run with the published 1.26.11.1 packages on linux/amd64 beside go run at 1.26.12. In 1.26.11.1
     go2cs-gen ranked a field that another package's struct promotes as if that struct declared it. In kustomize the
     selections are p.Name and p.Namespace in ConfigMapGenerator.go and SecretGenerator.go of api/internal/builtins.
     The third form (COORD 20261223T110222Z, from the A reviewer's generator of embeds): row BoxedForeignDefinedEmbed. The
     pointer's field properties are ranked by FieldAccessGenerator, which saw no field in another package's defined type.
     Both of its programs and the workaround in each were built and run the same way.
     The other four (COORD 20261223T114834Z and 20261223T122629Z): row ForeignDefinedEmbedNames. The programs were built
     and run the same way: `v.id = 80` printed "8 80" where Go prints "80 2", and `v.ID = 20` printed "20 20 20" where Go
     prints "20 20 9". The workaround of each was built and run too. -->

## <a id="a-promoted-field-below-a-method-of-its-name-through-a-defined-type"></a>With go2cs 1.26.11.1 or earlier, a promoted field below a method of its name, embedded through a defined type, does not build {#a-promoted-field-below-a-method-of-its-name-through-a-defined-type}

**Symptom.** There are two forms, with `type inner struct{ Mark int }` and `type mid struct{ inner }`:

- `mid` has a method `Mark` with a value receiver, and `type base struct{ mid }`, `type over base`, `type top struct{ over }`.
  `t.Mark()` on a `top` does not build (CS1061 or CS1929), where Go promotes the method. With a pointer receiver it builds.
- The defined type has the method: `type md mid` with a method `Mark`, and `type over md`. The method is not `over`'s, so
  `v.Mark` is the field in Go, and does not build (CS1061).

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** In the first, embed the struct in place of defining a type over it, `type over struct{ base }`, or
rename the field. In the second, name the embed: `v.inner.Mark`.
<!-- 2026-12-23 (C4, claude/c4-forwarder-depth, from the reading of claude/r-sealed-two-depths): the method's receiver may
     be the pointer or the value. Not affected: `over` itself, and `type over mid`. Built on linux/amd64 beside go run at
     1.26.12, and with the published 1.26.11.1; the first workaround was run.
     2026-12-23 (P2, COORD 20261223T095213Z and 20261223T114834Z): fixed by claude/p2-promoted-field-depth-2, row
     ForeignDefinedEmbedNames; the second form and its workaround were built and run with the published 1.26.11.1. -->

## <a id="with-go2cs-126111-or-earlier-some-views-through-unsafe-pointer-have-the-wrong-length-or-panic"></a>With go2cs 1.26.11.1 or earlier, some views through `unsafe.Pointer` have the wrong length or panic {#with-go2cs-126111-or-earlier-some-views-through-unsafe-pointer-have-the-wrong-length-or-panic}

**Symptom.** For `s` a `[3]string`, `p := (*[2]string)(unsafe.Pointer(&s))` has length 3, and equals `&s` in an interface,
**with no message**; `*p = v` then sets the third element to the empty string. Three views that Go reads panic:

- a `[][4]byte` read as a slice of `struct{ K [4]byte }`;
- the pointer field of a `struct{ a PT; b int }`, with `type PT *int`, read as a `struct{ a *int; b int }`;
- a number field of a struct read over a byte slice, when the package takes the address of an element of the struct's array
  field (`&t.Arr[0]`).

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Slice the longer array for a shorter one, `(*[2]string)(s[:2])`, and copy the fields by name for
the others.
<!-- 2026-12-23 (C4, truth pass): the open entries on the same views say what is left. Each line was built and run with
     the published go2cs 1.26.11.1 and with the code of 1.26.12.1, on linux/amd64 beside go run at 1.26.12. -->

## <a id="with-go2cs-126111-or-earlier-the-same-anonymous-struct-written-in-two-functions-is-two-types"></a>With go2cs 1.26.11.1 or earlier, the same anonymous struct written in two functions is two types {#with-go2cs-126111-or-earlier-the-same-anonymous-struct-written-in-two-functions-is-two-types}

**Symptom.** Two functions of one package each write `struct{ X, Y int }`, and put a value of it in an `any`. **With no
message**, `a() == b()` is false, `reflect.TypeOf` gives two types, `reflect.DeepEqual` is false, and an assertion or a
type-switch case for `*struct{ X, Y int }`, `[]struct{ X, Y int }` or `map[string]struct{ X, Y int }` does not match.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. Between two packages a part is left: see
[the open entry](#the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface).

**Workaround on 1.26.11.1.** Name the struct type once at package level, `type point struct{ X, Y int }`, and use the name in
every function.
<!-- 2026-12-23 (C4, truth pass): each use was built and run with the published go2cs 1.26.11.1 and with the code of
     1.26.12.1, on linux/amd64 beside go run at 1.26.12. -->

## <a id="with-go2cs-126111-or-earlier-interface-as-a-type-argument-is-not-any"></a>With go2cs 1.26.11.1 or earlier, `interface{}` as a type argument is not `any` {#with-go2cs-126111-or-earlier-interface-as-a-type-argument-is-not-any}

**Symptom.** A type argument written `interface{}` in an expression, `Set[interface{}]`, is another type than `Set[any]`. **With no
message**, `v.(Set[interface{}])` answers false for a `Set[any]`, a type-switch case for it does not match, and neither do
`[]Set[interface{}]`, `*Set[interface{}]` and `map[string]Set[interface{}]`. Where the two meet in one expression the C# build
fails instead (CS1503, CS1929, CS9174), as `github.com/zclconf/go-cty` does.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Write `any`.

## <a id="one-literal-spelled-in-two-ways-is-two-types"></a>With go2cs 1.26.11.1 or earlier, an unnamed struct or interface type spelled in two ways is two types {#one-literal-spelled-in-two-ways-is-two-types}

**Symptom.** One package writes `struct{ A interface{} }` in one place and `struct{ A any }` in another. Go has one type there, and
the converted program has two. With no message, `v.([]struct{ A any })` answers false for a `[]struct{ A interface{} }` held in an
interface, and a type switch does not take that case. The same holds behind a pointer, a map, a channel or a type argument, and
for `byte` and `uint8`, `rune` and `int32`, or an alias and the type it names, inside the struct or interface type. A struct value
held by itself, `v.(struct{ A any })`, answers as in Go.

**Cause.** go2cs finds the C# type of an unnamed Go type by the type's text, and Go's type checker writes these differently.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Spell the type one way in the package, or name it once: `type row struct{ A any }`.
<!-- 2026-12-23 (C3): found while curing the type argument interface{} (row EmptyInterfaceTypeArgument). Measured on linux/amd64
     beside go run at 1.26.12. The cure keys the registry by type identity (liftSignature). -->

## <a id="with-go2cs-126111-or-earlier-four-more-go-forms-do-not-build"></a>With go2cs 1.26.11.1 or earlier, four more Go forms do not build {#with-go2cs-126111-or-earlier-four-more-go-forms-do-not-build}

**Symptom.** The C# build fails at:

- a local variable or constant named `iota` after a `const` group that uses `iota`, in one function (CS0841);
- a local array of an anonymous struct over a type parameter in a generic function, `type L [2]struct{ V T }` (CS0246 `T`);
- a copy of a generic struct that holds an array type argument, `y := m["k"]` with a `Cell[[2]int]` in `m` (CS1061 `ΔClone`);
- `m.Addr == arr` for a `[4]byte` field that another package keeps inline, and `d := m.Addr` (CS0019, CS1061).

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Give the variable another name; name the struct type at package level and leave out the array's,
`var l [2]cell[T]`; keep a pointer to the struct, `map[string]*Cell[[2]int]`; and compare and copy the field element by element.
<!-- 2026-12-23 (C4, truth pass): each was an entry, or a line of one, above. Each line was built and run with the
     published go2cs 1.26.11.1 and with the code of 1.26.12.1, on linux/amd64 beside go run at 1.26.12. -->

## <a id="a-type-defined-as-unsafe-pointer-reflects-as-a-struct"></a>With the go.* 1.26.11.1 packages or earlier, a type defined as `unsafe.Pointer` reflects as a struct {#a-type-defined-as-unsafe-pointer-reflects-as-a-struct}

For `type P unsafe.Pointer` and `p` a `P`, `reflect.TypeOf(p).Kind()` was `reflect.Struct`, where Go says
`reflect.UnsafePointer`. `fmt.Println(p)` printed the pointer in braces, `%p` printed `%!p(main.P={0xc000012345})`,
`ConvertibleTo` between `P` and `unsafe.Pointer` was false, `reflect.ValueOf(p).UnsafePointer()` and `Pointer()` did not
name what `p` points to, and `IsNil` and `SetPointer` panicked, naming a struct value. Fixed in 1.26.12.1. Workaround on
earlier versions: convert first, `fmt.Println(unsafe.Pointer(p))` or `reflect.ValueOf(unsafe.Pointer(p))`.
<!-- 2026-12-22, claude/c1-unsafe-pointer-kind (P3's NOTE 3): golib's GoReflect.KindOf had no arm for the generated
     wrapper over unsafe.Pointer. Held by the row NamedUnsafePointerReflect. The older releases by reading. -->

## <a id="lines-inside-an-inline-middleware"></a>With go2cs 1.26.11.1 or earlier, code inside a function literal that another literal returns reports the wrong line {#lines-inside-an-inline-middleware}

In a middleware written in place, `r.Use(func(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter, q
*http.Request) { … }) })`, every statement of the inner function reported the line where the outer statement starts: in `runtime.Caller`,
in a logger with `log.Lshortfile`, in `slog`'s source and in a stack trace. The program runs as it should; only the lines are
wrong. Fixed in 1.26.12.1. Workaround on earlier versions: declare the middleware as a function, `func logging(next http.Handler)
http.Handler { return … }`, and pass its name.
<!-- 2026-12-24 (C4, claude/c4-day-literal-lines). Held by the row CallerLineLiteralArgs (middleware.go). -->

## <a id="a-recovered-runtime-errors-frames"></a>With the go.* 1.26.11.1 packages or earlier, a handler that recovers most runtime errors cannot see where they happened {#a-recovered-runtime-errors-frames}

In a deferred function that recovers an index out of range, a failed type assertion, a write to a nil map or a panic of a
channel operation, `runtime.Callers` and `runtime.Caller` listed the deferred function and the functions that deferred it, and
not the ones that panicked. A nil dereference, a division by zero and `panic(v)` were right, unless a function between the
panic and the handler had a deferred call of its own, such as `defer mu.Unlock()`. `debug.Stack` and `runtime.Stack` had
the frames of all of them, but at the end, under a line `panic: <value>`, where Go has them after `panic(...)`; so a recoverer that
cuts the stack at that line, as chi's `Recoverer` does, printed the wrong functions first. Fixed in 1.26.12.1. On earlier
versions, read the end of `debug.Stack`.
<!-- 2026-12-24 (C4, claude/c4-day-panic-frames; COORD's J181 and J182). Held by the row RuntimeCallerFrames (panicframes.go). -->

## <a id="a-nil-func-is-accepted-as-a-map-key"></a>With the go.* 1.26.11.1 packages or earlier, a nil func of a defined type is accepted as a map key {#a-nil-func-is-accepted-as-a-map-key}

For `type handler func(int)` and a `map[any]int`, `m[handler(nil)] = 1` stored an entry, where Go panics with `runtime error: hash
of unhashable type main.handler`. The next operation with that key panicked, `comparing uncomparable type main.handler`. A func that is not nil
was refused as in Go. Fixed in 1.26.12.1. Workaround on earlier versions: check the func for nil before it becomes a key.
<!-- 2026-12-24 (C4, claude/c4-day-nil-func-key; COORD's J201). Held by the row MapKeyUpdateAndHashPanic (nilfunckey.go). -->

## <a id="a-constant-with-a-bit-operation-changes-the-type"></a>With go2cs 1.26.11.1 or earlier, a sum with a signed bit constant has the wrong type {#a-constant-with-a-bit-operation-changes-the-type}

In `x := -(3 &^ 1) + n`, with `n` an `int64` and only literals in the constant, `x` had go2cs's type for an untyped constant and not
`int64`. The value was right. `fmt.Printf("%T", x)` printed `UntypedInt`, `%v` printed `{23 false}`, and a type switch, an
interface or a generic function did not see an `int64`. A bit operation (`&`, `|`, `^`, `&^`) under a sign, in more parentheses
or in a product did it, `(3 &^ 1) + n` did not. Fixed in 1.26.12.1. Workaround on earlier versions: give the variable its type, `var x
int64 = -(3 &^ 1) + n`.
<!-- 2026-12-24 (C4, claude/c4-day-const-bits). Held by the row UntypedIntUnsignedArithmetic (bitconstants.go). -->

## <a id="reflect-value-setpointer-on-an-unsafe-pointer-field-panics"></a>With the go.* 1.26.11.1 packages or earlier, `reflect.Value.SetPointer` on an `unsafe.Pointer` panics {#reflect-value-setpointer-on-an-unsafe-pointer-field-panics}

`v.Field(i).SetPointer(p)`, for an `unsafe.Pointer` field of an addressable struct `v`, panicked with a nil
dereference, where Go stores `p` in the field, and so did `SetPointer` on
`reflect.New(reflect.TypeOf(unsafe.Pointer(nil))).Elem()`. Fixed in 1.26.12.1. Workaround on earlier versions:
`v.Field(i).Set(reflect.ValueOf(p))`, or assign the field.
<!-- 2026-12-22, claude/c1-unsafe-pointer-kind (P3's NOTE 4): the converted body stored through v.ptr, which names no
     storage; the hand-owned one writes the Value's slot. Held by the row NamedUnsafePointerReflect. -->

## <a id="a-nil-slice-of-unsafe-pointers-does-not-build"></a>With go2cs 1.26.11.1 or earlier, `[]unsafe.Pointer(nil)` does not build {#a-nil-slice-of-unsafe-pointers-does-not-build}

**Symptom.** `[]unsafe.Pointer(nil)`, also as `append([]unsafe.Pointer(nil), s...)`, does not build: CS1503, `cannot convert from
'go.NilType' to 'go.unsafe_package.Pointer[]'`. So does nil converted to another slice whose element type names
`unsafe.Pointer`, `[][]unsafe.Pointer(nil)`.

**Fix.** Fixed in go2cs 1.26.12.1; convert again with it.

**Workaround on 1.26.11.1.** Declare the slice: `var none []unsafe.Pointer`, and `append(none, s...)`.
<!-- 2026-12-24 (P5): built and run beside go run at 1.26.12 on linux/amd64, with the published 1.26.11.1 and at 4fd8b1ce93.
     Cured by claude/p5-nil-pointer-slice, row NilSliceConversion. -->

## <a id="two-pointer-conversions-of-another-packages-generic-type-to-its-generic-interface-do-not-build"></a>With go2cs 1.26.11.1 or earlier, two conversions of another package's generic type to one of its interfaces, at different type arguments, do not build {#two-pointer-conversions-of-another-packages-generic-type-to-its-generic-interface-do-not-build}

**Symptom.** A package converts two instantiations of another package's generic type, each to the matching
instantiation of that package's generic interface (or both to one interface with no type parameters, such as
OpenTelemetry's `metricdata.Histogram[int64]` and `Histogram[float64]` as `Aggregation`), both by pointer
(`var a lib.Getter[int] = &lib.Box[int]{V: 3}` and `var b lib.Getter[string] = &lib.Box[string]{V: "one"}`) or both
by value (`lib.Box[int]{V: 1}` and `lib.Box[string]{V: "q"}`). The converted project fails to build with CS0102,
CS0111 and CS0579 in generated adapter code, and by value also with CS8646. By value to a generic interface, one such
conversion already fails on its own: see
[the entry on one such conversion](#another-packages-generic-type-converted-to-its-generic-interface-inside-a-generic-function-does-not-build).

**Cause.** Each conversion gets its own adapter class, and both are named from the two generic type names without
their type arguments, `lib_BoxжGetter` by pointer and `lib_BoxᴠGetter` by value. go2cs-gen then declares one class
twice.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. Its converter gives each such conversion the one generic adapter over
the two definitions, at the conversion's own type arguments (`new lib_BoxжGetter<nint>(…)`), so the two
conversions share one class. That includes a type whose interface methods are promoted from an embedded interface
field, as gRPC's `GenericClientStream` embeds `ClientStream`. Some conversions still keep an adapter of their own,
for example `lib.Entry[string, int]` as an interface whose `Key` returns `string`, or a type whose method is
promoted from an embedded struct. Where two of those meet in one package, the second adapter's name ends in a number
(`lib_EntryᴠKeyed` and `lib_EntryᴠKeyedᴛ2`), so they no longer collide.

**Workaround.** Give one of the two conversions a type of its own that forwards the methods the
interface needs, so the two conversions name different adapters. By value to a generic interface, give both
conversions such a type.
<!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy, COORD 20261221T203511Z: 1.26.12.1 ships from master, which holds the
     F2 cure). The heading read "1.26.12.1 or earlier", the Fix "a release after 1.26.12.1" and the workaround "on
     1.26.12.1"; they described the superseded release branch. Run against the published go2cs 1.26.11.1 (the tag's
     converter, the go.* 1.26.11.1 packages, linux): two pointer conversions to Getter[int] and Getter[string] fail with
     CS0102, CS0111 and CS0579; two value conversions to one interface with no type parameters fail with those and
     CS8646; one value conversion of Box[int] to Getter[int] fails alone (CS1519, CS1729, CS8124). The workaround is now
     run too: one forwarding type by pointer, and two by value, each build there and print what go run prints. -->
<!-- 2026-12-15, P5 L4e (FINDING 2; COORD 20261215T044535Z: disclose in L4e's docs commit with a pin, cure in the next
     seat). Measured on the scratch probe arm ctlbox2 of the ForeignGenericOpenInterfaceCast arms (Box[int] and
     Box[string], pointer casts to Getter[int] and Getter[string]), built on linux: CS0102 x1, CS0111 x4, CS0579 x2,
     at the L4d converter and at the L4e cure alike. The arm ctlbox (Box[*pod] in place of Box[string]) reads the same
     codes, plus CS0051 before the L4e scope fix. Pinned by TestForeignClosedPointerAdaptersShareOneName (src/go2cs):
     it asserts both closed records and both casts naming lib_BoxжGetter; a cure changes the casts and turns it red.
     The workaround is read, not built: the ForeignGenericOpenInterfaceCast row builds the open Box[T] pointer
     adapter beside one closed one (lib_BoxжGetter<T> and lib_BoxжGetter, different arities). Two VALUE conversions of
     one such pair were not measured. Release 1.26.12.1 has the same naming (read at claude/r-release-1.26.12.1,
     60d270a661, not run). -->
<!-- 2026-12-15, P5 L4e fold, the value form measured for the F2 census: arm ctlval2 (Box[int] and Box[string] by value
     to Getter[int] and Getter[string], beside one Box[string] pointer cast), built on linux at the L4e cure: rc 1,
     CS0102 x1, CS0111 x3, CS0579 x2, CS8646 x1; both value casts name lib_BoxᴠGetter. The title was "Two pointer
     conversions ..."; the anchor is kept. TestForeignClosedPointerAdaptersShareOneName now pins both forms. -->
<!-- 2026-12-16, P5 F2 cure (claude/p5-f2-closed-open-adapters; COORD 20261216T002756Z ruled (a): a closed site takes
     the open adapter, value and pointer, and an argument-dependent pair keeps the closed route). Moved here from the
     open issues with its id; the title read "Two conversions of another package's generic type to its generic
     interface, ..." and now names the non-generic interface form the F2 census found (otel's Aggregation, 5 of the
     11 atlas collision groups). The old workaround (convert inside a generic function) is replaced: it needs the L4e
     cure and is no help on 1.26.12.1, where that form fails too. The new one is read, not built. Guarded by
     TestForeignClosedInstantiationsShareTheOpenAdapter (src/go2cs, the old pin flipped) and the
     ForeignGenericClosedAdapterPairs behavioral row, red at the seat base (CS0102/CS0111/CS0579/CS8646 by value,
     CS1503 x2 by pointer). -->
<!-- 2026-12-16, P5 F2 fold: the promoted-method sentence added to the Fix. The grpc closure proof found gRPC's
     GenericClientStream/GenericServerStream pairs still closed at the cure (6 collision groups in interop/grpc_testing),
     because their streaming interfaces' methods are promoted from the embedded ClientStream/ServerStream. Guarded by
     TestForeignClosedInstantiationsTakeTheOpenAdapterThroughPromotion and the row's duplex and named lines. -->
<!-- 2026-12-16, P5 F2 fold 2 (P3 SEAT READ 20261216T110012Z, SHOULD-FIX 1; COORD 111745Z GO): the Fix's last sentence
     read "A conversion that only its own type arguments satisfy, such as `lib.Box[int]` as an interface whose method
     returns `int`, keeps its own adapter, which cannot meet a second one." P3 measured that it can: two such
     instantiations collide, as do four more kept classes. They are now an open entry above. -->
<!-- 2026-12-22, P1 (claude/p1-generic-constraint-forms): that open entry ("Two closed conversions of another package's
     generic type that keep their own adapter do not build", never in a release) is cured and removed, its cases folded
     into the Fix. The kept classes are numbered (GoImplementAttribute.Ordinal, assignClosedAdapterOrdinals), and an
     interface whose type parameter none of its methods names takes a closed adapter (interfaceHasPhantomTypeParam). Held by
     TestForeignClosedInstantiationsKeptOnTheClosedRoute (src/go2cs) and the ClosedAdapterInstantiations behavioral row. -->

## <a id="one-type-converted-to-two-instantiations-of-one-generic-interface-does-not-build"></a>With go2cs 1.26.11.1 or earlier, another package's type converted to a generic interface does not build in two cases {#one-type-converted-to-two-instantiations-of-one-generic-interface-does-not-build}

**Symptom.** A package converts another package's type to a generic interface, such as
`type Tagged[T any] interface{ Name() string }`, and the converted project fails to build:

- A conversion by value (`var a Tagged[int] = clock.Real{}`), one or more: CS1519 and CS8124, or CS0540, CS0548 and
  CS0708, in generated adapter code.
- Conversions by pointer to two instantiations (`var a Tagged[int] = &clock.Real{}` and
  `var b Tagged[string] = &clock.Real{}`): CS0102, the type already contains a definition for `clock_RealжTagged`. One
  such conversion builds.

**Cause.** The C# adapter that lets a type meet an interface was named from the type and the interface. By value the
name carried the interface's type arguments, which no C# type name can. By pointer it left them out, so both
instantiations got one adapter name.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The name leaves the type arguments out, and the converter numbers
the second adapter (`clock_RealᴠTagged`, `clock_RealᴠTaggedᴛ2`), so each conversion has a class of its own, by value and
by pointer.

**Workaround on 1.26.11.1.** Convert through a type of the converting package that forwards the methods the interface
needs, one type for each instantiation: `type realTag struct{ r clock.Real }` with a `Name` method.
<!-- 2026-12-10, P1 seat VALUE-ADAPTER-CLOSED-GENERIC (COORD 20261210T224606Z ruled this shape loud CS0102, matching
     the pointer adapter, census 0). The value adapter's name drops a closed generic interface's argument list on both
     halves (go2cs-gen ValueAdapterName, the converter's valueAdapterTypeRef), and the collision key counts an
     interface by its definition, so the two records are one group of one interface and neither is qualified.
     Measured at the seat tip with a built probe (linux): CS0102 on clock_RealᴠTagged, with CS0111, CS8646 and CS0579
     beside it. Guarded the other way by ValueAdapterClosedGeneric, whose main.go names this as the shape it
     refuses. -->
<!-- 2026-12-22, P1 (claude/p1-generic-constraint-forms): cured, moved here from the open issues with its id. A pair with
     type arguments on either side takes the number (closedAdapterOrdinalMarker, src/go2cs/closedCarrier.go). Held by
     TestClosedAdapterOrdinals and the ClosedAdapterInstantiations row's Plain, Counted, label and tagFunc arms. -->
<!-- 2026-12-22, P1: rewritten for 1.26.11.1, the last release with the defect, from programs built with the converter at
     tag nuget-1.26.11.1 (linux). By value one conversion failed there as two did (CS1519, CS8124, CS1729; two gave CS0540,
     CS0548, CS0708): the by-value half was cured by VALUE-ADAPTER-CLOSED-GENERIC below, the numbering came after it. The
     workaround program equals go run there. -->

## <a id="a-generic-type-that-embeds-another-packages-struct-does-not-build-in-three-forms"></a>With go2cs 1.26.11.1 or earlier, a generic type does not have the methods of another package's struct that it embeds {#a-generic-type-that-embeds-another-packages-struct-does-not-build-in-three-forms}

**Symptom.** With `type box[E any] struct { lib.Base; item E }`, where `lib.Base` has a `String` method, the program runs
with no message and differs from Go: `fmt.Println(b)` prints the fields, `any(b).(fmt.Stringer)` is false, and `reflect`
finds no methods. An embedded `time.Time` or `sync.Mutex` behaves the same way. A direct call, `b.String()`, is right.
Where the program needs the methods to build, the converted project fails to build:

- a pointer to the type is converted to an interface that the embedded struct's methods satisfy,
  `lib.Use(&box[string]{})` (CS0411);
- the generic type is in a third package, embeds a pointer (`*lib.Base`), and its value is converted to the interface
  (CS1929);
- the type embeds a pointer, and its pointer is the type argument of a generic function, `lib.Walk(&box[string]{…})`
  with `func Walk[T Marked](v T) int` (CS7036).

**Cause.** A struct gets the methods it promotes from another package from the C# source generator, which left them out
for a generic struct.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Embed the struct in a type that is not generic, `type box struct { *lib.Base; item string }`,
or declare the methods the program needs on the generic type: `func (b box[E]) String() string { return b.Base.String() }`.
The second one does not help a pointer that is the type argument of a generic function (CS1525).
<!-- 2026-12-22 (P1, COORD 20261222T155053Z, then 20261222T210705Z): the three build forms were an open entry here, measured
     at the claude/p1-generic-constraint-forms tip (CS0411, CS1929, CS7036). Cured by P2's
     claude/p2-generic-struct-foreign-methods 0168131984 (EmitCrossPackage in StructTypeTemplate.cs), and moved here with
     its id. Measured at a9131cf867, linux: the three forms, and a probe of String, Error, time.Time, sync.Locker through an
     embedded sync.Mutex and NumMethod, equal go run. The nuget-1.26.11.1 converter over the tree 602fe9e55f, which lacks
     that seat: the probe builds and each of them differs, NumMethod is 0, and both workarounds equal go run. Held by the
     behavioral row XpkgPromotedMethodSet (levels.go) and GenTests CrossPackagePromotedForwarderTests. -->

## <a id="two-instantiations-of-one-generic-type-converted-to-one-instantiation-of-a-generic-interface-do-not-build"></a>With go2cs 1.26.11.1 or earlier, two instantiations of one generic type, converted to one instantiation of a generic interface, do not build {#two-instantiations-of-one-generic-type-converted-to-one-instantiation-of-a-generic-interface-do-not-build}

**Symptom.** A package converts pointers to two instantiations of another package's generic type to one instantiation
of a generic interface whose methods do not mention its type parameter (`type Tagged[U any] interface{ Name() string }`,
then `var a lib.Tagged[string] = &lib.TBox[int]{V: 1}` and `var b lib.Tagged[string] = &lib.TBox[bool]{V: true}`), and
the converted project fails to build with CS0102: the type already contains a definition for `lib_TBoxжTagged`. An
internal test that converts two instantiations of its own package's generic type this way fails the same way.

**Cause.** When the interface is generic and its type arguments are not the type's own, each conversion is recorded
by its closed instantiation, and the C# pointer adapter for such a record is named from the type and the interface
without their type arguments, so both conversions get one adapter name. A non-generic interface every instantiation
satisfies, or a generic interface over the type's own parameters, is one generic adapter and does not collide.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The converter numbers the second adapter
(`lib_TBoxжTaggedᴛ2`), so each conversion has a class of its own.

**Workaround on 1.26.11.1.** Convert one of the two through a type of the converting package that forwards the methods
the interface needs.
<!-- 2026-12-21, G g-wbf seat (white-box closed-instance follow-up: SF1 + NOTE 2 cured, COORD order: KnownIssues line
     plus pin acceptable for NOTE 3 if not curable small). Measured with built probes (windows, -tests -test-action all)
     at the seat base 16358a5f47 and at the cure: CS0102 on n3two_tboxжTagged (internal test) and n3two_TBoxжTagged
     (a foreign consumer), with CS0111, CS8646 and CS0579 beside them, identical at both; go test passes both packages.
     The single-instance case (A's NOTE 3) is cured by the seat: it keeps its closed record and the cast names the
     closed class bare. -->
<!-- 2026-12-22, P1 (claude/p1-generic-constraint-forms): cured by the numbered adapters, and moved here with its id. The
     pin is now TestTwoInstancesToOneClosedGenericInterface (src/go2cs), which holds the two names. -->

## <a id="another-packages-generic-type-converted-to-its-generic-interface-inside-a-generic-function-does-not-build"></a>With go2cs 1.26.11.1 or earlier, another package's generic type converted to its generic interface does not build {#another-packages-generic-type-converted-to-its-generic-interface-inside-a-generic-function-does-not-build}

**Symptom.** A program converts another package's generic type to that package's generic interface.

- By value (`var g lib.Getter[int] = lib.Box[int]{V: 1}`), the converted project fails to build, with CS1519 and CS8124
  or with CS0540, CS0548 and CS0708 in generated adapter code. The same conversion by pointer builds.
- Where the type parameter has a method constraint and the type argument is a pointer, as in client-go's informers
  (`inf.AddTypedEventHandler(cache.TypedResourceEventHandlerFuncs[*v1.Pod]{...})`), the converter refuses the package
  with `GO2CS2005` and writes no project for it. It refuses an alias of such a type
  (`type PodHandlerFuncs = cache.TypedResourceEventHandlerFuncs[*v1.Pod]`) too.
- Inside a generic function, at the function's own type parameter
  (`func register[T cache.Object](inf cache.TypedSharedIndexInformer[T]) { inf.AddTypedEventHandler(cache.TypedResourceEventHandlerFuncs[T]{...}) }`),
  the conversion fails with CS0246, by value and by pointer. So does a
  conversion at a composite of the type parameter (`lib.Box[[]T]{...}` as `lib.Getter[[]T]`), at a func type over it
  (`&lib.Box[func() T]{...}` as `lib.Getter[func() T]`) or at one parameter
  repeated (`lib.Pair[T, T]{...}` as `lib.Valuer[T]`), or by value to an interface with no type parameters (otel's `Aggregation`).
- A pointer conversion at a type the program keeps unexported (`&lib.Box[*pod]{...}` as `lib.Getter[*pod]`) fails with
  CS0051.

**Cause.** The adapter of a conversion by value was named from the generic type with its type arguments, which no C#
type name can carry. A pointer type argument under a method constraint needs a shape witness from the package that
declares the generic, which go2cs did not have. A conversion at the function's own type parameter recorded that
type parameter where it is not in scope. A pointer adapter over an unexported type argument was declared public.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The concrete conversion and the alias spell the witness
(`cache.TypedResourceEventHandlerFuncs<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>`); the conversion inside a generic
function records the two generic definitions and names one generic adapter
(`new cache_HandlerFuncsᴠHandler<T, TΔObject>(...)`, `new lib_BoxᴠGetter<slice<T>>(...)`); the pointer adapter over
an unexported type is internal.

**Workaround.** For a conversion by value outside a generic function, implement the interface on a type of your own
package and convert that. For a pointer to an unexported type, export the type. The other two forms have none in
1.26.11.1.
<!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy, COORD 20261221T203511Z: 1.26.12.1 ships from master, which holds the
     L4d and L4e cures and P1's Dyn cut). The heading read "1.26.12.1 or earlier" and the Fix "a go2cs release after
     1.26.12.1". The symptoms (CS0305 at the conversion, CS1503 inside a generic function) were those of master
     between the shape witness and L4d, which no release has, so they are restated from the published go2cs 1.26.11.1
     (the tag's converter, the go.* 1.26.11.1 packages, linux), one probe module per form with its own `lib`
     subpackage: Box[int] by value CS1519, CS1729 and CS8124; Funcs[Pod] by value, Pod a struct with the method, CS0540,
     CS0548 and CS0708; Informer[*Pod] and Funcs[*Pod], and an alias of Funcs[*Pod], GO2CS2005 with no project written;
     Box[T] and Funcs[T] by value and &Box[T] inside a generic function CS0246; one module with Box[[]T],
     &Box[func() T] and Pair[T, T] CS0246 with CS0426, CS0540, CS0548 and CS0708; &Box[*pod] CS0051. The
     workaround ran there: a podHandler of the program's own, passed to Informer[Pod].AddHandler, prints what go run
     prints. Inside a generic function a generic type of the program's own fails too (CS0029), so no workaround is
     named for that form. go run runs every probe. -->
<!-- 2026-12-15, P5 L4e fold residual (P3 close-check 20261215T091222Z): the func-typed shape added to the symptom. Red
     in the row's deferred arm at 999ea18a75 (CS0246 x7, CS0426 x7, CS0111 x4, CS0579 x2, CS0102 x1), green at the cure. -->
<!-- 2026-12-15, P5 L4e fold (P3 20261215T064758Z SF1, COORD 20261215T070429Z): the composite and repeated-parameter
     shapes added to the symptom and the fix. Pre-existing at c34d79319b and at 866122ae8e alike; red in the
     ForeignGenericOpenInterfaceCast row's nested/keyed/same arms at 866122ae8e (CS0246 x14 with T in package_info.cs,
     CS0102 x2, CS0111 x7, CS0579 x4, CS8646 x1), green at the fold. -->
<!-- 2026-12-15, P5 L4d seat (COORD 20261215T000001Z item 4: cure in L4e, disclose until then). Measured on the
     scratch probe p5-l4d-probe (consumer generic `register[T cache.Object]`), built from the cure's prototype, whose
     emission the cure binary at f6d91e5c97 reproduces byte for byte in all four files: CS1503 x1 at the cast,
     "cannot convert from TypedResourceEventHandlerFuncs<T, TΔObject> to TypedResourceEventHandlerFuncs<go.ж<pod>,
     ...ObjectΔshapeDyn<...>>". Before the L4d cure the same site read CS0246 x16 in generated adapter code instead.
     Pinned by TestForeignCarrierOpenCastNamesClosedAdapter (src/go2cs): it asserts the cast names the closed adapter
     and no open record of the foreign pair exists; L4e's cure turns it red and retires this entry. The workaround is
     the row WitnessForeignCarrierAlias's own form (casts in main at *pod), which builds and matches Go. -->
<!-- 2026-12-15, P5 L4e (COORD 20261215T035347Z: "the L4d KI entry corrected and moved in L4e's docs commit"). Moved
     here from the current list and restated as fixed: the CS0305 half is the L4d cure (the WitnessForeignCarrierAlias
     row), the generic-function half the L4e cure (the ForeignGenericOpenInterfaceCast row, red per arm at the L4d
     converter: CS1503 by value, CS0246 with CS0111, CS0579 and CS0102 by pointer), the CS0051 half L4e's FINDING 1
     (ImplementGenerator.cs TypeArgumentsPublic; the row's closed pointer control at *pod). The pin above was renamed
     and rewritten as TestForeignGenericOpenInterfaceCastRecordsDefinitions, which now asserts the open records and
     casts. The release half is read, not run: claude/r-release-1.26.12.1 at 60d270a661 carries the same-assembly gate
     on the definition-record arm and the closed foreign adapter's public scope, and predates the L4d cure. The old
     Workaround (convert at a concrete type, outside the generic function) built only on master after L4d; in
     1.26.12.1 the concrete form fails with CS0305, so the entry's workaround is now a different form, read and not
     built at that release. The anchor is unchanged. -->

## <a id="a-method-value-in-the-index-of-an-increment-sees-later-writes"></a>With go2cs 1.26.11.1 or earlier, a method value in the index of `x++` or `x--` sees later writes to its receiver {#a-method-value-in-the-index-of-an-increment-sees-later-writes}

**Symptom.** An increment or decrement statement's index saves a method value whose receiver is a value, and a later
statement changes that receiver. The saved func value reads the later value in the converted program and the value at
the statement under Go. For example, `xs[store(o.Get)]++` followed by `o.n = 9`: a later call of the saved func value
returns 9 in the converted program and the earlier value under Go.

**Cause.** go2cs copies a value receiver where Go evaluates the method value, in a declaration ahead of the statement
([Every receiver a later write could reach is copied at binding](ConversionStrategies-Reference/value-receiver-delegates.md#every-receiver-a-later-write-could-reach-is-copied-at-binding)).
An increment or decrement statement has no place for that declaration yet, so the func value reads the variable
itself. An assignment, including `xs[store(o.Get)] += 1`, copies as it should.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. It evaluates the operand of `x++` as it does the left side of
`x += 1`: the receiver is copied, and the operand's calls run, before the statement.

**Workaround on 1.26.11.1.** Evaluate the index as its own statement first: `i := store(o.Get)` and then `xs[i]++`.
<!-- P1, 2026-12-01: P3's FOUND 3 on claude/p1-method-value-binding 626e6e77a9 (053347Z), present at master.
     COORD 060011Z: rides only if it is one line, else a Known issue. It is not one line: visitIncDecStmt opens no
     statement prelude (visitExprStmt's hoistedDecls buffer), and a for statement's post clause, where x++ also
     stands, has none to open. Pinned by TestMethodValueInAnIncDecIndexTakesNoCopy (refRootedMethodValueHoist_test.go),
     made to fail once by inverting its copy check. -->
<!-- 2026-12-22, P1 (claude/p1-statement-known-issues): cured, moved here from the open issues with its id. visitIncDecStmt
     opens a prelude as visitExprStmt does, and a for statement's post clause has the one visitForStmt gives it. The
     operand's reads after its calls (`xs[b.at + b.bump()]++`) and a spread in it (`xs[add(two())]++`, no build before)
     came with it. Held by TestMethodValueInAnIncDecIndexCopiesItsReceiver and the IncDecIndexOrder row. -->

## <a id="a-loop-condition-that-reads-a-struct-loop-variable-inside-a-function-literal-does-not-compile"></a>With go2cs 1.26.11.1 or earlier, a loop condition that reads a struct loop variable inside a function literal does not compile {#a-loop-condition-that-reads-a-struct-loop-variable-inside-a-function-literal-does-not-compile}
**Symptom.** Building the converted program fails with error `CS0841` (a local variable used before it is declared)
at a three-clause `for` loop whose variable is a struct and whose condition reads that variable inside a function
literal, such as `for t := (T{0}); ok(func() int { return t.n }, 30); t.n += 10 { ... }`.
**Cause.** The converter writes the literal's copy of the variable (`var tʗ1 = t;`) ahead of the loop, before the
line that declares `t`. With a loop variable of a basic type such as `int` the loop builds, but a literal that the
condition or the post saves reads the variable's last value, not its own iteration's.
**Fix.** Fixed in go2cs 1.26.12.1, both forms; re-convert with it. A post clause whose literal writes the variable
(`for t := (T{0}); t.n < 30; do(func() { t.n += 10 })`), which built and never ended, is fixed with it.
**Workaround on 1.26.11.1.** Move the test into the loop's body, where the literal reads the variable as Go does:
`for t := (T{0}); ; t.n += 10 { if !ok(func() int { return t.n }, 30) { break }; ... }`.
<!-- 2026-12-01, P3 080005Z FOUND 2, routed by COORD 084154Z as a Known issue plus pin. Converted by the master-era
     converter (claude/p4-clause-method-write) and by the nuget-1.26.11.1 tag's: both emit "var tʗ1 = t;" and then
     "ref var t = ref heap<T>(out var Ꮡt);" (the clause-literal fallback keeps one box hoisted over the loop), and the
     build reads "error CS0841: Cannot use local variable 't' before it is declared". The int control emits no snapshot.
     The workaround form converted and ran as Go (0 10 20). Pin: TestClauseConditionLiteralStructSnapshotPin. -->
<!-- 2026-12-22, P1 (claude/p1-statement-known-issues): cured, moved here from the open issues with its id. Both clauses
     move into the body, below the iteration's box (forClausePerIterVars). Held by
     TestClauseConditionLiteralReadsTheIterationsVariable and the ClauseFuncLiterals row (loops.go). The basic-type form
     is P3's find on this seat (20261222T184517Z), silent at 1.26.11.1 too; its row function is savedBasic. 2026-12-22: this
     entry and the one above name 1.26.11.1, the last release without the cures; read in the emission of tag
     nuget-1.26.11.1's converter for one program with all three shapes. -->

## <a id="with-go2cs-126111-or-earlier-a-value-type-under-a-method-constraint-does-not-build"></a>With go2cs 1.26.11.1 or earlier, a func type or another package's value type under a method constraint does not build {#with-go2cs-126111-or-earlier-a-value-type-under-a-method-constraint-does-not-build}

**Symptom.** A generic function or type whose type parameter has a method constraint is given a func type with
methods (`run(HandlerFunc(f))` against `func run[S Server](s S)`) or a value type of another package
(`show(time.Second)` against `func show[S fmt.Stringer](s S)`). The converted project fails to build with CS0311 or
CS0315: there is no implicit reference or boxing conversion from the type to the interface. A generic function of
another package fails the same way, or with CS0314, on a type parameter whose own constraint has a pointer term
(`interface{ *T; fmt.Stringer }`) or writes the method out (`interface{ String() string }`), and on an interface with
the constraint's methods that does not name it. A generic function or type of the same package fails on such an interface
too: `show(st)`, `st` a `fmt.Stringer`, against `func show[T interface{ String() string }](x T) string`, or an
`io.ReadWriteCloser` under `[T io.ReadWriter]`.

**Cause.** The constraint converted to a C# `where S : Server` clause, which only a type that names the interface
satisfies. A func type converts to a delegate, which implements no interface, and another package's struct was compiled
without knowing this one.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The generic function takes a shape witness for such a call, as
it does for a pointer ([the reference](ConversionStrategies-Reference/generic-constraints.md#a-value-whose-c-type-cannot-implement-the-constraint-takes-a-pair-witness)).
Another package's generic function is called with the interface as its type argument, or takes a witness too where its
body observes a zero value, except in [a few shapes](#a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build).

**Workaround.** Name the constraint as the type argument: `show[fmt.Stringer](time.Second)`.
<!-- 2026-12-22 (P2, seat claude/p2-value-constraint-proxy). Rows ValueTypeMethodConstraint and
     ForeignValueTypeConstraint; the red reading at the seat base is in the seat's post.
     2026-12-23 (P2, claude/p2-param-handoff): the type parameter and the interface argument. The heading said 1.26.12.1,
     the release with the fix. -->

## <a id="with-go2cs-126111-or-earlier-a-constraint-written-through-an-alias-of-comparable-does-not-compile"></a>With go2cs 1.26.11.1 or earlier, a constraint written through an alias of comparable does not compile {#with-go2cs-126111-or-earlier-a-constraint-written-through-an-alias-of-comparable-does-not-compile}

**Symptom.** A converted package fails to build with CS0305 (`Using the generic type 'comparable<T>' requires 1 type
arguments`, or the same for a constraint interface such as `Number<ΔT>`) on a `global using` line, when it declares
an alias of `comparable`, of a type-set constraint or of an interface literal with a type term (`type Key =
comparable`, `type NumAlias = Number`). A constraint written as `type Cmp interface{ comparable }` fails with CS0315,
an inline `[T interface{ comparable }]` with a parse error, and an alias of `any` used as a constraint with CS0702.

**Cause.** The converter declared every alias as a `global using`, which cannot name `comparable` or a constraint
interface C# declares generic, and it decided a constraint written through an alias by its name rather than by the
interface the name stands for.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround.** Write the constraint itself instead of the name: `[T comparable]`, `[T Number]`.

<!-- 2026-12-17 (P1, NOTE1). Measured with src/tests/Behavioral/ConstraintAliases converted by the converter at
     c62dc1ce29 (the sub-library stops at CS0305 x3) and with probes of each form above. Read at the tag, not run:
     nuget-1.26.11.1's getGenericDefinition has no *types.Alias arm and no constraintDeclaredTarget, and its
     visitTypeSpec declares every alias as a `global using`. -->

## <a id="with-go2cs-126111-or-earlier-the-address-of-an-array-element-through-a-pointer-type-parameter-is-a-copy"></a>With go2cs 1.26.11.1 or earlier, the address of an array element through a pointer type parameter is a copy {#with-go2cs-126111-or-earlier-the-address-of-an-array-element-through-a-pointer-type-parameter-is-a-copy}

**Symptom.** In a generic function whose type parameter is exactly a pointer to an array, `[P *[3]int]` or
`[P *[2]cell]`, the address of an element compiles and runs but points at a copy of the element, so a write through
it does not reach the array: `q := &p[1]; *q = 41`, `&p[i]`, `&p[1].x`, and `c := &p[0]` followed by a
pointer-receiver call `c.inc()`. Reading an element, storing into one (`p[1] = 9`), and the same addresses through a
plain `*[3]int` follow Go.

**Cause.** The converter took an element's address through the pointer's box only when the operand's type was a
pointer type, and a type parameter's type is its constraint, so the address boxed a copy of the element.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround.** Copy the parameter into a variable of the plain pointer type and take the address through it:
`var a *[3]int = p`, then `q := &a[1]`.

<!-- 2026-12-17 (P1, COORD 232748Z fold, P3's NOTE 3 on claude/p1-core-pointer-4). Measured with
     src/tests/Behavioral/TypeParamPointerCoreConv's elemIndexAddrExact and elemFieldAddrExact arms, converted by the
     converter at f98bfbe65c, whose erased path is master 2fee9c02ae's: the row printed 5 [1 2 3] 3 [{1} {2}] where Go
     prints 45 [1 41 4] 9 [{2} {7}]. The workaround was converted and run with the same converter and matches go run.
     Read at the tag, not run: nuget-1.26.11.1's convUnaryExpr.go takes the box route only for an operand of type
     *types.Pointer (`if ptr, isPtr := exprType.(*types.Pointer)`), and erasure dates from 2026-07-10, before that
     release. The approximate form `[P ~*[3]int]` did not compile in that release (the entry below), so it is not
     named here. -->

## <a id="with-go2cs-126111-or-earlier-the-address-of-an-element-is-a-copy-over-arrays-of-several-lengths"></a>With go2cs 1.26.11.1 or earlier, the address of an element is a copy in generic code over arrays of several lengths {#with-go2cs-126111-or-earlier-the-address-of-an-element-is-a-copy-over-arrays-of-several-lengths}

**Symptom.** In generic code whose type parameter takes arrays of more than one length, `[T [4]byte | [8]byte]`, the
address of an element compiles and runs but points at a copy of the element, so a write through it does not reach the
array: `p := &d[1]; *p = 9` with `d T`, `&b.sum[i]` with `sum T` a field, and `&(*d)[0]` with `d *T`. There is no message.
Storing into an element (`d[1] = 9`) follows Go. The address of a field's own array element, `&x[0].v[1]`, does not build
(CS0103).

**Cause.** The converter took an element's address through the array's own box only when every array of the type set has
one length, which is what Go calls a core type. Arrays of several lengths have none, so the address boxed a copy.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround.** Store into the element by its index instead of through its address.

<!-- 2026-12-23 (C3). Measured with src/tests/Behavioral/TypeParamArrayLengths, which did not build (CS0103), and with a
     probe of the three silent forms, which printed [1 2 3 4] where Go prints [0 2 3 4]: both at 906f4ea721. The converter
     of nuget-1.26.11.1 was run on the probe and writes the same three copies, `Ꮡ(d[1])`. -->

## <a id="with-go2cs-126121-a-string-literal-in-an-any-argument-of-a-constraints-method-may-not-build"></a>With go2cs 1.26.12.1, a string literal in an `any` argument of a constraint's method may not build {#with-go2cs-126121-a-string-literal-in-an-any-argument-of-a-constraints-method-may-not-build}

**Symptom.** A generic function calls a method of its type parameter's constraint and passes a string literal where the method
takes `any` or `...any`. Where the function also has a type built of the type parameter, such as `[]T`, the build fails with
`GO2CS0004` and `GO2CS0005` at the literal:

```go
type logger interface{ Log(a ...any) }

func add[T logger](xs []T, x T) []T {
	x.Log("added", len(xs)) // GO2CS0005: "added" reaches the any slot of loggerΔshape<T>.Log
	return append(xs, x)
}
```

go2cs 1.26.11.1 refuses this function for a pointer type argument, for its result `[]T` (`GO2CS2005`).

**Cause.** go2cs-gen turns a literal in an `any` argument into a Go string by intercepting the call. In such a function the call
goes to a method of a generic type, which C# cannot intercept.

**Fix.** Fixed in 1.26.12.2; convert again with it. The converter then writes the Go string into the call.

**Workaround on 1.26.12.1.** Write `any("added")`, or name the text: `const added = "added"`.
<!-- 2026-12-26 (P1, claude/p1-jan-witness-literal). The function above run beside go1.26.12 on linux/amd64, Debug, with
     the converter and tree of a6dc9887b8: both diagnostics; both workarounds build and equal Go. With 1.26.11.1 the
     package is refused at conversion. Guard: behavioral row WitnessAnyLiteral. -->

## <a id="with-go2cs-126111-or-earlier-go-toml-unmarshal-panics"></a>With go2cs 1.26.11.1 or earlier, go-toml's Unmarshal panics and reflect2 does not build {#with-go2cs-126111-or-earlier-go-toml-unmarshal-panics}

**Symptom.** With `github.com/pelletier/go-toml/v2`, the TOML library `viper` and `gin` use, `toml.Unmarshal` of a
document with a key and a value panics with `runtime error: cannot read native memory as unstable.Node: its CLR layout
is not its Go layout`. `toml.Marshal` works. `github.com/modern-go/reflect2` does not build (CS1929,
`'reflect2_package.safeType' does not contain a definition for 'NumMethod'`), so no program that uses
`github.com/json-iterator/go` builds either.

**Cause.** go-toml keeps its parse tree in a slice of nodes and steps from one node to another by adding a byte offset
to a node's address. A node holds references, and .NET gives a struct that holds a reference no address to add to.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. An offset that lands on another element of the same slice, or on
a field of the same struct, reaches that element or field
([pointer arithmetic](ConversionStrategies-Reference/pointers.md#unsafepointeruintptrp--n-is-emitted-as-unsafeaddp-n--the-moved-pointer-keeps-what-p-carries)).
reflect2 builds, and json-iterator runs. reflect2's `TypeByName`
[finds no type](#go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal).
<!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy): measured with go2cs and the go.* packages at nuget-1.26.11.1 on
     linux/amd64, converted -recurse, Release JIT, against go run (go1.26.11): go-toml v2.2.4's Marshal equals Go and its
     Unmarshal panics as quoted, the full message ending "(field Data is a managed reference where Go stores the value
     inline)"; json-iterator v1.1.12 stops at reflect2 v1.0.2's build. At the T39 union the same three go-toml cases
     equal Go. The cures are the T34 C45 seats and the ones the notes on the entry above name. -->

## <a id="an-approximate-pointer-constraint-does-not-compile"></a>With go2cs 1.26.11.1 or earlier, an approximate pointer constraint does not compile {#an-approximate-pointer-constraint-does-not-compile}

**Symptom.** A converted package fails to build with CS1061 (`'P' does not contain a definition for 'Value'`, or
`'ValueSlot'`) where a generic function's type parameter has an approximate pointer constraint and the body
dereferences it: `func viaInt[P ~*int](p P) int { return *p + 1 }`, `[P ~*pair]` with `(*p).A`, or
`[P ~*func() int]` with `(*p)()`, whose call is lost as well. The converter warns that the "approximate/union/method-carrying
pointer constraint ... is not erased".

**Cause.** go2cs erases a type parameter whose constraint is one exact pointer term, `[P *int]`: P is `ж<int>`, and
its dereference converts. An approximate term, `~*int`, is not erased, so P stays a C# type parameter with no
constraint, and the dereference names a member that type parameter does not have. The element type does not matter.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. A type parameter whose type set is all pointers with one core
type is constrained to golib's `ICorePointer<P, E>`, which declares the dereference, so `*p`, `(*p).A` and `(*p)()`
convert and run as in Go, and so do conversions of P to and from its core pointer type
([generic constraints](ConversionStrategies-Reference/generic-constraints.md)).
<!-- 2026-12-15, P2, from P3's NIT1 on claude/p2-go-funclit-typeparam-callee (COORD 004649Z: extend the func refusal
     to a pointer-to-func core if it fits the same predicate cleanly, else disclose it here). It does not fit: the
     failing shape is the approximate pointer constraint for any element (int, struct, func), which the func-term
     predicate does not describe, while the exact `[P *func() int]` is erased and converts. Measured on a probe at
     25ddd95826, converted and built Debug on linux: `viaInt<P>(P p) { return p.Value + 1; }`,
     `viaStruct<P>(P p) { return (p.Value).A; }` and `viaFunc<P>(P p) { return p.ValueSlot(); }`, with three CS1061
     errors at main.cs(9,48), (10,52) and (11,49); go run prints `3 5 2`. Census by refuseFuncTypeParams' own harness
     (go/packages over std with tests): 0 approximate pointer terms on linux, windows and darwin, and 0 in the
     client-go v0.37.0 closure. A union holding an
     exact pointer term (crypto/x509's `string | *net.IPNet`, ecdsa's point constraints) is not this issue: those
     packages build. Pin: TestApproxPointerConstraintKnownIssuePinned (src/go2cs/approxPointerConstraintPin_test.go). -->
<!-- 2026-12-16 (P1, claude/p1-core-pointer-conv off 2fee9c02ae; COORD ruling 20261215T234420Z, ICorePointer): moved
     here with its anchor kept. The pin's fixture at the seat's converter emits `where P : ICorePointer<P, nint>` (pair,
     Func<nint> for the other two) over the same bodies, builds and prints `3 5 2 3` as go run does. Read at the
     nuget-1.26.11.1 tag, not run: the same not-erased warning arm, and golib carries no ICorePointer. The pin became
     TestApproxPointerConstraintDerefConverts (src/go2cs/approxPointerConstraintDeref_test.go), which asserts the
     constrained bodies; behavioral TypeParamPointerCoreConv runs the dereference against Go. -->

## <a id="an-interface-value-of-a-generic-interface-converted-to-another-interface-does-not-build"></a>With go2cs 1.26.11.1 or earlier, an interface value of a generic interface, converted to another interface, does not build {#an-interface-value-of-a-generic-interface-converted-to-another-interface-does-not-build}

**Symptom.** A value whose static type is an instantiation of a generic interface is converted to another
interface (`var b ifc.Getter[int] = ...`, then `var i Nower[int] = b`), and the converted project fails to build:
CS1002 at the conversion, or CS0708, CS0246 and CS0548 in the generated adapter. Inside a generic function
(`func conv[T any](b ifc.Getter[T]) Nower[T] { return b }`) the conversion fails with CS0266.

**Cause.** The C# adapter that carries an interface value over to another interface was named from the source
interface with its type arguments, which no C# type name can carry, and a conversion between two open
instantiations wrote no adapter at all.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. When every instantiation of the source satisfies the
target, the adapter is one generic class over the source's type parameters (`ifc_GetterᴠNower<nint>.ᐧFrom(b)`);
otherwise it is one class per conversion, named without the source's arguments (`ifc_GetterᴠIntGetter`), and numbered
where a package has two of one name (`ifc_GetterᴠListerᴛ2`).

**Workaround on 1.26.11.1.** Convert through a type of the converting package that holds the interface value and forwards
the methods the target needs: `type ints struct{ g ifc.Getter[[]int] }` with a `Get` method, then
`var la Lister[int] = ints{a}`.
<!-- 2026-12-22, P1: the workaround read "Convert the underlying value to the target interface directly (`var i Nower[int]
     = clock.Real{}`), or assert it back to its concrete type first". Built with the converter at tag nuget-1.26.11.1, a
     conversion by value of another package's type to a generic interface fails too (the entry above on another package's
     type), so it names the forwarding type, which was built there and equals go run. The entry "Two instantiations of
     one generic interface, converted to one interface through a closed adapter, do not build" is folded in here: at
     1.26.11.1 one such conversion fails already (CS1002, CS1526), and no release had only the collision. The numbering is
     held by EachClosedConversionBetweenTheSameTwoGenericInterfacesHasAnAdapterOfItsOwn (src/tests/GenTests) and the
     ClosedAdapterInstantiations row's lister arms. -->
<!-- 2026-12-10, P1 (FINDING 20261210T224745Z during VALUE-ADAPTER-CLOSED-GENERIC; P4 and COORD keep it a separate
     item, measure first). The cast site emits `ifc_Getter<nint>ᴠNower.ᐧFrom(b)` at the seat tip
     (`ifc_Getter<nint>ᴠNower<nint>` before it): interfaceConversion.go's interface-sourced arm cuts the source at its
     last dot with the list attached, and go2cs-gen's ValueAdapterStructPart takes a bare symbol name for a generic
     struct or delegate but not an interface. Stripping the source alone would make Getter[int] and Getter[string]
     to one target compose one class. Measured at the seat tip with a built probe (linux): CS0708, CS0246 (Getter<>),
     CS0548 and CS0540. Population: std 0, behavioral 0. -->
<!-- 2026-12-11, P4 seat VALUE-ADAPTER-IFACE-SOURCE-CLOSED-GENERIC (COORD 20261211T023400Z, GO 032235Z): moved here
     from the current list and restated as fixed. Measured at the seat base 8dd08203fd with built probes (linux):
     CS1002 for a local target, CS0708/CS0246/CS0540/CS0548 where the source and target names met in the generator,
     CS0266 inside a generic function. Cured in interfaceConversion.go (genericSourceAdapterIsOpen) and go2cs-gen
     (the generic InterfaceAdapter arm). Held by src/tests/Behavioral/ValueAdapterIfaceSourceGeneric (red at its base:
     CS1002 x4) and TestGenericSourceAdapterOpenness. The heading reads 1.26.11.2 as the release this fix
     follows (untagged at the seat base); 1.26.11.1, whose interface-sourced arm had no ᐧFrom, was not measured. -->
<!-- 2026-12-11, P4, re-derived at T34 assembly on landed master d9b1b9f4d5 (COORD FLEET 20261211T164957Z): 1.26.11.2
     never ships (the W12 ruling above), so the heading names 1.26.11.1 or earlier and the fix 1.26.12.1, the release
     the next-release draft (docs/DRAFT-news-next.md, its T34 bullets) is for. The 1.26.11.1 half is read at the tag,
     not run: nuget-1.26.11.1's valueAdapterTypeRef (interfaceConversion.go, lines 1086 to 1112 at that tag) composes
     the adapter's class name from the source type name with its type arguments, the spelling measured red (CS1002)
     at the seat base. -->

## <a id="with-go2cs-126111-or-earlier-array-views-through-a-defined-pointer-type"></a>With go2cs 1.26.11.1 or earlier, views of an array through a defined pointer type do not follow Go {#with-go2cs-126111-or-earlier-array-views-through-a-defined-pointer-type}

**Symptom.** A view of memory as an array, `(*[N]T)(p)`, where `p` has a defined type, fails in four shapes:

- With `type P unsafe.Pointer`, a slice of the view with a high bound, `(*[8]byte)(p)[:n]` (also `[lo:hi]` and
  `[lo:hi:max]`), does not compile (CS0030).
- With `type P unsafe.Pointer` and a named array type, `type words [4]uint16`, an open slice of the view over memory of
  another type, `(*words)(p)[:]`, panics at run time: `cannot view native memory as words`.
- With a defined pointer to an array or named array type, `type BP *[8]byte` or `type BPA *A8`, a slice of the view
  with a high bound, `(*[8]byte)(bp)[2:5]` or `(*A8)(bpa)[1:4]` (also `[lo:hi:max]`), compiles and runs, but it is a
  copy: a write through it does not reach the array, and without a max bound its capacity is its length, where Go's
  runs to the end of the array.
- With a defined pointer to a named array type, an open slice of the view, `(*A8)(bpa)[:]`, does not compile (CS0030).

Indexing such a view, storing through its dereference, copying into it, and an open slice of an unnamed array type
follow Go.

**Cause.** The converter's aliasing views of memory took only a plain `unsafe.Pointer`. Every other operand of a slice
with a high bound was lowered to a span that copied the memory, and a defined `unsafe.Pointer` type could not even be
cast to it. An open slice through a defined pointer to a named array lost the parentheses around its pointer cast.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. A defined `unsafe.Pointer` type takes the same aliasing views
as a plain one, a defined pointer type's view is a slice of the array it points to, and the copying span is gone: a
view the converter cannot make alias is refused by name at run time instead of copying.

**Workaround.** Convert to a plain `unsafe.Pointer` first, `(*[8]byte)(unsafe.Pointer(p))[:n]`. Over memory of another
type, view it as an unnamed array, `(*[4]uint16)(p)[:]`. For a defined pointer type, slice a variable of the unnamed
pointer type, `var a *[8]byte = bp` and then `a[2:5]`, or `var a *A8 = bpa` and then `a[1:4]` or `a[:]`.

<!-- 2026-12-09 (G, W12, claude/g-w12-retire-fromref-span; COORD's W12 dispatch and P3's CHANGES on d01ea42f70, items 2
     and 3). Measured with a probe module converted by the converter at master 1053fcf9ce and run against go run's
     output: CS0030 on every high-bound slice through `type P unsafe.Pointer` (plain, resliced, three-index); the
     To<T> refusal panic for `(*words)(p)[:]` over a [8]byte; a lost write for `(*[8]byte)(bp)[2:5]` and `[1:3:6]` with
     `type BP *[8]byte`, and cap 3 where Go has 6 for the two-index form (P3 had read BP as loud both ways; at master it
     compiles, runs and copies). Correct at
     master: index load and store, store through the dereference, copy into an open slice, an open slice of an unnamed
     array. Each workaround was run at master and matches go run. Cured by
     claude/g-w12-retire-fromref-span: arrayPointerViewDoor.go admits an operand whose underlying type is
     unsafe.Pointer (conversionOperandIsUnsafePointer); convSliceExpr.go retires the copying span and refuses, by name,
     only an unsafe.Pointer view the doors decline, so any other operand (a slice, Go 1.17's slice-to-array-pointer
     conversion; a defined pointer type) slices as ordinary Go. Held by src/tests/Behavioral/NamedUnsafePointerArrayView
     (CS0030 at its red base; its slice-operand arm red against the cut without the operand gate, naming that row's line 51)
     and by arrayPointerViewDoor_test.go and managedSliceViewRefusal_test.go. -->
<!-- 2026-12-09 (G, W12 second fold; P3's NIT 2, relayed in COORD's CLEAR WITH NITS ruling). A defined pointer to a
     NAMED array, `type BPA *A8`, measured the same way against go run ("bpa: 2 3 7", "bpa open: 4 8 8"). At master
     1053fcf9ce `(*A8)(bpa)[1:4]` took the copying span (a lost write and cap 3), and `(*A8)(bpa)[:]` emitted
     `(ж<A8>)(bpa).Value[..]`, where `.Value` binds to the operand inside the cast: CS0030. The first fold, 7213b2633c,
     cured the copy but emitted the same unparenthesized cast for both forms, so neither compiled (P3 read the emission
     without dotnet; the C# compile found it). The second fold parenthesizes a non-primary receiver before a named
     array's wrapper member, as the anonymous-array route already did (convSliceExpr.go sliceReceiver). The workaround
     `var a *A8 = bpa` was run at master for both forms and matches go run. Held by NamedUnsafePointerArrayView's bpa
     arms (CS0030 at both lines without the parentheses) and by arrayPointerViewDoor_test.go's controls 13. -->

## <a id="reflect-structof-never-returns-the-programs-own-struct-type"></a>With the go.* 1.26.11.1 packages or earlier, `reflect.StructOf` never returns the program's own struct type {#reflect-structof-never-returns-the-programs-own-struct-type}

**Symptom.** The type `reflect.StructOf` builds is never equal to an unnamed struct type written in the program,
even with the same fields. With `f := reflect.StructField{Name: "F", Type: reflect.TypeFor[int]()}`, the comparison
`reflect.StructOf([]reflect.StructField{f}) == reflect.TypeOf(struct{ F int }{})` is false, where Go answers true,
and a value built from the result does not assert to `struct{ F int }`.

**Cause.** `reflect.StructOf` created a .NET type for each field list it was given. A struct type written in the
program is a different .NET type, so the two `reflect.Type` values differed. `AssignableTo`, `ConvertibleTo`,
`Convert` and assignment between the two worked as in Go.

**Fix.** Use the go.* packages after 1.26.11.1. `reflect.StructOf` returns the program's own type when the program
declares an unnamed struct with the same fields, as Go does, and builds a new type only otherwise.

**Workaround.** Where code compares a built struct type with a declared one, test assignability both ways instead:
`a.AssignableTo(b) && b.AssignableTo(a)` is true for two unnamed struct types with the same fields.

<!-- 2026-12-08, P1 (R-NADIM G1 seat, P3's NIT on 66e48d53e5; COORD 20261208T063206Z). Tracking id R-STRUCTOF-EQ.
     Recorded at reflect.StructOf in src/core/reflect/value_impl.cs ("this interning is StructOf-LOCAL"), present at
     nuget-1.26.11.1 and on the seat's base d3cd00b55d. The ReflectNamedArrayIdentity behavioral row keeps StructOf in
     its own group for this reason. Pinned by NamedArrayIdentityTests.StructOfIsNotYetTheProgramsOwnStructTypeKnownIssue
     (src/tests/GolibTests), which asserts today's false for ==, and true for AssignableTo both ways and for
     ConvertibleTo; made red once by flipping the == assertion. A cure turns it red and retires this entry. -->
<!-- 2026-12-09 (P4, claude/p4-structof-eq; COORD 20261209T071205Z): cured, and moved here from the current issues.
     StructOf's intern asks reflect's programStructOfShape for a converter-lifted anonymous struct of the same shape
     before it mints (src/core/reflect/value_impl.cs, the GoStructSynthesis resolver overload in golib). Held by
     NamedArrayIdentityTests.StructOfReturnsTheProgramsOwnStructType (the pin above, flipped; red at base 1053fcf9ce)
     and the structof rows of the ReflectNamedArrayIdentity behavioral test, plain and embedded, both equal to go run.
     The workaround still holds on both sides of the fix. P3's review (20261209T091312Z) added the case of a type declared
     only in a package whose assembly has not loaded yet: the lookup loads the program's reference closure first, held
     by the ReflectStructOfLateAssembly behavioral test (red at 58c16d7e0c6). -->

## <a id="under-native-aot-reflectdeepequal-over-a-slice-of-a-basic-type-exits-with-status-2"></a>With the go.* 1.26.11.1 packages or earlier, under Native AOT `reflect.DeepEqual` over a slice of a basic type exits with status 2 {#under-native-aot-reflectdeepequal-over-a-slice-of-a-basic-type-exits-with-status-2}

**Symptom.** In a Native AOT executable (`PublishAot`), `reflect.DeepEqual` ends the program with exit status 2 and a
`System.NotSupportedException` ("... is missing native code or metadata") when it compares two slices whose element is
a boolean, an integer, a float, a complex number or a string: `[]string`, `[]int`, `[]float64` and the rest, also one
level down (`[][]byte`, `[][2]int`) and inside a map or struct (`map[string][]string`). Go and the JIT answer the
comparison. A slice of a defined element type (`type MyInt int`) and every other shape are not affected.

**Fixed in the go.* 1.26.12.1 packages**: `DeepEqual` asks the slice value itself to compare its elements, so Native AOT
has code for every slice type the program holds, and for no other. The go.* 1.24.13.4 through 1.24.13.7 packages and the go.*
1.26.10.1 through 1.26.11.1 packages have the issue; with them, use the workaround below.

**Cause.** To compare such a slice without a `reflect.Value` per element, `DeepEqual` built its comparer at run time
from the element's .NET type, with `MakeGenericType`, `MakeGenericMethod` and `CreateDelegate`. The JIT compiles that
code when it is asked for; a Native AOT image has only the code compiled into it, and nothing in it named these
comparers.

**Workaround** with those packages. Publish without Native AOT: the converted project's default `dotnet publish`
(ReadyToRun) and a framework-dependent build run the same code under the JIT, which answers as Go does. Where Native
AOT is required, compare such slices with `slices.Equal`, or with a loop, instead of `reflect.DeepEqual`.
<!-- 2026-12-09, P5 (seat P5-AOT-DEEPEQUAL, COORD 20261209T094101Z). Found by i9's Native AOT correctness sample at master
     1053fcf9ce (win-x64, the consumer-default partial trim): row CanonicalTypeIdentity line 12 exits 2 in
     reflect_package.tryScalarSliceEqual. Introduced by d1a034b76b (2026-10-21, "reflect: DeepEqual allocates nothing for
     the shapes of TestDeepEqualAllocs"); `git tag --contains d1a034b76b` lists nuget-1.24.13.4 through nuget-1.24.13.7
     and nuget-1.26.10.1 through nuget-1.26.11.1. Reproduced on linux-x64 (ILC from the .NET 10.0.400 SDK): the row
     exits 2 at line 12 with i9's stack, and a 21-case probe exits 2 on 8 of 9 DeepEqual shapes (every admitted element
     kind it reached; only []MyInt passed). The fix replaces spanEqualityOf/genericComparer in
     src/core/reflect/deepequal_impl.cs with a call on the value: IGoReflectSequence.ReflectContentEqual, a default
     member of golib's IArray<T> (src/core/golib/ReflectContentEqual.cs) that compares by GoContentEquality<T>.IsScalar and
     ArrayElementEquality<T>.Equal, and one level down through IGoNestedSpanEquality on slice<T> and array<T>. The
     first cut (872d4d8149, scalarComparerOf, a switch naming each of 17 instantiations in 3 shapes) answered as Go
     does and cost +6,067,712 B of exe on i9's win-x64 control (COORD 20261209T150130Z: half the nested shapes, 45%
     single-level shapes of unused kinds); COORD 20261209T154706Z ruled the dispatch through the value.
     On the row (linux-x64
     Native AOT, one publish each, the same tree with master's deepequal_impl.cs as the baseline): exe 145,781,120 B
     against 145,436,160 (+344,960 B: the row holds all 17 kinds in all 3 shapes, so this is the code for its own
     values), IlcCompile 1,943 s against 1,862 s; the baseline exits 2, the fix prints every line as go run.
     Guarded by the behavioral row DeepEqualScalarSlices (published Native AOT linux-x64: exit 2 at its
     red commit, every line equal to go run at the fix) and GolibTests DeepEqualAllocationTests.EveryScalarKindAnswersAsGoDoes
     (the JIT half: Go's answer and zero allocations for each kind; the JIT cannot show the AOT defect) and
     ContentEqualAnswersOnlyForScalarKinds (the member answers for the scalar kinds and null for every other).
     Release named 1.26.12.1 by COORD 20261209T134736Z (the release ships on the Go 1.26.12 hop); the section's first
     sentence moved from 1.26.11.2 to 1.26.12.1 with it. -->

## <a id="under-native-aot-a-slice-of-complex128-exits-with-status-2"></a>With the go.* 1.26.11.1 packages or earlier, under Native AOT a slice of `complex128` exits with status 2 {#under-native-aot-a-slice-of-complex128-exits-with-status-2}

**Symptom.** In a Native AOT executable (`PublishAot`), the first operation that makes or reads a `[]complex128`
(`make`, `copy`, `append`, printing it) ends the program with exit status 2 and a `System.InvalidOperationException`:
"go2cs: System.Numerics.Complex occupies 16 bytes and reports no instance fields". Go and the JIT run it. A single
`complex128` value, a map or channel of them, and a struct holding one ran in the same program.

**Fixed in the go.* 1.26.12.1 packages**: golib keeps the field metadata of `System.Numerics.Complex`, the .NET type
of `complex128`, in a Native AOT image. The go.* 1.24.13.4 through 1.24.13.7 packages and the go.* 1.26.10.1 through
1.26.11.1 packages have the issue; with them, use the workaround below.

**Cause.** golib decides whether an element type occupies storage from the type's fields, and refuses by name a
struct that occupies storage but reports no fields. `complex128` is the one Go basic type whose .NET type is in the
.NET framework rather than in golib, and the template's `TrimMode=partial` trims the framework: the Native AOT image
kept `Complex`'s layout but not its field metadata.

**Workaround** with those packages. Publish without Native AOT: the converted project's default `dotnet publish`
(ReadyToRun) and a framework-dependent build run the same code under the JIT.
<!-- 2026-12-09, P5 (seat P5-AOT-DEEPEQUAL; COORD 20261209T143348Z ruled the fix in-seat). Unmasked by the DeepEqual fix:
     the row DeepEqualScalarSlices, published Native AOT linux-x64 at 872d4d8149, printed lines 1-3 and exited 2 at line 4
     ([]complex128) in GoFieldMetadata.InstanceFields <- GoZeroSizeFacts.Classify <- GoZeroSizeFacts`1[Complex] <- slice`1.
     An 8-case probe at the same golib (linux-x64, ILC from the .NET 10.0.400 SDK, partial trim, one case per process,
     every case equal to go run on the JIT) exited 2 on copy into make([]complex128, 2) (slice`1 ctor), append, and
     Println of a []complex128 (reflect Value.Index -> ElemRefBox), and passed on a struct with a complex128 field (printed,
     and a []struct copied: Classify stops at the struct's first, non-zero-size field), map[complex128]int, chan complex128,
     and DeepEqual of such a struct. The refusal is 459336259c6 (2026-10-02); `git show <tag>:src/core/golib/GoFieldMetadata.cs`
     carries it from nuget-1.24.13.4 through nuget-1.26.11.1 and not at nuget-1.24.13.3. Before it the same Classify read
     GetFields directly, so an image without Complex's field metadata would have classified Complex as zero-size: read
     from the code, NOT measured, and not stated above. Fixed by a DynamicDependency on Complex's fields at
     GoFieldMetadata.InstanceFields (src/core/golib/GoFieldMetadata.cs). Census of the other basic types: golib.csproj's
     aliases map every Go basic type to a C# primitive or a golib struct except complex128 (System.Numerics.Complex);
     its one other framework struct, GoBigConst (System.Numerics.BigInteger), carries untyped constant arithmetic and is
     never the type of a Go value. At the fix (f974d6b211's tree plus this change, same SDK and trim), the row exits 0
     with 0 lines differing from go run and no IL3050 warning in deepequal_impl.cs, and the probe answers 8 of 8 as go run.
     Guarded by the AOT row (line 4) and the probe; a JIT test cannot see it. -->

## <a id="with-the-go-126111-packages-or-earlier-reflectsliceat-exits-with-status-2-under-native-aot"></a>With the go.* 1.26.11.1 packages or earlier, `reflect.SliceAt` exits with status 2 under Native AOT, and refuses a pointer element type {#with-the-go-126111-packages-or-earlier-reflectsliceat-exits-with-status-2-under-native-aot}

**Symptom.** In a Native AOT executable (`PublishAot`), `reflect.SliceAt(t, p, n)` with a non-nil `p` ends the program
with exit status 2 and a `System.NotSupportedException` ("... is missing native code"), measured with an `int` element
type and reached the same way for every element type. Under the JIT, and in a build without Native AOT, it works for an
element type that is not a pointer; for a pointer element type (`reflect.SliceAt(reflect.TypeOf(p0),
unsafe.Pointer(&ptrs[0]), n)` over a `[N]*T`) it panics with "go2cs: native pointer array: ... no reader for it was
compiled", where Go returns the slice. For an array element type (`reflect.SliceAt(reflect.TypeOf([2]byte{}), p, n)`)
it panics with "reflect.SliceAt: len out of range".

**Fixed in the go.* 1.26.12.1 packages**: `reflect.SliceAt` asks the slice type itself for the slice, so Native AOT has
the code for every element type, and it reaches the pointer's storage as Go's `(*T)(p)` does, so a pointer element type
works too. It reads an array element's size with the array's length. Inferred from the code, not measured on each release: the go.* 1.24.13.7 through 1.26.11.1 packages exit 2
under Native AOT, and the go.* 1.26.10.1 through 1.26.11.1 packages refuse a pointer element type; with them, use the
workaround below.

**Cause.** The runtime library built the slice with `unsafe.Slice` instantiated for the element type at run time, by
`MakeGenericMethod`. Native AOT cannot make a generic method it never compiled. Separately, the pointer reached
`unsafe.Slice` as a number (a cast through `uintptr`), which loses the storage an array of pointers needs, so
`unsafe.Slice` read the number as memory the Go runtime did not allocate and refused it.

**Workaround** with the go.* 1.26.11.1 packages. Publish without Native AOT, and for a pointer element type use
`unsafe.Slice((*T)(p), n)` in place of `reflect.SliceAt`.
<!-- 2026-12-10, P5 (seat P5-AOT-SLICEAT, COORD 20261209T121551Z (a) and 124149Z). Behavioral row ReflectSliceAtShapes
     (int, string, struct and pointer element types, SliceAt(t, nil, 0), SliceAt(t, nil, 1) panics), published Native
     AOT linux-x64 (ILC from the .NET 10.0.400 SDK, partial trim). At the red row aef36af1c7a (master 85f14bbaf4's
     hand-own): the executable exits 2 at line 1 (int),
     "'go.reflect_package.sliceAtOverPointerT[System.IntPtr](go.uintptr,System.IntPtr)' is missing native code.
     MethodInfo.MakeGenericMethod() is not compatible with AOT compilation", so lines 2 to 6 are not reached; executable
     144,050,496 bytes, IlcCompile 990 s. Under the JIT there, line 4 (the pointer element) panicked "native pointer
     array: *[4]*main.rSA over memory the Go runtime did not allocate", from unsafe.Slice under sliceAtOverPointerT, and
     the other lines matched go run. At the fix 67361c2982b: AOT 6/6 equal to go run, rc 0, no IL3050 warning at the
     SliceAt site, executable 144,622,224 bytes (+571,728 bytes, 0.40%, against the red row's), IlcCompile 916 s; JIT
     6/6. The fix: golib's IGoReflectSliceAt, which slice<T> carries, hands T to reflect's IGoSliceAtBuilder (a generic
     virtual method), as IGoReflectMake does for MakeSlice; and unsafe.Pointer.To<T>(p) in place of (ж<T>)(uintptr)p.
     GolibTests ReflectSliceAtFaceTests: the face's dispatch, and SliceAt over a [4]*int, which fails at the old
     hand-own with the same refusal. Range: sliceAtOverPointerT is in src/core/reflect/value_impl.cs at nuget-1.24.13.7,
     1.26.10.1 and 1.26.11.1, and the refusal in src/core/golib/NativeArrayOpeners.cs at nuget-1.26.10.1 and 1.26.11.1
     and not at nuget-1.24.13.7. The Pointer() identity of the result is not covered: that is TestSliceAt's disclosed
     class.
     2026-12-22, P6 (claude/p6-reflect2-as-published): the array element type. SliceAt asked GoSizeOf for the element's
     size without the array's length, got -1, and refused every length; the same line is at nuget-1.24.13.7, 1.26.10.1
     and 1.26.11.1. Red on T39's tip 863af517fe; behavioral row ReflectSliceLinknamePull, line "slice at". -->

## <a id="with-the-go-126111-packages-or-earlier-reflectcopy-repeats-elements-of-an-overlap"></a>With the go.* 1.26.11.1 packages or earlier, `reflect.Copy` repeats elements when the destination overlaps the source from behind {#with-the-go-126111-packages-or-earlier-reflectcopy-repeats-elements-of-an-overlap}

**Symptom.** `reflect.Copy(reflect.ValueOf(s[1:]), reflect.ValueOf(s))` over `s := []string{"a", "b", "c", "d"}` leaves
`[a a a a]`, with no error, where Go leaves `[a a b c]`. A copy whose destination starts before the source in the same
array, and one between two arrays, are right.

**Cause.** The runtime library copied from the first element to the last, so each element was overwritten before it was
read.

**Fixed in the go.* 1.26.12.1 packages**: a destination that starts after the source is filled from its end.

**Workaround** with the go.* 1.26.11.1 packages. Use the built-in `copy(s[1:], s)`, or copy the source first.
<!-- 2026-12-22, P6 (claude/p6-reflect2-as-published). Found by GolibTests MapLinknameForwardTests, whose bridge for
     reflect.typedslicecopy answers through reflect.Copy. The one forward loop is at nuget-1.24.13.7, 1.26.10.1 and
     1.26.11.1 (read, not run there). Guards: that test and behavioral row ReflectSliceLinknamePull, line "overlap". -->

## <a id="with-the-go-126111-packages-or-earlier-reflectmakefunc-with-two-or-more-results-exits-with-status-2-under-native-aot"></a>With the go.* 1.26.11.1 packages or earlier, a function made by `reflect.MakeFunc` with two or more results exits with status 2 under Native AOT {#with-the-go-126111-packages-or-earlier-reflectmakefunc-with-two-or-more-results-exits-with-status-2-under-native-aot}

**Symptom.** In a Native AOT executable (`PublishAot`), calling a function that `reflect.MakeFunc` made for a func type
with two or more results ends the program with exit status 2 and a `System.MissingMethodException` ("No parameterless
constructor defined for type 'System.ValueTuple`2[...]'"). A made function with no result or one result works; without
Native AOT every number of results works.

**Fixed in the go.* 1.26.12.1 packages**: the made function builds its results without a constructor, so Native AOT
has what it needs for every number of results. Inferred from the code, not measured on each release: the go.* 1.23.12.3
through 1.26.11.1 packages exit 2 under Native AOT; with them, use the workaround below.

**Cause.** A Go func with several results is a C# function returning a `ValueTuple`. The runtime library built that
tuple with `Activator.CreateInstance`, which needs the tuple's constructor at run time. Native AOT keeps no constructor
for a tuple type the program only names as a func type's result, so the call found none.

**Workaround** with the go.* 1.26.11.1 packages. Publish without Native AOT, or give the made function a single result
(a struct holding the values).
<!-- 2026-12-10, P5 (seat AOT-MAKEFUNC-MULTIRESULT, COORD 20261210T034119Z). Behavioral row ReflectMakeFuncResults (one
     result; two (intSwap); three mixed (string, int, error); a named result type with a struct and a pointer to it;
     nine results, which nest past seven; Value.Call on a made func), published Native AOT linux-x64 (ILC from the .NET
     10.0.400 SDK, partial trim). At the red row e0a8cebaf5d (master 85f14bbaf4's hand-own): line 1 matches go run,
     then the executable exits 2 at line 2, "No parameterless constructor defined for type
     'System.ValueTuple`2[System.IntPtr,System.IntPtr]'" from packResultTuple's Activator.CreateInstance, so lines 3
     to 6 are not reached; executable 143,801,168 bytes, IlcCompile 1,026 s. JIT 6/6 there. A plain Native AOT probe
     (a console program, no golib) read the cause: a tuple type the program never constructs answers zero
     constructors and zero fields, and Expression.New finds no constructor either; a DynamicDependency(PublicFields)
     on each open ValueTuple definition restores the fields of every instantiation, a PublicConstructors one restores
     the constructors at a larger size. The fix writes the fields of an uninitialized box, with the eight
     DynamicDependency(PublicFields) lines on packResultTuple. At the fix 68da5ea5823: AOT 6/6 equal to go run, rc 0,
     executable 143,826,112 bytes (+24,944 bytes, 0.02%, against the red row's), IlcCompile 932 s; no IL3050 or trim
     warning at packResultTuple. GolibTests MakeFuncResultTupleTests pins the list (red
     with any arity removed) and the 2-, 8- and 9-result shapes. Range: Activator.CreateInstance(tupleType, args) is in
     src/core/reflect/makefunc_impl.cs at every nuget tag from 1.23.12.3 through 1.26.11.1 and not at 1.23.12.2.
     The workaround (P3 NIT 2): row line 7 returns one struct, `func(string) pair`; at the fix plus that line, JIT and
     Native AOT both print go run's 7 lines (rc 0, executable 143,834,704 bytes, IlcCompile 1,161 s). MakeFunc's
     one-result return (`outs.Length == 1 ? marshalled[0]`, which never reaches packResultTuple) is byte-identical at
     e0a8cebaf5d, so the workaround holds on the older packages by that code identity, not by a run on them. -->

## <a id="the-printed-type-of-an-anonymous-struct-can-leave-out-a-field-name"></a>With go2cs 1.26.12.1 or earlier, the printed type of an anonymous struct can leave out a field name {#the-printed-type-of-an-anonymous-struct-can-leave-out-a-field-name}

An anonymous struct has an ordinary field whose name is the name of its type. The struct's type prints without the field's
name, as if the field were embedded:

```go
type Inner struct{ B int }

v := struct{ Inner Inner }{Inner{2}}
fmt.Printf("%T\n", v) // Go: struct { Inner main.Inner }; go2cs 1.26.12.1: struct { main.Inner }
```

The same happens with a pointer, `Inner *Inner`, and with a field of any named type, an interface among them. It is the text
only: `%T`, `%#v`, the `String` method of the `reflect.Type`, and a panic's message that names the type. The field's `Name`
and `Anonymous`, the JSON of the value, type assertions and comparisons are as in Go, and so is a struct type with a name.

The other way round, an embedded field prints a name that Go leaves out where the type is an instance of a generic type or
an alias: `struct{ *Box[int] }` prints `struct { Box *main.Box[int] }`, and `struct{ byte }` prints `struct { byte uint8 }`.

**Fix.** Fixed in 1.26.12.2; build with its packages.

**Workaround.** Declare the struct type under a name of its own, or give the field another name.

Tracked in [#61](https://github.com/ritchiecarroll/go2cs/issues/61).
<!-- 2026-12-25 (R, COORD 20261225T160101Z and 161341Z; the cure is row J310, January). P1's find (154858Z). Six forms of an
     anonymous struct compared with go run on windows/amd64, the packages of run 51720193366 with the generator of row 545, and
     1.26.11.1: the same six texts are wrong in both; Name, Anonymous, Type, json.Marshal, json.Unmarshal and %+v are as in Go.
     1.26.11.1 also took struct{ Inner Inner } for struct{ Inner } in a type assertion; that is right now.
     2026-12-26 (P1, claude/p1-jan-anon-struct-text, J310): 37 forms run beside go1.26.12 on linux/amd64, Debug: wrong in the
     same places at a6dc9887b8 and with 1.26.11.1, all equal to Go with the cure. Guard: behavioral row AnonStructTypeText. -->

## <a id="with-the-go-126111-packages-or-earlier-under-native-aot-decoding-a-map-whose-values-are-structs-can-exit-2"></a>With the go.* 1.26.11.1 packages or earlier, under Native AOT, decoding a map whose values are structs can exit 2 {#with-the-go-126111-packages-or-earlier-under-native-aot-decoding-a-map-whose-values-are-structs-can-exit-2}

**Symptom.** A Native AOT executable (`PublishAot`) that decodes into a map whose value or key type is a struct, or a
named type over a number, string or slice, exits with code 2 and a .NET `NotSupportedException` saying
``'go.GoTypeOps`1[...]' is missing native code or metadata``. This is measured with `encoding/json`'s `Unmarshal` into a
`map[string]T` field and with `encoding/gob`'s `Decode` of the same shape. The same program run under the JIT, or
published without Native AOT, prints what Go prints. A struct reached only as a slice or array element decodes,
because both decoders fill elements in place.

**Fixed in the go.* 1.26.12.1 packages**: every converted struct, and every named type the converter emits as a
C# struct, now names its own operations for reflection in compiled code, so Native AOT has the code `reflect.New`
needs for it whichever package reaches it. Inferred from the code, not measured on each release: the go.* 1.24.13.6
through 1.26.11.1 packages have the issue; with them, use the workaround below.

**Cause.** The decoders build each map value and key with `reflect.New`. The runtime library answers `reflect.New`
from the type's own operations, which go2cs's source generator emitted only for a type whose pointer its package
spells (`*T`), and otherwise builds them at run time with `MakeGenericType`. Native AOT cannot build them at run
time for a value type it never compiled, and a type that only appears as a map value is never pointed to in source.

**Workaround** with the go.* 1.26.11.1 packages. Publish without Native AOT: the converted project's default
`dotnet publish` (ReadyToRun) and a framework-dependent build run the same code under the JIT.

<!-- Found 2026-12-09 (COORD's .5 showstopper dispatch 20261209T124004Z): a Native AOT consumer decoding JSON into a
     struct whose field is a map with struct values exited 2 from golib's GoTypeOps.dynamicOps. Fix: seat
     claude/p6-aot-typeops, which retires go2cs-gen's TypeOpsScope (the face only on a type whose pointer its compilation
     spells) and gives every struct, and every struct-kind named type, its IGoTypeOpsSource face. Measured on linux-x64
     (TrimMode partial) with the behavioral row AotDecodeStructValues, one group per decoder route: at master 85f14bbaf4
     groups 1, 4, 5, 7, 10, 11, 14, 15, 16 and 17 exit 2 (json and gob map values and struct map keys, a map under a
     pointer field, a struct from a package main does not import, a generic decode, named number, string and slice map
     values); slice elements, array elements, a json chan field, a gob pointer map key with a chan field, and xml pass.
     At the fix all 17 pass and print what go run prints; the executable is 3.4% larger (203,743,648 to 210,736,192
     bytes). GolibTests TrimStage3c2bTests.ATypeItsPackageNeverPointsToNamesItsOwnOps fails at master. The AOT red and green
     were read by hand: the hosted legs run the row under the JIT, where master is green too. The standing regression
     guards are GenTests GoTypeOpsSourceTests.ANeverPointedToStructCarriesItsFace (the generator's emission) and that
     TrimStage3c2b FromSource pin (the runtime's choice). Range: the trim stage that made the face conditional,
     a134891aec, is an ancestor of the tag commits nuget-1.24.13.6, 1.24.13.7, 1.26.10.1, 1.26.10.2, 1.26.10.3 and
     1.26.11.1 (git tag --contains, and git merge-base --is-ancestor per tag); src/gen/go2cs-gen/TypeOpsScope.cs is
     present at each of those six tags and absent at nuget-1.24.13.5. The fix ships in .5, released as 1.26.12.1 (COORD
     20261209T200606Z). -->

## <a id="on-apple-silicon-runtimegoarch-reports-amd64"></a>With the go.* 1.26.11.1 packages or earlier, on Apple silicon the standard library is the `amd64` build {#on-apple-silicon-runtimegoarch-reports-amd64}
<!-- 2026-11-26 (P5, D2 of DESIGN-darwin-arm64-flavour.md; COORD 20261126T214931Z, G's pack NOTE): D2 adds darwin/arm64
     to the corpus universe, and D7 (the pack flip: push-nuget's osx-arm64 map, pack-flavour-guard's osx-arm64 pair,
     release-smoke and aot-smoke off the unbound list) is what makes the osx-arm64 package carry it. Until D7 this entry
     describes the shipped packages unchanged; D7 rewrites it. -->

The `go.*` packages through 1.26.11.1 ship the `darwin/amd64` standard library in their `osx-arm64` assets, the
same build their `osx-x64` assets carry. On an Apple-silicon Mac a converted program runs as a native arm64 .NET
process, and `runtime.GOARCH` reads `arm64`, as Go's own program on the same Mac does, but everything Go decides by
architecture at build time follows `amd64`: Go's `_arm64.go` files are not in the packages, `internal/goarch`
reports `amd64`, and a constant Go computes from the architecture keeps its `amd64` value.

**Fixed in the go.* 1.26.12.1 packages**: their `osx-arm64` assets are the `darwin/arm64` build, so on Apple silicon
`internal/goarch` reports `arm64` and Go's `_arm64.go` files are in the packages, as in Go. Take every `go.*` package
from 1.26.12.1 or later; go2cs's build check stops a build that mixes them.

**Workaround** with the 1.26.11.1 packages: rely on `runtime.GOARCH` for the machine's architecture, never on the
presence of an architecture-specific path in the standard library.
<!-- 2026-12-04 (G), the .5 release day pass, as the 2026-11-27 note below asks: rewritten for D6 (train 19, merge
     794356390d, claude/p5-darwin-arm64-d6: the osx-arm64 assets carry darwin/arm64) and D7 (train 20, merge
     00e05ac55a: the osx-arm64 re-bank, its interim pin removed), and moved under Issues in older versions with its id.
     The body before this pass described the 1.26.11.1 packages; it is condensed above. The 24 syscall constants Go
     declares only for darwin/amd64, gone from the osx-arm64 assets, are in the release notes' Upgrading section. -->
<!-- Source: BOARD 2026-11-05 (C1, master reds seat), "runtime.GOARCH reads amd64 on Apple silicon", with its two
     2026-11-06 amendments. Measured on the GitHub-hosted osx-arm64 runner: master's darwin osx-arm64 behavioral red
     (run 41964964302, BuildInfoSettings, stdout mismatch C# vs Go); osx-x64, linux and windows agree because their host
     is amd64. Constants, read at master 72043c1a66 on 2026-11-08, the same in all three flavours:
     src/core/runtime/linux-amd64/extern.cs:375 (`GOARCHᵇ = "amd64";`) and, until the run-time GOARCH seat of 2026-11-09,
     windows' and darwin's extern.cs at the same line;
     src/core/internal/goarch/amd64/zgoarch_amd64.cs (GOARCH "amd64", IsAmd64 1, IsArm64 0) is the only zgoarch file; and no
     *_arm64.cs file exists anywhere under src/core. debug.ReadBuildInfo's GOARCH setting is composed from runtime.GOARCH
     (src/core/runtime/debug/stubs_impl.cs:210 (`GoModInfoAttribute.Compose(…runtime_package.GOARCH.ToString()`)). The run-time feature read is batch 216
     (C1, claude/c1-aes-arm64): internal/cpu's ARM64 flags are filled on an arm64 process, so crypto/tls's
     hasGCMAsmARM64 holds. Open and owned after 1.26.10.3: the BOARD row's fix shapes (a run-time GOARCH for the shared
     darwin flavour, with its census of compile-time GOARCH branches, or a per-architecture darwin build). -->
<!-- Amended 2026-11-09 (G, the run-time GOARCH seat, claude/g-goarch-runtime): the first fix shape landed, for darwin
     only. The heading was "On Apple silicon, `runtime.GOARCH` reports `amd64`"; its old id is kept explicitly, because
     NEWS.md (1.26.10.3) links it. runtime.GOARCH and internal/buildcfg's defaultGOARCH are displaced for darwin
     (src/go2cs/manualTypeOperations.go manualConversionConsts) and read the process architecture
     (src/core/runtime/darwin-amd64/goarch_darwin_impl.cs, src/core/internal/buildcfg/darwin-amd64/zbootstrap_darwin_impl.cs).
     The census of record: docs/phase4/DESIGN-comparator-arms.md §5, layer 2, plus census E (consts folded from
     runtime.GOARCH: defaultGOARCH incoherent, 4 inert or equivalent). The linux and windows flavours still read amd64 on an
     arm64 host (BOARD 2026-11-09), and no package ships for those. -->
<!-- Amended 2026-11-09 (G, the same seat, by P2's CENSUS-goarch-linux-windows.md): the windows flavour does the same
     (src/core/runtime/windows/goarch_windows_impl.cs, src/core/internal/buildcfg/windows/zbootstrap_windows_impl.cs),
     so Windows on Arm reads arm64. That is unmeasured on an arm64 Windows host: the os-matrix has no windows-arm64
     runner, and no package ships for it. linux keeps amd64: its syscall numbers and struct layouts are linux/amd64's,
     so a linux/arm64 host needs a flavour of its own (owner ruling, 2026-11-09: in .4). -->
<!-- Amended 2026-11-09 (G, the linux/arm64 flavour's corpus apply): the two constants' paths above are re-cited to
     where the apply moved the files, content unchanged (runtime's linux/extern.cs to linux-amd64/, internal/goarch's
     zgoarch_amd64.cs to amd64/). "The only zgoarch file" and "no *_arm64.cs file" describe the tree as read on
     2026-11-08: the apply lays a linux/arm64 flavour out beside the three (src/core/runtime/linux-arm64/extern.cs,
     src/core/internal/goarch/linux-arm64/zgoarch_arm64.cs). It compiles there and does not run yet, and no package
     ships for it. The darwin and windows flavours are as this entry describes them. -->
<!-- Amended 2026-11-27 (P5): the pack flip the 2026-11-26 note under the heading calls D7 is D6 of
     DESIGN-darwin-arm64-flavour.md (section 9), seated on
     claude/p5-darwin-arm64-d6. The entry still describes the published packages, which carry the darwin/amd64 build on
     osx-arm64 until the release that ships D6; it is rewritten on that release day, beside the entry in
     docs/DRAFT-news-next.md ("On Apple silicon the packages carry the arm64 standard library"). The packed stages stay
     off the flavour probe: they consume packed bytes and build nothing from src/core. -->

## With go2cs 1.26.11.1 or earlier, a `-recurse=nuget` conversion reads an older local go2cs root and emits names the packages do not have

**Symptom.** A program converted with `go2cs -recurse=nuget` does not build against the published `go.*` packages,
with `CS0426` on a standard-library name that carries a `Δ` prefix the packages no longer have, for example
`reflect_package.ΔKind`. The conversion itself reports no warning and exits 0. The names affected are the
standard-library names that earlier go2cs releases prefixed with `Δ` and the published packages no longer do, about
170 across about 70 packages, among them `time.Second`, `time.Month`, `reflect.Type`, `reflect.Value` and
`os.Signal`, so most programs converted on such a machine meet it.

**Fixed in go2cs 1.26.12.1**: under `-recurse=nuget` the converter reads standard-library names only from the
metadata built into it, and says once when it finds a local go2cs standard library that it does not read. go2cs
1.26.11.1 and earlier have the issue; with them, use the workaround below.
<!-- 2026-11-23 .5 docs pass (P1), UX-8, at master 97cca467a2: was "Fixed in the next go2cs release". The fix is on
     master since 2026-11-20, train 1 (claude/i9-nuget-metadata-precedence, merge 6379495c3b); publishedStdLibRecord
     is in src/go2cs at 97cca467a2. -->


**Cause.** Under `-recurse=nuget` the converter still looks for a local go2cs root: `-go2cspath` when it is given,
else the `GO2CSPATH` environment variable, else `~/go2cs` (`%USERPROFILE%\go2cs` on Windows). When that folder holds
a go2cs standard library, the converter reads each imported package's names from it, ahead of the metadata built
into the converter, which is the metadata that matches the published packages. A root from an older go2cs release,
such as one left by an earlier `deploy-core` or a go2cs clone, supplies that release's names. On a machine with no
such folder and `GO2CSPATH` unset, the emission is correct.

**Workaround** with go2cs 1.26.11.1 and earlier. Make the run unable to find an old root: unset `GO2CSPATH` and pass `-go2cspath` an empty folder, or
move the old `~/go2cs` aside for the run. Then convert again. Measured on `windows-amd64` and `linux-x64`.

<!-- Found 2026-11-20 by the sqlite-cs staging at the 1.26.11.1 release converter (5dd5cafd5b): i9 (COORD inbox
     20261120T073737Z-i9, windows-amd64) traced CS0426 reflect_package.ΔKind to a stale ~/go2cs deploy whose
     core/reflect/package_info.cs carries the pre-OQ2 GoTypeAlias("Kind", "ΔKind") record, read by
     importOperations.go loadImportedTypeAliases before the embedded stdlib-metadata.txt (which has no Δ); a GO2CSPATH
     pointed at an empty folder gave reflect.Kind. P5 (20261120T073911Z-P5, linux-x64) reproduced it in three arms on
     the sqlite-cs demo: no root and the release tree as root both clean, a pre-OQ2 clone as -go2cspath gives the
     ΔKind alias. resolveGo2CSPath skips the root warning for nugetRefs, so the run is silent. The .5 fix (i9: a
     PublishedStdLib dependency reads the embedded record first) retires this entry. First .5 docs item, COORD
     2026-11-20 07:40Z.
     The fix, claude/i9-nuget-metadata-precedence (954b184a3d, then this note): publishedStdLibRecord is read before any
     on-disk package_info.cs for a PublishedStdLib dependency, and resolveGo2CSPath gives a one-time notice when
     -recurse=nuget finds a core\ tree under its root (keyed on core\, since i9's stale root had no core\golib).
     The scope above is the census in docs/phase4/data/nuget-metadata-precedence/census-oq2.txt: the embedded record at
     780cb9b34f (the last before OQ2) against 47ce71a520 lists 208 Delta-renames dropped by OQ2 in 91 sections, 169
     distinct names in 72 packages once the per-platform sections are folded, and 0 left at 47ce71a520. COORD
     2026-11-20 11:36Z: the census goes here, and the entry reads "fixed in the next release" at landing. -->

## <a id="under-native-aot-a-type-assertion-to-error-that-the-method-set-decides-can-answer-false"></a>With the go.* 1.26.11.1 packages or earlier, under Native AOT a type assertion to `error` that the method set decides can answer false {#under-native-aot-a-type-assertion-to-error-that-the-method-set-decides-can-answer-false}

**Symptom.** In a Native AOT executable (`PublishAot`), a Go type assertion to `error` answers `ok == false` for a value
whose method set has `Error() string` when no compile-time adapter for that pair exists. Measured with
`var p any = new(runtime.PanicNilError); _, ok := p.(error)`: Go and the JIT answer `true`, Native AOT answers `false`.
No exception is raised, so the program goes on with the wrong answer. A failing assertion still answers correctly.

**Fixed in the go.* 1.26.12.1 packages**: `error` declares a second run-time shell that holds the value without a generic
type closed over it, so Native AOT has code for it and the assertion answers as Go's does. The go.* 1.26.11.1
packages and earlier have the issue; with them, use the workaround below.
<!-- 2026-11-23 .5 docs pass (P1), UX-8, at master 97cca467a2: was "Fixed in the next go2cs release". The fix is on
     master since 2026-11-21, train 3 (claude/p2-aot-structural-hit, merges a9ee17b1eb, 82110652f9, 42d78181d4);
     golib's error.cs stamps errorObjectShell at 97cca467a2 and not at nuget-1.26.11.1. -->


**Cause.** The runtime library finds the method (its method-set check answers `true`), then builds the interface value
from `error`'s run-time shell, `error<T>`, closed over the value's type with `MakeGenericType`. Native AOT has no code
for that instantiation, and `error` declared no second shell that needs none, so the assertion read as a miss.
Inferred from the code, not measured: interfaces the converter generates declare that second shell, so this reaches
`error` and not them.

**Workaround** with the go.* 1.26.11.1 packages. Publish without Native AOT: the converted project's default
`dotnet publish` (ReadyToRun) and a framework-dependent build run the same code under the JIT, which answers as Go
does.

<!-- Found 2026-11-21 by P2 while adding a judged true line to the os-matrix aot-smoke consumer
     (src/tests/PackageTests/PackageSymbols) for the train 1 ReceiverKeyOf crash fix. linux-x64, ILC 10.0.14: the
     consumer read "false" for the PanicNilError assertion at the fix, at master before train 1 (1fa80494ee) and
     "true" under the JIT. A diagnostic image read builtin.Implements<error> true, p.(runtime.Error) true (a compile-time
     adapter) and p.(error) false. error.cs, AdapterBinder.cs and builtin.cs are unchanged between nuget-1.26.11.1 and
     1fa80494ee, so the go.* 1.26.11.1 packages carry it (inferred). Its fix is seat claude/p2-aot-structural-hit.
     The fix, claude/p2-aot-structural-hit (05728981b3): golib's errorObjectShell, stamped as error's object shell, holds
     the value as object and forwards Error through the binder's GoShellBinding. The consumer, judged on both lines,
     read "false; false" at the red arm 61ce8a52fc and "false; true" at the fix under Native AOT (linux-x64, ILC
     10.0.14), the image 32 bytes larger; GolibTests ErrorObjectShellTests, 4 tests, fail with the shell unstamped. -->

## <a id="under-native-aot-converting-a-function-to-a-go-defined-func-type-is-slow"></a>With go2cs 1.26.11.1 or earlier, under Native AOT, converting a function to a Go-defined func type is slow {#under-native-aot-converting-a-function-to-a-go-defined-func-type-is-slow}

**Symptom.** A Native AOT executable whose code often converts a function to a func type that Go code declared with
`type` runs markedly slower than Go. A typical case is an AST visitor passed to a walk on every node: `go/ast`'s
`Inspect`, for one, converts the function it is given to its own func type each time it is called. This holds for code
converted with go2cs 1.26.11.1 or earlier and for the go.* packages of those releases (`go/ast`'s `Inspect` from
1.24.13.1). The same code under the JIT is slower too, by much less.

**Cause.** Those releases convert to a defined func type through golib's `NilSafeDelegateConversion`, which builds the
new delegate from the function's target and method through reflection on every conversion. Native AOT makes that far
more costly than the JIT does.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The conversion is now a copy of the delegate with no reflection
(`f is {} fnᴛ1 ? new inspector(fnᴛ1) : null`), and the go.* 1.26.12.1 packages are converted that way.

**Workaround** with the earlier releases. Publish such a program without Native AOT: the converted project's default
`dotnet publish` (ReadyToRun) runs the same code under the JIT. Where the Go code allows, convert the function once,
outside the loop, and reuse the converted value.
<!-- 2026-12-04 (G), the .5 release docs seat, wrote the entry from COORD's dispatch 20261204T074925Z item 1d (the line
     the owner accepted, "C is fine, fix it in .6"). It said the 1.26.12.1 packages were slower than earlier ones, the
     cause arriving with the defined-func-type delegates (train 10, merge d62a18c559), and that the JIT was not
     affected; all three were wrong. 2026-12-18 (P5, folded on P3's VERDICT 20261218T070227Z): moved here, condensed,
     with its id, which issue #43 links. The helper predates d62a18c559 (callers at nuget-1.23.12.3, go/ast's Inspect at
     nuget-1.24.13.1), and the fix 8af9691a5a measured PerfFuncConv on the i9 at Go 58.2 ms, base JIT 7,633.3 ms and
     base AOT 204,506.1 ms, copy JIT 277.7 ms and copy AOT 397.3 ms. The emitted form is master's
     src/core/go/ast/walk.cs:439 (`Walk(new inspectorᴠVisitor((f is {} fnᴛ1 ? new inspector(fnᴛ1) : null)), node);`). -->

## <a id="with-go2cs-126111-or-earlier-a-parallel-assignment-with-a-parenthesized-target-loses-a-value"></a>With go2cs 1.26.11.1 or earlier, a parallel assignment whose first targets stand in parentheses loses a value {#with-go2cs-126111-or-earlier-a-parallel-assignment-with-a-parenthesized-target-loses-a-value}

**Symptom.** `(*p), y = y, (*p)` leaves the same value in both variables, and `func swap(a, b *int)` with the body
`(*a), (*b) = (*b), (*a)` does not swap. The program builds and nothing reports it. The same holds for a variable, a
field, an element and a map entry in parentheses, `(x), (y) = (y), (x)`. When the right side panics, as in
`(*p), y = 5, a[9]`, `*p` is already 5 after a recover, where Go stores nothing.

**Cause.** The converter did not recognize a target in parentheses as a place that already exists, so it wrote one
assignment after another, and the second read what the first had stored.

**Fix.** Re-convert with a go2cs release after 1.26.11.1. A target reads through its parentheses, and the statement is
one C# assignment, `(p.Value, y) = (y, (p.Value));`.

**Workaround.** Remove the parentheses around the targets: `*p, y = y, *p` was always right.

<!-- 2026-12-22 (P2, claude/p2-parenthesized-targets; COORD 20261222T185751Z and 190646Z, found by the account A reviewer
     on 3f7dca663b: nine of thirteen lines wrong). The nuget-1.26.11.1 converter writes the same two statements. Cured in
     parenTargets.go. Held by the row ParenthesizedTargets (values and panics beside go run) and by
     TestAParenthesizedTargetEmitsAsThePlainOne. -->

## <a id="a-deferred-calls-receiver-runs-after-a-spread"></a>With go2cs 1.26.11.1 or earlier, a deferred call's receiver runs after a multi-value call in its arguments {#a-deferred-calls-receiver-runs-after-a-spread}

In `defer mk().show(sum(pair()))`, where `pair` returns two values and `show` has a value receiver, Go runs `mk`, then
`pair` and `sum`; the converted program ran `pair` first, without a message. The same with `go`. `defer gs.two(pair())`
passed the package variable `gs` as it was before `pair`, where Go passes it as `pair` leaves it. An assignment to a map
element keyed by a byte slice, `m[string(key())] = sum(pair())`, ran `key` after `pair`. Fixed in 1.26.12.1. Workaround on
earlier versions: take the receiver, or the key, into a variable first.
<!-- 2026-12-24 (C4, claude/c4-day-defer-receiver-order; COORD's reviewers found the first and the last form). The deferred
     callee was planned as a method value, whose receiver copy a go or defer statement never writes (operandOrderPlan). -->

## <a id="with-go2cs-126111-or-earlier-a-deferred-method-of-an-embedded-struct-can-read-its-index-too-late"></a>With go2cs 1.26.11.1 or earlier, a deferred method of an embedded struct can read its index too late {#with-go2cs-126111-or-earlier-a-deferred-method-of-an-embedded-struct-can-read-its-index-too-late}

**Symptom.** In `defer s[i].Flush()`, `Flush` is a pointer method that comes from a struct embedded by value in the element's
type, and it returns a value or takes `...` arguments. The converted program reads `s`, `i` or a pointer in front of
`Flush` when the function returns, where Go reads them at the `defer`. If `i` has changed by then, another element is
flushed. The same with `go`. Nothing reports it:

```go
type Buf struct{ name string }

func (b *Buf) Flush() error { fmt.Println("flush", b.name); return nil }

type File struct{ Buf }

s := []File{File{Buf{"a"}}, File{Buf{"b"}}}
i := 0
defer s[i].Flush() // Go: flush a, go2cs 1.26.11.1: flush b
i = 1
```

**Fix.** Fixed in go2cs 1.26.12.1; convert again with it.

**Workaround on 1.26.11.1.** Take the element's address into a variable of its own first: `p := &s[i]`, then
`defer p.Flush()`.
<!-- 2026-12-26 (P6, J356). Cured by claude/p6-defer-late-element: promotedReceiverSnapshot in src/go2cs/visitDeferStmt.go saves the
     embed's box at the statement; row DeferPointerMethodResults (promoted.go). Built with 1.26.11.1, linux/amd64: `defer s[i].Flush()`,
     `defer s[i].Log()` and `defer s[i].Log("x")` with Log(a ...string) name b where go run names a, and so does `defer p.Flush()` with p
     assigned after it; the workaround, and a loop that counts i with its own `:=` (one i for each round), equal go run. A method
     without a result and without `...` was always right. -->

## <a id="bool-operations-on-a-bool-type-parameter-do-not-compile"></a>With go2cs 1.26.11.1 or earlier, bool operations on a bool type parameter do not compile, and a comparison with a constant is wrong {#bool-operations-on-a-bool-type-parameter-do-not-compile}

**Symptom.** In a generic function whose type parameter is constrained to bool or a defined bool type (`[T ~bool]`),
`v == true` is false for every value of a defined bool type, `v != true` is true, and `switch v { case true: … }` takes no
case. The program builds and prints no message. Other uses of such a value as a bool do not build (CS0023, CS0019,
CS0029, CS0030): `!a`, `a && b`, `a || b`, a condition (`if a`), `return true`, and a conversion (`bool(a)`, `T(b)`).

**Cause.** go2cs wrote each of these as it stands. The constant stayed a C# `bool`, which is never equal to a value of
another type, and C# has no logical operator, condition or conversion on a type parameter.

**Fixed in 1.26.12.1.** A bool that Go types as the parameter converts to it, and a value of the parameter that C# needs as
a bool converts to one. All of these run as in Go.

**Workaround on 1.26.11.1 or earlier.** Write the bool logic for the concrete type, and pass it in as a function value
where the generic function needs it.

<!-- 2026-12-01 (R, r-union-constraint seat, COORD ruling 07:46:56Z item 3) recorded the forms that do not build, and said
     that == and != convert and run as in Go, which holds for two values of T only. 2026-12-22 (C3): the comparison with a
     constant found while clearing Go's test/typeparam/issue54537.go; golib BoolToType<T> and TypeToBool<T>, go2cs-gen's
     IGoBoolWrapper<T>, src/go2cs/boolTypeParam.go. Census of 2026-12-01: no type parameter whose set is bool alone in the
     standard library on five targets with tests, nor in nine nugetgo modules, logrus or testify. Rows BoolTypeParam and
     UnionBoolConstraint; test TestBoolTypeParamConverts. -->

## <a id="with-go2cs-126111-or-earlier-a-define-that-reuses-a-variable-stores-too-early"></a>With go2cs 1.26.11.1 or earlier, a `:=` that reuses a variable can give a later expression its new value {#with-go2cs-126111-or-earlier-a-define-that-reuses-a-variable-stores-too-early}

**Symptom.** In `x, y := next(), next()`, where `x` already exists and `next` is a func literal that counts `x` up, Go
gives `1 2` and the converted program gives `2 2`. In `x, a := 40, *p`, where `p` is `&x`, `a` is 40 and not the old
value. The program builds and nothing reports it. It takes a `:=` that declares at least one new variable and reuses
another, and a later expression on its right that reaches the reused variable without naming it: through a call, a receive,
a pointer to the variable or to a field of it, or a slice of its array (`view[1]`, `string(view)`,
`append([]byte(nil), view...)`).

**Cause.** The converter wrote one C# statement for each variable, so the first was stored before the later expression
was evaluated. A later expression that names the reused variable was always right.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. Such a `:=` is one C# assignment, `(x, nint y) = (next(), next());`,
which evaluates the whole right side first.

**Workaround on 1.26.11.1.** Give the results new names, then assign: `a, b := next(), next()`, then `x = a`.
<!-- 2026-12-22 (P1). Found by C5 and P3; cured by claude/c5-assign-deref-order and its first part, and by
     claude/p1-order-and-address (fields, append and copy, type parameters): src/go2cs/assignStoreOrder.go, row
     AssignmentStoreOrder, TestAssignStoreOrderForms. Built with the nuget-1.26.11.1 converter, linux: calls 2 2, pointer
     40 40, a field's pointer 2 2, append qrst, a generic function e, where Go has 1 2, 40 1, 2 1, mnop and b; the
     workaround equals go run. -->

## <a id="with-go2cs-126111-or-earlier-a-store-to-a-dot-imported-variable-is-lost"></a>With go2cs 1.26.11.1 or earlier, a store to a variable of a dot-imported package is lost {#with-go2cs-126111-or-earlier-a-store-to-a-dot-imported-variable-is-lost}

**Symptom.** With `import . "example.com/app/lib"` and a variable `Count` of that package, `Count = 5` leaves `lib`'s
variable unchanged, and so does a write through its address, `p := &Count; *p = 5`. The program builds and nothing
reports it. `Count += 2`, or an assignment beside a second use of the name, stops the build (CS0841 or CS1002).

**Cause.** The converter took the name for a new variable and declared one, and the address was that of a copy.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it. The address of a variable whose type is a pointer or an interface
[is that of a copy up to 1.26.12.1](#writes-through-the-address-of-another-packages-pointer-or-interface-variable-are-lost), as it is for
`lib.Count`. One form still does not build: a local variable declared with the same name after the function has used the
imported one, `Count, k := 30, *p` below `fmt.Println(Count)` (CS0841). Give the local another name.

**Workaround on 1.26.11.1.** Import the package by its name and write `lib.Count = 5` and `&lib.Count`.
<!-- 2026-12-22 (P1). Cured by claude/c5-dot-import-assign (the assignment) and claude/p1-order-and-address (the address):
     isBoxedVarOfOtherPackage in src/go2cs/globalAddressOperations.go, row DotImportVariableAssign. Built
     with the nuget-1.26.11.1 converter, linux: Count stays 0 after both programs, and the workaround equals go run.
     The CS0841 form is P3's (note 2 on claude/p1-order-and-address): `Count := 30` fails too; a local declared before
     any use of the imported name, and one with another name, build and equal go run. -->

## <a id="with-go2cs-126111-or-earlier-an-untyped-constant-shifted-into-a-named-integer-type-wraps-its-count"></a>With go2cs 1.26.11.1 or earlier, an untyped constant shifted into a named integer type wraps its count {#with-go2cs-126111-or-earlier-an-untyped-constant-shifted-into-a-named-integer-type-wraps-its-count}

**Symptom.** A shift of an untyped constant by a count that is not constant, where the context gives the shift a
named integer type (`m & (1 << uint(32-1-i))` with `m` an `fs.FileMode`, or `var c U32 = 1 << s`), wraps its count at
the type's width. A count of the width or more gives the wrapped value where Go gives 0 (or -1, for a negative value
shifted right), and a negative count does not panic. A computed constant over untyped named constants in that
context, such as `(bias + 1) << s`, does not compile (CS0019).

**Cause.** The converter wrote the constant as the named type's underlying integer type and shifted it with C#'s
operator, which masks the count to the width (`U32` 1 << 33 read 2). A shift in a predeclared type's context took
golib's guard, which follows Go; this one did not.

**Fix.** Re-convert with a go2cs release after 1.26.11.1. The shift takes golib's guard of the underlying type and
converts the result to the named type: `(U32)(((uint32)1).Lsh(s))`.

**Workaround.** Give the constant the named type yourself, `U32(1) << s`. A typed operand shifts through the named
type's own operator, which follows Go.

<!-- 2026-12-02 (R, claude/r-named-shift), moved from docs/Limitations.md (its L21 bullet, published at nuget-1.26.11.1)
     by COORD 20261202T061653Z. Reproduced at master 4e3850f0b8 on R-LAPTOP, a probe module converted and run: U32 1<<33
     and I64 1<<65 read `2 2` where go run reads `0 0`; `g + 1<<s` with g U32 = 2 read 4, Go 2. Cured in convBinaryExpr.go
     (namedUntypedConstShiftWidth: the underlying basic's guard, then the named conversion), stacked on i9's
     claude/i9-untypedint-unsigned, whose own rule declines a named result type (agreed 053221Z). Held by
     src/tests/Behavioral/NamedContextUntypedShift (red at its base: CS0019 on the computed constant) and by the pin
     TestUntypedShiftInANamedContextTakesTheGuard (knownIssueEmissionPins_test.go, P5's pin flipped). The workaround was
     measured with the base converter: `U32(1)<<33, I64(1)<<65, U32(0x80000000)>>33` print `0 0 0`, as go run does. -->

## <a id="a-function-literal-with-results-under-defer-or-go"></a>With go2cs 1.26.11.1 or earlier, a function literal with results, called with no arguments by `defer` or `go`, does not build {#a-function-literal-with-results-under-defer-or-go}

**Symptom.** `defer func() int { ...; return 1 }()` does not build (CS0149, "Method name expected"), and the same after `go`
does not either (CS8030).

**Fix.** Fixed in go2cs 1.26.12.1; convert again with it.

**Workaround on 1.26.11.1.** Give the literal no results, since Go discards them there: `defer func() { ... }()`. If the
literal calls no `recover`, it can also go into a variable first: `f := func() int { ... }` and then `defer f()`.
<!-- 2026-12-23 (C4): as Go are a literal called with an argument, `defer func(s string) int { ... }("d")`, one in a variable,
     and one called inside a literal with no results, after `defer` and `go` alike. Each form was built and run beside go run
     at 1.26.12 on linux/amd64, at 6711ac417e and with the published 1.26.11.1. Cured the next day by
     claude/p5-jan-defer-literal-result (P5), rows DeferTypelessReturns and GoStmtValueReturn. -->

## <a id="with-go2cs-126111-or-earlier-an-exported-alias-of-the-empty-struct-does-not-build-in-another-package"></a>With go2cs 1.26.11.1 or earlier, an exported alias of the empty struct does not build in another package {#with-go2cs-126111-or-earlier-an-exported-alias-of-the-empty-struct-does-not-build-in-another-package}

**Symptom.** A package declares `type None = struct{}`, and another package names it, as in `map[string]lib.None{}` or
`make(chan lib.None)`. The conversion passes and the build of the second package stops with CS0234: `ΔEmptyStruct` does not
exist in the namespace `go`.

**Cause.** The importing package wrote the runtime library's type `EmptyStruct` as if it were a Go type of that name.

**Fix.** Fixed in go2cs 1.26.12.1; convert the package that imports the alias again with it.

**Workaround on 1.26.11.1.** Write `struct{}` in the importing package, or declare the type without the `=`.
<!-- 2026-12-24 (P5). Cured by claude/p5-jan-empty-struct-alias: applyExportedTypeAliases in importOperations.go, row
     ExportedEmptyStructAlias. CS0234 with the nuget-1.26.11.1 converter and with 464c3f097c's. -->

## <a id="two-reflect-types-can-have-one-pointer-number"></a>With the go.* 1.26.11.1 packages or earlier, the pointer number of a `reflect.Type` can be the same for two types {#two-reflect-types-can-have-one-pointer-number}
`reflect.ValueOf(t).Pointer()`, `UnsafePointer()` and `fmt`'s `%p` of a `reflect.Type` `t` give one number for two types whose
printed names begin with the same eight bytes, such as `map[string]any` and `map[string]uint8`. Go gives each type its own
number. Nothing reports it: a map keyed by the number finds the entry of another type. `ugorji/go/codec` v1.3.2
keys its table of fast functions that way, and answers an error when a value holds a `map[string]any`.

**Fix.** Fixed in the go.* 1.26.12.1 packages: each type has a number of its own.

**Workaround on 1.26.11.1.** Key the map by the `reflect.Type` itself. A map keyed by `reflect.Type` or by `any`, a comparison of two
`reflect.Type` values and `reflect.DeepEqual` of them are right.
<!-- 2026-12-24 (P5, 20261224T044254Z, linux/amd64): Go false for `Pointer()` of map[string]any and map[string]uint8 being equal,
     true at f335ab415f and in 1.26.11.1. src/core/reflect/value_impl.cs, typeDescriptorOrderToken: the number is the first eight
     bytes of the type's name, so that fmt prints a map with interface keys in a stable order.
     Same day, claude/p5-jan-type-number (J133): typeDescriptorNumber in its place, a number of its own; row ReflectTypeIdentity. -->

## <a id="a-func-literal-that-returns-a-constant-expression-can-lose-its-declared-result-type"></a>With go2cs 1.26.11.1 or earlier, a func literal that returns a constant expression can lose its declared result type {#a-func-literal-that-returns-a-constant-expression-can-lose-its-declared-result-type}

**Symptom.** A func literal has a number type as its one result, every one of its `return` statements gives a constant,
at least one of them as an expression (`1 + 2`, not `3`), and the variable that `:=` declares for the literal is used as
a value somewhere, not only called. The result type is a defined one, or one of `int`, `int64`, `uint`, `uint32`,
`uint64` and `uintptr`:

```go
type count int

f := func() count { return 1 + 2 }
fmt.Printf("%T %T %v\n", f, f(), f())
```

Go prints `func() main.count main.count 3`. The converted program prints `func() int32 int32 3`. `(4)`, `-(7)`,
`1 << 3`, `'a' + 1` and, for a defined float or complex type, `1 / 2.0` and `2i` do the same, and with `func() int`
the program prints `func() int32 int32 3` too. No error is reported, and more than the printing changes, because the
result has another type for the rest of the program:

- a type switch or a type assertion on it takes another branch (`int32` where the program lists `int` or `count`), and
  it does not find a `count` key in a map with keys of type `any`;
- `fmt.Println` does not call the type's `String` method: a `time.Duration` prints as `2000`, not `2µs`.

Calling a method on the result (`f().Double()`), and passing `f` where a `func() count` or a `func() int` is expected,
do not build (CS1929, CS1503).

A defined string or bool type does the same: `f := func() flag { return n > 2 }` gives a plain `bool`, for a comparison, `true`, a
string literal and a named constant alike. Where another `return` gives a value of the type itself, it does not build (CS8917).

**Cause.** For such a variable, C# infers the literal's result type from what it returns. go2cs wrote the result type
on the literal where each result is a single literal (`return 3`) or names an untyped constant (`return three`), but not
where one was an expression of literals.

**Fix.** Fixed in go2cs 1.26.12.1, which writes the result type on the literal for every constant that C# would type
differently; re-convert with it.

**Workaround on 1.26.11.1.** Write the conversion, `return count(1 + 2)` or `return int(1 + 2)`, or declare the variable
with its type, `var f func() count = func() count { return 1 + 2 }`. An expression that names a constant of the type itself,
such as `2 * time.Second`, is not affected, and neither is a literal with a second result, such as an `error`. A defined type
needs it for a single literal (`return 3`) too.
<!-- 2026-12-23, P5 (COORD 20261223T072138Z), from P3's read of row 295, finding 3 (20261223T071441Z-P3). Row 295 added
     the one-literal and the named-constant forms at a defined type (funcLitArmsAreLiterals, convFuncLit.go); a plain type
     has them from funcLitNumericArmsMisinfer and funcLitReturnsUntypedNamedConst. Every line above was run at that
     seat's converter against go run, the two ways around too, at a defined type and at int; for uint32, uint64 and
     uintptr, and for the plain types at nuget-1.26.11.1, the emission was read. int8, int16, uint8 and uint16 are
     emitted with a cast. The cure is J36: funcLitConstantArmsMisinfer states the result
     type wherever a constant arm would give C# another one; row FuncLitUntypedConstReturn. A quotient or a remainder of
     whole numbers at a floating result (`return 3 / 2` in a `func() float64`) joined on 2026-12-24. -->

<!-- RETIRED 2026-12-13 (H, the struct-side adapter seat, COORD ruling 2026-12-13): "Two packages' same-named
     types, converted to one interface, do not build". The entry read: "A package converts a value of one package's type
     and of another's, both with the same package name and type name (`a/util.Kind` and `b/util.Kind`), to one
     interface of its own, and the converted project fails to build with CS0102: the type already contains a
     definition for `util_KindᴠShower`. The C# adapter that lets a value type meet an interface is named from the
     type's package name, its type name and the interface name, so the two types get one adapter name. Convert one of
     the two through a type of the converting package that forwards the methods the interface needs."
     A group of adapter records whose foreign types share a package name now takes the shortest namespace suffix that
     separates them, in the converter (adapterStructSideCollisions.go) and in go2cs-gen (ImplementGenerator's
     AdapterAxisDepth), for the value AND the pointer form and on the interface side too: the fixture composes
     `a_util_KindᴠShower` and `b_util_KindᴠShower`. Held by the AdapterStructSideCollisionSingle row (value and pointer,
     struct side) and AdapterStructSideCollision (both sides, github.com/google/s2a-go's shape), each red at the seat's
     base with CS0102 and printing Go's output at the cure. The pin TestKnownIssueSameNamedValueAdapterCollisionPinned
     went red at the cure as written ("if the names now differ, retire this pin") and is removed with this entry. -->

## <a id="an-alias-of-another-packages-alias-of-an-unnamed-interface-is-refused"></a>With go2cs 1.26.11.1 or earlier, an alias of another package's alias of an unnamed interface is refused {#an-alias-of-another-packages-alias-of-an-unnamed-interface-is-refused}

**Symptom.** A package declares `type Messager = mid.Messager`, where `mid` declares `Messager` as an alias of an unnamed
interface type, `interface{ Message() string }`, or of a third package's alias of one. The conversion reports that unresolved
dynamic types were emitted as raw Go source, names the line, and stops. github.com/cockroachdb/errors has one,
`type SafeMessager = redact.SafeMessager`.

**Cause.** The converter wrote the alias's target from Go's type text, not from the C# name the declaring package gives it.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Name the declaring package's alias where the type is used, and drop the second alias.
<!-- 2026-12-24, claude/p5-jan-alias-of-alias-interface (P5): the same at nuget-1.26.11.1 and 464c3f097c; row
     ForeignAnonInterfaceAliasAlias. An alias of an unnamed STRUCT converts since ForeignAnonStructAliasAlias. -->

## <a id="with-go2cs-126111-or-earlier-a-type-switch-passes-over-a-case-that-names-an-alias-of-an-interface"></a>With go2cs 1.26.11.1 or earlier, a type switch passes over a case that names an alias of an unnamed interface {#with-go2cs-126111-or-earlier-a-type-switch-passes-over-a-case-that-names-an-alias-of-an-interface}

**Symptom.** With `type Messager = interface{ Message() string }`, declared in the program or in another package, the case
of `switch v := v.(type) { case Messager: … }` is not taken for a value whose type has the method: the switch goes on to
the next case or to `default`, with no message. The assertion `v.(Messager)` is right.

**Cause.** The converter wrote a C# type pattern for that case, which asks for a declared interface; a Go interface asks for
the methods.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Declare the interface without the `=`, or use the assertion with `ok`.
<!-- 2026-12-24 (P5). Cured by claude/p5-jan-alias-interface-case: isInterfaceCaseLabel, row TypeSwitchInterfaceAliasCase. Run with
     the nuget-1.26.11.1 converter and with 464c3f097c's, linux: every such case missed; go run took each. -->

## <a id="a-module-that-pulls-a-runtime-function-by-name-stops-at-its-first-call"></a>With go2cs 1.26.11.1 or earlier, a module that pulls a runtime function by name stops at its first call {#a-module-that-pulls-a-runtime-function-by-name-stops-at-its-first-call}

**Symptom.** A module declares a function with no body and `//go:linkname` to one of the runtime's, such as
`//go:linkname memhash runtime.memhash`. It converts with `warning GO2CS2012` and builds, and the first call throws a
`NotImplementedException` that says `no implementation reached this compilation`. ristretto, the cache of badger and dgraph,
hashes every key that way; go-ethereum reads its clock and pebble takes a write batch's buffer that way.

**Cause.** The runtime's function is in the converted `runtime` package, and nothing joined the module's declaration to it.

**Fix.** Fixed in go2cs 1.26.12.1 for `memhash`, `strhash`, `nanotime`, `cputicks`, `memclrNoHeapPointers`, `memmove`,
`mallocgc` with no type, and `throw`. Any other runtime function keeps the stub, but for the ones that reach `reflect`'s maps
and slices, `runtime.fastrand` and the few more that worked before.
The stores of badger v4 and pebble v1 get past these calls and still stop later, with a message that names the place: their
skip list reads its nodes out of one block of bytes.

**Workaround on 1.26.11.1, and for any other runtime function.** Give the function a body in the module's Go source:
`time.Now().UnixNano()` for `nanotime`, `hash/maphash` for `memhash`, `make([]byte, n)` for `mallocgc`.
<!-- 2026-12-24, claude/p5-jan-runtime-pulls (P5): measured on linux/amd64 beside go run (go1.26.12), a program over badger
     v4.9.6 at 464c3f097c and the row RuntimeLinknamePull, which has the modules' own functions. badger's store itself stops later,
     at its skip list, which reads a node through an address (refused by name). -->

## <a id="with-go2cs-126111-or-earlier-an-array-key-built-from-two-untyped-constants-does-not-compile"></a>With go2cs 1.26.11.1 or earlier, an array key built from two untyped constants does not compile {#with-go2cs-126111-or-earlier-an-array-key-built-from-two-untyped-constants-does-not-compile}

**Symptom.** With `const ( read = 1 << iota; write )`, the literal `[4]string{read | write: "both"}` converts, and the C# compiler
stops with `CS1503`: `cannot convert from 'nint' to 'int'`. The same for `^` and `&` between untyped constants, and for a slice
literal. A key that is one untyped constant compiles, and so does a sum of a constant and a number.

**Cause.** go2cs computes the combined key as a 64-bit integer, and the literal's index takes a 32-bit one.

**Fix.** Fixed in go2cs 1.26.12.1; re-convert with it.

**Workaround on 1.26.11.1.** Name the combined key: `const both = read | write`, then `both: "both"`.
<!-- 2026-12-24 (P5): sparseArrayKey (convKeyValueExpr.go), row SparseArrayNamedIntKey's combinedKeysArm(). Found in
     github.com/goccy/go-json v0.12.0, internal/jsonstring/quote.go, linux/amd64: four CS1503. -->

## <a id="with-go2cs-126111-or-earlier-a-pointer-does-not-meet-a-constraint-that-is-an-alias-of-an-interface-literal"></a>With go2cs 1.26.11.1 or earlier, a pointer does not meet a constraint that is an alias of an interface literal {#with-go2cs-126111-or-earlier-a-pointer-does-not-meet-a-constraint-that-is-an-alias-of-an-interface-literal}

**Symptom.** With `type Messager = interface{ Message() string }`, a call of `func show[T Messager](item T) string` with a
`*note` converts, and the C# compiler stops with `CS0311`: there is no implicit reference conversion from `ж<note>` to
`Messagerᴛ1`. A value type that has the methods compiles, and so does a pointer where the constraint is a defined interface,
`type Messager interface{ … }`.

**Cause.** go2cs gives a pointer that is a type argument a small type of its own that carries the methods. It looked for the
constraint's interface as a defined type or as one written in place, and not behind an alias.

**Fix.** Fixed in go2cs 1.26.12.1 where the function is in the same package as the call; re-convert with it. A generic type under
such a constraint is refused for a pointer by name (`GO2CS2005`), as it is under a defined interface.

**Workaround on 1.26.11.1, and for a function of another package.** Declare a defined interface in place of the alias. For a
variadic `items ...T`, 1.26.11.1 stops with `CS0311` under a defined interface too, which 1.26.12.1 converts.
<!-- 2026-12-24 (P5): namedMethodConstraint and inlineConstraintNamed read the constraint through its alias; row
     ConstraintAliases's aliasPointer(). A function of ANOTHER package under such an alias still stops with CS0311 on its call: the
     declaring package publishes a lift for a constraint written in place only (publishInlineConstraintLift). January. Read with
     the nuget-1.26.11.1 converter: a plain T compiles under a defined interface and not under the alias; ...T under neither. -->

## With go2cs 1.26.10.2 or earlier, a program converted with local standard-library references runs its standard library built Debug

**Symptom.** A program converted by go2cs 1.26.10.2 or earlier with plain `-recurse` or `-recurse=module`
references the standard library as local projects. Built with `dotnet build -c Release` in its folder, its
standard-library assemblies come out built Debug, unoptimized, and it runs slower than the same program built from
its `.csproj` (about 21 times slower on a TLS handshake under the JIT, on `win-x64`, on one development machine).
`dotnet publish -c Release -r <rid>` in the folder can fail with
`ILLink : error IL1034: Root assembly 'golib' ... does not have entry point`, and when it succeeds the published
program carries the same Debug assemblies. A `-recurse=nuget` conversion is not affected.

**Cause.** The converter wrote a `.slnx` beside each project, and in a folder that holds both, `dotnet build` and
`dotnet publish` take the solution. A solution build gives its configuration only to the projects the solution
lists, which were the program, `golib` and the analyzer, so every other standard-library project it built took its
default configuration, Debug. Publishing the solution also published `golib` as a project of its own.

**Fix.** Re-convert with go2cs 1.26.10.3 or later. It writes no solution for a local-reference conversion, and it
removes the one an earlier converter wrote, if that file is unchanged.

**Workaround.** Build or publish the **project**, not a solution: run the command in a folder that holds no `.sln`
or `.slnx`, or name the `.csproj` (`dotnet build <app>.csproj -c Release`). Do not build these conversions through
a solution: the core projects a solution does not list build Debug. In Visual Studio, open the `.csproj`.

<!-- Found 2026-11-06 by G and root-caused there: read from DebuggableAttribute, a converted TLS closure was 160 of
     163 assemblies Debug and a Sieve closure 64 of 67, and building the .csproj instead gave 0 Debug and the TLS
     program's release time, 1,070 ms against about 23 s. G also traced the IL1034 publish failure to the same
     solution. Measured on H at master df7c09ab7b, with a fmt + strings program (66 core projects) converted with
     plain -recurse. Today's output: a bare `dotnet build -c Release` gave 45 of 46 standard-library assemblies Debug
     (only golib, which the solution listed, was Release), and a bare `dotnet publish -c Release -r win-x64` failed
     IL1034. With the publish-guarded golib.csproj (batch 223) the publish succeeded but shipped the same 45 Debug
     assemblies. Three remedies were measured. (a) ShouldUnsetParentConfigurationAndPlatform=false in the generated
     Directory.Build.props: 0 Debug in the output, but 63 core projects were also built a second time in Debug
     (+70% wall). (b) The solution listing the whole core closure: 0 Debug, but the solution publish published all 66
     core libraries in their own right, and two builds of one library raced on its deps.json (MSB4018). (c) No
     solution: 0 Debug and no Debug build, and the bare publish succeeded even without the golib guard, its output
     equal to go run. (c) was ruled, scoped to local references. Under -recurse=nuget the i9 measured, as relayed by
     the coordinator, a bare build through the generated solution: 0 Debug, and the bare publish succeeded. -->

## With the go.* 1.26.10.1 packages, a Native AOT program that uses the network can exit with an error

**Symptom.** A Native AOT executable (`PublishAot`) that references the `go.*` 1.26.10.1 packages exits with code 2
the first time it passes a pointer to certain Go structs to a system call. It prints
`System.NotSupportedException: 'System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences[System.UInt16]()' is missing native code`
(the type in brackets varies). On Windows, a program that uses `net` or `crypto/tls` reaches it while setting up a
socket, in `syscall.WSAIoctl`. On Linux and macOS, the same system-call marshalling runs for a pointer to a struct that
holds a pointer, slice, string or array, and fails the same way. The same program run under the JIT (`dotnet run`, or
the converted project's default ReadyToRun publish) is not affected. Measured on `win-x64`, `linux-x64` and `osx-arm64`.

**Cause.** The runtime library's system-call marshalling sorted a struct's fields with a generic method it closed at run
time, and a Native AOT image has no code for such a method.

**Fix.** Move to the `go.*` 1.26.10.2 packages or later.

**Workaround on 1.26.10.1.** Publish without Native AOT: the converted project's default `dotnet publish` (ReadyToRun) and a
framework-dependent build run the same code under the JIT.

<!-- Found 2026-10-27 by the performance re-baseline's AOT window (PLAN-perf-rebaseline, window 2): both 1.26.10.1
     PerfTlsHandshake images published on the i9 (the template default and the folding-off build, ILC 10.0.14) exited 2
     on G-LAPTOP with that exception, the stack running syscall.WSAIoctl -> ж`1.op_Implicit (to uintptr) ->
     FieldRefBox`1.StorageKind -> CrossesAsItsRoot -> NativeStructMarshal.WidestAtSameAddress -> HasDeepImage ->
     deepRefusal -> Leaf.containsReferences. golib's NativeStructMarshal closed IsReferenceOrContainsReferences<T>,
     Unsafe.SizeOf<T>, its leaf copiers and NativeBox<T> over run-time Types with MakeGenericMethod, under file-wide
     IL3050 pragmas, and golib built without the AOT analyzer. Fixed in 1.26.10.2 seat #18, whose GolibAotProbe
     scenarios (src/tests/PackageTests) read rc 2 at the base and rc 0 at the fix under Native AOT on win-x64 (G-LAPTOP),
     and on linux-x64 (ubuntu) and osx-arm64 (macos-15) hosted runners, run 40611703805, each equal to the JIT run. -->

## With the go.* 1.24.13.7 packages or earlier, a Native AOT publish can take hours or not finish

**Symptom.** A Native AOT publish (`PublishAot`) of a program that references the `go.*` 1.24.13.7 packages, or an
earlier release, does not finish or takes hours. The ILC compiler holds about 14 GB of memory and prints tens of
thousands of warnings that a method will always throw because a type from `golib` failed to load. Measured on
`win-x64`, on one development machine.

**Cause.** These releases were built before the fix to the runtime library's generic cycle (see
[the Native AOT section](#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large)). Native
AOT expands that cycle until it reaches its nesting limit, and compiles each method that reaches past the limit to
throw, which is what those warnings report.

**Fix.** Move to the `go.*` 1.26.10.1 packages or later. They carry the fix, and the 1.24.13.7 packages' deprecation
notice already points to them.

**Workaround on 1.24.13.7.** Turn off identical-method folding in the project file:

```xml
<IlcFoldIdenticalMethodBodies>false</IlcFoldIdenticalMethodBodies>
```

The publish then finishes for most programs, at a cost: ILC peaked at about 28 GB, and the executable was 3.3 times
the size of the same program built against 1.26.10.1. A very large program can still fail at link (`LNK1183`,
"extended relocation count 9 less than 65535") when the compiler's object file passes 4 GiB, the COFF object
format's limit, and the workaround has nothing more to offer it: move to 1.26.10.1. Measured on `win-x64`: every program
of the performance suite but the TLS handshake published this way; that one failed at link.

<!-- Measured 2026-10-27 on the i9 (win-x64), relayed by COORD; the attribution is G's, settled by the i9's count.
     The 1.24.13.7 leg of the performance re-baseline (PLAN-perf-rebaseline) published PerfChannel and PerfFib with the
     template's default Native AOT recipe: each reached the 4 h cap with ILC plateaued at ~13.9 GB and no image, and
     printed 56,190 "will always throw" lines. With IlcFoldIdenticalMethodBodies=false, PerfChannel published: rc 0 in
     1,622 s, ILC peak 28.15 GB, image 563,323,392 bytes against 170,638,848 for the same program on 1.26.10.1 (3.3x).
     Cause, read at the tree: nuget-1.24.13.7 (57ca7c1616, 2026-10-13 23:53 -0500) does not contain golib's generic-cycle
     fix, e2move (merge b1ba1380b4, 2026-10-14 08:51 -0500); `git merge-base --is-ancestor b1ba1380b4` reads false for
     nuget-1.24.13.6 and nuget-1.24.13.7 and true for nuget-1.26.10.1. The i9's count over the PerfFib default log: all
     56,190 lines are "Failed to load type ..." over golib 1.24.13.7, and 46,626 of them (83.0%; 85.7% with array`1's
     nested types) declare on array`1, slice`1 or ж`1, mostly five-level nests. The log has no separate cut-off line;
     the cut-off shows only as these lines. The release gate's aot-smoke consumer published within its bound before the
     fix (windows 71 min, run 37523439849), so the stall depends on the program; the perf suite's programs exceed it.
     Amended 2026-10-27 (COORD's ruling; the i9's aot-foldoff2 queue, win-x64): with IlcFoldIdenticalMethodBodies=false
     the 1.24.13.7 leg published 16 of 17 programs. PerfTlsHandshake failed at link: LNK1183 "extended relocation
     count 9 less than 65535", because ILC wrote a 6,594,692,833-byte object, past COFF's 4 GiB; ILC peaked at 51 GB
     private and printed 97,161 "will always throw" lines against the 56,190 above. The same program on 1.26.10.1
     writes a 2.67 GB object and links (338.5 MB image). The default recipe stalls on that leg as well, so the
     performance re-baseline's 1.24 TLS AOT cell reads n/a with this reason. -->

## <a id="with-go2cs-126111-or-earlier-reflectdeepequal-does-not-see-a-changed-reflectvalue-atomicpointer-or-syncmap"></a>With go2cs 1.26.11.1 or earlier, `reflect.DeepEqual` does not see a changed `reflect.Value`, `atomic.Pointer` or `sync.Map` {#with-go2cs-126111-or-earlier-reflectdeepequal-does-not-see-a-changed-reflectvalue-atomicpointer-or-syncmap}

**Symptom.** `reflect.DeepEqual` is true where Go answers false, for two values of these types, also inside a struct, a
slice or a map:

- two `reflect.Value`s of one type, whatever they hold: `reflect.DeepEqual(reflect.ValueOf(1), reflect.ValueOf(2))`;
- two `atomic.Pointer`s to different variables that hold equal values;
- two `sync.Map`s or `sync.WaitGroup`s, whatever is in them, and two `sync.Pool`s without a `New`;
- two weak pointers, `weak.Make(p)` and `weak.Make(q)`.

A test that asserts that two `reflect.Value`s are not equal fails this way.

**Cause.** `DeepEqual` compares a struct field by field. The C# versions of these types keep their value in an object that
is not one of Go's fields, so no field differed.

**Fixed in go2cs 1.26.12.1**: `DeepEqual` asks these types, and each answers as a comparison of Go's own fields does. One
difference is left: two `reflect.Value`s of equal content are deeply equal, as in earlier versions, also where each has a
copy of its own in Go and Go answers false. `reflect.DeepEqual(reflect.ValueOf(n), reflect.ValueOf(n))` for an `n` of 300
that is no constant is such a pair, and so are two calls of `reflect.ValueOf(s).Field(0)` for a struct `s` of two fields.

**Workaround.** Compare two `reflect.Value`s, or two weak pointers, with `==`; two `atomic.Pointer`s with
`p.Load() == q.Load()`; and two `sync.Map`s by a `Range` over one that looks each key up in the other, and their counts.
<!-- 2026-12-25 (P1, J303, COORD's yes 20261225T102925Z). Found by traefik v3.7.16's own test TestDeepCopy
     (pkg/config/dynamic), which asserts NotEqual of two reflect.Values. Run on linux/amd64 beside go1.26.12, with the
     packages of the final commit 90b6bccf64 (1.26.12.1-ci.51720193366): the same wrong answers as with the published
     1.26.11.1; every workaround run there equals Go. Fixed by claude/p1-day-deepequal-state;
     guard: behavioral row DeepEqual, state.go, nine lines red with those packages. -->

## <a id="with-go2cs-126111-or-earlier-reflectdeepequal-of-two-pointers-to-one-element-can-be-false"></a>With go2cs 1.26.11.1 or earlier, `reflect.DeepEqual` of two pointers to one element can be false {#with-go2cs-126111-or-earlier-reflectdeepequal-of-two-pointers-to-one-element-can-be-false}

**Symptom.** `reflect.DeepEqual(&table[0], &table[0])` is false where the element of the slice or array holds a func that
is not nil, or a NaN, and so is `DeepEqual` of two values that each hold such a pointer. Go answers true. So it is for a pointer to a field of such an element,
`&table[0].x`, and for two values of a defined pointer type, `type ptr *inner`. `==` of the two pointers is right, and so is `DeepEqual`
of two plain pointers to one variable. Two protobuf messages of
one type are unequal this way once both were used, since each keeps a pointer into a table of its generated file: a
message and its `proto.Clone`, also through testify's `require.Equal`.

**Cause.** `DeepEqual` took two pointers for the same one only where they were one C# object, and each `&table[0]` makes a
new one. It then compared the element with itself, and a func that is not nil is not deeply equal to itself.

**Fixed in go2cs 1.26.12.1**: `DeepEqual` asks the pointers' own `==`.

**Workaround.** Compare protobuf messages with `proto.Equal`. Elsewhere, compare the pointers with `==` first.
<!-- 2026-12-25 (P1, claude/p1-jan-deepequal-pointers). Found by the own tests of go.etcd.io/raft/v3 v3.7.0:
     TestUnstableRestore and TestUnstableNextSnapshot/1 compare a raftpb.Snapshot with its proto.Clone through
     require.Equal. Run on linux with packages 1.26.11.1 and 1.26.12.1-ci.51687992725: false in both, and proto.Equal
     true. Guard: behavioral row DeepEqual, the lines over infoAt and nans, red at 1e78772c53. -->

## <a id="a-generic-function-that-stores-an-array-leaves-an-earlier-slice-of-it-on-the-old-values"></a>With go2cs 1.26.12.1 or earlier, a generic function that stores an array leaves an earlier slice of it on the old values {#a-generic-function-that-stores-an-array-leaves-an-earlier-slice-of-it-on-the-old-values}

**Symptom.** `func set[T any](p *T, v T) { *p = v }` is called for an array, `T` being `[2]int`. A slice of that array, or
a pointer to one of its elements, taken before the call keeps the old values, with no error:

```go
a := [2]int{1, 2}
s := a[:]
set(&a, [2]int{8, 9})
fmt.Println(a, s) // Go: [8 9] [8 9]; 1.26.12.1: [8 9] [1 2]
```

It is so for every store through a type parameter that is not constrained to an array: `*p = v`, `s[i] = v`,
`box.V = v`, a swap, and a struct that holds an array as the type argument. The functions of `slices` that store into a
slice are among them: after `slices.Reverse(rows)` or `slices.SortFunc(rows, …)` on a `[][2]int`, a slice taken of
`rows[0]` before the call keeps that row's old values.

The array itself, and a pointer to the whole array, to the struct or to the variable, have the new values.

**Cause.** An array value is a C# struct over its storage. Code that knows the type is an array copies the new elements
into the storage that is there. A store through a type parameter puts the new value's storage in its place, and the
earlier slice names the old one.

**Fixed in 1.26.12.2.** Re-convert your own code with it, and take its `go.*` packages for `slices`.

**Workaround on 1.26.12.1.** Take the slice or the element pointer after the store. For a generic function of your own, constrain the
type parameter to the array, `func set[T ~[2]int](p *T, v T)`: that store copies into the array, as in Go.

Tracked in [#74](https://github.com/ritchiecarroll/go2cs/issues/74).
<!-- 2026-12-22 (C5, claude/c5-hidden-writes). Measured on linux/amd64 with two converted probes against go run: wrong for
     T any and T comparable, by *p = v, p and q swapped, `var z T; *p = z`, *p = f(), `for _, *p = range`, s[0] = v, b.V = v
     in a function and in a method, a local x := v whose address went out, S{K [2]int} and a defined array type; right for
     T ~[2]int. slices.Reverse and slices.SortFunc wrong, slices.Insert within the capacity right. A pointer to the array, to a struct field that is the array and to the variable: right.
     The pin of that day, TestGenericArrayStoreReplacesTheStorage, is TestGenericArrayStoreWritesInPlace since the cure.
     2026-12-26 (C3, issue 74): the store and the analysis that leaves copies out ask one question, valueAssignMethodAt.
     Guard: behavioral row GenericArrayStores, and 180 random programs (gvfuzz.py on claude/c3-probe-programs). -->

## <a id="a-pointer-into-an-array-element-follows-it-through-a-generic-sort"></a>With go2cs 1.26.12.1 or earlier, after a generic function moves the elements of a slice of arrays, a pointer into one follows the array, not the slot {#a-pointer-into-an-array-element-follows-it-through-a-generic-sort}

`slices.SortFunc`, `slices.SortStableFunc`, `slices.Reverse` and any other generic function that swaps or stores
elements of a type parameter leave the right values in the slice. But a pointer or a slice taken INTO one element
before the call, when the element is an array or a struct holding one, follows the array that was moved. In Go it stays
with the slot:

```go
rows := [][2]int{0: {3, 1}, 1: {1, 2}}
first := rows[0][:]
slices.SortFunc(rows, func(a, b [2]int) int { return a[0] - b[0] })
fmt.Println(rows, first) // Go: [[1 2] [3 1]] [1 2]; 1.26.12.1: [[1 2] [3 1]] [3 1]
```

**Fixed in 1.26.12.2**, with the entry above.

**Workaround on 1.26.12.1.** Take the pointer or the slice after the call, or sort with `sort.Slice` or `sort.SliceStable`, which keep
it on the slot, as in Go. In 1.26.11.1 and earlier these two do the same as the functions above.

Tracked in [#74](https://github.com/ritchiecarroll/go2cs/issues/74).

<!-- 2026-12-23 (C2, COORD's order of that day, item 4): the sentence said "except in 1.26.12.1 and earlier". Run on
     linux-x64, JIT, against go run, with 2 and with 20 elements: at the T39 tree sort.Slice, sort.SliceStable and
     reflect.Swapper keep the slot for a [][2]int and for a slice of structs that hold an array, and a write through the
     old slice or pointer reaches the slot; slices.SortFunc, SortStableFunc and Reverse do not. With the published
     1.26.11.1 packages, converted by that release, the first three move the array for a [][2]int. -->

<!-- 2026-12-21 (H, claude/h-array-storage-swap; COORD ruling 20261221T230940Z item 3(b)): the emission keeps Go's own
     tuple swap, `(data[a], data[b]) = (data[b], data[a])`, which exchanges the two arrays' storages. An in-place swap
     behind golib is what sort.Slice and reflect.Swapper take (IGoReflectSlice.ReflectSwap); in slices it would change
     about 25 emitted lines and cost one malloc per swap of an array element. -->

## <a id="an-integer-constant-beside-a-nil-argument-makes-a-type-parameter-int32"></a>With go2cs 1.26.12.1 or earlier, an integer constant beside a `nil` argument makes a type parameter `int32` {#an-integer-constant-beside-a-nil-argument-makes-a-type-parameter-int32}

**Symptom.** A call of a generic function gives integer constants for a parameter of type `T` and a bare `nil` for one whose
type names `T`, and nothing else fixes `T`. The converted call takes `T` as `int32`, where Go takes `int`, and nothing reports it:

```go
func sum[T ~int | ~int32](a, b T, m map[int]T) T { return a + b }

fmt.Println(sum(2000000000, 2000000000, nil)) // Go: 4000000000; the converted program: -294967296
```

Inside the function, `%T`, a type switch and `any(v).(int)` see `int32` too. It is the same for `*T`, `[]T`, `chan T` and
`func(T)`. A constant with a fraction, a rune, a string or a bool is right, and so is a call without the `nil`.

Related forms do not build (CS0246): a `nil` for a `*T` that the function only reads through or does not use, where another
argument fixes `T` (`keep(n, nil)`), a `nil` among variadic values of type `*T`, and one in a `go` or `defer` statement.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Write the type argument: `sum[int](2000000000, 2000000000, nil)`. For the related
forms, give the `nil` its type: `keep(n, (*int)(nil))`.
<!-- 2026-12-26 (C1, J390, claude/c1-jan-const-beside-nil): found while the forms of an append in generic code were tried. Run
     beside go run at 1.26.12 on linux/amd64 with the published 1.26.11.1 and with 1.26.12.1-ci.51875726870, the same in both.
     calleeTypeParamFixedByUntypedConst counted a nil as an argument that fixes T. Guard: behavioral row
     UntypedConstBesideNil. -->

## <a id="append-of-another-type-to-a-type-parameters-slice-of-interfaces"></a>With go2cs 1.26.12.1 or earlier, in a generic function, `append` of another type to a slice of interfaces does not build {#append-of-another-type-to-a-type-parameters-slice-of-interfaces}

**Symptom.** `func more[S ~[]any](s S) S { return append(s, "x") }` does not build (CS0029 or CS1503). The slice's type is a
type parameter, its elements are an interface, and the value is not of the interface's own type: a constant, a `byte`
variable, a pointer. The same holds where the elements are a defined slice type and the value is a plain slice
(`S ~[]Row`), and for two or more strings where they are a defined string type (`S ~[]Name`, `append(s, "a", "")`).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Convert the value: `append(s, any("x"))`.

Tracked in [#114](https://github.com/ritchiecarroll/go2cs/issues/114).
<!-- 2026-12-23 (C4): as Go are a value of type any, an `error` appended to `S ~[]error`, a constant appended to `S ~[]int` or
     `S ~[]string`, and `S ~[]E` with an E. Each form was built and run beside go run at 1.26.12 on linux/amd64, at 6711ac417e;
     the failures and the workaround with the published 1.26.11.1 too. -->
<!-- 2026-12-26 (C1, claude/c1-i71-append-interface-element): cured, and moved here from the open entries. The two further
     forms were found with the cure's row, TypeParamSliceAppend, red with 1.26.12.1 (49 errors in the first program). -->

## <a id="a-constant-meeting-a-complex-type-parameter-is-not-converted"></a>With go2cs 1.26.12.1 or earlier, a constant meeting a complex type parameter that also lists another type is refused {#a-constant-meeting-a-complex-type-parameter-is-not-converted}

**Symptom.** A generic function's constraint admits a complex type and also lists a type that is not numeric, which
another line of the constraint rules out: `interface{ ~complex128 | ~string; Cplx }`, where `Cplx` is
`interface{ ~complex64 | ~complex128 }`. Comparing a value of that type parameter with a constant (`v == 1`, or a
`switch v` with a constant case), or declaring a variable of it with a constant (`var o T = 1`), stops the conversion
with error `GO2CS2018`, naming each site. Arithmetic (`v*2 + 1`), a conversion of a constant (`T(1)`), and a constant
returned or assigned (`return 1`, `v = 3`) convert and then do not compile. Other constraints whose lines restrict one
another, such as `interface{ ~int | ~string; ~int | ~[]byte }`, do not compile in the same places.

**Cause.** Go takes only the types that all lines of a constraint have in common. go2cs read the types of every line as
one list.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** List only the types that are left (`Cplx` in the example, which has the same meaning).

Tracked in [#122](https://github.com/ritchiecarroll/go2cs/issues/122).
<!-- 2026-12-01 (C1, nested-constraint seat, COORD ruling 00:59:00Z FOUND B) recorded this for every constraint that
     admits a complex type. 2026-12-22 (C5, complex-constant seat): golib's ConvertToType<T> has complex overloads and a
     defined complex type a generated IGoComplexWrapper<T>, so the constant converts wherever every listed term is
     numeric (row ComplexTypeParamConst); the entry keeps what constraintTermTypes over-reads. Pin:
     TestComplexConstantComparisonRefused. -->
<!-- 2026-12-26 (C1, claude/c1-i79-complex-constraint-intersection): cured, and moved here from the open entries.
     constraintTermTypes intersects the lines, GO2CS2018 is retired. Guards: behavioral row ConstraintIntersection (red with
     1.26.12.1: refused) and TestConstraintTermsIntersect, which replaces the pin named above. -->

## <a id="a-variadic-parameter-of-your-own-string-type-does-not-take-an-empty-string-after-the-first-value"></a>With go2cs 1.26.11.1 or earlier, a variadic parameter of your own string type does not take an empty string or a constant expression after the first value {#a-variadic-parameter-of-your-own-string-type-does-not-take-an-empty-string-after-the-first-value}

**Symptom.** With `type Name string` and `func all(v ...Name)`, `all("x", "")` and `all("x", "a"+"b")` do not build (CS1503, or
CS0030 in a generic method). The first value may be either of them, and so may a single one.

**Fixed in go2cs 1.26.12.1.**

**Workaround on 1.26.11.1 or earlier.** Convert the value, `all("x", Name(""))`, or give it a name: `const none = ""` and then `all("x", none)`.
<!-- 2026-12-23 (account A's reviewer): functions, methods, generic functions and generic methods, windows/amd64 at 35cdde844d
     and at the tag nuget-1.26.11.1; the workarounds, a variable and a spread slice were run too. -->
<!-- 2026-12-26 (C1, claude/c1-i81-variadic-defined-string): moved here. The cure is 5993cc6b7d of 2026-12-24, which is in
     1.26.12.1; the entry had stayed open. Nineteen lines of forms equal go run at 1.26.12 with 1.26.12.1-ci.51875726870 on
     linux/amd64, and both forms above are CS1503 with the published 1.26.11.1. Guard: behavioral row JoinedLiteralNamedString. -->

## <a id="a-generic-struct-that-promotes-a-field-named-like-its-type-parameter"></a>With go2cs 1.26.12.1 or earlier, a generic struct that promotes a field named like its type parameter does not build {#a-generic-struct-that-promotes-a-field-named-like-its-type-parameter}

**Symptom.** `type Text struct{ T string }` and `type Pair[T any] struct { Held T; Text }`: the converted project does not
build (CS0102, "already contains a definition for 'T'"). The address of a promoted field with the name of the struct itself,
`&n.Node` with `type Node struct{ Inner }` and a field `Node` in `Inner`, does not build either (CS0117).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Give the type parameter another name: `type Pair[E any] struct { Held E; Text }`. For
the address, name the embedded struct: `&n.Inner.Node`.

Tracked in [#125](https://github.com/ritchiecarroll/go2cs/issues/125).
<!-- 2026-12-23 (C4, claude/c4-forwarder-depth, from the reading of claude/r-sealed-two-depths): a field T that the struct
     itself declares builds with 1.26.12.1. Built on linux/amd64 beside go run at 1.26.12, the workaround too, and with the
     published 1.26.11.1. -->
<!-- 2026-12-26 (C1, claude/c1-i82-promoted-field-type-parameter): cured, and moved here from the open entries. The address
     form was found with the cure. Guard: behavioral row PromotedFieldTypeParameter, red with 1.26.12.1. -->

## <a id="the-address-of-a-field-named-like-its-structs-type-parameter-has-no-place"></a>With go2cs 1.26.12.1, the address of a field named like its struct's type parameter has no place in the struct {#the-address-of-a-field-named-like-its-structs-type-parameter-has-no-place}

**Symptom.** With `type Own[T any] struct { n int; T T }` and `type Out struct{ Own[string] }`, `&u.T == &u.Own.T` is false where
Go answers true, a map keyed by one of the pointers does not find the other, and
`uintptr(unsafe.Pointer(&o.T)) - uintptr(unsafe.Pointer(&o))` is a large number where Go has 8. Nothing reports it. Reading and
writing through the pointer is right. go2cs 1.26.11.1 does not build such a struct.

**Cause.** The field is `ΔT` in C#, because a C# type cannot have a member with the name of its type parameter. go2cs looked
for the field's place under that name and not under Go's.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1.** Give the field or the type parameter another name.

Tracked in [#171](https://github.com/ritchiecarroll/go2cs/issues/171).
<!-- 2026-12-26 (C1, claude/c1-i82-promoted-field-type-parameter): J393, found while the entry above was cured. Run beside go run at
     1.26.12 on linux/amd64 with 1.26.12.1-ci.51875726870; CS0102 with the published 1.26.11.1. Guards: the same row, and FieldPointerEqualityTests. -->

## <a id="a-nil-compare-on-a-type-parameter-of-mixed-nilable-kinds-does-not-compile"></a>With go2cs 1.26.12.1 or earlier, a nil compare on a type parameter of mixed nilable kinds does not compile {#a-nil-compare-on-a-type-parameter-of-mixed-nilable-kinds-does-not-compile}

**Symptom.** A converted package fails to build with CS8761 (`Operator '==' cannot be applied to 'default' and
operand of type 'T'`) where a generic function compares a type parameter with `nil` and the type parameter's type set
mixes nilable kinds: `func isNil[T ~*int | ~[]int](p T) bool { return p == nil }`.

**Fixed in 1.26.12.2.** A set that has a func type beside another kind is still refused
([GO2CS2025](#func-type-parameter-refused)).

**Workaround on 1.26.12.1 or earlier.** Split the function by kind, one whose type set holds the pointer types (`[T ~*int]`)
and one whose type set holds the slice types (`[T ~[]int]`). Each compares with `nil` and converts.

Tracked in [#121](https://github.com/ritchiecarroll/go2cs/issues/121).
<!-- 2026-12-16 (P1, COORD 20261216T002727Z, from P3's NIT1 item c on claude/p1-typeparam-pointer-nil 246f87f62a):
     disclosed, with the fix left to the ICorePointer family. Measured on a probe at 07ab276ca0, converted on linux:
     `internal static bool mixed<T>(T p) { return p == default; }`; go run prints `false true false true` for
     `mixed(&x), mixed[*int](nil), mixed([]int{1}), mixed[[]int](nil)`. Census by go/packages with tests (a
     measurement harness, never committed; positive control a probe, mixed found, an all-slice set not): 0 nil
     comparisons on a type parameter of mixed nilable kinds in std on windows (969 packages), linux (972) and darwin
     (970), and 0 in atlas ranks 1-25 on linux and windows (50 loads). Pin:
     TestMixedNilableTypeSetNilCompareKnownIssuePinned (src/go2cs/mixedNilableTypeSetPin_test.go). -->
<!-- 2026-12-26 (C1, claude/c1-i78-mixed-nil-compare): cured, and moved here from the open entries. The pin named above is
     gone with it. Guard: behavioral row TypeParamNilKinds, red with 1.26.12.1. -->

## <a id="case-nil-over-a-slice-type-parameter-takes-an-empty-slice"></a>With go2cs 1.26.12.1 or earlier, `case nil:` over a slice type parameter takes an empty slice {#case-nil-over-a-slice-type-parameter-takes-an-empty-slice}

**Symptom.** In a generic function over a slice type, a `switch` on the value with a `case nil:` takes that case for an empty
slice that is not nil, and nothing reports it:

```go
func kind[S ~[]int](s S) string {
	switch s {
	case nil:
		return "nil"
	}
	return "value"
}

fmt.Println(kind([]int{})) // Go: value; the converted program: nil
```

A map, a channel and a pointer are right, and so is a `switch` outside generic code.

**Cause.** The label was compared through the function that compares values, for which two slices without elements are equal.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Write `if s == nil`.

Tracked in [#172](https://github.com/ritchiecarroll/go2cs/issues/172).
<!-- 2026-12-26 (C1, J396, claude/c1-i78-mixed-nil-compare): found while the entry above was cured. Run beside go run at 1.26.12 on
     linux/amd64 with 1.26.12.1-ci.51875726870 and with the published 1.26.11.1: wrong in both. Guard: the same row. -->

## <a id="a-method-value-of-a-method-a-generic-or-function-local-defined-type-promotes-does-not-build"></a>With go2cs 1.26.12.1 or earlier, a type declared in a function body over a struct has none of the methods it promotes {#a-method-value-of-a-method-a-generic-or-function-local-defined-type-promotes-does-not-build}

**Symptom.** A type defined over a struct has the methods of the struct's embedded fields, as Go says. For a type declared in a
function body (`type local base` inside `main`) go2cs gave it none of them. The direct call works, `l.Set(1)`, and the rest does
not:

- **Silent:** an assertion on a value of it fails, `any(l).(fmt.Stringer)`, and so `fmt.Println(l)` prints the fields and not the
  text of its `String` method.
- A method value, `f := l.Set` or `f := (&l).Set`, a method expression, `(*local).Set`, and a conversion to an interface,
  `var s setter = &l`, do not build (CS1061, CS1929, CS0103).

A method value from an embedded interface, `f := w.String` with `type W struct{ fmt.Stringer }` and `type D W`, did not build for
a type at package level either (CS1113).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Declare the type at package level. For a method value alone, bind the method through the
embedded field (`f := l.inner.Set`), or wrap the call in a function literal (`f := func(v int) { l.Set(v) }`).

Tracked in [#126](https://github.com/ritchiecarroll/go2cs/issues/126).
<!-- 2026-12-19 (H, claude/h-defined-embed-addr off e1e1c70955; COORD ruling 20261219T104513Z item 4, "LIST it in
     KnownIssues, not folded"): measured at e1e1c70955 while rooting `(&d).Set(8)`. `gf := (&g).Set` and `gf := g.Set`
     on `gdefined[string]` both emit `var gf = Ꮡg.Set;`, CS1061 at build. definedTypePromotedForwarders.go states the
     gap ("Not covered: a generic defined type"). Both workarounds verified end to end at 518e07c40e's converter: they
     build and print 42 and 43 as go run does (runs/dset/e2e). Pin: TestLocalDefinedMethodValueKnownIssuePinned
     (src/go2cs/genericDefinedMethodValuePin_test.go). 2026-12-22 (P2, claude/p2-generic-defined-entries): the generic
     arm is cured, row ForeignGenericInstantiations (defined.go), and left the entry. -->
<!-- 2026-12-19 (H, claude/h-defined-embed-addr; the A review of item 4, SHOULD-FIX 3, via COORD 20261219T165727Z): the
     entry said every type defined over a non-generic struct was unaffected; a FUNCTION-LOCAL one is not, as
     definedTypePromotedForwarders.go stated then ("Not covered: a type declared in a function body (no method holder)"). Measured at 1f0dc3eb2d's converter (runs/dset/e2e6): `f := l.Set` CS1061 and `g := (&l).Set` CS1929 at
     build; `l.Set(1)` and both workarounds build and print as go run does. The pin carries the function-local arms. -->
<!-- 2026-12-26 (C1, claude/c1-i83-local-method-value): cured, and moved here from the open entries. The entry named method values
     alone; the silent forms were measured with the cure, beside go run at 1.26.12 on linux/amd64, wrong with
     1.26.12.1-ci.51875726870 and with the published 1.26.11.1. The pin named above is TestDefinedTypeMethodValueEntries now.
     Guard: behavioral row LocalDefinedPromotedMethods. -->

## <a id="a-method-value-off-a-dereferenced-pointer-receiver-does-not-build"></a>With go2cs 1.26.12.1 or earlier, a method value off a dereferenced pointer receiver does not build {#a-method-value-off-a-dereferenced-pointer-receiver-does-not-build}

**Symptom.** Inside a method with a pointer receiver, a method value taken off the explicitly dereferenced receiver,
`f := (*p).Set` where `Set` has a pointer receiver, does not build when the method uses `p` only through that
dereference (CS0411 on `p.nilcheck()`). A call off the dereferenced receiver fails the same way when the called method stores
its receiver (`(*p).Keep(v)`) or returns it (`return (*p).Add(v)`), or is written in parentheses (`((*p).Keep)(v)`).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Write the implicit form, `f := p.Set` or `p.Keep(v)`, or wrap the method value in a
function literal (`f := func(v int) { (*p).Set(v) }`).

Tracked in [#127](https://github.com/ritchiecarroll/go2cs/issues/127).
<!-- 2026-12-19 (H, claude/h-defined-embed-addr; the A review of item 4, SHOULD-FIX 2 "R4", via COORD 20261219T165727Z,
     "If R4 is not small, it gets a KnownIssues entry plus a pin; say which"): R4 is not this seat's receiver-path
     mechanism. It is the receiver-FORM choice: the method body reads p only through `(*p)`, so the method takes `this
     ref T`, and the method value of `(*p).Set` emits `p.nilcheck().Set`. A plain struct's own pointer method shows it
     as well as a promoted one (runs/dset/e2e5, e2e4), so the class is wider than promotion; e1e1c70955 and 1f0dc3eb2d
     emit the same bytes. The candidate cure, rewriting every `(*x).M` method value to `x.M`, changes the emission of
     every such value in the corpus (`q.nilcheck().Set` outside a method among them), a footprint this seat did not
     measure, so it is listed rather than folded. Local forms and both workarounds verified end to end at 1f0dc3eb2d
     (runs/dset/e2e7: 20 21 22 23, as go run). Pin: TestDerefReceiverMethodValueKnownIssuePinned
     (src/go2cs/genericDefinedMethodValuePin_test.go). -->
<!-- 2026-12-20 (H, the A review of the box-receiver cure d6e4614ae1, SHOULD-FIX via COORD 20261220T032235Z): widened
     from the method value to the CALL of a box-receiver method off the dereferenced receiver, which fails the same way
     (CS0411 on p.nilcheck()): `(*p).Keep(v)` where Keep stores its receiver, `return (*p).Add(v)` where Add returns it,
     and `((*p).Keep)(v)`. Base e1e1c70955 emits the same bytes. The order fold (normalizeLoadSyntax) does not reach it:
     no field is selected off the dereference, so it is the same receiver-FORM choice as the method value, not a path
     rewrite. Measured at f1e5501526 (runs/dset/km): `p.nilcheck().Keep(v)` in a `this ref plain p` method, while
     `p.Keep(v)` takes the box. Pinned by the same test. -->
<!-- 2026-12-26 (C1, claude/c1-i84-deref-receiver-method-value): cured, and moved here from the open entries. The method values of
     the library keep their text: only the choice of the receiver form reads `(*p)` as p. The pin named above is
     TestDerefReceiverTakesTheBoxForm now. Guard: behavioral row MethodValueDerefReceiver. -->

## <a id="a-composite-literal-of-a-type-parameter-array-does-not-build"></a>With go2cs 1.26.12.1 or earlier, a composite literal of a type parameter whose core type is an array does not build, or is empty {#a-composite-literal-of-a-type-parameter-array-does-not-build}

**Symptom.** In a generic function with `[A ~[2]T]` or `[A ~[2]byte]`, a composite literal of `A` that lists elements,
such as `A{1, 2}`, `A{'x', 'y'}` or `A{ {v}, {v + 1} }`, does not build (CS1929 and CS1950, or CS1003 with keys).

`A{}` builds. Where the type argument is an unnamed array it has length 0, in silence, until an index panics with
`index out of range`.

**Fixed in 1.26.12.2.** Where `T` is itself an unnamed array (`[2]int`), an element that the literal leaves out has
its length, with two exceptions that are in
[The zero value of a type parameter whose type argument is an array](#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array):
`A{}` in an exported function or a method, and a literal that has the length nowhere, which panics by name.

**Workaround on 1.26.12.1 or earlier.** Declare the zero value and assign the elements: `var a A; a[0], a[1] = 1, 2`. It builds,
and gives Go's values for a named or an unnamed array type argument.

Tracked in [#119](https://github.com/ritchiecarroll/go2cs/issues/119).
<!-- 2026-12-21, H (claude/h-array-elem-followups), COORD 000202Z item 5 after A's review of the element-address seat:
     measured at the follow-ups cure converter. Probes runs/aef/p11b (A{ {v}, {v + 1} }) and p11c (A{1, 2}): CS1929 and
     CS1950 x2 at the literal; p11a (a := A{}, unnamed [2]outer): index out of range [1] with length 0, Go 1; p11d
     (var w wrap[A], unnamed): the zero-value refusal panic, Go 3; p11e: both right with named type arguments; p11f:
     the var-then-assign workaround matches Go for both literal shapes and for A{}. The zero-value entry above gains the
     wrap[A] form (p11d) in its first item and A{} (p11a) in its list of silent length-0 forms. -->
<!-- 2026-12-26 (C1, claude/c1-i76-type-parameter-array-literal): cured, and moved here from the open entries, with A{} from the list
     of silent length-0 forms. The literal is written as the core type's, which has the constraint's length. Guard: behavioral
     row TypeParamArrayLit, red with 1.26.12.1.
     2026-12-27 (C1, on P3's 045316Z): with T an unnamed array the elements left out had length 0, in silence. They have their
     length, or the literal is refused; `A{}` in an exported function or a method is back in the list above, since it built
     before and answers as `[2]T{}` does. Guards: the same row, TypeParamArrayLiteralTests and
     TestArrayLiteralOfATypeParameterSizesOrRefusesWhatItLeavesOut. -->

## <a id="a-map-or-a-channel-assigned-to-a-type-parameter-over-it-does-not-compile"></a>With go2cs 1.26.12.1 or earlier, a map or a channel assigned to a type parameter over it does not compile {#a-map-or-a-channel-assigned-to-a-type-parameter-over-it-does-not-compile}

**Symptom.** A converted package fails to build (CS0029, or CS0030 for a conversion) when a generic function assigns
or returns a plain map or channel as its type parameter, or converts one to it: with `in` a `map[K]V` and
`[M ~map[K]V]`, `var m M = in`, `return in` and `return M(in)`, and the same with `[C ~chan E]` and a `chan E`. The
conversion back to the plain map, `(map[K]V)(m)`, fails too, and so does a `C` assigned or returned as a `chan E`.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Convert where the type is concrete (`names(in)` at the call), or build the value as the
parameter's own type, with `make(M, len(in))` and a copy, or `make(C, n)`. To read a parameter as the plain map, assign or return
it without a conversion (`return m` as a `map[K]V`), which builds. For a channel, convert at the call.

Tracked in [#115](https://github.com/ritchiecarroll/go2cs/issues/115).
<!-- 2026-12-22 (P1, claude/p1-generic-constraint-forms, beside the slice cure). Built (scratch probe): CS0029 x5 and
     CS0030 x3 at the converter of that seat; the workaround forms build and run as in Go. The converted standard
     library builds, so it holds no site; no module census was taken. A cure needs the counterpart of golib's ISliceWrap
     for IMap and IChannel, the two generated wrapper templates and the where clauses. Pin:
     TestMapAndChannelIntoTypeParameterKnownIssue (src/go2cs/sliceTypeParamAssign_test.go). -->
<!-- 2026-12-26 (C1, claude/c1-i72-map-chan-type-parameter): cured with the two entries below, and moved here from the open entries.
     No clause changed: the value is viewed as the wrapper, whose one field it is. Guard: behavioral row
     TypeParamMapChanConversion, red with 1.26.12.1. -->

## <a id="a-select-or-a-conversion-to-a-plain-channel-on-a-channel-type-parameter-does-not-compile"></a>With go2cs 1.26.12.1 or earlier, a select or a conversion to a plain channel on a channel type parameter does not compile {#a-select-or-a-conversion-to-a-plain-channel-on-a-channel-type-parameter-does-not-compile}

**Symptom.** A converted package fails to build (CS1061, CS0411, CS0030) when a generic function whose type parameter
has a channel core (`[C ~chan E]`, or a named constraint over one) uses a value of it in a `select` case, or converts
it to the plain channel type (`(chan E)(c)`).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Convert to the plain channel type at the call site, where the type is concrete, and pass
the plain channel (`chan E`) to the code that selects on it.

Tracked in [#115](https://github.com/ritchiecarroll/go2cs/issues/115).
<!-- 2026-12-01 (R, r-approx-chan seat, P3's early read inbox/R/20261201T114134Z-P3.md items 4a and 4c; R proposed
     disclosure in 20261201T114424Z because a select needs more golib surface than the two IChannel<T> defaults COORD
     accepted). Built (scratch probe, converter at 81ac51e601, go.lib of the seat): select CS1061 at `@out.ᐸꟷ(v, ꓸꓸꓸ)`
     and at `inᴛ1.ꟷᐳ(out var x, out var ok)`, CS0411 at `ᐸꟷ(inᴛ1, ꓸꓸꓸ)`; `(chan E)(c)` CS0030 at
     `(channel<E>)(c)`; `C(c)` compiles. Census (go/types, controlled): no type parameter with a channel core in the
     standard library on five targets with tests, nor in the nine nugetgo modules, otel, logrus or testify. Pin:
     TestChanTypeParamSelectAndConversionPinned. M:N: IChannel<T> has no Receiveꞏtwin or Sendꞏtwin. -->
<!-- 2026-12-26 (C1, claude/c1-i72-map-chan-type-parameter): cured, and moved here from the open entries. That a send or a receive
     outside a select does not park under the experimental M:N scheduler still holds; the reference says so
     (generic-constraints.md). Guard: behavioral row TypeParamMapChanConversion. -->

## <a id="chan-type-parameter-to-directional-channel"></a>With go2cs 1.26.12.1 or earlier, converting a channel type parameter to a directional channel does not build {#chan-type-parameter-to-directional-channel}

**Symptom.** In a generic function over a channel type, `func f[X ~chan int](c X) any`, a conversion of `c` to a
channel type, `(<-chan int)(c)` or `(chan int)(c)`, fails the C# build with CS0030 (cannot convert type `X` to
`channel<nint>`).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Convert through the interface: `(<-chan int)(any(c).(chan int))`. It builds and the result
is a `<-chan int`, as in Go. The assertion needs the type argument to be `chan int` itself: a defined channel type passed
as `X` makes it panic.

Tracked in [#115](https://github.com/ritchiecarroll/go2cs/issues/115).
<!-- 2026-12-20 (C2, literals follow-up on claude/c2-chan-direction-literals, COORD 20261220T175215Z NOTE 3: loud,
     older, a KnownIssues line now and the cure post-.5). Measured on that branch on linux: f and the
     (chan int)(c) form both CS0030 on `(/*<-*/channel<nint>)(c)` / `(channel<nint>)(c)`; the workaround emits
     `(((any)c)._<channel<nint>>()).AsRecvOnly()` and prints go run's "<-chan int". -->
<!-- 2026-12-26 (C1, claude/c1-i72-map-chan-type-parameter): cured, and moved here from the open entries. Guard: behavioral row
     TypeParamMapChanConversion. -->

## <a id="a-conversion-out-of-a-complex-type-parameter-does-not-build"></a>With go2cs 1.26.12.1 or earlier, a conversion out of a complex type parameter does not build {#a-conversion-out-of-a-complex-type-parameter-does-not-build}

**Symptom.** In a generic function with `[T ~complex64 | ~complex128]`, `complex128(v)`, `complex64(v)`, a conversion of `v` to a
defined complex type and one to another such type parameter do not build (CS0030).

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Convert where the type is concrete, at the call, and pass a `complex128`.
<!-- 2026-12-26 (C1, claude/c1-jan-complex-of-type-parameter): found beside issue 122, in no entry before. Run beside go run at 1.26.12
     on linux/amd64: CS0030 with 1.26.12.1-ci.51875726870. Guard: behavioral row ComplexTypeParamConversion. -->

## <a id="a-nil-unsafe-pointer-variable-panics-in-a-closure-when-its-address-is-taken"></a>With go2cs 1.26.12.1 or earlier, a nil `unsafe.Pointer` variable whose address is taken panics when a closure uses it {#a-nil-unsafe-pointer-variable-panics-in-a-closure-when-its-address-is-taken}

**Symptom.** This prints `true` in Go. Here the call of `isNil` panics with
`runtime error: invalid memory address or nil pointer dereference`:

```go
var up unsafe.Pointer
p := &up
isNil := func() bool { return up == nil }
fmt.Println(isNil(), p != nil)
```

It needs all three: a local variable of type `unsafe.Pointer`, `&up` somewhere in the function, and a func literal that names `up`
while it is nil. Storing the first pointer in such a variable panics as well, `up = q`, in the func literal or outside it, and so
does its declaration beside another variable, `up, n := q, 2`. In a goroutine's func literal the panic ends the program. A named
result that is nil does the same in a function with a `defer`, also without a func literal. A variable that is not nil at that
moment works, and so do a `*T`, a map or a slice in its place, and a variable of a defined type, `type ptr unsafe.Pointer`.

**Cause.** The closure reaches the variable through go2cs's own pointer to it. For `unsafe.Pointer` that read was written as Go's
`*p`, with its check for nil, and the check took the nil in the variable for a nil pointer.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1.** Use the pointer in the func literal: `p := &up`, then `*p == nil` and `*p = q`. Or make the variable a field,
`var s struct{ up unsafe.Pointer }`, and use `s.up` there. In 1.26.11.1 only the field works.

Tracked in [#96](https://github.com/ritchiecarroll/go2cs/issues/96).
<!-- 2026-12-25 (i9, claude/i9-day-reflect-unsafe; for January with J255). First reported as reflect's SetPointer(nil), SetZero and
     Set(reflect.Zero(t)) on an unsafe.Pointer; those store nil as Go does, and the panic was the func literal that read the
     variable afterwards. Measured with no reflect at 1e78772c53 (ci.51687992725) and with 1.26.11.1, the same text in both, beside
     go run (go1.26.12), win-x64 JIT: read, copy, store a pointer, store nil, convert to uintptr, take the address, a goroutine. The
     emission is `Ꮡup.Value`; for a *T it is `Ꮡup.ValueSlot`, by isBoxedPointerLocal, whose isInherentlyHeapAllocatedType
     (escapeAnalysisOperations.go) does not list unsafe.Pointer.
     Cured by claude/p5-i53-unsafe-pointer-closure (2026-12-26); guard: behavioral row NilUnsafePointerInClosures. The
     declaration `up, n := q, 2` is a box and a store, `Ꮡup.Value = q`: seven of nine lines of a program of declarations and
     stores panic with the converter of 41428c7ddc, none with the cure. The store
     `w := *p` of a boxed unsafe.Pointer was the same read: the two map words of AtlasNamedRefusals stopped with this nil
     dereference, and stop now with reflect.NewAt's own refusal, a pointer to unsafe.Pointer read as *map[string]int. -->

## <a id="a-package-whose-folder-name-ends-in-test-is-left-out-of-a-modules-conversion"></a>With go2cs 1.26.12.1 or earlier, a package whose folder name ends in `_test` is left out of a module's conversion {#a-package-whose-folder-name-ends-in-test-is-left-out-of-a-modules-conversion}

**Symptom.** A package whose import path ends in `_test`, such as `k8s.io/client-go/kubernetes_test`, is not converted when
go2cs converts a module (`-recurse`). With `-tests` its tests are not run, and nothing in the output says so: the run can end
with every listed package validated although this one was never tried. A program that imports such a package does not build,
with an error that its namespace does not exist (`CS0234`).

A package whose own name ends in `_test`, but not its folder, such as `package named_test` in a folder `named`, is converted,
and `reflect` gives its types a wrong path, **which is silent**: `reflect.TypeOf(named_test.Tag{}).PkgPath()` ends in
`named_test` where Go's ends in `named`.

**Cause.** go2cs took a path or a name that ends in `_test` for a package's external tests, which Go names in that way, and those
are converted with the package they belong to. A folder or a package of that name is a package of its own.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Copy the module and rename the folder, together with the imports of it. To see
whether a module has one, list its packages: `go list ./...` prints the import paths, and none should end in `_test`.
<!-- 2026-12-23, claude/g-test-suffix-entry (COORD's order). moduleConverter.go classify, strings.HasSuffix(pkgPath, "_test").
     Found when client-go's 1,919 test rows were counted at 65e2f23e4c: 11 belong to kubernetes_test, and with the folder
     renamed all 11 equal go test. A module of four packages, one of them a test-only folder and one an imported folder of
     such a name, was converted to see the two symptoms. The cure is J38. -->
<!-- 2026-12-26 (G, claude/g-i113-test-folders): cured, and moved here from the open entries. Go's own mark (ForTest) says what is
     an external test package; the ownership of package_info.cs and three more places read the package's name with the path.
     Guard: testFolderPackages_test.go, red on 5540164f97. The A reviewer then found two more, a struct that embeds a type of
     `package fake_test` in a folder fake_test (CS0234) and the PkgPath above: claude/g-i113-test-names reads go list's ID for the
     package being converted, and an ordinary package's name whole. -->

Tracked in [#113](https://github.com/ritchiecarroll/go2cs/issues/113).
<!-- 2026-12-27 (P4, C2): client-go's kubernetes_test is such a folder. Read again with the published 1.26.12.1, linux/amd64, in a module of
     seven packages with tests: -tests -recurse ran four suites and named none of the other three. A package with only tests in a
     folder of any other name is right. -->

## <a id="with-go2cs-126121-or-earlier-a-test-that-starts-a-copy-of-its-own-program-can-fail"></a>With go2cs 1.26.12.1 or earlier, a test that starts a copy of its own program can fail {#with-go2cs-126121-or-earlier-a-test-that-starts-a-copy-of-its-own-program-can-fail}

**Symptom.** Tests written with `testscript` (`github.com/rogpeppe/go-internal/testscript`) fail when they are run in C#
with `-tests`, and the command under test prints `GO2CS_MODULE_ROOT is not set`, or `fixture staging found none of the`
and a number of fixtures. The same goes for any test that copies its own program to another folder and starts the copy
there with an environment of its own. Programs that are not tests are not affected.

**Cause.** The test host runs a package's tests in a folder it prepares, and a copy started by a test has to know that
it must not prepare another one. It learned that from an environment variable, or from a file beside the program, and
such a copy has neither.

**Fix.** Fixed in 1.26.12.2: the copy also looks at the process that started it. Convert the tests
again with it.

**Workaround on 1.26.12.1.** Add the variable `GO2CS_TEST_SANDBOX` of the test's own environment to the one the copy is
started with; with `testscript`, in `Params.Setup`: `env.Setenv("GO2CS_TEST_SANDBOX", os.Getenv("GO2CS_TEST_SANDBOX"))`.

## <a id="writes-through-the-address-of-another-packages-pointer-or-interface-variable-are-lost"></a>With go2cs 1.26.12.1 or earlier, writes through the address of another package's pointer or interface variable are lost {#writes-through-the-address-of-another-packages-pointer-or-interface-variable-are-lost}

**Symptom.** `p := &otherpkg.ErrMissing`, for an `ErrMissing error`, then `*p = err` leaves the variable as it was, and
nothing reports it. It is so for every variable of another package whose type is a pointer or an interface, and for
`runtime.MemProfileRate`: `&otherpkg.ErrMissing` was the address of a copy. Two such addresses were not equal either. The
address of a variable of any other type is right.

**Fixed in 1.26.12.2.** Re-convert the code that takes the address, and take that release's `go.*`
packages.

One case is left: a variable that the other package declares with a two-argument `//go:linkname`, so that its storage is a
third package's. Its address is still that of a copy, for every type
([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)).

**Workaround on 1.26.12.1.** Take the address in the declaring package, or have it export an accessor. Reading the variable,
assigning to it and calling its methods work.

Tracked in [#69](https://github.com/ritchiecarroll/go2cs/issues/69).
<!-- 2026-12-26 (C3, issue 69; COORD's ruling of that day, docs/phase4/DESIGN-crosspkg-exported-box.md, OQ-1). The site refers
     to the variable: `Ꮡvar(static () => ref io.EOF)`, foreignVariableAddress in globalAddressOperations.go and golib's
     builtin.VariableAddress.cs. Guard: row CrossPackageExportedVarAddress, refs.go. Every exported pointer and interface
     variable of the standard library's public packages, 406 on linux/amd64, written through its address and restored. -->

## <a id="a-slice-a-generic-function-builds-of-a-pointer-type-argument-is-not-found-by-a-type-assertion"></a>With go2cs 1.26.12.1 or earlier, an assertion can miss a slice, map, func or pointer built of a generic function's pointer type argument {#a-slice-a-generic-function-builds-of-a-pointer-type-argument-is-not-found-by-a-type-assertion}

**Symptom.** A generic function whose type parameter `T` has a method constraint, and that calls one of the methods, is
given a pointer. An assertion to a type built of `T`, such as `[]T` or `*T`, answers false where Go's answers true, if
the value was made outside such a function. So does an assertion outside the function for a value it made:

```go
func list[T namer](v T) any { fmt.Println(v.Name()); return []T{v} }

ps, ok := list(&plain{"a"}).([]*plain) // Go: true, go2cs: false
```

An assertion to a generic interface over `T` misses in the same way, in a generic function of another package, and
there the function need not call a method. With `type Outer[T Object] interface{ Out() T }` beside it in package
`lib`, and `holdsPod` a type of the program whose `Out` returns a `*pod`:

```go
func Is[T Object](v any) bool { _, ok := v.(Outer[T]); return ok }

lib.Is[*pod](holdsPod{}) // Go: true, go2cs: false
```

A type switch with `case Outer[T]` misses too. A value type argument, the same function declared in the package that
calls it, and an interface whose parameter is `any` answer as Go does. go2cs 1.26.11.1 does not build this program
(CS0311).

**Cause.** A pointer was passed to such a function in a generated C# class that implements the constraint, so `[]T` held
that class there. An assertion to `T` itself, `x.(T)`, found the pointer.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1.** Return the slice as `[]T` rather than `any`, or write the function for the pointer's own type. For the
generic interface, take the value as `Outer[T]` rather than `any`, or declare the function in the package that calls
it.

Tracked in [#85](https://github.com/ritchiecarroll/go2cs/issues/85).
<!-- 2026-12-24 (P2, claude/p2-day-assert-to-type-param): found and the first workaround run beside Go with small programs
     of the seat; 1.26.11.1 answers the same. json.Unmarshal(data, &v) and errors.As(err, &v) in such a function work, in
     1.26.11.1 and here.
     2026-12-25 (P3, claude/p3-ki-j304; COORD 20261225T105847Z; the cure is J304, January): the generic interface.
     Found by the short look at the final packages. Run on linux/amd64, Release, three runs each beside go1.26.12, with
     the converters of 90b6bccf64 and of 79df89493f and packages 1.26.12.1-ci.51720193366: the assertion and the type
     switch (Go `true`, `outer`; go2cs `false`, `other`), also with a body that calls a method of T, a holder with
     pointer methods, a pointer type of lib's own and a value held as `lib.Outer[*pod]`; the forms named as right;
     both workarounds, which print Go's. 1.26.11.1: CS0311. The call is emitted as `lib.Is<podжObjectᴾ>(...)` and
     the assertion as `v._<Outer<T>>(ᐧ)`.
     Cured 2026-12-26 (C3, issue 85): row PointerArgumentContainers. -->

## <a id="errors-as-panics-on-a-copy-of-a-type-parameters-value"></a>With go2cs 1.26.12.1 or earlier, `errors.As` panics on a variable that starts as a copy of a type parameter's value {#errors-as-panics-on-a-copy-of-a-type-parameters-value}

In a generic function with a method constraint, given a pointer, `errors.As` panics where its target is a variable declared
from a value of the type parameter:

```go
func find[E failure](like E, err error) string {
	e := like
	if errors.As(err, &e) { // go2cs 1.26.12.1: panic
		return e.Error()
	}
	return like.Error()
}
```

The message is `errors: *target must be interface or implement error`, or, where the constraint embeds `error`,
`reflectlite.Set: value of type *main.APIError is not assignable to type *main.APIError`. go2cs 1.26.11.1 panics on this
program in the same way.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1.** Declare the variable without the value: `var e E`.
<!-- 2026-12-26 (P1): found beside the entry above. Run on linux/amd64, Debug, beside go1.26.12, at a6dc9887b8: both
     constraints with `e := like` and with `var e E`; the first constraint also with 1.26.11.1.
     Cured 2026-12-26 (C3) with issue 85: row PointerArgumentContainers, find. -->

Tracked in [#110](https://github.com/ritchiecarroll/go2cs/issues/110).

## <a id="a-slice-of-pointers-given-to-a-generic-function-constrained-by-its-element-type"></a>With go2cs 1.26.12.1 or earlier, a slice of pointers does not convert, or does not build, where a generic function has `S ~[]E` {#a-slice-of-pointers-given-to-a-generic-function-constrained-by-its-element-type}

**Symptom.** A generic function has a type parameter for the slice and one for its element, and the element's constraint has
methods:

```go
func First[S ~[]E, E Namer](s S) S                          { fmt.Println(s[0].Name()); return s[:1] }
func sorted[S ~[]E, E interface{ Less(E) bool }](s S) S     { /* calls s[j].Less(s[i]) */ }
```

Given a `[]*item`, the first stops the conversion with `GO2CS2005`, "the sibling type parameter S ~[]E mentions E". The second
converts, and the C# build stops with `CS0315`. It is the same for `M ~map[K]V` and `F ~func(E) string`. A slice of values
converts and is right.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1.** Write the slice's type without a parameter of its own: `func First[E Namer](s []E) []E`.
<!-- 2026-12-27 (C3, on J410 and J411 of the review of claude/c3-containers-of-pointer-type-args). Run beside go run on
     linux/amd64 at 5540164f97, red, and with the cure, equal. Guard: row PointerArgumentContainers, siblings.go. -->

## <a id="with-go2cs-126122-or-earlier-a-generic-function-can-miss-a-write-made-to-a-slice-during-the-call"></a>With go2cs 1.26.12.2 or earlier, a generic function can miss a write made to a `[]*T` during the call {#with-go2cs-126122-or-earlier-a-generic-function-can-miss-a-write-made-to-a-slice-during-the-call}

**Symptom.** A generic function that calls a method on `N` declares a `[]N` or `...N` parameter, `N` constrained by an
interface with methods (`error` among them), and is called with a `[]*T`. During the call something writes an element of the caller's slice, and the function then reads
that element: Go reads the new element, the converted program the old one, with no diagnostic. A visitor that replaces
`n.List[i]` during `ast.Walk` is one case; a callback handed on to another function, a write by an element's own method,
through a package variable or by another goroutine are others. Where go2cs sees that the function can show the difference, it
refuses the call with [`GO2CS2006`](DiagnosticCodes.md). A `[]T` of values is copied too, and never refused, where a library's
function gets it and a third package declares `T`.

**Cause.** The function was given a copy of the slice, made of adapters over the caller's pointers. It has the caller's slice now.

**Fixed in the release after 1.26.12.2.** Re-convert your own code with it, and take its `go.*` packages for `ast.Walk`. A program that was
converted with 1.26.12.2 or earlier stops with `CS0305` against a library converted with the new release where it calls such a
function of the library: convert the program again.

**Workaround on 1.26.12.2 or earlier.** Declare the parameter as `[]*T`, so the caller's slice is passed as it is, or copy the slice
explicitly before the call, so that in Go too the write does not reach what the function reads.

Tracked in [#80](https://github.com/ritchiecarroll/go2cs/issues/80).
<!-- 2026-12-16 (C1, cut A fold, COORD 20261216T191243Z ruling (b), 20261216T195622Z direct): measured at a07c4dd647 with a probe whose callee
     calls a func parameter that writes items[0] (Apply(items, f), ApplyV(f, items...)): Go printed z, the converted
     program x. The callback that the callee itself calls is now refused by name (callbackBeforeRead,
     sliceWideningWriteRefusals.go); the cases above are what that check cannot see.
     2026-12-16 (C1, COORD 20261216T213034Z ruling, 20261216T220401Z arm A + (i)): the predicate is inverted. A
     reviewer close-check of 52f8283b0a found nine call shapes that still converted where Go prints z (g := f; g(),
     g := v.Visit; g(), (f)(), o.F(), range over funcs, m["k"](), v.(Visitor).Visit(), Visitor.Visit(v), a ~func
     type parameter). Now any call that is not a declared function or a concrete method refuses, except the element
     type's own methods (including through a local only ever assigned one), a closure used only as `_ = h`, len/cap
     reads, and reads in the call's own arguments. Fold (COORD 20261217T010818Z): a method promoted from an
     interface embedded in a concrete struct (w.Visit() with type Wrap struct{ Visitor }) and a local reassigned by a
     range clause (for _, f = range fs) refuse now; both converted silently at 2dde99f010. Census before the cut, on the final predicate: std 5 targets 4 sites
     0 refused, client-go 0 sites, behavioral 16 sites 0 refused. Census of the reach, before the
     cut: std on 5 targets has 4 widened sites, all go/ast walkList, each reachable through Walk's v.Visit; client-go
     tools/cache has none. The cure, a view in golib in place of the copy, is queued after T38 as a design-first
     seat.
     2026-12-27 (C3): the slice of values. Run on linux-x64 beside go1.26.12 with the released 1.26.12.1: a callback between two
     reads, in a loop, through an interface, and over a defined number type read the old element; sort.Slice, a store, a closure
     and a goroutine that read later, and a spread are right. 1.26.11.1 does not build that program (CS0315).
     2026-12-27 (C3, issue 80): cured, the function takes a shape witness. Guard: row SlicesOfPointersToGenerics. A function over
     1,000 pointers takes 1.3 us and took 17.8; ast.Walk over 300 functions 0.94 ms and took 0.72 (linux-x64, Release JIT). -->

## <a id="a-maps-type-descriptor-read-from-its-first-fields-address-panics"></a>With the go.* 1.26.12.1 packages or earlier, a map's type descriptor, read from its first field's address, panics {#a-maps-type-descriptor-read-from-its-first-fields-address-panics}

For `t` an `internal/abi` type descriptor of a map, `(*abi.MapType)(unsafe.Pointer(&t.Size_))` panics with `invalid prefix
downcast`, where Go and `reflect.NewAt` over `&t.Size_` give `t`'s map descriptor. No Go source is known to take this address.

**Fixed in 1.26.12.2.** Take its `go.*` packages.

**Workaround on 1.26.12.1.** Convert `t` itself, `(*abi.MapType)(unsafe.Pointer(t))`.

Tracked in [#95](https://github.com/ritchiecarroll/go2cs/issues/95).
<!-- G's review of a465e253b9 (NIT 1, COORD ruling 2026-12-09): the projection arm is reachable from a descriptor's
     first-field address; the cast's walk takes only the chain-root re-view and the storage alias, and the package's
     projection is keyed on abi.Type, which NewAt reaches by stepping out first. Predicted and measured at a465e253b9
     (GolibTests filtered, Release and Debug 8/8): the cast panics, NewAt answers t.MapType(). Pinned by
     CastOutwardContainerTests until the cure (C3, issue 95, 2026-12-26), whose test is now
     ADescriptorsFirstFieldReadAsItsMapTypeIsTheDescriptorsMapType.
     2026-12-22, claude/g-array-pointer-identity: this entry also said that `(*FPair)(unsafe.Pointer(&p.A))`, FPair not
     starting with A's type, compares unequal to `(*FPair)(unsafe.Pointer(p))` and to NewAt's pointer. All three compare
     equal now (golib DerivedPlaces.cs); its test asserts that. -->

## <a id="a-map-with-interface-keys-that-holds-many-nan-keys-is-slow"></a>With the go.* 1.26.12.1 packages or earlier, a map with interface keys that holds many NaN keys is slow {#a-map-with-interface-keys-that-holds-many-nan-keys-is-slow}

A NaN key is equal to no other, so each `m[any(math.NaN())] = v` adds an entry, as in Go. In a map with interface keys all of
them have one hash value in the converted program, so each insert walks the earlier ones: 20,000 inserts took 1.1 seconds and
40,000 took 3.5, where Go takes milliseconds. A `map[float64]V` is fast. The same holds for a key that is a defined float
(`type F float64`), and for a struct or an array with a NaN in it.

**Fixed in 1.26.12.2.** Take its `go.*` packages.

**Workaround on 1.26.12.1.** Test the value with `math.IsNaN` before you store it, or key the map by `float64`.

Tracked in [#166](https://github.com/ritchiecarroll/go2cs/issues/166).
<!-- 2026-12-23 (C4, truth pass): Go's test/maplinear.go. The cause is the hash GoEqualityComparer gives a double in an
     interface, which is .NET's and the same for every NaN. Measured on linux/amd64 beside go run at 1.26.12.
     2026-12-26 (C3, issue 166): 18 kinds of key, 40,000 each, 4 to 44 ms now. Guards: behavioral row
     MapKeyUpdateAndHashPanic, NestedUnhashableKeyTests.NaNsInsideAKeyDoNotShareAHash. -->

## <a id="with-go2cs-126121-or-earlier-the-left-side-of-an-assignment-from-a-call-is-read-before-the-call"></a>With go2cs 1.26.12.1 or earlier, the left side of an assignment from a call is read before the call {#with-go2cs-126121-or-earlier-the-left-side-of-an-assignment-from-a-call-is-read-before-the-call}

**Symptom.** An assignment takes several results of one call, and the call changes a variable that the left side reads.
`p.a, p.b = f()` finds `p` before `f` runs, so where `f` replaces `p` the values go to the old one, and nothing reports it.
Go stores into the new one. It is the same for an index, a key or a slice that `f` replaces, as in `rows[i], ok = f()`.

**Cause.** Go's compiler runs the call first and reads the other operands after it. A C# tuple assignment reads the operands
of its left side first.

**Fixed in 1.26.12.2**: where the call can change something the left side reads, its results go into
variables first.

**Workaround on 1.26.12.1 or earlier.** Take the results into variables yourself: `a, b := f()`, then `p.a, p.b = a, b`.
<!-- 2026-12-26 (P5, claude/p5-jan-tuple-call-order): moved here from the list of "In a few statement forms, a variable read
     beside a call can see its value from before the call". Guard: behavioral row TupleTargetOrder, calls.go. -->

## <a id="a-func-result-stored-beside-the-index-it-uses-can-land-in-another-element"></a>With go2cs 1.26.12.1, a func result stored in one statement with the index it uses can land in another element {#a-func-result-stored-beside-the-index-it-uses-can-land-in-another-element}

**Symptom.** One statement stores the results of a call in an element of a slice and in the element's own index, and the
func value lands in the wrong element. With `type F func() int`, `f` a `[]F` and `fn` returning `(func() int, int)`,
`f[i], i = fn()` stores the func in the element the new `i` names. Go uses the old `i`. Nothing reports it. The same happens
to a map entry, `m[k], k = fn()`, and to a field through a pointer, `p.f, p = next(p)`, where the func lands in the next object.
go2cs 1.26.11.1 is right here.

It takes both of these:

- **The two func types differ.** The call returns a plain `func() int` and the element is of a defined type such as `F`, or
  the other way round. In a generic function, a value of a type parameter `S ~[]E` stored in an element of type `[]E`, or the
  other way round, does the same (go2cs 1.26.11.1 does not build that).
- **Another target of the statement changes the index or the pointer** that the element is found by. The usual
  `s.ctx, s.cancel = context.WithCancel(ctx)` is right. A call inside the target, `f[next()], n = fn()`, stores in the right
  element, but `next` runs after `fn`, where Go runs it first.

**Cause.** C# converts no element of a tuple from one delegate type to another. go2cs therefore takes the func into a temporary
and stores it, converted, after the rest of the statement, when `i` already has its new value.

**Fixed in 1.26.12.2.** A call inside a target runs before the call on the right side, as in Go.

**Workaround on 1.26.12.1.** Assign to variables first, and then store: `g, n := fn()`, then `f[i] = g` and `i = n`.

Tracked in [#62](https://github.com/ritchiecarroll/go2cs/issues/62).
<!-- 2026-12-26 (P5, J384): COORD's ruling 20261226T133344Z, an entry in 1.26.12.1 and the cure after it. Run beside go run at
     1.26.12 on linux/amd64, and by COORD on Windows: the slice, map and field forms differ, silently; the same three as Go
     with 1.26.11.1. The arm is visitAssignStmt.go's "A tuple element a call delivers as one func type" (b76806abac), and
     typeParamTupleElement beside it. The cure and its row TupleTargetOrder: claude/p5-day-tuple-target-order. -->

## <a id="a-nil-pointer-from-a-call-with-several-results-can-become-a-nil-any"></a>With go2cs 1.26.12.1 or earlier, a nil pointer from a call with several results can become a nil `any` {#a-nil-pointer-from-a-call-with-several-results-can-become-a-nil-any}

**Symptom.** A call returns several results, one of them a nil pointer, and an assignment stores it in a variable of type `any`.
Go keeps the pointer's type, so the `any` is not nil. In the converted program it is nil, and nothing reports it. With an `f`
that returns a nil `*T` and an error:

```go
var x any
var err error
x, err = f()
fmt.Println(x == nil) // Go: false; the converted program: true
fmt.Printf("%T\n", x) // Go: *main.T; the converted program: <nil>
```

A nil func does the same. So do a field, an element or a map entry of type `any`, the two-value forms `x, ok = m[k]` and
`x, ok = <-c`, and a loop that assigns an existing variable, `for _, x = range ps`. A pointer that is not nil is right. So are
`x = one()`, `return f()`, `use(f())` and `var x, e any = f()`. go2cs 1.26.11.1 does the same, and is wrong for the last two as
well.

A loop that assigns a pointer to an existing variable of another interface type, `for _, s = range ps` with `var s fmt.Stringer`,
does not build (`CS0266`).

**Cause.** go2cs gave a nil pointer its type where the pointer becomes an `any`, and did not do so for the results of a call that
one assignment stores together.

**Fixed in 1.26.12.2.**

**Workaround on 1.26.12.1 or earlier.** Take the result in a variable of its own type, and then assign: `p, err := f()`, then `x = p`.

Tracked in [#63](https://github.com/ritchiecarroll/go2cs/issues/63).
<!-- 2026-12-26 (P5, J388; COORD's yes 20261226T173834Z). Run beside go run at 1.26.12 on linux/amd64, with the packages of the
     release candidate and with 1.26.11.1: the forms named wrong, right and the workaround. The cure and its row NilIntoAnyTuples:
     claude/p5-jan-tuple-call-order. -->

## <a id="an-assignment-of-a-whole-array-and-one-of-its-elements"></a>With go2cs 1.26.12.1 or earlier, an assignment of a whole array or struct and of one of its own elements or fields, in one statement, keeps the whole value {#an-assignment-of-a-whole-array-and-one-of-its-elements}

In `a, a[0] = d, 10`, with `a` and `d` of type `[3]int`, Go assigns `a` first and then `a[0]`, so `a` starts with 10.
The converted program stored the element first and then the whole array over it, so the 10 was lost: with
`d := [3]int{7, 8, 9}`, `a` was `[7 8 9]` where Go has `[10 8 9]`. Nothing reported it. The same happened to

- an array of a defined type, a field or a row that is an array (`h.a, h.a[0] = d, 10`), and the values of a call
  (`a, a[0] = f()`);
- an array through a pointer to it, `*p, p[0] = d, 10`, whether the array's type is defined or not;
- a struct and one of its fields, `h, h.n = holder{}, 10`.

A related assignment stored into the wrong place: in `rows[i], n = f()`, where the rows are arrays and `f` changes the
package variable `i`, Go stores into the row that the new `i` names. The converted program stored into the old one.

A map stored together with one of its entries went wrong the other way: with `old := m` before it, `m, m["k"] = t, 10`
stores the 10 into the old map in Go. The converted program stored it into `t`.

Still so: in `a, p[0] = d, 10` with `p` a nil `*[3]int`, Go has stored `a` when the panic comes, and the converted
program has not ([its own entry](#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go)).

**Fixed in 1.26.12.2.** On an older release write two statements, `a = d` and then `a[0] = 10`, or
`r, n := f()` and then `rows[i] = r`. For a map, write the entry first: `m["k"], m = 10, t`. With the element first,
`a[0], a = 10, d`, the result was Go's.

Tracked in [#45](https://github.com/ritchiecarroll/go2cs/issues/45).
<!-- 2026-12-22, C1 claude/c1-func-type-folds; COORD's ruling of the same day: an entry and no cure, because the
     statement form that orders the stores costs readability in every tuple that assigns an array. The emission:
     `(var aᴛ1, a[0]) = (d.Clone(), 10); a.Assign(aᴛ1);`, the whole value's in-place store after the tuple. Each form
     here was run beside go1.26.12: ten forms, eight wrong, the element-first one and the two-statement one as Go.
     2026-12-26, cured by claude/p5-i2-whole-value-and-part: only a target that can overlap one stored after the tuple is
     moved behind it (src/go2cs/tupleTargetOverlap.go), so the other statements that assign an array read as before.
     2026-12-27: the map (J421) and the nil pointer (J422) were found by the reviewer of that branch. The map: 38 forms
     beside go1.26.12, 26 of the first 33 wrong before the cure, none after (earlierTargetStoresMap).
     Guard: behavioral row WholeValueAndItsParts. -->

## <a id="a-range-loop-or-a-select-that-stores-through-a-pointer-to-an-unnamed-struct-does-not-build"></a>With go2cs 1.26.12.1 or earlier, a range loop or a `select` that stores through a pointer to an unnamed struct does not build {#a-range-loop-or-a-select-that-stores-through-a-pointer-to-an-unnamed-struct-does-not-build}

**Symptom.** A range clause or a `select` receive stores into a field of a pointer to an unnamed struct, and the build stops with
`CS0131`, or `CS1510` for the `select`:

```go
h := &struct{ k, v int }{}
for h.k, h.v = range xs { // CS0131
}
select {
case h.k = <-ch: // CS1510
}
```

A pointer to a named struct builds, and so does the assignment `h.k, h.v = 1, 2`.

**Cause.** go2cs wrote the field in the form that reads it, `(~h).k`, which is a copy, where a store needs `h.Value.k`.

**Fixed in 1.26.12.2.** On an older release, name the struct type, or take the value in a variable first:
`for k, v := range xs { h.k, h.v = k, v }`.
<!-- 2026-12-26 (P5, J394, found by the reviewer of claude/p5-jan-tuple-call-order). The select form was found with the cure.
     Built with 1.26.11.1 and with master 41428c7ddc's converter. Guard: behavioral row UnnamedStructTargets. -->

## <a id="address-through-a-nil-embedded-pointer"></a>With go2cs 1.26.12.2 or earlier, taking an address through a nil embedded pointer panics at the first use {#address-through-a-nil-embedded-pointer}

For `type handler struct{ session }` with `type session struct{ *conn }`, and `h` a variable whose `conn` is nil, Go
panics where the address of a promoted field is taken: at `p := &h.n`, or at the method value `f := h.hits.Add`. The
converted program went on, and panicked with the same text when `p` or `f` was first used. If it was never used, nothing
happened. A pointer, `h := &handler{}`, did the same.

**Fixed in the release after 1.26.12.2**: the program panics where the address is taken. On an older release check the
embedded pointer for nil before taking the address.

Tracked in [#55](https://github.com/ritchiecarroll/go2cs/issues/55).
<!-- 2026-12-22 (lane R, from the account A reviewer's read of claude/r-promoted-field-address, COORD 20261222T072516Z):
     older than that seat. A variable's box binds the accessor lazily, `Ꮡ(h).of(handler.Ꮡn)`.
     2026-12-26, cured by claude/p5-i12-i43-nil-dereference: the box of an embedded nil pointer refuses a field's address
     (src/core/golib/ж.Views.cs). Guard: behavioral row NilEmbeddedPointerAddress. -->

## <a id="a-method-value-of-a-nil-interface-that-is-never-used-does-not-panic"></a>With go2cs 1.26.12.2 or earlier, a method value taken from a nil interface and never used does not panic {#a-method-value-of-a-nil-interface-that-is-never-used-does-not-panic}

**Symptom.** In Go, taking a method value from a nil interface panics where the value is taken. A converted program,
built Release, does not panic there when nothing reads the value afterwards:

```go
type Speaker interface{ Speak() }

func main() {
	defer func() { fmt.Println("panic:", recover() != nil) }()
	var s Speaker
	f := s.Speak // Go panics here
	_ = f
	fmt.Println("no panic at the bind")
}
```

Go prints `panic: true`. The converted program prints:

```
no panic at the bind
panic: false
```

The same holds for an interface in a struct field, `f := w.sp.Speak`, and for an embedded interface named by its
field, `f := z.Speaker.Speak`. Where the program reads the value, the panic comes where Go's does: a call, a
comparison with nil, a store, a return, an argument, a `defer`, and a use on a path that the run does not take.
`_ = s.Speak`, without the local, panics as in Go; in go2cs 1.26.11.1 it did not. In every other form 1.26.11.1 is
the same. A Debug build panics as Go does.

**Cause.** The statement converts to `var f = s.Speak;`, a C# delegate over the interface value. The check for a nil
interface is part of making the delegate, and an optimized build drops a delegate that nothing reads.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Where the program relies on the panic, test the interface before the method value is taken:

```go
if s == nil {
	panic("nil Speaker")
}
f := s.Speak
```

Tracked in [#206](https://github.com/ritchiecarroll/go2cs/issues/206).
<!-- 2026-12-27 (P3, J427, COORD 20261227T030321Z; found reading P5's claude/p5-jan-embedded-iface for the next release).
     Run on linux/amd64 with the converter of 591e2f7899 and the published 1.26.12.1 packages, and with the published
     1.26.11.1, beside go1.26.12, Release, three runs each. The program above prints the two lines on both. A 12-line
     program around it: bound and never used, for a variable and for a struct field, are the two lines that differ
     from Go on 1.26.12.1; the value used on a path not taken, compared with nil and discarded as `_ = s.Speak` panic
     with Go's run-time error; 1.26.11.1 differs in the discarded line too. A 21-line program has the other uses (in
     a slice, in a package variable, returned, passed on, called, deferred, the embedded interface by its field):
     three lines differ on 1.26.12.1, each one bound and never used. The workaround was run for the variable and for
     the field, nil and set, on both releases. The 12-line program built Debug on the 1.26.12.1 packages prints Go's
     12 lines. Not measured: Native AOT, other platforms. -->
<!-- 2026-12-27 (C4, claude/c4-fix-nil-interface-method-value; issue 206): the receiver takes builtin.nonnil where no statement after
     the store surely reads the variable (droppedMethodValues.go; TestDroppedMethodValues). Row NilInterfaceMethodValue. -->

## <a id="a-method-value-through-a-nil-embedded-interface-panics-late"></a>With go2cs 1.26.12.2 or earlier, a method value promoted from a nil embedded interface panics at the call, not where it is taken {#a-method-value-through-a-nil-embedded-interface-panics-late}

**Symptom.** A struct embeds an interface, and the interface is nil. In Go, taking the value of a method that the
struct has from that interface panics where the value is taken. The converted program takes the value, which is not
nil, and panics only if the value is called:

```go
type Speaker interface{ Speak() string }

type S struct{ Speaker }

var keep func() string

func main() {
	defer func() { fmt.Println("panic:", recover() != nil) }()
	var s S
	keep = s.Speak // Go panics here
	fmt.Println("no panic at the bind", keep != nil)
}
```

Go prints `panic: true`. The converted program prints:

```
no panic at the bind true
panic: false
```

The struct can be the program's own or another package's, and the interface exported or not. Through a pointer to
the struct, `ps.Speak`, the panic comes where Go's does, unless the struct is another package's and the interface is
unexported there. In go2cs 1.26.11.1 the forms by value are the same, and the forms through a pointer do not build
(CS1061).

**Cause.** `s.Speak` binds the method that go2cs generates on the struct to pass the call on to the embedded
interface. That method reads the interface when it runs, so nothing reads it where the value is taken.

Fixed on master after go2cs 1.26.12.2, in the converter and the packages: convert the module again, with both.

**Workaround on 1.26.12.2 or earlier.** Where the program can name the embedded field, take the method value through it:

```go
keep = s.Speaker.Speak
```

Where the interface is unexported in another package, test the field before the method value is taken, with a method
of that package or with `reflect`:

```go
// in the package that declares Handle
func (h Handle) Set() bool { return h.decoder != nil }
```

```go
if !h.Set() { // or: reflect.ValueOf(h).Field(0).IsNil()
	panic("no decoder")
}
keep = h.Decode
```

Tracked in [#207](https://github.com/ritchiecarroll/go2cs/issues/207).
<!-- 2026-12-27 (P3, J428, COORD 20261227T030321Z; found with J427). Run on linux/amd64 with the converter of
     591e2f7899 and the published 1.26.12.1 packages, and with the published 1.26.11.1, beside go1.26.12, Release,
     three runs each. The program above prints the two lines on both. A 23-line program on 1.26.12.1: the method
     value by value of the program's own struct, of another package's struct with an exported interface and of one
     with an unexported interface does not panic, and neither does the last of these through a pointer; the own
     struct and the exported interface through a pointer panic as in Go; a value that is bound and then called
     prints its line and panics at the call. The workarounds (by the field for the own struct and the exported
     interface, by value and by pointer; a method of the package; reflect) give Go's lines, nil and set. On
     1.26.11.1 that program stops at four CS1061, one for each method value through a pointer; without those lines
     it differs from Go by value as 1.26.12.1 does, and the workarounds give Go's lines. Not measured: Native AOT,
     other platforms. -->
<!-- 2026-12-27 (C4, claude/c4-fix-nil-interface-method-value; issue 207): the method group binds over the interface itself, walked from
     the struct (promotedInterfacePath); below a field that another package hides golib reads it (builtin.nonnilEmbed). Row
     NilInterfaceMethodValue. Native AOT not run. -->

## <a id="a-method-promoted-behind-another-packages-hidden-fields-beside-a-deeper-local-one-is-refused"></a>With go2cs 1.26.12.2 or earlier, a method that another package's struct has from an interface it embeds is not ranked {#a-method-promoted-behind-another-packages-hidden-fields-beside-a-deeper-local-one-is-refused}

**Symptom.** Package `lib` has `type held struct{ Decoder }` and `type Held struct{ held }`, so `Held` has the method
`Decode` from an interface behind the unexported embed `held`. Your struct embeds `lib.Held` beside an embed that has its
own `Decode` two or more fields further down: `type S struct{ lib.Held; N }`. A conversion of S to an interface with that
method (`var d lib.Decoder = s`, by value or by pointer) does not build: go2cs-gen reports error GO2CS0003 at S's
implementation record and names the method. Where the program only asserts the interface from an `any`, the assertion can
fail or reach the deeper method.

The embed need not be unexported. With `type Open struct{ Decoder }` in `lib`, `type S struct{ lib.Open; N }` is refused the
same way, and so is `struct{ *lib.Open; N }`; a generic function's call, `show(s)` over `func show[T lib.Decoder](x T)`, needs
the same conversion. Over a type of your own that is defined as that struct, `type F lib.Open` and `struct{ F; N }`, the build
stops with CS0121 instead. go2cs 1.26.12.1 refuses the same. In these the assertion from an `any` is right.

**Cause.** go2cs-gen writes the interface's forward for S, and does not know how deep the method of `Held` or `Open` sits: an
interface's method carries no depth, and a field between them can be internal to `lib`'s assembly. So it refuses the record. A
method that a struct declares carries its depth, and is ranked as in Go.

Fixed on master after go2cs 1.26.12.2: the converter writes the struct a forwarder for the method that Go selects, with its depth,
and go2cs-gen calls it, or a method that S declares itself. Convert the module again, with the new packages.

**Workaround on 1.26.12.2 or earlier.** Convert by an assertion, `var d lib.Decoder = any(s).(lib.Decoder)`. Or embed the package's struct through one
of your own that declares the method: `type held struct{ lib.Held }` with
`func (h held) Decode() string { return h.Held.Decode() }`, and `type S struct{ held; N }`. Declaring the method on S itself,
as the error message advises, does not help: the record is refused all the same.

<!-- 2026-12-23 (C4, truth pass): the refusals of declared methods are cured (claude/c4-promoted-depth-foreign, row
     PromotedForeignDepth): `struct{ lib.Far; M }` beside a deeper local method, `struct{ lib.Far; lib.Far2 }`, and one of
     them a field further down now convert and call Go's choice. The refusal is pinned by GenTests
     ForeignHiddenDepthRankTests. Measured on linux/amd64 beside go run at 1.26.12. -->
<!-- 2026-12-27 (C4, claude/c4-ki-148; found by A's reviewer, COORD): the exported embed. Six structs, each converted by value, by
     pointer and through a constraint, beside go run at 1.26.12, linux/amd64, with the published 1.26.12.1 and with a converter of
     January's: lib.Open by value and by pointer, an unexported embed and one beside a deeper interface are refused, a type
     defined over lib.Open stops with CS0121, and one whose own method is nearer is not refused. By assertion alone all twelve
     values are Go's. The entry's workaround until now, the method on S, was tried too, on lib.Held and lib.Open: refused. The two
     above print Go's answers with 1.26.12.1. -->
<!-- 2026-12-27 (C4, claude/c4-fix-unranked-promotion; issue 148): row PromotedInterfaceDepth; GenTests ForeignHiddenDepthRankTests
     (AStructThatHoldsTheMemberItselfIsNotRefused). A struct without the converter's forwarder, converted by 1.26.12.1, stays refused. -->

## <a id="a-pointer-for-two-constraints-of-one-name-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a pointer used for two constraints of one name, from two packages, does not build {#a-pointer-for-two-constraints-of-one-name-does-not-build}

**Symptom.** One package calls two generic functions with the same pointer type, and their constraints are interfaces of one
name from two packages, whatever the packages are called:

```go
func one[T api.Object](t T) string  { return t.Namea() }
func two[T meta.Object](t T) string { return t.Nameb() }

one(i) // i is an *item
two(i)
```

Go builds it. The converted project does not build: CS0102, "already contains a definition for 'itemжObjectᴾ'", with CS0111
and CS0579 beside it. The functions may be another package's. A value type is right, and so is a pointer where the function
takes the constraint through a slice or a func type.

**Cause.** The class that carries the pointer into such a function is named from the pointer's type and the interface's name,
without the interface's package, so the two constraints share one class.

Fixed on master after go2cs 1.26.12.2, in the converter and the packages: convert the module again with both.

**Workaround on 1.26.12.2 or earlier.** Where the function is yours, declare one of the constraints under a name of its own,
`type metaObject interface{ meta.Object }`, and constrain the function with it.

<!-- 2026-12-27 (C4): found beside issue 117 with one program of the shape above, on linux/amd64 beside go run at 1.26.12: fails with the
     published 1.26.12.1 and with January's converter; the workaround and the value type print Go's answers with both. The name is
     nonSelfConstraintProxyFor's (nonSelfConstraintProxy.go) and EmitConstraintProxy's (ImplementGenerator.cs). -->
<!-- 2026-12-27 (C4, claude/c4-fix-proxies-of-one-name; J487): the name takes the package where two pairs of a package would meet
     (proxyNameCollisions.go), and the record gives it to go2cs-gen (ProxyName). Two packages' types of one name under one constraint
     are the same case. Row PointerUnderConstraintsOfOneName. -->

## <a id="generic-functions-constrained-by-two-interfaces-of-one-name-do-not-build"></a>With go2cs 1.26.12.2 or earlier, generic functions constrained by two interfaces of one name, from two packages of one name, do not build {#generic-functions-constrained-by-two-interfaces-of-one-name-do-not-build}

**Symptom.** One package has two generic functions, one constrained by `Object` of `example/a/api` and one by `Object`
of `example/b/api`, and each takes a generic func type of the same constraint, as in
`func kindOf[T aapi.Object](list la.ListFunc[T]) string`. Go builds it. The converted project does not build: the
compiler reports, for the second function, that a type `itemжapiꓸObjectΔshape` or `apiꓸObjectΔshape` lacks a method. For a pointer the conversion can stop first, with error `GO2CS2013`.

**Cause.** The helper types that stand for a constraint of another package are named from that package's name and the
interface's name, not from its import path, so the two constraints share one name and only the first is declared.

Fixed on master after go2cs 1.26.12.2, in the converter: convert the module again.

**Workaround on 1.26.12.2 or earlier.** Declare the second constraint in the converting package, `type bObject interface{ bapi.Object }`, and
constrain the function with it, or move one of the two functions to a package of its own.

<!-- 2026-12-22 (C2, COORD 20261220T193306Z item 4: loud, older, a KnownIssues line now and the cure post-.5). A measured
     CS0535 x4 with both carriers in one test package. The recursive conversion reproduces it with the carriers in a
     main package: package_info.cs declares apiꓸObjectΔshape once, with a/api's method alone. -->
<!-- 2026-12-27 (C4, claude/c4-fix-two-constraints-of-one-name; issue 117): where the package imports two packages of one name that
     both declare the type, the import path stands for the package (shapeWitnessElemName). Row TwoConstraintsOfOneName. -->

## <a id="a-nil-pointer-dereference-whose-value-is-not-used-does-not-panic"></a>With go2cs 1.26.12.2 or earlier, a nil pointer dereference whose value is not used does not panic {#a-nil-pointer-dereference-whose-value-is-not-used-does-not-panic}

**Symptom.** Go panics wherever a nil pointer is dereferenced, also where the program does nothing with the value. The
converted program did not panic in the cases below, and nothing reported it. A dereference whose value the program
uses panicked as in Go, with Go's text, except in
[the next entry](#a-nil-pointer-to-a-value-that-may-be-nil-is-read-and-written).

A read that is thrown away: `_ = *p`, `_ = p.v`, or `x := p.v` with `_ = x`, where `p` is a parameter or a method's
receiver. Go programs write this as a nil check ahead of a side effect, and `net/http` does so in `Client.do`:

```go
func (n *node) set(v int) {
	_ = *n // panic early if n is nil
	steps++
	n.v = v
}
```

With a nil `n`, Go panics before `steps++`. The converted program added one to `steps` and panicked at `n.v = v`.

The same was lost for the read in `switch n.v { }` with no cases, but only in optimized code: in a native AOT program, in
a Release program once the function had run often, or with `DOTNET_TieredCompilation=0`. A Debug build panicked as in Go.

The address of a field that is never used: `x := &p.w` with `_ = x`, where `p` is nil and reached the function as the
word `nil`: `f(nil)`, `f((*node)(nil))`, a field set in a struct literal (`holder{p: nil}`), or a variable set from a
conversion (`r := PT(nil)`). It was the same for `&p.in.v`, `&p.a` and a method value of a field, `p.in.bump`. Where the
address was used, the program panicked at its first load or store, after the statements in between.

**Fixed in the release after 1.26.12.2.** On an older release write the check out, `if n == nil { panic("nil node") }`,
ahead of the side effect or of the address. Or use the value that is read, `sink = n.v` for a package variable `sink`.

Tracked in [#86](https://github.com/ritchiecarroll/go2cs/issues/86).
<!-- 2026-12-25 (P3, claude/p3-ki-j300; COORD 20261225T102905Z; the cure is J302, January). Found by the short look at
     the final packages, from one line of a program of mine that 1.26.11.1 had right (the generic form). Run on
     linux/amd64, Release, three runs each beside go1.26.12, with the converters of 90b6bccf64 and of 79df89493f and
     packages 1.26.12.1-ci.51720193366, and with the converter and packages of 1.26.11.1; the method, the function,
     the two checks and the two addresses also in a Debug build. The reads: a receiver and a parameter, `_ = *p`,
     `_ = p.v`, a local that is blanked, a nested field, a slice field and a pointer field, which do not panic; an
     array element, a read that is returned, compared or stored, and the same lines on a local variable, which panic
     as in Go. The addresses: the forms named above, a nested field, an inner struct, an array field and a method
     value of a field, which do not panic; the others named above, which do. A load, and a store, through such an
     address panic with Go's text after the statements in between; `x != nil` is true. Both workarounds for the
     method, the written check for the address and for the generic form, and a load through the address equal Go on
     all three. The emission is `_ = n;` with `this ref node n`, and `var x = p.Ꮡw;`; 1.26.11.1 wrote the generic
     body as `Ꮡ((p)).Ꮡw`. The word nil is the NilBox instance (src/core/golib/ж.cs, the implicit operator from
     NilType). Go's line: net/http client.go, "panic early if c is nil"; the converted client.cs has `_ = c;`
     there.
     2026-12-26, cured by claude/p5-i12-i43-nil-dereference: the read is written with its check, `_ = builtin.nonnil(ref n);`
     (src/go2cs/discardedDereference.go), and the box of a nil pointer refuses a field's address
     (src/core/golib/ж.Views.cs). Guard: behavioral row NilDereferenceOfUnusedValue. -->

## <a id="append-of-a-defined-slice-of-unnamed-structs-does-not-build"></a>With go2cs 1.26.12.2 or earlier, spreading a defined slice of unnamed structs into `append` or a variadic function does not build {#append-of-a-defined-slice-of-unnamed-structs-does-not-build}

**Symptom.** With `type Rows []struct{ F int }`, `x = append(x, x...)` does not build: CS1061, "'Rows' does not contain a definition
for 'F'", in a generated file. The same holds for a slice of pointers to an unnamed struct, and for `sum(x...)` with
`func sum(rows ...struct{ F int })`.

**Fixed in the release after 1.26.12.2.**

**Workaround on 1.26.12.2 or earlier.** Give the element a name, `type Row struct{ F int }` and `type Rows []Row`, or append in a loop.
<!-- 2026-12-27 (C1, claude/c1-jan-spread-defined-slice): found by random programs on 2026-12-25, in no entry before. Run beside go run at
     1.26.12 on linux/amd64: CS1061 with 1.26.12.1, and with 1.26.11.1. The converter recorded a conversion from the slice type to the
     element's type. Guard: behavioral row AppendSpreadDefinedSlice. -->

## <a id="comparing-with-the-zero-value-of-an-array-of-a-type-parameter-is-false"></a>With go2cs 1.26.12.2 or earlier, comparing with the zero value of an array of a type parameter is false in silence {#comparing-with-the-zero-value-of-an-array-of-a-type-parameter-is-false}

**Symptom.** A generic type or function asks whether a value is the zero value, and its type argument is an unnamed array. The
answer is `false` where Go says `true`, with no message:

```go
type Option[T comparable] struct{ V T; OK bool }

func (h Holder[T]) Empty() bool { return h.o == Option[T]{} } // false for Holder[[2]int]
func (h Holder[T]) Clear() bool { return h.a == [2]T{} }      // the same
```

So do `v == A{}` with `[A ~[2]T]`, a defined array type `pair[T]{}`, `var z [2]T; a == z`, `case A{}:` in a `switch`, `!=`, which
is `true`, and the comparison in a function that gets the empty value as an argument. A type argument that is a defined array type
(`type P [2]int`) or a struct that holds an array is right. With 1.26.12.1 or earlier `v == A{}` is false for any type argument, since
`A{}` itself was empty ([there](#a-composite-literal-of-a-type-parameter-array-does-not-build)).

**Cause.** C# spells every Go `[N]E` as the one `array<E>`, so generic code builds the zero value with length 0, and an array of
length 0 was not equal to one of length 2.

**Fixed in the release after 1.26.12.2.** The empty side of a comparison is the zero value, whose length the other side has. Take
that release's `go.*` packages; nothing has to be converted again.

**Workaround on 1.26.12.2 or earlier.** Name the array type, or compare with a zero value that the caller passes.

**What stays.** A map does not find such a zero value as a key (`m[[2]T{}]`), and `var z T` in a method panics by name, as
[above](#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array).
<!-- 2026-12-27 (C1, claude/c1-empty-array-literal-refusal): found while looking for a refusal of A{} that stops no program that is
     right. Run beside go run at 1.26.12 on linux/amd64 with 1.26.12.1 and at b097a82c07. The cure is in golib's array equality
     (array.cs, Equals(array<T>)). In an interface the lengths belong to the dynamic types and are compared as before. Guard:
     behavioral row ArrayZeroComparison; GolibTests ArrayUnsizedZeroEqualityTests. Called J470 in the fleet's mail. -->

## <a id="with-go2cs-126122-or-earlier-values-of-a-struct-type-made-by-reflect-structof-share-its-array-fields"></a>With go2cs 1.26.12.2 or earlier, values of a struct type made by `reflect.StructOf` share its array fields {#with-go2cs-126122-or-earlier-values-of-a-struct-type-made-by-reflect-structof-share-its-array-fields}

**Symptom.** A struct type is built at run time with an array as a field, such as a `[16]byte` for a UUID. A copy of a value of
that type shares the array with the original, with no message:

```go
id := reflect.StructField{Name: "ID", Type: reflect.TypeFor[[16]byte]()}
st := reflect.StructOf([]reflect.StructField{id})
n, m := reflect.New(st).Elem(), reflect.New(st).Elem()
n.Field(0).Index(0).SetUint(1)
m.Set(n)
n.Field(0).Index(0).SetUint(2) // m has 2 as well; in Go it keeps 1
```

It is so for `Set`, for `Interface()` and for `reflect.Append`. A program that fills one value again and again and collects
`row.Interface()` gets the last array in every row. Where a field is a struct of your own that holds an array, `Index` on that
array panics with `reflect: array index out of range` in a new value. With 1.26.11.1 the first form panics too. The struct
types that your program declares, slices as fields, and `reflect.ArrayOf` are right.

**Cause.** An array in a C# struct is a small struct over storage of its own. For the struct types of a program go2cs writes the
copy that Go makes, and the type that `reflect.StructOf` built had none.

**Fixed in the release after 1.26.12.2.**

**Workaround on 1.26.12.2 or earlier.** Make a new value for each copy, `m := reflect.New(st).Elem()`, and copy it field by field:
`for i := range n.NumField() { m.Field(i).Set(n.Field(i)) }`. Where you know the fields, declare the struct type.

Tracked in [#183](https://github.com/ritchiecarroll/go2cs/issues/183).
<!-- 2026-12-27 (C3, J440). Run on linux-x64 beside go1.26.12 with the released converters and packages of 1.26.12.1 and 1.26.11.1; the
     workaround and a declared type equal Go with 1.26.12.1. Setting the whole array before each Interface() does not help.
     2026-12-27 (C3): cured. GoStructSynthesis emits IGoValueClone, IGoValueAssign and IGoZeroConstructed for a minted struct that
     holds an array, by go2cs-gen's rule. Guard: row ReflectStructOfArrays. -->

## <a id="with-go2cs-126122-or-earlier-a-finalizer-that-sets-itself-again-ends-the-program"></a>With go2cs 1.26.12.2 or earlier, a finalizer that sets itself again ends the program {#with-go2cs-126122-or-earlier-a-finalizer-that-sets-itself-again-ends-the-program}

**Symptom.** The program ends with `fatal error: runtime.SetFinalizer: finalizer already set` and exit code 2, after its first
garbage collection, where a finalizer sets a finalizer on its own object again:

```go
func (t *tick) ran() {
	t.count.Add(1)
	runtime.SetFinalizer(t, (*tick).ran)
}
```

Go programs do this to be told of every collection. The memory tuners of `github.com/bytedance/gopkg` (`util/gctuner`) and of
TiDB (`pkg/util/gctuner`) hold this code. No `recover` catches the error.

**Cause.** Go forgets an object's finalizer when it runs it. go2cs kept it on record, and took the new one for a second.

**Fixed in the release after 1.26.12.2.**

**Workaround on 1.26.12.2 or earlier.** Clear it first: `runtime.SetFinalizer(t, nil)` on the line before.

Tracked in [#181](https://github.com/ritchiecarroll/go2cs/issues/181).
<!-- 2026-12-27 (C3, J437). The same with go2cs 1.26.11.1 and 1.26.12.1, run on linux-x64 beside go1.26.12 with the released converters
     and packages; the workaround equals Go with both. s_finalizerRegistry in src/core/runtime/mfinal.cs keeps the entry after
     GoFinalizerSentinel ran. The two tuners were read, not run.
     2026-12-27 (C3): cured, the sentinel ends the registration before it hands the finalizer on (ForgetFinalizer). Guard: row
     FinalizerSetsItselfAgain. -->

## <a id="with-go2cs-126122-or-earlier-a-finalizer-can-run-while-a-slice-of-its-objects-array-is-in-use"></a>With go2cs 1.26.12.2 or earlier, a finalizer can run while a slice of its object's array is still in use {#with-go2cs-126122-or-earlier-a-finalizer-can-run-while-a-slice-of-its-objects-array-is-in-use}

**Symptom.** An object has an array as a field and a finalizer. The program keeps only a slice of that array, or a pointer to
one of its elements. In Go either keeps the whole object. In the converted program a garbage collection can take the object
for dead and run its finalizer, with no message:

```go
type buf struct {
	data [64]byte
	name string
}

b := &buf{}
runtime.SetFinalizer(b, func(b *buf) { clear(b.data[:]) })
return b.data[:6] // zeros after a collection
```

A function given to `runtime.AddCleanup` can run too early in the same way, and a `weak.Pointer` to the object can give nil.
A pointer to a field, `&b.name` or `&b.data`, does keep the object. An object with neither a finalizer, a cleanup nor a weak
pointer is not affected.

**Cause.** An array field has memory of its own in C#, and the slice held that memory, not the object around it.

**Fixed in the release after 1.26.12.2.** Two rare forms are left. One is a generic struct with an array of `T`, such as `vals [6]T`, where `T` is
an array itself. An element that nothing was stored in before `SetFinalizer` does not keep the object. And where a cleanup is put on a few elements
of a slice whose elements hold more than 8,192 arrays, a slice of an array far behind them does not keep it. The workaround holds
in both.

**Workaround on 1.26.12.2 or earlier.** Keep the object beside the slice, as in `struct { owner *buf; b []byte }`, or call `runtime.KeepAlive(b)` after
the last use of the slice.

Tracked in [#182](https://github.com/ritchiecarroll/go2cs/issues/182).
<!-- 2026-12-27 (C3, J438). The same with go2cs 1.26.11.1 and 1.26.12.1, run on linux-x64 beside go1.26.12 with the released converters
     and packages: the finalizer over the slice, and weak.Pointer over a slice, an element and an element of a nested struct.
     AddCleanup was seen on master's code in a list whose last node was held by an element: 10 calls, Go 9. Both
     workarounds equal Go with 1.26.12.1.
     2026-12-27 (C3): cured. SetFinalizer, AddCleanup and weak.Make tie the storage of each array in the object to it (ArrayOwners.cs).
     The form left has no storage before its first store, and nothing says its length: `new(gen[[64]byte])`, run. Guard: row
     ArraySliceKeepsItsObject. -->

## <a id="go-with-another-packages-pointer-method-on-a-field-or-an-embed-can-fail-to-build"></a>With go2cs 1.26.12.2 or earlier, `go` with another package's pointer method, on a field or an embedded struct, can fail to build {#go-with-another-packages-pointer-method-on-a-field-or-an-embed-can-fail-to-build}

**Symptom.** A `go` statement called a pointer method of another package's struct, and the struct was a field of your own
struct, or embedded in it by value. The conversion passed and the build stopped with GO2CS0010, "lands on a goǃ call whose
goroutine function cannot be read as returning a value or not here":

```go
// package lib: type Pump struct{ N int }, with the method func (p *Pump) Stop() { p.N++ }

type Station struct{ P lib.Pump }
type Line struct{ lib.Pump }

func run(s *Station, l *Line) {
    go s.P.Stop() // GO2CS0010
    go l.Stop()   // GO2CS0010
}
```

It was the same for a local, a parameter or a package variable in place of the pointer, for a field of a field, for an
element of an array field, with arguments, and for `p := &s.P; go p.Stop()`. It took a method that go2cs can prove does not
recurse, as most short methods are. A method that returns a value could stop the build too, but not every one did: with a
field `n atomic.Int64`, `go s.n.Add(1)` and `go s.n.Load()` did, and `go s.n.Swap(3)` did not. Where your own package had a
method of the same name, the build could stop with other words, or with `CS9177` in a generated file.

**Workaround.** Put the call in a function literal, and give it the arguments that must be read now:

```go
go func() { s.P.Stop() }()
go func(n int) { s.P.StopAfter(n) }(n)
```

**Fixed in the release after 1.26.12.2.** The converter records whether the method returns a value, which the generator
cannot read there. Convert again with that release.

Tracked in [#138](https://github.com/ritchiecarroll/go2cs/issues/138).
<!-- Issue 138, J364 (C2, claude/c2-i95-go-foreign-method, 2026-12-27; found by P6, COORD 20261225T234514Z). 35 spellings were
     read on linux/amd64 with the converter of 8ac818ac80 and with 1.26.11.1, the same lines red in both: h.P.Stop() for h a
     pointer, a pointer receiver, a local, a parameter and a package variable; StopN(5); h.O.In.Stop(); h.I.P.Stop() with I an
     unnamed struct; h.A[i].Stop(); an embed by value, h.Stop() and h.Pump.Stop(); (*lib.Pump).Stop(&h.P); p := &h.P;
     go p.Stop(). BoundedGoroutineInterceptorGenerator reads the method group `h.ᏑP.Stop` in a compilation without the field's
     box property, which a sibling generator adds. The cure: the fifth argument of GoBoundedGoroutine, written for every
     method of another package. Guards: the row GoForeignMethodThroughField, and GenTests
     AMethodOfAnotherPackageIsInterceptedByWhatItsRecordSays. -->

## <a id="a-type-named-like-a-c-keyword-below-an-embedded-pointer-does-not-build-in-an-interface"></a>With go2cs 1.26.12.2 or earlier, a type named like a C# keyword, embedded below an embedded pointer, does not build in an interface {#a-type-named-like-a-c-keyword-below-an-embedded-pointer-does-not-build-in-an-interface}

**Symptom.** The build stopped with CS1003, CS0117, CS0119 or CS1929 in a generated file, where a struct embedded a pointer to
a struct, that one embedded a type whose name is a C# keyword, and the first was used as an interface:

```go
type in struct{ n int }

var last *in

func (i *in) Name() string { last = i; return "in" }

type mid struct{ in }
type outer struct{ *mid }

var n interface{ Name() string } = outer{&mid{}}
```

It took a method that keeps its pointer receiver, as `Name` does here. The names are those of C#, such as `in`, `out`, `is`,
`event`, `object`, `params`, `base`, `lock`, `ref` and `fixed`. An embedded pointer to a struct with such a name, with another
one below it, did not build either, nor did one to an alias with such a name of another package's type.

**Workaround.** Give the type another name (`inner` for `in`).

**Fixed in the release after 1.26.12.2.** Convert again with that release.
<!-- J392 (C2, claude/c2-j392-keyword-embed, 2026-12-27; found by P6, COORD 20261226T195814Z). C# writes such a name with an @ in
     a declaration, and Roslyn's symbols give it without. ImplementGenerator wrote the @ behind the box prefix (`mid.Ꮡ@in`),
     and looked for the symbol of an embed by the name with the @. Run on linux/amd64 with 1.26.12.1: red, and the same program
     with the names `inn` and `evt` equal to Go's. Guards: the row EmbedKeywordFieldName, and GenTests
     AnAliasNamedLikeAKeywordIsFoundToo. -->

## <a id="a-test-package-that-converts-the-packages-struct-to-its-own-may-not-build"></a>With go2cs 1.26.12.2 or earlier, a `_test` package that converts one of the package's structs to its own struct may not build {#a-test-package-that-converts-the-packages-struct-to-its-own-may-not-build}

**Symptom.** With `-tests`, the test project of a package did not build. The package's tests were in a `_test` package that
converted between a struct of the package under test and a struct of its own, such as `m := mine(chk.Named{N: "x"})` or
`chk.Named(m)`. The error was `CS0246` in a generated file, naming the package's struct, or `CS0555` where the two structs had one
name. A conversion between two structs of the package under test, `chk.Twin(chk.Named{})`, stopped it with `CS0103`, and
so did, with `CS0246`, a literal of a struct of the package under test whose field has an unnamed struct type,
`chk.Lit{V: struct{ X int }{3}}` (`'Lit_V' could not be found`).

**Cause.** It took a suite whose test project compiles the package's own source files too. The test project then has two package
classes, and the C# conversion operator named the package's struct without its class.

**Workaround.** Copy the fields: `m := mine{N: v.N}`. For an unnamed struct field, declare the variable and set the field after:
`var x chk.Lit`, `x.V.X = 3`.

**Fixed in the release after 1.26.12.2.** Convert again with that release.
<!-- Issue 118 (C2, claude/c2-i75-test-package-conversion, 2026-12-27); first written 2026-12-22 (C2) at f2016d7b96.
     ImplicitConvGenerator told a type of another package by its assembly, and a recompiled external suite holds chk_package and
     chk_test_package in one. NameInHost names a type through its class where that is not the host's, as it did for C types; a
     host is declared in its own class; and the key that drops a repeated record carries the class. The converter called the function
     go2cs-gen writes for two foreign structs, which it does not write for two types of one assembly. Run on linux/amd64: a
     module with 11 tests over structs of one, two and nested fields, the same name on both sides, generic, func, slice and map
     types, and a third package's struct: does not build at 77a69fd688, 11 of 11 with the cure. Guards: GenTests
     RecompiledSuiteConversionTests, and TestARecompiledSuiteConvertsThePackagesStructsByACast. The unnamed struct field is J441
     (claude/c2-j441-lifted-type-in-recompiled-suite): the C# type lies in the package's class, and the external suite now names it in
     full (recompiledClassQualifier); TestARecompiledSuiteNamesThePackagesUnnamedTypesInFull. -->

## <a id="address-of-a-field-behind-an-embedded-pointer-in-an-array-element"></a>With go2cs 1.26.12.2 or earlier, the address of a field behind an embedded pointer, in an element of a local array, does not build {#address-of-a-field-behind-an-embedded-pointer-in-an-array-element}

**Symptom.** For `type Base struct{ n int }`, `type Mid struct{ *Base }`, `type Item struct{ mid Mid }` and a local variable
`r` of type `[2]Item`, the converted code of `p := &r[1].mid.n` did not compile:
`error CS0103: The name 'Ꮡr' does not exist in the current context`. It was the same with `&x.arr[1].mid.n`, for `x` a local struct
that holds the array, with a `range` or `for` variable, a named result and a value receiver, and when `Mid` was embedded in
`Item` and written out, `&r[1].Mid.n`.

**Cause.** The address needs only the embedded pointer, so go2cs gave `r` no place on the heap, and then named that place.

**Workaround.** Name the embedded pointer, `&r[1].mid.Base.n`, or take the element first: `it := &r[1]`, then `&it.mid.n`.

**Fixed in the release after 1.26.12.2.** Convert again with that release.
<!-- Issue 134 (C2, claude/c2-i91-field-behind-embedded-pointer, 2026-12-27); found by G, J259 (claude/g-day-known-two, 2026-12-25), in the
     address-chain grid at 1e78772c53: 20 of its 9,906 cells, array.field.embedptr and three longer chains, on the roots local, value
     receiver, named result, range and for. The address is taken on a copy of the last value before the pointer, which shares it,
     `Ꮡ(r[1].mid).of(Mid.Ꮡn)`, as an element's own field did already (convUnaryExpr.go). Guard: the row
     AddressThroughPointerHop, element_chain.go, red at 7032e0d300. -->

## <a id="a-field-named-nil-in-a-literal-with-its-type-left-out-inside-a-generic-slice-or-map-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a field named `nil`, in a literal with its type left out inside another package's generic slice or map type, does not build {#a-field-named-nil-in-a-literal-with-its-type-left-out-inside-a-generic-slice-or-map-does-not-build}

**Symptom.** With go2cs 1.26.12.1 and 1.26.12.2 the build stopped with CS1739, "The best overload for 'rec' does not have a parameter
named 'Δnil'". go2cs 1.26.11.1 built the program:

```go
// package lib
type List[T any] []T

// package main
type rec struct{ nil int }

func main() {
	nil := 3
	a := lib.List[rec]{
		{nil: nil},
	}
	fmt.Println(a[0].nil)
}
```

It took all of these: a struct field named `nil`, a variable named `nil` where the literal stands, a slice or map
type with a type parameter that another package declares, and an element whose type is left out.

**Cause.** A variable named `nil` has another name in C#, `Δnil`. go2cs gives it that name before it has read the
other package, and wrote the field's name as it writes the variable's.

**Workaround.** Write the element's type: `lib.List[rec]{rec{nil: nil}}`. Or give the variable another name.

**Fixed in the release after 1.26.12.2.** Convert again with that release.
<!-- Issue 136 (C2, claude/c2-i93-nil-key-in-foreign-generic, 2026-12-27); found by P3 (claude/p3-ki-j300, 2026-12-25), who cured the
     package's own generic types (J301, claude/p3-j301). The type arguments stand in the literal's own type, and a struct with a field
     named nil is this package's, so an elided literal is judged by them and by its keys and values (predeclaredShadows.go,
     markForeign). Guards: TestElidedKeysInsideAnotherPackagesGenericType, and the row PredeclaredNameShadows, foreignkeys.go. -->

## <a id="a-struct-with-a-field-named-nil-gets-wrong-values-in-an-embedded-struct"></a>With go2cs 1.26.12.2 or earlier, a struct with a field named `nil` gets wrong values in an embedded struct {#a-struct-with-a-field-named-nil-gets-wrong-values-in-an-embedded-struct}

**Symptom.** A literal that gives a value to a field named `nil` gave it to the embedded struct too. **Nothing reported it.**
For the program below Go prints `0`, and go2cs printed `3`:

```go
type Base struct{ N int }

type rec struct {
	nil int
	Base
}

func main() { fmt.Println(rec{nil: 3}.Base.N) }
```

It took a field named `nil` whose type is that of the embedded struct's first field. With a field `nil` of another type, such
as a string or a pointer, the build stopped with CS1503. It stopped with CS0236 where a struct with a field named `nil`, its own or
one of an embedded struct, had an array field of a struct that embeds another.

**Workaround.** Give the field another name.

**Fixed in the release after 1.26.12.2.** Convert again with that release.

Tracked in [#185](https://github.com/ritchiecarroll/go2cs/issues/185) and
[#186](https://github.com/ritchiecarroll/go2cs/issues/186).
<!-- C2, claude/c2-i93-nil-key-in-foreign-generic, 2026-12-27; met while curing issue 136. The constructor go2cs-gen writes takes a
     parameter named nil and built the omitted embed by `new Base(nil)`, which is golib's nil anywhere else. Run on linux/amd64
     with 1.26.12.1: Base{3} for the field 3 and Base{4} for 4; CS1503 for a string and for a pointer. The constructors name golib's
     nil in full where the struct has, or promotes, a field of that name (StructTypeTemplate.NilArgument). Guard: the row
     PredeclaredNameShadows, nilFields in foreignkeys.go. J443 and issue 185; the CS0236 is J444 and issue 186
     (claude/c2-j444-nil-beside-an-array-field): the converter wrote the array field's start value as `new(1, () => new(nil))`. -->

## <a id="a-c-project-that-references-a-local-conversion-can-build-the-standard-library-twice"></a>With go2cs 1.26.12.2 or earlier, a C# project that references a local conversion must name the platform on Linux and macOS {#a-c-project-that-references-a-local-conversion-can-build-the-standard-library-twice}

**Symptom.** This concerned a C# project of your own that referenced, as a project, a module converted for Linux or macOS with plain
`-recurse` (references to a local standard library). A build that did not name its platform stopped with
`error NETSDK1004: Assets file '…/project.assets.json' not found`, naming packages that only Windows has. With the platform
named only in the environment, or in a solution that listed the converted projects or the standard library's, each
standard-library project was compiled twice, at the same time and into the same folder, and now and then the build stopped with
`error MSB4018: The "GenerateDepsFile" task failed unexpectedly`, or with `CS0234` or `CS0246` in the library's C#.
Windows on x64, the `go.*` packages from NuGet and a conversion made with `-recurse=nuget` were not affected.

**Cause.** The converted tree named its platform in every reference it made to the standard library, whose own default was Windows
on x64 on every machine. .NET also gives your project a direct reference to each of those libraries, without the platform, and
MSBuild took the two for different builds of one project.

**Workaround.** Name the platform for the whole build, the same one the converted tree's `Directory.Build.props` names:

```shell
dotnet build MyApp.csproj -c Release -p:GoTargetOS=linux -p:GoTargetArch=amd64
```

Or put it in your `.csproj`:

```xml
<ItemDefinitionGroup>
  <ProjectReference>
    <AdditionalProperties>GoTargetOS=linux;GoTargetArch=amd64</AdditionalProperties>
  </ProjectReference>
</ItemDefinitionGroup>
```

`GoTargetOS` is `windows`, `linux` or `darwin`, and `GoTargetArch` is `amd64` or `arm64`.

**Fixed in the release after 1.26.12.2.** The local standard library is built for the machine's own platform where none is named.
Convert the module again with that release, against its standard library. Both workarounds still work, and a tree converted for
another platform than the machine's still needs one of them.
<!-- Issue 140 (C2, claude/c2-i97-library-default-is-the-host, 2026-12-27; COORD 20261227T072503Z). src/core/GoHostTarget.props. The
     gate is the os-matrix stage csharp-consumer. -->
<!-- 2026-12-23 (P1): found when src/tests/CSharpConsumer failed once at 35cdde844d on linux-x64 (4 cores): MSB4018 in
     GenerateDepsFile for crypto/sha1, go.crypto.internal.fips140.aes.gcm.dll not found; 0 compile errors. The binary
     log names the two callers of crypto.sha1.csproj: CSharpConsumer.csproj, with no platform property, and
     github.com.google.uuid.csproj, with GoTargetOS=linux;GoTargetArch=amd64 from the output root's
     Directory.Build.props (473e3de289, 2026-11-25; not in 1.26.11.1). CSharpConsumer.csproj names only uuid and hashset:
     its references to the library are the SDK's transitive project references.
     Measured with that program, 115 projects, `dotnet build --no-incremental -c Release`, another run beside it:
     GoTargetOS=linux in the environment (what the test does): 113 projects twice, rc 0, 192 s; the two -p: flags: 115
     once, 129 s; the ItemDefinitionGroup and nothing in the environment: 115 once, 128 s; the program then prints
     "checks: 69 ok, 0 failed" after each. Nothing named at all: rc 1, NETSDK1004 for structs,
     internal/syscall/windows/sysdll and internal/runtime/syscall/windows. The
     converted uuid built by itself with nothing named: 114 projects once, rc 0. Not run on Windows or macOS.
     How often, builds from nothing on that box without the workaround: 2 of 9 failed, the second in GenerateDepsFile for
     internal/runtime/syscall/linux (golib.dll not found); a build again after that failure passed. The script itself at
     35cdde844d: 1 of 4 failed.
     The test script still builds with the variable alone; naming both flags there is on the list after the release.
     Windows, H, 2026-12-23: 5 of 6 first builds stopped (CS2012, "used by another process") while a windows/amd64 tree
     named its platform too; since row 313 it does not, and 5 of 5 pass, no library built twice. -->

## <a id="two-packages-of-one-name-one-under-another-name-can-fail-to-build"></a>With go2cs 1.26.12.1 or 1.26.12.2, two packages of one name used by one package, one of them under another name or by a dot import, can fail to build {#two-packages-of-one-name-one-under-another-name-can-fail-to-build}

**Symptom.** The build stopped with CS0030, "Cannot convert type 'go.app.one.stats_package.Rec' to
'go.app.lib_package.LR'", or with CS1503 in `package_info.cs`. go2cs 1.26.11.1 built most such programs.
One package of the program used two packages of one name, `one/stats` and `two/stats`, and no file of it imported both by
that name. Three forms were known:

- One file imports the second package under another name and declares an alias of its type (`type A2 = two.Fixed`), a
  second file converts a struct of the first package without importing that package, and a third has a method whose
  signature names the alias.
- One file imports the second package by a dot and another imports the first by its name, and each has a method whose
  signature names a type of its package.
- No file imports either, and two files each convert a value of one of them, which they get from a third package.

**Cause.** go2cs writes one `package_info.cs` for a package. It holds a line for each such conversion and, from go2cs
1.26.12.1, a line with the signature of each method. Each named its types through the package's name, `stats`, and the
file gives that name to one package only.

**Workaround.** Import both packages by their name, each in the file that uses its types, or write the conversion field by
field, `LR{N: mk.NewRec().N}`.

**Fixed in the release after 1.26.12.2.** Convert again with that release.
<!-- Issue 135 (C2, claude/c2-i92-two-packages-of-one-name, 2026-12-27); found by P3 (claude/p3-ki-j300, 2026-12-25), who cured the
     three-file form of claude/p3-j300 (package tags of the row). A record names a package in full where no file binds its name to it
     and a second package of that name is in the import closure (qualifierNamesOtherPackage, ambiguousQualifiers.go). Run on
     linux/amd64 beside go1.26.12: the three forms, and a package that dot-imports both in two files, CS0030 x2 and CS1503 at
     0975e76144, equal to Go with the cure. Guards: the row SameNamedPackageAliases, packages aliased, dotted, indirect and dots,
     and TestAPackageNoFileBindsToItsNameIsRooted. -->

## <a id="a-case-expression-or-a-package-variable-reads-a-variable-before-the-call"></a>With go2cs 1.26.12.2 or earlier, a `case` expression or a package variable's initializer reads a variable before the call beside it {#a-case-expression-or-a-package-variable-reads-a-variable-before-the-call}

**Symptom.** With a package variable `g` and a function `bump` that adds one to `g`, a package-level `var x = pick(g, bump())`
passed `pick` the old `g`, where Go passes the new one. A `case pick(g, bump()):` of a `switch`, and the part after an `&&`
or `||`, `ok && pick(g, bump()) > 5`, did the same. A division by zero, a shift by a negative count and an index out of
range of an array or a string panicked before a later call of the statement, so in `x/y + bump()` with `y` zero, `bump` did not run.

**Cause.** Go's compiler runs every call of a statement first and reads the other operands after them. The converter moved the
calls into statements of their own ahead of it, and these places have none.

**Fixed in the release after 1.26.12.2.** On an older release make the call its own statement first: `b := bump()`, then
`x := pick(g, b)`. For a package variable, do that in a function that returns the value.
<!-- 2026-12-26 (P5, claude/p5-i32-case-and-package-order, issue 75). Until that branch the first two were forms of
     #operand-order-limits. Guard: behavioral row CaseAndPackageOperandOrder. -->

## <a id="a-condition-with-and-or-or-reads-a-variable-before-the-call-beside-it"></a>With go2cs 1.26.12.2 or earlier, a variable read beside a call in a condition with `&&` or `||` can have its value from before the call {#a-condition-with-and-or-or-reads-a-variable-before-the-call-beside-it}

**Symptom.** One side of an `&&` or `||` reads a variable or a field and also calls a function that changes it. The converted
program used the value from before the call, where Go uses the one from after it, and nothing reported it:

```go
c := &counter{}               // c.next() adds one to c.n and returns it
if c.n == c.next() && ready { // Go compares 1 with 1, the converted program 0 with 1
```

It was the same in the condition of a `for`, in a `return`, in an assignment (`same := c.n == c.next() && ready`), in an
argument, and on the right side, `ready && c.n == c.next()`. A read that panics, `len(t.rows[f(i)]) > 4 && ready` with `t`
nil, panicked before `f` ran. The comparison was right where it had no `&&` or `||` around it, and where the call was on the
left, `c.next() == c.n && ready`.

**Cause.** Go's compiler runs the calls of each side before it reads that side's variables, and C# reads from left to right.
The converter moved the calls of a statement ahead of it, but left an `&&` or `||` that holds a call in one piece.

**Fixed in the release after 1.26.12.2.** On an older release make the call its own statement first: `v := c.next()`, then
`if c.n == v && ready {`. On the right side, put the call in an `if` of its own: `if ready { v := c.next(); if c.n == v {`.

Tracked in [#200](https://github.com/ritchiecarroll/go2cs/issues/200).
<!-- 2026-12-27 (P5; J480, the A reviewer's find with the nil pointer, COORD 20261227T143014Z). The right side is cured by
     claude/p5-i32-case-and-package-order (6393a0d9d1), the left side by claude/p5-left-operand-order. While the entry was open
     its text was that of claude/p5-ki-first-operand (f77b5dcfe3): where both meet, the open entry goes. Guard: behavioral row
     CaseAndPackageOperandOrder, first.go; TestTheFirstOperandOfALogicalFollowsItsCalls. -->

## <a id="a-case-that-compares-one-call-several-times-calls-it-once"></a>With go2cs 1.26.12.2 or earlier, a `case` that compares one call several times calls it once {#a-case-that-compares-one-call-several-times-calls-it-once}

**Symptom.** In a `switch` without a tag, `case next() > 3, next() < 0:` calls `next` a second time in Go where the first
comparison is false. The converted program called it once and compared that value twice, with no error. It was the same for a
receive, `case <-ch == 1, <-ch == 2:`. All comparisons of the `case` had to have the same left side and a constant on the right.

**Cause.** go2cs wrote the case as one C# pattern, `next() is > 3 or < 0`, which reads its operand once.

**Fixed in the release after 1.26.12.2**: an operand that calls or receives takes one comparison each, `(next() > 3) || (next() < 0)`.
On an older release write the case as one expression, `case next() > 3 || next() < 0:`.
<!-- 2026-12-26 (P5, claude/p5-i32-case-and-package-order). Found while the entry above was cured; the same with 1.26.11.1.
     Guard: behavioral row CaseAndPackageOperandOrder, the function comparisons. -->

## <a id="a-later-value-that-panics-leaves-an-earlier-target-stored"></a>With go2cs 1.26.12.2 or earlier, an assignment whose later value panics leaves an earlier target stored {#a-later-value-that-panics-leaves-an-earlier-target-stored}

**Symptom.** In `n, v := 2, x[9]`, where `n` already exists and `x` has three elements, Go panics before it stores
anything, so `n` keeps its old value. In the converted program `n` was 2, and a deferred function, or the caller of a
function with the result `n`, saw that. Nothing reported it. It was the same where the later value is a division by zero,
a failed type assertion `i.(string)` or a read through a nil pointer, and for `n, _ = 2, x[9]`. A target could also be a
slice element, a field or a map element: after `m[0], _ = 1, *p` with `p` nil, `m` had an entry that Go does not add. And
in `m[0], _ = 1, f()` the function `f` found the new `m[0]`, where in Go it finds the old one. An assignment in which
every target takes a value, `n, v = 2, x[9]`, was right.

**Cause.** go2cs wrote these as one statement per target, so `n` was stored before `x[9]` was read.

**Fixed in the release after 1.26.12.2**: where the order can be seen, the statement is one C# assignment. On an older
release use two statements, `v := x[9]` and then `n = 2`.
<!-- 2026-12-26 (P5, claude/p5-i33-later-value-panics). Until that branch this was the second form of
     #a-multiple-assignment-that-panics-can-leave-other-values-than-in-go, whose first and third forms stay; the measurements
     of 2026-12-22 and 12-23 in that entry's comment are of this form too. A program of 203 lines beside go run at 1.26.12 on
     linux/amd64: 45 lines differ with the converter of 41428c7ddc and 47 with 1.26.11.1, 0 with the cure. Guard: behavioral row LaterValuePanics. -->

## <a id="a-blank-target-in-the-header-of-a-for"></a>With go2cs 1.26.12.2 or earlier, a blank target in the header of a `for` does not compile {#a-blank-target-in-the-header-of-a-for}

`for n, _ = 2, k; n < 4; n++ {` with `=` was written as `for (n = 2;_ = k; n < 4; n++)`, which has one semicolon too
many, and the C# compiler reported CS1003. The last clause, `n, _ = n+1, k`, did the same. `:=` compiled.

**Fixed in the release after 1.26.12.2.** On an older release leave the blank target out.
<!-- 2026-12-26 (P5, claude/p5-i33-later-value-panics). Found with the program of the entry above; the same with 1.26.11.1.
     Guard: behavioral row LaterValuePanics, the function clauses. -->

## <a id="an-unnamed-struct-in-a-func-type-inside-a-defined-type-does-not-build"></a>With go2cs 1.26.12.2 or earlier, an unnamed struct in a func type inside a defined slice, array, map, channel or pointer type does not build {#an-unnamed-struct-in-a-func-type-inside-a-defined-type-does-not-build}

**Symptom.** A package declares a type over a slice, array, map, channel or pointer of a func type, and the func type writes an
unnamed struct as a parameter or a result:

```go
type Hooks []func(struct{ ID int }) string
type Table map[string]func(string) (struct{ Name string }, error)
```

The C# build stops with syntax errors, CS1519, CS1520 and CS0102 among them, or the converter stops first and reports that an
unresolved dynamic type was emitted as raw Go source. The same for the address of a variable that holds such a func,
`h := func(s struct{ K int }) int { return s.K }` with `p := &h`. A func type on its own, `type Hook func(struct{ ID int }) string`,
is right.

**Cause.** go2cs gives an unnamed struct a C# name where it converts the declaration that writes it. It did not look inside a func
type there.

**Fix.** Fixed in the release after go2cs 1.26.12.2; convert again with it.

**Workaround.** Name the struct, `type event struct{ ID int }`, and use the name in each place.

Tracked in [#146](https://github.com/ritchiecarroll/go2cs/issues/146).
<!-- 2026-12-27 (C1, claude/c1-i146-func-in-slice): the six declarations of the mail to G of 04:04Z, with 1.26.12.1 on linux/amd64: the
     slice, the array and their like pass the conversion and stop the build, the map and the channel are refused. The cure: visitTypeSpec
     lifts the struct beside the declaration (liftFuncTypeAnonStruct), and getFullyQualifiedTypeName names a func type part by part
     where it reaches an unnamed type. Guard: behavioral row FuncTypeInDefinedType, in two packages, equal to Go. One over a type
     parameter of the declaration stays an error (the entry of an unnamed struct over a type parameter): with a lift of its own an
     assertion to the same type written with `int` would answer false, and two reflect.Type values would differ, in silence. -->

## <a id="go-or-defer-of-a-generic-function-with-a-defined-slice-type-does-not-build"></a>With go2cs 1.26.12.2 or earlier, `go` or `defer` of a generic function over `[]T` does not build with a slice of a defined type {#go-or-defer-of-a-generic-function-with-a-defined-slice-type-does-not-build}

**Symptom.** The build stopped with CS0123, "No overload for 'show<@string>(slice<@string>)' matches delegate 'Action<names>'":

```go
type names []string

func show[T any](xs []T) { fmt.Println(len(xs)) }

func main() {
	xs := names{"a", "b"}
	defer show(xs) // CS0123, and so did go show(xs)
	show(xs)       // right
}
```

It was the same for a map (`map[K]V`) and an array (`[2]T`). Two forms stopped a plain call too, with CS0411: the results of a call
as the arguments, `two(pair())` for `func two[T any](xs []T, n int)` and `func pair() (names, int)`; and a parameter of a defined
generic type, `func show[T any](xs list[T])` with `type list[T any] []T`, called with a `[]string`.

**Cause.** The C# code handed the function and its argument to a helper, which expected a function over the argument's own type,
`names`, and `show` is one over `[]string`. In the two plain calls C# could not infer the type arguments that Go infers.

**Workaround.** Convert the argument, `go show([]string(xs))`, or write the type arguments, `two[string](pair())`.

**Fixed in the release after 1.26.12.2.** Convert again with that release.

Tracked in [#184](https://github.com/ritchiecarroll/go2cs/issues/184).
<!-- Issue 184, J442 (C2, claude/c2-j442-go-generic-defined-slice, 2026-12-27); found by C3 (its report of 2026-12-27 06:13Z, finding 5).
     goDeferValueToInterfaceArg takes the lambda form for a generic callee whose argument is a defined type and its parameter not, or
     the other way round; callPassesNamedCompositeToCompositeParam reads a spread call's results and the reverse direction. Guard: the
     row GoDeferBoxedInterfaceArg, generic.go, red at 210937e5d8 (CS0123, CS0411). -->

## <a id="reflect-new-of-a-field-whose-type-is-a-defined-empty-interface"></a>With go2cs 1.26.12.2 or earlier, `reflect.New(field.Type)` takes no value when the field's type is `type Any interface{}` {#reflect-new-of-a-field-whose-type-is-a-defined-empty-interface}

**Symptom.** For `type Any interface{}` and a struct field `A Any`, `reflect.New(field.Type).Elem().Set(v)`, with `field` the
field's `reflect.StructField`, panics: `reflect.Set: value of type int is not assignable to type main.Any`. Go stores the
value. Decoders and copiers that are written with `reflect` fill a field this way. The same type is refused in the same way by
`Value.Convert`, and as the element, key or parameter of a type made from it, `reflect.MapOf`, `SliceOf`, `ArrayOf`, `ChanOf` or
`FuncOf`. So is a type parameter's type, `reflect.TypeFor[T]()` in a generic function, with `T` such an interface. The type
of a field `R Rd2`, for `type Rd2 Rd` with `Rd` an interface with methods, is refused too, and its `NumMethod()` is 0,
**which is silent**.

`encoding/json` works as in Go, for a field of type `Any`, `map[string]Any`, `[]Any`, `[2]Any` or `*Any`. So does storing in the
field itself, `reflect.ValueOf(&t).Elem().Field(i).Set(v)`.

**Cause.** go2cs keeps such a variable as a plain C# `object`, and gives the field a type of its own only to remember the name.
`reflect` took that type for an interface that nothing implements.

**Fixed in the release after 1.26.12.2.** Convert the program again: the fix is in the converted code as well as in the packages.

**Workaround on 1.26.12.2 or earlier.** Declare the type as an alias, `type Any = interface{}`, or set the field itself.

Tracked in [#98](https://github.com/ritchiecarroll/go2cs/issues/98).
<!-- 2026-12-25 (G, claude/g-day-known-two; COORD's ruling, J198, the cure is January's). Measured at 1e78772c53 on windows/amd64 and
     linux/amd64 beside go run (go1.26.12); 1.26.11.1 (nuget-1.26.11.1, ec3e170e4b) panics with the same text. Programs on
     claude/g-probe-programs b1cf9a3bd7, src/tests/Probes/g/cases/reflect: j198-new-field, and cgscout-em3 for the constructors, the
     type parameter and `type Rd2 Rd`. The alias, the direct Set and the json forms ran as in Go. The stand-in types are written
     by visitTypeSpec.go. -->
<!-- 2026-12-26 (G, claude/g-i98-named-empty-interface): cured, and moved here from the open entries. The stand-in names the type that
     holds the value (`Stored` of [GoLocalName]), and golib's StoredTypeOf is asked wherever a value is stored, a method set is read or a
     type is built. A program converted earlier keeps the message until it is converted again. Guard: behavioral row
     ReflectDefinedInterfaceSlot, 47 of 64 lines red on 5540164f97. -->

## <a id="a-range-loop-a-select-or-a-blank-target-can-run-in-another-order"></a>With go2cs 1.26.12.2 or earlier, a range loop, a `select` or an assignment with a blank target can store into another element or run its calls in another order {#a-range-loop-a-select-or-a-blank-target-can-run-in-another-order}

**Symptom.** Three forms of an assignment did not keep Go's order, with no error.

A range clause, or a `select` case that receives, assigns an element that exists, a call picks the element, and the call
changes a variable that the rest of the target reads. Go runs the call first. The converted program read the variable
first, and stored into another element:

```go
func (c *counter) next() int { c.n++; return c.n }

for c.rows[c.n][c.next()] = range 3 { // Go stores into rows[1][1], rows[2][2], rows[3][3]
}
```

`for i, x[i] = range seq`, where `seq` is a function, was wrong too, with or without a call: Go stores `i` before it reads
the index, and the converted program after it. Such a loop over a slice, an array, a string or a map was right.

An assignment with a blank target beside another, `_, a[left()] = right(), 1` or `a[0], _ = 4, sum(a)`. Go runs `left`,
then `right`, and stores last. The converted program finished one target after the other: `right` ran before `left`, and
`sum` read the new `a[0]`. With two other targets a store went astray: `_, i, s[i] = 1, 2, 3` stored into `s[2]`, where Go
stores into the element `i` named before. Without the blank, and in `_, x = f()`, the order was right. As the last clause of
a `for`, such an assignment did not compile (CS1003).

**Fixed in the release after 1.26.12.2.** On an older release assign in the loop's body, `for v := range 3 {
c.rows[c.n][c.next()] = v }`, and give a blank target's value a statement of its own.
<!-- J491, 2026-12-27 (P5, found beside issue 76; the blank target by C4; COORD 20261227T171654Z, T175131Z, T180008Z). The
     body's copy, and the `out` slot of a select's case, were one C# expression. Cured by claude/p5-range-target-order:
     src/go2cs/rangeTargetOrder.go makes the clause define variables and the body assign the targets. The pair over a
     function was one tuple assignment, and is two statements now, as in cmd/compile/internal/rangefunc/rewrite.go.
     An assignment with a blank target was one statement per target, and is one tuple assignment now, as it is without
     the blank (src/go2cs/visitAssignStmt.go).
     The row beside go1.26.12 on linux/amd64: with the converter and the packages of 1.26.12.1, Release, 46 of its 71
     lines are wrong, 41 without an error of any kind; with the cure, Debug, none. blank.go, without its for loop, on
     the same two: 19 lines wrong, all without an error; with the cure, none.
     Guards: behavioral rows RangeAssignPairOrder, targets.go, and AssignmentStoreOrder, blank.go. -->

## <a id="a-nil-pointer-to-a-value-that-may-be-nil-is-read-and-written"></a>With go2cs 1.26.12.2 or earlier, a nil pointer to a slice, a map or a type parameter's type can be read and written {#a-nil-pointer-to-a-value-that-may-be-nil-is-read-and-written}

**Symptom.** Go panics where a nil pointer is read or written. The converted program went on, with no error, where both
of these held:

- the pointer points to a slice, a map, a channel, a func, an interface or another pointer, or to a type parameter's
  type: `*p` with `p *[]int`, or with `p *T` or `p P` in `func load[P ~*T, T any](p P) T { return *p }`;
- the nil came from the word `nil`: `load[*int](nil)`, `p := (*[]int)(nil)`, or an interface that such a pointer was
  put in.

A read gave the zero value. A store was kept, and a later read through **any** nil pointer of the same type gave the
stored value:

```go
p := (*[]int)(nil)
*p = []int{7}          // Go panics here

q := (*[]int)(nil)
fmt.Println(*q)        // the converted program printed [7]
```

A pointer variable that was never set (`var p *[]int`), a field left out of a literal and a function that returns `nil`
panicked as in Go. So did a parameter `p *[]int` that its function only reads or writes through.

**Fixed in the release after 1.26.12.2.** On an older release compare the pointer with nil before you use it.
<!-- 2026-12-27, J473 (the A reviewer's reading of 096168d705, COORD 20261227T130619Z: `_ = *p` through a type parameter
     with a pointer core). Its cause was wider than a value nothing takes: the converter writes `p.ValueSlot` for these
     values, and StandardBox.ValueSlot had no nil test, so the one nil object of a type (NilBox) gave its own storage.
     The row's file slots.go beside go1.26.12 on linux/amd64, Debug: 28 of 37 arms wrong before, none after.
     Cured by claude/p5-nil-pointer-slot: ValueSlot refuses the nil pointer (src/core/golib/ж.StandardBox.cs).
     Guard: behavioral row NilPointerPanic, slots.go. -->

## <a id="a-pointer-method-of-a-nil-pointer-panics-too-early-in-a-func-literal"></a>With go2cs 1.26.12.2 or earlier, a pointer method called on a nil pointer in a func literal panics before it runs {#a-pointer-method-of-a-nil-pointer-panics-too-early-in-a-func-literal}

**Symptom.** A func literal calls a pointer method on a pointer parameter, or on the receiver, of the function around it,
and the pointer is nil. The converted program panicked at the call. Go runs the arguments and then the method, which panics
only where it reads through its receiver, so a method that does not use its receiver returns:

```go
func (t *table) kind() string { return "table" }

func show(t *table) {
	defer func() { fmt.Println(t.kind()) }() // show(nil): Go prints table
}
```

A method that compares its receiver with nil ran as in Go, and so did every call outside a func literal.

**Fixed in the release after 1.26.12.2.** On an older release copy the pointer to a variable first, `v := t`, and call the
method on that.
<!-- 2026-12-27, J483 (P5, found with J480; COORD 20261227T145734Z). The converter wrote `Ꮡt.Value.kind()`: a func literal
     reads a pointer parameter through its box, and Value has the nil test. Cured by claude/p5-nil-pointer-in-literal: the
     call is on the box, `Ꮡt.kind()` (capturedPointerReceiver, src/go2cs/convSelectorExpr.go). 1.26.11.1 and 1.26.12.1
     from nuget.org are wrong alike. The row's file literals.go beside go1.26.12 on linux/amd64, Debug: the program ended
     at `around` before, whose deferred literal panics where Go returns; none differs after.
     Guard: behavioral row NilDereferenceOfUnusedValue, literals.go. -->

## <a id="the-zero-of-a-generic-struct-under-a-constraint-with-a-method-can-hold-an-empty-array"></a>With go2cs 1.26.12.2 or earlier, the zero value of a generic struct under a constraint with a method can hold an empty array {#the-zero-of-a-generic-struct-under-a-constraint-with-a-method-can-hold-an-empty-array}

**Symptom.** `v.v.A` below had length 0, where Go gives two zeros. There was **no message**; an index into it panicked later with
`index out of range [1] with length 0`.

```go
type rec struct{ A [2]int }

func (rec) Name() string { return "rec" }

type cell[T interface{ Name() string }] struct{ v T }

func zero[T interface{ Name() string }]() cell[T] { var c cell[T]; return c }

v := zero[rec]()
```

It was so where the constraint has a method, or lists only struct types, and the type argument is a struct that holds an array: in
`var c cell[T]`, in a named result, and in the zero of a struct type written inside the function. `new(cell[T])`, `cell[T]{}`,
`make`, a map miss, a bare `var x T`, and every zero under the constraint `any` were right. With go2cs 1.26.11.1 only the bare
`var x T` was right.

**Cause.** go2cs wrote C#'s `default` there, since no array can meet such a constraint. A struct that holds one can.

**Workaround.** With go2cs 1.26.12.1 or 1.26.12.2, write the literal: `c := cell[T]{}`, and for a named result `c = cell[T]{}` as the first
statement. On 1.26.11.1, update first.

**Fixed in the release after 1.26.12.2.** Convert again with that release.

Tracked in [#193](https://github.com/ritchiecarroll/go2cs/issues/193).
<!-- 2026-12-27 (C2, J456), found while preparing issue 154. Read with the published 1.26.12.1 and at c2aaed2f20, and with 1.26.11.1
     and its own packages, linux/amd64, beside go1.26.12. The three workarounds (the literal, new and *p, the named result) equal Go
     with 1.26.12.1. Cured by claude/c2-zero-of-a-generic-struct-under-a-method-constraint: unsizedStructZero, arrayTypeArgZero.go.
     Guard: behavioral row ZeroValueNeedyStructPaths, constrained.go. -->

## <a id="a-conversion-between-a-type-parameter-and-its-array-type-does-not-build"></a>With go2cs 1.26.12.2 or earlier, a conversion between a type parameter and its array type does not build {#a-conversion-between-a-type-parameter-and-its-array-type-does-not-build}

**Symptom.** In a generic function with `[T ~[4]byte]`, `[4]byte(t)` with `t` of type `T`, and `T(a)` with `a` a `[4]byte`, did
not build: CS1503 or CS1955 at the first, CS0030 at the second. `T(s)` and `[4]byte(s)`, from a slice or a type parameter over
one, were the same.

**Cause.** `T` renders as a type parameter constrained to `IArray<byte>`, and C# has no conversion between a type parameter
and `array<byte>`.

**Workaround.** Copy the elements into a declared value: `var a [4]byte; for i, x := range t { a[i] = x }`, and
`var t T; for i := range a { t[i] = a[i] }`. Both build and give Go's values.

**Fixed in the release after 1.26.12.2.** Convert again with that release.

Tracked in [#153](https://github.com/ritchiecarroll/go2cs/issues/153).
<!-- 2026-12-24, C1, COORD's order of 12:46Z. Measured at 4fa527aad2 (CS1503, CS0030) and with the published 1.26.11.1
     (CS1955, CS0030), linux-x64; the workaround beside go run on go1.26.12, for a named and an unnamed array. -->
<!-- 2026-12-27 (C2, claude/c2-i153-type-parameter-array-conversion): cured, and moved here from the open entries.
     arrayTypeParamConversion.go. Guard: behavioral row TypeParamArrayLit, conversions.go, red at b09fa57c9a. -->

## <a id="a-generic-callee-can-miss-a-write-made-to-a-widened-slice-during-the-call"></a>With go2cs 1.26.12.2 or earlier, a generic function whose constraint is an alias can miss a write made to a `[]*T` during the call {#a-generic-callee-can-miss-a-write-made-to-a-widened-slice-during-the-call}

**Symptom.** A generic function whose type parameter `N` is constrained by an alias of an interface that has no name
(`type Messager = interface{ Message() string }`) calls a method on `N`, declares a `[]N` or `...N` parameter, and is called with a
`[]*T`. During the call something writes an element of the caller's slice, and the function then reads that element: Go reads
the new element, the converted program the old one, with no diagnostic. Where go2cs saw that the function could show the
difference, it refused the call with [`GO2CS2006`](DiagnosticCodes.md).

A function that hands its type parameter on to such a one did not build (`CS0314`, `CS0311`) where its own constraint wrote the
methods out and did not embed the alias.

**Cause.** The function was given a copy of the slice, made of adapters over the caller's pointers. It has the caller's slice now.

**Fixed in the release after 1.26.12.2.**

**Workaround on 1.26.12.2 or earlier.** Give the interface a name: `type Messager interface{ Message() string }`, without the
`=`, and declare the parameter as `[]*T` where the function has to see the write.

Tracked in [#179](https://github.com/ritchiecarroll/go2cs/issues/179).
<!-- 2026-12-27 (C3, issues 80 and 179): the rest of "With go2cs 1.26.12.2 or earlier, a generic function can miss a write". Run:
     src/tests/ConstraintTable, whose 189 refusals all had an alias. Guards: rows AliasConstraintHandedOn and ConstraintAliases, and
     TestShapeWitnessOfAnAliasConstraint. -->

## <a id="with-go2cs-126122-or-earlier-a-method-that-takes-or-returns-an-unnamed-struct-or-interface-does-not-convert-or-build"></a>With go2cs 1.26.12.2 or earlier, a method that takes or returns an unnamed struct or interface does not convert or build {#with-go2cs-126122-or-earlier-a-method-that-takes-or-returns-an-unnamed-struct-or-interface-does-not-convert-or-build}

**Symptom.** Three forms of one kind:

```go
type Sizer interface {
	Grow(x interface{ Len() int }) int // an interface literal in a method of an interface
}

b.Each(func(s struct{ R io.Reader }) int { … }) // Each is a method of another package

type Box[T lib.Backend] struct{ V T } // a method of lib.Backend spells an unnamed struct
```

- The first stops the conversion of the file with [`GO2CS2008`](DiagnosticCodes.md), "strings: negative Repeat count".
- The second converts, and the C# build stops with `CS1661` or `CS1503`: the caller's struct and the library's are two C# types. A
  function in place of the method builds.
- The third converts with exit code 0, and `package_info.cs` holds text that is no C#, `«DYNTYPE:…:DYNTYPE»` (`CS1003`).

**Cause.** go2cs gives such a type a name in C#, and an importer looks the name up in the package that declares the type. It looked
at functions, variables and types there, and not at methods.

**Fixed in the release after 1.26.12.2.** What cannot be named in `package_info.cs` ends the run with an error, as in every other file.

**Workaround on 1.26.12.2 or earlier.** Give the struct or the interface a name in its package.
<!-- 2026-12-27 (C3, J502, found by P3 in the third form). Run on linux-x64 beside go1.26.12 with the released converter and packages of
     1.26.12.1: all three as described. Guards: row MethodsWithUnnamedTypes, TestAWitnessNamesTheLiftOfAForeignMethod. -->
