// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.io.fs_package;

// <ImportedTypeAliases>
using fs = go.io.fs_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static global::go.io.fs_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b667320696f2f66732e46533b207061747465726e20737472696e673b20726573756c7420737472696e677d", "globTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e70757420696f2f66735f746573742e666f726d6174546573743b2077616e7446696c65496e666f20737472696e673b2077616e74446972456e74727920737472696e677d", "formatTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696f2f66732e46537d", "TestReadDirPath_fsys")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206f6b20626f6f6c7d", "isValidPathTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<TestReadDirPath_fsys, go.io.fs_package.FS>(Promoted = true)]
[assembly: GoImplement<TestReadDirPath_fsys, go.io.fs_package.FS>]
[assembly: GoImplement<formatTest, go.io.fs_package.DirEntry>(Pointer = true)]
[assembly: GoImplement<formatTest, go.io.fs_package.FileInfo>(Pointer = true)]
[assembly: GoImplement<globOnly, go.io.fs_package.FS>]
[assembly: GoImplement<globOnly, go.io.fs_package.GlobFS>(Promoted = true)]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.FS>]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.GlobFS>]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.ReadDirFS>]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.ReadFileFS>]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.StatFS>]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.SubFS>]
[assembly: GoImplement<openOnly, go.io.fs_package.FS>(Promoted = true)]
[assembly: GoImplement<openOnly, go.io.fs_package.FS>]
[assembly: GoImplement<readDirOnly, go.io.fs_package.FS>]
[assembly: GoImplement<readDirOnly, go.io.fs_package.ReadDirFS>(Promoted = true)]
[assembly: GoImplement<readFileOnly, go.io.fs_package.FS>]
[assembly: GoImplement<readFileOnly, go.io.fs_package.ReadFileFS>(Promoted = true)]
[assembly: GoImplement<statOnly, go.io.fs_package.FS>]
[assembly: GoImplement<statOnly, go.io.fs_package.StatFS>(Promoted = true)]
[assembly: GoImplement<subOnly, go.io.fs_package.FS>]
[assembly: GoImplement<subOnly, go.io.fs_package.SubFS>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Node))]
[assembly: GoFieldAccess(typeof(go.io.fs_package.PathError))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("io/fs/format_test.go", "format_test.cs", "ABcugqaCpoKmgqaCpoKmgqaC9gAuZoKygoLKgrKCgg==", "", "", "61=Date/1/4/10,Date/2/4/21,Date/3/4/32,Date/4/4/43")]
[assembly: GoPositionMap("io/fs/fs_test.go", "fs_test.cs", "AA4YABo8goKCgg==")]
[assembly: GoPositionMap("io/fs/glob_test.go", "glob_test.cs", "ABMgAAcWgoKCgoKUgqaCgoKClILKgoKCgoLKpoKC/AAJBIKCgoLKgqaC", "74-79:1", "", "20=DirFS/1/5/4,DirFS/2/5/5,DirFS/3/5/6,DirFS/4/5/7,DirFS/5/5/8")]
[assembly: GoPositionMap("io/fs/readdir_test.go", "readdir_test.cs", "ABUk1IKCgoKCgpTKgqaCpoKClIIACAaCAAweAAQSsqKCgqaCgIKkgJKkgILsgoKClAAKBoKCgoKS", "21-30:1;75-91:1", "", "64=Now/1/2/4,Now/2/2/10")]
[assembly: GoPositionMap("io/fs/readfile_test.go", "readfile_test.cs", "ABAeABMmAAoIlIKCuIKCuIKClIKCuIKCgoKS", "", "", "17=Now/1/2/4,Now/2/2/10")]
[assembly: GoPositionMap("io/fs/readlink_test.go", "readlink_test.cs", "ACIaggASMIKCgoK4goKmgoKmgqaCABIwgoKCgoKUgriCpoKClA==", "38-44:1;85-95:1")]
[assembly: GoPositionMap("io/fs/stat_test.go", "stat_test.cs", "ABEe9IKCgoKCgpTKgqaC", "18-27:1")]
[assembly: GoPositionMap("io/fs/sub_test.go", "sub_test.cs", "ABEeAA0EgoKCgoKUgoKmgoKCgpTKgqaClIKClIKClIKmgoI=", "18-37:1")]
[assembly: GoPositionMap("io/fs/walk_test.go", "walk_test.cs", "ABkuABc0ooKCuIKCkoKUpqzSgoKCpoKCgpSUpoKkgoKCmIKClIKUgoKUuILu7oKigoKCgpSClLiCgpSCggAKCoKCgoKmgoKUgoKCgpSClJSClIKClA==", "58-64:1;73-77:1;94-96:1;105-110:2;129-140:1;167-175:1")]
// </GoSourcePositionMaps>

namespace go.io;

using static global::go.io.fs_test_package;
using fs = go.io.fs_package;
using time = go.time_package;

[GoPackage("fs_test")]
public static partial class fs_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct TestFileInfoToDirEntry_tests {}
    internal partial struct TestReadDirPath_fsys {}
    internal partial struct formatTest {}
    internal partial struct formatTestsᴛ1 {}
    internal partial struct globOnly {}
    internal partial struct globTestsᴛ1 {}
    internal partial struct isValidPathTestsᴛ1 {}
    internal partial struct openOnly {}
    internal partial struct readDirOnly {}
    internal partial struct readFileOnly {}
    internal partial struct statOnly {}
    internal partial struct subOnly {}
    public partial struct Node {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸfstest() => builtin.initPackage(typeof(go.testing.fstest_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.io.fs_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(fs_test_package.formatTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fs_testᴛformatTest;
[GoMethodHost(typeof(fs_test_package.globOnly)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fs_testᴛglobOnly;
[GoMethodHost(typeof(fs_test_package.readDirOnly)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fs_testᴛreadDirOnly;
[GoMethodHost(typeof(fs_test_package.readFileOnly)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fs_testᴛreadFileOnly;
[GoMethodHost(typeof(fs_test_package.statOnly)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fs_testᴛstatOnly;
[GoMethodHost(typeof(fs_test_package.subOnly)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fs_testᴛsubOnly;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class fs_testᴛformatTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref formatTest fs) => fs_test_package.Name⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static int64 Size(this ref formatTest fs) => fs_test_package.Size⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static fs.FileMode Mode(this ref formatTest fs) => fs_test_package.Mode⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static time.Time ModTime(this ref formatTest fs) => fs_test_package.ModTime⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsDir(this ref formatTest fs) => fs_test_package.IsDir⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any Sys(this ref formatTest fs) => fs_test_package.Sys⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static fs.FileMode Type(this ref formatTest fs) => fs_test_package.Type⁔(ref fs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.FileInfo, error) Info(this ж<formatTest> Ꮡfs) => fs_test_package.Info⁔(Ꮡfs);
}
partial class fs_testᴛglobOnly {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this globOnly _, @string name) => fs_test_package.Open⁔(_, name);
}
partial class fs_testᴛreadDirOnly {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this readDirOnly _, @string name) => fs_test_package.Open⁔(_, name);
}
partial class fs_testᴛreadFileOnly {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this readFileOnly _, @string name) => fs_test_package.Open⁔(_, name);
}
partial class fs_testᴛstatOnly {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this statOnly _, @string name) => fs_test_package.Open⁔(_, name);
}
partial class fs_testᴛsubOnly {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.File, error) Open(this subOnly _, @string name) => fs_test_package.Open⁔(_, name);
}
// </MethodForwarders>
