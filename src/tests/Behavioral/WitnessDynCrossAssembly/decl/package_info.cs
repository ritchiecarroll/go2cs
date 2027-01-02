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
using static go.WitnessDynCrossAssembly.decl_package;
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
[assembly: GoImplement<L, go.WitnessDynCrossAssembly.decl_package.Object>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(L))]
[assembly: GoFieldAccess(typeof(local))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("decl.go", "decl.cs", "AA4cwoKClKiQAAsUkJSigoKU7tqUgoKCgoKCgoKClA==")]
[assembly: GoPositionMap("fill.go", "fill.cs", "AAwU0oKClKaW")]
// </GoSourcePositionMaps>

namespace go.WitnessDynCrossAssembly;

using static go.WitnessDynCrossAssembly.decl_package;

[GoPackage("decl")]
public static partial class decl_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoBoxViews] internal partial struct local {}
    public partial interface Object {}
    public partial interface Setter<T> {}
    public partial interface named {}
    [GoTypeArgs("C")] [GoValueClone("last")] public partial struct Applier<C, CΔnamed> {}
    [GoBoxViews] public partial struct L {}
    [GoTypeArgs("T")] public partial struct Store<T, TΔObject> {}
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
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct localжObjectΔshape : ObjectΔshape<ж<local>> { public static ж<@string> GetName(ж<local> self) => self.GetName(); }
    internal readonly partial struct localжnamedΔshape : namedΔshape<ж<local>> { public static ж<@string> GetName(ж<local> self) => self.GetName(); }
    public interface ObjectΔshape<T> { static abstract ж<@string> GetName(T self); }
    public interface SetterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
    public interface namedΔshape<T> { static abstract ж<@string> GetName(T self); }
    public readonly partial struct LжObjectΔshape : ObjectΔshape<ж<L>> { public static ж<@string> GetName(ж<L> self) => self.GetName(); }
    public readonly partial struct LжSetterΔshape : SetterΔshape<ж<L>, L> { public static void Set(ж<L> self, @string p0) => self.Set(p0); }
    public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { static global::System.Func<T, ж<@string>> ᴛGetName; public static ж<@string> GetName(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetName, typeof(T), "GetName")(self); }
    public readonly partial struct ObjectΔshapeOf<T> : ObjectΔshape<T> where T : Object { public static ж<@string> GetName(T self) => self.GetName(); }
    public readonly partial struct SetterΔshapeDyn<TΔself, T> : SetterΔshape<TΔself, T> { static global::System.Action<TΔself, @string> ᴛSet; public static void Set(TΔself self, @string p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛSet, typeof(TΔself), "Set")(self, p0); }
    public readonly partial struct SetterΔshapeOf<TΔself, T> : SetterΔshape<TΔself, T> where TΔself : Setter<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct namedΔshapeDyn<T> : namedΔshape<T> { static global::System.Func<T, ж<@string>> ᴛGetName; public static ж<@string> GetName(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetName, typeof(T), "GetName")(self); }
    public readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static ж<@string> GetName(T self) => self.GetName(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(decl_package.Applier<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class declᴛApplier;
[GoMethodHost(typeof(decl_package.L)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class declᴛL;
[GoMethodHost(typeof(decl_package.Store<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class declᴛStore;
[GoMethodHost(typeof(decl_package.local)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class declᴛlocal;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class declᴛApplier {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Apply<C, CΔnamed>(this ref Applier<C, CΔnamed> a, C c) where CΔnamed : struct, namedΔshape<C> => decl_package.Apply⁔<C, CΔnamed>(ref a, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Same<C, CΔnamed>(this ref Applier<C, CΔnamed> a, C c) where CΔnamed : struct, namedΔshape<C> => decl_package.Same⁔<C, CΔnamed>(ref a, c);
}
partial class declᴛL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<@string> GetName(this ж<L> Ꮡl) => decl_package.GetName⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref L l, @string s) => decl_package.Set⁔(ref l, s);
}
partial class declᴛStore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add<T, TΔObject>(this ref Store<T, TΔObject> s, T t) where TΔObject : struct, ObjectΔshape<T> => decl_package.Add⁔<T, TΔObject>(ref s, t);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static slice<@string> Names<T, TΔObject>(this ref Store<T, TΔObject> s) where TΔObject : struct, ObjectΔshape<T> => decl_package.Names⁔<T, TΔObject>(ref s);
}
partial class declᴛlocal {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<@string> GetName(this ж<local> Ꮡl) => decl_package.GetName⁔(Ꮡl);
}
// </MethodForwarders>
