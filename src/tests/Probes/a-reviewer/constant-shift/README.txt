constant-shift: a generator of constant arithmetic around a shift of literals by a named untyped constant,
written 2026-12-23 by the A reviewer for P5's branch (79d10d1ba0).

  go run . -seed 1 -n 1600 -out <dir> -module sh1

One unit a function, one output line a unit: an expression such as 1<<b30 * 3 or (1<<b8 + 1<<b1) >> b1 in one of 22
places (a declaration, an operand on either side, a comparison, an argument, an element, a typed constant, a compound
assignment, a conversion, a shift by a variable, a struct field, an array element, a return, a division, a map key, a
case, an untyped constant, a float) for one of 17 types (the integer types, uintptr, and named types over them) and one
of 14 shift counts. The generator type-checks what it writes and leaves out every unit Go rejects (a constant that
overflows its type), so the program always compiles. dropunits.pl leaves listed units out of a written program.

SEED 1, 1,057 units (Windows, Debug):
  1.26.11.1 (published):            186 units do not build; of the 871 that do, 2 print another value than Go.
  ebf56b05b7 (train 39 assembly):   149 do not build (every one red at 1.26.11.1 too); of the 908 that do, 3 are off.
  ebf56b05b7 with P5's 79d10d1ba0:   22 do not build (every one red before); of the 1,035 that do, 5 are off:
     the 3 from before, and u0497 and u0637, which were red builds before:
        const b30 = 30
        var v uint64 = 1 << b30 * 3      // Go 3221225472; written (uint64)((1 << (int)(b30)) * 3) = 18446744072635809792
  The older three: u1571 (1 << b30 * 3) ^ x, x a uintptr (off at 1.26.11.1 too); u0544 var v UP = ((2 + 1<<b30) * 2) >> n;
  u0334 var v float64 = ^(1 << b63).
The three id lists are beside the program.
