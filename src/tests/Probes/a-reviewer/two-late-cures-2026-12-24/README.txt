Programs for the two cures that came after the last commit of the night of 2026-12-23 to 24. Each folder is one Go
module; go-output.txt is what `go run .` prints (three equal runs).

sg1  generated (generate.pl <seed> <count>; this is seed 1, 500 units): one switch a unit, most with fallthroughs,
     with labels that do not exclude one another, 10 values of x a unit, every label and clause writing a trace.
     Before the switch cure: 151 units off. With it: 10 off (units-off-after-the-cure.txt), none of them new.
     The ten have one root: a clause that holds a fallthrough and leaves by `break` first.
       switch { case x > 5: a(); if x == 7 { break }; fallthrough; case x > 4: b() }        x = 7: Go a; go2cs a, b
       switch { case x%2 == 1: a(); if x%3 == 0 { break }; fallthrough; case x < 8: b(); case x < 8, x < 6: c() }
                                                                                       x = 3: Go a; go2cs a, c
hd1  24 lines of one word of an interface's header stored at a time. Before the header cure 18 off, with it 9;
     go2cs 1.26.11.1 stops by name on all 24.
     With the cure: lines 10, 11, 14 keep the old value silently (one store, kinds that do not fit); lines 20 to 22
     are refused by name (the same word stored twice before the other); lines 4 to 6 show that the interface holds
     a copy of the memory at the word, where Go's points at it.
hd2  6 lines: the Data word read back is not the pointer stored (lines 1, 2); a second store over numbers of
     another size is refused by name (line 4).
