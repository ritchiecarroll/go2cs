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
[assembly: GoDynamicTypeLift("696e746572666163657b4465636f6465282920737472696e677d", "ranked_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c6162656c282920737472696e677d", "twoPointers_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4f6e6c79282920737472696e677d", "tied_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(stamped), "seal", "Stamp")]
[assembly: GoForeignPromotion(typeof(stampedPointer), "seal", "Stamp")]
[assembly: GoForeignPromotion(typeof(waxed), "seal", "Wax", PointerReceiver = true)]
[assembly: GoImplement(typeof(GIfaceNearer<>), typeof(go.PromotedForeignDepth.lib_package.Decoder), Promoted = true)]
[assembly: GoImplement(typeof(GenericOverFar<>), typeof(go.PromotedForeignDepth.lib_package.Decoder))]
[assembly: GoImplement(typeof(GenericOverFar<>), typeof(go.PromotedForeignDepth.lib_package.Decoder), Pointer = true)]
[assembly: GoImplement<BoxOverGenericBox, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<BoxOverLocal, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<BoxOverValue, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Boxes, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<ByValue, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<ByValue, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<DeepIface, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<DeepIface, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<DeepLocal, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<Defined, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<DirectOverTie, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<GBox<@string>, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<GLocal<nint>, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<GNear<nint>, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<GTwice<@string, nint>, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<GenericOverFar<bool>, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<IfaceNearer, go.PromotedForeignDepth.lib_package.Decoder>(Promoted = true)]
[assembly: GoImplement<LocalOverBox, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<LocalOverMid, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<MidOverFar, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<MidOverLocal, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<MidPOverLocal, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Named, fmt_package.Stringer>]
[assembly: GoImplement<NearLocal, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<NearOverMid, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<OnlyGeneric, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<OtherOrder, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<Outer, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<OverDefined, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<OverGeneric, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<OverPointerGeneric, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<OverTie, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<PointerFar, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<PointerFar, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<PointerNear, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<PointerNear, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<Pointers, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<PointersThroughPointer, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<PointersThroughPointer, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<SecondPackage, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<TieDeclared, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<WIface, go.PromotedForeignDepth.lib_package.Decoder>(Promoted = true)]
[assembly: GoImplement<WWIface, go.PromotedForeignDepth.lib_package.Decoder>(Promoted = true)]
[assembly: GoImplement<bothPointers, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<bothPointers, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<caseBelow, go.PromotedForeignDepth.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<caseBelowPointer, go.PromotedForeignDepth.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<deeperPointer, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<deeperPointer, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.Third, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.Third, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdBox, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdDefined, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdFarPointer, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdFurther, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdGeneric<nint>, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdHidden, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdInterface, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdMethod, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib2_package.ThirdPointer, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedForeignDepth.lib_package.Told, go.PromotedForeignDepth.lib_package.Teller>(Pointer = true)]
[assembly: GoImplement<impl, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<main_anon, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<main_local, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<nearerPointer, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<nearerPointer, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<nearerValue, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<nearerValue, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<pointersFirst, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<pointersFirst, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<stamped, go.PromotedForeignDepth.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<stamped, go.PromotedForeignDepth.lib_package.Sealed>]
[assembly: GoImplement<stampedPointer, go.PromotedForeignDepth.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<stampedPointer, go.PromotedForeignDepth.lib_package.Sealed>]
[assembly: GoImplement<throughPointer, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<throughPointer, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<toldBelow, go.PromotedForeignDepth.lib_package.Teller>(Promoted = true)]
[assembly: GoImplement<toldBelow, go.PromotedForeignDepth.lib_package.Teller>]
[assembly: GoImplement<twoCases, go.PromotedForeignDepth.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<twoCases, go.PromotedForeignDepth.lib_package.Sealed>]
[assembly: GoImplement<valueFirst, go.PromotedForeignDepth.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<valueFirst, go.PromotedForeignDepth.lib_package.Decoder>]
[assembly: GoImplement<waxed, go.PromotedForeignDepth.lib_package.Sealed>(ConstraintProxy = true)]
[assembly: GoImplement<waxed, go.PromotedForeignDepth.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<waxed, go.PromotedForeignDepth.lib_package.Sealed>]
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
[assembly: GoPositionMap("definedtie.go", "definedtie.cs", "ADx+gtiCAENmgoKCgoKClIKUAAkGgoKCgoKCgoKCgoKCgoKCgoKCgoKClIKCgoKCgoQ=")]
[assembly: GoPositionMap("generic.go", "generic.cs", "ADZ2goKSpoKCgoKCgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("ifacetie.go", "ifacetie.cs", "ABcwgIAAIkYAChCCgoKCgpS0goKC5KaCgoKCgoKCgoKCgoKCgoKCgoKC")]
[assembly: GoPositionMap("main.go", "main.cs", "AFCwAQAfLACPAYICgpSCgqamggAMBoKCkoKCspSCgpKCgpKCgoKCgoKCgoSKiJSCgoKSlIKCgoKCkoKCgoKCgoKClIKCgoKClIKCgoKCgoKCgoKCgoKUgpKCgoKCgoKCgoKCgoKCgoKCgoKUgoKCgoI=", "", "259=PromotedForeignDepth/lib.near0.Decode")]
[assembly: GoPositionMap("ranked.go", "ranked.cs", "AC9MgoKCgoKUgsKC")]
[assembly: GoPositionMap("twonames.go", "twonames.cs", "AEVOgoKUgoKClAAIBIKmgoI=")]
[assembly: GoPositionMap("twopointers.go", "twopointers.cs", "AA0gADNUgoKCgoKysrKUgqaUgoKCgoKm")]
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
    internal partial interface keeper {}
    internal partial interface ranked_type {}
    internal partial interface tied_type {}
    internal partial interface twoPointers_type {}
    internal partial struct below {}
    internal partial struct besideAgain {}
    internal partial struct besideGeneric {}
    internal partial struct besideIface {}
    internal partial struct besideMethod {}
    internal partial struct besideOne {}
    internal partial struct besidePointers {}
    internal partial struct besideTie {}
    internal partial struct both {}
    internal partial struct bothPointers {}
    internal partial struct byAlias {}
    internal partial struct byAliasBelow {}
    internal partial struct byAliasPointer {}
    internal partial struct byDefinition {}
    internal partial struct caseBelow {}
    internal partial struct caseBelowPointer {}
    internal partial struct deeperPointer {}
    [GoAmbiguousPromotion("Decode", 1)] [GoAmbiguousPromotion("secret", 1)] internal partial struct definedBoth {}
    [GoAmbiguousPromotion("Decode", 1)] internal partial struct definedLib {}
    internal partial struct definedOwn {}
    [GoLocalName("definedHere")] [GoAmbiguousPromotion("Decode", 1)] [GoAmbiguousPromotion("secret", 1)] internal partial struct definedTies_definedHere {}
    [GoLocalName("here")] internal partial struct definedTies_here {}
    internal partial struct fieldHides {}
    internal partial struct fieldTie {}
    internal partial struct fieldTieBelow {}
    internal partial struct hidden {}
    internal partial struct hiddenFieldTie {}
    internal partial struct holdsDirect {}
    internal partial struct holdsHolder {}
    internal partial struct holdsOwn {}
    internal partial struct holdsPointer {}
    internal partial struct impl {}
    internal partial struct localLib {}
    internal partial struct localOne {}
    internal partial struct localTie {}
    internal partial struct main_anon {}
    [GoLocalName("local")] internal partial struct main_local {}
    internal partial struct methodWins {}
    internal partial struct mine {}
    internal partial struct naming {}
    internal partial struct nearerPointer {}
    internal partial struct nearerValue {}
    internal partial struct onlyOwn {}
    internal partial struct own {}
    internal partial struct pointersFirst {}
    internal partial struct shallower {}
    internal partial struct stamped {}
    internal partial struct stampedPointer {}
    internal partial struct throughPointer {}
    internal partial struct toldBelow {}
    internal partial struct twoCases {}
    internal partial struct under {}
    internal partial struct valueFirst {}
    internal partial struct waxed {}
    public partial struct BoxOverGenericBox {}
    public partial struct BoxOverLocal {}
    public partial struct BoxOverValue {}
    public partial struct Boxes {}
    public partial struct ByValue {}
    public partial struct DNear {}
    public partial struct DeepIface {}
    public partial struct DeepLocal {}
    public partial struct Defined {}
    public partial struct DirectOverTie {}
    [GoValueClone("v")] public partial struct GBox<T> {}
    [GoValueClone("v")] public partial struct GIfaceNearer<T> {}
    [GoValueClone("v")] public partial struct GIfaceTied<T> {}
    [GoValueClone("GNear")] public partial struct GLocal<T> {}
    [GoValueClone("v")] public partial struct GNear<T> {}
    [GoValueClone("GNear", "k")] public partial struct GTwice<K, V> {}
    [GoValueClone("GNear")] public partial struct GenericOverFar<T> {}
    public partial struct IfaceFarther {}
    public partial struct IfaceNearer {}
    public partial struct IfaceTied {}
    public partial struct IfaceTiedAbroad {}
    public partial struct IfaceTiedBelow {}
    public partial struct IfaceTiedInside {}
    public partial struct IfaceTiedPointer {}
    public partial struct IfaceTiedReceiver {}
    public partial struct IfaceTiedString {}
    public partial struct L2 {}
    public partial struct L4 {}
    public partial struct L5 {}
    public partial struct LX {}
    public partial struct LocalOverBox {}
    public partial struct LocalOverMid {}
    public partial struct MidOverFar {}
    public partial struct MidOverLocal {}
    public partial struct MidPOverLocal {}
    public partial struct Named {}
    public partial struct NearLocal {}
    public partial struct NearOverMid {}
    public partial struct OnlyGeneric {}
    public partial struct OtherOrder {}
    public partial struct Outer {}
    public partial struct OverDefined {}
    public partial struct OverGIfaceTied {}
    public partial struct OverGeneric {}
    public partial struct OverPointerGeneric {}
    public partial struct OverTie {}
    public partial struct PointerFar {}
    public partial struct PointerNear {}
    public partial struct Pointers {}
    public partial struct PointersThroughPointer {}
    public partial struct Ptr {}
    public partial struct SecondPackage {}
    public partial struct TieDeclared {}
    public partial struct Tied {}
    public partial struct TiedBelow {}
    public partial struct TiedDeep {}
    public partial struct TiedFurther {}
    public partial struct TiedInterfaces {}
    public partial struct TiedMixed {}
    public partial struct TiedOverLocal {}
    public partial struct TiedPointer {}
    public partial struct TiedShallower {}
    public partial struct TiedTwice {}
    public partial struct WBNear {}
    public partial struct WDirect {}
    public partial struct WIface {}
    public partial struct WMid {}
    public partial struct WNear {}
    public partial struct WPNear {}
    public partial struct WTie {}
    public partial struct WWDirect {}
    public partial struct WWIface {}
    public partial struct WWWDirect {}
    public partial struct X {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
