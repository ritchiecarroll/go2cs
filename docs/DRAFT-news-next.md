# DRAFT — the go.* release notes after 1.26.11.2

<!-- DRAFT for owner and COORD review, started 2026-12-08 by COORD's hop fork on coord/hop-1.26.12 (base master
     1053fcf9ce), on the precedent of the draft that became the 1.26.11.2 entry (d4e8291bec, moved into docs/NEWS.md by
     f9607b7984). Nothing here is published. The release this draft is for is the first one built from Go 1.26.12; its
     version number and date are set at release. Every bullet opens with a status mark: LANDED <sha> is on master;
     HOP <branch> is on the hop branch and lands with it. At release, drop the marks and merge what is left into the
     entry's prose (GoCorpusMigration.md, the release ritual, item 1). Each bullet names its source in an HTML comment
     beside it. -->

- HOP coord/hop-1.26.12 — **The standard library moves to Go 1.26.12**, Go's December 2026 security release. The
  converted `mime`, `mime/multipart`, `net/http`, `net/http/httputil`, `crypto/tls`, `net`, `time` and `internal/poll`
  carry Go's fixes, and media-type parsing now lives in a new package, `internal/mediatype`, as it does in Go.
  <!-- Upstream delta go1.26.11..go1.26.12 (the hop's prediction, H3's population commit); H5's emission commit. -->
- HOP coord/hop-1.26.12 — **`crypto/tls` prefers P-384 among the classical key exchanges.** As in Go 1.26.12, a
  default `Config` now orders the classical curves P-384, P-521, X25519, P-256 (after the post-quantum hybrids);
  `GODEBUG=tlsdemote256ecc=0` restores X25519 and P-256 first.
  <!-- src/crypto/tls/defaults.go, go1.26.11 -> go1.26.12, defaultCurvePreferences and the tlsdemote256ecc setting;
       COORD's ruling on the hop fork's milestone: a user-visible behaviour change owes one line here. -->
- HOP coord/hop-1.26.12 — **`go2cs -cgo` follows Go 1.26.12's checks on `#cgo` linker flags.** `CGO_LDFLAGS_ALLOW` now
  also admits a linker input, search directory or `-Wl,--just-symbols` file it matches, and embedded LLVM bitcode
  sections in an object file are no longer refused, as in `go build`.
  <!-- src/go2cs/cgoFlagSecurity.go, the port of src/cmd/go/internal/work/security.go at go1.26.12 (b36498573c). -->
- T33 claude/i9-func-sig-string — **`reflect` prints the lengths of a func type's array parameters and results.**
  `Type.String()` and `%T` of an unnamed func type printed each array parameter or result as `[]T`, so
  `func([2]int) [3]int` read `func([]int) []int`, though `In` and `Out` already answered the lengths. They now print
  Go's spelling, including a func-typed parameter's own signature and a type built by `reflect.FuncOf`. Five
  positions still carry no length, so `Len` refuses there and the spelling stays `[]T`: a method value's parameters
  and results, an array inside a slice, map or channel parameter or result, a variadic element, a map parameter's
  key, and a nil func value's parameters and results. KnownIssues now lists them beside the refusal.
  <!-- The mark: COORD's ruling of 2026-12-10 routed this to T33 if it is READY before assembly, else to T34; the mark
       follows the train it lands on. Source: row ReflectFuncTypeStringDims (red at master on 18 of 20 lines, matching
       go run once cured) and the cure in golib's goFuncTypeString with rtype.String's cargo. A position whose
       descriptor carries no length still prints []T; that spelling is queued item C beside the dims-less refusal in
       KnownIssues. Found by the i9 MAKEFUNC re-check's FuncOf probe. -->

**Known issues.**

- T33 claude/i9-atlas-named-refusals-ki — **`github.com/pelletier/go-toml/v2`, `github.com/json-iterator/go` and
  `github.com/modern-go/reflect2` stop with a named refusal.** go-toml's `Unmarshal` panics by name (`Marshal`
  works). json-iterator works only for a flat struct of `int64`, `string` and interface fields: `int` and
  defined-integer fields, pointer fields and slices panic by name, and a map ends the program, as reflect2's
  `UnsafeStructField.Set` does. Each uses `unsafe` in a way .NET cannot serve, on the JIT and under Native AOT. Use
  `github.com/BurntSushi/toml`, `encoding/json` and `reflect` instead; a program that reaches go-toml through viper
  or gin has no workaround yet ([Known issues](KnownIssues.md#go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal)).
  <!-- The mark: COORD's ruling ATLAS-NAMED-REFUSALS-KI of 2026-12-10, T33 if READY before assembly. Source: AOT reach
       batch 6 (master 85f14bbaf4), the three JIT-RED+AOT-RED cases, pinned by row AtlasNamedRefusals. The section
       heading is new in this draft; the release entry's own Known issues list is where it merges at release. -->
