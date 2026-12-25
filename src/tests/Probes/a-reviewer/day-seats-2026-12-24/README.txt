Probes for the seats read on 2026-12-24 (after the release commit was named). Each folder is a Go module with the
output of go run beside it. "Before" is the release commit's converter; "after" is the seat or the day's union.

two-declarations-struct-4-units/            a generic struct over a constraint whose two bases both declare A, value
                                            type arguments. Before: CS0121. The published tool and after: as Go.
two-declarations-wider-15-units/            three interfaces, a diamond, two packages, generic interfaces, several
                                            results with a variadic, inline. After: as Go.
reflect-method-types-12-units/              the type of every method through reflect. Compare word by word
                                            (generators/wordcmp.pl go before after): after has 69 words more right and
                                            none less; still wrong before and after: the type of a bound method, one
                                            level down in a parameter, MethodByName(..).Call with a directed channel.
sealed-marker-14-units/                     which values meet another package's sealed interface. Before: 8 lines
                                            wrong without a message. After: as Go.
foreign-twin-conversions-10-units/          conversions between structs of one name in three packages. Before: does
                                            not build. After: as Go.
defined-over-foreign-struct-does-not-build/ a struct of the package converted to a type of the package defined over
                                            another package's struct: CS0030 before and after.
keyword-type-names-92-units/                one unit per C# keyword used as a Go type name. Before: file, required,
                                            scoped and await do not build. After: as Go. The generator with all 96
                                            names also has partial, value, not and float, which do not build before
                                            or after.
constraint-reached-twice-copies-43-units/   every place where Go copies a value of a type parameter, for constraints
                                            that reach one interface more than once. Before: 12 lines wrong without a
                                            message. After: as Go. The generator with all forms also has a constraint
                                            that lists one interface twice (once by an alias) and one of embedded
                                            interface literals, which do not build before or after.

Second batch, 2026-12-24 (P5, C5 and C3 seats)
- interface-words-17-units, interface-words-other-views-12-units: the two words of an interface variable read as
  numbers through (*[2]uintptr)(unsafe.Pointer(&i)), and the same array pointer over other things.
- type-number-8-units: reflect.ValueOf(t).Pointer() of a reflect.Type, one type one number. Lines 1 and 2 differ from
  Go for an older reason: the three channel directions are one reflect.Type (distinct-types-one-reflect-type names it).
- type-keys-print-order: map keys of several dynamic types printed by fmt. Go leaves the order between types
  unspecified, so this one is compared between two converters, not with go run.
- zero-size-embed-other-package-13-units: pointer methods promoted from another package's zero-size struct.
- defined-struct-view-16-units: a struct viewed through unsafe.Pointer as a type defined over another struct of the
  same fields. Units 13 and 15 are pairs that do not hold their fields alike: a refusal by name is the right answer here.
- gotype-placement-csharp: hand-written C# files, one [GoType] placement each (v1.cs to v14.cs), added as one more
  file to the converted program of main.go, with a call to MyApp.Probe.Run() after main's Println. Built once against
  the published 1.26.11.1 packages and once against the seat's generator.
- func-type-parameter-12-units, func-type-parameter-implicit-conversions-12-units: a type parameter constrained to a
  func type (nil, named func types with methods, variadic and several results, range, defer, go, recover, fields,
  the conversions Go does not write, the iterator shapes, the Go func's name through runtime and reflect).

Added in the afternoon of the same day (each folder: the Go module and go1.txt, Go's output of three equal runs):
- constant-results-316-units (with generate.pl), constant-results-hand-10-units, constant-whole-quotient-at-float-result,
  deferred-literal-with-result: untyped constant expressions at results of every numeric type. The whole quotient
  at a float result (func() float64 { return 1 / 2 }) and a deferred func literal with a result are the open ones.
- generic-embed-promoted-11-units: a generic struct whose embeds promote methods that satisfy an interface.
- foreign-array-type-11-units, foreign-array-type-unnamed-conversion, foreign-array-type-control-same-package:
  a defined array type of another package. The unnamed-conversion folder holds the two shapes that did not build.
- alias-of-unnamed-interface-13-units, alias-of-generic-alias-other-package: an alias of an alias of an interface.
- range-func-loop-panic-19-lines, range-func-loop-panic-more-8-lines, range-func-loop-timing: a panic or Goexit in
  the body of a range-over-func loop whose iterator has deferred calls.
- runtime-pulls-12-units: linkname pulls of runtime functions (prints one hash to stderr; it differs by process).
- literal-call-line-10-units: runtime.Caller's line for calls that pass a literal to an any parameter, 68 calls.
- init-frames-30-lines, init-frames-fmt-runtime-only-28-lines, init-frames-no-user-main-27-lines: the frames
  runtime.Callers shows in package initialization and in main. The last one builds with the published 1.26.11.1 too.
- method-lengths-net-rpc-over-pipe-86-lines: a net/rpc server over net.Pipe whose methods take arrays (pointer and
  value receivers, promoted from embeds and from another package), called with right and with wrong arguments.
- method-lengths-reflect-11-units: the same methods through reflect: Type.Method, Value.Method, method expressions
  and values, one func type reached nine ways compared by ==, AssignableTo and ConvertibleTo, a type switch, a
  registry keyed by a func's type and one keyed by a parameter's type, what a plugin loader or a mock does.
- january-p2-stack: three probes for the forwarders of an embedded interface's unexported methods (rows 448 to 450,
  taken out of the release): the sealed interface below a field of its own name, a type's own method beside another
  package's unexported one, methods named as C# keywords are. Not run on any converter yet.
- method-lengths-binding-12-lines: a method with an array parameter bound into a func-typed field, variable, slice
  and map by reflection, MakeFunc from a field's type, and the check a program makes before binding (==, AssignableTo,
  parameter by parameter) against a wanted type from a field, a nil func and TypeFor. Builds with the published tool.
- package-named-type-31-lines: types named like their package (store, box, ptr, each with a subpackage of its own) and
  like a standard library package in package main (math, unicode, time, strings), each with methods of its own over
  promoted ones; an interface embedded through an alias below pointer embeds; package plain is the control.
- package-named-type-silent-3-lines: the form that builds at the release and runs the embedded method.
- package-named-type-generic: a generic type named like its package; does not build at the release nor with the seat.
- foreign-array-compare-convert-11-units, foreign-array-generic-6-lines, foreign-array-compare-with-list-10-lines,
  foreign-array-compare-alone-10-lines: a type over another package's array type (directly, over a chain, over a
  generic one) compared with the unnamed array and converted to and from it: both ways round, through pointers, as map
  keys, inside structs, in switches, and where Go converts without a word. The last one has the comparisons alone.
- empty-array-reflect-58-lines, empty-array-gob-json-14-lines: arrays of length 0 whose element is a defined array
  type (and unnamed ones beside them), as fields, behind pointers, slices and maps, through reflect, fmt, gob, json.
- later-panic-frames-after-loop-panic-12-lines: the frames an unrelated panic shows after a recovered panic from a
  range-over-func body, and on goroutines started after one that left such a body by runtime.Goexit.
- callers-below-main-35-lines: runtime.Caller and runtime.Callers at and beneath main.main (every slice length and
  skip, main called again, go main(), a main in another package, deferred calls, a logger's caller search).
- callers-below-main-pkg-errors-7-lines: %+v of github.com/pkg/errors v0.9.1 errors; ./errors is a copy of that
  module's three source files with its LICENSE.

POINTER WORDS (P5's withdrawn seat, then plan B), 2026-12-24
  pointer-word-forms-generator: go run . <outdir> writes one program a kind of one-word variable (unsafe.Pointer, *int64,
    *node, map, chan, func, uintptr), the variable in a local, a field, a slice element and a global. Modes by
    environment: none = five routes with no number (160 units a kind); WGEN_NUM=1 = through a number (uintptr round trip
    and noescape, kept or in one expression; 160 units); WGEN_ONE=1 = as WGEN_NUM, with forced collections inside each
    unit, two stores of a plain number, and WU=<n> in the program's environment to run one unit as its own process
    (192 units); WGEN_SKIP=1 and WGEN_DROP="route:op,..." leave out forms a converter refuses; WGEN_PREFIX names the
    folders. run-each-unit.sh runs a built program once a unit; compare-two-arms.pl classes every unit on two arms
    against Go's output (ok, WRONG, panic, DIED).
  pointer-word-small-in-frame-48-units: the pointer is used in the function that made it, with and without a collection.
  pointer-word-made-in-returned-function-126-units: the pointer is made in a function that has returned; a collection
    runs; then the use. Field, slice element, global; plain and atomic forms; three kinds of numbers x1 and x200.
  pointer-word-number-by-other-routes-224-units: the number comes from arithmetic, reflect, a generic noescape, two
    conversions, a variable, a []uintptr, or was taken before the struct was copied or the slice grown.
  pointer-marks-that-could-stay-12-forms: right accesses to plain storage made after many pointer variables died.
  pointer-word-eight-goroutines-12-forms: the forms from eight goroutines at once, tallies a form.
  pointer-memory-kept-through-number-174-lines: 14 kinds of kept pointers x 3 routes, single and from eight goroutines;
    PW_ONLY, PW_ROUTE, PW_G, PW_N select a kind, a route, the goroutines and the count.
  pointer-address-arithmetic-12-units, pointer-first-word-string-bytes-interface-13-units: as named.
  pointer-number-price, pointer-load-price: timing loops; their numbers differ from run to run (Release builds).

POINTER WORDS, SECOND ROUND (P5's word refusal, 2026-12-24 afternoon)
  pointer-plain-word-22-ways-356-units: a PLAIN word read and written as an unsafe.Pointer and as a uintptr through a
    number that comes about in 22 ways (round trip, reflect, slice header, SliceData, arithmetic, atomic, method value,
    noescape, Offsetof, bytes, a global), 8 operations, with and without a collection before. WU=<n> runs one unit.
    tab15.pl go.txt arm.txt [arm ...] prints the table (k as Go, W wrong, r refused, D died).
  pointer-answer-depends-on-neighbours: one large []uintptr read through the slice header's Data before and after the
    numbers of eight large neighbours are taken, and after its own. Go prints the same three answers three times.
  pointer-stale-numbers-one-and-eight-goroutines: numbers of pointer variables kept across collections, plain storage
    made afterwards, then the old numbers used; counts words of plain storage changed. Its second half (eight
    goroutines) ends in an Internal CLR error on the published 1.26.11.1 too. PW_G, PW_ROUNDS, PW_N.
  pointer-number-price-library-loops: ns for 20 library operations that may take a pointer's number (AES modes on 16
    bytes, slices.Insert, sync.Pool, json, reflect, maphash, sort.Slice, big.Int). PW_N scales the counts.

REFLECT AND ONE-WAY CHANNELS (C1's Call and Set cure, 2026-12-24)
  reflect-channel-direction-matrix-2652-units: 17 channel sources x 6 slot types x 26 kinds of slot. pr1gen3.pl writes
    main.go. cmpr2.pl go.txt name=file ... gives the cross table of classes (same, REFUSED = Go runs and the arm
    panics, THROUGH = Go panics and the arm runs, text, value); cls3.pl go pub base seat 'A | B | C' lists one class.
  reflect-channel-direction-copying-idioms: a copying library's clone over a struct with one-way channels in fields,
    slices, an array, maps and behind a pointer, and 20 other right uses; four lines that Go stops at the end.
  reflect-channel-direction-what-a-slot-holds: after reflect put a channel into a slot, its %T and which of the three
    channel types it asserts to. pr3gen.pl writes main.go.

LATER THE SAME DAY (P5's third commit, C1's ready seat, i9's stand-in seat)
pointer-field-reached-from-the-field-beside-it-108-units: a pointer field reached by arithmetic from a field beside
  it (plain field before it plus 8 and by Offsetof, plain field after it, string field after it, the element before
  in a slice, unsafe.Add with no number) x 9 operations x with and without a collection. Takes WU=<n> for one unit.
  tab19.pl go-output.txt arm.txt ... prints one row a route; k as Go, W wrong, r refused, D died.
pointer-conversion-price-15-loops: ns for one conversion to uintptr of 15 kinds of address. PW_N = conversions a
  loop, PW_REF=1 takes one pointer variable's number before the loops. Build it in Release. ptab.pl label=file,file
  ... prints the minimum of each line over the files of a label.
reflect-channel-direction-price: ns for Call, Method(i), Interface(), Set and SetMapIndex with a channel parameter
  beside the same with an int parameter.
panic-stand-ins-with-runtime-loaded and panic-stand-ins-no-imports: 17 run-time panics recovered and asked whether
  they are an error, have RuntimeError, what a type switch takes, again from eight goroutines, and again later. The
  second imports nothing and prints with println, so its lines are on stderr (go-output.txt is Go's stderr).

THE EVENING (G's declared interface, C5's StructOf, C4's panic frames, C1's func types)

reflect-declared-interface-matrix-92341-units: a Value got in 18 ways from a slot of 9 declared interface types, into
  15 slot types by 12 operations. Its first 513 lines are the sources (Kind, Type, addressable, settable). PG_FROM and
  PG_TO limit the second part. cmpg.pl crosses it with Go by line position (same, REFUSED, THROUGH, text, value) and
  with --by lists one class by operation, way and types.
reflect-declared-interface-libraries-25-lines: json, xml, gob, text/template, fmt, errors.As, and the idioms of a copier,
  a map decoder, an injector, a decorator and a mock, all over interface-typed Values.
structof-unexported-types-106-units, structof-internal-types-first-in-the-process-30-units,
  structof-types-an-exported-method-names-30-units: three modules of three packages each. WU=<n> runs one unit alone, so
  it is the first type the process makes; uncmp2.pl compares such a run with Go's lines. In the middle one no exported
  signature names the unexported types, so they stay internal in C#: that one is the test of the access.
panic-frames-134-units: what a deferred call sees during a panic (value, Callers with lines, Caller, Stack). Units 126 to
  134 end the process and run only with WU=<n>. PC_TIME=1 adds four prices.
panic-frames-library-callbacks-24-units: the same past logging deferred calls, library callbacks, reflect, method values.
callers-control-no-panic-7-lines: shows without any panic the two old differences the panic programs meet (a method
  value's extra frame; the line of a closure that is one return on its own line).
func-type-signatures-generator writes func-type-signatures-25-kinds-30-places/main.go (go run . <path of main.go>):
  func values of 25 func types (arrays of two lengths, one-way channels, nested funcs, named ones, controls) from 30
  places in plain code, and what %T, a type switch, assertions and reflect say. PF_KIND=<n> runs one kind.
func-value-prices: nanoseconds for an ordinary func value into an interface, a type switch, an assertion, reflect;
  beside it one with an array and one with a one-way channel. PF_N sets the loop.

LATER IN THE EVENING (C1's func types, final commit e192c9c767)
func-type-structof-two-written-structs-10-lines: the smallest program for the one thing found. Two written unnamed
  struct types that differ only in the array length of their func field, then reflect.StructOf for the second.
  Beside the program: Go's lines, the seat's, the base's and the published 1.26.11.1's. Lines 4 and 5 are the finding.
func-type-types-reflect-makes-128-lines: StructOf, SliceOf, MapOf, ChanOf, PointerTo, ArrayOf, FuncOf over such funcs,
  the func type taken from four places. The finding first showed here (four lines that panic on the seat only).
func-type-structof-no-written-structs-14-lines: the same question without the written struct types: seat = base.
func-type-generic-package-goroutines-26-lines: generic code, containers of any, another package, method values, nil funcs.
func-type-signatures-generator: a second argument "noswitch" writes the same program with a chain of assertions in
  place of the type switch, because 1.26.11.1 cannot build a type switch over two lengths of one array (CS8120).
  Go's output is the same for both forms.
panic-frames-134-units-variant-for-1.26.11.1: the panic program with two small changes 1.26.11.1 needs to build it.
fparts.pl: go old new: counts the PARTS of lines (split at " | ") that are right on old and wrong on new.

FOR JANUARY (C1's func types went back as one: rows 502, 507, 510)
func-type-one-literal-two-instantiations-8-lines: a func literal in generic code that captures nothing is ONE object
  for every instantiation whose type arguments differ only in an array length or a channel direction; so is,
  probably, a generic function used as a value. Go's lines only: it was NOT run on any converted tree (the runs
  were stopped when the rows went back). ORDER=three instantiates over three first. Line 7 asks whether a func
  can end with a text that neither place wrote.
func-type-two-places-15-lines: one func seen from generic code and from a place that writes the type out, slots of
  written and of made types, an interface value that already holds the func. Go's lines only, not run converted.
In func-type-generic-package-goroutines-26-lines the line "generic: a func literal made inside" is where it showed:
  base, first seat and cure outputs are beside the program.
What the cure 27136ff828 did reach, measured: the 10-line program 10 of 10 as Go; the 128-line program without its
  four panics; the 4,598-line program with no part right on the base or on the first seat and wrong on the cure
  (683 lines still differ, 791 on the first seat, 2,102 on the base); ArrayOf(n, t).Elem() == t still false.

H's GOEXIT (77188116e5 on 4adb592cc8)
goexit-panic-recovered-further-out-28-units: runtime.Goexit with panics and recovers around it, each unit in its own
  goroutine, printing the order of what happened. WU=<n> runs one unit; units 40, 41, 42 end the program and run
  only alone (Go's stdout and the first line of its stderr are beside the program). Unit 40 is a race between the
  crash and main's next line: do not gate on its stdout.
goexit-iterators-group-reflect-prices-15-units: the same through a loop over an iterator function, code like an
  errgroup, reflect.Call, a second Goexit; units 40-42 are main's Goexit and the deadlock report. PJ_TIME=1 prints
  ns a step for a defer, a panic and a goroutine with and without Goexit (PJ_N sets the count).
Both were also run with GO2CS_MN=1.

R's PARENTHESES AROUND A POINTER VARIABLE (fd976be289 on 4adb592cc8)
paren-pointer-twins-153-places: one template, two programs. In the template "@(" and ")@" stand around a variable
  that holds a pointer or has a type parameter's type; they become "(" and ")" in with-parentheses and nothing in
  without (perl: first ")@" to a token, then "@(", then both tokens to their text). Both print the same in Go. The
  gate: the converted main.cs and package_info.cs of the two are the same bytes, and both run as Go.
  The second template has two more shapes the converter cannot build with or without parentheses: range over a
  variable of a type parameter ~int, and len of a variable of S ~[]int | ~string.
  comments-and-parentheses-that-stay: comments between the parentheses, and (i), (p.next), (*p), (&d).

C1's TYPE OVER A NAMED ARRAY (eaed2e8369 on 2321e1c467): type E [3]int; type E2 E
named-array-over-named: three programs. identity-copies-reflect-16-units (seat 16 of 16; base 15), json-gob-7-units (seat 4 of 7,
  base 3; the three gob units panic on both, "SliceWindow: unsupported container", January), pointers-slices-8-units (8 of 8
  on both). 1.26.11.1 does not build the first one (the literal E2{1, 2, 3}).

G's STRUCT WITH ONE FIELD (J199, c4b12b65aa on 71a2cf6ed0)
one-field-struct-table-79-values-96-types: every value against every type through Convert, Set, Append, SetMapIndex as a value
  and as a key, a slice element, an array element, a StructOf field, a call's argument and a channel send; one line per pair,
  parts split at " | ". Go's output is 14 MB and is not kept here: go run . makes it. Run the converted program one value per
  process (pervalue.sh; PG_FROM and PG_TO), since 12 values end the process on seat and base alike (a slice converted to an
  array of another element type; a type over a struct converted to another package's struct). tcmp.pl go base seat counts
  the parts right on the base and wrong on the seat (0), cured (1,700), wrong on both (3,644, of which 3,478 are the text
  "[?]int" for an unnamed array in a panic's message).
one-field-struct-library-paths-14-units: json, gob, text/template, errors.As, fmt, atomic.Value, map[any] keys, typed calls,
  Copy, AppendSlice, Swapper, sort.Slice, Select. 14 of 14 as Go on seat and base.

THE UNION coord/t39-day 0f13cfcb6054 (rows 513, 515, 520 together)
named-array-over-named/over-defined-map-slice-chan-pointer-8-units: M2 over M1 map[string][2]int8, L2 over L [][2]int16, C2 over
  C chan [2]string, P2 over P *[2]float64, K2 over a map keyed by [2]int8, LL2 over [][2][3]int8, L3 over L2: %T, reflect,
  map[reflect.Type], identities, a 17-case type switch, values, conversions that keep the storage, reflect makes and sets,
  a holder. 8 of 8 as Go at the union. 1.26.11.1 does not build it (60 errors).
The other named-array programs and G's table at the union: as on their own seats; the table is byte for byte G's seat's.

P2's UNEXPORTED METHOD FROM AN EMBEDDED INTERFACE (ed11669c55 on 2321e1c467)
promoted-unexported-method: 62-units is the gate (seat 62 of 62 as Go; base 55): markers whose method is a struct's own, empty
  or not, by value and by pointer; a struct's own method over the embedded interface's; this package's method of the same
  name; nil holders, where Go panics; generic holders. pointer-cycles-10-units: seat 10 of 10, base 7.
  Two programs do not build on seat, base and 1.26.11.1 alike: own-empty-method-only-embed-does-not-build (10 lines) and the
  branching pointer cycle, which go2cs-gen refuses by name (GO2CS0003).

COORD's CURES, rows 521, 522, 526, 530 (generic code and copies): generic-containers-over-arrays
Six programs of containers people write, over [2]int, named arrays, a uuid-like [16]byte and structs with arrays. Every unit
runs under its own recover and prints one line; lcmp.pl go.txt first.txt second.txt says per unit who is as Go, pdiff.pl
shows the parts of one unit that differ. Each folder has Go's output and the outputs with the cures and before them.
for-1.26.11.1 holds the same programs cut to what the published tool builds (cutunits.pl): no pair[pt, [2]int] named in
non-generic code, links in slices. Its "cures-with-short-zero-switch" outputs are the cures' programs run with
GO2CS_SHORT_ARRAY_ZERO=1, so that the documented stop does not hide a unit.
reset-to-zero-11-units is the gate for January's J234: as Go before row 522, seven units wrong with it and in 1.26.11.1.

C2's ROW 524 (a type over another package's struct with arrays and no exported field): type-over-foreign-struct-with-hidden-arrays-13-units
13 of 13 as Go with it. Before it and in 1.26.11.1 the five types over a struct with hidden arrays do not compile (CS0192);
the two that built before (one exported field; no arrays) have the same generated file with and before.
sort-heap-list-deferred-methods-16-units: sort.Slice, sort.Sort, container/heap, container/list and a deferred, spawned or
  saved method of a type parameter own value: 16 of 16 as Go with the cures and before them (no 1.26.11.1 arm).

C4's ROW 533 (a variable the same assignment writes, and a named result, under P ~[3]int): array-type-parameter-swaps-and-named-results-50-forms
50 forms, each with [3]int and with a named array, fresh values for every unit: 99 of 100 lines as Go with it (the one is
the documented stop: a named result of a struct that holds P, with [3]int); 80 before it; 63 in 1.26.11.1.
ROW 531 (a function's own struct type beside the unnamed struct): own-struct-type-beside-unnamed-12-units
12 of 12 as Go with it; before it the program does not compile; for-1.26.11.1 is the same without the function type in
the type switch, which the published tool cannot write: 11 of 12 there.
