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
using static go.main_package;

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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "size_T")]
[assembly: GoInlineConstraintLift("double", 0, "double_T")]
[assembly: GoInlineConstraintLift("size", 0, "size_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(go.InterfaceByMethodsConstraint.lib_package.Eq<,>), typeof(go.InterfaceByMethodsConstraint.lib_package.Comparator<>), Pointer = true, InterfaceArguments = new[] { 0 })]
[assembly: GoImplement<@base, State>(Pointer = true)]
[assembly: GoImplement<end, State>(Pointer = true)]
[assembly: GoImplement<hidden, ider>]
[assembly: GoImplement<list, go.InterfaceByMethodsConstraint.lib_package.Size_T>]
[assembly: GoImplement<list, size_T>]
[assembly: GoImplement<tok, hidden>]
[assembly: GoImplement<tok, ider>]
[assembly: GoImplement<words, double_T>]
[assembly: GoImplement<words, list>]
[assembly: GoImplement<words, size_T>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(eq<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA4iwoKUAAwWgoKCggAHEAAMEsCAosKClObSgpQACRKC1JCUAAkQgtiQlJSCgoKCgoKCgoKCgoKCgJKCgg==", "109-109:1", "", "", "", "151:40,152:9")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface coll<T> {}
    internal partial interface double_T {}
    internal partial interface hidden {}
    internal partial interface ider {}
    internal partial interface list {}
    internal partial interface rtype<T> {}
    internal partial interface size_T {}
    internal partial struct @base {}
    internal partial struct end {}
    [GoTypeArgs("T")] internal partial struct eq<T, TΔcoll> {}
    internal partial struct tok {}
    internal partial struct words {}
    public partial interface State {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface collΔshape<TΔself, T> { static abstract bool ΔEquals(TΔself self, InterfaceByMethodsConstraint.lib_package.Collectable<T> p0); static abstract nint Hash(TΔself self); }
    internal interface double_TΔshape<T> { static abstract nint Len(T self); }
    internal interface iderΔshape<T> { static abstract nint id(T self); }
    internal interface rtypeΔshape<TΔself, T> { static abstract T Elem(TΔself self); static abstract reflect_package.Kind Kind(TΔself self); }
    internal interface size_TΔshape<T> { static abstract nint Len(T self); }
    internal readonly partial struct @baseжdouble_TΔshape : double_TΔshape<ж<@base>> { public static nint Len(ж<@base> self) => self.Len(); }
    internal readonly partial struct StateᴠcollΔshape : collΔshape<State, State> { public static bool ΔEquals(State self, InterfaceByMethodsConstraint.lib_package.Collectable<State> p0) => self.ΔEquals(p0); public static nint Hash(State self) => self.Hash(); }
    internal readonly partial struct collΔshapeOf<TΔself, T> : collΔshape<TΔself, T> where TΔself : coll<T> { public static bool ΔEquals(TΔself self, InterfaceByMethodsConstraint.lib_package.Collectable<T> p0) => self.ΔEquals(p0); public static nint Hash(TΔself self) => self.Hash(); }
    internal readonly partial struct double_TΔshapeOf<T> : double_TΔshape<T> where T : double_T { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct hiddenᴠiderΔshape : iderΔshape<hidden> { public static nint id(hidden self) => self.id(); }
    internal readonly partial struct iderΔshapeOf<T> : iderΔshape<T> where T : ider { public static nint id(T self) => self.id(); }
    internal readonly partial struct listᴠdouble_TΔshape : double_TΔshape<list> { public static nint Len(list self) => self.Len(); }
    internal readonly partial struct listᴠsize_TΔshape : size_TΔshape<list> { public static nint Len(list self) => self.Len(); }
    internal readonly partial struct reflectꓸTypeᴠrtypeΔshape : rtypeΔshape<global::go.reflect_package.Type, global::go.reflect_package.Type> { public static global::go.reflect_package.Type Elem(global::go.reflect_package.Type self) => self.Elem(); public static global::go.reflect_package.Kind Kind(global::go.reflect_package.Type self) => self.Kind(); }
    internal readonly partial struct rtypeΔshapeOf<TΔself, T> : rtypeΔshape<TΔself, T> where TΔself : rtype<T> { public static T Elem(TΔself self) => self.Elem(); public static reflect_package.Kind Kind(TΔself self) => self.Kind(); }
    internal readonly partial struct size_TΔshapeOf<T> : size_TΔshape<T> where T : size_T { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct size_TΔshapeViadouble_T<T, W> : size_TΔshape<T> where W : struct, double_TΔshape<T> { public static nint Len(T self) => W.Len(self); }
    // </ShapeWitnesses>
}
