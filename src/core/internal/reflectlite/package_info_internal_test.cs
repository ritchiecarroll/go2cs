// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using ast = go.go.ast_package;
using token = go.go.token_package;
// </ImportedTypeAliases>

using go;
using static go.@internal.reflectlite_package;
using static go.@internal.reflectlite_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b4628297d", "Δtypeᴛ30")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743820227265666c6563743a5c226869205c5c78303074686572655c5c745c5c6e5c5c5c225c5c5c5c5c22227d", "typeᴛ27_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743820227265666c6563743a5c2268692074686572655c22227d", "typeᴛ26_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e7433327d", "typeᴛ21_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e7433327d", "typeᴛ22_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e7433327d", "typeᴛ23_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e7433327d", "typeᴛ24_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e74383b206620696e7433327d", "typeᴛ25_x")]
[assembly: GoDynamicTypeLift("7374727563747b63206368616e202a696e7433323b206420666c6f617433327d", "typeᴛ18_x")]
[assembly: GoDynamicTypeLift("7374727563747b632066756e63286368616e202a696e7465726e616c2f7265666c6563746c6974655f746573742e696e74656765722c202a696e7438297d", "typeᴛ20_x")]
[assembly: GoDynamicTypeLift("7374727563747b662066756e632861726773202e2e2e696e74297d", "typeᴛ28_x")]
[assembly: GoDynamicTypeLift("7374727563747b696e7433323b20696e7436347d", "typeᴛ29_x")]
[assembly: GoDynamicTypeLift("7374727563747b6f726967205b5d696e743b206578747261205b5d696e747d", "appendTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78202a2a696e74387d", "Δtypeᴛ12")]
[assembly: GoDynamicTypeLift("7374727563747b78202a2a696e7465726e616c2f7265666c6563746c6974655f746573742e696e74656765727d", "Δtypeᴛ13")]
[assembly: GoDynamicTypeLift("7374727563747b78205b33325d696e7433327d", "Δtypeᴛ14")]
[assembly: GoDynamicTypeLift("7374727563747b78205b5d696e74387d", "Δtypeᴛ15")]
[assembly: GoDynamicTypeLift("7374727563747b7820616e793b207420616e793b206220626f6f6c7d", "implementsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206368616e3c2d20737472696e677d", "Δtypeᴛ17")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617433327d", "Δtypeᴛ10")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617436347d", "Δtypeᴛ11")]
[assembly: GoDynamicTypeLift("7374727563747b782066756e63286120696e74382c206220696e743332297d", "Δtypeᴛ19")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7431367d", "Δtypeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7433327d", "Δtypeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7436347d", "Δtypeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e74387d", "Δtypeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b78206d61705b737472696e675d696e7433327d", "Δtypeᴛ16")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e743820227265666c6563743a5c226869205c5c78303074686572655c5c745c5c6e5c5c5c225c5c5c5c5c22227d7d", "Δtypeᴛ27")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e743820227265666c6563743a5c2268692074686572655c22227d7d", "Δtypeᴛ26")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e7433327d7d", "Δtypeᴛ21")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e7433327d7d", "Δtypeᴛ22")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e7433327d7d", "Δtypeᴛ23")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e7433327d7d", "Δtypeᴛ24")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e74383b206620696e7433327d7d", "Δtypeᴛ25")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b63206368616e202a696e7433323b206420666c6f617433327d7d", "Δtypeᴛ18")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b632066756e63286368616e202a696e7465726e616c2f7265666c6563746c6974655f746573742e696e74656765722c202a696e7438297d7d", "Δtypeᴛ20")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b662066756e632861726773202e2e2e696e74297d7d", "Δtypeᴛ28")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b696e7433323b20696e7436347d7d", "Δtypeᴛ29")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7431367d", "Δtypeᴛ7")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7433327d", "Δtypeᴛ8")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7436347d", "Δtypeᴛ9")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e74387d", "Δtypeᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e747d", "Δtypeᴛ5")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<EmbedWithUnexpMeth, pinUnexpMeth>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/reflectlite/export_test.go", "export_test.cs", "ABBssoKUggAENvLa3JSClIKClIKCgpQ=")]
// </GoSourcePositionMaps>

namespace go.@internal;

using static global::go.@internal.reflectlite_package;
using static global::go.@internal.reflectlite_internal_test_package;
using ast = global::go.go.ast_package;
using token = global::go.go.token_package;

[GoPackage("reflectlite")]
public static partial class reflectlite_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸast() => builtin.initPackage(typeof(global::go.go.ast_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸparser() => builtin.initPackage(typeof(global::go.go.parser_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸabi() => builtin.initPackage(typeof(global::go.@internal.abi_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸreflectlite() => builtin.initPackage(typeof(global::go.@internal.reflectlite_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(global::go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(global::go.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(global::go.sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(reflectlite_internal_test_package.EmbedWithUnexpMeth)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class reflectlite_internal_testᴛEmbedWithUnexpMeth;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class reflectlite_internal_testᴛEmbedWithUnexpMeth {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void f(this EmbedWithUnexpMeth _) => reflectlite_internal_test_package.f⁔(_);
}
// </MethodForwarders>
