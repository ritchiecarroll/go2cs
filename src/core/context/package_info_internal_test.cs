// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using context = go.context_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.context_package;
using static go.context_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b54696d656f7574282920626f6f6c7d", "TestDeadlineExceededSupportsTimeout_type")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<myCtx, global::go.context_package.Context>(Pointer = true)]
[assembly: GoImplement<myCtx, global::go.context_package.Context>(Promoted = true)]
[assembly: GoImplement<myDoneCtx, global::go.context_package.Context>(Pointer = true)]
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
[assembly: GoPositionMap("context/context_test.go", "context_test.cs", "ACZMgoIADgbKgoKSgoKSkqTUtLS0+oKCgoKCgoKCpoKmlICCpICCpICCtpSCgpSmgtakgqaCgoKmgtakgIKklIKCkoKUtLTogoKCpoKCgpSmlIKCgpS41qSAgsik1oCCtgARBIKCgriCgoKCgpSCgoKCgpSCgpKCggAWFoKClIKCgoKCgqaCgoKClKaCgpSCgpSCpIKSlIKCkpSCkpSCkpSCkpSClIKSpoKCgpKC", "54-54:1;106-115:2;194-198:1;216-216:2;236-242:1;243-250:2", "", "", "64:17,68:17,72:17,182:17,361:17,367:17,372:17,377:17,382:17,390:17,398:17")]
// </GoSourcePositionMaps>

namespace go;

using static go.context_package;
using static go.context_internal_test_package;
using context = go.context_package;
using time = go.time_package;

[GoPackage("context")]
public static partial class context_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(context_internal_test_package.myDoneCtx)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class context_internal_testᴛmyDoneCtx;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class context_internal_testᴛmyDoneCtx {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (time.Time, bool) Deadline(this myDoneCtx recvᴛ) => context_internal_test_package.Deadline⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Err(this myDoneCtx recvᴛ) => context_internal_test_package.Err⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any Value(this myDoneCtx recvᴛ, any key) => context_internal_test_package.Value⁔(recvᴛ, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*<-*/channel<EmptyStruct> Done(this ref myDoneCtx d) => context_internal_test_package.Done⁔(ref d);
}
// </MethodForwarders>
