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
- T33 claude/h-gen-atlas-klog-cbor — **A struct named like the struct it embeds satisfies an interface from another
  package.** For `type Buffer struct{ bytes.Buffer }` in one package, `var w io.Writer = &b` in another (k8s.io/klog's
  internal `buffer.Buffer`) now compiles and runs as in Go. Before, the adapter failed with CS1929. A promoted method with
  a pointer-box receiver (`String` through `fmt.Stringer`) still does not bind through a foreign value embed: F1b.
  <!-- go2cs-gen StructDeclarationSyntaxExtensions.GetForeignValueEmbeds, behavioral row ForeignSameNameValueEmbedIface;
       COORD's GEN-ATLAS-KLOG-CBOR, 2026-12-10, F1 of i9's atlas batch 6. -->
- T33 claude/h-gen-atlas-klog-cbor — **A struct type named `field` can be embedded.** For `type field struct{ name
  string }` embedded in another struct (fxamacker/cbor's `encodingField` and `decodingField`), the promoted
  `x.name` now compiles. Before, each promoted field failed with CS8145, because inside a C# 14 property accessor
  `field` is the contextual backing-field keyword.
  <!-- go2cs-gen StructTypeTemplate.AccessorHop, behavioral row EmbeddedStructNamedField; COORD's GEN-ATLAS-KLOG-CBOR,
       2026-12-10, F3 of i9's atlas batch 6. -->
