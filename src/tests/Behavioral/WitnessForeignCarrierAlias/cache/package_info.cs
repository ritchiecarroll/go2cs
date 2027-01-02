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
using static go.WitnessForeignCarrierAlias.cache_package;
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
[assembly: GoPositionMap("cache.go", "cache.cs", "AA4WkAAPGqKCuKKCuJD4oqbCgrjSgoKm")]
// </GoSourcePositionMaps>

namespace go.WitnessForeignCarrierAlias;

using static go.WitnessForeignCarrierAlias.cache_package;

[GoPackage("cache")]
public static partial class cache_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Object {}
    public partial interface TypedResourceEventHandler<T, TΔObject> {}
    [GoTypeArgs("T")] [GoValueClone("Obj")] public partial struct Item<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct TypedInformer<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct TypedResourceEventHandlerFuncs<T, TΔObject> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ObjectΔshape<T> { static abstract @string GetName(T self); }
    public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { static global::System.Func<T, @string> ᴛGetName; public static @string GetName(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetName, typeof(T), "GetName")(self); }
    public readonly partial struct ObjectΔshapeOf<T> : ObjectΔshape<T> where T : Object { public static @string GetName(T self) => self.GetName(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cache_package.Item<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛItem;
[GoMethodHost(typeof(cache_package.TypedInformer<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛTypedInformer;
[GoMethodHost(typeof(cache_package.TypedResourceEventHandlerFuncs<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛTypedResourceEventHandlerFuncs;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cacheᴛItem {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Key<T, TΔObject>(this Item<T, TΔObject> i) where TΔObject : struct, ObjectΔshape<T> => cache_package.Key⁔<T, TΔObject>(i);
}
partial class cacheᴛTypedInformer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddTypedEventHandler<T, TΔObject>(this ref TypedInformer<T, TΔObject> s, TypedResourceEventHandler<T, TΔObject> handler) where TΔObject : struct, ObjectΔshape<T> => cache_package.AddTypedEventHandler⁔<T, TΔObject>(ref s, handler);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Add<T, TΔObject>(this ref TypedInformer<T, TΔObject> s, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.Add⁔<T, TΔObject>(ref s, obj);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static slice<@string> /*keys*/ Delete<T, TΔObject>(this ref TypedInformer<T, TΔObject> s, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.Delete⁔<T, TΔObject>(ref s, obj);
}
partial class cacheᴛTypedResourceEventHandlerFuncs {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnAdd<T, TΔObject>(this TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnAdd⁔<T, TΔObject>(r, obj);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnDelete<T, TΔObject>(this TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnDelete⁔<T, TΔObject>(r, obj);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Item<T, TΔObject> Wrap<T, TΔObject>(this TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.Wrap⁔<T, TΔObject>(r, obj);
}
// </MethodForwarders>
