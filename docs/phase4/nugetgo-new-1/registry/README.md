# The registry rows of the first new packages

For the repository `ritchiecarroll/nugetgo`, at its `main` abf609f. Two pull requests, in this order, since a change of the rows alone is
what its checks expect ([runbook 5](../../../NugetgoPublish.md#5-the-registry-row-owner-through-the-nugetgo-repositorys-ci)):

1. `1-releases.patch`: `cmd/sitegen/go2cs-releases.txt` gains 1.26.11.1 and 1.26.12.1, the two releases of `go.*` it did not have.
2. `2-rows.patch`: 13 rows in `v1/mappings.txt`, each `community`. Two versions of multierr share one row.

`git apply <file>` in a checkout of that repository. The platform to state in the second pull request is `linux/amd64`: check 4(c) below
was run with it.

## The checks, run on 2026-12-27 on linux/amd64

| Check | Result |
|---|---|
| 1, lint and site build | 22 mappings validated |
| 2 to 4(b), before patch 1 | 13 of 13 fail at 4(b): release 1.26.12.1 is not listed |
| 2 to 4(b), after patch 1 | 13 of 13 pass |
| 4(c), a fresh conversion | 14 of 14 packages: `source-metadata.txt` is the same byte for byte |

For 4(c) each package was read from nuget.org, its module converted with the published go2cs 1.26.12.1 (`-recurse=nuget`), and
`internal/gensourcemeta`, built at the tag `nuget-1.26.12.1`, wrote the description again. The runbook names a converter built at the
tag; that one refuses NuGet references, which are the released tool's. `github.com/pkg/errors` has no `go.mod`, so it got the one
line that the Go module proxy serves for it.
