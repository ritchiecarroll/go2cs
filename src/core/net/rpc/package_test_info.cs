// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.net.rpc_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.net.rpc_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<CodecEmulator, global::go.net.rpc_package.ServerCodec>(Pointer = true)]
[assembly: GoImplement<WriteFailCodec, global::go.net.rpc_package.ClientCodec>]
[assembly: GoImplement<net_package.Conn, io_package.ReadWriteCloser>]
[assembly: GoImplement<shutdownCodec, global::go.net.rpc_package.ClientCodec>(Pointer = true)]
[assembly: GoImplement<writeCrasher, io_package.ReadWriteCloser>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Args))]
[assembly: GoFieldAccess(typeof(Reply))]
[assembly: GoFieldAccess(typeof(global::go.net.rpc_package.Call))]
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.Server))]
[assembly: GoFieldAccess(typeof(shutdownCodec))]
[assembly: GoFieldAccess(typeof(writeCrasher))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("net/rpc/client_test.go", "client_test.cs", "ABMogsKCgpSCgtaCgoKCgoIACxiiggAMBoKCgoKUgqaUgoKUlIKCpoKCgqaClII=", "55-63:1", "", "", "", "74:48,75:9")]
[assembly: GoPositionMap("net/rpc/server_test.go", "server_test.cs", "ADBcsoKmsoLmooKUgqaygqaigqaCpqKCyqKCAAkSsoKmsoKmsoKCpoKCgpT2goKCgpSCgoKUggAJBoKCgoKClIKCgpSC1oKCgqaCgoKCggAkBoKCgpS2goKCgpSCuIKCgoKUgriCgpSCgoK4goKCgoKCuIKCgoKUgoKUgqaCgpSCuIKClIKCgriCgoKCgqiSgoKCgoKCuIKCgoKUgoKmgoKCgpSCuIKCgoKUgpTUgoKClLaCgoKClIKUlIKCgoKmgoKCgpSUgpS2goKCgpSClAAJBIKUgoKUtoKCgoKUgriCgoKClICCyIKCgoKUgIKkAAsYwoKCgoKCgpSUgpSmooKCpoKClIKmooKUlKaCpoKCgoKmgoKUgoKCgpSCpoKClAAIEIKmgqaCpoIACwiSgoKUgoKUgoKUgoKCggAJDJSmgraCtoLWgoKkgqKCgpS0pKSUgoKUgoKClIKmgtaCgoKClKSCgrKCgqSCAAgKgoKUgpSmgoKUgpTugqaCguaCAAgGgoKCpIKCgpSClILEgpSCgpSkgoKCgpSCgpTEgpSCgpSCgpSCgrqSgoKClIKCguaCgoKCopKCgpSCgoKClIKCpoKCpIKCgoKC7oKCgoKCguiigoKClLaClKKCgoKCpIK4lKKClIKCgoKUtoKCgoKCgoKClILCgoKCpqKCgoKCgoKUgoKmpoKUgqaCpoKmgg==", "546-550:1;560-562:1;586-594:1;705-712:1;760-771:1;798-804:1;805-820:2", "", "", "254:17,397:17,430:17,460:17,571:17,674:17,723:17,797:17,821:17,880:21,935:17,971:17", "697:52,698:9")]
// </GoSourcePositionMaps>

namespace go.net;

using static global::go.net.rpc_internal_test_package;

[GoPackage("rpc")]
public static partial class rpc_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptest() => builtin.initPackage(typeof(global::go.net.http.httptest_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(global::go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.net.rpc_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(rpc_internal_test_package.ArgNotPublic)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛArgNotPublic;
[GoMethodHost(typeof(rpc_internal_test_package.Arith)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛArith;
[GoMethodHost(typeof(rpc_internal_test_package.BuiltinTypes)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛBuiltinTypes;
[GoMethodHost(typeof(rpc_internal_test_package.CodecEmulator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛCodecEmulator;
[GoMethodHost(typeof(rpc_internal_test_package.NeedsPtrType)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛNeedsPtrType;
[GoMethodHost(typeof(rpc_internal_test_package.ReplyNotPointer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛReplyNotPointer;
[GoMethodHost(typeof(rpc_internal_test_package.ReplyNotPublic)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛReplyNotPublic;
[GoMethodHost(typeof(rpc_internal_test_package.S)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛS;
[GoMethodHost(typeof(rpc_internal_test_package.WriteFailCodec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛWriteFailCodec;
[GoMethodHost(typeof(rpc_internal_test_package.hidden)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛhidden;
[GoMethodHost(typeof(rpc_internal_test_package.shutdownCodec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛshutdownCodec;
[GoMethodHost(typeof(rpc_internal_test_package.writeCrasher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rpc_internal_testᴛwriteCrasher;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class rpc_internal_testᴛArgNotPublic {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ArgNotPublic(this ref ArgNotPublic t, ж<local> Ꮡargs, ж<Reply> Ꮡreply) => rpc_internal_test_package.ArgNotPublic⁔(ref t, Ꮡargs, Ꮡreply);
}
partial class rpc_internal_testᴛArith {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Add(this ref Arith t, Args args, ж<Reply> Ꮡreply) => rpc_internal_test_package.Add⁔(ref t, args, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Mul(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => rpc_internal_test_package.Mul⁔(ref t, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Div(this ref Arith t, Args args, ж<Reply> Ꮡreply) => rpc_internal_test_package.Div⁔(ref t, args, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error String(this ref Arith t, ж<Args> Ꮡargs, ж<@string> Ꮡreply) => rpc_internal_test_package.String⁔(ref t, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Scan(this ref Arith t, @string args, ж<Reply> Ꮡreply) => rpc_internal_test_package.Scan⁔(ref t, args, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Error(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => rpc_internal_test_package.Error⁔(ref t, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SleepMilli(this ref Arith t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => rpc_internal_test_package.SleepMilli⁔(ref t, Ꮡargs, Ꮡreply);
}
partial class rpc_internal_testᴛBuiltinTypes {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Map(this BuiltinTypes _, ж<Args> Ꮡargs, ж<map<nint, nint>> Ꮡreply) => rpc_internal_test_package.Map⁔(_, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Slice(this BuiltinTypes _, ж<Args> Ꮡargs, ж<slice<nint>> Ꮡreply) => rpc_internal_test_package.Slice⁔(_, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Array(this BuiltinTypes _, ж<Args> Ꮡargs, /*[2]*/ ж<array<nint>> Ꮡreply) => rpc_internal_test_package.Array⁔(_, Ꮡargs, Ꮡreply);
}
partial class rpc_internal_testᴛCodecEmulator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Call(this ж<CodecEmulator> Ꮡcodec, @string serviceMethod, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => rpc_internal_test_package.Call⁔(Ꮡcodec, serviceMethod, Ꮡargs, Ꮡreply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReadRequestHeader(this ref CodecEmulator codec, ж<global::go.net.rpc_package.Request> Ꮡreq) => rpc_internal_test_package.ReadRequestHeader⁔(ref codec, Ꮡreq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReadRequestBody(this ref CodecEmulator codec, any argv) => rpc_internal_test_package.ReadRequestBody⁔(ref codec, argv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error WriteResponse(this ref CodecEmulator codec, ж<global::go.net.rpc_package.Response> Ꮡresp, any reply) => rpc_internal_test_package.WriteResponse⁔(ref codec, Ꮡresp, reply);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this ref CodecEmulator codec) => rpc_internal_test_package.Close⁔(ref codec);
}
partial class rpc_internal_testᴛNeedsPtrType {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error NeedsPtrType(this ref NeedsPtrType t, ж<Args> Ꮡargs, ж<Reply> Ꮡreply) => rpc_internal_test_package.NeedsPtrType⁔(ref t, Ꮡargs, Ꮡreply);
}
partial class rpc_internal_testᴛReplyNotPointer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReplyNotPointer(this ref ReplyNotPointer t, ж<Args> Ꮡargs, Reply reply) => rpc_internal_test_package.ReplyNotPointer⁔(ref t, Ꮡargs, reply);
}
partial class rpc_internal_testᴛReplyNotPublic {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReplyNotPublic(this ref ReplyNotPublic t, ж<Args> Ꮡargs, ж<local> Ꮡreply) => rpc_internal_test_package.ReplyNotPublic⁔(ref t, Ꮡargs, Ꮡreply);
}
partial class rpc_internal_testᴛS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Recv(this ref S s, ж<EmptyStruct> Ꮡnul, ж<R> Ꮡreply) => rpc_internal_test_package.Recv⁔(ref s, Ꮡnul, Ꮡreply);
}
partial class rpc_internal_testᴛWriteFailCodec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error WriteRequest(this WriteFailCodec _Δp0, ж<global::go.net.rpc_package.Request> _Δp1, any _Δp2) => rpc_internal_test_package.WriteRequest⁔(_Δp0, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReadResponseHeader(this WriteFailCodec _Δp0, ж<global::go.net.rpc_package.Response> _Δp1) => rpc_internal_test_package.ReadResponseHeader⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReadResponseBody(this WriteFailCodec _Δp0, any _Δp1) => rpc_internal_test_package.ReadResponseBody⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this WriteFailCodec _) => rpc_internal_test_package.Close⁔(_);
}
partial class rpc_internal_testᴛhidden {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Exported(this ref hidden t, Args args, ж<Reply> Ꮡreply) => rpc_internal_test_package.Exported⁔(ref t, args, Ꮡreply);
}
partial class rpc_internal_testᴛshutdownCodec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error WriteRequest(this ref shutdownCodec c, ж<global::go.net.rpc_package.Request> _Δp1, any _Δp2) => rpc_internal_test_package.WriteRequest⁔(ref c, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error ReadResponseBody(this ref shutdownCodec c, any _) => rpc_internal_test_package.ReadResponseBody⁔(ref c, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error ReadResponseHeader(this ref shutdownCodec c, ж<global::go.net.rpc_package.Response> _) => rpc_internal_test_package.ReadResponseHeader⁔(ref c, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref shutdownCodec c) => rpc_internal_test_package.Close⁔(ref c);
}
partial class rpc_internal_testᴛwriteCrasher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this writeCrasher _) => rpc_internal_test_package.Close⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref writeCrasher w, slice<byte> p) => rpc_internal_test_package.Read⁔(ref w, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this writeCrasher _, slice<byte> p) => rpc_internal_test_package.Write⁔(_, p);
}
// </MethodForwarders>
