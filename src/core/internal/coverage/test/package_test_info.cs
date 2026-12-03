// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.

// <ImportedTypeAliases>
using encodecounter = go.@internal.coverage.encodecounter_package;
// </ImportedTypeAliases>

using go;
using static global::go.@internal.coverage.test_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<ctrVis, go.@internal.coverage.encodecounter_package.CounterVisitor>(Pointer = true)]
[assembly: GoImplement<go.@internal.coverage.slicewriter_package.WriteSeeker, io_package.WriteSeeker>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.ReadSeeker>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/coverage/test/counter_test.go", "counter_test.cs", "ABgsgoKCpqaCAAoOgsqCgoKmpsqUhKaCgoKCuIKClIKCgpSClJaSgpKCuIKUgpSCgoKClIKClIKCgoKUgoKCpoKAgoKCttSygoKCgqamgoKCgoKCgoKCgoKCgpSUlJSCgpSCgqaCuIKokoKSgriClIKUgoKUgqaCgpSmgoKCgriCgoKCgoKUgoKCuA==", "45-52:1;91-95:2;187-191:1", "", "61=mkfunc/1/3/1,mkfunc/2/3/2,mkfunc/3/3/3", "", "98:67,99:13,204:64,205:9")]
[assembly: GoPositionMap("internal/coverage/test/roundtrip_test.go", "roundtrip_test.cs", "ABYmgoKCgpQACAamgoKCgoKUgoKCgoKUgoKUgoKUgoKUgoIACwiUgoKCgoKUAAcQgoKmAAgSgoK4gqaCgoKUgoKmgoKUgoKmgoKCgpSCgsqCgoKCgoK4lMqU5oKCgoKmgoKUgoKmooKClPaCpoKCgqaCgoKCgoKUgsqClIKCppSCgpSCgpSCuIKClIKClIKCgpSCgoKmgoKCgoKClIKCgqaCgoKmgoK4uKiCgoKCgpSCgoKCgoIABxCCuIKmgoKClIKClIKCgpSCgg==", "", "", "166=Sprintf/1/2/1,Sprintf/2/2/2")]
// </GoSourcePositionMaps>

namespace go.@internal.coverage;

using static global::go.@internal.coverage.test_internal_test_package;
using encodecounter = go.@internal.coverage.encodecounter_package;

[GoPackage("test")]
public static partial class test_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverage() => builtin.initPackage(typeof(go.@internal.coverage_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸdecodecounter() => builtin.initPackage(typeof(go.@internal.coverage.decodecounter_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸdecodemeta() => builtin.initPackage(typeof(go.@internal.coverage.decodemeta_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸencodecounter() => builtin.initPackage(typeof(go.@internal.coverage.encodecounter_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸencodemeta() => builtin.initPackage(typeof(go.@internal.coverage.encodemeta_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸslicewriter() => builtin.initPackage(typeof(go.@internal.coverage.slicewriter_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(test_internal_test_package.ctrVis)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class test_internal_testᴛctrVis;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class test_internal_testᴛctrVis {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error VisitFuncs(this ref ctrVis v, encodecounter.CounterVisitorFn f) => test_internal_test_package.VisitFuncs⁔(ref v, f);
}
// </MethodForwarders>
