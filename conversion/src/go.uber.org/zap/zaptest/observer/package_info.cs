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
using zapcore = go.go.uber.org.zap.zapcore_package;
// </ImportedTypeAliases>

using go;
using static go.go.uber.org.zap.zaptest.observer_package;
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
[assembly: GoImplement<contextObserver, go.go.uber.org.zap.internal_package.LeveledEnabler>(Pointer = true)]
[assembly: GoImplement<contextObserver, go.go.uber.org.zap.zapcore_package.Core>(Pointer = true)]
[assembly: GoImplement<contextObserver, go.go.uber.org.zap.zapcore_package.LevelEnabler>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ObservedLogs))]
[assembly: GoFieldAccess(typeof(go.go.uber.org.zap.zapcore_package.MapObjectEncoder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.uber.org/zap@/zaptest/observer/logged_entry.go", "logged_entry.cs", "ACBCgoKClA==")]
[assembly: GoPositionMap("go.uber.org/zap@/zaptest/observer/observer.go", "observer.cs", "ACRWooKCgqiigoKCgqqigoKCgqyCgoKUqIKsgqyCrIKsgpKCgqa6goKCgqa8ooKUgoKCpqaigoKqgoIACxqCloKmooKUpoLugoKCgoKmgg==", "82-84:1;89-91:1;96-98:1;103-105:1;110-117:1;122-129:1")]
// </GoSourcePositionMaps>

namespace go.go.uber.org.zap.zaptest;

using static global::go.go.uber.org.zap.zaptest.observer_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;

[GoPackage("observer", ImportPath = "go.uber.org/zap/zaptest/observer")]
public static partial class observer_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct contextObserver {}
    public partial struct LoggedEntry {}
    [GoBoxViews] public partial struct ObservedLogs {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternal() => builtin.initPackage(typeof(global::go.go.uber.org.zap.internal_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸzapcore() => builtin.initPackage(typeof(global::go.go.uber.org.zap.zapcore_package));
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
[GoMethodHost(typeof(observer_package.LoggedEntry)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class observerᴛLoggedEntry;
[GoMethodHost(typeof(observer_package.ObservedLogs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class observerᴛObservedLogs;
[GoMethodHost(typeof(observer_package.contextObserver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class observerᴛcontextObserver;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class observerᴛLoggedEntry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, any> ContextMap(this LoggedEntry e) => observer_package.ContextMap⁔(e);
}
partial class observerᴛObservedLogs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this ж<ObservedLogs> Ꮡo) => observer_package.Len⁔(Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<LoggedEntry> All(this ж<ObservedLogs> Ꮡo) => observer_package.All⁔(Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<LoggedEntry> TakeAll(this ж<ObservedLogs> Ꮡo) => observer_package.TakeAll⁔(Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<LoggedEntry> AllUntimed(this ж<ObservedLogs> Ꮡo) => observer_package.AllUntimed⁔(Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> FilterLevelExact(this ж<ObservedLogs> Ꮡo, zapcore.Level level) => observer_package.FilterLevelExact⁔(Ꮡo, level);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> FilterMessage(this ж<ObservedLogs> Ꮡo, @string msg) => observer_package.FilterMessage⁔(Ꮡo, msg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> FilterLoggerName(this ж<ObservedLogs> Ꮡo, @string name) => observer_package.FilterLoggerName⁔(Ꮡo, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> FilterMessageSnippet(this ж<ObservedLogs> Ꮡo, @string snippet) => observer_package.FilterMessageSnippet⁔(Ꮡo, snippet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> FilterField(this ж<ObservedLogs> Ꮡo, zapcore.Field field) => observer_package.FilterField⁔(Ꮡo, field);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> FilterFieldKey(this ж<ObservedLogs> Ꮡo, @string key) => observer_package.FilterFieldKey⁔(Ꮡo, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ObservedLogs> Filter(this ж<ObservedLogs> Ꮡo, Func<LoggedEntry, bool> keep) => observer_package.Filter⁔(Ꮡo, keep);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void add(this ж<ObservedLogs> Ꮡo, LoggedEntry log) => observer_package.add⁔(Ꮡo, log);
}
partial class observerᴛcontextObserver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static zapcore.Level Level(this ref contextObserver co) => observer_package.Level⁔(ref co);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<zapcore.CheckedEntry> Check(this ж<contextObserver> Ꮡco, zapcore.Entry ent, ж<zapcore.CheckedEntry> Ꮡce) => observer_package.Check⁔(Ꮡco, ent, Ꮡce);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static zapcore.Core With(this ref contextObserver co, slice<zapcore.Field> fields) => observer_package.With⁔(ref co, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Write(this ref contextObserver co, zapcore.Entry ent, slice<zapcore.Field> fields) => observer_package.Write⁔(ref co, ent, fields);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Sync(this ref contextObserver co) => observer_package.Sync⁔(ref co);
}
// </MethodForwarders>
