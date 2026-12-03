// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.@internal.fuzz_package;

// <ImportedTypeAliases>
global using CorpusEntry = go.@internal.fuzz_package.CorpusEntryᴛ1;
// </ImportedTypeAliases>

using go;
using static global::go.@internal.fuzz_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<mockRand, global::go.@internal.fuzz_package.mutatorRand>(Pointer = true)]
[assembly: GoImplement<testing_package.B, testing_package.TB>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(global::go.@internal.fuzz_package.mutator))]
[assembly: GoFieldAccess(typeof(global::go.@internal.fuzz_package.sharedMemHeader))]
[assembly: GoFieldAccess(typeof(global::go.@internal.fuzz_package.worker))]
[assembly: GoFieldAccess(typeof(global::go.@internal.fuzz_package.workerServer))]
[assembly: GoFieldAccess(typeof(mockRand))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/fuzz/encoding_test.go", "encoding_test.cs", "ACQcggDgAfgClKioAAoUspKCgoKUlIKUgoKmgoKUgoKCAAUSsoKCppKSgoIABRKygoKmkoKSgoLcgoKCgoKClIKCyoKCgoKCgpSCgsqigoKCgoKCgpSClIKUgoKUgpSCgoLKooKCgoKCgoKCgpSCgpSCgpSClIKCyqKCgpSCgpSCgpSClIKC", "202-215:1;224-249:2;263-268:1;283-288:1;332-350:1;365-380:1;388-403:1", "", "38=Invoke/1/1/200")]
[assembly: GoPositionMap("internal/fuzz/minimize_test.go", "minimize_test.cs", "ACAqggADFIKCgoKmgpQABxCCgpSClAAHEIKClIKUAAcQgoKUAAcQgoKCgqaClAAHEIKClAAHEIKCgpTuspKCuoKCgoKUgpSClIIAChKyloKCgoKClIKUgg==", "31-43:1;49-58:2;64-73:3;79-85:4;91-103:5;109-115:6;121-128:7;135-157:8;138-140:8.1;165-167:1")]
[assembly: GoPositionMap("internal/fuzz/mutator_test.go", "mutator_test.cs", "AA8egoKAkoKUAAcQkoKUlIKSuJSCgoCSgpQABxCSgpSUgpK4lIKCgJKClAAQIoKigpK4xIKCgoKCgoKClII=", "17-17:1;29-39:2;45-45:1;57-67:2;73-73:1;95-100:2", "", "", "", "18:57,19:9,50:58,51:9,82:65,83:9")]
[assembly: GoPositionMap("internal/fuzz/mutators_byteslice_test.go", "mutators_byteslice_test.cs", "ABImgoKCpoKCgqaCgoKmgoKCpoKmggAKBoIAceoBkoKClIKCggAKDIIAFDCykpKSgoKC", "169-179:1;209-219:1;211-217:1.1")]
[assembly: GoPositionMap("internal/fuzz/queue_test.go", "queue_test.cs", "AAoSpJKAgqSAgsiCgoKClIKCgtyCgoKCgoKClJSCgqaCgoI=")]
[assembly: GoPositionMap("internal/fuzz/worker_test.go", "worker_test.cs", "ABgslIKCgoKU1qKClIKAkpTKgoKUkoK4goKUlIKCgoKUlJjCgpSCgoKS/sKClIKCgoKCuIKClIKUgpQAAxDCgriClIKCgoKCgpSSgqaSlJKCpqaCgpKCgpTUgoKmuJKClIKCppSCgpKCgoKCgrKCgoKClJSCgrg=", "38-38:1;42-42:2;50-54:3;137-141:1;145-149:2;156-156:1;175-179:1;190-203:2;192-198:2.1", "", "141=TypeOf/1/1/1", "178:17", "46:63,47:9,61:63,62:9,203:59,204:9")]
// </GoSourcePositionMaps>

namespace go.@internal;

using static global::go.@internal.fuzz_internal_test_package;

[GoPackage("fuzz")]
public static partial class fuzz_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("testcase")] partial struct TestMinimizeInput_testcase {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(global::go.@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸsignal() => builtin.initPackage(typeof(global::go.os.signal_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(global::go.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(global::go.unicode.utf8_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.@internal.fuzz_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(fuzz_internal_test_package.mockRand)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fuzz_internal_testᴛmockRand;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class fuzz_internal_testᴛmockRand {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint32 uint32(this ref mockRand mr) => fuzz_internal_test_package.uint32⁔(ref mr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint intn(this ref mockRand mr, nint n) => fuzz_internal_test_package.intn⁔(ref mr, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint32 uint32n(this ref mockRand mr, uint32 n) => fuzz_internal_test_package.uint32n⁔(ref mr, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool @bool(this ref mockRand mr) => fuzz_internal_test_package.bool⁔(ref mr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void save(this ref mockRand mr, ж<uint64> _Δp1, ж<uint64> _Δp2) => fuzz_internal_test_package.save⁔(ref mr, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void restore(this ref mockRand mr, uint64 _Δp1, uint64 _Δp2) => fuzz_internal_test_package.restore⁔(ref mr, _Δp1, _Δp2);
}
// </MethodForwarders>
