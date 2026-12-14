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
global using cryptoꓸPrivateKey = object;
global using cryptoꓸPublicKey = object;
using crypto = go.crypto_package;
using ecdh = go.crypto.ecdh_package;
using io = go.io_package;
// </ImportedTypeAliases>

using go;
using static go.crypto.ecdsa_package;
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
[assembly: GoImplement<PrivateKey, go.crypto.elliptic_package.Curve>(Promoted = true)]
[assembly: GoImplement<PublicKey, go.crypto.elliptic_package.Curve>(Promoted = true)]
[assembly: GoImplement<go.math.rand.rand_package.ChaCha8, io_package.Reader>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(PrivateKey))]
[assembly: GoFieldAccess(typeof(PublicKey))]
[assembly: GoFieldAccess(typeof(go.crypto.@internal.fips140.ecdsa_package.Signature))]
[assembly: GoFieldAccess(typeof(go.crypto.elliptic_package.CurveParams))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/ecdsa/ecdsa.go", "ecdsa.cs", "AEJ+AAgCgoKUgoKUAAIQ0oKClAANLAAOAoKUlKSkpKS4ooKClAAGHAANApSkpKSkuKKCgpQAECrSgoKUgoKUpoKUpKSkupKssoKClKrSAAYiAA4ClKSkpKS4ooKClIKClAAGHgAOApSkpKSkuKKCgpQAAiQADwKClIIAAhDSgoKClJSUlJSkpKSk+KKClIKClAACGAALAoKCgpSUlJSUpKSkpLiigpSCgsqCgpQACgaigpSCgpSUpKSkpPiigoKUkoKUgoKUpoKCooKU6sKClIKClJKClAADEvKCgoKUlJSUpKSkpLiigoKUgoKUgpTmsoKCipSmooKClKaigoKUxqKCgpQADQrCgoK4gpSCpoKCgpSUAA0SwpSClIKmgoKCgoLowpSUgoKC", "466-469:1;483-488:1;595-597:1;597-600:2", "453=crypto.Hash.New", "666=Empty/1/2/1,ReadASN1Integer/1/2/2,ReadASN1Integer/2/2/3,Empty/2/2/4")]
[assembly: GoPositionMap("crypto/ecdsa/ecdsa_legacy.go", "ecdsa_legacy.cs", "ABosooKmgoKmgoKCgqyygoKCpoKCgpSmAAUYAA4CgoKmgoKCipSmooKmlpKClIKUgpSmgoKUgoKCgoKmlIKCgriCgoKCgoK4AAISAAkCgpSCgpSmgoKmgoKUlIKUgpSCuIKUgoKClIKClIKUgqaY0oKCgoKUgpSCgg==", "", "", "93=Empty/1/2/1,ReadASN1Integer/1/2/2,ReadASN1Integer/2/2/3,Empty/2/2/4")]
[assembly: GoPositionMap("crypto/ecdsa/notboring.go", "notboring.cs", "AAsWgpSC")]
// </GoSourcePositionMaps>

namespace go.crypto;

using static go.crypto.ecdsa_package;
using crypto = go.crypto_package;
using ecdh = go.crypto.ecdh_package;
using io = go.io_package;

[GoPackage("ecdsa")]
public static partial class ecdsa_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoBoxViews] public partial struct PrivateKey {}
    [GoBoxViews] public partial struct PublicKey {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸcrypto() => builtin.initPackage(typeof(crypto_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸecdh() => builtin.initPackage(typeof(go.crypto.ecdh_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸelliptic() => builtin.initPackage(typeof(go.crypto.elliptic_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸboring() => builtin.initPackage(typeof(go.crypto.@internal.boring_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸboringꓸbbig() => builtin.initPackage(typeof(go.crypto.@internal.boring.bbig_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140cache() => builtin.initPackage(typeof(go.crypto.@internal.fips140cache_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140hash() => builtin.initPackage(typeof(go.crypto.@internal.fips140hash_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140only() => builtin.initPackage(typeof(go.crypto.@internal.fips140only_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸecdsa() => builtin.initPackage(typeof(go.crypto.@internal.fips140.ecdsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸnistec() => builtin.initPackage(typeof(go.crypto.@internal.fips140.nistec_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸrand() => builtin.initPackage(typeof(go.crypto.@internal.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha512() => builtin.initPackage(typeof(go.crypto.sha512_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsubtle() => builtin.initPackage(typeof(go.crypto.subtle_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrandꓸv2() => builtin.initPackage(typeof(math.rand.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸvendorꓸgolang_orgꓸxꓸcryptoꓸcryptobyte() => builtin.initPackage(typeof(vendor.golang.org.x.crypto.cryptobyte_package));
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
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class ecdsaᴛPrivateKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<ecdh.PrivateKey>, error) ECDH(this ж<PrivateKey> Ꮡpriv) => ecdsa_package.ECDH⁔(Ꮡpriv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static cryptoꓸPublicKey Public(this ж<PrivateKey> Ꮡpriv) => ecdsa_package.Public⁔(Ꮡpriv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ref PrivateKey priv, cryptoꓸPrivateKey x) => ecdsa_package.Equal⁔(ref priv, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Bytes(this ж<PrivateKey> Ꮡpriv) => ecdsa_package.Bytes⁔(Ꮡpriv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Sign(this ж<PrivateKey> Ꮡpriv, io.Reader random, slice<byte> digest, crypto.SignerOpts opts) => ecdsa_package.Sign⁔(Ꮡpriv, random, digest, opts);
}
partial class ecdsaᴛPublicKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<ecdh.PublicKey>, error) ECDH(this ж<PublicKey> Ꮡpub) => ecdsa_package.ECDH⁔(Ꮡpub);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ref PublicKey pub, cryptoꓸPublicKey x) => ecdsa_package.Equal⁔(ref pub, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Bytes(this ж<PublicKey> Ꮡpub) => ecdsa_package.Bytes⁔(Ꮡpub);
}
// </MethodForwarders>
