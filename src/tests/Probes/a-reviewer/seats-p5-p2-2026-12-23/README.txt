Programs for P5's branch 79d10d1ba0 and P2's rows 333 and 339, reviewer, 2026-12-23. Windows, Debug.

lp1   16 loops whose condition or post takes the variable's address. As Go at ebf56b05b7 with and without P5's change;
      2 of 16 lines off at 1.26.11.1.
in1   imports named any, slice, array and channel. 8 error sites at 1.26.11.1 and at ebf56b05b7; with P5's change it
      builds and prints what Go prints.
al1   structs over another package's struct that embeds an interface through an alias. Does not build at 1.26.11.1, at
      ebc533f895 or at ebf56b05b7 (the same 11 sites before and after row 339).
al2   the smallest program of its first class: a pointer embed of another package's struct, which embeds its own
      interface through an alias of ANOTHER NAME. The generated implementation names a member after the interface
      (Named) where the field has the alias's name (Own): CS0103, CS1061. At 1.26.11.1 the library itself is CS0106.
al3   the smallest of its second class: an alias of an UNNAMED interface embedded in another package's struct; the
      promoted method is not found (CS1061). At 1.26.11.1 the library itself is CS0120.
