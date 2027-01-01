# apicmp

Names every public type, base type, interface, member and constant value that the assemblies in one folder have and the same
assemblies in another folder have not. Run it before a push that touches a `go.*` package's public surface: no public member
of a published release goes or changes in the next one.

```
dotnet run --project src/tools/apicmp -c Release -- <old dir> <new dir> [<part of an assembly's name>]
```

- `<old dir>`: the published assemblies. A `.nupkg` is a zip file, and the assembly is under `lib/net10.0`. golib's is in the
  package `go.lib`.
- `<new dir>`: a build's output, for example `src/core/sync/bin/Release/net10.0`. Both folders are read with their subfolders.

```
GONE go.sync.dll: I go.sync_package+WaitGroup : go.IGoDeepEquatable
15 assemblies, 85826 public facts compared, 30 added, 1 gone, 2 not compared
```

The letter says what is gone: `T` a type (with its type parameters and their constraints), `B` its base type, `I` an interface,
`M` a method, `F` a field, `D` the body of an interface's method. A changed signature reads as one gone and one added.

| Exit code | |
|---|---|
| 0 | nothing is gone |
| 1 | something is gone |
| 2 | the reading proves nothing: an assembly is missing in the new folder or reads empty, or none was compared |

It reads metadata and loads no assembly, so no dependency has to be there.

It does not see a new abstract member of a public interface, which also breaks who implements it: that is an addition. The
release smoke's pack compares every package and has the last word.
