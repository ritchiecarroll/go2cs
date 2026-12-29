## <a id="a-type-that-an-internal-test-declares-does-not-build-as-an-interface-in-an-external-test"></a>With go2cs 1.26.12.3 or earlier, a type that a `package x` test file declares does not build as an interface in a `package x_test` file

**Symptom.** With `-tests`, the test project of a package did not build. A test file of `package x` declares a type, and a test
file of `package x_test` converts a value of that type, or a pointer to it, to an interface:

```go
// export_test.go, package x
type MaskFS struct{ N int }

func (m *MaskFS) Open(name string) (fs.File, error) { m.N++; return nil, fs.ErrNotExist }

// x_test.go, package x_test
var f fs.FS = &x.MaskFS{}
```

The errors were `CS0246` or `CS0426`, naming a type such as `x_MaskFSжFS` or `x_ValFSᴠFS`, and `CS1929` and `CS9342` in generated files.

A second form failed with `CS1503`: a conversion, in a test file, from an unexported struct that a test file declares to an exported one
that is declared with the same fields, `Exp(p)`.

**Cause.** The `package x` test files are a C# class of their own beside the package. The converter recorded the interface in the class
of the `package x_test` files, where the type's methods cannot be seen.

**Workaround.** Let the file that declares the type make the interface value, and call that function:
`func AsFS(m *MaskFS) fs.FS { return m }`, then `x.AsFS(m)`. For the second form copy the fields: `Exp{N: p.N}`.

**Fixed in the release after 1.26.12.3.** Convert again with that release.
<!-- 2026-12-29 (P2, claude/p2-internal-test-type-outside), found by wazero v1.12.0's internal/sysfs, imports/emscripten and
     experimental. The converter of 1.26.12.2 gives the errors above; the workaround builds with it and its two tests pass.
     Cured on the branch claude/p2-internal-test-type-outside, with its guards. -->
