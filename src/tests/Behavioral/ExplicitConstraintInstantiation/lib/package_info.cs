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
using static go.ExplicitConstraintInstantiation.lib_package;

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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "Count_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "Boxed_T")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "Pair_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4220696e747d", "Both_R0")]
[assembly: GoDynamicTypeLift("7374727563747b496e204578706c69636974436f6e73747261696e74496e7374616e74696174696f6e2f6c69622e68696464656e7d", "Mentions_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4b20696e747d", "Keyed_R0")]
[assembly: GoDynamicTypeLift("7374727563747b5020696e747d", "Ptr_R0")]
[assembly: GoDynamicTypeLift("7374727563747b5120696e747d", "Shared_R0")]
[assembly: GoDynamicTypeLift("7374727563747b5220696e747d", "Rows_R0")]
[assembly: GoInlineConstraintLift("Boxed", 0, "Boxed_T")]
[assembly: GoInlineConstraintLift("Count", 0, "Count_T")]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAgMooKClKiQ1IKC6AAJCtTU1NTU2sKClOjCgpSogICmwoKCopTogoKCgoKU")]
// </GoSourcePositionMaps>

namespace go.ExplicitConstraintInstantiation;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct helper_v {}
    public partial interface Boxed_T {}
    public partial interface Count_T {}
    public partial interface Mover<T> {}
    public partial interface Namer {}
    public partial struct Both_R0 {}
    public partial struct Keyed_R0 {}
    public partial struct Mentions_R0 {}
    public partial struct Pair_R0 {}
    public partial struct Ptr_R0 {}
    public partial struct Rows_R0 {}
    public partial struct Shared_R0 {}
    public partial struct hidden {}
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
    public interface Count_TΔshape<T> { static abstract nint Len(T self); }
    public interface MoverΔshape<TΔself, T> { static abstract T Move(TΔself self, T p0); }
    public interface NamerΔshape<T> { static abstract @string Name(T self); }
    public readonly partial struct Count_TΔshapeDyn<T> : Count_TΔshape<T> { static global::System.Func<T, nint> ᴛLen; public static nint Len(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLen, typeof(T), "Len")(self); }
    public readonly partial struct Count_TΔshapeOf<T> : Count_TΔshape<T> where T : Count_T { public static nint Len(T self) => self.Len(); }
    public readonly partial struct MoverΔshapeDyn<TΔself, T> : MoverΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛMove; public static T Move(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛMove, typeof(TΔself), "Move")(self, p0); }
    public readonly partial struct MoverΔshapeOf<TΔself, T> : MoverΔshape<TΔself, T> where TΔself : Mover<T> { public static T Move(TΔself self, T p0) => self.Move(p0); }
    public readonly partial struct NamerΔshapeDyn<T> : NamerΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct NamerΔshapeOf<T> : NamerΔshape<T> where T : Namer { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}
