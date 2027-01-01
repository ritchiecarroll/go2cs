// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
using svc = go.golang.org.x.sys.windows.svc_package;
// </ImportedTypeAliases>

using go;
using static go.golang.org.x.sys.windows.svc.mgr_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.golang.org.x.sys.windows_package.QUERY_SERVICE_CONFIG))]
[assembly: GoFieldAccess(typeof(go.golang.org.x.sys.windows_package.QUERY_SERVICE_LOCK_STATUS))]
[assembly: GoFieldAccess(typeof(go.golang.org.x.sys.windows_package.SERVICE_DELAYED_AUTO_START_INFO))]
[assembly: GoFieldAccess(typeof(go.golang.org.x.sys.windows_package.SERVICE_DESCRIPTION))]
[assembly: GoFieldAccess(typeof(go.golang.org.x.sys.windows_package.SERVICE_FAILURE_ACTIONS))]
[assembly: GoFieldAccess(typeof(go.golang.org.x.sys.windows_package.SERVICE_FAILURE_ACTIONS_FLAG))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/svc/mgr/config.go", "config.cs", "ACVggoKUgoKCpoKCpqiCgoKCgoKCgpSClIK4goKUlIKClIKCgqaCgpSUABUggoKClIK4oqaCgoKUuoKCgpSCgpSCgpSCgpSCgpTIgpSCgqaCgqaogoKCgoKClIKUgg==", "", "", "96=UTF16PtrToString/1/5/4,UTF16PtrToString/2/5/5,toStringSlice/1/1/7,UTF16PtrToString/3/5/8,UTF16PtrToString/4/5/9,UTF16PtrToString/5/5/10;164=toStringBlock/1/1/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/svc/mgr/mgr.go", "mgr.cs", "ABU4gqqCgoKCgoKmkoKUqIIACBiCgoKCgoKClIKU2riCgpSqgoKUgoKCpoKUggACFKKClIKUgoKUgoKUgoKUgoKUgoKUgoKUgoKU2IKUgoKCgoKmgoKCgoKmgoKCgoKmqoKCgqaSgpQAAhCigpKCgoKClKaClIKUgpSUgpSUgoKClA==", "", "", "65=UTF16PtrToString/1/1/3;136=toStringBlock/1/1/3")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/svc/mgr/recovery.go", "recovery.cs", "ABlIooKUgoK4lMoAAhCigoKUgoKmgoKClLiCgqaqgoKClIKqgoKCpqaogoKClIKqgoKCpqaogoKClIIAAhCCgoKUAAIQgoKClII=", "", "", "34=Nanoseconds/1/1/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/svc/mgr/service.go", "service.cs", "ABUwgqiCqqKCgoKCgoKUlJQAAhKCgoKIlN6CgoKCgpQACBSikoKCgoKUgpSClIKUgpaCgpSUgqqCgpQ=")]
// </GoSourcePositionMaps>

namespace go.golang.org.x.sys.windows.svc;

using static go.golang.org.x.sys.windows.svc.mgr_package;
using svc = go.golang.org.x.sys.windows.svc_package;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("mgr", ImportPath = "golang.org/x/sys/windows/svc/mgr")]
public static partial class mgr_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct Config {}
    public partial struct LockStatus {}
    public partial struct Mgr {}
    public partial struct RecoveryAction {}
    public partial struct Service {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸgolang_orgꓸxꓸsysꓸwindows() => builtin.initPackage(typeof(go.golang.org.x.sys.windows_package));
    [GoInit] internal static void initᴛᴛimportꓸgolang_orgꓸxꓸsysꓸwindowsꓸsvc() => builtin.initPackage(typeof(go.golang.org.x.sys.windows.svc_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(mgr_package.Mgr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mgrᴛMgr;
[GoMethodHost(typeof(mgr_package.Service)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mgrᴛService;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mgrᴛMgr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Disconnect(this ref Mgr m) => mgr_package.Disconnect⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<LockStatus>, error) LockStatus(this ref Mgr m) => mgr_package.LockStatus⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Service>, error) CreateService(this ref Mgr m, @string name, @string exepath, Config c, params ꓸꓸꓸstring argsʗp) => mgr_package.CreateService⁔(ref m, name, exepath, c, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Service>, error) OpenService(this ref Mgr m, @string name) => mgr_package.OpenService⁔(ref m, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) ListServices(this ref Mgr m) => mgr_package.ListServices⁔(ref m);
}
partial class mgrᴛService {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Config, error) Config(this ref Service s) => mgr_package.Config⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UpdateConfig(this ref Service s, Config c) => mgr_package.UpdateConfig⁔(ref s, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) queryServiceConfig2(this ref Service s, uint32 infoLevel) => mgr_package.queryServiceConfig2⁔(ref s, infoLevel);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetRecoveryActions(this ref Service s, slice<RecoveryAction> recoveryActions, uint32 resetPeriod) => mgr_package.SetRecoveryActions⁔(ref s, recoveryActions, resetPeriod);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<RecoveryAction>, error) RecoveryActions(this ref Service s) => mgr_package.RecoveryActions⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ResetRecoveryActions(this ref Service s) => mgr_package.ResetRecoveryActions⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint32, error) ResetPeriod(this ref Service s) => mgr_package.ResetPeriod⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetRebootMessage(this ref Service s, @string msg) => mgr_package.SetRebootMessage⁔(ref s, msg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) RebootMessage(this ref Service s) => mgr_package.RebootMessage⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetRecoveryCommand(this ref Service s, @string cmd) => mgr_package.SetRecoveryCommand⁔(ref s, cmd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) RecoveryCommand(this ref Service s) => mgr_package.RecoveryCommand⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetRecoveryActionsOnNonCrashFailures(this ref Service s, bool flag) => mgr_package.SetRecoveryActionsOnNonCrashFailures⁔(ref s, flag);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) RecoveryActionsOnNonCrashFailures(this ref Service s) => mgr_package.RecoveryActionsOnNonCrashFailures⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Delete(this ref Service s) => mgr_package.Delete⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this ref Service s) => mgr_package.Close⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Start(this ref Service s, params ꓸꓸꓸstring argsʗp) => mgr_package.Start⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (svc.Status, error) Control(this ref Service s, svc.Cmd c) => mgr_package.Control⁔(ref s, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (svc.Status, error) Query(this ref Service s) => mgr_package.Query⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) ListDependentServices(this ref Service s, svc.ActivityStatus status) => mgr_package.ListDependentServices⁔(ref s, status);
}
// </MethodForwarders>
