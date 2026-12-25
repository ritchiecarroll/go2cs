Generated units of one `defer`, `go` or plain call of a value method each (generate.pl <seed> <count>; this is seed 1,
698 units that Go accepts). df3 is the module: main.go and what `go run .` prints. generate.pl writes strings.Join where
df3 has a join of its own (the published packages on the reviewer's machine had no go.strings); the units are the same.

With the cure for a deferred constant in a variadic tail: 32 units do not build, 13 are wrong (the receiver of a call
with more than 15 arguments is read when the call runs). Before the cure 59 did not build. go2cs 1.26.11.1: 495 right,
76 wrong, 127 not building. Right there and not right with the cure: units 0030 and 0455, both a `defer` through an
interface receiver with constant arguments:
    defer i.Mb(c8, 'a'+1)     c8 a typed byte constant, Mb(v ...byte)
    defer i.Ms("a" + "b")     Ms(v ...Str), Str a defined string
The lists beside this file name the units of each kind.

LATER THE SAME NIGHT. Two more cures followed (constant expressions and joined string literals reach the parameter's
type; a constant operation of a one- or two-byte type keeps that type). With the converter that holds both:
seed 1 (df3): 11 units do not build, 13 wrong; seed 2: 20 and 10; seed 4: 20 and 15. Right at go2cs 1.26.11.1 and not
right now: 0 on all three. The wrong units are all calls with more than 15 arguments (the receiver is read when the call
runs). seed2 and seed4 hold their units, Go's output and the lists; generate-seeds-2-3.pl <seed> 700 and
generate-seed-4.pl 4 900 (it reads more-pools.pl from the current folder) write them, before the units Go rejects are
taken out. The lists in the top folder are seed 1 with the FIRST cure only.
