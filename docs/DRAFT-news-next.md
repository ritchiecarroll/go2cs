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

## Breaking changes

- SEAT claude/g-yaml-vn-namespace — **A package whose import path ends in a version keeps that directory in its C#
  namespace.** Two majors of one package are both `package yaml` under one parent, so they were one C# type, and a
  program that reached both, as `k8s.io/kube-openapi` does through `k8s.io/apimachinery`, stopped with CS0433. Each
  major is now its own type:

  | Import path | Was | Is |
  |---|---|---|
  | `gopkg.in/yaml.v3` (a `name.vN` suffix) | `go.gopkg.@in.yaml_package` | `go.gopkg.@in.yaml.v3.yaml_package` |
  | `go.yaml.in/yaml/v3` (a `/vN` module major) | `go.go.yaml.@in.yaml.yaml_package` | `go.go.yaml.@in.yaml.v3.yaml_package` |
  | `math/rand/v2` (the standard library's one) | `go.math.rand.rand_package` | `go.math.rand.v2.rand_package` |

  Converted Go code still reads `yaml.Marshal` and `rand.N`, and re-converts clean. C# written by hand that names the
  old spelling must name the new one, and an assembly built against `math/rand/v2` or a package that uses its types
  must be rebuilt. Assembly and NuGet package names do not change. See
  [package conversion](ConversionStrategies-Reference/package-conversion.md#a-package-named-differently-from-its-directory-keeps-the-directory-in-its-namespace).
  <!-- 2026-12-10 (G): YAML-VN-NAMESPACE-COLLISION, COORD's ruling D1, train T34 by default; converter commit
       10e5a22d14 on claude/g-yaml-vn-namespace (the mark SEAT: a seat branch, not yet on a train). Red row
       VersionedPackagePaths; TestVersionTailedPackagesKeepTheirDirectory. The "was" spellings are master 85f14bbaf4's
       emission: go.yaml.in/yaml/v2 and /v3 both declared `namespace go.go.yaml.@in.yaml;` with class yaml_package,
       and gopkg.in/yaml.v2 and yaml.v3 both `namespace go.gopkg.@in;`. -->
