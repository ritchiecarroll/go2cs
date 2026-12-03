// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.net.rpc.jsonrpc_package;

// <ImportedTypeAliases>
using net = go.net_package;
// </ImportedTypeAliases>

using go;
using static global::go.net.rpc.jsonrpc_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b696f2e5265616465723b20696f2e5772697465723b20696f2e436c6f7365727d", "TestServerErrorHasNullResult_conn")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<TestServerErrorHasNullResult_conn, io_package.Closer>(Promoted = true)]
[assembly: GoImplement<TestServerErrorHasNullResult_conn, io_package.ReadWriteCloser>]
[assembly: GoImplement<TestServerErrorHasNullResult_conn, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<TestServerErrorHasNullResult_conn, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<io_package.ReadCloser, io_package.Closer>]
[assembly: GoImplement<net_package.Conn, io_package.ReadWriteCloser>]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<net_package.Conn, io_package.Writer>]
[assembly: GoImplement<pipe, io_package.ReadWriteCloser>(Pointer = true)]
[assembly: GoImplement<pipeAddr, net_package.Addr>]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(Args))]
[assembly: GoFieldAccess(typeof(Reply))]
[assembly: GoFieldAccess(typeof(go.net.rpc_package.Call))]
[assembly: GoFieldAccess(typeof(pipe))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("net/rpc/jsonrpc/all_test.go", "all_test.cs", "ACRGsoKmsoLmsoKUgqaC2qKCpqKCpqKCpoKCpoKCkoKUgoKClIKUlIKCkoKUgoKClIKUlIKCkoKmgoKCgoKUgpSClIKmAAsEpoKUgraCgoKClIKmgoKCgpSCuIKCgoKUgoKUgqaCgpSCuIKClIKCgpQACQSCgpSCtoKCgoKUgriCgoKUgILIgoKClICCpJSCgpLWgoKSlIKkgoKCgpQAEwSCggAEEoKClIKCyoKUgpSC+IKCoqiSgpQADRSCpoKmgoKCgpSmgqaC5oKmgqaC", "", "", "338=NewReader/1/1/5,NopCloser/1/1/7", "104:17,121:17,138:17,180:17,252:17,293:15,303:15,304:15,308:17,373:21")]
// </GoSourcePositionMaps>

namespace go.net.rpc;

using static global::go.net.rpc.jsonrpc_internal_test_package;
using net = global::go.net_package;

[GoPackage("jsonrpc")]
public static partial class jsonrpc_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸrpc() => builtin.initPackage(typeof(global::go.net.rpc_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.net.rpc.jsonrpc_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(jsonrpc_internal_test_package.Arith)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jsonrpc_internal_testᴛArith;
[GoMethodHost(typeof(jsonrpc_internal_test_package.BuiltinTypes)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jsonrpc_internal_testᴛBuiltinTypes;
[GoMethodHost(typeof(jsonrpc_internal_test_package.pipe)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jsonrpc_internal_testᴛpipe;
[GoMethodHost(typeof(jsonrpc_internal_test_package.pipeAddr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jsonrpc_internal_testᴛpipeAddr;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class jsonrpc_internal_testᴛArith {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Add(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => jsonrpc_internal_test_package.Add⁔(ref t, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Mul(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => jsonrpc_internal_test_package.Mul⁔(ref t, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Div(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => jsonrpc_internal_test_package.Div⁔(ref t, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Error(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => jsonrpc_internal_test_package.Error⁔(ref t, Ꮡargs, Ꮡreply);
}
partial class jsonrpc_internal_testᴛBuiltinTypes {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Map(this BuiltinTypes _, nint i, ж<map<nint, nint>> Ꮡreply) => jsonrpc_internal_test_package.Map⁔(_, i, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Slice(this BuiltinTypes _, nint i, ж<slice<nint>> Ꮡreply) => jsonrpc_internal_test_package.Slice⁔(_, i, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Array(this BuiltinTypes _, nint i, /*[1]*/ ж<array<nint>> Ꮡreply) => jsonrpc_internal_test_package.Array⁔(_, i, Ꮡreply);
}
partial class jsonrpc_internal_testᴛpipe {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref pipe p) => jsonrpc_internal_test_package.Close⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this ref pipe p) => jsonrpc_internal_test_package.LocalAddr⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this ref pipe p) => jsonrpc_internal_test_package.RemoteAddr⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetTimeout(this ref pipe p, int64 nsec) => jsonrpc_internal_test_package.SetTimeout⁔(ref p, nsec);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadTimeout(this ref pipe p, int64 nsec) => jsonrpc_internal_test_package.SetReadTimeout⁔(ref p, nsec);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteTimeout(this ref pipe p, int64 nsec) => jsonrpc_internal_test_package.SetWriteTimeout⁔(ref p, nsec);
}
partial class jsonrpc_internal_testᴛpipeAddr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Network(this pipeAddr _) => jsonrpc_internal_test_package.Network⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this pipeAddr _) => jsonrpc_internal_test_package.String⁔(_);
}
// </MethodForwarders>
