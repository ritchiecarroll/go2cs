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
global using v1ꓸLabels = go.map<go.@string, go.@string>;
// </ImportedTypeAliases>

using go;
using static go.WitnessForeignMethodHost.client.tools.cache_package;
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
[assembly: GoImplement<TypedResourceEventHandlerFuncs<ж<go.WitnessForeignMethodHost.api.core.v1_package.Pod>, v1ꓸPodжObjectΔshape>, TypedResourceEventHandler<ж<go.WitnessForeignMethodHost.api.core.v1_package.Pod>, v1ꓸPodжObjectΔshape>>]
[assembly: GoImplement<TypedResourceEventHandlerFuncs<ж<go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>, TypedResourceEventHandler<ж<go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>>]
[assembly: GoImplement<typedResourceEventHandler<ж<go.WitnessForeignMethodHost.api.core.v1_package.Pod>, v1ꓸPodжObjectΔshape>, ResourceEventHandler>(Pointer = true)]
[assembly: GoImplement<typedResourceEventHandler<ж<go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>, ResourceEventHandler>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.WitnessForeignMethodHost.api.core.v1_package.Pod))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("cache.go", "cache.cs", "ABEuAAwYooKClKjCgpQADxqigriigrj8lKKmooKClKiClKa02IKCgpamtNiClIKUgqQ=", "99-101:1;102-102:2;114-116:3;117-117:4")]
// </GoSourcePositionMaps>

namespace go.WitnessForeignMethodHost.client.tools;

using go.WitnessForeignMethodHost.api.core;
using go.WitnessForeignMethodHost.apimachinery.meta;
using static go.WitnessForeignMethodHost.client.tools.cache_package;

[GoPackage("cache")]
public static partial class cache_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct tombstone {}
    [GoTypeArgs("T")] internal partial struct typedResourceEventHandler<T, TΔObject> {}
    public partial interface Object {}
    public partial interface ResourceEventHandler {}
    public partial interface TypedResourceEventHandler<T, TΔObject> {}
    [GoTypeArgs("T")] [GoValueClone("OptionalObj")] public partial struct DeletedObject<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct TypedResourceEventHandlerFuncs<T, TΔObject> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ObjectΔshape<T> { static abstract @string GetName(T self); static abstract @string GetNamespace(T self); }
    public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { static global::System.Func<T, @string> ᴛGetName; public static @string GetName(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetName, typeof(T), "GetName")(self); static global::System.Func<T, @string> ᴛGetNamespace; public static @string GetNamespace(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetNamespace, typeof(T), "GetNamespace")(self); }
    public readonly partial struct ObjectΔshapeOf<T> : ObjectΔshape<T> where T : Object { public static @string GetName(T self) => self.GetName(); public static @string GetNamespace(T self) => self.GetNamespace(); }
    public readonly partial struct v1ꓸObjectMetaжObjectΔshape : ObjectΔshape<ж<global::go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta>> { public static @string GetName(ж<global::go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta> self) => self.GetName(); public static @string GetNamespace(ж<global::go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta> self) => self.GetNamespace(); }
    public readonly partial struct v1ꓸPodжObjectΔshape : ObjectΔshape<ж<global::go.WitnessForeignMethodHost.api.core.v1_package.Pod>> { public static @string GetName(ж<global::go.WitnessForeignMethodHost.api.core.v1_package.Pod> self) => self.GetName(); public static @string GetNamespace(ж<global::go.WitnessForeignMethodHost.api.core.v1_package.Pod> self) => self.GetNamespace(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cache_package.DeletedObject<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛDeletedObject;
[GoMethodHost(typeof(cache_package.TypedResourceEventHandlerFuncs<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛTypedResourceEventHandlerFuncs;
[GoMethodHost(typeof(cache_package.tombstone)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛtombstone;
[GoMethodHost(typeof(cache_package.typedResourceEventHandler<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cacheᴛtypedResourceEventHandler;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cacheᴛDeletedObject {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string GetName<T, TΔObject>(this DeletedObject<T, TΔObject> d) where TΔObject : struct, ObjectΔshape<T> => cache_package.GetName⁔<T, TΔObject>(d);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string GetKey<T, TΔObject>(this DeletedObject<T, TΔObject> d) where TΔObject : struct, ObjectΔshape<T> => cache_package.GetKey⁔<T, TΔObject>(d);
}
partial class cacheᴛTypedResourceEventHandlerFuncs {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnAdd<T, TΔObject>(this TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnAdd⁔<T, TΔObject>(r, obj);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnDelete<T, TΔObject>(this TypedResourceEventHandlerFuncs<T, TΔObject> r, DeletedObject<T, TΔObject> obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnDelete⁔<T, TΔObject>(r, obj);
}
partial class cacheᴛtombstone {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string GetName(this ref tombstone t) => cache_package.GetName⁔(ref t);
}
partial class cacheᴛtypedResourceEventHandler {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void OnAdd<T, TΔObject>(this ref typedResourceEventHandler<T, TΔObject> h, any obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnAdd⁔<T, TΔObject>(ref h, obj);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void OnDelete<T, TΔObject>(this ref typedResourceEventHandler<T, TΔObject> h, any obj) where TΔObject : struct, ObjectΔshape<T> => cache_package.OnDelete⁔<T, TΔObject>(ref h, obj);
}
// </MethodForwarders>
