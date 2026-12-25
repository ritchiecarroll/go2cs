embed-names, 2026-12-23: attack on seat 0d33bfe165 (one commit on dd13a45f23), the 6 lines at the head of
qualifyPackageReference that leave a name without a dot bare on an embed line.

gen-m1.sh  module m1: a builtin (error, string, any, rune, uintptr, bool, int, float64) embedded by value and by
           pointer in packages under a path segment spelled as the builtin's C# name; three variants a segment:
           only (the struct alone), use (a constructor and a method that do not write the type), full (a method
           that returns the type). Plus m1/side, a sibling that imports m1/error/only and embeds error.
gen-m2.sh  module m2: names of another package that could arrive without a dot: dot import, aliases of a foreign
           type, of a foreign generic and of composites, an own generic with a foreign argument, local types.
gen-m3.sh  module m3: own types named as standard library packages, System namespaces and golib names, in paths
           with those segments, by pointer and by value, beside real foreign embeds.

*-build.txt  one line a package and side: A = base converter (dd13a45f23), B = seat converter (0d33bfe165),
             same library tree (the seat's), Windows, Debug, one build at a time.
run2.txt     seat side only: main of m3 and of m2 without its three packages that build on neither side,
             three runs each against Go's output (go-*.txt).

Result: m1 error, string and uintptr (only, use) and m1/side build at A and not at B (CS0118): the regression.
m3's four packages and m2's inner/outer/loc fail at A and build at B and equal Go: the cure. No changed line
builds on both sides, so nothing changed its meaning.

Second read, the cure 51d09273a1 (side C in m4-build.txt; A is still the base dd13a45f23):
gen-m4.sh  module m4: aliases of builtins under folders named as the builtins; an alias named as a folder of its
           path (of a builtin, an own type, a foreign type, a generic); local types in a function, a method of a
           generic type, a closure and a generic function; own and foreign generics with own and foreign
           arguments; a tested package with own types in its test file and in the external test.
           m4-storage_test-second-form.go.txt replaces registry/storage/storage_test.go for the test-mode run
           (test-file types named as folders of the path).
Result at C: m1 is byte-identical to the base on all 25 packages (the builtin regression is gone); m2 and m3 are
byte-identical to the seat 0d33bfe165 (the cure is kept). m4: registry/storage and the local types fail at A and
build at C; the main without the alias packages equals Go; test mode validates 2 tests against go test.
Fails on both sides, older: an alias under a folder of its own name (als1, als2, als3, als5).
