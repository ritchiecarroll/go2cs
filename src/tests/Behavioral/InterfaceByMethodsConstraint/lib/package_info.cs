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
using static go.InterfaceByMethodsConstraint.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "Size_T")]
[assembly: GoInlineConstraintLift("Size", 0, "Size_T")]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABMgwKKQ7qKmooKigqaC5pDYwqKCpg==")]
// </GoSourcePositionMaps>

namespace go.InterfaceByMethodsConstraint;

using static go.InterfaceByMethodsConstraint.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Collectable<T> {}
    public partial interface Comparator<T> {}
    public partial interface Lener {}
    public partial interface Size_T {}
    [GoTypeArgs("T")] public partial struct Eq<T, TΔCollectable> {}
    public partial struct Store<T, C> {}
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
    public interface CollectableΔshape<TΔself, T> { static abstract bool ΔEquals(TΔself self, Collectable<T> other); static abstract nint Hash(TΔself self); }
    public interface ComparatorΔshape<TΔself, T> { static abstract bool Equals2(TΔself self, T p0, T p1); static abstract nint Hash1(TΔself self, T o); }
    public interface LenerΔshape<T> { static abstract nint Len(T self); }
    public readonly partial struct CollectableΔshapeDyn<TΔself, T> : CollectableΔshape<TΔself, T> { static global::System.Func<TΔself, Collectable<T>, bool> ᴛΔEquals; public static bool ΔEquals(TΔself self, Collectable<T> other) => global::go.golib.GoShapeWitness.Bind(ref ᴛΔEquals, typeof(TΔself), "ΔEquals")(self, other); static global::System.Func<TΔself, nint> ᴛHash; public static nint Hash(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛHash, typeof(TΔself), "Hash")(self); }
    public readonly partial struct CollectableΔshapeOf<TΔself, T> : CollectableΔshape<TΔself, T> where TΔself : Collectable<T> { public static bool ΔEquals(TΔself self, Collectable<T> other) => self.ΔEquals(other); public static nint Hash(TΔself self) => self.Hash(); }
    public readonly partial struct ComparatorΔshapeDyn<TΔself, T> : ComparatorΔshape<TΔself, T> { static global::System.Func<TΔself, T, T, bool> ᴛEquals2; public static bool Equals2(TΔself self, T p0, T p1) => global::go.golib.GoShapeWitness.Bind(ref ᴛEquals2, typeof(TΔself), "Equals2")(self, p0, p1); static global::System.Func<TΔself, T, nint> ᴛHash1; public static nint Hash1(TΔself self, T o) => global::go.golib.GoShapeWitness.Bind(ref ᴛHash1, typeof(TΔself), "Hash1")(self, o); }
    public readonly partial struct ComparatorΔshapeOf<TΔself, T> : ComparatorΔshape<TΔself, T> where TΔself : Comparator<T> { public static bool Equals2(TΔself self, T p0, T p1) => self.Equals2(p0, p1); public static nint Hash1(TΔself self, T o) => self.Hash1(o); }
    public readonly partial struct LenerΔshapeDyn<T> : LenerΔshape<T> { static global::System.Func<T, nint> ᴛLen; public static nint Len(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLen, typeof(T), "Len")(self); }
    public readonly partial struct LenerΔshapeOf<T> : LenerΔshape<T> where T : Lener { public static nint Len(T self) => self.Len(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Eq<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛEq;
[GoMethodHost(typeof(lib_package.Store<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStore;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛEq {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equals2<T, TΔCollectable>(this ref Eq<T, TΔCollectable> c, T a, T b) where TΔCollectable : struct, CollectableΔshape<T, T> => lib_package.Equals2⁔<T, TΔCollectable>(ref c, a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Hash1<T, TΔCollectable>(this ref Eq<T, TΔCollectable> c, T o) where TΔCollectable : struct, CollectableΔshape<T, T> => lib_package.Hash1⁔<T, TΔCollectable>(ref c, o);
}
partial class libᴛStore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (T, bool) Put<T, C>(this ref Store<T, C> s, T v) => lib_package.Put⁔<T, C>(ref s, v);
}
// </MethodForwarders>
