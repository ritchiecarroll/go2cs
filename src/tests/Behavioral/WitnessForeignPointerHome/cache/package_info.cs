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
using static go.WitnessForeignPointerHome.cache_package;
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
[assembly: GoImplement<HandlerFuncs<Named, ObjectΔshapeOf<Named>>, Handler<Named, ObjectΔshapeOf<Named>>>]
[assembly: GoImplement<HandlerFuncs<ж<go.WitnessForeignPointerHome.meta_package.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>, Handler<ж<go.WitnessForeignPointerHome.meta_package.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>>]
[assembly: GoImplement<Named, go.WitnessForeignPointerHome.cache_package.Object>]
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
[assembly: GoPositionMap("cache.go", "cache.cs", "ABoyooKClAAJEJSigriiggAKEsKCuMKCuoKCtrLGgpSCguyCAAcQwoKUqIKCkrLEggAIErKClKiCgg==", "73-73:1;75-75:2;76-76:3;110-110:1;111-111:2")]
// </GoSourcePositionMaps>

namespace go.WitnessForeignPointerHome;

using static go.WitnessForeignPointerHome.cache_package;

[GoPackage("cache")]
public static partial class cache_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Handler<T, TΔObject> {}
    public partial interface Object {}
    public partial interface Setter<T> {}
    [GoTypeArgs("T")] [GoValueClone("OptionalObj")] public partial struct DeletedObject<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct FilteringHandler<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct HandlerFuncs<T, TΔObject> {}
    public partial struct Named {}
    [GoTypeArgs("T")] public partial struct Wrapped<T, TΔObject> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ObjectΔshape<T> { static abstract @string GetName(T self); static abstract @string GetNamespace(T self); }
    public interface SetterΔshape<TΔself, T> { static abstract void SetNamespace(TΔself self, @string ns); }
    public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { static global::System.Func<T, @string> ᴛGetName; public static @string GetName(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetName, typeof(T), "GetName")(self); static global::System.Func<T, @string> ᴛGetNamespace; public static @string GetNamespace(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetNamespace, typeof(T), "GetNamespace")(self); }
    public readonly partial struct ObjectΔshapeOf<T> : ObjectΔshape<T> where T : Object { public static @string GetName(T self) => self.GetName(); public static @string GetNamespace(T self) => self.GetNamespace(); }
    public readonly partial struct SetterΔshapeDyn<TΔself, T> : SetterΔshape<TΔself, T> { static global::System.Action<TΔself, @string> ᴛSetNamespace; public static void SetNamespace(TΔself self, @string ns) => global::go.golib.GoShapeWitness.Bind(ref ᴛSetNamespace, typeof(TΔself), "SetNamespace")(self, ns); }
    public readonly partial struct SetterΔshapeOf<TΔself, T> : SetterΔshape<TΔself, T> where TΔself : Setter<T> { public static void SetNamespace(TΔself self, @string ns) => self.SetNamespace(ns); }
    public readonly partial struct metaꓸObjectMetaжObjectΔshape : ObjectΔshape<ж<global::go.WitnessForeignPointerHome.meta_package.ObjectMeta>> { public static @string GetName(ж<global::go.WitnessForeignPointerHome.meta_package.ObjectMeta> self) => self.GetName(); public static @string GetNamespace(ж<global::go.WitnessForeignPointerHome.meta_package.ObjectMeta> self) => self.GetNamespace(); }
    public readonly partial struct metaꓸObjectMetaжSetterΔshape : SetterΔshape<ж<global::go.WitnessForeignPointerHome.meta_package.ObjectMeta>, global::go.WitnessForeignPointerHome.meta_package.ObjectMeta> { public static void SetNamespace(ж<global::go.WitnessForeignPointerHome.meta_package.ObjectMeta> self, @string ns) => self.SetNamespace(ns); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cache_package.DeletedObject<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛDeletedObject;
[GoMethodHost(typeof(cache_package.FilteringHandler<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛFilteringHandler;
[GoMethodHost(typeof(cache_package.HandlerFuncs<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛHandlerFuncs;
[GoMethodHost(typeof(cache_package.Named)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛNamed;
[GoMethodHost(typeof(cache_package.Wrapped<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛWrapped;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cacheᴛDeletedObject {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string GetName<T, TΔObject>(this DeletedObject<T, TΔObject> d) where TΔObject : struct, ObjectΔshape<T> => cache_package.GetName⁔<T, TΔObject>(d);
}
partial class cacheᴛFilteringHandler {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnAdd<T, TΔObject>(this FilteringHandler<T, TΔObject> r, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnAdd⁔<T, TΔObject>(r, obj);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnDelete<T, TΔObject>(this FilteringHandler<T, TΔObject> r, DeletedObject<T, TΔObject> obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnDelete⁔<T, TΔObject>(r, obj);
}
partial class cacheᴛHandlerFuncs {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnAdd<T, TΔObject>(this HandlerFuncs<T, TΔObject> r, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnAdd⁔<T, TΔObject>(r, obj);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnDelete<T, TΔObject>(this HandlerFuncs<T, TΔObject> r, DeletedObject<T, TΔObject> obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnDelete⁔<T, TΔObject>(r, obj);
}
partial class cacheᴛNamed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetName(this Named n) => cache_package.GetName⁔(n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetNamespace(this Named n) => cache_package.GetNamespace⁔(n);
}
partial class cacheᴛWrapped {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Add<T, TΔObject>(this Wrapped<T, TΔObject> w, params variadic<T> objsʗp) where TΔObject : struct, ObjectΔshape<T> => cache_package.Add⁔<T, TΔObject>(w, objsʗp);
}
// </MethodForwarders>
