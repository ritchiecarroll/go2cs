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
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.golang_jwt.jwt.v5.jwt_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b63727970746f2e5075626c69634b6579207c205b5d75696e74387d", "VerificationKeyᴛ1")]
[assembly: GoTypeAlias("VerificationKey", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<MapClaims, Claims>(Pointer = true)]
[assembly: GoImplement<MapClaims, Claims>]
[assembly: GoImplement<RegisteredClaims, Claims>(Pointer = true)]
[assembly: GoImplement<RegisteredClaims, Claims>]
[assembly: GoImplement<SigningMethodECDSA, SigningMethod>(Pointer = true)]
[assembly: GoImplement<SigningMethodEd25519, SigningMethod>(Pointer = true)]
[assembly: GoImplement<SigningMethodHMAC, SigningMethod>(Pointer = true)]
[assembly: GoImplement<SigningMethodRSA, SigningMethod>(Pointer = true)]
[assembly: GoImplement<SigningMethodRSAPSS, SigningMethod>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<joinedError, error>(Pointer = true)]
[assembly: GoImplement<signingMethodNone, SigningMethod>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(NumericDate))]
[assembly: GoFieldAccess(typeof(Parser))]
[assembly: GoFieldAccess(typeof(Token))]
[assembly: GoFieldAccess(typeof(Validator))]
[assembly: GoFieldAccess(typeof(go.crypto.ecdsa_package.PrivateKey))]
[assembly: GoFieldAccess(typeof(go.crypto.elliptic_package.CurveParams))]
[assembly: GoFieldAccess(typeof(go.crypto.x509_package.Certificate))]
[assembly: GoFieldAccess(typeof(go.encoding.pem_package.Block))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/ecdsa.go", "ecdsa.cs", "AA8aAAwmhIKagpqCqoKqhIKUxKaCpoKWgpSCloKmqoSClMSogqaClpKUgqaCgqyCgpSU", "35-37:1;41-43:2;47-49:3")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/ecdsa_utils.go", "ecdsa_utils.cs", "AAsWgpiCloKCqIKSgriCgoKmqIKWgoKogoKClLiCgoKm")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/ed25519.go", "ed25519.cs", "AAsWAAYYgoKqgqqCgpSCpoKogqaqgoKUgqaCrIKCpg==", "25-27:1")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/ed25519_utils.go", "ed25519_utils.cs", "AAwYgpiCloKCqIKCpoKCgqaogpaCgqiCgqaCgoKm")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/errors.go", "errors.cs", "AAkUgoKCgoKCgoKCgoKCgoKCAAUUooKCpqqizoIAAiCygoKCgpSCpoKCpoI=")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/hmac.go", "hmac.cs", "ABIqloSCmoKagqqCAAIapIKCqIKskoKCqAACFqKAgoKmkpS2", "27-29:1;33-35:2;39-41:3", "73=crypto.Hash.New;97=crypto.Hash.New")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/map_claims.go", "map_claims.cs", "AAoagqiCqIKogqiCqIKsgoKCppSCpqSUpqqCgpS0tIKCgpTIrIKqgoKmgoKm")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/none.go", "none.cs", "AA4cgoKUqoKohoKWgqiogoKm", "18-20:1")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/parser.go", "parser.cs", "ABg+orqCpqqCAAIUgoKCqIKCgoKCgqaEuoSmgoKogpSCqoKC6KSCqISCpoK6lAACEtKCgoKmloKClIKolIKCrISSlKaChJKUpoKogoKmqIKCpqyCgoKClIKCgpSIgoKUlKyClIKClKaClAACFKIAAhSi")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/parser_option.go", "parser_option.cs", "AAkagpK8goK8goK6goK+goK8goK8goK8goIAAxiikgADHKKSggADGIKCAAMYgoIAAxCCgr6Cgg==", "14-16:1;22-24:1;30-32:1;37-39:1;46-48:1;54-56:1;62-64:1;70-72:1;84-86:1;100-103:1;115-117:1;129-131:1;139-141:1;148-150:1")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/registered_claims.go", "registered_claims.cs", "AA5IgqiCqIKogqiCqII=")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/rsa.go", "rsa.cs", "ABQuhIKagpqCqoKqgoKUgqiClIKWuoKCloKogqaClpKU", "26-28:1;32-34:2;38-40:3")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/rsa_pss.go", "rsa_pss.cs", "ABU2hAALGJoACxiaAAsYroKClMSogpSClIKCprqClJTEqIKmgpaSlA==", "41-43:1;58-60:2;75-77:3")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/rsa_utils.go", "rsa_utils.cs", "AAsWgoKYgpaCgqaCkoK4goKCpgACEIKWgoKmlIKCppKCuIKCgqaogpaCgqiCgoKUksqCgoKm")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/signing_method.go", "signing_method.cs", "7oIABxyCgpSCloKClIKUmIKClIKU")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/token.go", "token.cs", "ACBSotqiAAkegoKCpoKCppSsgoKCpoKCpq6C", "", "", "45=Alg/1/1/3")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/types.go", "types.cs", "ABVMgqqCgqqCgoKUAAEYgpSUrqKqgqaCpoKUAAQQopSCppSUtLSCgoKUxrSmlKaMgqY=")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/validator.go", "validator.cs", "ABuoAaKCAAISgr6ClKyCrIKogoK6goK6goK6goK8goKCuIKmAAIWgoKCpoKmAAIWgoKCpoKmAAIWgoKCpoKmAAIUgoKCqoKCpoKEgriqgoK4AAIUgoKCpoKmAAIUgoKCpoKmqoKClLyCgpQ=")]
// </GoSourcePositionMaps>

namespace go.github.com.golang_jwt.jwt.v5;

using static go.github.com.golang_jwt.jwt.v5.jwt_package;
using time = go.time_package;

[GoPackage("jwt", ImportPath = "github.com/golang-jwt/jwt/v5")]
public static partial class jwt_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct joinedError {}
    public partial interface Claims {}
    public partial interface ClaimsValidator {}
    public partial interface SigningMethod {}
    [GoLocalName("VerificationKey", Stored = typeof(object))] public partial interface VerificationKeyᴅ {}
    public partial interface VerificationKeyᴛ1<ΔT> {}
    public partial struct ClaimStrings {}
    public partial struct MapClaims {}
    public partial struct NumericDate {}
    public partial struct Parser {}
    public partial struct RegisteredClaims {}
    public partial struct SigningMethodECDSA {}
    public partial struct SigningMethodEd25519 {}
    public partial struct SigningMethodHMAC {}
    public partial struct SigningMethodRSA {}
    public partial struct SigningMethodRSAPSS {}
    [GoBoxViews] public partial struct Token {}
    public partial struct Validator {}
    [GoMemberRecord("Keys", GoMemberFact.Descriptor, typeof(slice<VerificationKeyᴅ>))] public partial struct VerificationKeySet {}
    public partial struct signingMethodNone {}
    public partial struct unsafeNoneMagicConstant {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcrypto() => builtin.initPackage(typeof(crypto_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸecdsa() => builtin.initPackage(typeof(go.crypto.ecdsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸed25519() => builtin.initPackage(typeof(go.crypto.ed25519_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸhmac() => builtin.initPackage(typeof(go.crypto.hmac_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(go.crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrsa() => builtin.initPackage(typeof(go.crypto.rsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(go.crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸpem() => builtin.initPackage(typeof(encoding.pem_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(jwt_package.ClaimStrings)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛClaimStrings;
[GoMethodHost(typeof(jwt_package.MapClaims)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛMapClaims;
[GoMethodHost(typeof(jwt_package.NumericDate)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛNumericDate;
[GoMethodHost(typeof(jwt_package.Parser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛParser;
[GoMethodHost(typeof(jwt_package.RegisteredClaims)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛRegisteredClaims;
[GoMethodHost(typeof(jwt_package.SigningMethodECDSA)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛSigningMethodECDSA;
[GoMethodHost(typeof(jwt_package.SigningMethodEd25519)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛSigningMethodEd25519;
[GoMethodHost(typeof(jwt_package.SigningMethodHMAC)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛSigningMethodHMAC;
[GoMethodHost(typeof(jwt_package.SigningMethodRSA)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛSigningMethodRSA;
[GoMethodHost(typeof(jwt_package.SigningMethodRSAPSS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛSigningMethodRSAPSS;
[GoMethodHost(typeof(jwt_package.Token)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛToken;
[GoMethodHost(typeof(jwt_package.Validator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛValidator;
[GoMethodHost(typeof(jwt_package.joinedError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛjoinedError;
[GoMethodHost(typeof(jwt_package.signingMethodNone)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jwtᴛsigningMethodNone;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class jwtᴛClaimStrings {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ UnmarshalJSON(this ref ClaimStrings s, slice<byte> data) => jwt_package.UnmarshalJSON⁔(ref s, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> b, error err) MarshalJSON(this ClaimStrings s) => jwt_package.MarshalJSON⁔(s);
}
partial class jwtᴛMapClaims {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<NumericDate>, error) GetExpirationTime(this MapClaims m) => jwt_package.GetExpirationTime⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<NumericDate>, error) GetNotBefore(this MapClaims m) => jwt_package.GetNotBefore⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<NumericDate>, error) GetIssuedAt(this MapClaims m) => jwt_package.GetIssuedAt⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ClaimStrings, error) GetAudience(this MapClaims m) => jwt_package.GetAudience⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetIssuer(this MapClaims m) => jwt_package.GetIssuer⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetSubject(this MapClaims m) => jwt_package.GetSubject⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<NumericDate>, error) parseNumericDate(this MapClaims m, @string key) => jwt_package.parseNumericDate⁔(m, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ClaimStrings, error) parseClaimsString(this MapClaims m, @string key) => jwt_package.parseClaimsString⁔(m, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) parseString(this MapClaims m, @string key) => jwt_package.parseString⁔(m, key);
}
partial class jwtᴛNumericDate {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> b, error err) MarshalJSON(this NumericDate date) => jwt_package.MarshalJSON⁔(date);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ UnmarshalJSON(this ref NumericDate date, slice<byte> b) => jwt_package.UnmarshalJSON⁔(ref date, b);
}
partial class jwtᴛParser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Token>, error) Parse(this ref Parser p, @string tokenString, Keyfunc keyFunc) => jwt_package.Parse⁔(ref p, tokenString, keyFunc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Token>, error) ParseWithClaims(this ref Parser p, @string tokenString, Claims claims, Keyfunc keyFunc) => jwt_package.ParseWithClaims⁔(ref p, tokenString, claims, keyFunc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Token> token, slice<@string> parts, error err) ParseUnverified(this ref Parser p, @string tokenString, Claims claimsʗp) => jwt_package.ParseUnverified⁔(ref p, tokenString, claimsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) DecodeSegment(this ref Parser p, @string seg) => jwt_package.DecodeSegment⁔(ref p, seg);
}
partial class jwtᴛRegisteredClaims {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<NumericDate>, error) GetExpirationTime(this RegisteredClaims c) => jwt_package.GetExpirationTime⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<NumericDate>, error) GetNotBefore(this RegisteredClaims c) => jwt_package.GetNotBefore⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<NumericDate>, error) GetIssuedAt(this RegisteredClaims c) => jwt_package.GetIssuedAt⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ClaimStrings, error) GetAudience(this RegisteredClaims c) => jwt_package.GetAudience⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetIssuer(this RegisteredClaims c) => jwt_package.GetIssuer⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetSubject(this RegisteredClaims c) => jwt_package.GetSubject⁔(c);
}
partial class jwtᴛSigningMethodECDSA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Alg(this ref SigningMethodECDSA m) => jwt_package.Alg⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Verify(this ref SigningMethodECDSA m, @string signingString, slice<byte> sig, any key) => jwt_package.Verify⁔(ref m, signingString, sig, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Sign(this ref SigningMethodECDSA m, @string signingString, any key) => jwt_package.Sign⁔(ref m, signingString, key);
}
partial class jwtᴛSigningMethodEd25519 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Alg(this ref SigningMethodEd25519 m) => jwt_package.Alg⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Verify(this ref SigningMethodEd25519 m, @string signingString, slice<byte> sig, any key) => jwt_package.Verify⁔(ref m, signingString, sig, key);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (slice<byte>, error) Sign(this ref SigningMethodEd25519 m, @string signingString, any key) => jwt_package.Sign⁔(ref m, signingString, key);
}
partial class jwtᴛSigningMethodHMAC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Alg(this ref SigningMethodHMAC m) => jwt_package.Alg⁔(ref m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Verify(this ж<SigningMethodHMAC> Ꮡm, @string signingString, slice<byte> sig, any key) => jwt_package.Verify⁔(Ꮡm, signingString, sig, key);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (slice<byte>, error) Sign(this ж<SigningMethodHMAC> Ꮡm, @string signingString, any key) => jwt_package.Sign⁔(Ꮡm, signingString, key);
}
partial class jwtᴛSigningMethodRSA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Alg(this ref SigningMethodRSA m) => jwt_package.Alg⁔(ref m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Verify(this ref SigningMethodRSA m, @string signingString, slice<byte> sig, any key) => jwt_package.Verify⁔(ref m, signingString, sig, key);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (slice<byte>, error) Sign(this ref SigningMethodRSA m, @string signingString, any key) => jwt_package.Sign⁔(ref m, signingString, key);
}
partial class jwtᴛSigningMethodRSAPSS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Verify(this ref SigningMethodRSAPSS m, @string signingString, slice<byte> sig, any key) => jwt_package.Verify⁔(ref m, signingString, sig, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Sign(this ref SigningMethodRSAPSS m, @string signingString, any key) => jwt_package.Sign⁔(ref m, signingString, key);
}
partial class jwtᴛToken {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (@string, error) SignedString(this ref Token t, any key) => jwt_package.SignedString⁔(ref t, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) SigningString(this ref Token t) => jwt_package.SigningString⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string EncodeSegment(this ref Token _, slice<byte> seg) => jwt_package.EncodeSegment⁔(ref _, seg);
}
partial class jwtᴛValidator {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Validate(this ref Validator v, Claims claims) => jwt_package.Validate⁔(ref v, claims);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error verifyExpiresAt(this ref Validator v, Claims claims, time.Time cmp, bool @required) => jwt_package.verifyExpiresAt⁔(ref v, claims, cmp, @required);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error verifyIssuedAt(this ref Validator v, Claims claims, time.Time cmp, bool @required) => jwt_package.verifyIssuedAt⁔(ref v, claims, cmp, @required);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error verifyNotBefore(this ref Validator v, Claims claims, time.Time cmp, bool @required) => jwt_package.verifyNotBefore⁔(ref v, claims, cmp, @required);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error verifyAudience(this ref Validator v, Claims claims, slice<@string> cmp, bool expectAllAud) => jwt_package.verifyAudience⁔(ref v, claims, cmp, expectAllAud);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error verifyIssuer(this ref Validator v, Claims claims, @string cmp, bool @required) => jwt_package.verifyIssuer⁔(ref v, claims, cmp, @required);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error verifySubject(this ref Validator v, Claims claims, @string cmp, bool @required) => jwt_package.verifySubject⁔(ref v, claims, cmp, @required);
}
partial class jwtᴛjoinedError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this joinedError je) => jwt_package.Error⁔(je);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<error> Unwrap(this joinedError je) => jwt_package.Unwrap⁔(je);
}
partial class jwtᴛsigningMethodNone {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Alg(this ref signingMethodNone m) => jwt_package.Alg⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Verify(this ref signingMethodNone m, @string signingString, slice<byte> sig, any key) => jwt_package.Verify⁔(ref m, signingString, sig, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Sign(this ref signingMethodNone m, @string signingString, any key) => jwt_package.Sign⁔(ref m, signingString, key);
}
// </MethodForwarders>
