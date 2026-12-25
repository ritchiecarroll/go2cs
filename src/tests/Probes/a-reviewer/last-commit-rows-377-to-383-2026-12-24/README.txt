Programs for the last commit of the night of 2026-12-23 to 24 (rows 377 to 383). Each folder is one Go module;
go-output.txt is what `go run .` prints (three equal runs). "Before" is the same tree's converter one union earlier.

an1  generated (generate.pl <seed> <count>, then drop the units Go rejects): every integer type, plain and defined,
     against 32 constants of literal arithmetic in 23 binary and assignment forms; 1,605 units.
     Last commit: 4 units do not build, 0 wrong. Before: 12 do not build, 2 wrong. go2cs 1.26.11.1: 14 do not
     build, 3 wrong. The 4 left are one shape: a defined uintptr type against a constant near 2^31
     (u0867, u1525, u1848, u1919: CS0030 or CS0029, long to the defined type).
sw1  a switch with a concrete tag and interface labels (row 377). Last commit 10 of 10; before and 1.26.11.1 do
     not build it (CS0019).
tq1  a type that two packages of one name own, named in every position beside go/token (row 380).
     Last commit 29 of 29; before does not build (CS0234).
tq1n the same without go/token. Last commit 29 of 29; 1.26.11.1 does not build it.
lf1  a literal given to another package's ...any through 30 kinds of receiver, each argument reporting its dynamic
     type (row 380). Last commit 20 of 20; before and 1.26.11.1 do not build it (GO2CS0004).
zs1  slices of types without a size, resliced: made, literal, nil, appended, of an array (row 383).
     Last commit 10 of 10; before and 1.26.11.1 have 4 lines off (the nil slice resliced was not nil).
va1  append of variadic funcs to a defined list of them (row 379). Result: see the reviewer's last report.
