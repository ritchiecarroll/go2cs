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
[assembly: GoInlineConstraintLift("Describe", 0, "Describe_N")]
[assembly: GoInlineConstraintLift("Pointee", 0, "Pointee_N")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Lit, Node>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Lit))]
[assembly: GoFieldAccess(typeof(go.UnwitnessedPointerMethodNearMiss.upmlib_package.Item))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABAylJSCgpQAChyygoKosgAJCLiCggAJCLimlpCUhIKCgpaCgpaCmIKCgoKYgoKCgoKC")]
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
    public partial interface Bumper<S> {}
    public partial interface Describe_N<S> {}
    public partial interface Node {}
    public partial interface Pointee_N<S> {}
    [GoBoxViews] public partial struct Lit {}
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
    public interface BumperΔshape<T, S> : NodeΔshape<T> { static abstract void Bump(T self); }
    public interface Describe_NΔshape<T, S> : NodeΔshape<T> {  }
    public interface NodeΔshape<T> { static abstract nint Pos(T self); }
    public interface Pointee_NΔshape<T, S> : NodeΔshape<T> {  }
    public readonly partial struct BumperΔshapeOf<T, S> : BumperΔshape<T, S> where T : Bumper<S> { public static void Bump(T self) => self.Bump(); public static nint Pos(T self) => self.Pos(); }
    public readonly partial struct Describe_NΔshapeOf<T, S> : Describe_NΔshape<T, S> where T : Describe_N<S> { public static nint Pos(T self) => self.Pos(); }
    public readonly partial struct LitжBumperΔshape : BumperΔshape<ж<Lit>, Lit> { public static void Bump(ж<Lit> self) => self.Bump(); public static nint Pos(ж<Lit> self) => self.Pos(); }
    public readonly partial struct LitжDescribe_NΔshape : Describe_NΔshape<ж<Lit>, Lit> { public static nint Pos(ж<Lit> self) => self.Pos(); }
    public readonly partial struct LitжPointee_NΔshape : Pointee_NΔshape<ж<Lit>, Lit> { public static nint Pos(ж<Lit> self) => self.Pos(); }
    public readonly partial struct NodeΔshapeOf<T> : NodeΔshape<T> where T : Node { public static nint Pos(T self) => self.Pos(); }
    public readonly partial struct Pointee_NΔshapeOf<T, S> : Pointee_NΔshape<T, S> where T : Pointee_N<S> { public static nint Pos(T self) => self.Pos(); }
    // </ShapeWitnesses>
}
