# Lane H's hunt programs, 2026-11-30

Small Go programs written during the 2026-11-30 hunt for ordinary Go that go2cs did not convert right. Each is Go
source only, written for this hunt (no third-party source: a comment that names an outside project names the shape
it was modelled on). They are kept as regression cover; after .5 they are folded into a few multi-file behavioral
projects, one per area.

Every program runs under Go (go1.26.11) with exit code 0.

## Base and command

Base: master `4e3850f0b8` (train 21). Each program was converted, built and run against that tree, one at a time,
with the converter built from it at go1.26.11:

```
go2cs -recurse -go2cspath <repo>/src <program-dir> <output-dir>
dotnet build <output-dir>/src/<module>/<module>.csproj -c Debug -p:go2csPath=<repo>/src/
```

The built program's output was compared with `go run .` in the program's directory.

## Results at the base

| Area / program | Result at `4e3850f0b8` | Cured or disclosed by |
|---|---|---|
| walls/named-const-cross-pkg | does not build: CS9342 x6 | claude/h-named-const-compare, RED af04b494d9 (NamedStringUntypedConstCompare) |
| walls/generic-array-type-switch | does not build: CS8120 x8 | claude/h-docker-walls, RED 7cfb7e6310 (TypeSwitchArrayLength) |
| walls/named-foreign-basic | does not build: CS0019 x2, CS0030 x2 | claude/h-named-foreign-basic, RED bb755605c1 (NamedForeignBasicBase) |
| walls/named-foreign-basic-chain | does not build: CS0030 x8, CS0315 x2 | claude/h-named-foreign-basic, RED bb755605c1 |
| walls/indexer-and-fileinfo-record | does not build: CS0106 x10 (the promoted record; the Indexer half is behind it) | claude/h-promoted-pointer-record, RED fb080aeea4; the Indexer half claude/h-generic-slice-bound, RED fb840b76c6 |
| walls/defined-error | does not build: CS0246 x2 | claude/h-wall7-defined-error, RED 2d02f6057c (DefinedInterfaceOverNamed) |
| embedding/promoted-record-os | does not build: CS0106 x10 | claude/h-promoted-pointer-record, RED fb080aeea4 (PromotedInterfacePointerRecord) |
| embedding/promoted-record-alias | does not build: CS0106 x10 | claude/h-promoted-pointer-record, RED fb080aeea4 |
| embedding/promoted-record-fs | builds, runs, output matches Go | the near miss: `io/fs.FileInfo` named directly |
| generics/carrier-shapes | does not build: CS0029 x2, CS1929 x4 | claude/h-generic-impl, RED 54e7bb6580 (GenericImplCarrierShapes) |
| generics/field-named-like-type-param | does not build: CS0102 x6 | claude/h-generic-impl, RED 54e7bb6580 (GenericFieldNamedLikeTypeParam) |
| generics/deep-embed-and-lift | does not build: CS0102 x4, CS0246 x8 | claude/h-generic-impl, RED 02df4867a0 (GenericLiftAndDeepEmbed) |
| generics/local-generic-type | does not build: CS0102 x4 | Known issue (docs/KnownIssues.md, "A few generic shapes declared inside a function do not build"), pinned by TestGenericLiftKnownIssuesArePinned on claude/h-generic-impl |

Counts are compiler diagnostics as the build reports them (each error is listed once per project build pass). A
program whose first error hides a second defect is named with both seats.
