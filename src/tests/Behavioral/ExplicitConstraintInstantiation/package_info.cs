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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "count_T")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b4e20696e747d7d", "Nested_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "Nested_R0_In")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "Anon_R0")]
[assembly: GoInlineConstraintLift("count", 0, "count_T")]
[assembly: GoInlineConstraintLift("inline", 1, "inline_T")]
[assembly: GoInlineConstraintLift("inlineS", 1, "inlineS_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<item, go.ExplicitConstraintInstantiation.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<val, both>]
[assembly: GoImplement<val, embeds>]
[assembly: GoImplement<val, lesser<val>>]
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
[assembly: GoPositionMap("ExplicitConstraintInstantiation.go", "ExplicitConstraintInstantiation.cs", "AAwWlqKC5pQACQSCgoKmgpaCgpaWgoKWgqKC9II=")]
[assembly: GoPositionMap("widened.go", "widened.cs", "AAwWgICi2sKClOjCgpSqgoKCgg==")]
[assembly: GoPositionMap("zero.go", "zero.cs", "AB0uooKUlIK4gpSAgKSAgKSigoKCpqKCopSmwoKUpqCAoqCAosKCgpSogICkwoKCgpQACgrSgoKm0oKC5sKCggAGEMKCgqiggIAACBCClKCAosCAoqCAgKKAgKKggKSigoKUpqqCgoKCgoKCgoKCgoKCgoKCgoKCgoKSkpI=")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface both {}
    internal partial interface cmp {}
    internal partial interface count_T {}
    internal partial interface embeds {}
    internal partial interface inlineS_T<E> {}
    internal partial interface inline_T<E> {}
    internal partial interface lesser<T> {}
    internal partial interface mover<T> {}
    internal partial interface named<E> {}
    internal partial interface namer {}
    internal partial struct item {}
    internal partial struct pod {}
    internal partial struct steps {}
    internal partial struct val {}
    public partial struct Anon_R0 {}
    public partial struct Nested_R0 {}
    public partial struct Nested_R0_In {}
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
    internal interface bothΔshape<T> { static abstract nint Extra(T self); static abstract @string Name(T self); }
    internal interface cmpΔshape<T> { static abstract bool Take(T self, nint p0); }
    internal interface count_TΔshape<T> { static abstract nint Len(T self); }
    internal interface embedsΔshape<T> : namerΔshape<T> { static abstract nint Extra(T self); }
    internal interface inlineS_TΔshape<T, E> { static abstract bool Take(T self, E p0); }
    internal interface inline_TΔshape<T, E> { static abstract bool Take(T self, E p0); }
    internal interface lesserΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); static abstract @string Name(TΔself self); }
    internal interface moverΔshape<TΔself, T> { static abstract T Move(TΔself self, T p0); }
    internal interface namedΔshape<T, E> { static abstract bool Take(T self, E p0); }
    internal interface namerΔshape<T> { static abstract @string Name(T self); }
    internal readonly partial struct bothΔshapeOf<T> : bothΔshape<T> where T : both { public static nint Extra(T self) => self.Extra(); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct cmpΔshapeOf<T> : cmpΔshape<T> where T : cmp { public static bool Take(T self, nint p0) => self.Take(p0); }
    internal readonly partial struct count_TΔshapeOf<T> : count_TΔshape<T> where T : count_T { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct embedsΔshapeOf<T> : embedsΔshape<T> where T : embeds { public static nint Extra(T self) => self.Extra(); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct inlineS_TΔshapeOf<T, E> : inlineS_TΔshape<T, E> where T : inlineS_T<E> { public static bool Take(T self, E p0) => self.Take(p0); }
    internal readonly partial struct inline_TΔshapeOf<T, E> : inline_TΔshape<T, E> where T : inline_T<E> { public static bool Take(T self, E p0) => self.Take(p0); }
    internal readonly partial struct lesserΔshapeOf<TΔself, T> : lesserΔshape<TΔself, T> where TΔself : lesser<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); public static @string Name(TΔself self) => self.Name(); }
    internal readonly partial struct moverΔshapeOf<TΔself, T> : moverΔshape<TΔself, T> where TΔself : mover<T> { public static T Move(TΔself self, T p0) => self.Move(p0); }
    internal readonly partial struct namedΔshapeOf<T, E> : namedΔshape<T, E> where T : named<E> { public static bool Take(T self, E p0) => self.Take(p0); }
    internal readonly partial struct namerΔshapeOf<T> : namerΔshape<T> where T : namer { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct podжbothΔshape : bothΔshape<ж<pod>> { public static nint Extra(ж<pod> self) => self.Extra(); public static @string Name(ж<pod> self) => self.Name(); }
    internal readonly partial struct podжcmpΔshape : cmpΔshape<ж<pod>> { public static bool Take(ж<pod> self, nint p0) => self.Take(p0); }
    internal readonly partial struct podжembedsΔshape : embedsΔshape<ж<pod>> { public static nint Extra(ж<pod> self) => self.Extra(); public static @string Name(ж<pod> self) => self.Name(); }
    internal readonly partial struct podжinlineS_TΔshape : inlineS_TΔshape<ж<pod>, nint> { public static bool Take(ж<pod> self, nint p0) => self.Take(p0); }
    internal readonly partial struct podжinline_TΔshape : inline_TΔshape<ж<pod>, nint> { public static bool Take(ж<pod> self, nint p0) => self.Take(p0); }
    internal readonly partial struct podжlesserΔshape : lesserΔshape<ж<pod>, ж<pod>> { public static bool Less(ж<pod> self, ж<pod> p0) => self.Less(p0); public static @string Name(ж<pod> self) => self.Name(); }
    internal readonly partial struct podжnamedΔshape : namedΔshape<ж<pod>, nint> { public static bool Take(ж<pod> self, nint p0) => self.Take(p0); }
    internal readonly partial struct podжnamerΔshape : namerΔshape<ж<pod>> { public static @string Name(ж<pod> self) => self.Name(); }
    internal readonly partial struct stepsжcount_TΔshape : count_TΔshape<ж<steps>> { public static nint Len(ж<steps> self) => self.Len(); }
    internal readonly partial struct stepsжmoverΔshape : moverΔshape<ж<steps>, item> { public static item Move(ж<steps> self, item p0) => self.Move(p0); }
    // </ShapeWitnesses>
}
