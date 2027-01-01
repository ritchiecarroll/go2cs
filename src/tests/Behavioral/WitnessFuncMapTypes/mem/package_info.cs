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
global using altꓸSame = go.WitnessFuncMapTypes.geom_package.Pointᴛ1;
global using altꓸSpot = go.WitnessFuncMapTypes.geom_package.Pointᴛ1;
global using geomꓸMark = go.WitnessFuncMapTypes.geom_package.markᴛ1;
global using geomꓸPath = go.slice<go.WitnessFuncMapTypes.geom_package.Pathᴛ1>;
global using geomꓸPoint = go.WitnessFuncMapTypes.geom_package.Pointᴛ1;
global using geomꓸShape = go.WitnessFuncMapTypes.geom_package.Shapeᴛ1;
using fs = go.io.fs_package;
using io = go.io_package;
using store = go.WitnessFuncMapTypes.store_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.WitnessFuncMapTypes.mem_package;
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
[assembly: GoImplement<go.WitnessFuncMapTypes.mem_package.Plane, go.WitnessFuncMapTypes.geom_package.Shapeᴛ1>]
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
[assembly: GoPositionMap("mem.go", "mem.cs", "ABYmlJSCgoKmgqaUlIKmgqaClILKlIKmgqaCppSCgqamgoK2goKC6oK2goKUgqaCAAgOlJSCppSgpIKmgoKmppSUoOiCgoI=", "38-38:1;47-50:1;84-84:1;96-105:1")]
// </GoSourcePositionMaps>

namespace go.WitnessFuncMapTypes;

using static go.WitnessFuncMapTypes.mem_package;
using fs = go.io.fs_package;
using io = go.io_package;
using store = go.WitnessFuncMapTypes.store_package;
using time = go.time_package;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("mem")]
public static partial class mem_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct Ints {}
    public partial struct Mem {}
    public partial struct Moving {}
    public partial struct Plane {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessFuncMapTypesꓸstore() => builtin.initPackage(typeof(go.WitnessFuncMapTypes.store_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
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
[GoMethodHost(typeof(mem_package.Ints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class memᴛInts;
[GoMethodHost(typeof(mem_package.Mem)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class memᴛMem;
[GoMethodHost(typeof(mem_package.Moving)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class memᴛMoving;
[GoMethodHost(typeof(mem_package.Plane)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class memᴛPlane;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class memᴛInts {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (nint, error) Decode(this ref Ints c, Func<nint, io.Reader, (nint, error)> fn) => mem_package.Decode⁔(ref c, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, Func<slice<nint>, io.Writer, nint>> All(this ж<Ints> Ꮡc) => mem_package.All⁔(Ꮡc);
}
partial class memᴛMem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static io.Reader reader(this ref Mem m) => mem_package.reader⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Mem m) => mem_package.Name⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Save(this ref Mem m, io.Reader rd) => mem_package.Save⁔(ref m, rd);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Load(this ref Mem m, nint offset, Func<io.Reader, error> fn) => mem_package.Load⁔(ref m, offset, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error LoadNamed(this ref Mem m, store.LoadFunc fn) => mem_package.LoadNamed⁔(ref m, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error List(this ref Mem m, Func<store.Info, error> fn) => mem_package.List⁔(ref m, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<(io.Reader, error)> Open(this ж<Mem> Ꮡm) => mem_package.Open⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, io.Reader> Parts(this ref Mem m) => mem_package.Parts⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Func<io.Reader, time.Duration, (int64, error)>> Hooks(this ref Mem m) => mem_package.Hooks⁔(ref m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Each(this ref Mem m, Funcꓸꓸꓸ<io.Reader, nint> fn) => mem_package.Each⁔(ref m, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, Func<io.Reader, error>> Handlers(this ж<Mem> Ꮡm) => mem_package.Handlers⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Visit(this ref Mem m, Func<map<@string, io.Reader>, map<time.Duration, nint>, nint> fn) => mem_package.Visit⁔(ref m, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Files(this ref Mem m, Func<fs.File, io.Reader, fs.FileMode, @string> fn) => mem_package.Files⁔(ref m, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Stat(this ref Mem m, Func<@string, fs.FileInfo, bool> fn) => mem_package.Stat⁔(ref m, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static int64 Size(this ref Mem m, fs.FileInfo info) => mem_package.Size⁔(ref m, info);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static int32 Peek(this ref Mem m, unsafe_package.Pointer p, Funcꓸꓸꓸ<unsafe_package.Pointer, map<@string, unsafe_package.Pointer>> fn) => mem_package.Peek⁔(ref m, p, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<store.Info> Nest(this ref Mem m, Func<Func<store.Info, slice<store.Info>>, map<@string, fs.FileMode>, slice<fs.FileMode>, Func<store.Info>> fn) => mem_package.Nest⁔(ref m, fn);
}
partial class memᴛMoving {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static altꓸSpot Move(this ref Moving m, geomꓸPoint by) => mem_package.Move⁔(ref m, by);
}
partial class memᴛPlane {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Area(this Plane p) => mem_package.Area⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static geomꓸPoint At(this Plane p) => mem_package.At⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static altꓸSpot Move(this Plane p, geomꓸPoint by) => mem_package.Move⁔(p, by);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static altꓸSame Turn(this Plane p, altꓸSame q) => mem_package.Turn⁔(p, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Grow(this Plane p, ж<geomꓸPoint> Ꮡq) => mem_package.Grow⁔(p, Ꮡq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, slice<geomꓸPoint>> Corners(this Plane p) => mem_package.Corners⁔(p);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Each(this Plane p, Func<geomꓸPoint, geomꓸShape, bool> fn) => mem_package.Each⁔(p, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static geomꓸShape Shape(this Plane p) => mem_package.Shape⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static geomꓸPath Path(this Plane p) => mem_package.Path⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static geomꓸMark Mark(this Plane p, params ꓸꓸꓸstring namesʗp) => mem_package.Mark⁔(p, namesʗp);
}
// </MethodForwarders>
