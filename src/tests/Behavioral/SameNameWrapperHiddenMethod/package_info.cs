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
[assembly: GoForeignPromotion(typeof(AsDeep), "span", "Outer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(AsDeep), "span", "below2.below.plain")]
[assembly: GoForeignPromotion(typeof(BesideDefined), "span", "below3.below2.below.plain")]
[assembly: GoForeignPromotion(typeof(BesideDefined), "span", "defined.Span")]
[assembly: GoForeignPromotion(typeof(BesideForeign), "span", "Foreign.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(BesideForeign), "span", "below3.below2.below.plain")]
[assembly: GoForeignPromotion(typeof(BesidePointer), "span", "Outer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(BesidePointer), "span", "below2.below.plain")]
[assembly: GoForeignPromotion(typeof(BesidePointers), "span", "OuterPointer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(BesidePointers), "span", "below3.below2.below.plain")]
[assembly: GoForeignPromotion(typeof(Deeper), "span", "Outer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(Deeper), "span", "below3.below2.below.plain")]
[assembly: GoForeignPromotion(typeof(Nearer), "span", "Shallower.below.plain")]
[assembly: GoForeignPromotion(typeof(Nearer), "span", "Span")]
[assembly: GoForeignPromotion(typeof(OverAsDeep), "span", "AsDeep.Outer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(OverAsDeep), "span", "AsDeep.below2.below.plain")]
[assembly: GoForeignPromotion(typeof(PointerMethod), "span", "Outer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(PointerMethod), "span", "plainPointer", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(Rival), "span", "Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(Shallower), "span", "Outer.Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(Shallower), "span", "below.plain")]
[assembly: GoForeignPromotion(typeof(defined), "span", "Span")]
[assembly: GoImplement(typeof(box<>), typeof(go.SameNameWrapperHiddenMethod.trace_package.Span), Promoted = true)]
[assembly: GoImplement<AsDeep, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<AsDeep, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<AsDeep, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<AsDeep, spanner>(Pointer = true)]
[assembly: GoImplement<AsDeep, spanner>]
[assembly: GoImplement<BesideDefined, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<BesideDefined, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<BesideDefined, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<BesideDefined, spanner>(Pointer = true)]
[assembly: GoImplement<BesideDefined, spanner>]
[assembly: GoImplement<BesideForeign, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<BesideForeign, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<BesideForeign, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<BesideForeign, spanner>(Pointer = true)]
[assembly: GoImplement<BesideForeign, spanner>]
[assembly: GoImplement<BesidePointer, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<BesidePointer, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<BesidePointer, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<BesidePointer, spanner>(Pointer = true)]
[assembly: GoImplement<BesidePointer, spanner>]
[assembly: GoImplement<BesidePointers, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<BesidePointers, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<BesidePointers, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<BesidePointers, spanner>(Pointer = true)]
[assembly: GoImplement<BesidePointers, spanner>]
[assembly: GoImplement<Deeper, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<Deeper, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Deeper, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<Deeper, spanner>(Pointer = true)]
[assembly: GoImplement<Deeper, spanner>]
[assembly: GoImplement<Mark, go.SameNameWrapperHiddenMethod.trace_package.Mark>(Promoted = true)]
[assembly: GoImplement<Nearer, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<Nearer, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Nearer, go.SameNameWrapperHiddenMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<Nearer, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<Nearer, spanner>(Pointer = true)]
[assembly: GoImplement<Nearer, spanner>]
[assembly: GoImplement<NoopSpan, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Promoted = true)]
[assembly: GoImplement<OuterNoop, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Promoted = true)]
[assembly: GoImplement<OverAsDeep, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<OverAsDeep, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<OverAsDeep, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<OverAsDeep, spanner>(Pointer = true)]
[assembly: GoImplement<OverAsDeep, spanner>]
[assembly: GoImplement<OwnDirect, go.SameNameWrapperHiddenMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<OwnDirectPointer, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<PointerMethod, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<PointerMethod, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<PointerMethod, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<PointerMethod, spanner>(Pointer = true)]
[assembly: GoImplement<Rival, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<Rival, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Rival, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<Shallower, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<Shallower, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Shallower, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<Shallower, spanner>(Pointer = true)]
[assembly: GoImplement<Shallower, spanner>]
[assembly: GoImplement<defined, go.SameNameWrapperHiddenMethod.embedded_package.Span>(Pointer = true)]
[assembly: GoImplement<defined, go.SameNameWrapperHiddenMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<defined, go.SameNameWrapperHiddenMethod.trace_package.Span>]
[assembly: GoImplement<go.main_package.Span, go.SameNameWrapperHiddenMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<mid, go.SameNameWrapperHiddenMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<sibling, go.SameNameWrapperHiddenMethod.trace_package.Span>(Promoted = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "AOkBagANCNgAGhIAGhQADg4APSgACRKCgpSCpqaCgoKCgpSCgoKCgoKCgoKUgoKCgpSCgoKCgoKCgoKUgoKCgoKCgpSCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKUlJSCgqY=")]
[assembly: GoPositionMap("names.go", "names.cs", "AA0cyACgAWqClIKmpoKCgoKCgpSUgpSCgoKCgoKCgoKCgoKCgoKCkpKClIKC")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface spanner {}
    internal partial struct below {}
    internal partial struct below3 {}
    [GoValueClone("value")] internal partial struct box<T> {}
    internal partial struct defined {}
    internal partial struct field {}
    internal partial struct mid {}
    internal partial struct overField {}
    internal partial struct plain {}
    internal partial struct plainPointer {}
    internal partial struct sibling {}
    public partial struct AsDeep {}
    public partial struct BesideDefined {}
    public partial struct BesideForeign {}
    public partial struct BesidePointer {}
    public partial struct BesidePointers {}
    public partial struct Deeper {}
    public partial struct FieldHides {}
    public partial struct Foreign {}
    public partial struct ForeignDeep {}
    public partial struct ForeignDefined {}
    public partial struct ForeignPointer {}
    public partial struct ForeignPointerDeep {}
    public partial struct Mark {}
    public partial struct Nearer {}
    public partial struct NoopPointer {}
    public partial struct NoopSpan {}
    public partial struct Outer {}
    public partial struct OuterMark {}
    public partial struct OuterMarkPointer {}
    public partial struct OuterNoop {}
    public partial struct OuterNoopPointer {}
    public partial struct OuterPointer {}
    public partial struct OverAsDeep {}
    public partial struct OverBox {}
    public partial struct OverDefined {}
    public partial struct OverOwnDirect {}
    public partial struct OverOwnDirectPointer {}
    public partial struct OverPartial {}
    public partial struct Own {}
    public partial struct OwnDirect {}
    public partial struct OwnDirectPointer {}
    public partial struct OwnPointer {}
    public partial struct Partial {}
    [GoBoxViews] public partial struct PointerMethod {}
    public partial struct Rival {}
    public partial struct Shallower {}
    public partial struct Span {}
    public partial struct Third {}
    public partial struct ThirdPointer {}
    public partial struct Tied {}
    public partial struct below2 {}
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
}
