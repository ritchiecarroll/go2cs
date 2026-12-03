// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using crypto = go.crypto_package;
using io = go.io_package;
using testing = go.testing_package;
// </ImportedTypeAliases>

using go;
using static go.crypto.x509_package;
using static go.crypto.x509_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b56657273696f6e20696e743b204e202a6d6174682f6269672e496e743b204520696e743b2044202a6d6174682f6269672e496e743b2050202a6d6174682f6269672e496e743b2051202a6d6174682f6269672e496e747d", "TestParsePKCS1PrivateKey_val")]
[assembly: GoDynamicTypeLift("7374727563747b64657248657820737472696e673b2073686f756c64526573657269616c697a6520626f6f6c7d", "ecKeyTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6865784b657920737472696e673b206572726f72436f6e7461696e7320737472696e677d", "pkcs8MismatchKeyTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206c6f63616c5061727420737472696e673b20646f6d61696e20737472696e677d", "rfc2821Testsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6b696e642063727970746f2f783530392e50454d4369706865723b2070617373776f7264205b5d627974653b2070656d44617461205b5d627974653b20706c61696e44455220737472696e677d", "testDataᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206365727420737472696e673b20657870656374656420737472696e677d", "unknownAuthorityErrorTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b726177205b5d627974653b2076616c696420626f6f6c3b2073747220737472696e673b20696e7473205b5d75696e7436347d", "oidTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b736967416c676f2063727970746f2f783530392e5369676e6174757265416c676f726974686d3b2070656d4365727420737472696e677d", "ecdsaTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/x509/bettertls_test.go", "bettertls_test.cs", "AB9OAAwClKSCksqigoKmuKKUgoLKgqaCAAcQgqiUyoKCgoK4pu6kguqC6gAcDoKqlIKUuIKCgqaCgqaUgoKmgpSCgqaCgqaClAAIEoIADRyCgoKCgpSU", "45-47:1")]
[assembly: GoPositionMap("crypto/x509/cert_pool_test.go", "cert_pool_test.cs", "ABESgoKUgoKCgoKCgpSCgpSCgoKUggA+iAGykoKC", "101-106:1")]
[assembly: GoPositionMap("crypto/x509/name_constraints_test.go", "name_constraints_test.cs", "AEaCAQD5C6QZooKUAAsYgqaClIKCpoKCpgAOBqKClAAMGoKUtoKClLaCgpS2toKClOyCpgAMGLiCgqaCpoKCpqaCkoKCgoKCgqaCgpSmgoKClNyi0oKUtoKClLa2trimgpTGpqaCgriCgriCgoKmgoKmgqam0oKUtLS0tLS0tLj2gpSCgpS4sqKCgrgAARDilIKCgqaCppSCgoKClIKCgqaCpoKmgpSCgsqCgoKCgriCgoKCgoLc3JSCgoKUpoKCgpS4goKCgpSCgoKmpoIACQyCgoKmgoKCpqailIKClJSUgoKClJSmgoKUlJSCguYAGDiCgoKUgoKmgoKmgqaCABEKgoKCpqoACx6CgqaCuIKClIIACQy43IKCpoKUgoKmgg==", "1807-1815:1;1836-1861:1;1863-1873:2;1932-1938:1;1942-2066:2;2049-2053:2.1;2173-2176:1;2178-2180:2", "", "1607=SetBytes/1/1/1,Unix/1/2/5,Unix/2/2/6;1657=SetBytes/1/1/1,Unix/1/2/6,Unix/2/2/7;2006=Unix/1/1/3")]
[assembly: GoPositionMap("crypto/x509/oid_test.go", "oid_test.cs", "ABQcAB9KgoKCgoKmgqaCpoKCgoKUpoKCgqaCpoKCgpSCAAoMggAIGIKCgqaCgqaCgoIACgqCAAgagoLMgoKC9oIAESyCgoKUAAYWgoKCgqaCgoKCpoKmgoKmgoKmgoKCpoKCgoKCpoKCpoKCpoKCpoKCgoKmgoKmgoIACgqCggAeRoKCyoKCgpSCgqaCyqKCgoKClIKCyoKCgoKmgoKClIKCgpSCgoI=", "", "", "141=mustNewOIDFromInts/1/9/5,mustNewOIDFromInts/2/9/5,mustNewOIDFromInts/3/9/6,mustNewOIDFromInts/4/9/6,mustNewOIDFromInts/5/9/7,mustNewOIDFromInts/6/9/7,mustNewOIDFromInts/7/9/8,mustNewOIDFromInts/8/9/8,mustNewOIDFromInts/9/9/10;283=mustNewOIDFromInts/1/20/5,mustNewOIDFromInts/2/20/6,mustNewOIDFromInts/3/20/7,mustNewOIDFromInts/4/20/8,mustNewOIDFromInts/5/20/9,mustNewOIDFromInts/6/20/10,mustNewOIDFromInts/7/20/11,mustNewOIDFromInts/8/20/12,mustNewOIDFromInts/9/20/13,mustNewOIDFromInts/10/20/14,mustNewOIDFromInts/11/20/15,mustNewOIDFromInts/12/20/16,mustNewOIDFromInts/13/20/17,mustNewOIDFromInts/14/20/18,mustNewOIDFromInts/15/20/19,mustNewOIDFromInts/16/20/21,mustNewOIDFromInts/17/20/22,mustNewOIDFromInts/18/20/23,mustNewOIDFromInts/19/20/25,mustNewOIDFromInts/20/20/30")]
[assembly: GoPositionMap("crypto/x509/parser_test.go", "parser_test.cs", "AB0oggBcxgGykoKCgoKUggA0WoKCgoKUgpSClIKUgpSC6IK4goKClIKCgtyCACRCgoKCggALCoIALmKSgoKmgoKUgoLcuIKClNy4goKUgoK4goKC", "121-131:1;202-212:1;309-323:1;356-359:1", "", "364=Repeat/1/2/3,Repeat/2/2/4")]
[assembly: GoPositionMap("crypto/x509/pem_decrypt_test.go", "pem_decrypt_test.cs", "ABoggoKCgoKUgoKClIKUgoKUggANCoKCgoKClIKCgoKUgpSClIKUgoKClIIACgoAqgGwAgAREqaCgoKUgoK4", "", "", "100=testingKey/1/6/9,testingKey/2/6/34,testingKey/3/6/59,testingKey/4/6/84,testingKey/5/6/109,testingKey/6/6/136")]
[assembly: GoPositionMap("crypto/x509/pkcs8_test.go", "pkcs8_test.cs", "AEJ0ggA6XoKCgoKUgoKClIKClICCgqSCgoKUgoKmgIKCgpKUlIKCgpSCggAPEgAEEIKCgoKC", "", "", "68=TypeOf/1/7/9,TypeOf/2/7/14,P224/1/1/15,TypeOf/3/7/20,P256/1/1/21,TypeOf/4/7/26,P384/1/1/27,TypeOf/5/7/32,P521/1/1/33,TypeOf/6/7/38,TypeOf/7/7/43")]
[assembly: GoPositionMap("crypto/x509/pkits_test.go", "pkits_test.cs", "ABEeABkQ7pQAABSCgpSCpgBatgGygpTCgoKCgpSCgpSUlIKCgoKUptyCgpSUgg==", "145-184:1", "", "18=mustNewOIDFromInts/1/4/2,mustNewOIDFromInts/2/4/3,mustNewOIDFromInts/3/4/4,mustNewOIDFromInts/4/4/5")]
[assembly: GoPositionMap("crypto/x509/platform_test.go", "platform_test.cs", "ADhMgoKmgoKUgoKCpoKClIKCgqaCppQAdoQCgoKmssKCgoKUgoKUgoKmgoKUgpSCpoKCgoKmgoKCgoKC", "205-246:1", "", "88=NewInt/1/10/15,Add/1/23/17,Add/2/23/18,NewInt/2/10/25,Add/3/23/27,Add/4/23/28,NewInt/3/10/36,Add/5/23/38,Add/6/23/39,Add/7/23/42,NewInt/4/10/47,Add/8/23/49,Add/9/23/50,NewInt/5/10/58,Add/10/23/60,Add/11/23/61,NewInt/6/10/70,Add/12/23/72,Add/13/23/73,Add/14/23/76,NewInt/7/10/82,Add/15/23/84,Add/16/23/85,Add/17/23/88,NewInt/8/10/94,Add/18/23/96,Add/19/23/97,NewInt/9/10/107,Add/20/23/109,Add/21/23/110,NewInt/10/10/119,Add/22/23/121,Add/23/23/122")]
[assembly: GoPositionMap("crypto/x509/root_test.go", "root_test.cs", "AA0WgoKCpoKCABQEpoKCgoC2ACpkspKCgpSClIKUgpSmgpSUgoKCuA==", "12-16:1;27-27:1;81-108:2", "", "54=NewCertPool/1/6/14,NewCertPool/2/6/19,NewCertPool/3/6/24,NewCertPool/4/6/30,NewCertPool/5/6/35,NewCertPool/6/6/42", "", "15:53,16:9,49:52,50:13")]
[assembly: GoPositionMap("crypto/x509/sec1_test.go", "sec1_test.cs", "ABMcAAsegoKCgoKUgoKUgoIACRAABBCCgoKCgg==")]
[assembly: GoPositionMap("crypto/x509/verify_test.go", "verify_test.cs", "ADZgAMICigWCgoKUgsqCgriCgriCgoKUgriCgpSCuIKCuIKCuIKC+IKCgpSmgu6CgoKCgsqCgoK4goKmlIKClJSCgoKmuIKCpoKCpu6CgoKCgriCyoKCgoK4goKCgu6CspLKgoKmspKClMqCgoKClJSmoqaCuIKUlIKClIKClADQBt4LAAUUgrKSgoKUgoKUyoKCAJoB/AGCABAogoCCpICC2qKCgoKCuIKUAAsYgoKmgoKUgoKmAA4GgoIAEygACBKSlIKCgoKCuIKCgoKClIKCgpSmgoKmgrj6goKmgKTcgqaCgqaUgoKU5IKCgoIACQiCgoKCgpSUgoKCpgARBoKCpoKCgpSUgqqikoKmkoKCgoK4goKmoqaCgoKCABgyopSCgpTcgoKCgpSCpoKCpoKClIKClKaClIKCgoKCgpSCgpSUgqaCgoKCgpSCgqaCgoKSgpSUgoKClIKUyqaigoKCgpSUggANBoIAOHwAS5gBggCxAeQCAB9AAAcQAAcQABEkAAoWAAcQABMoggAHEAAMGoKCpgAmTIKCpgAUKLKSgriClIKUgoIAFwyCAEOeAYKCprKigpKClJSCgrKSgpSCppKCpoKCgoIADgyCgoKmACBEogAHEIKClIKClIKUgoKCgt6CuIKCuJSCgviCgoKU7oKClIKCpoIAOggABxCCgoKClIKCgpSCgoKUpoKCgoKCgoKCgoKCgoKCgoKCgoKCgoQAABIAzgGeA4KCgpSUAFCiAaayktyCAAoMgoKCgpSCgoKUpoKUlIKClNyCgoL4goKClAAIEoKClIKCpoIACBKCgpSCgqaCgqaCgpSCgoIABxbygoKCpoKCgpSEhIKUgoKmAAcQgoKClJSCAAgSyoKClA==", "374-381:1;489-500:1;542-544:1;554-559:1;1359-1377:1;1604-1642:1;1651-1651:1;1726-1733:1;1740-1750:2;1945-1947:1;2021-2024:2;2200-2202:3;2232-2234:4;2240-2242:5;2248-2250:6;2266-2268:7;2277-2279:8;2285-2287:9;2305-2308:10;2314-2316:11;2327-2334:12;2370-2377:13;2397-2413:14;2503-2533:1;2505-2508:1.1;2514-2517:1.2;2522-2525:1.3;2577-2603:1;2667-2678:1;3011-3021:2;3026-3037:1", "", "55=expectHostnameError/1/7/45,generatePEMCertWithRepeatSAN/1/4/49,generatePEMCertWithRepeatSAN/2/4/50,expectHostnameError/2/7/55,generatePEMCertWithRepeatSAN/3/4/59,generatePEMCertWithRepeatSAN/4/4/60,expectHostnameError/3/7/65,expectHostnameError/4/7/75,expectHostnameError/5/7/225,expectHostnameError/6/7/247,expectHostnameError/7/7/293;451=NewCertPool/1/1/1,Unix/1/1/3;598=Unix/1/2/1,Unix/2/2/2;1485=Errorf/1/1/2;1693=Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4,Text/1/1/5;1799=NewCertPool/1/1/1;1820=NewCertPool/1/1/1,Unix/1/1/3;1938=NewCertPool/1/1/1;1979=Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;2820=NewInt/1/1/1,Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;2877=NewInt/1/1/1,Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;3370=NewInt/1/1/1,Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;3389=NewInt/1/1/1,Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;3472=NewInt/1/1/2,Now/1/2/5,Add/1/2/5,Now/2/2/5,Add/2/2/5", "", "1816:113,1817:9")]
[assembly: GoPositionMap("crypto/x509/x509_test.go", "x509_test.cs", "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", "134-140:1;141-147:2;148-154:3;2893-3021:1;3026-3067:1;3139-3146:1;3196-3202:1;3206-3212:2;3219-3226:3;3464-3474:1;3880-3895:1", "", "66=Cmp/2/4/2,Cmp/3/4/3,Cmp/4/4/4;120=P256/1/1/1,NewInt/1/2/2,NewInt/2/2/2;280=bigFromString/1/4/2,bigFromString/2/4/5,bigFromString/3/4/7,bigFromString/4/4/8;293=fromBase10/1/5/2,fromBase10/2/5/5,fromBase10/3/5/7,fromBase10/4/5/8,fromBase10/5/5/9;313=Cmp/2/5/2,Cmp/3/5/4,Cmp/4/5/5,Cmp/5/5/6;391=fromBase10/1/1/1;592=ParseIP/1/2/1,ParseIP/2/2/1;756=NewInt/1/1/1,Unix/1/2/18,Unix/2/2/19,IPv4/1/1/37,To4/1/1/37,ParseIP/1/1/37,parseURI/1/1/38,mustNewOIDFromInts/1/1/40,parseCIDR/1/3/43,parseCIDR/2/3/43,parseCIDR/3/3/44;1107=bigFromHexString/1/4/2,bigFromHexString/2/4/3,bigFromHexString/3/4/4,bigFromHexString/4/4/6;1127=Cmp/2/4/1,Cmp/3/4/2,Cmp/4/4/3;1429=NewInt/1/2/2,NewInt/2/2/6;1440=NewInt/1/2/2,NewInt/2/2/6;1589=IPv4/1/1/8,To4/1/1/8,ParseIP/1/1/8;1784=fromBase64/1/2/4,fromBase64/2/2/5;1830=NewInt/1/1/1,Unix/1/2/5,Unix/2/2/6;1878=NewInt/1/1/1,Unix/1/2/5,Unix/2/2/6;1925=NewInt/1/1/1,Unix/1/2/5,Unix/2/2/6;1953=NewInt/1/1/1,Unix/1/2/5,Unix/2/2/6;2345=ToRDNSequence/1/1/4;2631=NewInt/1/1/1;2765=Add/1/35/50,Add/2/35/66,Add/3/35/67,Add/4/35/82,Add/5/35/83,NewInt/1/20/84,SetBytes/1/2/84,Add/6/35/99,Add/7/35/100,NewInt/2/20/101,SetBytes/2/2/101,NewInt/3/20/119,Add/8/35/120,NewInt/4/20/123,Add/9/35/124,Add/10/35/125,NewInt/5/20/142,Add/11/35/143,NewInt/6/20/146,Add/12/35/147,Add/13/35/148,NewInt/7/20/164,Add/14/35/165,NewInt/8/20/169,Add/15/35/170,Add/16/35/171,NewInt/9/20/187,Add/17/35/188,NewInt/10/20/197,Add/18/35/198,Add/19/35/199,NewInt/11/20/215,Add/20/35/216,NewInt/12/20/219,Add/21/35/220,Add/22/35/221,NewInt/13/20/238,Add/23/35/239,NewInt/14/20/242,Add/24/35/243,Add/25/35/244,NewInt/15/20/260,Add/26/35/261,NewInt/16/20/264,Add/27/35/265,Add/28/35/266,NewInt/17/20/288,Add/29/35/289,NewInt/18/20/298,Add/30/35/299,Add/31/35/300,NewInt/19/20/314,Add/32/35/315,Add/33/35/316,NewInt/20/20/324,Add/34/35/325,Add/35/35/326;3211=String/1/1/1;3215=String/1/2/1,String/2/2/1;3244=Size/1/1/8;3294=NewInt/1/1/1;3335=NewInt/1/3/8,NewInt/2/3/16,NewInt/3/3/24;3418=NewInt/1/1/1;3479=NewInt/1/1/1;3497=NewInt/1/1/1;3577=IPv4/1/1/3;3591=Equal/1/2/1,Equal/2/2/2;3993=NewInt/1/1/1,Now/1/2/2,Add/1/2/2,Now/2/2/3,Add/2/2/3;4018=NewInt/1/1/2,Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;4081=Public/1/6/12,Public/2/6/22,Public/3/6/33,Public/4/6/43,Public/5/6/54,Public/6/6/65;4148=Public/1/1/4;4190=NewInt/1/1/1,Now/1/2/5,Add/1/2/5,Now/2/2/6,Add/2/2/6;4236=NewInt/1/1/1,Now/1/2/5,Add/1/2/5,Now/2/2/6,Add/2/2/6;4344=NewInt/1/1/1,Unix/1/2/3,Unix/2/2/4;4356=mustNewOIDFromInts/1/1/1;4389=NewInt/1/1/1,Unix/1/2/3,Unix/2/2/4,mustNewOIDFromInts/1/1/6;4442=NewInt/1/1/1,Unix/1/2/3,Unix/2/2/4;4467=NewInt/1/1/1,Unix/1/2/3,Unix/2/2/4;4492=NewInt/1/1/1,Unix/1/2/3,Unix/2/2/4;4545=NewInt/1/1/2,Unix/1/2/4,Unix/2/2/5;4568=NewInt/1/1/1,Unix/1/2/3,Unix/2/2/4")]
// </GoSourcePositionMaps>

namespace go.crypto;

using static go.crypto.x509_package;
using static go.crypto.x509_internal_test_package;
using crypto = go.crypto_package;
using io = go.io_package;
using testing = go.testing_package;

[GoPackage("x509")]
public static partial class x509_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("ekuDescs")] partial struct TestEKUEnforcement_ekuDescs {}
    [GoLocalName("testCase")] partial struct TestPoliciesValid_testCase {}
    [GoMemberRecord("pub", GoMemberFact.Descriptor, typeof(go.crypto_package.PublicKeyᴅ))] partial struct brokenSigner {}
    [GoLocalName("dsaParams")] partial struct dsaSelfSignedCNX_dsaParams {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcrypto() => builtin.initPackage(typeof(crypto_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸdsa() => builtin.initPackage(typeof(go.crypto.dsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸecdh() => builtin.initPackage(typeof(go.crypto.ecdh_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸecdsa() => builtin.initPackage(typeof(go.crypto.ecdsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸed25519() => builtin.initPackage(typeof(go.crypto.ed25519_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸelliptic() => builtin.initPackage(typeof(go.crypto.elliptic_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸcryptotest() => builtin.initPackage(typeof(go.crypto.@internal.cryptotest_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(go.crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrsa() => builtin.initPackage(typeof(go.crypto.rsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha256() => builtin.initPackage(typeof(go.crypto.sha256_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha512() => builtin.initPackage(typeof(go.crypto.sha512_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(go.crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(go.crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509ꓸpkix() => builtin.initPackage(typeof(go.crypto.x509.pkix_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸasn1() => builtin.initPackage(typeof(go.encoding.asn1_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(go.encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸgob() => builtin.initPackage(typeof(go.encoding.gob_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(go.encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(go.encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸpem() => builtin.initPackage(typeof(go.encoding.pem_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.crypto.x509_package.CertPool)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class x509_internal_testᴛCertPool;
[GoMethodHost(typeof(x509_internal_test_package.betterTLS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class x509_internal_testᴛbetterTLS;
[GoMethodHost(typeof(x509_internal_test_package.betterTLSTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class x509_internal_testᴛbetterTLSTest;
[GoMethodHost(typeof(x509_internal_test_package.brokenSigner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class x509_internal_testᴛbrokenSigner;
[GoMethodHost(typeof(x509_internal_test_package.messageSigner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class x509_internal_testᴛmessageSigner;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class x509_internal_testᴛCertPool {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.crypto.x509_package.Certificate> mustCert(this ref global::go.crypto.x509_package.CertPool s, ж<testing.T> Ꮡt, nint n) => x509_internal_test_package.mustCert⁔(ref s, Ꮡt, n);
}
partial class x509_internal_testᴛbetterTLS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) RootCert(this ref betterTLS b) => x509_internal_test_package.RootCert⁔(ref b);
}
partial class x509_internal_testᴛbetterTLSTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<slice<byte>>, error) Certs(this ref betterTLSTest test) => x509_internal_test_package.Certs⁔(ref test);
}
partial class x509_internal_testᴛbrokenSigner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static cryptoꓸPublicKey Public(this ref brokenSigner bs) => x509_internal_test_package.Public⁔(ref bs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) Sign(this ref brokenSigner bs, io.Reader _Δp1, slice<byte> _Δp2, crypto.SignerOpts _Δp3) => x509_internal_test_package.Sign⁔(ref bs, _Δp1, _Δp2, _Δp3);
}
partial class x509_internal_testᴛmessageSigner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static cryptoꓸPublicKey Public(this ref messageSigner ms) => x509_internal_test_package.Public⁔(ref ms);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> signature, error err) Sign(this ref messageSigner ms, io.Reader rand, slice<byte> digest, crypto.SignerOpts opts) => x509_internal_test_package.Sign⁔(ref ms, rand, digest, opts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> signature, error err) SignMessage(this ref messageSigner ms, io.Reader rand, slice<byte> msg, crypto.SignerOpts opts) => x509_internal_test_package.SignMessage⁔(ref ms, rand, msg, opts);
}
// </MethodForwarders>
