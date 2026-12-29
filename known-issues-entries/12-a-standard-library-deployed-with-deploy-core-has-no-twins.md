## <a id="a-standard-library-deployed-with-deploy-core-has-no-twins"></a>With go2cs 1.26.12.3 or earlier, a standard library staged by `deploy-core.ps1` has no async twins and is not trimmed

**Symptom.** A program is converted against a root that `deploy-core.ps1` made. It prints what it does with a go2cs clone, but:

* With [async twins](AsyncTwins.md) on, a goroutine that waits inside the standard library keeps its thread. A program of 200 goroutines
  that each read from an `io.Pipe` ran 164 threads at once and parked none. Against a clone it ran 25 and parked 400 times.
* `dotnet publish` with trimming keeps every `go.*` assembly whole, so the program is larger.
* The build prints `GO2CS0022` warnings about files under the root's own `core/` folder.

**Cause.** The settings of the standard library's projects are in two files that the script does not stage: `Directory.Build.props` in
`src/core`, and the import of the twin settings in `src/Directory.Build.targets`.

**Workaround.** Convert against the clone itself, `go2cs -recurse -go2cspath <clone>/src <module> <output>`, or use the `go.*` packages.
To keep the deployed root, copy `src/core/Directory.Build.props` into its `core/` folder and put this beside it as
`Directory.Build.targets`:

```xml
<Project>
  <Import Project="$(MSBuildThisFileDirectory)golib/buildTransitive/go.lib.twins.targets" />
</Project>
```

Then delete the `bin` and `obj` folders under `core/`, if the root was built before, and build again.
<!-- 2026-12-29 (P2), found while a deployed root was built for another entry. Measured with the converter of bfec20ff5a, linux/amd64, 4
     cores, GO2CS_MN=1 and GO2CS_MN_READING=1: the root as the script stages it 164 threads and 0 parks, with the props alone 88 and 0,
     with both files 31 and 400, the clone 25 and 400. The trim mark: go.errors.dll built in the root carries IsTrimmable with the props
     and not without them. deploy-core.ps1 of 1.26.12.2 leaves out the same two files; that release was not measured. -->
