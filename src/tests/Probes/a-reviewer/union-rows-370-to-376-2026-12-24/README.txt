Programs for the union of the night of 2026-12-23 to 24 (the cure of the ninth declaration find and the rows beside
it). Each folder is one Go module; go-output.txt is what `go run .` prints (three equal runs).

rn1  13 defined types over another package's struct whose promoted method lies in a THIRD package (unexported hops,
     aliases of a generic instance, a generic base, a generic struct with the method below it). Declarations only.
     Union: builds, as Go.
rn2  the same with calls. Union: two calls do not build (CS1929): z1.Pair() and z7.Pair(), the types with no entry
     for the method (an unexported hop, then two more packages, then a generic struct; an unexported alias of a
     generic instance embedded itself). go2cs 1.26.11.1 does not build lib3 at all.
rn3  rn2 without those two calls. Union: 9 of 9 lines as Go.
rq1  a pointer and a value converted to one interface by three packages, the type's own package publishing the
     adapter; interfaces in a folder named unlike its package, three folders down, plain, and generic.
     Union: 10 of 10 as Go, and all three packages use the published adapter.
rq2  the same where the type's own package converts nothing, so two packages each write an adapter of their own;
     and two packages named http with a ResponseError each. Union: 6 of 6 as Go. 1.26.11.1 does not build it.
rr1  reflect.Select and close over defined channel types, one adapter for an interface and its alias, lists of
     variadic funcs, func literals for defined generic func types, &s[i] of a type parameter's slice.
     Union: 11 of 11 as Go. 1.26.11.1 does not build it.
pv1  14 units of an array pointer made by a conversion over a struct, a field, a slice, a longer array, an integer.
     The train refuses 7 by name (the whole-array store and read through a view over a struct, a heap struct, an
     integer), the same before and after the seat that changed the pointer views; 1.26.11.1 has 11 off.
