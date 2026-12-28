// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.runtime.debug_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.runtime.debug_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<G<G<nint>>, I>]
[assembly: GoImplement<G<nint>, I>]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("runtime/debug/example_monitor_test.go", "example_monitor_test.cs", "AA8mwgAOIJKmggAOEuKClIKUgoKUlLiCgpSClIKUyoKClLiCgoKCgpSCgg==")]
[assembly: GoPositionMap("runtime/debug/garbage_test.go", "garbage_test.cs", "ABAggpSCgriCgqaClIKUgpSClIKClIKUgoKCgpSCgpSUuIKCgqaCgsqClIKCgoKUlLjKgqaUgrgACRSUgsqCAAoWgoKClJSUggAGEoKmgoKCuIKClIKEkoKCgoKCgpaSgIK2gpSUgoKAgsiClJSCgpSCgoKClJSCgpSmAAgSgg==", "169-172:1", "", "", "", "168:52,169:9")]
[assembly: GoPositionMap("runtime/debug/heapdump_test.go", "heapdump_test.cs", "ABIcgoKUgoKUgpKCgoKUgoKU3LiCgpSCgpSCtoKCgoKmgqaCgoIABxCkgpSCgpSCgpSCkoKCgg==", "", "", "", "29:17,59:17,100:17")]
[assembly: GoPositionMap("runtime/debug/mod_test.go", "mod_test.cs", "AA0ekoKClAAlBrSspgACEK6cgoKUgsqCgoKmgg==", "55-74:1")]
[assembly: GoPositionMap("runtime/debug/stack_test.go", "stack_test.cs", "AB4sgqSCtoKClIKUgsjKgpSCABUqABICgoKC7oLcgoKCgoKUuJSCgqaCkpSCgpSUlIKClJSUgoKCggAIBoKUgoKCgoKClAALGIKClIKCpsqClILKgoKUgg==", "108-124:1")]
// </GoSourcePositionMaps>

namespace go.runtime;

using static global::go.runtime.debug_test_package;

[GoPackage("debug_test")]
public static partial class debug_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface I {}
    public partial struct G<T> {}
    public partial struct Obj {}
    public partial struct T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.runtime.debug_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(debug_test_package.G<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class debug_testᴛG;
[GoMethodHost(typeof(debug_test_package.T)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class debug_testᴛT;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class debug_testᴛG {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void M<T>(this G<T> g) => debug_test_package.M⁔<T>(g);
}
partial class debug_testᴛT {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static slice<byte> ptrmethod(this ref T t) => debug_test_package.ptrmethod⁔(ref t);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static slice<byte> method(this T t) => debug_test_package.method⁔(t);
}
// </MethodForwarders>
