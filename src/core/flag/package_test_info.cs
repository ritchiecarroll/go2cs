// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.flag_package;
global using static global::go.flag_internal_test_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.flag_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<URLValue, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<boolFlagVar, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<flagVar, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<interval, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<zeroPanicker, flag_package.Value>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(flag_package.Flag))]
[assembly: GoFieldAccess(typeof(flag_package.FlagSet))]
[assembly: GoFieldAccess(typeof(global::go.flag_package.FlagSet))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("flag/example_test.go", "example_test.cs", "ABEi/oKYggAFEKLsAAgMgpSCgoKUlAAIEqam")]
[assembly: GoPositionMap("flag/example_value_test.go", "example_value_test.cs", "ABEigoKUpoKClJSmAAkEgoKUgg==")]
[assembly: GoPositionMap("flag/flag_test.go", "flag_test.cs", "ACAwgoKUADAGgoKCgoKCgoKCgoKUgoKCgoKClLS0tLSkgsiCgoKCpoKCgoKCuIKCgoKCgoKCgoKCgoKCgqiSgJKCuIKCgoKCgoKCgpSCgoKCgpSktLS0tLS0tKSC2OaCgoCSgpSCACcIooKUgoKCgoKCgoKCggALGIKUgpSClIKUgpSClIKUgpSClIKUgpSCgoLogoCS5oLcgqaCgvaCgoKCgoKClIKUgoIACAiCgoKCgoKUgIKkgpSCgpaSgoKCpoKCmICCtoCCgoCCAAkIgoKCgJKCggAIEoKmgoKUpoKmgoKCgoKCgoKCuIKmgviCgoKCgoKClIKCgoKUlIKCgoL4goKCgoKCggAJDKKAkoKQkoKCgpSCgoKClIKUABUGkoKCgJKClIKClIKUgoKmgoKUgpSClpKCgoKClIIAChaCgqaCgpQAUEyCgoKCgoKCgoKCgoKCgoKCgoKCgoKC+pKClIKCgoCCpICCAAgKkoKCgoCSgoKCgpT0goKCgpSClIKUgqaCgoKClIKUgpSCAAsIgoKCgoKCgoKCgpSCgoKClIIACAqC7oKCgoKCgoKUgoKClIIAEgqClIKCgoKClIKmABg6ooK6gpSClILcgoKCpLSC1raC5IIAChyylIKClKKClIIADQqCAAocgpSCgpSClJKUggAJCoKCgoKCgpSAgqSClIKClpKCgoKmgoKYgIK2gIKCgIIAEQiClKaS", "41-41:1;42-42:2;46-66:3;103-103:4;120-149:1;155-155:1;231-231:1;273-276:1;297-299:2;315-315:1;403-403:1;405-405:2;426-426:1;566-566:1;725-736:1;762-765:1;797-799:1;810-813:1;834-836:2;855-857:1", "", "993=Environ/1/1/1", "", "582:52,583:9,822:69,823:9,1012:45,1013:9")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.flag_test_package;

[GoPackage("flag_test")]
public static partial class flag_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct TestExitCode_tests {}
    internal partial struct TestInvalidFlags_tests {}
    internal partial struct TestRedefinedFlags_tests {}
    internal partial struct boolFlagVar {}
    internal partial struct flagVar {}
    internal partial struct interval {}
    internal partial struct zeroPanicker {}
    public partial struct URLValue {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.flag_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(flag_test_package.URLValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flag_testᴛURLValue;
[GoMethodHost(typeof(flag_test_package.boolFlagVar)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flag_testᴛboolFlagVar;
[GoMethodHost(typeof(flag_test_package.flagVar)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flag_testᴛflagVar;
[GoMethodHost(typeof(flag_test_package.interval)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flag_testᴛinterval;
[GoMethodHost(typeof(flag_test_package.zeroPanicker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flag_testᴛzeroPanicker;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class flag_testᴛURLValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this URLValue v) => flag_test_package.String⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Set(this URLValue v, @string s) => flag_test_package.Set⁔(v, s);
}
partial class flag_testᴛboolFlagVar {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref boolFlagVar b) => flag_test_package.String⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref boolFlagVar b, @string value) => flag_test_package.Set⁔(ref b, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsBoolFlag(this ref boolFlagVar b) => flag_test_package.IsBoolFlag⁔(ref b);
}
partial class flag_testᴛflagVar {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref flagVar f) => flag_test_package.String⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref flagVar f, @string value) => flag_test_package.Set⁔(ref f, value);
}
partial class flag_testᴛinterval {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref interval i) => flag_test_package.String⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref interval i, @string value) => flag_test_package.Set⁔(ref i, value);
}
partial class flag_testᴛzeroPanicker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref zeroPanicker f, @string s) => flag_test_package.Set⁔(ref f, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref zeroPanicker f) => flag_test_package.String⁔(ref f);
}
// </MethodForwarders>
