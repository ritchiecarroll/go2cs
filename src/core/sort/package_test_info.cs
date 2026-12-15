// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.sort_package;
global using static global::go.sort_internal_test_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.sort_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b6120696e743b206220696e747d", "intPairsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206e20696e743b20662066756e6328696e742920626f6f6c3b206920696e747d", "testsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20726573756c7420696e743b206920696e747d", "wrappertestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<ByName, sort_package.Interface>]
[assembly: GoImplement<ByWeight, sort_package.Interface>]
[assembly: GoImplement<adversaryTestingData, sort_package.Interface>(Pointer = true)]
[assembly: GoImplement<intPairs, sort_package.Interface>]
[assembly: GoImplement<multiSorter, sort_package.Interface>(Pointer = true)]
[assembly: GoImplement<myStructs, sort_package.Interface>]
[assembly: GoImplement<nonDeterministicTestingData, sort_package.Interface>(Pointer = true)]
[assembly: GoImplement<planetSorter, sort_package.Interface>(Pointer = true)]
[assembly: GoImplement<testingData, sort_package.Interface>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(Change))]
[assembly: GoFieldAccess(typeof(Organ))]
[assembly: GoFieldAccess(typeof(Planet))]
[assembly: GoFieldAccess(typeof(adversaryTestingData))]
[assembly: GoFieldAccess(typeof(myStruct))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("sort/example_keys_test.go", "example_keys_test.cs", "ABk2krgACBSSqJKokqYADBCkhoaGuoKUgpSClII=", "66-68:1;69-71:2;72-74:3;75-77:4")]
[assembly: GoPositionMap("sort/example_multi_test.go", "example_multi_test.cs", "ABs4soKqwsySqJIAAhLihJKCgqa23KYAEh7EhoaGgriCpoKUgpSClII=", "95-97:1;98-100:2;101-103:3;104-106:4")]
[assembly: GoPositionMap("sort/example_wrapper_test.go", "example_wrapper_test.cs", "AA0cAAgSgvz81IIACBKCgpSCggASJoKC")]
[assembly: GoPositionMap("sort/search_test.go", "search_test.cs", "ABAegrr0ABg8goKCggALCoKCgoKmppQAKmCykqiCggAFEKKClKaCgoKmgpKCgICSgpSCpoLMguQACBqCgoLKgoKCgoKC5oKClIKUgoK4ooK+soKSgoLe2oKSgpSUlJSCgpSClII=", "16-18:1;123-132:1;124-126:1.1;154-154:1;227-227:1;246-249:1", "", "30=f/1/12/13,f/2/12/14,f/3/12/15,f/4/12/16,f/5/12/17,f/6/12/18,f/7/12/19,f/8/12/20,f/9/12/21,f/10/12/22,f/11/12/23,f/12/12/24;187=SearchInts/1/1/5,SearchFloat64s/1/1/6,SearchStrings/1/1/7,Search/1/3/8,Search/2/3/9,Search/3/3/10")]
[assembly: GoPositionMap("sort/sort_slices_benchmark_test.go", "sort_slices_benchmark_test.cs", "ABIosoKCgpSmgoKClKaCgoKUgsqigoKCgriigoKCgriigoKCgriigoKCgryigoKCgoKCgpSUpqKCgoKCuKKCgoKCuKKClIK4ooKUggAMGoKClIKCgoKUpoKCgoKmgpSCgsqigoKCgriigoKCgoI=", "167-167:1;186-186:1")]
[assembly: GoPositionMap("sort/sort_test.go", "sort_test.cs", "ABYogoKUgoKCgoKCuIKCgoKCgrqSgpSCpoK4goKCgoKCuIKCgoKCuIKCgoKCuIKCgoKCuIKClpKCuIKCgpSCgpSClIKCuIKCgoKCgoKCgpSCypSCgpSCgoKmgoKCgoK4goKCgoIACBKClIKClJSCgrimgoK4uIKUlKKCgoKUlIKCgoK4ooKCgpSUgoKCkriigoKClJSCgoKCuKKCgoKClIKCuKKCgoKClIKCuKKCgoKClIKCuKKCgoKClIKCuKKCgoKUgoKCgoK4ooKCgpSCgoKCkriigoKCgpSCgriigoKCgpSCkriigoKCgpSCggAaPoKCgpSCgpSCpoKCgpSmgoKClIKCgoKCgoKCgoKUtLS0tIKClILagoKUgsaCxoKUgsaClILGgri0gsiCggALGIIABxCCpoKmggAOHpSCgpSUgpSCpoK4goKCpqaCpoKCgoKUpoKCgoKUgoLKgoKCggAJEoCCgpaSgrqSkoKCgoKUgpSUpoKSgpSmgpSClIKCgpSCuIKCgpSCuIKUgoKClIK4xIKCgpSClILcgqSC+MLkooKUgoKCgoKCgoKClJSCgoKCgpSCAAkMgoKCgoI=", "53-53:1;97-99:1;100-100:2;194-198:1;236-236:1;334-334:1;360-360:1;523-523:1;527-527:1;531-531:1", "", "203=NewPCG/1/1/1,New/1/1/1", "", "197:66,198:9")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.sort_test_package;

[GoPackage("sort_test")]
public static partial class sort_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct TestFind_tests {}
    internal partial struct adversaryTestingData {}
    internal partial struct au {}
    internal partial struct earthMass {}
    internal partial struct intPairs {}
    internal partial struct intPairsᴛ1 {}
    internal partial struct myStruct {}
    internal partial struct myStructs {}
    internal partial struct nonDeterministicTestingData {}
    internal partial struct planetSorter {}
    internal partial struct testingData {}
    internal partial struct testsᴛ1 {}
    internal partial struct wrappertestsᴛ1 {}
    public partial struct ByName {}
    public partial struct ByWeight {}
    public partial struct Change {}
    public partial struct Grams {}
    public partial struct Organ {}
    public partial struct Organs {}
    public partial struct Planet {}
    public partial struct multiSorter {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(go.math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrandꓸv2() => builtin.initPackage(typeof(go.math.rand.v2.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.sort_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(sort_test_package.By)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛBy;
[GoMethodHost(typeof(sort_test_package.ByName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛByName;
[GoMethodHost(typeof(sort_test_package.ByWeight)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛByWeight;
[GoMethodHost(typeof(sort_test_package.Grams)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛGrams;
[GoMethodHost(typeof(sort_test_package.Organs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛOrgans;
[GoMethodHost(typeof(sort_test_package.adversaryTestingData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛadversaryTestingData;
[GoMethodHost(typeof(sort_test_package.intPairs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛintPairs;
[GoMethodHost(typeof(sort_test_package.multiSorter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛmultiSorter;
[GoMethodHost(typeof(sort_test_package.myStructs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛmyStructs;
[GoMethodHost(typeof(sort_test_package.nonDeterministicTestingData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛnonDeterministicTestingData;
[GoMethodHost(typeof(sort_test_package.planetSorter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛplanetSorter;
[GoMethodHost(typeof(sort_test_package.testingData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sort_testᴛtestingData;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class sort_testᴛBy {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Sort(this By by, slice<Planet> planets) => sort_test_package.Sort⁔(by, planets);
}
partial class sort_testᴛByName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this ByName s, nint i, nint j) => sort_test_package.Less⁔(s, i, j);
}
partial class sort_testᴛByWeight {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this ByWeight s, nint i, nint j) => sort_test_package.Less⁔(s, i, j);
}
partial class sort_testᴛGrams {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Grams g) => sort_test_package.String⁔(g);
}
partial class sort_testᴛOrgans {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this Organs s) => sort_test_package.Len⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap(this Organs s, nint i, nint j) => sort_test_package.Swap⁔(s, i, j);
}
partial class sort_testᴛadversaryTestingData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref adversaryTestingData d) => sort_test_package.Len⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this ref adversaryTestingData d, nint i, nint j) => sort_test_package.Less⁔(ref d, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this ref adversaryTestingData d, nint i, nint j) => sort_test_package.Swap⁔(ref d, i, j);
}
partial class sort_testᴛintPairs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this intPairs d) => sort_test_package.Len⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this intPairs d, nint i, nint j) => sort_test_package.Less⁔(d, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this intPairs d, nint i, nint j) => sort_test_package.Swap⁔(d, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void initB(this intPairs d) => sort_test_package.initB⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool inOrder(this intPairs d) => sort_test_package.inOrder⁔(d);
}
partial class sort_testᴛmultiSorter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Sort(this ж<multiSorter> Ꮡms, slice<Change> changes) => sort_test_package.Sort⁔(Ꮡms, changes);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this ref multiSorter ms) => sort_test_package.Len⁔(ref ms);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap(this ref multiSorter ms, nint i, nint j) => sort_test_package.Swap⁔(ref ms, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this ref multiSorter ms, nint i, nint j) => sort_test_package.Less⁔(ref ms, i, j);
}
partial class sort_testᴛmyStructs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this myStructs s) => sort_test_package.Len⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this myStructs s, nint i, nint j) => sort_test_package.Less⁔(s, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this myStructs s, nint i, nint j) => sort_test_package.Swap⁔(s, i, j);
}
partial class sort_testᴛnonDeterministicTestingData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref nonDeterministicTestingData t) => sort_test_package.Len⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this ref nonDeterministicTestingData t, nint i, nint j) => sort_test_package.Less⁔(ref t, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this ref nonDeterministicTestingData t, nint i, nint j) => sort_test_package.Swap⁔(ref t, i, j);
}
partial class sort_testᴛplanetSorter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref planetSorter s) => sort_test_package.Len⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this ref planetSorter s, nint i, nint j) => sort_test_package.Swap⁔(ref s, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this ref planetSorter s, nint i, nint j) => sort_test_package.Less⁔(ref s, i, j);
}
partial class sort_testᴛtestingData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref testingData d) => sort_test_package.Len⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this ref testingData d, nint i, nint j) => sort_test_package.Less⁔(ref d, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this ref testingData d, nint i, nint j) => sort_test_package.Swap⁔(ref d, i, j);
}
// </MethodForwarders>
