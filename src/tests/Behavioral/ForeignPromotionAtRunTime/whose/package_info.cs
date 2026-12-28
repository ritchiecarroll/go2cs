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
using static go.ForeignPromotionAtRunTime.whose_package;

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
[assembly: GoTypeAlias("BI", "go.ForeignPromotionAtRunTime.whose.b_package.I")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(Def), "m", "I")]
[assembly: GoForeignPromotion(typeof(Def), "m", "T")]
[assembly: GoForeignPromotion(typeof(DefTwo), "m", "I")]
[assembly: GoForeignPromotion(typeof(DefTwo), "m", "K")]
[assembly: GoForeignPromotion(typeof(Gen<>), "m", "I")]
[assembly: GoForeignPromotion(typeof(Gen<>), "m", "T")]
[assembly: GoForeignPromotion(typeof(Same), "m", "I")]
[assembly: GoForeignPromotion(typeof(Same), "m", "Low.I")]
[assembly: GoForeignPromotion(typeof(Third), "m", "AI")]
[assembly: GoForeignPromotion(typeof(Third), "m", "I")]
[assembly: GoForeignPromotion(typeof(Two), "m", "I")]
[assembly: GoForeignPromotion(typeof(Two), "m", "K")]
[assembly: GoForeignPromotion(typeof(TwoP), "m", "I")]
[assembly: GoForeignPromotion(typeof(TwoP), "m", "V", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(U), "m", "I")]
[assembly: GoForeignPromotion(typeof(U), "m", "T")]
[assembly: GoForeignPromotion(typeof(go.ForeignPromotionAtRunTime.whose.a_package.T), "m")]
[assembly: GoImplement(typeof(Gen<>), typeof(AI))]
[assembly: GoImplement(typeof(Gen<>), typeof(AI), Pointer = true)]
[assembly: GoImplement(typeof(Gen<>), typeof(go.ForeignPromotionAtRunTime.whose.a_package.I))]
[assembly: GoImplement(typeof(Gen<>), typeof(go.ForeignPromotionAtRunTime.whose.a_package.I), Pointer = true)]
[assembly: GoImplement(typeof(Gen<>), typeof(go.ForeignPromotionAtRunTime.whose.a_package.K), Pointer = true)]
[assembly: GoImplement(typeof(Gen<>), typeof(go.ForeignPromotionAtRunTime.whose.b_package.I))]
[assembly: GoImplement(typeof(Gen<>), typeof(go.ForeignPromotionAtRunTime.whose.b_package.I), Pointer = true)]
[assembly: GoImplement(typeof(Gen<>), typeof(go.ForeignPromotionAtRunTime.whose.b_package.I), Promoted = true)]
[assembly: GoImplement<Def, AI>(Pointer = true)]
[assembly: GoImplement<Def, AI>]
[assembly: GoImplement<Def, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<Def, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<Def, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<Def, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<Def, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<DefTwo, AI>(Pointer = true)]
[assembly: GoImplement<DefTwo, AI>]
[assembly: GoImplement<DefTwo, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<DefTwo, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<DefTwo, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<DefTwo, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<DefTwo, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<Low, go.ForeignPromotionAtRunTime.whose.b_package.I>(Promoted = true)]
[assembly: GoImplement<Same, AI>(Pointer = true)]
[assembly: GoImplement<Same, AI>]
[assembly: GoImplement<Same, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<Same, go.ForeignPromotionAtRunTime.whose.a_package.I>(Promoted = true)]
[assembly: GoImplement<Same, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<Same, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<Same, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<Same, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<Third, AI>(Pointer = true)]
[assembly: GoImplement<Third, AI>(Promoted = true)]
[assembly: GoImplement<Third, AI>]
[assembly: GoImplement<Third, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<Third, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<Third, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<Third, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<Third, go.ForeignPromotionAtRunTime.whose.b_package.I>(Promoted = true)]
[assembly: GoImplement<Third, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<Two, AI>(Pointer = true)]
[assembly: GoImplement<Two, AI>]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.a_package.K>(Promoted = true)]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.b_package.I>(Promoted = true)]
[assembly: GoImplement<Two, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<TwoP, AI>(Pointer = true)]
[assembly: GoImplement<TwoP, AI>]
[assembly: GoImplement<TwoP, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<TwoP, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<TwoP, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<TwoP, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<TwoP, go.ForeignPromotionAtRunTime.whose.b_package.I>(Promoted = true)]
[assembly: GoImplement<TwoP, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<U, AI>(Pointer = true)]
[assembly: GoImplement<U, AI>]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.whose.a_package.I>(Pointer = true)]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.whose.a_package.I>]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.whose.a_package.K>(Pointer = true)]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.whose.b_package.I>(Pointer = true)]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.whose.b_package.I>(Promoted = true)]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.whose.b_package.I>]
[assembly: GoImplement<go.ForeignPromotionAtRunTime.whose.a_package.T, AI>]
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
[assembly: GoPositionMap("whose.go", "whose.cs", "AC9WgoKCpoKUgrKCgoKCgoKCgoKCgoKC", "44-48:1", "", "", "", "49:39,50:9")]
// </GoSourcePositionMaps>

namespace go.ForeignPromotionAtRunTime;

[GoPackage("whose")]
public static partial class whose_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface AI {}
    public partial struct Def {}
    public partial struct DefTwo {}
    [GoValueClone("V")] public partial struct Gen<X> {}
    public partial struct Low {}
    public partial struct Same {}
    public partial struct Third {}
    public partial struct Two {}
    public partial struct TwoP {}
    public partial struct U {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
