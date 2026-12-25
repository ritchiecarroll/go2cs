Probe modules for "an interface below a struct embed is recorded only where its field's name reaches it"
(reviewer, 2026-12-23; seat ea791b7260 read against 856bc00890's converter)

m8/   One library (lib), a second one (other) and ten small programs, each its own main package.
      <name>.go1.txt beside the folders is Go's output of that program (go run ./<name>, three runs identical).
      s1a  another package's struct embeds the predeclared error (value, pointer, beside an exported interface, deeper)
      s1b  another package's struct embeds an exported interface under an unexported alias
      s1c  another package's struct embeds its own unexported interface
      s1d  a field of the interface's name beside the pointer embed that carries the interface
      s1e  a method of the interface's name on the struct above
      s1f  two deep fields of one name, of two interfaces
      s1g  a plain field of the interface's name on the struct above
      k1   kept: a hidden struct of another package on the way, an exported interface below it
      k2   kept: own wraps, a pointer on the way, a deeper field met first, an alias, own error, a partial shape
      k3   kept: generic interfaces and generic structs on the way
      m8-result-at-ea791b7260.txt: every program at the seat (Windows, Debug). s1a, s1b, s1c, k1, k2, k3 print
      Go's lines. s1d, s1e, s1f, s1g do not build: the declaration does, a call of the promoted method does not
      (CS1929). The published 1.26.11.1 gives the same errors at the same calls.
      m8-result-at-856bc00890-changed-packages-only.txt: the six packages whose emission the seat changes, before it.

m8t/  The same library and a package tv with an in-package test file and an external test file, for -tests.
      go test ./tv passes. Converted with -tests by both converters, the only records that go are the three over
      a field that cannot be named (inB/error, extB/error, extBn/Namer).

To run at the published version the library needs Bn (the unexported alias) and the generic hidden struct
(midG, BoxG) taken out: 1.26.11.1 does not build either declaration.
