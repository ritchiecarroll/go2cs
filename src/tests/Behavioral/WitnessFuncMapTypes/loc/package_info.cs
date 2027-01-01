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
using store = go.WitnessFuncMapTypes.store_package;
// </ImportedTypeAliases>

using go;
using static go.WitnessFuncMapTypes.loc_package;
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
[assembly: GoImplement(typeof(factory<,>), typeof(Factory), Pointer = true)]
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
[assembly: GoPositionMap("loc.go", "loc.cs", "ABMeoLSilIKmlICAgJK2ppD4kJSQ+NKCgpSCpoKm", "26-26:1")]
// </GoSourcePositionMaps>

namespace go.WitnessFuncMapTypes;

using static go.WitnessFuncMapTypes.loc_package;
using store = go.WitnessFuncMapTypes.store_package;

[GoPackage("loc")]
public static partial class loc_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoTypeArgs("T")] internal partial struct factory<T, TΔBackend> {}
    public partial interface Factory {}
    [GoTypeArgs("S")] [GoValueClone("Surface")] public partial struct Held<S, SΔSurface> {}
    [GoTypeArgs("E", "C")] [GoValueClone("Codec")] public partial struct Reader<E, C, CΔCodec> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessFuncMapTypesꓸstore() => builtin.initPackage(typeof(go.WitnessFuncMapTypes.store_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface storeꓸBackendΔshape<T> { static abstract nint Each(T self, Funcꓸꓸꓸ<io_package.Reader, nint> fn); static abstract @string Files(T self, Func<io.fs_package.File, io_package.Reader, io.fs_package.FileMode, @string> fn); static abstract map<@string, Func<io_package.Reader, error>> Handlers(T self); static abstract slice<Func<io_package.Reader, time_package.Duration, (int64, error)>> Hooks(T self); static abstract error List(T self, Func<go.WitnessFuncMapTypes.store_package.Info, error> fn); static abstract error Load(T self, nint offset, Func<io_package.Reader, error> fn); static abstract error LoadNamed(T self, go.WitnessFuncMapTypes.store_package.LoadFunc fn); static abstract @string Name(T self); static abstract ж<go.WitnessFuncMapTypes.store_package.Info> Nest(T self, Func<Func<go.WitnessFuncMapTypes.store_package.Info, slice<go.WitnessFuncMapTypes.store_package.Info>>, map<@string, io.fs_package.FileMode>, slice<io.fs_package.FileMode>, Func<go.WitnessFuncMapTypes.store_package.Info>> fn); static abstract Func<(io_package.Reader, error)> Open(T self); static abstract map<@string, io_package.Reader> Parts(T self); static abstract int32 Peek(T self, unsafe_package.Pointer p, Funcꓸꓸꓸ<unsafe_package.Pointer, map<@string, unsafe_package.Pointer>> fn); static abstract error Save(T self, io_package.Reader rd); static abstract int64 Size(T self, io.fs_package.FileInfo info); static abstract bool Stat(T self, Func<@string, io.fs_package.FileInfo, bool> fn); static abstract nint Visit(T self, Func<map<@string, io_package.Reader>, map<time_package.Duration, nint>, nint> fn); }
    public interface storeꓸCodecΔshape<T, E> { static abstract map<@string, Func<slice<E>, io_package.Writer, E>> All(T self); static abstract (E, error) Decode(T self, Func<E, io_package.Reader, (E, error)> fn); }
    public interface storeꓸSurfaceΔshape<T> { static abstract go.WitnessFuncMapTypes.geom_package.Pointᴛ1 At(T self); static abstract map<@string, slice<go.WitnessFuncMapTypes.geom_package.Pointᴛ1>> Corners(T self); static abstract nint Each(T self, Func<go.WitnessFuncMapTypes.geom_package.Pointᴛ1, go.WitnessFuncMapTypes.geom_package.Shapeᴛ1, bool> fn); static abstract void Grow(T self, ж<go.WitnessFuncMapTypes.geom_package.Pointᴛ1> p); static abstract go.WitnessFuncMapTypes.geom_package.markᴛ1 Mark(T self, params global::go.variadic<@string> names); static abstract go.WitnessFuncMapTypes.geom_package.Pointᴛ1 Move(T self, go.WitnessFuncMapTypes.geom_package.Pointᴛ1 by); static abstract slice<go.WitnessFuncMapTypes.geom_package.Pathᴛ1> Path(T self); static abstract go.WitnessFuncMapTypes.geom_package.Shapeᴛ1 Shape(T self); static abstract go.WitnessFuncMapTypes.geom_package.Pointᴛ1 Turn(T self, go.WitnessFuncMapTypes.geom_package.Pointᴛ1 p); }
    public readonly partial struct storeꓸBackendΔshapeDyn<T> : storeꓸBackendΔshape<T> { static global::System.Func<T, Funcꓸꓸꓸ<io_package.Reader, nint>, nint> ᴛEach; public static nint Each(T self, Funcꓸꓸꓸ<io_package.Reader, nint> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛEach, typeof(T), "Each")(self, fn); static global::System.Func<T, Func<io.fs_package.File, io_package.Reader, io.fs_package.FileMode, @string>, @string> ᴛFiles; public static @string Files(T self, Func<io.fs_package.File, io_package.Reader, io.fs_package.FileMode, @string> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛFiles, typeof(T), "Files")(self, fn); static global::System.Func<T, map<@string, Func<io_package.Reader, error>>> ᴛHandlers; public static map<@string, Func<io_package.Reader, error>> Handlers(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛHandlers, typeof(T), "Handlers")(self); static global::System.Func<T, slice<Func<io_package.Reader, time_package.Duration, (int64, error)>>> ᴛHooks; public static slice<Func<io_package.Reader, time_package.Duration, (int64, error)>> Hooks(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛHooks, typeof(T), "Hooks")(self); static global::System.Func<T, Func<go.WitnessFuncMapTypes.store_package.Info, error>, error> ᴛList; public static error List(T self, Func<go.WitnessFuncMapTypes.store_package.Info, error> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛList, typeof(T), "List")(self, fn); static global::System.Func<T, nint, Func<io_package.Reader, error>, error> ᴛLoad; public static error Load(T self, nint offset, Func<io_package.Reader, error> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛLoad, typeof(T), "Load")(self, offset, fn); static global::System.Func<T, go.WitnessFuncMapTypes.store_package.LoadFunc, error> ᴛLoadNamed; public static error LoadNamed(T self, go.WitnessFuncMapTypes.store_package.LoadFunc fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛLoadNamed, typeof(T), "LoadNamed")(self, fn); static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); static global::System.Func<T, Func<Func<go.WitnessFuncMapTypes.store_package.Info, slice<go.WitnessFuncMapTypes.store_package.Info>>, map<@string, io.fs_package.FileMode>, slice<io.fs_package.FileMode>, Func<go.WitnessFuncMapTypes.store_package.Info>>, ж<go.WitnessFuncMapTypes.store_package.Info>> ᴛNest; public static ж<go.WitnessFuncMapTypes.store_package.Info> Nest(T self, Func<Func<go.WitnessFuncMapTypes.store_package.Info, slice<go.WitnessFuncMapTypes.store_package.Info>>, map<@string, io.fs_package.FileMode>, slice<io.fs_package.FileMode>, Func<go.WitnessFuncMapTypes.store_package.Info>> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛNest, typeof(T), "Nest")(self, fn); static global::System.Func<T, Func<(io_package.Reader, error)>> ᴛOpen; public static Func<(io_package.Reader, error)> Open(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛOpen, typeof(T), "Open")(self); static global::System.Func<T, map<@string, io_package.Reader>> ᴛParts; public static map<@string, io_package.Reader> Parts(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛParts, typeof(T), "Parts")(self); static global::System.Func<T, unsafe_package.Pointer, Funcꓸꓸꓸ<unsafe_package.Pointer, map<@string, unsafe_package.Pointer>>, int32> ᴛPeek; public static int32 Peek(T self, unsafe_package.Pointer p, Funcꓸꓸꓸ<unsafe_package.Pointer, map<@string, unsafe_package.Pointer>> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛPeek, typeof(T), "Peek")(self, p, fn); static global::System.Func<T, io_package.Reader, error> ᴛSave; public static error Save(T self, io_package.Reader rd) => global::go.golib.GoShapeWitness.Bind(ref ᴛSave, typeof(T), "Save")(self, rd); static global::System.Func<T, io.fs_package.FileInfo, int64> ᴛSize; public static int64 Size(T self, io.fs_package.FileInfo info) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self, info); static global::System.Func<T, Func<@string, io.fs_package.FileInfo, bool>, bool> ᴛStat; public static bool Stat(T self, Func<@string, io.fs_package.FileInfo, bool> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛStat, typeof(T), "Stat")(self, fn); static global::System.Func<T, Func<map<@string, io_package.Reader>, map<time_package.Duration, nint>, nint>, nint> ᴛVisit; public static nint Visit(T self, Func<map<@string, io_package.Reader>, map<time_package.Duration, nint>, nint> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛVisit, typeof(T), "Visit")(self, fn); }
    public readonly partial struct storeꓸBackendΔshapeOf<T> : storeꓸBackendΔshape<T> where T : go.WitnessFuncMapTypes.store_package.Backend { public static nint Each(T self, Funcꓸꓸꓸ<io_package.Reader, nint> fn) => self.Each(fn); public static @string Files(T self, Func<io.fs_package.File, io_package.Reader, io.fs_package.FileMode, @string> fn) => self.Files(fn); public static map<@string, Func<io_package.Reader, error>> Handlers(T self) => self.Handlers(); public static slice<Func<io_package.Reader, time_package.Duration, (int64, error)>> Hooks(T self) => self.Hooks(); public static error List(T self, Func<go.WitnessFuncMapTypes.store_package.Info, error> fn) => self.List(fn); public static error Load(T self, nint offset, Func<io_package.Reader, error> fn) => self.Load(offset, fn); public static error LoadNamed(T self, go.WitnessFuncMapTypes.store_package.LoadFunc fn) => self.LoadNamed(fn); public static @string Name(T self) => self.Name(); public static ж<go.WitnessFuncMapTypes.store_package.Info> Nest(T self, Func<Func<go.WitnessFuncMapTypes.store_package.Info, slice<go.WitnessFuncMapTypes.store_package.Info>>, map<@string, io.fs_package.FileMode>, slice<io.fs_package.FileMode>, Func<go.WitnessFuncMapTypes.store_package.Info>> fn) => self.Nest(fn); public static Func<(io_package.Reader, error)> Open(T self) => self.Open(); public static map<@string, io_package.Reader> Parts(T self) => self.Parts(); public static int32 Peek(T self, unsafe_package.Pointer p, Funcꓸꓸꓸ<unsafe_package.Pointer, map<@string, unsafe_package.Pointer>> fn) => self.Peek(p, fn); public static error Save(T self, io_package.Reader rd) => self.Save(rd); public static int64 Size(T self, io.fs_package.FileInfo info) => self.Size(info); public static bool Stat(T self, Func<@string, io.fs_package.FileInfo, bool> fn) => self.Stat(fn); public static nint Visit(T self, Func<map<@string, io_package.Reader>, map<time_package.Duration, nint>, nint> fn) => self.Visit(fn); }
    public readonly partial struct storeꓸCodecΔshapeDyn<T, E> : storeꓸCodecΔshape<T, E> { static global::System.Func<T, map<@string, Func<slice<E>, io_package.Writer, E>>> ᴛAll; public static map<@string, Func<slice<E>, io_package.Writer, E>> All(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛAll, typeof(T), "All")(self); static global::System.Func<T, Func<E, io_package.Reader, (E, error)>, (E, error)> ᴛDecode; public static (E, error) Decode(T self, Func<E, io_package.Reader, (E, error)> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛDecode, typeof(T), "Decode")(self, fn); }
    public readonly partial struct storeꓸCodecΔshapeOf<T, E> : storeꓸCodecΔshape<T, E> where T : go.WitnessFuncMapTypes.store_package.Codec<E> { public static map<@string, Func<slice<E>, io_package.Writer, E>> All(T self) => self.All(); public static (E, error) Decode(T self, Func<E, io_package.Reader, (E, error)> fn) => self.Decode(fn); }
    public readonly partial struct storeꓸSurfaceΔshapeDyn<T> : storeꓸSurfaceΔshape<T> { static global::System.Func<T, go.WitnessFuncMapTypes.geom_package.Pointᴛ1> ᴛAt; public static go.WitnessFuncMapTypes.geom_package.Pointᴛ1 At(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛAt, typeof(T), "At")(self); static global::System.Func<T, map<@string, slice<go.WitnessFuncMapTypes.geom_package.Pointᴛ1>>> ᴛCorners; public static map<@string, slice<go.WitnessFuncMapTypes.geom_package.Pointᴛ1>> Corners(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛCorners, typeof(T), "Corners")(self); static global::System.Func<T, Func<go.WitnessFuncMapTypes.geom_package.Pointᴛ1, go.WitnessFuncMapTypes.geom_package.Shapeᴛ1, bool>, nint> ᴛEach; public static nint Each(T self, Func<go.WitnessFuncMapTypes.geom_package.Pointᴛ1, go.WitnessFuncMapTypes.geom_package.Shapeᴛ1, bool> fn) => global::go.golib.GoShapeWitness.Bind(ref ᴛEach, typeof(T), "Each")(self, fn); static global::System.Action<T, ж<go.WitnessFuncMapTypes.geom_package.Pointᴛ1>> ᴛGrow; public static void Grow(T self, ж<go.WitnessFuncMapTypes.geom_package.Pointᴛ1> p) => global::go.golib.GoShapeWitness.Bind(ref ᴛGrow, typeof(T), "Grow")(self, p); static global::go.Funcꓸꓸꓸ<T, @string, go.WitnessFuncMapTypes.geom_package.markᴛ1> ᴛMark; public static go.WitnessFuncMapTypes.geom_package.markᴛ1 Mark(T self, params global::go.variadic<@string> names) => global::go.golib.GoShapeWitness.Bind(ref ᴛMark, typeof(T), "Mark")(self, names); static global::System.Func<T, go.WitnessFuncMapTypes.geom_package.Pointᴛ1, go.WitnessFuncMapTypes.geom_package.Pointᴛ1> ᴛMove; public static go.WitnessFuncMapTypes.geom_package.Pointᴛ1 Move(T self, go.WitnessFuncMapTypes.geom_package.Pointᴛ1 by) => global::go.golib.GoShapeWitness.Bind(ref ᴛMove, typeof(T), "Move")(self, by); static global::System.Func<T, slice<go.WitnessFuncMapTypes.geom_package.Pathᴛ1>> ᴛPath; public static slice<go.WitnessFuncMapTypes.geom_package.Pathᴛ1> Path(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛPath, typeof(T), "Path")(self); static global::System.Func<T, go.WitnessFuncMapTypes.geom_package.Shapeᴛ1> ᴛShape; public static go.WitnessFuncMapTypes.geom_package.Shapeᴛ1 Shape(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛShape, typeof(T), "Shape")(self); static global::System.Func<T, go.WitnessFuncMapTypes.geom_package.Pointᴛ1, go.WitnessFuncMapTypes.geom_package.Pointᴛ1> ᴛTurn; public static go.WitnessFuncMapTypes.geom_package.Pointᴛ1 Turn(T self, go.WitnessFuncMapTypes.geom_package.Pointᴛ1 p) => global::go.golib.GoShapeWitness.Bind(ref ᴛTurn, typeof(T), "Turn")(self, p); }
    public readonly partial struct storeꓸSurfaceΔshapeOf<T> : storeꓸSurfaceΔshape<T> where T : go.WitnessFuncMapTypes.store_package.Surface { public static go.WitnessFuncMapTypes.geom_package.Pointᴛ1 At(T self) => self.At(); public static map<@string, slice<go.WitnessFuncMapTypes.geom_package.Pointᴛ1>> Corners(T self) => self.Corners(); public static nint Each(T self, Func<go.WitnessFuncMapTypes.geom_package.Pointᴛ1, go.WitnessFuncMapTypes.geom_package.Shapeᴛ1, bool> fn) => self.Each(fn); public static void Grow(T self, ж<go.WitnessFuncMapTypes.geom_package.Pointᴛ1> p) => self.Grow(p); public static go.WitnessFuncMapTypes.geom_package.markᴛ1 Mark(T self, params global::go.variadic<@string> names) => self.Mark(names); public static go.WitnessFuncMapTypes.geom_package.Pointᴛ1 Move(T self, go.WitnessFuncMapTypes.geom_package.Pointᴛ1 by) => self.Move(by); public static slice<go.WitnessFuncMapTypes.geom_package.Pathᴛ1> Path(T self) => self.Path(); public static go.WitnessFuncMapTypes.geom_package.Shapeᴛ1 Shape(T self) => self.Shape(); public static go.WitnessFuncMapTypes.geom_package.Pointᴛ1 Turn(T self, go.WitnessFuncMapTypes.geom_package.Pointᴛ1 p) => self.Turn(p); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(loc_package.Held<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class locᴛHeld;
[GoMethodHost(typeof(loc_package.Reader<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class locᴛReader;
[GoMethodHost(typeof(loc_package.factory<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class locᴛfactory;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class locᴛHeld {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (nint sum, @string tag) Walk<S, SΔSurface>(this Held<S, SΔSurface> h) where SΔSurface : struct, storeꓸSurfaceΔshape<S> => loc_package.Walk⁔<S, SΔSurface>(h);
}
partial class locᴛReader {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Names<E, C, CΔCodec>(this ref Reader<E, C, CΔCodec> r) where CΔCodec : struct, storeꓸCodecΔshape<C, E> => loc_package.Names⁔<E, C, CΔCodec>(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static store.Codec<E> Held<E, C, CΔCodec>(this ref Reader<E, C, CΔCodec> r) where CΔCodec : struct, storeꓸCodecΔshape<C, E> => loc_package.Held⁔<E, C, CΔCodec>(ref r);
}
partial class locᴛfactory {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (store.Backend, error) Create<T, TΔBackend>(this ref factory<T, TΔBackend> f) where TΔBackend : struct, storeꓸBackendΔshape<T> => loc_package.Create⁔<T, TΔBackend>(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Describe<T, TΔBackend>(this ref factory<T, TΔBackend> f) where TΔBackend : struct, storeꓸBackendΔshape<T> => loc_package.Describe⁔<T, TΔBackend>(ref f);
}
// </MethodForwarders>
