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
[assembly: GoInlineConstraintLift("Acc", 0, "fold_N")]
[assembly: GoInlineConstraintLift("Column", 0, "both_T")]
[assembly: GoInlineConstraintLift("both", 0, "both_T")]
[assembly: GoInlineConstraintLift("fold", 1, "fold_N")]
[assembly: GoInlineConstraintLift("larger", 0, "larger_T")]
[assembly: GoInlineConstraintLift("sum", 0, "fold_N")]
[assembly: GoInlineConstraintLift("total", 0, "fold_N")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Tag), typeof(go.EqualInlineConstraints.lib_package.IDs_T<Tag>))]
[assembly: GoImplement<Small, Adder<Small>>]
[assembly: GoImplement<Small, Whole<Small>>]
[assembly: GoImplement<Small, both_T<Small>>]
[assembly: GoImplement<Small, fold_N<Small>>]
[assembly: GoImplement<Small, larger_T<Small>>]
[assembly: GoImplement<Tag, Adder<Tag>>]
[assembly: GoImplement<Wide, Adder<Wide>>]
[assembly: GoImplement<Wide, Whole<Wide>>]
[assembly: GoImplement<Wide, both_T<Wide>>]
[assembly: GoImplement<Wide, fold_N<Wide>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cell))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAoclNjYoOTCgpSmkJTSooKUpgAICqC0kJTCgoKU9tiClO6Q+KC0kJSQAAgOwICAABIakAAIBKimkP6g2LiUlJSClIKClIKUxIKCgsSCgsSClJSCgpSCgrKC")]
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
    internal partial interface larger_T<T> {}
    public partial interface Adder<T> {}
    public partial interface Kinds<ΔT> {}
    public partial interface Num<T> {}
    public partial interface Whole<T> {}
    public partial interface both_T<T> {}
    public partial interface fold_N<N> {}
    [GoTypeArgs("V")] public partial struct Acc<V, VΔfold_N> {}
    public partial struct Cell {}
    public partial struct Column<T> {}
    [GoTypeArgs("K", "V")] [GoValueClone("k")] public partial struct Keyed<K, V, VΔAdder> {}
    [GoTypeArgs("V")] public partial struct List<V, VΔAdder> {}
    public partial struct Small {}
    public partial struct Str {}
    public partial struct Tag {}
    public partial struct Wide {}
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
    internal interface larger_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract bool Less(TΔself self, T p0); }
    internal readonly partial struct fold_NΔshapeVialarger_T<T, N, W> : fold_NΔshape<T, N> where W : struct, larger_TΔshape<T, N> { public static N Add(T self, N p0) => W.Add(self, p0); }
    internal readonly partial struct larger_TΔshapeOf<TΔself, T> : larger_TΔshape<TΔself, T> where TΔself : larger_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static bool Less(TΔself self, T p0) => self.Less(p0); }
    public interface AdderΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); }
    public interface fold_NΔshape<T, N> { static abstract N Add(T self, N p0); }
    public readonly partial struct AdderΔshapeOf<TΔself, T> : AdderΔshape<TΔself, T> where TΔself : Adder<T> { public static T Add(TΔself self, T p0) => self.Add(p0); }
    public readonly partial struct CellжAdderΔshape : AdderΔshape<ж<Cell>, ж<Cell>> { public static ж<Cell> Add(ж<Cell> self, ж<Cell> p0) => self.Add(p0); }
    public readonly partial struct Cellжfold_NΔshape : fold_NΔshape<ж<Cell>, ж<Cell>> { public static ж<Cell> Add(ж<Cell> self, ж<Cell> p0) => self.Add(p0); }
    public readonly partial struct fold_NΔshapeOf<T, N> : fold_NΔshape<T, N> where T : fold_N<N> { public static N Add(T self, N p0) => self.Add(p0); }
    // </ShapeWitnesses>
}
