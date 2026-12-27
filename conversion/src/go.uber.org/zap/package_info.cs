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
global using osꓸFileMode = go.io.fs_package.FileMode;
using fmt = go.fmt_package;
using http = go.net.http_package;
using url = go.net.url_package;
using zapcore = go.go.uber.org.zap.zapcore_package;
// </ImportedTypeAliases>

using go;
using static go.go.uber.org.zap_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b416e7928737472696e672c20616e792920676f2e756265722e6f72672f7a61702e4669656c647d", "Any_c")]
[assembly: GoTypeAlias("Field", "go.go.uber.org.zap.zapcore_package.Field")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(objectValues<>), typeof(go.go.uber.org.zap.zapcore_package.ArrayMarshaler))]
[assembly: GoImplement(typeof(objects<>), typeof(go.go.uber.org.zap.zapcore_package.ArrayMarshaler))]
[assembly: GoImplement(typeof(stringers<,>), typeof(go.go.uber.org.zap.zapcore_package.ArrayMarshaler))]
[assembly: GoImplement<AtomicLevel, fmt_package.Stringer>]
[assembly: GoImplement<AtomicLevel, go.go.uber.org.zap.internal_package.LeveledEnabler>]
[assembly: GoImplement<anyFieldC<@string>, Any_c>]
[assembly: GoImplement<anyFieldC<any>, Any_c>]
[assembly: GoImplement<anyFieldC<bool>, Any_c>]
[assembly: GoImplement<anyFieldC<complex128>, Any_c>]
[assembly: GoImplement<anyFieldC<complex64>, Any_c>]
[assembly: GoImplement<anyFieldC<error>, Any_c>]
[assembly: GoImplement<anyFieldC<float32>, Any_c>]
[assembly: GoImplement<anyFieldC<float64>, Any_c>]
[assembly: GoImplement<anyFieldC<fmt_package.Stringer>, Any_c>]
[assembly: GoImplement<anyFieldC<go.go.uber.org.zap.zapcore_package.ArrayMarshaler>, Any_c>]
[assembly: GoImplement<anyFieldC<go.go.uber.org.zap.zapcore_package.ObjectMarshaler>, Any_c>]
[assembly: GoImplement<anyFieldC<int16>, Any_c>]
[assembly: GoImplement<anyFieldC<int32>, Any_c>]
[assembly: GoImplement<anyFieldC<int64>, Any_c>]
[assembly: GoImplement<anyFieldC<int8>, Any_c>]
[assembly: GoImplement<anyFieldC<nint>, Any_c>]
[assembly: GoImplement<anyFieldC<nuint>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<@string>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<Field>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<bool>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<byte>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<complex128>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<complex64>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<error>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<float32>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<float64>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<int16>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<int32>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<int64>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<int8>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<nint>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<nuint>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<time_package.Duration>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<time_package.Time>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<uint16>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<uint32>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<uint64>>, Any_c>]
[assembly: GoImplement<anyFieldC<slice<uintptr>>, Any_c>]
[assembly: GoImplement<anyFieldC<time_package.Duration>, Any_c>]
[assembly: GoImplement<anyFieldC<time_package.Time>, Any_c>]
[assembly: GoImplement<anyFieldC<uint16>, Any_c>]
[assembly: GoImplement<anyFieldC<uint32>, Any_c>]
[assembly: GoImplement<anyFieldC<uint64>, Any_c>]
[assembly: GoImplement<anyFieldC<uint8>, Any_c>]
[assembly: GoImplement<anyFieldC<uintptr>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<@string>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<bool>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<complex128>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<complex64>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<float32>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<float64>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<int16>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<int32>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<int64>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<int8>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<nint>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<nuint>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<time_package.Duration>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<time_package.Time>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<uint16>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<uint32>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<uint64>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<uint8>>, Any_c>]
[assembly: GoImplement<anyFieldC<ж<uintptr>>, Any_c>]
[assembly: GoImplement<bools, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<byteStringsArray, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<complex128s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<complex64s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<dictObject, go.go.uber.org.zap.zapcore_package.ObjectMarshaler>]
[assembly: GoImplement<durations, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<errArray, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<errArrayElem, error>(Promoted = true)]
[assembly: GoImplement<errArrayElem, go.go.uber.org.zap.zapcore_package.ObjectMarshaler>(Pointer = true)]
[assembly: GoImplement<errSinkNotFound, error>(Pointer = true)]
[assembly: GoImplement<float32s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<float64s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<go.go.uber.org.zap.zapcore_package.Level, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.ResponseWriter, io_package.Writer>]
[assembly: GoImplement<int16s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<int32s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<int64s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<int8s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<ints, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<invalidPair, go.go.uber.org.zap.zapcore_package.ObjectMarshaler>]
[assembly: GoImplement<invalidPairs, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<loggerWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<nopCloserSink, Sink>]
[assembly: GoImplement<nopCloserSink, go.go.uber.org.zap.zapcore_package.WriteSyncer>(Promoted = true)]
[assembly: GoImplement<optionFunc, Option>]
[assembly: GoImplement<os_package.File, Sink>(Pointer = true)]
[assembly: GoImplement<os_package.File, go.go.uber.org.zap.zapcore_package.WriteSyncer>(Pointer = true)]
[assembly: GoImplement<stringArray, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<times, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<uint16s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<uint32s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<uint64s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<uint8s, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<uintptrs, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
[assembly: GoImplement<uints, go.go.uber.org.zap.zapcore_package.ArrayMarshaler>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Logger))]
[assembly: GoFieldAccess(typeof(SamplingConfig))]
[assembly: GoFieldAccess(typeof(errArrayElem))]
[assembly: GoFieldAccess(typeof(go.go.uber.org.zap.zapcore_package.CheckedEntry))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.uber.org/zap@/array.go", "array.cs", "AB1CgqiCqoKogqiCqIKogqiCqIKogqiCqIKoggACRqLKgqKCpgAJQLLaoo6CgqaoggACJKLaooKUqIKogqiCqIKogqiCqIKogsqCgpTKgoKUyoKClMqCgpTKgoKUyoKClMqCgpTKgoKUyoKClMqCgpTKgoKUyoKClMqCgpTKgoKUyoKClMqCgpTKgoKUyoKClMqCgpTKgoKU")]
[assembly: GoPositionMap("go.uber.org/zap@/config.go", "config.cs", "ADL4AYIAD0CCAA1UggAPNIIACRaigoKmgoKmgqaogpSmopSCpoKmgoKUgqaAgrKCgpQACRSCgoKClIKClKamgoKClIKCgpSmgg==", "284-296:1", "", "69=NewAtomicLevelAt/1/1/1,NewProductionEncoderConfig/1/1/8;101=NewAtomicLevelAt/1/1/1,NewDevelopmentEncoderConfig/1/1/4;128=NewCore/1/1/1,buildOptions/1/1/2")]
[assembly: GoPositionMap("go.uber.org/zap@/encoder.go", "encoder.cs", "AB5AhAAGIoKCgoKUgpSCpoKCpoKCgpSCgpQ=")]
[assembly: GoPositionMap("go.uber.org/zap@/error.go", "error.cs", "AB44moIAAhSCgpTKgoKCnIKCgoKCgqbuhII=")]
[assembly: GoPositionMap("go.uber.org/zap@/field.go", "field.cs", "ACRKkpqCrp6CqIKCgpSqooKUrIKsgqqigpSsgqqigpSsgqqigpSsgqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpSogqqigpQAAhSCAAIQgqqCqoKClKqigpSugqqKqoKqooKUroKClKyCAAUQoqiCyoKClKyiAARIgoQABhSClJS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS2")]
[assembly: GoPositionMap("go.uber.org/zap@/flag.go", "flag.cs", "ABxGgoKC")]
[assembly: GoPositionMap("go.uber.org/zap@/global.go", "global.cs", "AClUkpqCgoKCqoKCgoKqooKCgoKCkLyigqKqooKCgpQAAhSCgoaUAAIUgqaigoKCgoKCgpSCgoKCuIKUpKSkpKSkpO6CgoI=", "72-72:1;134-138:1")]
[assembly: GoPositionMap("go.uber.org/zap@/http_handler.go", "http_handler.cs", "ACKOAYKCggALCKIAARKkpoKCgpSCpoLuooKUpoKCgpSCgpTmgoaClIKU")]
[assembly: GoPositionMap("go.uber.org/zap@/level.go", "level.cs", "ACh4AAUemIKCgqqCgoIAAhKCgoKCpoKqgqiCqIKogqyigqaCgqaCrII=")]
[assembly: GoPositionMap("go.uber.org/zap@/logger.go", "logger.cs", "ADSKAaKClNwAAhCCAAcYoq6iAAIQgoKmrqIABxCCroKCgqqigpSCgpSUqqKCgpSssoKUgoIAAiCygpQAAxCCrIKuooK8ooK8ooK8ooK8ooIAAxSiggADEKKCAAMSooK8gqiCqoKmgoKmqpiCquyClpS0tILOgqiUgoKqgoKUgqSCgsqUppSCAAgSgoKkmIKClKamAAAWgpQ=", "206-208:1", "", "59=Lock/1/1/2;69=NewNopCore/1/1/1,AddSync/1/1/2;264=Now/1/1/2;311=UTC/1/1/3")]
[assembly: GoPositionMap("go.uber.org/zap@/options.go", "options.cs", "ACRKgqiCggADFqKSuqKSAAMWgoK8goK8gqyCggADEIKCvIKCvIKCgoLMAAQcgoK+ggACIIKCvIKC", "43-45:1;56-58:1;63-65:1;76-78:1;84-86:1;99-101:1;109-111:1;117-119:1;125-136:1;149-151:1;175-177:1;183-185:1")]
[assembly: GoPositionMap("go.uber.org/zap@/sink.go", "sink.cs", "AClMAAwYguoABxCCuoKoooKUgpSCgpSClIKmqoKmgoKUgqaCgoKClAACFIKmooKUgpSCloKUgqamgpSkpLaEgoKUgoKUtLS0lA==")]
[assembly: GoPositionMap("go.uber.org/zap@/sugar.go", "sugar.cs", "ACh+goKCqIKqooKClAACQqIAAxyivIKqoqqiqqKqoqqirKKqoqqiqqKqoqqiqqKqoqyiqqKqoqqiAAISoqqiqqKqoqyiqqKqoqqiqqKqoqqiqqKsoqqiqqKogqiGgqaCgrqCgqaCgrqCgqaCpoKCpqiCgqaCgqYAAxCEgoKCqIKCgpSkgqiCkqqChIKUlJSogqQABxCCgoKCyoKCgpQ=")]
[assembly: GoPositionMap("go.uber.org/zap@/time.go", "time.cs", "ABoygg==")]
[assembly: GoPositionMap("go.uber.org/zap@/writer.go", "writer.cs", "ACFkooKCpoKmgoKCgoK4goKCgoKUgpSCgqYAAhKigpQ=", "63-67:1")]
// </GoSourcePositionMaps>

namespace go.go.uber.org;

using static global::go.go.uber.org.zap_package;
using fmt = global::go.fmt_package;
using http = global::go.net.http_package;
using url = global::go.net.url_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using ꓸꓸꓸField = variadic<Field>;
using ꓸꓸꓸOption = variadic<zap_package.Option>;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("zap", ImportPath = "go.uber.org/zap")]
public static partial class zap_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface Any_c {}
    internal partial struct bools {}
    internal partial struct byteStringsArray {}
    internal partial struct complex128s {}
    internal partial struct complex64s {}
    internal partial struct decodePutJSON_pld {}
    internal partial struct dictObject {}
    internal partial struct durations {}
    internal partial struct errArray {}
    internal partial struct errArrayElem {}
    internal partial struct errSinkNotFound {}
    internal partial struct float32s {}
    internal partial struct float64s {}
    internal partial struct int16s {}
    internal partial struct int32s {}
    internal partial struct int64s {}
    internal partial struct int8s {}
    internal partial struct ints {}
    internal partial struct invalidPair {}
    internal partial struct invalidPairs {}
    internal partial struct loggerWriter {}
    internal partial struct nopCloserSink {}
    [GoTypeArgs("T", "*T")] internal partial struct objectValues<T> {}
    internal partial struct objects<T> {}
    [GoLocalName("errorResponse")] internal partial struct serveHTTP_errorResponse {}
    [GoLocalName("payload")] internal partial struct serveHTTP_payload {}
    internal partial struct sinkRegistry {}
    internal partial struct stringArray {}
    [GoTypeArgs("T")] internal partial struct stringers<T, TΔStringer> {}
    internal partial struct times {}
    internal partial struct uint16s {}
    internal partial struct uint32s {}
    internal partial struct uint64s {}
    internal partial struct uint8s {}
    internal partial struct uintptrs {}
    internal partial struct uints {}
    public partial interface ObjectMarshalerPtr<T> {}
    public partial interface Option {}
    public partial interface Sink {}
    public partial struct AtomicLevel {}
    public partial struct Config {}
    public partial struct Logger {}
    public partial struct SamplingConfig {}
    public partial struct SugaredLogger {}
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸmultierr() => builtin.initPackage(typeof(global::go.go.uber.org.multierr_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternal() => builtin.initPackage(typeof(global::go.go.uber.org.zap.internal_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸbufferpool() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.bufferpool_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸpool() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.pool_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸstacktrace() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.stacktrace_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸzapcore() => builtin.initPackage(typeof(global::go.go.uber.org.zap.zapcore_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(global::go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ObjectMarshalerPtrΔshape<TΔself, T> { static abstract error MarshalLogObject(TΔself self, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder p0); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public interface zapcoreꓸObjectMarshalerΔshape<T> { static abstract error MarshalLogObject(T self, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder p0); }
    public readonly partial struct ObjectMarshalerPtrΔshapeDyn<TΔself, T> : ObjectMarshalerPtrΔshape<TΔself, T> { static global::System.Func<TΔself, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder, error> ᴛMarshalLogObject; public static error MarshalLogObject(TΔself self, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛMarshalLogObject, typeof(TΔself), "MarshalLogObject")(self, p0); }
    public readonly partial struct ObjectMarshalerPtrΔshapeOf<TΔself, T> : ObjectMarshalerPtrΔshape<TΔself, T> where TΔself : ObjectMarshalerPtr<T> { public static error MarshalLogObject(TΔself self, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder p0) => self.MarshalLogObject(p0); }
    public readonly partial struct fmtꓸStringerΔshapeDyn<T> : fmtꓸStringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct zapcoreꓸObjectMarshalerΔshapeDyn<T> : zapcoreꓸObjectMarshalerΔshape<T> { static global::System.Func<T, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder, error> ᴛMarshalLogObject; public static error MarshalLogObject(T self, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛMarshalLogObject, typeof(T), "MarshalLogObject")(self, p0); }
    public readonly partial struct zapcoreꓸObjectMarshalerΔshapeOf<T> : zapcoreꓸObjectMarshalerΔshape<T> where T : global::go.go.uber.org.zap.zapcore_package.ObjectMarshaler { public static error MarshalLogObject(T self, global::go.go.uber.org.zap.zapcore_package.ObjectEncoder p0) => self.MarshalLogObject(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(zap_package.AtomicLevel)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛAtomicLevel;
[GoMethodHost(typeof(zap_package.Config)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛConfig;
[GoMethodHost(typeof(zap_package.LevelEnablerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛLevelEnablerFunc;
[GoMethodHost(typeof(zap_package.Logger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛLogger;
[GoMethodHost(typeof(zap_package.SugaredLogger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛSugaredLogger;
[GoMethodHost(typeof(zap_package.anyFieldC<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛanyFieldC;
[GoMethodHost(typeof(zap_package.bools)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛbools;
[GoMethodHost(typeof(zap_package.byteStringsArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛbyteStringsArray;
[GoMethodHost(typeof(zap_package.complex128s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛcomplex128s;
[GoMethodHost(typeof(zap_package.complex64s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛcomplex64s;
[GoMethodHost(typeof(zap_package.dictObject)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛdictObject;
[GoMethodHost(typeof(zap_package.durations)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛdurations;
[GoMethodHost(typeof(zap_package.errArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛerrArray;
[GoMethodHost(typeof(zap_package.errArrayElem)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛerrArrayElem;
[GoMethodHost(typeof(zap_package.errSinkNotFound)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛerrSinkNotFound;
[GoMethodHost(typeof(zap_package.float32s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛfloat32s;
[GoMethodHost(typeof(zap_package.float64s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛfloat64s;
[GoMethodHost(typeof(zap_package.int16s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛint16s;
[GoMethodHost(typeof(zap_package.int32s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛint32s;
[GoMethodHost(typeof(zap_package.int64s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛint64s;
[GoMethodHost(typeof(zap_package.int8s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛint8s;
[GoMethodHost(typeof(zap_package.ints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛints;
[GoMethodHost(typeof(zap_package.invalidPair)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛinvalidPair;
[GoMethodHost(typeof(zap_package.invalidPairs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛinvalidPairs;
[GoMethodHost(typeof(zap_package.loggerWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛloggerWriter;
[GoMethodHost(typeof(zap_package.nopCloserSink)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛnopCloserSink;
[GoMethodHost(typeof(zap_package.objectValues<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛobjectValues;
[GoMethodHost(typeof(zap_package.objects<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛobjects;
[GoMethodHost(typeof(zap_package.optionFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛoptionFunc;
[GoMethodHost(typeof(zap_package.sinkRegistry)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛsinkRegistry;
[GoMethodHost(typeof(zap_package.stringArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛstringArray;
[GoMethodHost(typeof(zap_package.stringers<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛstringers;
[GoMethodHost(typeof(zap_package.times)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛtimes;
[GoMethodHost(typeof(zap_package.uint16s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛuint16s;
[GoMethodHost(typeof(zap_package.uint32s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛuint32s;
[GoMethodHost(typeof(zap_package.uint64s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛuint64s;
[GoMethodHost(typeof(zap_package.uint8s)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛuint8s;
[GoMethodHost(typeof(zap_package.uintptrs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛuintptrs;
[GoMethodHost(typeof(zap_package.uints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapᴛuints;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class zapᴛAtomicLevel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ServeHTTP(this AtomicLevel lvl, http.ResponseWriter w, ж<http.Request> Ꮡr) => zap_package.ServeHTTP⁔(lvl, w, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error serveHTTP(this AtomicLevel lvl, http.ResponseWriter w, ж<http.Request> Ꮡr) => zap_package.serveHTTP⁔(lvl, w, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Enabled(this AtomicLevel lvl, zapcore.Level l) => zap_package.Enabled⁔(lvl, l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static zapcore.Level Level(this AtomicLevel lvl) => zap_package.Level⁔(lvl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLevel(this AtomicLevel lvl, zapcore.Level l) => zap_package.SetLevel⁔(lvl, l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this AtomicLevel lvl) => zap_package.String⁔(lvl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<AtomicLevel> Ꮡlvl, slice<byte> text) => zap_package.UnmarshalText⁔(Ꮡlvl, text);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> text, error err) MarshalText(this AtomicLevel lvl) => zap_package.MarshalText⁔(lvl);
}
partial class zapᴛConfig {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Logger>, error) Build(this Config cfg, params ꓸꓸꓸOption optsʗp) => zap_package.Build⁔(cfg, optsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Option> buildOptions(this Config cfg, zapcore.WriteSyncer errSink) => zap_package.buildOptions⁔(cfg, errSink);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (zapcore.WriteSyncer, zapcore.WriteSyncer, error) openSinks(this Config cfg) => zap_package.openSinks⁔(cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (zapcore.Encoder, error) buildEncoder(this Config cfg) => zap_package.buildEncoder⁔(cfg);
}
partial class zapᴛLevelEnablerFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Enabled(this LevelEnablerFunc f, zapcore.Level lvl) => zap_package.Enabled⁔(f, lvl);
}
partial class zapᴛLogger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<SugaredLogger> Sugar(this ref Logger log) => zap_package.Sugar⁔(ref log);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Logger> Named(this ж<Logger> Ꮡlog, @string s) => zap_package.Named⁔(Ꮡlog, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Logger> WithOptions(this ref Logger log, params ꓸꓸꓸOption optsʗp) => zap_package.WithOptions⁔(ref log, optsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Logger> With(this ж<Logger> Ꮡlog, params ꓸꓸꓸField fieldsʗp) => zap_package.With⁔(Ꮡlog, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Logger> WithLazy(this ж<Logger> Ꮡlog, params ꓸꓸꓸField fieldsʗp) => zap_package.WithLazy⁔(Ꮡlog, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static zapcore.Level Level(this ref Logger log) => zap_package.Level⁔(ref log);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<zapcore.CheckedEntry> Check(this ж<Logger> Ꮡlog, zapcore.Level lvl, @string msg) => zap_package.Check⁔(Ꮡlog, lvl, msg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Log(this ж<Logger> Ꮡlog, zapcore.Level lvl, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Log⁔(Ꮡlog, lvl, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Debug(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Debug⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Info(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Info⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warn(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Warn⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Error(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Error⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DPanic(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.DPanic⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panic(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Panic⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatal(this ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) => zap_package.Fatal⁔(Ꮡlog, msg, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Sync(this ref Logger log) => zap_package.Sync⁔(ref log);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static zapcore.Core Core(this ref Logger log) => zap_package.Core⁔(ref log);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Logger log) => zap_package.Name⁔(ref log);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Logger> clone(this ref Logger log) => zap_package.clone⁔(ref log);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<zapcore.CheckedEntry> check(this ж<Logger> Ꮡlog, zapcore.Level lvl, @string msg) => zap_package.check⁔(Ꮡlog, lvl, msg);
}
partial class zapᴛSugaredLogger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Logger> Desugar(this ref SugaredLogger s) => zap_package.Desugar⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<SugaredLogger> Named(this ref SugaredLogger s, @string name) => zap_package.Named⁔(ref s, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<SugaredLogger> WithOptions(this ref SugaredLogger s, params ꓸꓸꓸOption optsʗp) => zap_package.WithOptions⁔(ref s, optsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<SugaredLogger> With(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.With⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<SugaredLogger> WithLazy(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.WithLazy⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static zapcore.Level Level(this ref SugaredLogger s) => zap_package.Level⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Log(this ref SugaredLogger s, zapcore.Level lvl, params ꓸꓸꓸany argsʗp) => zap_package.Log⁔(ref s, lvl, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Debug(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Debug⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Info(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Info⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warn(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Warn⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Error(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Error⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DPanic(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.DPanic⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panic(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Panic⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatal(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Fatal⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Logf(this ref SugaredLogger s, zapcore.Level lvl, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Logf⁔(ref s, lvl, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Debugf(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Debugf⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Infof(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Infof⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warnf(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Warnf⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorf(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Errorf⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DPanicf(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.DPanicf⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panicf(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Panicf⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatalf(this ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) => zap_package.Fatalf⁔(ref s, template, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Logw(this ref SugaredLogger s, zapcore.Level lvl, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Logw⁔(ref s, lvl, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Debugw(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Debugw⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Infow(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Infow⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warnw(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Warnw⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorw(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Errorw⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DPanicw(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.DPanicw⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panicw(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Panicw⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatalw(this ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => zap_package.Fatalw⁔(ref s, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Logln(this ref SugaredLogger s, zapcore.Level lvl, params ꓸꓸꓸany argsʗp) => zap_package.Logln⁔(ref s, lvl, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Debugln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Debugln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Infoln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Infoln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warnln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Warnln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Errorln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DPanicln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.DPanicln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panicln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Panicln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatalln(this ref SugaredLogger s, params ꓸꓸꓸany argsʗp) => zap_package.Fatalln⁔(ref s, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Sync(this ref SugaredLogger s) => zap_package.Sync⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void log(this ref SugaredLogger s, zapcore.Level lvl, @string template, slice<any> fmtArgs, slice<any> context) => zap_package.log⁔(ref s, lvl, template, fmtArgs, context);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void logln(this ref SugaredLogger s, zapcore.Level lvl, slice<any> fmtArgs, slice<any> context) => zap_package.logln⁔(ref s, lvl, fmtArgs, context);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Field> sweetenFields(this ref SugaredLogger s, slice<any> args) => zap_package.sweetenFields⁔(ref s, args);
}
partial class zapᴛanyFieldC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Field Any<T>(this anyFieldC<T> f, @string key, any val) => zap_package.Any⁔<T>(f, key, val);
}
partial class zapᴛbools {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this bools bs, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(bs, arr);
}
partial class zapᴛbyteStringsArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this byteStringsArray bss, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(bss, arr);
}
partial class zapᴛcomplex128s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this complex128s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛcomplex64s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this complex64s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛdictObject {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogObject(this dictObject d, zapcore.ObjectEncoder enc) => zap_package.MarshalLogObject⁔(d, enc);
}
partial class zapᴛdurations {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this durations ds, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(ds, arr);
}
partial class zapᴛerrArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this errArray errs, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(errs, arr);
}
partial class zapᴛerrArrayElem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogObject(this ref errArrayElem e, zapcore.ObjectEncoder enc) => zap_package.MarshalLogObject⁔(ref e, enc);
}
partial class zapᴛerrSinkNotFound {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref errSinkNotFound e) => zap_package.Error⁔(ref e);
}
partial class zapᴛfloat32s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this float32s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛfloat64s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this float64s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛint16s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this int16s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛint32s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this int32s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛint64s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this int64s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛint8s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this int8s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛints {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this ints nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛinvalidPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogObject(this invalidPair p, zapcore.ObjectEncoder enc) => zap_package.MarshalLogObject⁔(p, enc);
}
partial class zapᴛinvalidPairs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this invalidPairs ps, zapcore.ArrayEncoder enc) => zap_package.MarshalLogArray⁔(ps, enc);
}
partial class zapᴛloggerWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref loggerWriter l, slice<byte> p) => zap_package.Write⁔(ref l, p);
}
partial class zapᴛnopCloserSink {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this nopCloserSink _) => zap_package.Close⁔(_);
}
partial class zapᴛobjectValues {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray<T>(this objectValues<T> os, zapcore.ArrayEncoder arr) /* where P : ObjectMarshalerPtr[T] (erased: P renders as ж<T>) */ => zap_package.MarshalLogArray⁔<T>(os, arr);
}
partial class zapᴛobjects {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray<T>(this objects<T> os, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔<T>(os, arr);
}
partial class zapᴛoptionFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this optionFunc f, ж<Logger> Ꮡlog) => zap_package.apply⁔(f, Ꮡlog);
}
partial class zapᴛsinkRegistry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error RegisterSink(this ж<sinkRegistry> Ꮡsr, @string scheme, Func<ж<url.URL>, (Sink, error)> factory) => zap_package.RegisterSink⁔(Ꮡsr, scheme, factory);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Sink, error) newSink(this ж<sinkRegistry> Ꮡsr, @string rawURL) => zap_package.newSink⁔(Ꮡsr, rawURL);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Sink, error) newFileSinkFromURL(this ref sinkRegistry sr, ж<url.URL> Ꮡu) => zap_package.newFileSinkFromURL⁔(ref sr, Ꮡu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Sink, error) newFileSinkFromPath(this ref sinkRegistry sr, @string path) => zap_package.newFileSinkFromPath⁔(ref sr, path);
}
partial class zapᴛstringArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this stringArray ss, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(ss, arr);
}
partial class zapᴛstringers {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray<T, TΔStringer>(this stringers<T, TΔStringer> os, zapcore.ArrayEncoder arr) where TΔStringer : struct, fmtꓸStringerΔshape<T> => zap_package.MarshalLogArray⁔<T, TΔStringer>(os, arr);
}
partial class zapᴛtimes {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this times ts, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(ts, arr);
}
partial class zapᴛuint16s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this uint16s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛuint32s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this uint32s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛuint64s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this uint64s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛuint8s {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this uint8s nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛuintptrs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this uintptrs nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
partial class zapᴛuints {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this uints nums, zapcore.ArrayEncoder arr) => zap_package.MarshalLogArray⁔(nums, arr);
}
// </MethodForwarders>
