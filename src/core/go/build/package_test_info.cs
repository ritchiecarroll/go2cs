// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.go.build_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.go.build_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b6374787420676f2f6275696c642e436f6e746578743b206e616d6520737472696e673b206461746120737472696e673b206d6174636820626f6f6c7d", "matchFileTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "readEmbedTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e70757420737472696e673b20657870656374656420737472696e677d", "expandSrcDirTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20636f6e74656e7420737472696e673b2074616773206d61705b737472696e675d626f6f6c3b2062696e6172794f6e6c7920626f6f6c3b2073686f756c644275696c6420626f6f6c3b20657272206572726f727d", "shouldBuildTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<readNopCloser, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<readNopCloser, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<testing_package.B, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(global::go.go.build_package.Package))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.File))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Ident))]
[assembly: GoFieldAccess(typeof(readTest))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go/build/build_test.go", "build_test.cs", "ABgqgoIACAaCgoKCgoKClIKmgoKCgpSCuIKClIKCgoKCggALBoKCgpSCpoKClIKUgoL4goKClIKUggAICIKCggAKCIKUgoKUyoK4gqaCpoL4goKmgoKmgoKUggALCACIAfwCgrKSgoKCggALFIKCgoKClIIABxCCqIL2ABAsgrKCkoKUlJKUgoIACwqCgqaCgpSCusYADB6CgoKClAAJCoIACRqCgoKUggAWDqKClJSClAAGFpSCkpSClIKCgoKUlIK4gqaCygALBIKUlIKCgpSCgoKUgoK4opSUgoKClIKCgoKCggAKCoKUlIKCgpSCgoKmgoK4gpSUgoKClJSCgpSClIKCABAOsri4goCCpICCtoKCgoKUgoCCgoCClAAJDNiCgqaC/NiCgqaCAA4OsoKCgpSCgpSClIKCgsrKlIL+soKCgoKUgoIAEBLCgoKCgoKUgoKUgoKmgoKCgpSClIKC+IKCgpSCABcIgoKCpoKClIKCgqaUlA==", "29-38:1;39-48:2;346-357:1;411-416:1;417-419:2;521-548:1;814-823:1", "", "147=FromSlash/1/1/1;537=Join/1/2/6,Join/2/2/8")]
[assembly: GoPositionMap("go/build/deps_test.go", "deps_test.cs", "AOMGvg2UpIKCgqaCgqaCgqaSlICCpKaClIKCgpSUgpSCgoKClIKUgoKCgqaCytSCgoKUgoKClIKCgpSCgoKUlIKUuIKClIKCgpSClIKUgoKCgriCqJKCgpSqopSCgoKmgoLMkoKClIKCgoKCgqY=", "868-885:1", "", "967=Join/1/1/1")]
[assembly: GoPositionMap("go/build/read_test.go", "read_test.cs", "ABguADtoADBagoKCgpSCgqaCgoKCgoKUlIKCpoKCyoKCgoK4gqYARoYBuIKCgoKCpoKCgugAWJoBgoKCuIKCgpSCgoKClIKCgg==", "154-158:1;244-248:1")]
[assembly: GoPositionMap("go/build/syslist_test.go", "syslist_test.cs", "AA0egpaCgpSmgoKUAAcQABEkgoKC")]
[assembly: GoPositionMap("go/build/vendor_test.go", "vendor_test.cs", "ABYoAA4QkoKCgoKClIKCgoKCpoIAChKCgoKm9oIABhSCgg==")]
// </GoSourcePositionMaps>

namespace go.go;

using static global::go.go.build_internal_test_package;

[GoPackage("build")]
public static partial class build_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸdag() => builtin.initPackage(typeof(global::go.@internal.dag_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(global::go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(global::go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(global::go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.go.build_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(build_internal_test_package.readNopCloser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class build_internal_testᴛreadNopCloser;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class build_internal_testᴛreadNopCloser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this readNopCloser r) => build_internal_test_package.Close⁔(r);
}
// </MethodForwarders>
