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
using static go.CrossPkgLib_package;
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
[assembly: GoTypeAlias("Temperature", "go.CrossPkgLib_package.Celsius")]
[assembly: GoTypeAlias("Token", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Alarm, error>(Pointer = true)]
[assembly: GoImplement<Branch, Emitter>(Pointer = true)]
[assembly: GoImplement<Device, Labeled>]
[assembly: GoImplement<Leaf, Emitter>(Pointer = true)]
[assembly: GoImplement<Meter, Reporter>(Pointer = true)]
[assembly: GoImplement<Probe, Sampler>(Pointer = true)]
[assembly: GoImplement<Sensor, Labeled>(Pointer = true)]
[assembly: GoImplement<Sensor, Labeled>]
[assembly: GoImplement<Verdict, Scored>(Pointer = true)]
[assembly: GoImplement<Verdict, Scored>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA0wlpYABhSWmgAFFpacAAUUgoKoAAUQAAUQlpYABRKAgK6aoAAEFgAHLAAFEICAABQ0vAABGpgABRSkAAwqlgAHMN6UlJgABRAABhaUmIIABBw=")]
// </GoSourcePositionMaps>

namespace go;

using static go.CrossPkgLib_package;

[GoPackage("CrossPkgLib")]
public static partial class CrossPkgLib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Emitter {}
    public partial interface Labeled {}
    public partial interface Rated {}
    public partial interface Reporter {}
    public partial interface Sampler {}
    public partial interface Scored {}
    public partial interface Sealed {}
    [GoLocalName("Token", Stored = typeof(object))] public partial interface Tokenᴅ {}
    public partial struct Alarm {}
    public partial struct Branch {}
    public partial struct Cache<T> {}
    public partial struct Celsius {}
    public partial struct Device {}
    public partial struct EmitBase {}
    public partial struct Grade {}
    public partial struct Leaf {}
    public partial struct Marker {}
    public partial struct Meter {}
    public partial struct Node {}
    public partial struct Probe {}
    public partial struct Sensor {}
    public partial struct Status {}
    public partial struct Ticks {}
    public partial struct Verdict {}
    public partial struct snapshot {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(CrossPkgLib_package.Alarm)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛAlarm;
[GoMethodHost(typeof(CrossPkgLib_package.Branch)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛBranch;
[GoMethodHost(typeof(CrossPkgLib_package.Cache<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛCache;
[GoMethodHost(typeof(CrossPkgLib_package.Celsius)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛCelsius;
[GoMethodHost(typeof(CrossPkgLib_package.EmitBase)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛEmitBase;
[GoMethodHost(typeof(CrossPkgLib_package.Leaf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛLeaf;
[GoMethodHost(typeof(CrossPkgLib_package.Meter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛMeter;
[GoMethodHost(typeof(CrossPkgLib_package.Probe)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛProbe;
[GoMethodHost(typeof(CrossPkgLib_package.Sensor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛSensor;
[GoMethodHost(typeof(CrossPkgLib_package.Verdict)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class CrossPkgLibᴛVerdict;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class CrossPkgLibᴛAlarm {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref Alarm a) => CrossPkgLib_package.Error⁔(ref a);
}
partial class CrossPkgLibᴛBranch {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void emitNode(this ref Branch b) => CrossPkgLib_package.emitNode⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string nodeTag(this ref Branch b) => CrossPkgLib_package.nodeTag⁔(ref b);
}
partial class CrossPkgLibᴛCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Bump<T>(this ref Cache<T> c) => CrossPkgLib_package.Bump⁔<T>(ref c);
}
partial class CrossPkgLibᴛCelsius {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Celsius Add(this Celsius c, Celsius d) => CrossPkgLib_package.Add⁔(c, d);
}
partial class CrossPkgLibᴛEmitBase {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Emit(this ref EmitBase e) => CrossPkgLib_package.Emit⁔(ref e);
}
partial class CrossPkgLibᴛLeaf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Emit(this ref Leaf l) => CrossPkgLib_package.Emit⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void emitNode(this ref Leaf l) => CrossPkgLib_package.emitNode⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string nodeTag(this ref Leaf l) => CrossPkgLib_package.nodeTag⁔(ref l);
}
partial class CrossPkgLibᴛMeter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Bump(this ref Meter m) => CrossPkgLib_package.Bump⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Report(this ref Meter m) => CrossPkgLib_package.Report⁔(ref m);
}
partial class CrossPkgLibᴛProbe {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Sample(this ref Probe p) => CrossPkgLib_package.Sample⁔(ref p);
}
partial class CrossPkgLibᴛSensor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Hot(this Sensor s) => CrossPkgLib_package.Hot⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Label(this Sensor s) => CrossPkgLib_package.Label⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Calibrate(this ref Sensor s, Celsius d) => CrossPkgLib_package.Calibrate⁔(ref s, d);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Sift(this Sensor s, Sift f) => CrossPkgLib_package.Sift⁔(s, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Status(this Sensor s) => CrossPkgLib_package.Status⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Grade(this Sensor s) => CrossPkgLib_package.Grade⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Token(this Sensor s) => CrossPkgLib_package.Token⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Marker(this Sensor s) => CrossPkgLib_package.Marker⁔(s);
}
partial class CrossPkgLibᴛVerdict {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Score(this Verdict v) => CrossPkgLib_package.Score⁔(v);
}
// </MethodForwarders>
