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
using static go.crypto.@internal.fips140.aes_package;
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
[assembly: GoImplement<KeySizeError, error>]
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
[assembly: GoFieldAccess(typeof(CBCDecrypter))]
[assembly: GoFieldAccess(typeof(CBCEncrypter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/internal/fips140/aes/aes.go", "aes.cs", "AC1mksqCrMSuwsaUpqKUtLSkppSUgoKUgpSClKaUgoKUgpSClKyy")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/aes_generic.go", "aes_generic.cs", "AClUkoKUgoKCgqaCgoKmgoKCgoKCgoK4goKClIKCgpSCgoKCqJKClIKCgoKmgoKCpoKCgoKCgoKCuIKCgpSCgoKUgoKCgqiSroCYwpaSgoKUgoKCgoKU3IKCgoKCgpQ=")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/aes_noasm.go", "aes_noasm.cs", "AAwagoKmgqaCpg==")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/cast.go", "cast.cs", "AA0cgoK4uLi4goKUgoKClIKClA==", "15-46:1")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/cbc.go", "cbc.cs", "ABIo0qaUooKUgpSClIKClKaCgpSmooKUgqaCgrgABxTSppSigpSClIKUgoKUpoKClKbYgoKmgpSClIKmpoKC")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/cbc_noasm.go", "cbc_noasm.cs", "AAgSgqaC")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/const.go", "const.cs", "ABImABMoABMoABQsACFEACFEACFEACRMACFEACFEACFE")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/ctr.go", "ctr.cs", "ABcquIKUgoKmAAsQopSCgoK8woKCgoIABBLigpSCgpSUlISigoKCgoKmgoKCgriCgoKClIKCgoKUgoKCgqaEooKCAAMSwoKCgoKCpoKmgoKC", "", "", "36=BEUint64/1/2/2,BEUint64/2/2/3")]
[assembly: GoPositionMap("crypto/internal/fips140/aes/ctr_noasm.go", "ctr_noasm.cs", "AAgSsqayprKmsg==")]
// </GoSourcePositionMaps>

namespace go.crypto.@internal.fips140;

using static go.crypto.@internal.fips140.aes_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("aes")]
public static partial class aes_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("blockExpanded")] internal partial struct block {}
    [GoValueClone("enc", "dec")] internal partial struct blockExpanded {}
    [GoBoxViews] [GoValueClone("block")] public partial struct Block {}
    [GoBoxViews] [GoValueClone("b", "iv")] public partial struct CBCDecrypter {}
    [GoBoxViews] [GoValueClone("b", "iv")] public partial struct CBCEncrypter {}
    [GoValueClone("b")] public partial struct CTR {}
    public partial struct KeySizeError {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140() => builtin.initPackage(typeof(go.crypto.@internal.fips140_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸcheck() => builtin.initPackage(typeof(go.crypto.@internal.fips140.check_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸsubtle() => builtin.initPackage(typeof(go.crypto.@internal.fips140.subtle_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(aes_package.Block)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class aesᴛBlock;
[GoMethodHost(typeof(aes_package.CBCDecrypter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class aesᴛCBCDecrypter;
[GoMethodHost(typeof(aes_package.CBCEncrypter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class aesᴛCBCEncrypter;
[GoMethodHost(typeof(aes_package.CTR)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class aesᴛCTR;
[GoMethodHost(typeof(aes_package.KeySizeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class aesᴛKeySizeError;
[GoMethodHost(typeof(aes_package.blockExpanded)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class aesᴛblockExpanded;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class aesᴛBlock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint BlockSize(this ref Block c) => aes_package.BlockSize⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Encrypt(this ж<Block> Ꮡc, slice<byte> dst, slice<byte> src) => aes_package.Encrypt⁔(Ꮡc, dst, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Decrypt(this ж<Block> Ꮡc, slice<byte> dst, slice<byte> src) => aes_package.Decrypt⁔(Ꮡc, dst, src);
}
partial class aesᴛCBCDecrypter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint BlockSize(this ref CBCDecrypter c) => aes_package.BlockSize⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CryptBlocks(this ж<CBCDecrypter> Ꮡc, slice<byte> dst, slice<byte> src) => aes_package.CryptBlocks⁔(Ꮡc, dst, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIV(this ref CBCDecrypter x, slice<byte> iv) => aes_package.SetIV⁔(ref x, iv);
}
partial class aesᴛCBCEncrypter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint BlockSize(this ref CBCEncrypter c) => aes_package.BlockSize⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CryptBlocks(this ж<CBCEncrypter> Ꮡc, slice<byte> dst, slice<byte> src) => aes_package.CryptBlocks⁔(Ꮡc, dst, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIV(this ref CBCEncrypter x, slice<byte> iv) => aes_package.SetIV⁔(ref x, iv);
}
partial class aesᴛCTR {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void XORKeyStream(this ж<CTR> Ꮡc, slice<byte> dst, slice<byte> src) => aes_package.XORKeyStream⁔(Ꮡc, dst, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void XORKeyStreamAt(this ж<CTR> Ꮡc, slice<byte> dst, slice<byte> src, uint64 offset) => aes_package.XORKeyStreamAt⁔(Ꮡc, dst, src, offset);
}
partial class aesᴛKeySizeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this KeySizeError k) => aes_package.Error⁔(k);
}
partial class aesᴛblockExpanded {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint roundKeysSize(this ref blockExpanded b) => aes_package.roundKeysSize⁔(ref b);
}
// </MethodForwarders>
