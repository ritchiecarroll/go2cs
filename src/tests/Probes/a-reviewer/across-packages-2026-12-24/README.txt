The call units and the conversion-site units across a package boundary: three packages in one module.
  lib   the defined types (Str, B, Dur, N, P, T with its value methods, the generic G, the interface IM, Rec, P2), their
        methods and the constants
  mid   types that embed lib's (E, EP, E2) and constants derived from lib's (Twice, MSec, Greeting, Flag, Word, Letter)
  main  the units: xcalls1 a deferred, started or plain call each; xsites1 a return, send, composite literal or
        comparison each
generator/: gen-calls.pl and gen-sites.pl <seed> <count> write a single-package program (they read pools-base.pl and
more-pools.pl from the current folder); split.pl <module> <out-dir> <a calls program for the declarations> reads it on
standard input and writes main.go, lib/lib.go and mid/mid.go. The units Go rejects, or that panic in Go, are then taken
out of main.go.

With the converter of the release's last commit, against go2cs 1.26.11.1:
  xcalls1, 890 units: now 855 right, 17 not building, 18 wrong (all calls with more than 15 arguments);
                      1.26.11.1 644 right, 44 wrong, 202 not building.
  xsites1, 890 units: now 880 right, 10 not building, none wrong; 1.26.11.1 854 right, 4 wrong, 32 not building.
Right at 1.26.11.1 and not right now: 0 in both. What does not build is what does not build inside one package.
