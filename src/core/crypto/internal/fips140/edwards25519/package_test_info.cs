// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.crypto.@internal.fips140.edwards25519_package;

// <ImportedTypeAliases>
using mathrand = go.math.rand_package;
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static global::go.crypto.@internal.fips140.edwards25519_internal_test_package;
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
[assembly: GoFieldAccess(typeof(global::go.crypto.@internal.fips140.edwards25519_package.Point))]
[assembly: GoFieldAccess(typeof(go.testing.quick_package.Config))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/edwards25519_test.go", "edwards25519_test.cs", "ABAckpSigoKygoKCitKCgoKmgoKCyqaCgoCCpICCpIKmAAgGgpSCgoKCgpSUgoKCgpSClIKU1oKCAAgIlIKCgoKCgoKU9oIAjwGoArKSgoKUgoKUgpSClMqCgoKUpqKCgoKCgg==", "259-275:1")]
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/scalar_alias_test.go", "scalar_alias_test.cs", "AAwYgqLGgILIgILIprLWgILIgoCCtoKAgsiAgsiCgIK2goCCtoKAgsimABAE1tbW5urqqoKC", "13-28:1;30-72:2;75-77:3;78-80:4;81-83:5;84-86:6;87-91:7;88-90:7.1;92-96:8;93-95:8.1;97-101:9;98-100:9.1")]
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/scalar_test.go", "scalar_test.cs", "ABQmooKClKaSkpjCgoLGtMaCxoKC6oK2gpKkpoKSlIK4grSCgpSClICCtqKClJSAgraCgoKCgoKCgriCgpSCgpSCgqaCgqKygoKClIKClIK4poKCgoKAgraCgoKCgIK2goKCgoCCyIKCgpSmgrSSgpaSgoKClJSmgriCpJKWkoKUpoK4gu4AChaUgoLugoKCgoKkpoKClII=", "67-69:1;76-84:1;89-94:2;99-109:3;127-136:1;179-195:1;203-214:1")]
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/scalarmult_test.go", "scalarmult_test.cs", "AA4cpJaCgoKCgpSUgoKClNaCgoKClKaCgoKClKaCgoKCgpSCgoKUpoKigoKygoKCgoKmgri4kpKClIKUlKaCuKaUgoKCgoKUlIK4goKClIKCuIKSkoKCgqaC6IKClJK4gqLElIKClIKmgryylIK4opSCuKKUgg==", "70-80:1;91-102:1;140-146:1;163-174:1")]
[assembly: GoPositionMap("crypto/internal/fips140/edwards25519/tables_test.go", "tables_test.cs", "AAoWgoKUooKCpoKUgoKCgoKUgriCgpSigoKmgpSCgoKCgpSCuIKClLKCgoKmgoKUgoKClIKCgpSCuIKClLKCgoKmgoKUgoKClIKCgpSC")]
// </GoSourcePositionMaps>

namespace go.crypto.@internal.fips140;

using static global::go.crypto.@internal.fips140.edwards25519_internal_test_package;
using mathrand = go.math.rand_package;
using reflect = go.reflect_package;

[GoPackage("edwards25519")]
public static partial class edwards25519_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("test")] partial struct TestNonCanonicalPoints_test {}
    [GoValueClone("Value")] partial struct notZeroScalar {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸedwards25519ꓸfield() => builtin.initPackage(typeof(go.crypto.@internal.fips140.edwards25519.field_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(math.big_package));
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
        builtin.initPackage(typeof(global::go.crypto.@internal.fips140.edwards25519_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.crypto.@internal.fips140.edwards25519_package.Scalar)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class edwards25519_internal_testᴛScalar;
[GoMethodHost(typeof(edwards25519_internal_test_package.notZeroScalar)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class edwards25519_internal_testᴛnotZeroScalar;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class edwards25519_internal_testᴛScalar {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Value Generate(this global::go.crypto.@internal.fips140.edwards25519_package.Scalar _, ж<mathrand.Rand> Ꮡrand, nint size) => edwards25519_internal_test_package.Generate⁔(_, Ꮡrand, size);
}
partial class edwards25519_internal_testᴛnotZeroScalar {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this notZeroScalar _, ж<mathrand.Rand> Ꮡrand, nint size) => edwards25519_internal_test_package.Generate⁔(_, Ꮡrand, size);
}
// </MethodForwarders>
