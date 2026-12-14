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
using static go.crypto.@internal.fips140.mlkem_package;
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
[assembly: GoFieldAccess(typeof(DecapsulationKey1024))]
[assembly: GoFieldAccess(typeof(DecapsulationKey768))]
[assembly: GoFieldAccess(typeof(EncapsulationKey1024))]
[assembly: GoFieldAccess(typeof(EncapsulationKey768))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/internal/fips140/mlkem/cast.go", "cast.cs", "ABEgggAKEuLc3Nzc3NyCgoKCgoKUgoKClIKCgpQ=")]
[assembly: GoPositionMap("crypto/internal/fips140/mlkem/field.go", "field.cs", "ABQikoKUqJKUgqaCgqaCggAFFKKCpoKCqqKCqqKCgqr8goIADRyClpKq2ILKpgAHEPKClKjygpSs8oKCgoKCgpQACBDygpSCgoKCgoKUgpSUrvKClIKUggACEPKCgoKkAAIQ0oKCgoKUAAIQ8oKClAACENKCgoKUAAIQ8oKCgoKCgoKCgoKCgpQAAhDygoKCgoKCgoKUAAIQAAgCgoKCgoKCgoKCgoKCgriClAADENKCgoKCgoKCgoKCgoKCppSClAACEPIAAhDyAAIQ8gACEPKssoKCgoLKgoKCgoKClAAJEprilIKCgoKUyprSgoKCgpSCgoKCuKzSgoKCgpSCgoKCuIKUrLKCggAZNIKCgoKCgoKUgoKCgoKUgpSCgpSCpg==")]
[assembly: GoPositionMap("crypto/internal/fips140/mlkem/mlkem1024.go", "mlkem1024.cs", "ABk8soKCggACEPKmgriClKaClKqiAA4gpIKmgoKUggANILSC5oKCgoKCgoKCgqqigoKCqrSC5oKCgpSCgoKCAAoU8oKmgoKCooKUpoKClIKCgpSClJTclAACEAAIAoKUgoKCgoKUgoKCuIKCgoKUgoKCpoKCgoLIgoKCAAYWAAoCgoKCgpSClK7EkqaCgoKmgqqigoKs8oKCgoKSgqq0gu7igqaCgpSCgqKClJSUgoK4ruKCgoKClIKClJSCgoKUlLaUgoKUlIKilJTuwoKClLis0oKCgoKCgoKCgoKCgoKUgq7igoKCpoKUgoKklA==", "122-122:1")]
[assembly: GoPositionMap("crypto/internal/fips140/mlkem/mlkem768.go", "mlkem768.cs", "AE6yAbKCgoIAAhDypoK4gpSmgpSqogAOIKSCpoKClIIADSC0gqaCgoKCgoKCgoKqooKCgqq0gqaCgoKUgoKCggACFPKCpoKCgqKClKaCgpSCgoKUgpSU3JQAAhAACAKClIKCgoKClIKCgriCgoKClIKCgqaCgoKCyIKCggACFgAKAoKCgoKUgpSuxJKmgoKCpoKqooKCrPKCgoKCkoKqtIKu4oKmgoKUgoKigpSUlIKCuK7igoKCgpSCgpSUgoKClJS2lIKClJSCopSUrsKCgpS4AAQQ0oKCgoKCgoKCgoKCgoKUgqaCruKCgoKmgpSCgqSU", "181-181:1")]
// </GoSourcePositionMaps>

namespace go.crypto.@internal.fips140;

using static go.crypto.@internal.fips140.mlkem_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("mlkem")]
public static partial class mlkem_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("s")] internal partial struct decryptionKey {}
    [GoValueClone("s")] internal partial struct decryptionKey1024 {}
    [GoValueClone("t", "a")] internal partial struct encryptionKey {}
    [GoValueClone("t", "a")] internal partial struct encryptionKey1024 {}
    internal partial struct nttElement {}
    internal partial struct ringElement {}
    [GoBoxViews] [GoValueClone("d", "z", "ρ", "h", "encryptionKey1024", "decryptionKey1024")] public partial struct DecapsulationKey1024 {}
    [GoBoxViews] [GoValueClone("d", "z", "ρ", "h", "encryptionKey", "decryptionKey")] public partial struct DecapsulationKey768 {}
    [GoBoxViews] [GoValueClone("ρ", "h", "encryptionKey1024")] public partial struct EncapsulationKey1024 {}
    [GoBoxViews] [GoValueClone("ρ", "h", "encryptionKey")] public partial struct EncapsulationKey768 {}
    public partial struct fieldElement {}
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
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸdrbg() => builtin.initPackage(typeof(go.crypto.@internal.fips140.drbg_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸsha256() => builtin.initPackage(typeof(go.crypto.@internal.fips140.sha256_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸsha3() => builtin.initPackage(typeof(go.crypto.@internal.fips140.sha3_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸsubtle() => builtin.initPackage(typeof(go.crypto.@internal.fips140.subtle_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(mlkem_package.DecapsulationKey1024)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mlkemᴛDecapsulationKey1024;
[GoMethodHost(typeof(mlkem_package.DecapsulationKey768)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mlkemᴛDecapsulationKey768;
[GoMethodHost(typeof(mlkem_package.EncapsulationKey1024)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mlkemᴛEncapsulationKey1024;
[GoMethodHost(typeof(mlkem_package.EncapsulationKey768)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mlkemᴛEncapsulationKey768;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mlkemᴛDecapsulationKey1024 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref DecapsulationKey1024 dk) => mlkem_package.Bytes⁔(ref dk);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<EncapsulationKey1024> EncapsulationKey(this ref DecapsulationKey1024 dk) => mlkem_package.EncapsulationKey⁔(ref dk);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> sharedKey, error err) Decapsulate(this ж<DecapsulationKey1024> Ꮡdk, slice<byte> ciphertext) => mlkem_package.Decapsulate⁔(Ꮡdk, ciphertext);
}
partial class mlkemᴛDecapsulationKey768 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref DecapsulationKey768 dk) => mlkem_package.Bytes⁔(ref dk);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<EncapsulationKey768> EncapsulationKey(this ref DecapsulationKey768 dk) => mlkem_package.EncapsulationKey⁔(ref dk);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> sharedKey, error err) Decapsulate(this ж<DecapsulationKey768> Ꮡdk, slice<byte> ciphertext) => mlkem_package.Decapsulate⁔(Ꮡdk, ciphertext);
}
partial class mlkemᴛEncapsulationKey1024 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref EncapsulationKey1024 ek) => mlkem_package.Bytes⁔(ref ek);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> bytes(this ref EncapsulationKey1024 ek, slice<byte> b) => mlkem_package.bytes⁔(ref ek, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> sharedKey, slice<byte> ciphertext) Encapsulate(this ж<EncapsulationKey1024> Ꮡek) => mlkem_package.Encapsulate⁔(Ꮡek);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> sharedKey, slice<byte> ciphertext) encapsulate(this ж<EncapsulationKey1024> Ꮡek, /*[1568]*/ ж<array<byte>> Ꮡcc) => mlkem_package.encapsulate⁔(Ꮡek, Ꮡcc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> sharedKey, slice<byte> ciphertext) EncapsulateInternal(this ж<EncapsulationKey1024> Ꮡek, /*[32]*/ ж<array<byte>> Ꮡm) => mlkem_package.EncapsulateInternal⁔(Ꮡek, Ꮡm);
}
partial class mlkemᴛEncapsulationKey768 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref EncapsulationKey768 ek) => mlkem_package.Bytes⁔(ref ek);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> bytes(this ref EncapsulationKey768 ek, slice<byte> b) => mlkem_package.bytes⁔(ref ek, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> sharedKey, slice<byte> ciphertext) Encapsulate(this ж<EncapsulationKey768> Ꮡek) => mlkem_package.Encapsulate⁔(Ꮡek);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> sharedKey, slice<byte> ciphertext) encapsulate(this ж<EncapsulationKey768> Ꮡek, /*[1088]*/ ж<array<byte>> Ꮡcc) => mlkem_package.encapsulate⁔(Ꮡek, Ꮡcc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> sharedKey, slice<byte> ciphertext) EncapsulateInternal(this ж<EncapsulationKey768> Ꮡek, /*[32]*/ ж<array<byte>> Ꮡm) => mlkem_package.EncapsulateInternal⁔(Ꮡek, Ꮡm);
}
// </MethodForwarders>
