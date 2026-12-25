A generic type named through a generic whose own constraint asks for more than the type's:
  type Holder[S Labeler] struct{ ... };  func Hold[S Both](s ...S) *Holder[S]     (Both has Labeler's method and more)
Every place that names *Holder[tag] must name one type: assertions, type switches, assignments, printed names.

all-43-units/                three packages (lib, mid, main). Units 1-25 the basic forms, 26-32 bridged constraints,
                             methods, maps, channels, type switches inside the library, 33-38 interface type arguments
                             and constraints written in place, 39-41 unexported constraints (also one name in two
                             packages), 44-46 printed names, the pointer-method idiom, a generic interface.
embedding-only-31-units/     the same program where every constraint is related by embedding, fields renamed: the form
                             go2cs 1.26.11.1 can build (without unit 27 and the two pointer-argument units).
stores-only-type/            12 lines, one package: a generic type that only stores its T, built by a generic whose
                             constraint has the same method without embedding it.

Measured on the release's last commit plus the cure (two commits on the branch r-jan-inline-constraint):
  all 43 units as Go.  embedding-only: 1.26.11.1 27 right and 3 not building; with the cure 30 right; the last commit
  without the cure does not build it (CS0029 in lib).
Still not building, the same before the cure (loud): stores-only-type (CS0314); an interface written at the call as a
type argument, lib.Same[interface{ Label() string }](...) (refused, GO2CS2013); a constraint with a type set and a
method, interface{ ~int | ~int64; Label() string }, used with Holder (CS0305, or refused when written in place).

LATER THE SAME MORNING: generic aliases.
aliases-10-units/                 three packages: type Alias[S Labeler] = Holder[S] used under [S Both] as a literal, a
                                  result, a typed variable, in assertions and type-switch cases; an alias of an alias,
                                  of a pointer, a slice, a map; Tagged[S] = Pair[S, Tag], Swapped, Twice; a second
                                  package's aliases over lib's types; main's own.
alias-assertion-one-package/      the assertion and the switch case alone, one package.
alias-in-main-over-lib/           main's own alias over another package's type, beside the plain name.
On the release's final converter: all as Go. Before the last two converter commits the 10-unit program did not build
(CS0314 in mid, then an unresolved witness, CS0246, in main and in lib's assertions).
Not run: a plain alias declared inside a generic function; a generic alias as a type argument of another generic.

AFTER THE RELEASE COMMIT WAS NAMED (its converter):
local-aliases-and-alias-arguments/              a plain alias declared inside a generic function over the function's own
                                                S (also of an alias, of a slice, in an assertion and a type switch), and a
                                                generic alias as a type argument of another generic (Wrap[Alias[S]],
                                                List[Alias[S]], Two[Alias[S], int], a func type), in the library and in
                                                main: 6 of 6 units as Go.
with-pointer-to-holder-arguments-refused/       the same with Holder[*Alias[S]] and Pair[*Alias[S], S]: refused, GO2CS2013
                                                ("the pointer is to a generic type that takes shape witnesses itself"),
                                                with or without the alias, before and after.
