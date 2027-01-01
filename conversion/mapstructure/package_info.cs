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
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.go_viper.mapstructure.v2.mapstructure_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b556e777261702829205b5d6572726f727d", "Decode_joinedErr")]
[assembly: GoTypeAlias("DecodeHookFunc", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<DecodeError, Error>(Pointer = true)]
[assembly: GoImplement<DecodeError, error>(Pointer = true)]
[assembly: GoImplement<ParseError, Error>(Pointer = true)]
[assembly: GoImplement<ParseError, error>(Pointer = true)]
[assembly: GoImplement<UnconvertibleTypeError, Error>(Pointer = true)]
[assembly: GoImplement<UnconvertibleTypeError, error>(Pointer = true)]
[assembly: GoImplement<netParseError, error>(Pointer = true)]
[assembly: GoImplement<strconvNumError, error>(Pointer = true)]
[assembly: GoImplement<timeParseError, error>(Pointer = true)]
[assembly: GoImplement<urlError, error>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Decoder))]
[assembly: GoFieldAccess(typeof(DecoderConfig))]
[assembly: GoFieldAccess(typeof(Metadata))]
[assembly: GoFieldAccess(typeof(decodeStructFromMap_field))]
[assembly: GoFieldAccess(typeof(go.net.url_package.Error))]
[assembly: GoFieldAccess(typeof(net_package.ParseError))]
[assembly: GoFieldAccess(typeof(strconv_package.NumError))]
[assembly: GoFieldAccess(typeof(time_package.ParseError))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/go-viper/mapstructure/v2@v2.6.0/decode_hooks.go", "decode_hooks.cs", "ABEkgoKUqoSCgpiUgoKCgoK4rIKkgoKUtoKClLa4AAMSiKSClKSClKS0AAMSooKCpJKClIKCgoKUgoKClri8ooKCpJKCgpSCgoKCpqa8goqClIKmgoKmAAMQgoqCpoKCpryCioKUgqiUvIKKgpSClJS8goqClIKolLyCioKUgqiCgqa8goqClIKogryCioKUgqiUAAMSioKUlIKUpKSkgoKCxtimgoKCpqKCpoKUvoKagpSCgoKUgoKUgpS8goqClIKolLyCioKUgqiUvIKKgpSCqJS+ggARMIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKCgqiCvIKqgqqCgoKogryCgoKogg==", "55-60:1;62-67:2;69-71:3;73-75:4;114-135:1;145-161:1;167-185:1;193-208:1;214-230:1;236-250:1;256-272:1;278-297:1;303-318:1;324-340:1;381-395:1;402-423:1;429-445:1;451-467:1;473-489:1;521-529:1;535-543:1;549-557:1;563-571:1;577-585:1;591-599:1;605-613:1;619-627:1;633-641:1;647-655:1;661-669:1;675-683:1;689-697:1;715-723:1;729-737:1", "", "403=StringToInt8HookFunc/1/1/1,StringToUint8HookFunc/1/1/2,StringToInt16HookFunc/1/1/3,StringToUint16HookFunc/1/1/4,StringToInt32HookFunc/1/1/5,StringToUint32HookFunc/1/1/6,StringToInt64HookFunc/1/1/7,StringToUint64HookFunc/1/1/8,StringToIntHookFunc/1/1/9,StringToUintHookFunc/1/1/10,StringToFloat32HookFunc/1/1/11,StringToFloat64HookFunc/1/1/12,StringToBoolHookFunc/1/1/13,StringToComplex64HookFunc/1/1/17,StringToComplex128HookFunc/1/1/18")]
[assembly: GoPositionMap("github.com/go-viper/mapstructure/v2@v2.6.0/errors.go", "errors.cs", "ABk8gtyCpoKmgqYABxSCpgAGEoLelIKCpoKm7oK2lIKCpoKm7oKmlIKCpoKm7oKmlIKCpoKm7oKCpqaUgoKmgpSmpoKCpoKCgoKmpoKCpoKUpqaCgqaCgoKClKamgoKUgoKm", "", "", "65=Type/1/1/2,TypeOf/1/1/3")]
[assembly: GoPositionMap("github.com/go-viper/mapstructure/v2@v2.6.0/mapstructure.go", "mapstructure.cs", "ADq2BoLKgoKmqoLcgoKmqoLKgoKmrILcgoKmrKKCgqaCgqaCgqaCpoK4gqaCpoKmgqqmgqbqgraCgqaogoKUgqiCqoSUhoKUgqaCpoKGgoKUlpSCtIK02ISCgoKmgqaCloKCgoKUuIKUtLS0tLS0tLS0tLS0tsyCpqqCgpqCgpaWlqqCqIKmmoKmgqaCgtyCpoKClIKUtIKUxrS0toKClIKCgoKmlLTmtoLcpoKCgpSUtLS0gpTGgoKmgoKUAAgOgoKC3LTcpoKCgpSUgoLctLSCgty0gpTGgoKmgoKUAAgOgoKC3LTcpoKClJS0tLS0goKCgpQACA7cpoKCgpSUtLS0gpTGgoKmgoKUAAgOgoKC3LTcpoKClJS03KaCgoKWloSCppaCqKSmpoKWpgAIDoSCgqaCgoaCpqaCgpSUgrimooKClpaCgoKopqaCloKAgoK4goKAgoK2qJSmgoKGgoKqgoLMgpSCqJaUloKCloKogqiChIKogsyCgsyCgpS4lIKUgoKUpqaClIKCgoKcgpSCgqqUgoKmyIKClLS2lJSUgpSCgriUlJi2yIKmpoaCgq7GgoKCpqqCgoKCgqaCppSCpqaGgoLKgqaigoKCgpaCgpa4goKWpqzIuoKmgoSCgqiUgoKClJSCgrqUpqKCgoKClJaCgpaCgs7IpoK4hKiUgoKUgoK6lKaCmIKCpoKUAAIQgpyUgoKmgqYACgrSgoK4goKCgqaUmoKIjpSCgoKUlIKCgoSogpaCgpSCgoKmgoK4gpS0gsaCgoKolJSU7NqogpbMgoKUgoKUgoKUpoKChoKChKaCgoK4hoKUuISqgqiYgqaCvISCgqiCqqaCgoKUmIKClMyCgoKUlMyAgriCgoKCppSCgoKmuKaClKSkpKSkpKaClJSkpKSkyIKCgoKUgqamgoKmlKaCgoKUpsiCgqaCgoKUpoKCgqamgoKUgpSigoK4qJqEgqaUgsqChIK8gqY=", "517-519:1", "", "481=wrapStrconvNumError/1/1/3;521=Errorf/1/1/3;537=Errorf/1/1/3;564=wrapStrconvNumError/1/1/3;576=wrapStrconvNumError/1/1/3;623=wrapStrconvNumError/1/1/3;677=wrapStrconvNumError/1/1/3;782=Itoa/1/1/1,Index/1/1/2,Interface/1/1/2;858=Type/1/2/2,Type/2/2/2,Elem/1/1/2,Errorf/1/1/2;895=Type/1/1/2,Errorf/1/1/2;902=Type/1/1/2,Errorf/1/1/2;1093=Errorf/1/1/1;1155=Errorf/1/1/1;1159=Len/1/2/1,Len/2/2/1,Errorf/1/1/1;1212=Errorf/1/1/1;1231=Errorf/1/1/1;1300=Kind/1/1/2,Errorf/1/1/2;1309=Type/1/1/2,Elem/1/1/2,Kind/1/1/2,Errorf/1/1/2;1316=Kind/1/1/2,Errorf/1/1/2;1415=Join/1/1/2,Errorf/1/1/2;1427=Join/1/1/2,Errorf/1/1/2")]
[assembly: GoPositionMap("github.com/go-viper/mapstructure/v2@v2.6.0/reflect_go1_20.go", "reflect_go1_20.cs", "AAYQgg==")]
// </GoSourcePositionMaps>

namespace go.github.com.go_viper.mapstructure.v2;

using static go.github.com.go_viper.mapstructure.v2.mapstructure_package;
using reflect = go.reflect_package;

[GoPackage("mapstructure", ImportPath = "github.com/go-viper/mapstructure/v2")]
public static partial class mapstructure_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface Decode_joinedErr {}
    [GoLocalName("field")] internal partial struct decodeStructFromMap_field {}
    internal partial struct netParseError {}
    internal partial struct strconvNumError {}
    internal partial struct timeParseError {}
    internal partial struct urlError {}
    [GoLocalName("DecodeHookFunc", Stored = typeof(object))] public partial interface DecodeHookFuncᴅ {}
    public partial interface Error {}
    public partial interface Unmarshaler {}
    public partial struct DecodeError {}
    public partial struct Decoder {}
    [GoMemberRecord("DecodeHook", GoMemberFact.Descriptor, typeof(DecodeHookFuncᴅ))] public partial struct DecoderConfig {}
    public partial struct Metadata {}
    public partial struct ParseError {}
    public partial struct UnconvertibleTypeError {}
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(go.encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgo_viperꓸmapstructureꓸv2ꓸinternalꓸerrors() => builtin.initPackage(typeof(go.github.com.go_viper.mapstructure.v2.@internal.errors_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(go.net.netip_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(mapstructure_package.DecodeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛDecodeError;
[GoMethodHost(typeof(mapstructure_package.Decoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛDecoder;
[GoMethodHost(typeof(mapstructure_package.ParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛParseError;
[GoMethodHost(typeof(mapstructure_package.UnconvertibleTypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛUnconvertibleTypeError;
[GoMethodHost(typeof(mapstructure_package.netParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛnetParseError;
[GoMethodHost(typeof(mapstructure_package.strconvNumError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛstrconvNumError;
[GoMethodHost(typeof(mapstructure_package.timeParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛtimeParseError;
[GoMethodHost(typeof(mapstructure_package.urlError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mapstructureᴛurlError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mapstructureᴛDecodeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref DecodeError e) => mapstructure_package.Name⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Unwrap(this ref DecodeError e) => mapstructure_package.Unwrap⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref DecodeError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mapstructure(this ref DecodeError _) => mapstructure_package.mapstructure⁔(ref _);
}
partial class mapstructureᴛDecoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Decode(this ref Decoder d, any input) => mapstructure_package.Decode⁔(ref d, input);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decode(this ref Decoder d, @string name, any input, reflect.Value outVal) => mapstructure_package.decode⁔(ref d, name, input, outVal);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error decodeBasic(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeBasic⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeString(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeString⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeInt(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeInt⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeUint(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeUint⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeBool(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeBool⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeFloat(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeFloat⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeComplex(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeComplex⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeMap(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeMap⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeMapFromSlice(this ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val, reflect.Value valMap) => mapstructure_package.decodeMapFromSlice⁔(ref d, name, dataVal, val, valMap);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeMapFromMap(this ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val, reflect.Value valMap) => mapstructure_package.decodeMapFromMap⁔(ref d, name, dataVal, val, valMap);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeMapFromStruct(this ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val, reflect.Value valMap) => mapstructure_package.decodeMapFromStruct⁔(ref d, name, dataVal, val, valMap);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool, error) decodePtr(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodePtr⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeFunc(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeFunc⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeSlice(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeSlice⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeArray(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeArray⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeStruct(this ref Decoder d, @string name, any data, reflect.Value val) => mapstructure_package.decodeStruct⁔(ref d, name, data, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error decodeStructFromMap(this ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val) => mapstructure_package.decodeStructFromMap⁔(ref d, name, dataVal, val);
}
partial class mapstructureᴛParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref ParseError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mapstructure(this ref ParseError _) => mapstructure_package.mapstructure⁔(ref _);
}
partial class mapstructureᴛUnconvertibleTypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref UnconvertibleTypeError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mapstructure(this ref UnconvertibleTypeError _) => mapstructure_package.mapstructure⁔(ref _);
}
partial class mapstructureᴛnetParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref netParseError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Unwrap(this ref netParseError e) => mapstructure_package.Unwrap⁔(ref e);
}
partial class mapstructureᴛstrconvNumError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref strconvNumError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Unwrap(this ref strconvNumError e) => mapstructure_package.Unwrap⁔(ref e);
}
partial class mapstructureᴛtimeParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref timeParseError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Unwrap(this ref timeParseError e) => mapstructure_package.Unwrap⁔(ref e);
}
partial class mapstructureᴛurlError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref urlError e) => mapstructure_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Unwrap(this ref urlError e) => mapstructure_package.Unwrap⁔(ref e);
}
// </MethodForwarders>
