Generated units of one conversion site each: a constant or a value of a defined type at a return, at a channel send, in
the fields and elements of a composite literal, and at a comparison with an interface or a defined type.
generate.pl <seed> <count> reads pools-base.pl and more-pools.pl from the current folder and writes main.go; the units Go
rejects are then taken out. seed1 is 1,170 units with Go's output.

Seed 1 with the converter of the release's last commit: 1,141 right, 29 not building, none wrong. go2cs 1.26.11.1:
1,101 right, 6 wrong, 63 not building. Right at 1.26.11.1 and not right now: 0. The 29 are two roots: `4.0 / 2` where an
int64 is wanted, and joined or parenthesised string literals where a defined string is wanted in a tuple assignment, a
return of several results and a closure's arguments.

Seed 2, 1,174 units: now 1,143 right, 31 not building (the same two roots), none wrong; 1.26.11.1: 1,109 right, 7 wrong,
58 not building. Right at 1.26.11.1 and not right now: 0.
