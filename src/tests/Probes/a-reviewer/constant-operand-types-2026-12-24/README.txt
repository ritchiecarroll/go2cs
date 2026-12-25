22 units: a narrow constant on the left of a shift by a variable, (uint8(200)+uint8(50)) << n, and large constants of a
type defined over int, const big Size = 1 << 40, in every place a value can go (any, a variadic, a generic, a map key,
a switch, a comparison, an array length, an index, a shift count, append).
With the cure (branch const-operand-types): 22 of 22 as Go. Without it: 11 units print something else, silently
(500 for 244; int where Size is held, so assertions, type switches, map keys and Stringer go wrong).
