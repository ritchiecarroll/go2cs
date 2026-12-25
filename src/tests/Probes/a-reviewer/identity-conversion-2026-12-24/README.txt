A conversion to a defined number type whose operand has that type already, Dur(d + s) * 2: the conversion is not
written out, and its parentheses must stay.
ic1  22 units: left and right of every operator, under and over a unary operator, before a method call, nested, as a
     whole expression, as an index and slice bounds, in conditions, compound assignments, over constants, shifts,
     fields, a receive, in a generic.
ic2  10 lines: the unary forms over the unsigned and narrow defined types, float32 and complex128.
With the cure (branch c1-jan-identity-conversion): all as Go. Without it: 16 of the 20 units of ic1 that build print
something else, silently, and the method-call forms do not build.
