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
using context = go.context_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.robfig.cron.v3.cron_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b5072696e746628737472696e672c202e2e2e696e746572666163657b7d297d", "PrintfLogger_l")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<ConstantDelaySchedule, Schedule>(Pointer = true)]
[assembly: GoImplement<ConstantDelaySchedule, Schedule>]
[assembly: GoImplement<Cron, Job>(Pointer = true)]
[assembly: GoImplement<FuncJob, Job>]
[assembly: GoImplement<Parser, ScheduleParser>(Pointer = true)]
[assembly: GoImplement<Parser, ScheduleParser>]
[assembly: GoImplement<SpecSchedule, Schedule>(Pointer = true)]
[assembly: GoImplement<byTime, sort_package.Interface>]
[assembly: GoImplement<log_package.Logger, PrintfLogger_l>(Pointer = true)]
[assembly: GoImplement<printfLogger, Logger>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cron))]
[assembly: GoFieldAccess(typeof(Entry))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/chain.go", "chain.cs", "ABEoogACEoKClKiChIKCgoKCgoKUpoKugoKCgoKCgoKUgryCgoKCkqSCtA==", "39-55:1;40-54:1.1;41-52:1.1.1;62-73:1;64-72:1.1;79-91:1;82-90:1.1", "", "", "", "33:97,34:17")]
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/constantdelay.go", "constantdelay.cs", "AAocgoKUzoI=", "", "", "15=Nanoseconds/1/1/1")]
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/cron.go", "cron.cs", "ADGWAbyCgoiClIKUAAIoogAMGoKUzJqCrKKCgpSqooKCguyClJSoooKCgoKClKiCqIKCgqaoooKCgpSUlqKCgoKUgoKWooKCgpSCgvqiloKCgqaElIKGlKaC5IKWgoKUgoKCyIKCgoK2graCgqaCgoK2zIKCgoKCqIKqooKCgoKUgpKClKiCgoKUpoKCgoKm", "310-313:1;331-334:1", "", "69=NewChain/1/1/2;112=Then/1/1/3")]
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/logger.go", "logger.cs", "AA0YlgAKGoKqggAIEKKCggAIDKKCzoKCgoKUgoKUlKiigqKClJQ=", "", "", "46=formatString/1/1/1;59=formatString/1/1/1")]
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/option.go", "option.cs", "AAkWgoK8gryCgryikrqCgg==", "12-14:1;27-29:1;35-37:1;42-44:1")]
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/parser.go", "parser.cs", "ABY6AAgSAAxCgoKClIKUgpSsgoKogoKCgoKClKiCgpSoloKCgqaCgpSCgqYAERCCpgAKIISCgoKUgoKUgqiCgoKmloKClKiClLS0yoKCgoKCgqa2AAIYgqyCgoKCgoKUlKyCAAUQgoKCgpSCgpSUtIKCxsiUtIKCqIKUgsamgpSClIKUgqaogoKCpqiCgoKUgqaogpaCqIKUqIKogpQACxYADBYADBYADRYADhiCgoKClKY=", "123-130:1;238-238:1", "", "325=all/1/1/6;337=all/1/2/5,all/2/2/6;350=all/1/2/4,all/2/2/5;363=all/1/3/4,all/2/3/5,all/3/3/6;377=all/1/4/3,all/2/4/4,all/3/4/5,all/4/4/6")]
[assembly: GoPositionMap("github.com/robfig/cron/v3@v3.0.1/spec.go", "spec.cs", "ABAsgoKCggAOHAAMJAACHIKCgpSCqJaWlIKCqoSChJSWggADEoKCgpSGgoKUuIK4goKClJSCuIKCgpSUgriCgoKUlIK4qoKYgpQ=")]
// </GoSourcePositionMaps>

namespace go.github.com.robfig.cron.v3;

using static go.github.com.robfig.cron.v3.cron_package;
using context = go.context_package;
using time = go.time_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("cron", ImportPath = "github.com/robfig/cron/v3")]
public static partial class cron_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct bounds {}
    internal partial struct byTime {}
    internal partial struct printfLogger {}
    public partial interface Job {}
    public partial interface Logger {}
    public partial interface PrintfLogger_l {}
    public partial interface Schedule {}
    public partial interface ScheduleParser {}
    public partial struct Chain {}
    public partial struct ConstantDelaySchedule {}
    [GoBoxViews] public partial struct Cron {}
    public partial struct Entry {}
    public partial struct EntryID {}
    public partial struct ParseOption {}
    public partial struct Parser {}
    public partial struct SpecSchedule {}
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
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸioutil() => builtin.initPackage(typeof(io.ioutil_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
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
[GoMethodHost(typeof(cron_package.Chain)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛChain;
[GoMethodHost(typeof(cron_package.ConstantDelaySchedule)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛConstantDelaySchedule;
[GoMethodHost(typeof(cron_package.Cron)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛCron;
[GoMethodHost(typeof(cron_package.Entry)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛEntry;
[GoMethodHost(typeof(cron_package.FuncJob)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛFuncJob;
[GoMethodHost(typeof(cron_package.Parser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛParser;
[GoMethodHost(typeof(cron_package.SpecSchedule)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛSpecSchedule;
[GoMethodHost(typeof(cron_package.byTime)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛbyTime;
[GoMethodHost(typeof(cron_package.printfLogger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cronᴛprintfLogger;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cronᴛChain {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Job Then(this Chain c, Job j) => cron_package.Then⁔(c, j);
}
partial class cronᴛConstantDelaySchedule {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time Next(this ConstantDelaySchedule schedule, time.Time t) => cron_package.Next⁔(schedule, t);
}
partial class cronᴛCron {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (EntryID, error) AddFunc(this ж<Cron> Ꮡc, @string spec, Action cmd) => cron_package.AddFunc⁔(Ꮡc, spec, cmd);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (EntryID, error) AddJob(this ж<Cron> Ꮡc, @string spec, Job cmd) => cron_package.AddJob⁔(Ꮡc, spec, cmd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static EntryID Schedule(this ж<Cron> Ꮡc, Schedule schedule, Job cmd) => cron_package.Schedule⁔(Ꮡc, schedule, cmd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Entry> Entries(this ж<Cron> Ꮡc) => cron_package.Entries⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Location> Location(this ref Cron c) => cron_package.Location⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Entry Entry(this ж<Cron> Ꮡc, EntryID id) => cron_package.Entry⁔(Ꮡc, id);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Remove(this ж<Cron> Ꮡc, EntryID id) => cron_package.Remove⁔(Ꮡc, id);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Start(this ж<Cron> Ꮡc) => cron_package.Start⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Run(this ж<Cron> Ꮡc) => cron_package.Run⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void run(this ж<Cron> Ꮡc) => cron_package.run⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void startJob(this ж<Cron> Ꮡc, Job j) => cron_package.startJob⁔(Ꮡc, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static time.Time now(this ref Cron c) => cron_package.now⁔(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static context.Context Stop(this ж<Cron> Ꮡc) => cron_package.Stop⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Entry> entrySnapshot(this ref Cron c) => cron_package.entrySnapshot⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void removeEntry(this ref Cron c, EntryID id) => cron_package.removeEntry⁔(ref c, id);
}
partial class cronᴛEntry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Valid(this Entry e) => cron_package.Valid⁔(e);
}
partial class cronᴛFuncJob {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Run(this FuncJob f) => cron_package.Run⁔(f);
}
partial class cronᴛParser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Schedule, error) Parse(this Parser p, @string spec) => cron_package.Parse⁔(p, spec);
}
partial class cronᴛSpecSchedule {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time Next(this ж<SpecSchedule> Ꮡs, time.Time t) => cron_package.Next⁔(Ꮡs, t);
}
partial class cronᴛbyTime {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this byTime s) => cron_package.Len⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this byTime s, nint i, nint j) => cron_package.Swap⁔(s, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this byTime s, nint i, nint j) => cron_package.Less⁔(s, i, j);
}
partial class cronᴛprintfLogger {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Info(this printfLogger pl, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => cron_package.Info⁔(pl, msg, keysAndValuesʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Error(this printfLogger pl, error err, @string msg, params ꓸꓸꓸany keysAndValuesʗp) => cron_package.Error⁔(pl, err, msg, keysAndValuesʗp);
}
// </MethodForwarders>
