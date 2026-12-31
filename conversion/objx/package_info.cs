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
using url = go.net.url_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.objx_package;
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
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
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
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/accessors.go", "accessors.cs", "AA02lgABHoKCAAIagoKsgoKEhoKUqoKCgpSCpoKCgoKUgoKmgoKCyqqilIKCgoKCgoK4gpaUgoKCpoKCpoKmtLiCgoKCgoKCgpSC3IKUpoKCpoKCppSCpg==")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/conversions.go", "conversions.cs", "ABdOgoKCpqqCgqaCgpSmgoKClKaCgoKUpoKCgpSmgoKClKaCgoKUpoKUpKSkpLS8goKClKqClIKCpoKClKyCgoKUrIKCgqaCrIKCgpQAAhSClJSmgoKCpoKClIKUxoKCpoKCgqaCgtiCgqaCgoKmgoIABRCCgqaCgoKmgsiClAAHEoI=")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/map.go", "map.cs", "ABYygqiqgoKClKYAAiKigoKClIKCloKClJQAAhKCgoKUroKCgpSugoKCgpSugoKCgpSugpKCgpSugoKClK6CgoKmgoKUroKCgpSugoKClIKClAACEoKCgpQ=")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/mutations.go", "mutations.cs", "yoKCgoKmqIKCgpSuggACEIKClKyCgoKClK6CkoKUuoKCgqY=", "61-66:1")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/security.go", "security.cs", "AAkSgoI=")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/tests.go", "tests.cs", "zoKClKii")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/type_specific.go", "type_specific.cs", "AAYSooCCpICCpIKUrIKClKqigqaCgoKUpoKClKyCgqaogoKClKiCgoKCgoKCgvi2uK6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQAAhKigIKkgIKkgpSsgoKUqqKCpoKCgpSmgoKClKaCgpS0tLasgoKUqIKCgpSogoKCgoKCgoL4tsquooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKU", "116-122:1;131-138:1;148-151:1;161-164:1;296-302:1;311-318:1;328-331:1;341-344:1")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/type_specific_codegen.go", "type_specific_codegen.cs", "ABcSooKUgpSsgqqigpSClKyCqIKCqIKCrqKCgoKmrIKCgoKClJSsgoKSgoKUgpSsooKCkoKUrKKCgpKClAACEqKClIKUrIKqooKUgpSsgqiCgqiCgq6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQAAhKigpSClKyCqqKClIKUrIKogoKogoKuooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKUAAISooCCpICCgraClKyCgoKmqqKClIKUrIKogoKogoKuooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKUAAISooKUgpSsgqqigpSClKyCqIKCqIKCrqKCgoKmrIKCgoKClJSsgoKSgoKUgpSsooKCkoKUrKKCgpKClAACEqKClIKUrIKqooKUgpSsgqiCgqiCgq6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQAAhKigpSClKyCqqKClIKUrIKogoKogoKuooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKUAAISooKUgpSsgqqigpSClKyCqIKCqIKCrqKCgoKmrIKCgoKClJSsgoKSgoKUgpSsooKCkoKUrKKCgpKClAACEqKClIKUrIKqooKUgpSsgqiCgqiCgq6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQAAhKigpSClKyCqqKClIKUrIKogoKogoKuooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKUAAISooKUgpSsgqqigpSClKyCqIKCqIKCrqKCgoKmrIKCgoKClJSsgoKSgoKUgpSsooKCkoKUrKKCgpKClAACEqKClIKUrIKqooKUgpSsgqiCgqiCgq6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQAAhKigpSClKyCqqKClIKUrIKogoKogoKuooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKUAAISooKUgpSsgqqigpSClKyCqIKCqIKCrqKCgoKmrIKCgoKClJSsgoKSgoKUgpSsooKCkoKUrKKCgpKClAACEqKClIKUrIKqooKUgpSsgqiCgqiCgq6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQAAhKigpSClKyCqqKClIKUrIKogoKogoKuooKCgqasgoKCgoKUlKyCgpKCgpSClKyigoKSgpSsooKCkoKUAAISooKUgpSsgqqigpSClKyCqIKCqIKCrqKCgoKmrIKCgoKClJSsgoKSgoKUgpSsooKCkoKUrKKCgpKClAACEqKClIKUrIKqooKUgpSsgqiCgqiCgq6igoKCpqyCgoKCgpSUrIKCkoKClIKUrKKCgpKClKyigoKSgpQ=", "76-82:1;91-98:1;108-111:1;121-124:1;201-207:1;216-223:1;233-236:1;246-249:1;326-332:1;341-348:1;358-361:1;371-374:1;461-467:1;476-483:1;493-496:1;506-509:1;586-592:1;601-608:1;618-621:1;631-634:1;711-717:1;726-733:1;743-746:1;756-759:1;836-842:1;851-858:1;868-871:1;881-884:1;961-967:1;976-983:1;993-996:1;1006-1009:1;1086-1092:1;1101-1108:1;1118-1121:1;1131-1134:1;1211-1217:1;1226-1233:1;1243-1246:1;1256-1259:1;1336-1342:1;1351-1358:1;1368-1371:1;1381-1384:1;1461-1467:1;1476-1483:1;1493-1496:1;1506-1509:1;1586-1592:1;1601-1608:1;1618-1621:1;1631-1634:1;1711-1717:1;1726-1733:1;1743-1746:1;1756-1759:1;1836-1842:1;1851-1858:1;1868-1871:1;1881-1884:1;1961-1967:1;1976-1983:1;1993-1996:1;2006-2009:1;2086-2092:1;2101-2108:1;2118-2121:1;2131-2134:1;2211-2217:1;2226-2233:1;2243-2246:1;2256-2259:1")]
[assembly: GoPositionMap("github.com/stretchr/objx@v0.5.3/value.go", "value.cs", "AAsggqiilKSkpKSkpKSkpKSkpKSkpKiilKSCgoKUpIKCgpSkgoKClKSCgoKUpIKCgpSkgoKClKSCgoKUpIKCgpSkgoKClKSCgoKUpIKCgpSkgoKClKSCgoKUpIKm")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr;

using static go.github.com.stretchr.objx_package;
using url = go.net.url_package;
using ꓸꓸꓸMap = variadic<objx_package.Map>;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸbool = variadic<bool>;
using ꓸꓸꓸcomplex128 = variadic<complex128>;
using ꓸꓸꓸcomplex64 = variadic<complex64>;
using ꓸꓸꓸfloat32 = variadic<float32>;
using ꓸꓸꓸfloat64 = variadic<float64>;
using ꓸꓸꓸint16 = variadic<int16>;
using ꓸꓸꓸint32 = variadic<int32>;
using ꓸꓸꓸint64 = variadic<int64>;
using ꓸꓸꓸint8 = variadic<int8>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸnuint = variadic<nuint>;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸuint16 = variadic<uint16>;
using ꓸꓸꓸuint32 = variadic<uint32>;
using ꓸꓸꓸuint64 = variadic<uint64>;
using ꓸꓸꓸuint8 = variadic<uint8>;
using ꓸꓸꓸuintptr = variadic<uintptr>;

[GoPackage("objx", ImportPath = "github.com/stretchr/objx")]
public static partial class objx_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface MSIConvertable {}
    public partial struct Map {}
    public partial struct Value {}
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
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha1() => builtin.initPackage(typeof(crypto.sha1_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸioutil() => builtin.initPackage(typeof(io.ioutil_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(objx_package.Map)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class objxᴛMap;
[GoMethodHost(typeof(objx_package.Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class objxᴛValue;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class objxᴛMap {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> Get(this Map m, @string selector) => objx_package.Get⁔(m, selector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map Set(this Map m, @string selector, any value) => objx_package.Set⁔(m, selector, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) JSON(this Map m) => objx_package.JSON⁔(m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string MustJSON(this Map m) => objx_package.MustJSON⁔(m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (@string, error) Base64(this Map m) => objx_package.Base64⁔(m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string MustBase64(this Map m) => objx_package.MustBase64⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) SignedBase64(this Map m, @string key) => objx_package.SignedBase64⁔(m, key);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string MustSignedBase64(this Map m, @string key) => objx_package.MustSignedBase64⁔(m, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static url.Values URLValues(this Map m) => objx_package.URLValues⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void parseURLValues(this Map m, Map queryMap, url.Values vals, @string key) => objx_package.parseURLValues⁔(m, queryMap, vals, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) URLQuery(this Map m) => objx_package.URLQuery⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> Value(this Map m) => objx_package.Value⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map Exclude(this Map m, slice<@string> exclude) => objx_package.Exclude⁔(m, exclude);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map Copy(this Map m) => objx_package.Copy⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map Merge(this Map m, Map merge) => objx_package.Merge⁔(m, merge);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map MergeHere(this Map m, Map merge) => objx_package.MergeHere⁔(m, merge);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map Transform(this Map m, Func<@string, any, (@string, any)> transformer) => objx_package.Transform⁔(m, transformer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map TransformKeys(this Map m, map<@string, @string> mapping) => objx_package.TransformKeys⁔(m, mapping);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Has(this Map m, @string selector) => objx_package.Has⁔(m, selector);
}
partial class objxᴛValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsNil(this ж<Value> Ꮡv) => objx_package.IsNil⁔(Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, any> MSI(this ref Value v, params variadic<map<@string, any>> optionalDefaultʗp) => objx_package.MSI⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, any> MustMSI(this ref Value v) => objx_package.MustMSI⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<map<@string, any>> MSISlice(this ref Value v, params variadic<slice<map<@string, any>>> optionalDefaultʗp) => objx_package.MSISlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<map<@string, any>> MustMSISlice(this ref Value v) => objx_package.MustMSISlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsMSI(this ref Value v) => objx_package.IsMSI⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsMSISlice(this ref Value v) => objx_package.IsMSISlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachMSI(this ж<Value> Ꮡv, Func<nint, map<@string, any>, bool> callback) => objx_package.EachMSI⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereMSI(this ж<Value> Ꮡv, Func<nint, map<@string, any>, bool> decider) => objx_package.WhereMSI⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupMSI(this ж<Value> Ꮡv, Func<nint, map<@string, any>, @string> grouper) => objx_package.GroupMSI⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceMSI(this ж<Value> Ꮡv, Func<nint, map<@string, any>, map<@string, any>> replacer) => objx_package.ReplaceMSI⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectMSI(this ж<Value> Ꮡv, Func<nint, map<@string, any>, any> collector) => objx_package.CollectMSI⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map ObjxMap(this ref Value v, params ꓸꓸꓸMap optionalDefaultʗp) => objx_package.ObjxMap⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Map MustObjxMap(this ref Value v) => objx_package.MustObjxMap⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Map> ObjxMapSlice(this ref Value v, params variadic<slice<Map>> optionalDefaultʗp) => objx_package.ObjxMapSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Map> MustObjxMapSlice(this ref Value v) => objx_package.MustObjxMapSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsObjxMap(this ref Value v) => objx_package.IsObjxMap⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsObjxMapSlice(this ref Value v) => objx_package.IsObjxMapSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachObjxMap(this ж<Value> Ꮡv, Func<nint, Map, bool> callback) => objx_package.EachObjxMap⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereObjxMap(this ж<Value> Ꮡv, Func<nint, Map, bool> decider) => objx_package.WhereObjxMap⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupObjxMap(this ж<Value> Ꮡv, Func<nint, Map, @string> grouper) => objx_package.GroupObjxMap⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceObjxMap(this ж<Value> Ꮡv, Func<nint, Map, Map> replacer) => objx_package.ReplaceObjxMap⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectObjxMap(this ж<Value> Ꮡv, Func<nint, Map, any> collector) => objx_package.CollectObjxMap⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Inter(this ref Value v, params ꓸꓸꓸany optionalDefaultʗp) => objx_package.Inter⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any MustInter(this ref Value v) => objx_package.MustInter⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<any> InterSlice(this ref Value v, params variadic<slice<any>> optionalDefaultʗp) => objx_package.InterSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<any> MustInterSlice(this ref Value v) => objx_package.MustInterSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInter(this ref Value v) => objx_package.IsInter⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInterSlice(this ref Value v) => objx_package.IsInterSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachInter(this ж<Value> Ꮡv, Func<nint, any, bool> callback) => objx_package.EachInter⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereInter(this ж<Value> Ꮡv, Func<nint, any, bool> decider) => objx_package.WhereInter⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupInter(this ж<Value> Ꮡv, Func<nint, any, @string> grouper) => objx_package.GroupInter⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceInter(this ж<Value> Ꮡv, Func<nint, any, any> replacer) => objx_package.ReplaceInter⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectInter(this ж<Value> Ꮡv, Func<nint, any, any> collector) => objx_package.CollectInter⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Bool(this ref Value v, params ꓸꓸꓸbool optionalDefaultʗp) => objx_package.Bool⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool MustBool(this ref Value v) => objx_package.MustBool⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<bool> BoolSlice(this ref Value v, params variadic<slice<bool>> optionalDefaultʗp) => objx_package.BoolSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<bool> MustBoolSlice(this ref Value v) => objx_package.MustBoolSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsBool(this ref Value v) => objx_package.IsBool⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsBoolSlice(this ref Value v) => objx_package.IsBoolSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachBool(this ж<Value> Ꮡv, Func<nint, bool, bool> callback) => objx_package.EachBool⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereBool(this ж<Value> Ꮡv, Func<nint, bool, bool> decider) => objx_package.WhereBool⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupBool(this ж<Value> Ꮡv, Func<nint, bool, @string> grouper) => objx_package.GroupBool⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceBool(this ж<Value> Ꮡv, Func<nint, bool, bool> replacer) => objx_package.ReplaceBool⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectBool(this ж<Value> Ꮡv, Func<nint, bool, any> collector) => objx_package.CollectBool⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Str(this ref Value v, params ꓸꓸꓸstring optionalDefaultʗp) => objx_package.Str⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string MustStr(this ref Value v) => objx_package.MustStr⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> StrSlice(this ref Value v, params variadic<slice<@string>> optionalDefaultʗp) => objx_package.StrSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> MustStrSlice(this ref Value v) => objx_package.MustStrSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsStr(this ref Value v) => objx_package.IsStr⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsStrSlice(this ref Value v) => objx_package.IsStrSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachStr(this ж<Value> Ꮡv, Func<nint, @string, bool> callback) => objx_package.EachStr⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereStr(this ж<Value> Ꮡv, Func<nint, @string, bool> decider) => objx_package.WhereStr⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupStr(this ж<Value> Ꮡv, Func<nint, @string, @string> grouper) => objx_package.GroupStr⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceStr(this ж<Value> Ꮡv, Func<nint, @string, @string> replacer) => objx_package.ReplaceStr⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectStr(this ж<Value> Ꮡv, Func<nint, @string, any> collector) => objx_package.CollectStr⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Int(this ref Value v, params ꓸꓸꓸnint optionalDefaultʗp) => objx_package.Int⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint MustInt(this ref Value v) => objx_package.MustInt⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nint> IntSlice(this ref Value v, params variadic<slice<nint>> optionalDefaultʗp) => objx_package.IntSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nint> MustIntSlice(this ref Value v) => objx_package.MustIntSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt(this ref Value v) => objx_package.IsInt⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsIntSlice(this ref Value v) => objx_package.IsIntSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachInt(this ж<Value> Ꮡv, Func<nint, nint, bool> callback) => objx_package.EachInt⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereInt(this ж<Value> Ꮡv, Func<nint, nint, bool> decider) => objx_package.WhereInt⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupInt(this ж<Value> Ꮡv, Func<nint, nint, @string> grouper) => objx_package.GroupInt⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceInt(this ж<Value> Ꮡv, Func<nint, nint, nint> replacer) => objx_package.ReplaceInt⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectInt(this ж<Value> Ꮡv, Func<nint, nint, any> collector) => objx_package.CollectInt⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int8 Int8(this ref Value v, params ꓸꓸꓸint8 optionalDefaultʗp) => objx_package.Int8⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int8 MustInt8(this ref Value v) => objx_package.MustInt8⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int8> Int8Slice(this ref Value v, params variadic<slice<int8>> optionalDefaultʗp) => objx_package.Int8Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int8> MustInt8Slice(this ref Value v) => objx_package.MustInt8Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt8(this ref Value v) => objx_package.IsInt8⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt8Slice(this ref Value v) => objx_package.IsInt8Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachInt8(this ж<Value> Ꮡv, Func<nint, int8, bool> callback) => objx_package.EachInt8⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereInt8(this ж<Value> Ꮡv, Func<nint, int8, bool> decider) => objx_package.WhereInt8⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupInt8(this ж<Value> Ꮡv, Func<nint, int8, @string> grouper) => objx_package.GroupInt8⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceInt8(this ж<Value> Ꮡv, Func<nint, int8, int8> replacer) => objx_package.ReplaceInt8⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectInt8(this ж<Value> Ꮡv, Func<nint, int8, any> collector) => objx_package.CollectInt8⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int16 Int16(this ref Value v, params ꓸꓸꓸint16 optionalDefaultʗp) => objx_package.Int16⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int16 MustInt16(this ref Value v) => objx_package.MustInt16⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int16> Int16Slice(this ref Value v, params variadic<slice<int16>> optionalDefaultʗp) => objx_package.Int16Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int16> MustInt16Slice(this ref Value v) => objx_package.MustInt16Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt16(this ref Value v) => objx_package.IsInt16⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt16Slice(this ref Value v) => objx_package.IsInt16Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachInt16(this ж<Value> Ꮡv, Func<nint, int16, bool> callback) => objx_package.EachInt16⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereInt16(this ж<Value> Ꮡv, Func<nint, int16, bool> decider) => objx_package.WhereInt16⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupInt16(this ж<Value> Ꮡv, Func<nint, int16, @string> grouper) => objx_package.GroupInt16⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceInt16(this ж<Value> Ꮡv, Func<nint, int16, int16> replacer) => objx_package.ReplaceInt16⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectInt16(this ж<Value> Ꮡv, Func<nint, int16, any> collector) => objx_package.CollectInt16⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int32 Int32(this ref Value v, params ꓸꓸꓸint32 optionalDefaultʗp) => objx_package.Int32⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int32 MustInt32(this ref Value v) => objx_package.MustInt32⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int32> Int32Slice(this ref Value v, params variadic<slice<int32>> optionalDefaultʗp) => objx_package.Int32Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int32> MustInt32Slice(this ref Value v) => objx_package.MustInt32Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt32(this ref Value v) => objx_package.IsInt32⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt32Slice(this ref Value v) => objx_package.IsInt32Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachInt32(this ж<Value> Ꮡv, Func<nint, int32, bool> callback) => objx_package.EachInt32⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereInt32(this ж<Value> Ꮡv, Func<nint, int32, bool> decider) => objx_package.WhereInt32⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupInt32(this ж<Value> Ꮡv, Func<nint, int32, @string> grouper) => objx_package.GroupInt32⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceInt32(this ж<Value> Ꮡv, Func<nint, int32, int32> replacer) => objx_package.ReplaceInt32⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectInt32(this ж<Value> Ꮡv, Func<nint, int32, any> collector) => objx_package.CollectInt32⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Int64(this ref Value v, params ꓸꓸꓸint64 optionalDefaultʗp) => objx_package.Int64⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 MustInt64(this ref Value v) => objx_package.MustInt64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int64> Int64Slice(this ref Value v, params variadic<slice<int64>> optionalDefaultʗp) => objx_package.Int64Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int64> MustInt64Slice(this ref Value v) => objx_package.MustInt64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt64(this ref Value v) => objx_package.IsInt64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsInt64Slice(this ref Value v) => objx_package.IsInt64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachInt64(this ж<Value> Ꮡv, Func<nint, int64, bool> callback) => objx_package.EachInt64⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereInt64(this ж<Value> Ꮡv, Func<nint, int64, bool> decider) => objx_package.WhereInt64⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupInt64(this ж<Value> Ꮡv, Func<nint, int64, @string> grouper) => objx_package.GroupInt64⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceInt64(this ж<Value> Ꮡv, Func<nint, int64, int64> replacer) => objx_package.ReplaceInt64⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectInt64(this ж<Value> Ꮡv, Func<nint, int64, any> collector) => objx_package.CollectInt64⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nuint Uint(this ref Value v, params ꓸꓸꓸnuint optionalDefaultʗp) => objx_package.Uint⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nuint MustUint(this ref Value v) => objx_package.MustUint⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nuint> UintSlice(this ref Value v, params variadic<slice<nuint>> optionalDefaultʗp) => objx_package.UintSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nuint> MustUintSlice(this ref Value v) => objx_package.MustUintSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint(this ref Value v) => objx_package.IsUint⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUintSlice(this ref Value v) => objx_package.IsUintSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachUint(this ж<Value> Ꮡv, Func<nint, nuint, bool> callback) => objx_package.EachUint⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereUint(this ж<Value> Ꮡv, Func<nint, nuint, bool> decider) => objx_package.WhereUint⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupUint(this ж<Value> Ꮡv, Func<nint, nuint, @string> grouper) => objx_package.GroupUint⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceUint(this ж<Value> Ꮡv, Func<nint, nuint, nuint> replacer) => objx_package.ReplaceUint⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectUint(this ж<Value> Ꮡv, Func<nint, nuint, any> collector) => objx_package.CollectUint⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint8 Uint8(this ref Value v, params ꓸꓸꓸuint8 optionalDefaultʗp) => objx_package.Uint8⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint8 MustUint8(this ref Value v) => objx_package.MustUint8⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint8> Uint8Slice(this ref Value v, params variadic<slice<uint8>> optionalDefaultʗp) => objx_package.Uint8Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint8> MustUint8Slice(this ref Value v) => objx_package.MustUint8Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint8(this ref Value v) => objx_package.IsUint8⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint8Slice(this ref Value v) => objx_package.IsUint8Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachUint8(this ж<Value> Ꮡv, Func<nint, uint8, bool> callback) => objx_package.EachUint8⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereUint8(this ж<Value> Ꮡv, Func<nint, uint8, bool> decider) => objx_package.WhereUint8⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupUint8(this ж<Value> Ꮡv, Func<nint, uint8, @string> grouper) => objx_package.GroupUint8⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceUint8(this ж<Value> Ꮡv, Func<nint, uint8, uint8> replacer) => objx_package.ReplaceUint8⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectUint8(this ж<Value> Ꮡv, Func<nint, uint8, any> collector) => objx_package.CollectUint8⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint16 Uint16(this ref Value v, params ꓸꓸꓸuint16 optionalDefaultʗp) => objx_package.Uint16⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint16 MustUint16(this ref Value v) => objx_package.MustUint16⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint16> Uint16Slice(this ref Value v, params variadic<slice<uint16>> optionalDefaultʗp) => objx_package.Uint16Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint16> MustUint16Slice(this ref Value v) => objx_package.MustUint16Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint16(this ref Value v) => objx_package.IsUint16⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint16Slice(this ref Value v) => objx_package.IsUint16Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachUint16(this ж<Value> Ꮡv, Func<nint, uint16, bool> callback) => objx_package.EachUint16⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereUint16(this ж<Value> Ꮡv, Func<nint, uint16, bool> decider) => objx_package.WhereUint16⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupUint16(this ж<Value> Ꮡv, Func<nint, uint16, @string> grouper) => objx_package.GroupUint16⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceUint16(this ж<Value> Ꮡv, Func<nint, uint16, uint16> replacer) => objx_package.ReplaceUint16⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectUint16(this ж<Value> Ꮡv, Func<nint, uint16, any> collector) => objx_package.CollectUint16⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 Uint32(this ref Value v, params ꓸꓸꓸuint32 optionalDefaultʗp) => objx_package.Uint32⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 MustUint32(this ref Value v) => objx_package.MustUint32⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint32> Uint32Slice(this ref Value v, params variadic<slice<uint32>> optionalDefaultʗp) => objx_package.Uint32Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint32> MustUint32Slice(this ref Value v) => objx_package.MustUint32Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint32(this ref Value v) => objx_package.IsUint32⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint32Slice(this ref Value v) => objx_package.IsUint32Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachUint32(this ж<Value> Ꮡv, Func<nint, uint32, bool> callback) => objx_package.EachUint32⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereUint32(this ж<Value> Ꮡv, Func<nint, uint32, bool> decider) => objx_package.WhereUint32⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupUint32(this ж<Value> Ꮡv, Func<nint, uint32, @string> grouper) => objx_package.GroupUint32⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceUint32(this ж<Value> Ꮡv, Func<nint, uint32, uint32> replacer) => objx_package.ReplaceUint32⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectUint32(this ж<Value> Ꮡv, Func<nint, uint32, any> collector) => objx_package.CollectUint32⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Uint64(this ref Value v, params ꓸꓸꓸuint64 optionalDefaultʗp) => objx_package.Uint64⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 MustUint64(this ref Value v) => objx_package.MustUint64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint64> Uint64Slice(this ref Value v, params variadic<slice<uint64>> optionalDefaultʗp) => objx_package.Uint64Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint64> MustUint64Slice(this ref Value v) => objx_package.MustUint64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint64(this ref Value v) => objx_package.IsUint64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUint64Slice(this ref Value v) => objx_package.IsUint64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachUint64(this ж<Value> Ꮡv, Func<nint, uint64, bool> callback) => objx_package.EachUint64⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereUint64(this ж<Value> Ꮡv, Func<nint, uint64, bool> decider) => objx_package.WhereUint64⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupUint64(this ж<Value> Ꮡv, Func<nint, uint64, @string> grouper) => objx_package.GroupUint64⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceUint64(this ж<Value> Ꮡv, Func<nint, uint64, uint64> replacer) => objx_package.ReplaceUint64⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectUint64(this ж<Value> Ꮡv, Func<nint, uint64, any> collector) => objx_package.CollectUint64⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Uintptr(this ref Value v, params ꓸꓸꓸuintptr optionalDefaultʗp) => objx_package.Uintptr⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr MustUintptr(this ref Value v) => objx_package.MustUintptr⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uintptr> UintptrSlice(this ref Value v, params variadic<slice<uintptr>> optionalDefaultʗp) => objx_package.UintptrSlice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uintptr> MustUintptrSlice(this ref Value v) => objx_package.MustUintptrSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUintptr(this ref Value v) => objx_package.IsUintptr⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsUintptrSlice(this ref Value v) => objx_package.IsUintptrSlice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachUintptr(this ж<Value> Ꮡv, Func<nint, uintptr, bool> callback) => objx_package.EachUintptr⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereUintptr(this ж<Value> Ꮡv, Func<nint, uintptr, bool> decider) => objx_package.WhereUintptr⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupUintptr(this ж<Value> Ꮡv, Func<nint, uintptr, @string> grouper) => objx_package.GroupUintptr⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceUintptr(this ж<Value> Ꮡv, Func<nint, uintptr, uintptr> replacer) => objx_package.ReplaceUintptr⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectUintptr(this ж<Value> Ꮡv, Func<nint, uintptr, any> collector) => objx_package.CollectUintptr⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float32 Float32(this ref Value v, params ꓸꓸꓸfloat32 optionalDefaultʗp) => objx_package.Float32⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float32 MustFloat32(this ref Value v) => objx_package.MustFloat32⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<float32> Float32Slice(this ref Value v, params variadic<slice<float32>> optionalDefaultʗp) => objx_package.Float32Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<float32> MustFloat32Slice(this ref Value v) => objx_package.MustFloat32Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsFloat32(this ref Value v) => objx_package.IsFloat32⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsFloat32Slice(this ref Value v) => objx_package.IsFloat32Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachFloat32(this ж<Value> Ꮡv, Func<nint, float32, bool> callback) => objx_package.EachFloat32⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereFloat32(this ж<Value> Ꮡv, Func<nint, float32, bool> decider) => objx_package.WhereFloat32⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupFloat32(this ж<Value> Ꮡv, Func<nint, float32, @string> grouper) => objx_package.GroupFloat32⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceFloat32(this ж<Value> Ꮡv, Func<nint, float32, float32> replacer) => objx_package.ReplaceFloat32⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectFloat32(this ж<Value> Ꮡv, Func<nint, float32, any> collector) => objx_package.CollectFloat32⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float64 Float64(this ref Value v, params ꓸꓸꓸfloat64 optionalDefaultʗp) => objx_package.Float64⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float64 MustFloat64(this ref Value v) => objx_package.MustFloat64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<float64> Float64Slice(this ref Value v, params variadic<slice<float64>> optionalDefaultʗp) => objx_package.Float64Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<float64> MustFloat64Slice(this ref Value v) => objx_package.MustFloat64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsFloat64(this ref Value v) => objx_package.IsFloat64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsFloat64Slice(this ref Value v) => objx_package.IsFloat64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachFloat64(this ж<Value> Ꮡv, Func<nint, float64, bool> callback) => objx_package.EachFloat64⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereFloat64(this ж<Value> Ꮡv, Func<nint, float64, bool> decider) => objx_package.WhereFloat64⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupFloat64(this ж<Value> Ꮡv, Func<nint, float64, @string> grouper) => objx_package.GroupFloat64⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceFloat64(this ж<Value> Ꮡv, Func<nint, float64, float64> replacer) => objx_package.ReplaceFloat64⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectFloat64(this ж<Value> Ꮡv, Func<nint, float64, any> collector) => objx_package.CollectFloat64⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static complex64 Complex64(this ref Value v, params ꓸꓸꓸcomplex64 optionalDefaultʗp) => objx_package.Complex64⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static complex64 MustComplex64(this ref Value v) => objx_package.MustComplex64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<complex64> Complex64Slice(this ref Value v, params variadic<slice<complex64>> optionalDefaultʗp) => objx_package.Complex64Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<complex64> MustComplex64Slice(this ref Value v) => objx_package.MustComplex64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsComplex64(this ref Value v) => objx_package.IsComplex64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsComplex64Slice(this ref Value v) => objx_package.IsComplex64Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachComplex64(this ж<Value> Ꮡv, Func<nint, complex64, bool> callback) => objx_package.EachComplex64⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereComplex64(this ж<Value> Ꮡv, Func<nint, complex64, bool> decider) => objx_package.WhereComplex64⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupComplex64(this ж<Value> Ꮡv, Func<nint, complex64, @string> grouper) => objx_package.GroupComplex64⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceComplex64(this ж<Value> Ꮡv, Func<nint, complex64, complex64> replacer) => objx_package.ReplaceComplex64⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectComplex64(this ж<Value> Ꮡv, Func<nint, complex64, any> collector) => objx_package.CollectComplex64⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static complex128 Complex128(this ref Value v, params ꓸꓸꓸcomplex128 optionalDefaultʗp) => objx_package.Complex128⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static complex128 MustComplex128(this ref Value v) => objx_package.MustComplex128⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<complex128> Complex128Slice(this ref Value v, params variadic<slice<complex128>> optionalDefaultʗp) => objx_package.Complex128Slice⁔(ref v, optionalDefaultʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<complex128> MustComplex128Slice(this ref Value v) => objx_package.MustComplex128Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsComplex128(this ref Value v) => objx_package.IsComplex128⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsComplex128Slice(this ref Value v) => objx_package.IsComplex128Slice⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> EachComplex128(this ж<Value> Ꮡv, Func<nint, complex128, bool> callback) => objx_package.EachComplex128⁔(Ꮡv, callback);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> WhereComplex128(this ж<Value> Ꮡv, Func<nint, complex128, bool> decider) => objx_package.WhereComplex128⁔(Ꮡv, decider);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> GroupComplex128(this ж<Value> Ꮡv, Func<nint, complex128, @string> grouper) => objx_package.GroupComplex128⁔(Ꮡv, grouper);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> ReplaceComplex128(this ж<Value> Ꮡv, Func<nint, complex128, complex128> replacer) => objx_package.ReplaceComplex128⁔(Ꮡv, replacer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Value> CollectComplex128(this ж<Value> Ꮡv, Func<nint, complex128, any> collector) => objx_package.CollectComplex128⁔(Ꮡv, collector);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Data(this ref Value v) => objx_package.Data⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ж<Value> Ꮡv) => objx_package.String⁔(Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> StringSlice(this ref Value v, params variadic<slice<@string>> optionalDefaultʗp) => objx_package.StringSlice⁔(ref v, optionalDefaultʗp);
}
// </MethodForwarders>
