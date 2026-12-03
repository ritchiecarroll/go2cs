// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.crypto.cipher_package;

// <ImportedTypeAliases>
using cipher = go.crypto.cipher_package;
// </ImportedTypeAliases>

using go;
using static global::go.crypto.cipher_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b6b657920737472696e673b20697620737472696e673b20706c61696e7465787420737472696e673b206369706865727465787420737472696e677d", "cfbTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6b657920737472696e673b206e6f6e636520737472696e673b20706c61696e7465787420737472696e673b20616420737472696e673b20726573756c7420737472696e677d", "aesGCMTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206b6579205b5d627974653b206976205b5d627974653b20696e205b5d627974653b206f7574205b5d627974657d", "cbcAESTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<block, go.crypto.cipher_package.Block>(Promoted = true)]
[assembly: GoImplement<block, go.crypto.cipher_package.Block>]
[assembly: GoImplement<go.crypto.@internal.fips140.aes.gcm_package.GCMWithCounterNonce, go.crypto.cipher_package.AEAD>(Pointer = true)]
[assembly: GoImplement<go.crypto.@internal.fips140.aes.gcm_package.GCMWithXORCounterNonce, go.crypto.cipher_package.AEAD>(Pointer = true)]
[assembly: GoImplement<go.math.rand_package.Rand, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<noopBlock, go.crypto.cipher_package.Block>]
[assembly: GoImplement<specialCBC, go.crypto.cipher_package.BlockMode>(Promoted = true)]
[assembly: GoImplement<specialCBC, go.crypto.cipher_package.BlockMode>]
[assembly: GoImplement<specialCTR, go.crypto.cipher_package.Stream>(Promoted = true)]
[assembly: GoImplement<specialCTR, go.crypto.cipher_package.Stream>]
[assembly: GoImplement<specialGCM, go.crypto.cipher_package.AEAD>(Promoted = true)]
[assembly: GoImplement<specialGCM, go.crypto.cipher_package.AEAD>]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<wrapper, go.crypto.cipher_package.Block>(Pointer = true)]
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
[assembly: GoPositionMap("crypto/cipher/benchmark_test.go", "benchmark_test.cs", "AA0cooKUgoKCgoKUgoK4ooKUgoKCgoKUlIKCuIKCgpSCpoKUgsqilIKCgpSCggAKFoKCgoKClIKUgtyigpSCgoKCgriigpSCgoKCgg==", "52-54:1;55-57:2;59-61:3;62-64:4;92-102:1;93-95:1.1;96-98:1.2;99-101:1.3")]
[assembly: GoPositionMap("crypto/cipher/cbc_aes_test.go", "cbc_aes_test.cs", "ABsqACtcgqaCgoKCgqaUgpSCgsqCpoKCgoKCppSClIKC")]
[assembly: GoPositionMap("crypto/cipher/cbc_test.go", "cbc_test.cs", "ABgokoKCgpSClIKCpsqClIKUgoKm+IKCgoKUgqaCgoI=", "21-37:1;23-35:1.1;39-51:2")]
[assembly: GoPositionMap("crypto/cipher/cfb_test.go", "cfb_test.cs", "ABssABo6goKCgpSCgpSCgpSCgqaCgqaCgpSCpoKClILKgoKCgqaCgoKCgoKUgoKClIIACQiEhIKUgpSCgqaSlJLKgpSClIKCppKUkg==", "122-139:1;133-135:1.1;136-138:1.2;142-159:2;153-155:2.1;156-158:2.2")]
[assembly: GoPositionMap("crypto/cipher/common_test.go", "common_test.cs", "AAgS7pTKyg==")]
[assembly: GoPositionMap("crypto/cipher/ctr_aes_test.go", "ctr_aes_test.cs", "AB46pAAnXIKmgoKUgoKCpoKCgoKCgriCgoKCgoK4gsqCAAsMsoKCgpSCppQABhaysoKClJSClIKUggANGoKCgoKClIKUAAsYsoKClIKigoKClJSmgsqSwpLCgoKCgoKCAAkUgoKClAAWDLKUgpQADBqCsoKCgoKmsoKypoKUgoKCggAMFpKCpoKClIKygpSCgpSCpoKUhJKCgpSCgpSCgoLegtyCgoKClA==", "148-171:1;203-236:1;221-234:1.1;223-232:1.1.1;271-298:1;279-296:1.1;281-294:1.1.1;313-352:1", "", "170=extractCounters/1/2/6,extractCounters/2/2/7;301=parseHex/1/10/1,parseHex/2/10/2,parseHex/3/10/3,parseHex/4/10/4,parseHex/5/10/5,parseHex/6/10/6,parseHex/7/10/7,parseHex/8/10/8,parseHex/9/10/9,parseHex/10/10/10")]
[assembly: GoPositionMap("crypto/cipher/ctr_test.go", "ctr_test.cs", "ABQmgoKUgoKCgsqCgriCgoKCgoKUgoKCgoKUgoKCyoKCgoKUgpSCgqbKgpSClIKCpriCgoKC", "62-78:1;64-76:1.1;80-92:2")]
[assembly: GoPositionMap("crypto/cipher/gcm_fips140v1.26_test.go", "gcm_fips140v1.26_test.cs", "ACQqgoKCgoKCgoKUpoKCgpSSgoKmkoKSgoKmgpSigoKCgpSCgoKCgpSmypSCgoKCgoKCgpSCgoKCgoKUgoKCgg==", "34-38:1;39-44:2;45-54:3;47-52:3.1;56-104:4;57-62:4.1;63-71:4.2", "", "", "", "66:63,67:13")]
[assembly: GoPositionMap("crypto/cipher/gcm_test.go", "gcm_test.cs", "ACE03IKClpIACAaCgoKCgpSmgoKCgpT6AOACxgWC1oKCgpSCgoKUgoKmgoLagoKUyIKCyIKCyIKCgqaCgoKmgoKmgoKClKaCgpSUgoKUuIKmgoKUgoKCyoL23IKClIKUgoKmgoKmgqaCgsqC5pQACBaCgoKCgoKClIKClIKCABEKxrKCgpSCgpSCgpSokoKClIKYhIKCgoKUgoKCgpTKkoKClIKClIKUgpSCgpSCgoKUgoKUgpSUgoKCgoKCgoKCgoKCggAGEJIACQaClJSClIKUuLaSyIKS2pKClAAQDIKCgpKUgpKUgpKUgoKClJIADAqCgoKCgoKCgpSmgoKClJKCgqaSgpKCgqaClKKCgoKCpoKCgoKCgoKCgoKUlIKUlIKClJSCgpSClJSClKaigoKCgqaCgoKCyoKCgoKCgoKCpoKCgoKCgoKClIKCgoKCgoKCgoKCgriCgoKClA==", "42-50:1;43-49:1.1;51-59:2;52-58:2.1;596-610:1;642-674:2;705-736:1;715-715:1.1;718-720:1.2;719-719:1.2.1;724-726:1.3;725-725:1.3.1;730-735:1.4;734-734:1.4.1;741-762:1;742-745:1.1;746-749:1.2;750-753:1.3;754-761:1.4;778-782:1;783-788:2;789-798:3;791-796:3.1;800-846:4;801-806:4.1;848-899:5;849-854:5.1;856-863:5.2", "", "", "", "875:61,876:13")]
[assembly: GoPositionMap("crypto/cipher/modes_test.go", "modes_test.cs", "ABQsgu6CpoKCgoIABxCCpoKmgoKCgpSCggAHEIKmgoKCgpSCvKKmgpSCgoCCtoKCgIKkgoCCtoKCgILIooKCgoKm")]
[assembly: GoPositionMap("crypto/cipher/ofb_test.go", "ofb_test.cs", "AB8+ACdQgoKUgoKCpoKCgoKCgriCgoKCgoK4gsqEhIKUgpSCgqa4gpSClIKCpg==", "111-123:1;126-138:2")]
// </GoSourcePositionMaps>

namespace go.crypto;

using static global::go.crypto.cipher_test_package;
using cipher = go.crypto.cipher_package;

[GoPackage("cipher_test")]
public static partial class cipher_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface ctrAble {}
    internal partial struct TestCTR_AES_blocks8FastPathMatchesGeneric_testCases {}
    [GoLocalName("pair")] internal partial struct TestGCMAsm_pair {}
    internal partial struct aesGCMTestsᴛ1 {}
    internal partial struct block {}
    internal partial struct cbcAESTestsᴛ1 {}
    internal partial struct cfbTestsᴛ1 {}
    internal partial struct noopBlock {}
    internal partial struct ofbTest {}
    internal partial struct specialCBC {}
    internal partial struct specialCTR {}
    internal partial struct specialGCM {}
    internal partial struct testGCMCounterWrap_tests {}
    internal partial struct wrapper {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸaes() => builtin.initPackage(typeof(go.crypto.aes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸcipher() => builtin.initPackage(typeof(go.crypto.cipher_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸdes() => builtin.initPackage(typeof(go.crypto.des_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸboring() => builtin.initPackage(typeof(go.crypto.@internal.boring_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸcryptotest() => builtin.initPackage(typeof(go.crypto.@internal.cryptotest_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140() => builtin.initPackage(typeof(go.crypto.@internal.fips140_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸaes() => builtin.initPackage(typeof(go.crypto.@internal.fips140.aes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸaesꓸgcm() => builtin.initPackage(typeof(go.crypto.@internal.fips140.aes.gcm_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(go.crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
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
        builtin.initPackage(typeof(global::go.crypto.cipher_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cipher_test_package.block)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cipher_testᴛblock;
[GoMethodHost(typeof(cipher_test_package.noopBlock)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cipher_testᴛnoopBlock;
[GoMethodHost(typeof(cipher_test_package.wrapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cipher_testᴛwrapper;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cipher_testᴛblock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint BlockSize(this block _) => cipher_test_package.BlockSize⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static cipher.Stream NewCTR(this block _, slice<byte> iv) => cipher_test_package.NewCTR⁔(_, iv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static cipher.BlockMode NewCBCEncrypter(this block _, slice<byte> iv) => cipher_test_package.NewCBCEncrypter⁔(_, iv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static cipher.BlockMode NewCBCDecrypter(this block _, slice<byte> iv) => cipher_test_package.NewCBCDecrypter⁔(_, iv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (cipher.AEAD, error) NewGCM(this block _, nint nonceSize, nint tagSize) => cipher_test_package.NewGCM⁔(_, nonceSize, tagSize);
}
partial class cipher_testᴛnoopBlock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint BlockSize(this noopBlock b) => cipher_test_package.BlockSize⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Encrypt(this noopBlock _, slice<byte> dst, slice<byte> src) => cipher_test_package.Encrypt⁔(_, dst, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Decrypt(this noopBlock _, slice<byte> dst, slice<byte> src) => cipher_test_package.Decrypt⁔(_, dst, src);
}
partial class cipher_testᴛwrapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint BlockSize(this ref wrapper w) => cipher_test_package.BlockSize⁔(ref w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Encrypt(this ref wrapper w, slice<byte> dst, slice<byte> src) => cipher_test_package.Encrypt⁔(ref w, dst, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Decrypt(this ref wrapper w, slice<byte> dst, slice<byte> src) => cipher_test_package.Decrypt⁔(ref w, dst, src);
}
// </MethodForwarders>
