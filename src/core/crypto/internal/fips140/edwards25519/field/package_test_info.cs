// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.crypto.@internal.fips140.edwards25519.field_package;

// <ImportedTypeAliases>
using big = go.math.big_package;
using mathrand = go.math.rand_package;
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static global::go.crypto.@internal.fips140.edwards25519.field_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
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
[assembly: GoFieldAccess(typeof(TestSetBytesRoundTrip_feRTTest))]
[assembly: GoFieldAccess(typeof(global::go.crypto.@internal.fips140.edwards25519.field_package.Element))]
[assembly: GoFieldAccess(typeof(go.testing.quick_package.Config))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/field/fe_alias_test.go", "fe_alias_test.cs", "AAwYgqLGgILIgILIuIKy1oCCyIKAgraCgILIgILIgoCCtoKAgraCgILIAAkcAAoCABAwggALIIKUtKSC", "13-28:1;32-74:1;102-104:1;111-114:2;118-120:3;124-126:4")]
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/field/fe_test.go", "fe_test.cs", "ABcogqqigoKUpqKCAAoYAAsYABEmogASEqKClKrCroLEgoKmgoKCgpSmgriCgoKCgqaCgoKCpoKCgoKCgoKCAAkIgqK4lJSAgraiyoKClICCqAAKHrKCgoLKgoKUpoKylIKClIKmgpSUgrrCgqaCooKClIK4gqaCgoKUqJKUgoKCgpSCuKaCgoIACBLekoKkgoKUgqaUgoKUlIKUgriCgpSCgqaCgriCgoKkgoKUgqaUgoKUlIKClIKmgoKCgoK4goKUpIKUgqaUgqaUgriCkoKCpoKUgoKmpoIACgiEAChcgoKCgoKCyoKCgpSClIKmpoK4goKCgoKUgpSCgqaogriCgoKU", "107-121:1;156-164:1;169-178:2;216-231:1;411-426:1;493-505:1;513-529:1", "", "42=Uint64/1/5/1,Uint64/2/5/2,Uint64/3/5/3,Uint64/4/5/4,Uint64/5/5/5;86=Intn/1/5/1,Intn/2/5/2,Intn/3/5/3,Intn/4/5/4,Intn/5/5/5;119=Len64/2/5/1,Len64/3/5/2,Len64/4/5/3,Len64/5/5/4;570=isInBounds/2/2/1")]
// </GoSourcePositionMaps>

namespace go.crypto.@internal.fips140.edwards25519;

using static global::go.crypto.@internal.fips140.edwards25519.field_internal_test_package;
using big = go.math.big_package;
using mathrand = go.math.rand_package;
using reflect = go.reflect_package;

[GoPackage("field")]
public static partial class field_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("target")] partial struct TestAliasing_target {}
    [GoLocalName("feRTTest")] partial struct TestSetBytesRoundTrip_feRTTest {}
    [GoLocalName("test")] partial struct TestSqrtRatio_test {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(go.crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸquick() => builtin.initPackage(typeof(go.testing.quick_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.crypto.@internal.fips140.edwards25519.field_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.crypto.@internal.fips140.edwards25519.field_package.Element)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class field_internal_testᴛElement;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class field_internal_testᴛElement {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this global::go.crypto.@internal.fips140.edwards25519.field_package.Element v) => field_internal_test_package.String⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Value Generate(this global::go.crypto.@internal.fips140.edwards25519.field_package.Element _, ж<mathrand.Rand> Ꮡrand, nint size) => field_internal_test_package.Generate⁔(_, Ꮡrand, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.crypto.@internal.fips140.edwards25519.field_package.Element> fromBig(this ж<global::go.crypto.@internal.fips140.edwards25519.field_package.Element> Ꮡv, ж<big.Int> Ꮡn) => field_internal_test_package.fromBig⁔(Ꮡv, Ꮡn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.crypto.@internal.fips140.edwards25519.field_package.Element> fromDecimal(this ж<global::go.crypto.@internal.fips140.edwards25519.field_package.Element> Ꮡv, @string s) => field_internal_test_package.fromDecimal⁔(Ꮡv, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<big.Int> toBig(this ref global::go.crypto.@internal.fips140.edwards25519.field_package.Element v) => field_internal_test_package.toBig⁔(ref v);
}
// </MethodForwarders>
