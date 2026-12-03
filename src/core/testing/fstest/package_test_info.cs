// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.testing.fstest_package;

// <ImportedTypeAliases>
using fs = go.io.fs_package;
// </ImportedTypeAliases>

using go;
using static global::go.testing.fstest_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b556e777261702829205b5d6572726f723b206572726f727d", "TestTestFSWrappedErrors_wrapper")]
[assembly: GoDynamicTypeLift("74657374696e672f6673746573742e77726170706572", "TestTestFSWrappedErrors_wrapper")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<failPermFS, go.io.fs_package.FS>]
[assembly: GoImplement<global::go.testing.fstest_package.MapFS, go.io.fs_package.FS>]
[assembly: GoImplement<shuffledFS, go.io.fs_package.FS>]
[assembly: GoImplement<shuffledFile, go.io.fs_package.File>(Pointer = true)]
[assembly: GoImplement<shuffledFile, go.io.fs_package.File>(Promoted = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("testing/fstest/mapfs_test.go", "mapfs_test.cs", "ABkcgriCuIK4gpKCgpSSlOqCggAJCIKmgoKCggAPCIKC3IKmgoKUgoCCpIKClICSpICCtoKClICSpICCtoKClICSpICCtoKClICSpICC", "30-37:1")]
[assembly: GoPositionMap("testing/fstest/testfs_test.go", "testfs_test.cs", "ABokgpSClICCtoCCpICCtoCCAAgIgqaC3IKCgpTqgtyGAAoGgsqC/oKClAANBoKCgpSUgpqKgpSmgg==", "68-70:1")]
// </GoSourcePositionMaps>

namespace go.testing;

using static global::go.testing.fstest_internal_test_package;
using fs = go.io.fs_package;

[GoPackage("fstest")]
public static partial class fstest_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("wrapper")] partial interface TestTestFSWrappedErrors_wrapper {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.testing.fstest_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(fstest_internal_test_package.failPermFS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fstest_internal_testᴛfailPermFS;
[GoMethodHost(typeof(fstest_internal_test_package.shuffledFS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fstest_internal_testᴛshuffledFS;
[GoMethodHost(typeof(fstest_internal_test_package.shuffledFile)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fstest_internal_testᴛshuffledFile;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class fstest_internal_testᴛfailPermFS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this failPermFS f, @string name) => fstest_internal_test_package.Open⁔(f, name);
}
partial class fstest_internal_testᴛshuffledFS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this shuffledFS fsys, @string name) => fstest_internal_test_package.Open⁔(fsys, name);
}
partial class fstest_internal_testᴛshuffledFile {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<fs.DirEntry>, error) ReadDir(this ref shuffledFile f, nint n) => fstest_internal_test_package.ReadDir⁔(ref f, n);
}
// </MethodForwarders>
