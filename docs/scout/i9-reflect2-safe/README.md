# Scout: json-iterator v1.1.12 over a reflect-backed reflect2 v1.0.2 (i9, report only)

Scratch material for COORD's safe-mode scout. Not a seat; this branch is never merged.

## Files

- `reflect2-v1.0.2-safe.patch`: the fork, as a unified diff against pristine
  `github.com/modern-go/reflect2@v1.0.2` (Apache-2.0, modern-go). Apply inside a writable copy with
  `patch -p1 -E < reflect2-v1.0.2-safe.patch` (`-E` removes `go_below_118.go`). Verified: patching a pristine copy reproduces
  the measured fork byte for byte.
- `probe-addr_test.go.txt`: the 11-test pure-Go probe that pins the golib gaps (rename to `probe_test.go` in a
  module `probeaddr`). Under Go 1.26.11 all 11 pass.

## Union recipe (the converter the numbers came from)

```
git worktree add --detach <tree> 7c02fed8770243fbadf09142d0832b6453330e62
git -C <tree> merge --no-gpg-sign b96d3c26a9d7c2d7cb2a3c8ce2a2eeac7e9212d6
git -C <tree> merge --no-gpg-sign e62ee17e391f3225c31119d3a59b596766438f4c
git -C <tree> merge --no-gpg-sign ecc9cf255eca1911008389193f7895d8c659c081
#   conflicts only in docs/ConversionStrategies-Reference/struct-embedding.md: resolved --ours
git -C <tree> checkout --ours docs/ConversionStrategies-Reference/struct-embedding.md && git -C <tree> add docs/ConversionStrategies-Reference/struct-embedding.md && git -C <tree> commit --no-gpg-sign --no-edit
cd <tree>/src/go2cs && go build -o go2cs.exe .
```

## Module with the fork

Copy `github.com/json-iterator/go@v1.1.12` from the module cache to `<mod>` (make it writable), copy pristine reflect2
v1.0.2 to `<mod>/../reflect2-fork` and apply the patch there, then append to `<mod>/go.mod`:

```
replace github.com/modern-go/reflect2 => ../reflect2-fork
```

## Command (Go 1.26.11 first on PATH, GOTOOLCHAIN=local, GOMAXPROCS=4)

```
go2cs.exe -tests -recurse -test-action all -test-timeout 10m -test-build-maxcpu 4 -go2cspath <tree>\src <mod> <out>
```

Results land in `<out>/src/github.com/json-iterator/go/<pkg>/go2cs_test_comparison.json`. Use `-test-action all`: `compare`
alone needs an existing test manifest.
