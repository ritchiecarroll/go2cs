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
[assembly: GoImplement<Impl, Base>(Pointer = true)]
[assembly: GoImplement<Impl, Constrained<Impl>>(ConstraintProxy = true)]
[assembly: GoImplement<Impl, Middle>(Pointer = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "AB1ygoKUgoKmlsKElpKmlAACEsKCAAIWwoKmgoKUlIIAAhSUgqY=", "75-77:1;79-79:2;114-116:1;127-129:2")]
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
    public partial interface Base {}
    public partial interface Constrained<T> {}
    public partial interface Middle {}
    public partial struct Impl {}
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
    public interface BaseΔshape<T> { static abstract @string Name(T self); }
    public interface ConstrainedΔshape<TΔself, T> : MiddleΔshape<TΔself> { static abstract T Clone(TΔself self); static abstract bool Each(TΔself self, @string label, Action<T> f); static abstract T Pick(TΔself self, Func<T> gen); }
    public interface MiddleΔshape<T> : BaseΔshape<T> { static abstract nint Size(T self); }
    public readonly partial struct BaseΔshapeOf<T> : BaseΔshape<T> where T : Base { public static @string Name(T self) => self.Name(); }
    public readonly partial struct ConstrainedΔshapeOf<TΔself, T> : ConstrainedΔshape<TΔself, T> where TΔself : Constrained<T> { public static T Clone(TΔself self) => self.Clone(); public static bool Each(TΔself self, @string label, Action<T> f) => self.Each(label, f); public static @string Name(TΔself self) => self.Name(); public static T Pick(TΔself self, Func<T> gen) => self.Pick(gen); public static nint Size(TΔself self) => self.Size(); }
    public readonly partial struct ImplжConstrainedΔshape : ConstrainedΔshape<ж<Impl>, ж<Impl>> { public static ж<Impl> Clone(ж<Impl> self) => self.Clone(); public static bool Each(ж<Impl> self, @string label, Action<ж<Impl>> f) => self.Each(label, f); public static @string Name(ж<Impl> self) => self.Name(); public static ж<Impl> Pick(ж<Impl> self, Func<ж<Impl>> gen) => self.Pick(gen); public static nint Size(ж<Impl> self) => self.Size(); }
    public readonly partial struct MiddleΔshapeOf<T> : MiddleΔshape<T> where T : Middle { public static @string Name(T self) => self.Name(); public static nint Size(T self) => self.Size(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
