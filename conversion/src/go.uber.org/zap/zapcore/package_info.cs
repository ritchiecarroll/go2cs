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
using buffer = go.go.uber.org.zap.buffer_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.go.uber.org.zap.zapcore_package;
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
[assembly: GoDynamicTypeLift("676f2e756265722e6f72672f7a61702f7a6170636f72652e617070656e6454696d65456e636f646572", "encodeTimeLayout_appendTimeEncoder")]
[assembly: GoDynamicTypeLift("696e746572666163657b417070656e6454696d654c61796f75742874696d652e54696d652c20737472696e67297d", "encodeTimeLayout_appendTimeEncoder")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<BufferedWriteSyncer, WriteSyncer>(Pointer = true)]
[assembly: GoImplement<CheckWriteAction, CheckWriteHook>(Pointer = true)]
[assembly: GoImplement<CheckWriteAction, CheckWriteHook>]
[assembly: GoImplement<Level, LevelEnabler>(Pointer = true)]
[assembly: GoImplement<Level, LevelEnabler>]
[assembly: GoImplement<MapObjectEncoder, ObjectEncoder>(Pointer = true)]
[assembly: GoImplement<consoleEncoder, ArrayEncoder>]
[assembly: GoImplement<consoleEncoder, Encoder>]
[assembly: GoImplement<errArray, ArrayMarshaler>]
[assembly: GoImplement<errArrayElem, ObjectMarshaler>(Pointer = true)]
[assembly: GoImplement<go.encoding.json_package.Encoder, ReflectedEncoder>(Pointer = true)]
[assembly: GoImplement<go.go.uber.org.zap.buffer_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<hooked, Core>(Pointer = true)]
[assembly: GoImplement<hooked, LevelEnabler>]
[assembly: GoImplement<hooked, leveledEnabler>(Pointer = true)]
[assembly: GoImplement<ioCore, Core>(Pointer = true)]
[assembly: GoImplement<ioCore, LevelEnabler>(Promoted = true)]
[assembly: GoImplement<ioCore, LevelEnabler>]
[assembly: GoImplement<ioCore, leveledEnabler>(Pointer = true)]
[assembly: GoImplement<jsonEncoder, ArrayEncoder>(Pointer = true)]
[assembly: GoImplement<jsonEncoder, Encoder>(Pointer = true)]
[assembly: GoImplement<jsonEncoder, ObjectEncoder>(Pointer = true)]
[assembly: GoImplement<jsonEncoder, PrimitiveArrayEncoder>(Pointer = true)]
[assembly: GoImplement<lazyWithCore, Core>(Pointer = true)]
[assembly: GoImplement<levelFilterCore, Core>(Pointer = true)]
[assembly: GoImplement<levelFilterCore, leveledEnabler>(Pointer = true)]
[assembly: GoImplement<lockedWriteSyncer, WriteSyncer>(Pointer = true)]
[assembly: GoImplement<multiCore, Core>]
[assembly: GoImplement<multiCore, leveledEnabler>]
[assembly: GoImplement<multiWriteSyncer, WriteSyncer>]
[assembly: GoImplement<nopCore, Core>]
[assembly: GoImplement<optionFunc, SamplerOption>]
[assembly: GoImplement<sampler, Core>(Pointer = true)]
[assembly: GoImplement<sampler, LevelEnabler>]
[assembly: GoImplement<sampler, leveledEnabler>(Pointer = true)]
[assembly: GoImplement<sliceArrayEncoder, ArrayEncoder>(Pointer = true)]
[assembly: GoImplement<sliceArrayEncoder, PrimitiveArrayEncoder>(Pointer = true)]
[assembly: GoImplement<systemClock, Clock>]
[assembly: GoImplement<writerWrapper, WriteSyncer>]
[assembly: GoImplement<writerWrapper, io_package.Writer>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(BufferedWriteSyncer))]
[assembly: GoFieldAccess(typeof(MapObjectEncoder))]
[assembly: GoFieldAccess(typeof(counter))]
[assembly: GoFieldAccess(typeof(errArrayElem))]
[assembly: GoFieldAccess(typeof(ioCore))]
[assembly: GoFieldAccess(typeof(jsonEncoder))]
[assembly: GoFieldAccess(typeof(lazyWithCore))]
[assembly: GoFieldAccess(typeof(sampler))]
[assembly: GoFieldAccess(typeof(sliceArrayEncoder))]
[assembly: GoFieldAccess(typeof(time_package.Ticker))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/buffered_write_syncer.go", "buffered_write_syncer.cs", "ADDgAaKCgqaCgqaCpoKCgoKCqqKClIKsgoK4qKKClIKCpqqilIK6tM60goKUgqaClJSCgqiCqpQ=", "192-208:1", "", "130=Invoke/1/1/16", "110:17")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/clock.go", "clock.cs", "ABo2AAoegqaC")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/console_encoder.go", "console_encoder.cs", "ACI+vIKmooIABh6ChJSmgqaCAAEQgoKUgpSClISmlIKClIKmgoKUlJaCgqiYgoKmgqaigpaCpoKCgqaCgoKClKKC", "134-139:1", "", "", "", "121:63,122:9")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/core.go", "core.cs", "AChkgoKCgoKWggAMHIKWgqaCgoKmooKUpoKCgpSSgoKUhpSmgqaC", "", "", "106=Clone/1/1/2")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/encoder.go", "encoder.cs", "ACdegqqCgoKkqoKqgoKCpK6ipLS0tLQABBaCgoKqgoKCqoLmgoqCpgACEIKuggACEIKqgoIAAxaipLS0tLS0tAAGGKKGgIKCtoKAgqSoggAFGIKqgqqCqoKsoqS0tLS0AAQWhKqEqqKktLQABBaCqqKktLQ=", "165-167:1;222-224:1")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/entry.go", "entry.cs", "AChGvoKCgqaCgpSqgoKUAA8kgqqCgpSCgoKCgoKqgoIAAR6CgpaCgpSEgoKCgoIAFnSilLS0ABI6goKCgoKElIKClKyygqaCisyUlJSCgqaCgpSCzKaCgpSsooKClIIAAhCCrKKCgpSCrKKCgpSC")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/error.go", "error.cs", "AB1ehoKIgoKmuIKUlKSChrYACCCCgoKmgoKCgqa2AAUSgoKCpoKmgqaigg==", "50-62:1", "", "", "", "31:47,32:9")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/field.go", "field.cs", "AEbkAYKUlLS0tLS0tLS0tLS0tLS0tLSClsa0tLS0tLS0tLS0tLaCvIKClIKmlKSkyIKCuIaCiIKCpriC", "217-229:1", "", "", "", "229:50,230:9")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/hook.go", "hook.cs", "ACg+ggABEKKC3IKmqIKUpoLchoKClA==", "", "", "68=With/1/1/1")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/increase_level.go", "increase_level.cs", "AB8+gp6CgoK4poKmgqaCpoKCpqaCpoI=")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/json_encoder.go", "json_encoder.cs", "AChKmKKClIKCgoKCggALNIKmooKCgqiCpu6igqaigqaCpoKCpoKCpoKCpoKCpqKCpoKCpoKCpoKCpoKCgpS4mIKClIKClIKmgoKClIKCpoKCgqaCgqaigqaCgqaigoKCgqamgoKCgoKCgoKmgoKmgoKCgqyChIKGhoKUgoKmooKClIa4goKmgoKClIKCpoKCgoKmgoKCgqaigoKUhriCgqaCgoKCgoKCgoKCgoKCgoKCgoKCgoKUgoKSpoKCgoKCgqaCgpSCgoKChqaClIKCgpiCpoKGpoKCgoKChqaCgqaCgpSCgqSCgoKUgpSCgqaCpoKClKaCgoKCgoKCuIKCgpSUpIKC6oKClLS0tN6CAAYSggAGFAAEIIKChoKGgqqClIKWhoKogpSCtIK0grSCtoKCtoK6", "", "", "84=Invoke/1/1/2")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/lazy_with.go", "lazy_with.cs", "ACFEgu6CgriigqaogpSCpoSmooKmooI=", "43-45:1")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/level.go", "level.cs", "ABw6AA5QgoKCAAg0goKmgoK4qIKUpKSkpKSkpMqGlKSkpKSkpKTMggACEqKClIKUpoKktLS0tLS0tKSogqiCqII=")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/level_strings.go", "level_strings.cs", "ABs0AAoWkpaCgqI=")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/marshaler.go", "marshaler.cs", "AB5OggAIJoI=")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/memory_encoder.go", "memory_encoder.cs", "AB9IgoLegoKCgqiCgoKolpaWlpaWlpaWlpaWlpaWlpaWlpaWgoKogoKCAAYSgoKCgqaCgoKCpoKCpoKCgoKCgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/reflected_encoder.go", "reflected_encoder.cs", "ACBIgoSC")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/sampler.go", "sampler.cs", "AChQgqaCgoKogpiCgoKUpoKCgoKmlIKGpgAJIoIABhIAARyCggADOqIABxCCpgAWGoIAASCCpoKmggAJFIKCpoKCgoKClJQ=", "122-124:1", "", "105=newCounters/1/1/3;152=With/1/1/1")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/tee.go", "tee.cs", "AB44ggABEKKUpKTIgoKClKaCgoKCpqaCgoKmpqKClKaCgoKUpoKCgpQ=")]
[assembly: GoPositionMap("go.uber.org/zap@/zapcore/write_syncer.go", "write_syncer.cs", "ACRQgpS0AAgWgoSUpqKCgoKmooKCgu6CzqKClK6CgoKCgoKCgoKmpoKCgpQ=")]
// </GoSourcePositionMaps>

namespace go.go.uber.org.zap;

using static global::go.go.uber.org.zap.zapcore_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using time = global::go.time_package;
using ꓸꓸꓸField = variadic<zapcore_package.Field>;

[GoPackage("zapcore", ImportPath = "go.uber.org/zap/zapcore")]
public static partial class zapcore_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("appendTimeEncoder")] internal partial interface encodeTimeLayout_appendTimeEncoder {}
    internal partial interface errorGroup {}
    internal partial interface leveledEnabler {}
    internal partial struct UnmarshalYAML_o {}
    internal partial struct consoleEncoder {}
    [GoBoxViews] internal partial struct counter {}
    internal partial struct counters {}
    internal partial struct errArray {}
    internal partial struct errArrayElem {}
    internal partial struct hooked {}
    internal partial struct ioCore {}
    [GoBoxViews] internal partial struct jsonEncoder {}
    [GoBoxViews] internal partial struct lazyWithCore {}
    internal partial struct levelFilterCore {}
    [GoBoxViews] internal partial struct lockedWriteSyncer {}
    internal partial struct multiCore {}
    internal partial struct multiWriteSyncer {}
    internal partial struct nopCore {}
    internal partial struct sliceArrayEncoder {}
    internal partial struct writerWrapper {}
    public partial interface ArrayEncoder {}
    public partial interface ArrayMarshaler {}
    public partial interface CheckWriteHook {}
    public partial interface Clock {}
    public partial interface Core {}
    public partial interface Encoder {}
    public partial interface LevelEnabler {}
    public partial interface ObjectEncoder {}
    public partial interface ObjectMarshaler {}
    public partial interface PrimitiveArrayEncoder {}
    public partial interface ReflectedEncoder {}
    public partial interface SamplerOption {}
    public partial interface WriteSyncer {}
    [GoBoxViews] public partial struct BufferedWriteSyncer {}
    public partial struct CheckWriteAction {}
    public partial struct CheckedEntry {}
    public partial struct EncoderConfig {}
    public partial struct Entry {}
    public partial struct EntryCaller {}
    public partial struct Field {}
    public partial struct FieldType {}
    public partial struct Level {}
    public partial struct MapObjectEncoder {}
    public partial struct SamplingDecision {}
    public partial struct sampler {}
    public partial struct systemClock {}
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸmultierr() => builtin.initPackage(typeof(global::go.go.uber.org.multierr_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸbuffer() => builtin.initPackage(typeof(global::go.go.uber.org.zap.buffer_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸbufferpool() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.bufferpool_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸcolor() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.color_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸexit() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.exit_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸpool() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.pool_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(global::go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(zapcore_package.ArrayMarshalerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛArrayMarshalerFunc;
[GoMethodHost(typeof(zapcore_package.BufferedWriteSyncer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛBufferedWriteSyncer;
[GoMethodHost(typeof(zapcore_package.CallerEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛCallerEncoder;
[GoMethodHost(typeof(zapcore_package.CheckWriteAction)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛCheckWriteAction;
[GoMethodHost(typeof(zapcore_package.CheckedEntry)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛCheckedEntry;
[GoMethodHost(typeof(zapcore_package.DurationEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛDurationEncoder;
[GoMethodHost(typeof(zapcore_package.EntryCaller)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛEntryCaller;
[GoMethodHost(typeof(zapcore_package.Field)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛField;
[GoMethodHost(typeof(zapcore_package.Level)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛLevel;
[GoMethodHost(typeof(zapcore_package.LevelEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛLevelEncoder;
[GoMethodHost(typeof(zapcore_package.MapObjectEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛMapObjectEncoder;
[GoMethodHost(typeof(zapcore_package.NameEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛNameEncoder;
[GoMethodHost(typeof(zapcore_package.ObjectMarshalerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛObjectMarshalerFunc;
[GoMethodHost(typeof(zapcore_package.TimeEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛTimeEncoder;
[GoMethodHost(typeof(zapcore_package.consoleEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛconsoleEncoder;
[GoMethodHost(typeof(zapcore_package.counter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛcounter;
[GoMethodHost(typeof(zapcore_package.counters)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛcounters;
[GoMethodHost(typeof(zapcore_package.errArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛerrArray;
[GoMethodHost(typeof(zapcore_package.errArrayElem)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛerrArrayElem;
[GoMethodHost(typeof(zapcore_package.hooked)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛhooked;
[GoMethodHost(typeof(zapcore_package.ioCore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛioCore;
[GoMethodHost(typeof(zapcore_package.jsonEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛjsonEncoder;
[GoMethodHost(typeof(zapcore_package.lazyWithCore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛlazyWithCore;
[GoMethodHost(typeof(zapcore_package.levelFilterCore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛlevelFilterCore;
[GoMethodHost(typeof(zapcore_package.lockedWriteSyncer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛlockedWriteSyncer;
[GoMethodHost(typeof(zapcore_package.multiCore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛmultiCore;
[GoMethodHost(typeof(zapcore_package.multiWriteSyncer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛmultiWriteSyncer;
[GoMethodHost(typeof(zapcore_package.nopCore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛnopCore;
[GoMethodHost(typeof(zapcore_package.optionFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛoptionFunc;
[GoMethodHost(typeof(zapcore_package.sampler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛsampler;
[GoMethodHost(typeof(zapcore_package.sliceArrayEncoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛsliceArrayEncoder;
[GoMethodHost(typeof(zapcore_package.systemClock)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛsystemClock;
[GoMethodHost(typeof(zapcore_package.writerWrapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapcoreᴛwriterWrapper;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class zapcoreᴛArrayMarshalerFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarshalLogArray(this ArrayMarshalerFunc f, ArrayEncoder enc) => zapcore_package.MarshalLogArray⁔(f, enc);
}
partial class zapcoreᴛBufferedWriteSyncer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void initialize(this ж<BufferedWriteSyncer> Ꮡs) => zapcore_package.initialize⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Write(this ж<BufferedWriteSyncer> Ꮡs, slice<byte> bs) => zapcore_package.Write⁔(Ꮡs, bs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Sync(this ж<BufferedWriteSyncer> Ꮡs) => zapcore_package.Sync⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void flushLoop(this ж<BufferedWriteSyncer> Ꮡs) => zapcore_package.flushLoop⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Stop(this ж<BufferedWriteSyncer> Ꮡs) => zapcore_package.Stop⁔(Ꮡs);
}
partial class zapcoreᴛCallerEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<CallerEncoder> Ꮡe, slice<byte> text) => zapcore_package.UnmarshalText⁔(Ꮡe, text);
}
partial class zapcoreᴛCheckWriteAction {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void OnWrite(this CheckWriteAction a, ж<CheckedEntry> Ꮡce, slice<Field> _) => zapcore_package.OnWrite⁔(a, Ꮡce, _);
}
partial class zapcoreᴛCheckedEntry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void reset(this ref CheckedEntry ce) => zapcore_package.reset⁔(ref ce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Write(this ж<CheckedEntry> Ꮡce, params ꓸꓸꓸField fieldsʗp) => zapcore_package.Write⁔(Ꮡce, fieldsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<CheckedEntry> AddCore(this ж<CheckedEntry> Ꮡce, Entry ent, Core core) => zapcore_package.AddCore⁔(Ꮡce, ent, core);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<CheckedEntry> Should(this ж<CheckedEntry> Ꮡce, Entry ent, CheckWriteAction should) => zapcore_package.Should⁔(Ꮡce, ent, should);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<CheckedEntry> Before(this ж<CheckedEntry> Ꮡce, Entry ent, CheckPreWriteHook hook) => zapcore_package.Before⁔(Ꮡce, ent, hook);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<CheckedEntry> After(this ж<CheckedEntry> Ꮡce, Entry ent, CheckWriteHook hook) => zapcore_package.After⁔(Ꮡce, ent, hook);
}
partial class zapcoreᴛDurationEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<DurationEncoder> Ꮡe, slice<byte> text) => zapcore_package.UnmarshalText⁔(Ꮡe, text);
}
partial class zapcoreᴛEntryCaller {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this EntryCaller ec) => zapcore_package.String⁔(ec);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string FullPath(this EntryCaller ec) => zapcore_package.FullPath⁔(ec);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string TrimmedPath(this EntryCaller ec) => zapcore_package.TrimmedPath⁔(ec);
}
partial class zapcoreᴛField {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddTo(this Field f, ObjectEncoder enc) => zapcore_package.AddTo⁔(f, enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this Field f, Field other) => zapcore_package.ΔEquals⁔(f, other);
}
partial class zapcoreᴛLevel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Level l) => zapcore_package.String⁔(l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string CapitalString(this Level l) => zapcore_package.CapitalString⁔(l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this Level l) => zapcore_package.MarshalText⁔(l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<Level> Ꮡl, slice<byte> text) => zapcore_package.UnmarshalText⁔(Ꮡl, text);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool unmarshalText(this ref Level l, slice<byte> text) => zapcore_package.unmarshalText⁔(ref l, text);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Set(this ж<Level> Ꮡl, @string s) => zapcore_package.Set⁔(Ꮡl, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Get(this ref Level l) => zapcore_package.Get⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Enabled(this Level l, Level lvl) => zapcore_package.Enabled⁔(l, lvl);
}
partial class zapcoreᴛLevelEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<LevelEncoder> Ꮡe, slice<byte> text) => zapcore_package.UnmarshalText⁔(Ꮡe, text);
}
partial class zapcoreᴛMapObjectEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error AddArray(this ref MapObjectEncoder m, @string key, ArrayMarshaler v) => zapcore_package.AddArray⁔(ref m, key, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error AddObject(this ref MapObjectEncoder m, @string k, ObjectMarshaler v) => zapcore_package.AddObject⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddBinary(this ref MapObjectEncoder m, @string k, slice<byte> v) => zapcore_package.AddBinary⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddByteString(this ref MapObjectEncoder m, @string k, slice<byte> v) => zapcore_package.AddByteString⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddBool(this ref MapObjectEncoder m, @string k, bool v) => zapcore_package.AddBool⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddDuration(this MapObjectEncoder m, @string k, time.Duration v) => zapcore_package.AddDuration⁔(m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddComplex128(this ref MapObjectEncoder m, @string k, complex128 v) => zapcore_package.AddComplex128⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddComplex64(this ref MapObjectEncoder m, @string k, complex64 v) => zapcore_package.AddComplex64⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddFloat64(this ref MapObjectEncoder m, @string k, float64 v) => zapcore_package.AddFloat64⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddFloat32(this ref MapObjectEncoder m, @string k, float32 v) => zapcore_package.AddFloat32⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddInt(this ref MapObjectEncoder m, @string k, nint v) => zapcore_package.AddInt⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddInt64(this ref MapObjectEncoder m, @string k, int64 v) => zapcore_package.AddInt64⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddInt32(this ref MapObjectEncoder m, @string k, int32 v) => zapcore_package.AddInt32⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddInt16(this ref MapObjectEncoder m, @string k, int16 v) => zapcore_package.AddInt16⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddInt8(this ref MapObjectEncoder m, @string k, int8 v) => zapcore_package.AddInt8⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddString(this ref MapObjectEncoder m, @string k, @string v) => zapcore_package.AddString⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddTime(this MapObjectEncoder m, @string k, time.Time v) => zapcore_package.AddTime⁔(m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddUint(this ref MapObjectEncoder m, @string k, nuint v) => zapcore_package.AddUint⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddUint64(this ref MapObjectEncoder m, @string k, uint64 v) => zapcore_package.AddUint64⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddUint32(this ref MapObjectEncoder m, @string k, uint32 v) => zapcore_package.AddUint32⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddUint16(this ref MapObjectEncoder m, @string k, uint16 v) => zapcore_package.AddUint16⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddUint8(this ref MapObjectEncoder m, @string k, uint8 v) => zapcore_package.AddUint8⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddUintptr(this ref MapObjectEncoder m, @string k, uintptr v) => zapcore_package.AddUintptr⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error AddReflected(this ref MapObjectEncoder m, @string k, any v) => zapcore_package.AddReflected⁔(ref m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void OpenNamespace(this ref MapObjectEncoder m, @string k) => zapcore_package.OpenNamespace⁔(ref m, k);
}
partial class zapcoreᴛNameEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<NameEncoder> Ꮡe, slice<byte> text) => zapcore_package.UnmarshalText⁔(Ꮡe, text);
}
partial class zapcoreᴛObjectMarshalerFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarshalLogObject(this ObjectMarshalerFunc f, ObjectEncoder enc) => zapcore_package.MarshalLogObject⁔(f, enc);
}
partial class zapcoreᴛTimeEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<TimeEncoder> Ꮡe, slice<byte> text) => zapcore_package.UnmarshalText⁔(Ꮡe, text);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalYAML(this ж<TimeEncoder> Ꮡe, Func<any, error> unmarshal) => zapcore_package.UnmarshalYAML⁔(Ꮡe, unmarshal);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalJSON(this ж<TimeEncoder> Ꮡe, slice<byte> data) => zapcore_package.UnmarshalJSON⁔(Ꮡe, data);
}
partial class zapcoreᴛconsoleEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Encoder Clone(this consoleEncoder c) => zapcore_package.Clone⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<buffer.Buffer>, error) EncodeEntry(this consoleEncoder c, Entry ent, slice<Field> fields) => zapcore_package.EncodeEntry⁔(c, ent, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeContext(this consoleEncoder c, ж<buffer.Buffer> Ꮡline, slice<Field> extra) => zapcore_package.writeContext⁔(c, Ꮡline, extra);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addSeparatorIfNecessary(this consoleEncoder c, ж<buffer.Buffer> Ꮡline) => zapcore_package.addSeparatorIfNecessary⁔(c, Ꮡline);
}
partial class zapcoreᴛcounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 IncCheckReset(this ж<counter> Ꮡc, time.Time t, time.Duration tick) => zapcore_package.IncCheckReset⁔(Ꮡc, t, tick);
}
partial class zapcoreᴛcounters {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<counter> get(this ref counters cs, Level lvl, @string key) => zapcore_package.get⁔(ref cs, lvl, key);
}
partial class zapcoreᴛerrArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this errArray errs, ArrayEncoder arr) => zapcore_package.MarshalLogArray⁔(errs, arr);
}
partial class zapcoreᴛerrArrayElem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogArray(this ж<errArrayElem> Ꮡe, ArrayEncoder arr) => zapcore_package.MarshalLogArray⁔(Ꮡe, arr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalLogObject(this ref errArrayElem e, ObjectEncoder enc) => zapcore_package.MarshalLogObject⁔(ref e, enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Free(this ж<errArrayElem> Ꮡe) => zapcore_package.Free⁔(Ꮡe);
}
partial class zapcoreᴛhooked {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this hooked recvᴛ, Level arg1ᴛ) => zapcore_package.Enabled⁔(recvᴛ, arg1ᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this hooked recvᴛ) => zapcore_package.Sync⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Level Level(this ref hooked h) => zapcore_package.Level⁔(ref h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<CheckedEntry> Check(this ж<hooked> Ꮡh, Entry ent, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(Ꮡh, ent, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Core With(this ref hooked h, slice<Field> fields) => zapcore_package.With⁔(ref h, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this ref hooked h, Entry ent, slice<Field> _) => zapcore_package.Write⁔(ref h, ent, _);
}
partial class zapcoreᴛioCore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Level Level(this ref ioCore c) => zapcore_package.Level⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Core With(this ref ioCore c, slice<Field> fields) => zapcore_package.With⁔(ref c, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<CheckedEntry> Check(this ж<ioCore> Ꮡc, Entry ent, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(Ꮡc, ent, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this ref ioCore c, Entry ent, slice<Field> fields) => zapcore_package.Write⁔(ref c, ent, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this ref ioCore c) => zapcore_package.Sync⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<ioCore> clone(this ref ioCore c) => zapcore_package.clone⁔(ref c);
}
partial class zapcoreᴛjsonEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AddArray(this ж<jsonEncoder> Ꮡenc, @string key, ArrayMarshaler arr) => zapcore_package.AddArray⁔(Ꮡenc, key, arr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AddObject(this ж<jsonEncoder> Ꮡenc, @string key, ObjectMarshaler obj) => zapcore_package.AddObject⁔(Ꮡenc, key, obj);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddBinary(this ref jsonEncoder enc, @string key, slice<byte> val) => zapcore_package.AddBinary⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddByteString(this ref jsonEncoder enc, @string key, slice<byte> val) => zapcore_package.AddByteString⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddBool(this ref jsonEncoder enc, @string key, bool val) => zapcore_package.AddBool⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddComplex128(this ref jsonEncoder enc, @string key, complex128 val) => zapcore_package.AddComplex128⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddComplex64(this ref jsonEncoder enc, @string key, complex64 val) => zapcore_package.AddComplex64⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddDuration(this ж<jsonEncoder> Ꮡenc, @string key, time.Duration val) => zapcore_package.AddDuration⁔(Ꮡenc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddFloat64(this ref jsonEncoder enc, @string key, float64 val) => zapcore_package.AddFloat64⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddFloat32(this ref jsonEncoder enc, @string key, float32 val) => zapcore_package.AddFloat32⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddInt64(this ref jsonEncoder enc, @string key, int64 val) => zapcore_package.AddInt64⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void resetReflectBuf(this ref jsonEncoder enc) => zapcore_package.resetReflectBuf⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) encodeReflected(this ref jsonEncoder enc, any obj) => zapcore_package.encodeReflected⁔(ref enc, obj);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AddReflected(this ref jsonEncoder enc, @string key, any obj) => zapcore_package.AddReflected⁔(ref enc, key, obj);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void OpenNamespace(this ref jsonEncoder enc, @string key) => zapcore_package.OpenNamespace⁔(ref enc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddString(this ref jsonEncoder enc, @string key, @string val) => zapcore_package.AddString⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddTime(this ж<jsonEncoder> Ꮡenc, @string key, time.Time val) => zapcore_package.AddTime⁔(Ꮡenc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddUint64(this ref jsonEncoder enc, @string key, uint64 val) => zapcore_package.AddUint64⁔(ref enc, key, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AppendArray(this ж<jsonEncoder> Ꮡenc, ArrayMarshaler arr) => zapcore_package.AppendArray⁔(Ꮡenc, arr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AppendObject(this ж<jsonEncoder> Ꮡenc, ObjectMarshaler obj) => zapcore_package.AppendObject⁔(Ꮡenc, obj);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendBool(this ref jsonEncoder enc, bool val) => zapcore_package.AppendBool⁔(ref enc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendByteString(this ref jsonEncoder enc, slice<byte> val) => zapcore_package.AppendByteString⁔(ref enc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void appendComplex(this ref jsonEncoder enc, complex128 val, nint precision) => zapcore_package.appendComplex⁔(ref enc, val, precision);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendDuration(this ж<jsonEncoder> Ꮡenc, time.Duration val) => zapcore_package.AppendDuration⁔(Ꮡenc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt64(this ref jsonEncoder enc, int64 val) => zapcore_package.AppendInt64⁔(ref enc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AppendReflected(this ref jsonEncoder enc, any val) => zapcore_package.AppendReflected⁔(ref enc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendString(this ref jsonEncoder enc, @string val) => zapcore_package.AppendString⁔(ref enc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendTimeLayout(this ref jsonEncoder enc, time.Time timeΔ1, @string layout) => zapcore_package.AppendTimeLayout⁔(ref enc, timeΔ1, layout);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendTime(this ж<jsonEncoder> Ꮡenc, time.Time val) => zapcore_package.AppendTime⁔(Ꮡenc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint64(this ref jsonEncoder enc, uint64 val) => zapcore_package.AppendUint64⁔(ref enc, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddInt(this ref jsonEncoder enc, @string k, nint v) => zapcore_package.AddInt⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddInt32(this ref jsonEncoder enc, @string k, int32 v) => zapcore_package.AddInt32⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddInt16(this ref jsonEncoder enc, @string k, int16 v) => zapcore_package.AddInt16⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddInt8(this ref jsonEncoder enc, @string k, int8 v) => zapcore_package.AddInt8⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddUint(this ref jsonEncoder enc, @string k, nuint v) => zapcore_package.AddUint⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddUint32(this ref jsonEncoder enc, @string k, uint32 v) => zapcore_package.AddUint32⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddUint16(this ref jsonEncoder enc, @string k, uint16 v) => zapcore_package.AddUint16⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddUint8(this ref jsonEncoder enc, @string k, uint8 v) => zapcore_package.AddUint8⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddUintptr(this ref jsonEncoder enc, @string k, uintptr v) => zapcore_package.AddUintptr⁔(ref enc, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendComplex64(this ref jsonEncoder enc, complex64 v) => zapcore_package.AppendComplex64⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendComplex128(this ref jsonEncoder enc, complex128 v) => zapcore_package.AppendComplex128⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendFloat64(this ref jsonEncoder enc, float64 v) => zapcore_package.AppendFloat64⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendFloat32(this ref jsonEncoder enc, float32 v) => zapcore_package.AppendFloat32⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt(this ref jsonEncoder enc, nint v) => zapcore_package.AppendInt⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt32(this ref jsonEncoder enc, int32 v) => zapcore_package.AppendInt32⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt16(this ref jsonEncoder enc, int16 v) => zapcore_package.AppendInt16⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt8(this ref jsonEncoder enc, int8 v) => zapcore_package.AppendInt8⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint(this ref jsonEncoder enc, nuint v) => zapcore_package.AppendUint⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint32(this ref jsonEncoder enc, uint32 v) => zapcore_package.AppendUint32⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint16(this ref jsonEncoder enc, uint16 v) => zapcore_package.AppendUint16⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint8(this ref jsonEncoder enc, uint8 v) => zapcore_package.AppendUint8⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUintptr(this ref jsonEncoder enc, uintptr v) => zapcore_package.AppendUintptr⁔(ref enc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Encoder Clone(this ref jsonEncoder enc) => zapcore_package.Clone⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<jsonEncoder> clone(this ref jsonEncoder enc) => zapcore_package.clone⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<buffer.Buffer>, error) EncodeEntry(this ref jsonEncoder enc, Entry ent, slice<Field> fields) => zapcore_package.EncodeEntry⁔(ref enc, ent, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void truncate(this ref jsonEncoder enc) => zapcore_package.truncate⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void closeOpenNamespaces(this ref jsonEncoder enc) => zapcore_package.closeOpenNamespaces⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addKey(this ref jsonEncoder enc, @string key) => zapcore_package.addKey⁔(ref enc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addElementSeparator(this ref jsonEncoder enc) => zapcore_package.addElementSeparator⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void appendFloat(this ref jsonEncoder enc, float64 val, nint bitSize) => zapcore_package.appendFloat⁔(ref enc, val, bitSize);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void safeAddString(this ref jsonEncoder enc, @string s) => zapcore_package.safeAddString⁔(ref enc, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void safeAddByteString(this ref jsonEncoder enc, slice<byte> s) => zapcore_package.safeAddByteString⁔(ref enc, s);
}
partial class zapcoreᴛlazyWithCore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void initOnce(this ж<lazyWithCore> Ꮡd) => zapcore_package.initOnce⁔(Ꮡd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Core With(this ж<lazyWithCore> Ꮡd, slice<Field> fields) => zapcore_package.With⁔(Ꮡd, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<CheckedEntry> Check(this ж<lazyWithCore> Ꮡd, Entry e, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(Ꮡd, e, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this ref lazyWithCore d, Level level) => zapcore_package.Enabled⁔(ref d, level);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this ж<lazyWithCore> Ꮡd, Entry e, slice<Field> fields) => zapcore_package.Write⁔(Ꮡd, e, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this ж<lazyWithCore> Ꮡd) => zapcore_package.Sync⁔(Ꮡd);
}
partial class zapcoreᴛlevelFilterCore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this ref levelFilterCore c, Level lvl) => zapcore_package.Enabled⁔(ref c, lvl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Level Level(this ref levelFilterCore c) => zapcore_package.Level⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Core With(this ref levelFilterCore c, slice<Field> fields) => zapcore_package.With⁔(ref c, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<CheckedEntry> Check(this ref levelFilterCore c, Entry ent, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(ref c, ent, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this ref levelFilterCore c, Entry ent, slice<Field> fields) => zapcore_package.Write⁔(ref c, ent, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this ref levelFilterCore c) => zapcore_package.Sync⁔(ref c);
}
partial class zapcoreᴛlockedWriteSyncer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ж<lockedWriteSyncer> Ꮡs, slice<byte> bs) => zapcore_package.Write⁔(Ꮡs, bs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this ж<lockedWriteSyncer> Ꮡs) => zapcore_package.Sync⁔(Ꮡs);
}
partial class zapcoreᴛmultiCore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Core With(this multiCore mc, slice<Field> fields) => zapcore_package.With⁔(mc, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Level Level(this multiCore mc) => zapcore_package.Level⁔(mc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this multiCore mc, Level lvl) => zapcore_package.Enabled⁔(mc, lvl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<CheckedEntry> Check(this multiCore mc, Entry ent, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(mc, ent, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this multiCore mc, Entry ent, slice<Field> fields) => zapcore_package.Write⁔(mc, ent, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this multiCore mc) => zapcore_package.Sync⁔(mc);
}
partial class zapcoreᴛmultiWriteSyncer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this multiWriteSyncer ws, slice<byte> p) => zapcore_package.Write⁔(ws, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this multiWriteSyncer ws) => zapcore_package.Sync⁔(ws);
}
partial class zapcoreᴛnopCore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this nopCore _Δp0, Level _Δp1) => zapcore_package.Enabled⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Core With(this nopCore n, slice<Field> _) => zapcore_package.With⁔(n, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<CheckedEntry> Check(this nopCore _Δp0, Entry _Δp1, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(_Δp0, _Δp1, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this nopCore _Δp0, Entry _Δp1, slice<Field> _Δp2) => zapcore_package.Write⁔(_Δp0, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this nopCore _) => zapcore_package.Sync⁔(_);
}
partial class zapcoreᴛoptionFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this optionFunc f, ж<sampler> Ꮡs) => zapcore_package.apply⁔(f, Ꮡs);
}
partial class zapcoreᴛsampler {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this sampler recvᴛ, Level arg1ᴛ) => zapcore_package.Enabled⁔(recvᴛ, arg1ᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this sampler recvᴛ) => zapcore_package.Sync⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this sampler recvᴛ, Entry arg1ᴛ, slice<Field> arg2ᴛ) => zapcore_package.Write⁔(recvᴛ, arg1ᴛ, arg2ᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Level Level(this ref sampler s) => zapcore_package.Level⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Core With(this ref sampler s, slice<Field> fields) => zapcore_package.With⁔(ref s, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<CheckedEntry> Check(this ref sampler s, Entry ent, ж<CheckedEntry> Ꮡce) => zapcore_package.Check⁔(ref s, ent, Ꮡce);
}
partial class zapcoreᴛsliceArrayEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AppendArray(this ref sliceArrayEncoder s, ArrayMarshaler v) => zapcore_package.AppendArray⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AppendObject(this ref sliceArrayEncoder s, ObjectMarshaler v) => zapcore_package.AppendObject⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error AppendReflected(this ref sliceArrayEncoder s, any v) => zapcore_package.AppendReflected⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendBool(this ref sliceArrayEncoder s, bool v) => zapcore_package.AppendBool⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendByteString(this ref sliceArrayEncoder s, slice<byte> v) => zapcore_package.AppendByteString⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendComplex128(this ref sliceArrayEncoder s, complex128 v) => zapcore_package.AppendComplex128⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendComplex64(this ref sliceArrayEncoder s, complex64 v) => zapcore_package.AppendComplex64⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendDuration(this ref sliceArrayEncoder s, time.Duration v) => zapcore_package.AppendDuration⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendFloat64(this ref sliceArrayEncoder s, float64 v) => zapcore_package.AppendFloat64⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendFloat32(this ref sliceArrayEncoder s, float32 v) => zapcore_package.AppendFloat32⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt(this ref sliceArrayEncoder s, nint v) => zapcore_package.AppendInt⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt64(this ref sliceArrayEncoder s, int64 v) => zapcore_package.AppendInt64⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt32(this ref sliceArrayEncoder s, int32 v) => zapcore_package.AppendInt32⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt16(this ref sliceArrayEncoder s, int16 v) => zapcore_package.AppendInt16⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendInt8(this ref sliceArrayEncoder s, int8 v) => zapcore_package.AppendInt8⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendString(this ref sliceArrayEncoder s, @string v) => zapcore_package.AppendString⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendTime(this ref sliceArrayEncoder s, time.Time v) => zapcore_package.AppendTime⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint(this ref sliceArrayEncoder s, nuint v) => zapcore_package.AppendUint⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint64(this ref sliceArrayEncoder s, uint64 v) => zapcore_package.AppendUint64⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint32(this ref sliceArrayEncoder s, uint32 v) => zapcore_package.AppendUint32⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint16(this ref sliceArrayEncoder s, uint16 v) => zapcore_package.AppendUint16⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUint8(this ref sliceArrayEncoder s, uint8 v) => zapcore_package.AppendUint8⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AppendUintptr(this ref sliceArrayEncoder s, uintptr v) => zapcore_package.AppendUintptr⁔(ref s, v);
}
partial class zapcoreᴛsystemClock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time Now(this systemClock _) => zapcore_package.Now⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Ticker> NewTicker(this systemClock _, time.Duration duration) => zapcore_package.NewTicker⁔(_, duration);
}
partial class zapcoreᴛwriterWrapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this writerWrapper w) => zapcore_package.Sync⁔(w);
}
// </MethodForwarders>
