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
using static go.PointerArgumentContainers.lib_package;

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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "Hold_T")]
[assembly: GoInlineConstraintLift("Func", 0, "Func_T")]
[assembly: GoInlineConstraintLift("Hold", 0, "Hold_T")]
[assembly: GoInlineConstraintLift("Min", 1, "Min_E")]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAgKwoKigoKUgqbkwOLAAAoKoICiopSk", "19-19:1")]
[assembly: GoPositionMap("siblings.go", "siblings.cs", "AAgOsICi0oKUlNKClIKUsoKksICi0ICi0KKwgsKClAAKCrKCooKmlLKCgqb6sIA=", "22-22:1")]
// </GoSourcePositionMaps>

namespace go.PointerArgumentContainers;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Eq<T> {}
    public partial interface Func_T {}
    public partial interface Hold_T {}
    public partial interface Lesser<T> {}
    public partial interface Min_E<E> {}
    public partial interface Named {}
    public partial interface Outer<T> {}
    public partial interface SliceOf<E> {}
    public partial struct List<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface EqΔshape<TΔself, T> { static abstract bool Equal(TΔself self, T p0); }
    public interface Func_TΔshape<T> { static abstract @string Name(T self); }
    public interface Hold_TΔshape<T> { static abstract @string Name(T self); }
    public interface LesserΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    public interface Min_EΔshape<T, E> { static abstract bool Less(T self, E p0); }
    public interface NamedΔshape<T> { static abstract @string Name(T self); }
    public readonly partial struct EqΔshapeDyn<TΔself, T> : EqΔshape<TΔself, T> { static global::System.Func<TΔself, T, bool> ᴛEqual; public static bool Equal(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛEqual, typeof(TΔself), "Equal")(self, p0); }
    public readonly partial struct EqΔshapeOf<TΔself, T> : EqΔshape<TΔself, T> where TΔself : Eq<T> { public static bool Equal(TΔself self, T p0) => self.Equal(p0); }
    public readonly partial struct Func_TΔshapeDyn<T> : Func_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Func_TΔshapeOf<T> : Func_TΔshape<T> where T : Func_T { public static @string Name(T self) => self.Name(); }
    public readonly partial struct Hold_TΔshapeDyn<T> : Hold_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Hold_TΔshapeOf<T> : Hold_TΔshape<T> where T : Hold_T { public static @string Name(T self) => self.Name(); }
    public readonly partial struct LesserΔshapeDyn<TΔself, T> : LesserΔshape<TΔself, T> { static global::System.Func<TΔself, T, bool> ᴛLess; public static bool Less(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLess, typeof(TΔself), "Less")(self, p0); }
    public readonly partial struct LesserΔshapeOf<TΔself, T> : LesserΔshape<TΔself, T> where TΔself : Lesser<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    public readonly partial struct Min_EΔshapeDyn<T, E> : Min_EΔshape<T, E> { static global::System.Func<T, E, bool> ᴛLess; public static bool Less(T self, E p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLess, typeof(T), "Less")(self, p0); }
    public readonly partial struct Min_EΔshapeOf<T, E> : Min_EΔshape<T, E> where T : Min_E<E> { public static bool Less(T self, E p0) => self.Less(p0); }
    public readonly partial struct NamedΔshapeDyn<T> : NamedΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct NamedΔshapeOf<T> : NamedΔshape<T> where T : Named { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}
