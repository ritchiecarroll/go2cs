# One form for the pages of the conversion repositories

Drafts of 2026-12-27. Each folder has the texts for one repository: `README.md` is the repository's main page, and
`package-README.md` is the page inside its NuGet package (`nuget/README.md` in the repository). The package's text goes
into the next version of the package, because a published one cannot change.

## What the pages had before

| | The 22 repositories of packages | Their package pages | sqlite-cs, go-sqlite3-cs, typescript-go-cs, client-go-cs |
|:--|:--|:--|:--|
| Badge "converted by go2cs" | none | all | all |
| Badges Tests, C# Source, Go module, go2cs | none | all | none |
| What it is, and that it is unofficial | all | all | all |
| Install | none (the package is named) | none | not said that there is no package, but in go-sqlite3-cs |
| Example | none | none | client-go-cs; a demo to run in the others |
| What was tested | inside "Provenance" | a badge; in five also a sentence | all, as "Status" |
| Release of go2cs and Go | inside "NuGet" and "Provenance" | all | all |
| Differences and limits | uuid-cs, sync-cs, testify-cs and pkg-errors-cs, inside "Provenance" | seven of them, in part | all, inside "Status" |
| Convert it yourself | the command, without its steps | none | all, as "Reproduce" |
| License | all but hashset-cs | all | all |
| Thanks to the authors | none | none | none |

## The minimum set, in this order

1. All five badges: converted by go2cs, Tests, C# Source, Go module, go2cs.
2. What it is, that it is unofficial, and what new C# code has for the same work, where .NET has it itself.
3. Install.
4. Example: a short program and its output.
5. What was tested, with its numbers, date and release. The package's page leaves the numbers to its Tests badge, which
   the pack writes for each version.
6. Versions. On the package's page the generated block has them.
7. Differences and limits: first those of this module, then those of every conversion.
8. Convert it yourself.
9. License and thanks.

A repository keeps its own sections besides: what is in it, how it was made, and, always last, the offer to the module's
maintainers.

## How the texts were checked

All on linux/amd64 on 2026-12-27, with go2cs 1.26.12.1 from nuget.org.

- Every example was taken out of the finished page, built and run, and its output compared with the page's. The nine
  packages on nuget.org were used from there; the thirteen others from the source in their repositories.
- Every recipe in "Convert it yourself" of the 22 was run, and what it wrote was built.
- `Test-NugetgoConversionReadme`, `Test-NugetgoReadme` and `Test-NugetgoReadmeFence` accept every page.

The four big proofs have no package, so they have one page each. It is their own text, moved into the order above, with the
four missing badges, a sentence on installing, the versions as a table and the thanks added; their own sections follow.

- The demos of sqlite-cs and go-sqlite3-cs and the type checker of typescript-go-cs were built from the published trees and
  run, and the pages show that output.
- The demo of client-go-cs was not repeated: it needs 33 minutes and 3.3 GB. Its page has the readings of lane P4, of
  2026-12-26 and 27. The
  conversions of the four were not repeated either.

## The second set of packages

`gorilla-websocket-cs/` and `pq-cs/` were made and checked like the 22, from the kits of 2026-12-26. pq's example was run
without a server, and its page says what it needs. `mysql-cs/parts.md` has the example, the limit and the recipe for a kit that
is still to come.
