declarations-only: a generator of type declarations, written 2026-12-23 by the A reviewer.

WHAT IT ASKS: which declarations does the published tool (1.26.11.1) build that the train does not? Nothing is used.

  go run . [-lean] -seed 2 -n 60 -module dg -out <dir> [-skip YT031,xt004]

Three packages (lib2; lib imports lib2; main imports both), each with a fixed pool (interfaces exported and not, an
alias of each, a generic interface, concrete types, a generic struct, a defined int, an error type) and n random types
with unique tokens (XT000/xt000 in lib2, YT/yt in lib, ZT/zt in main): structs with one to three embeds (own and
foreign interfaces, error, any, fmt.Stringer, int, string, concrete types by value and by pointer, earlier generated
types, generic instantiations), named fields and own methods that collide with promoted names, generic structs,
aliases, and defined types over earlier types. -lean leaves an instantiated generic interface and an alias of an
interface out of the pool, which 1.26.11.1 does not build, so that more types survive it.

It is driven as methods-only is (see its README), without the run.

RESULTS (Windows, Debug):
  at ce847d783c: seed 1 (53 types survive the published tool): all build. Seed 2 (59): one red, YT031, the defined
    type over a struct that promotes a method of another package's hidden interface (see
    ../defined-over-hidden-promotion-2026-12-23). Lean seeds 11 12 13 (104, 162, 90 types): all build.
  at ebc533f895: seeds 1 and 2 and lean seeds 11 12 13 15 (53, 59, 104, 162, 90, 123 types): all build.
  at ebc533f895, more: lean seeds 17 and 18 (100 and 138 types) and seed 4 (41 types): all build.
