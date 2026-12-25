Programs for P1's four golib commits (14da7f0cfd over ce847d783c), reviewer, 2026-12-23. Windows, Debug.
Each folder: the module, go1.txt (Go's output, 3 identical runs), and this runtime library's output before and after.

pa1   18 units of a page store over a []byte through a pointer to a struct (bbolt's shapes).
      before 15 of 19 lines off (11 silent: writes through a view lost); after 3 off, all loud and loud before.
pa2   a mapped view under *[0xFFFFFFFFFFFF]byte, and memory at a 4 GiB base (Windows only).
      before 10 of 15 off; after 4 off (slicing the long pointer itself, and %p of the base before the cast).
      The published 1.26.11.1 stops at the cast.
pa3   &d[i] through the long pointer at five bases: the base's alignment does not matter after the change;
      %p of the base before the cast does (older, the same at 1.26.11.1), and a read through a struct field
      is written another way than a read through a local and is refused by name.
rv1   runtime.Version (go1.26.12 after; empty at 1.26.11.1) and the %p case on a *[1<<20]byte.
