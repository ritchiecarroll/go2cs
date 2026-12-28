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
using fmt = go.fmt_package;
// </ImportedTypeAliases>

using go;
using static go.ForeignValueSlice.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b20636f6d70617261626c657d", "Inline_S")]
[assembly: GoInlineConstraintLift("Inline", 0, "Inline_S")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(MapFunc<>), typeof(Mapper<>))]
[assembly: GoImplement<HandlerFunc, Server>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "7KKCppSigoKUpsCkkJSggICkgqS0+MiCppSQlMCApMCkooKClKbCgoKUppD8lJCUwoKClKaiguqigoKigpSUypTCgoCSooKmAAYQwoKmwoKCpsKCgqaUooKilKjApMCk+JCUkA==", "111-111:1")]
// </GoSourcePositionMaps>

namespace go.ForeignValueSlice;

using static go.ForeignValueSlice.lib_package;
using fmt = go.fmt_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Inline_S {}
    public partial interface Keyed {}
    public partial interface Mapper<T> {}
    public partial interface Server {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Named<T, TΔStringer> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface Inline_SΔshape<T> { static abstract @string String(T self); }
    public interface KeyedΔshape<T> { static abstract @string String(T self); }
    public interface MapperΔshape<TΔself, T> { static abstract T Map(TΔself self, T p0); }
    public interface ServerΔshape<T> { static abstract nint Serve(T self, nint p0); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct Inline_SΔshapeDyn<T> : Inline_SΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct Inline_SΔshapeOf<T> : Inline_SΔshape<T> where T : Inline_S { public static @string String(T self) => self.String(); }
    public readonly partial struct KeyedΔshapeDyn<T> : KeyedΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct KeyedΔshapeOf<T> : KeyedΔshape<T> where T : Keyed { public static @string String(T self) => self.String(); }
    public readonly partial struct MapperΔshapeDyn<TΔself, T> : MapperΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛMap; public static T Map(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛMap, typeof(TΔself), "Map")(self, p0); }
    public readonly partial struct MapperΔshapeOf<TΔself, T> : MapperΔshape<TΔself, T> where TΔself : Mapper<T> { public static T Map(TΔself self, T p0) => self.Map(p0); }
    public readonly partial struct ServerΔshapeDyn<T> : ServerΔshape<T> { static global::System.Func<T, nint, nint> ᴛServe; public static nint Serve(T self, nint p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛServe, typeof(T), "Serve")(self, p0); }
    public readonly partial struct ServerΔshapeOf<T> : ServerΔshape<T> where T : Server { public static nint Serve(T self, nint p0) => self.Serve(p0); }
    public readonly partial struct fmtꓸStringerΔshapeDyn<T> : fmtꓸStringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.HandlerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHandlerFunc;
[GoMethodHost(typeof(lib_package.MapFunc<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMapFunc;
[GoMethodHost(typeof(lib_package.Named<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamed;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛHandlerFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Serve(this HandlerFunc h, nint v) => lib_package.Serve⁔(h, v);
}
partial class libᴛMapFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T Map<T>(this MapFunc<T> f, T v) => lib_package.Map⁔<T>(f, v);
}
partial class libᴛNamed {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Label<T, TΔStringer>(this Named<T, TΔStringer> n) where TΔStringer : struct, fmtꓸStringerΔshape<T> => lib_package.Label⁔<T, TΔStringer>(n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Put<T, TΔStringer>(this ref Named<T, TΔStringer> n, T v) where TΔStringer : struct, fmtꓸStringerΔshape<T> => lib_package.Put⁔<T, TΔStringer>(ref n, v);
}
// </MethodForwarders>
