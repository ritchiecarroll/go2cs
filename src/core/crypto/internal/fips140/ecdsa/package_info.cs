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
// </ImportedTypeAliases>

using go;
using static go.crypto.@internal.fips140.ecdsa_package;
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
[assembly: GoImplement<blockAlignedPersonalizationString, personalizationString>]
[assembly: GoImplement<go.crypto.@internal.fips140.nistec_package.P224Point, Point<go.crypto.@internal.fips140.nistec_package.P224Point>>(ConstraintProxy = true)]
[assembly: GoImplement<go.crypto.@internal.fips140.nistec_package.P256Point, Point<go.crypto.@internal.fips140.nistec_package.P256Point>>(ConstraintProxy = true)]
[assembly: GoImplement<go.crypto.@internal.fips140.nistec_package.P384Point, Point<go.crypto.@internal.fips140.nistec_package.P384Point>>(ConstraintProxy = true)]
[assembly: GoImplement<go.crypto.@internal.fips140.nistec_package.P521Point, Point<go.crypto.@internal.fips140.nistec_package.P521Point>>(ConstraintProxy = true)]
[assembly: GoImplement<go.crypto.@internal.fips140.sha512_package.Digest, hash_package.Hash>(Pointer = true)]
[assembly: GoImplement<plainPersonalizationString, personalizationString>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("crypto", Standard = true)]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(PrivateKey))]
[assembly: GoFieldAccess(typeof(Signature))]
[assembly: GoFieldAccess(typeof(hmacDRBG))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/internal/fips140/ecdsa/cast.go", "cast.cs", "ABIglAAWLoIADxiigoKigoKUyIKCgri4ggAMGoKCgpSClIKUyIKCgoIADBqigoKUgpSClA==", "55-63:1")]
[assembly: GoPositionMap("crypto/internal/fips140/ecdsa/ecdsa.go", "ecdsa.cs", "ABs4gqaCAAcQggAjPqKCgoKUgqakgriCpu6kgsqCptykgriCpgAHEKSCuIKmAA8a8oKCgoKUgpSCgpSClJLqAAkIgpSCgpSo0oKUhoKmAAgOggACEgAIAoKCggALGKaClAAHEIKCpoIAEiYACgKClILugoIACBKkAAIQAAsCgpSCgpKqwoKCAAgGxoKClIK4gpSCgpSCgtyCpoKUgoKUgoKmgqao0oKUgoKClNyqAAgKgoKCpoKCAAMS0oKUgoKCgqYABhQADAKClIKCAAoGxoKCpoKClIKUgoKUgqaCpoKmgoKmgoKmgoKmgoKmgpQ=", "204-206:1;337-340:1", "", "243=Bytes/1/2/3,Bytes/2/2/5")]
[assembly: GoPositionMap("crypto/internal/fips140/ecdsa/ecdsa_noasm.go", "ecdsa_noasm.cs", "AAgSoqai")]
[assembly: GoPositionMap("crypto/internal/fips140/ecdsa/hmacdrbg.go", "hmacdrbg.cs", "ACNO7ty0lKqmpriCgoKCgpS0goKCgraUgoKUgoKCgoKUtIKCgoK2lIKClIKCAAIQ8qaigoK6pJSCpoKmgqaCgoIACBKCgoKUgoKU", "57-59:1")]
// </GoSourcePositionMaps>

namespace go.crypto.@internal.fips140;

using static go.crypto.@internal.fips140.ecdsa_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("ecdsa")]
public static partial class ecdsa_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface personalizationString {}
    internal partial struct blockAlignedPersonalizationString {}
    internal partial struct curveID {}
    internal partial struct plainPersonalizationString {}
    public partial interface Point<P> {}
    public partial struct Curve<P> {}
    [GoBoxViews] public partial struct PrivateKey {}
    public partial struct PublicKey {}
    [GoBoxViews] public partial struct Signature {}
    [GoBoxViews] public partial struct hmacDRBG {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140() => builtin.initPackage(typeof(go.crypto.@internal.fips140_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸbigmod() => builtin.initPackage(typeof(go.crypto.@internal.fips140.bigmod_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸcheck() => builtin.initPackage(typeof(go.crypto.@internal.fips140.check_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸdrbg() => builtin.initPackage(typeof(go.crypto.@internal.fips140.drbg_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸhmac() => builtin.initPackage(typeof(go.crypto.@internal.fips140.hmac_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸnistec() => builtin.initPackage(typeof(go.crypto.@internal.fips140.nistec_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸsha512() => builtin.initPackage(typeof(go.crypto.@internal.fips140.sha512_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸhash() => builtin.initPackage(typeof(hash_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(ecdsa_package.PrivateKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ecdsaᴛPrivateKey;
[GoMethodHost(typeof(ecdsa_package.PublicKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ecdsaᴛPublicKey;
[GoMethodHost(typeof(ecdsa_package.blockAlignedPersonalizationString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ecdsaᴛblockAlignedPersonalizationString;
[GoMethodHost(typeof(ecdsa_package.hmacDRBG)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ecdsaᴛhmacDRBG;
[GoMethodHost(typeof(ecdsa_package.plainPersonalizationString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ecdsaᴛplainPersonalizationString;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class ecdsaᴛPrivateKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref PrivateKey priv) => ecdsa_package.Bytes⁔(ref priv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<PublicKey> PublicKey(this ж<PrivateKey> Ꮡpriv) => ecdsa_package.PublicKey⁔(Ꮡpriv);
}
partial class ecdsaᴛPublicKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref PublicKey pub) => ecdsa_package.Bytes⁔(ref pub);
}
partial class ecdsaᴛblockAlignedPersonalizationString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void isPersonalizationString(this blockAlignedPersonalizationString _) => ecdsa_package.isPersonalizationString⁔(_);
}
partial class ecdsaᴛhmacDRBG {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Generate(this ref hmacDRBG d, slice<byte> @out) => ecdsa_package.Generate⁔(ref d, @out);
}
partial class ecdsaᴛplainPersonalizationString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void isPersonalizationString(this plainPersonalizationString _) => ecdsa_package.isPersonalizationString⁔(_);
}
// </MethodForwarders>
