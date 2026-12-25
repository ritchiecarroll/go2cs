methods-only: a generator of method declarations, written 2026-12-23 by the A reviewer.

WHAT IT ASKS: which method declarations does the published tool (1.26.11.1) build and run right that the train does not?

  go run . -lean -dense -touch -seed 41 -n 50 -out <dir> [-skip ZT003,ZT017]

One package: n types (plain and generic structs, defined int, slice, map, func and array types), each with two to five
methods from eight names (get set par res fun Each Len Add), by pointer or by value, with or without a defer, and now
and then a free function named <method>_<type> with a receiver-like first parameter. main prints the type of a function
(which reads the package's records for reflect) and calls everything once with zero values.

  -lean   leaves out what 1.26.11.1 does not build (an anonymous struct in a signature; a pointer receiver of a func type)
  -dense  three methods in four take the one parameter shape of their name, with array lengths of their own, so that
          receivers share C# parameter types
  -touch  bodies use their receiver (a field store, a closure, an address, a deferred closure); without it no receiver
          is ever passed as a box, and the generator finds nothing
  -skip   leaves types out, with everything that names them

HOW IT IS DRIVEN: generate; convert and build with the published tool; map every error line to the type token (ZT000)
in or above it and skip those types; repeat until it builds. Then convert and build what is left with the train, and
drop the same way: every type dropped there is a declaration the published tool builds and the train does not. Then
run both builds and Go and compare the three outputs.

RESULTS AT ebc533f895 (Windows, Debug):
  without -touch, seeds 1 2 3 (40 types), 21 22 (50, -lean), 31 (50, -lean -dense): everything the published tool builds,
    the train builds, and the outputs are Go's.
  with -touch, seed 41: the published tool builds all 50 types; the train refuses 11 of them, all GO2CS0003 (the array
    dims record of a generic pointer receiver's method whose key also matches another method of that name); the other
    39 build and print what Go prints.
See ../generic-receivers-array-parameter-2026-12-23 for the three smallest programs of that class.

MORE RESULTS AT ebc533f895, -lean -dense -touch, 50 types a seed, every type built by the published tool:
  seed 41: 11 refused   seed 42: 2   seed 43: 9   seed 44: 12   seed 45: 9      all GO2CS0003
  with those types left out, seeds 41 43 44 45 print what Go prints; seed 42 stops at the first %T of a function with
  "[GoParamDims] ... matches more than one method of that name and signature" (the run-time form of the same class).
