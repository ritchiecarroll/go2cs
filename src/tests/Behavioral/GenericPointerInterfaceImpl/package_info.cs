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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<curve<ж<p224>, p224жpointΔshape>, Curve>(Pointer = true)]
[assembly: GoImplement<curve<ж<p384>, p384жpointΔshape>, Curve>(Pointer = true)]
[assembly: GoImplement<p224, point<p224>>(ConstraintProxy = true)]
[assembly: GoImplement<p384, point<p384>>(ConstraintProxy = true)]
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
[assembly: GoPositionMap("GenericPointerInterfaceImpl.go", "GenericPointerInterfaceImpl.cs", "ABA0kqCilNiSoKKUABAmkJSQlqKoooKCAAIWwqqigoKmgoKYgpSClII=")]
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
    internal partial interface point<T> {}
    [GoTypeArgs("Point")] [GoValueClone("@base")] internal partial struct curve<Point, PointΔpoint> {}
    internal partial struct p224 {}
    internal partial struct p384 {}
    public partial interface Curve {}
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
    internal interface pointΔshape<TΔself, T> { static abstract T combine(TΔself self, T p0); static abstract @string label(TΔself self); static abstract (T, error) restore(TΔself self, slice<byte> p0); }
    internal readonly partial struct p224жpointΔshape : pointΔshape<ж<p224>, ж<p224>> { public static ж<p224> combine(ж<p224> self, ж<p224> p0) => self.combine(p0); public static @string label(ж<p224> self) => self.label(); public static (ж<p224>, error) restore(ж<p224> self, slice<byte> p0) => self.restore(p0); }
    internal readonly partial struct p384жpointΔshape : pointΔshape<ж<p384>, ж<p384>> { public static ж<p384> combine(ж<p384> self, ж<p384> p0) => self.combine(p0); public static @string label(ж<p384> self) => self.label(); public static (ж<p384>, error) restore(ж<p384> self, slice<byte> p0) => self.restore(p0); }
    internal readonly partial struct pointΔshapeOf<TΔself, T> : pointΔshape<TΔself, T> where TΔself : point<T> { public static T combine(TΔself self, T p0) => self.combine(p0); public static @string label(TΔself self) => self.label(); public static (T, error) restore(TΔself self, slice<byte> p0) => self.restore(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
