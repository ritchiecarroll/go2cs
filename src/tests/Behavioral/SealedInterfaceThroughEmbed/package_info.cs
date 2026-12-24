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
[assembly: GoForeignPromotion(typeof(Exported), "seal", "V")]
[assembly: GoForeignPromotion(typeof(box<>), "seal", "V")]
[assembly: GoForeignPromotion(typeof(byPointer), "seal", "V")]
[assembly: GoForeignPromotion(typeof(byValue), "seal", "V")]
[assembly: GoForeignPromotion(typeof(counterBox<>), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counterFirst), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counterPointer), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counting), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(deep), "seal", "byValue.V")]
[assembly: GoForeignPromotion(typeof(extra), "seal", "V")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceThroughEmbed.lib_package.Door), "lock")]
[assembly: GoForeignPromotion(typeof(main_local), "seal", "V")]
[assembly: GoForeignPromotion(typeof(markedAgain), "mark", "M")]
[assembly: GoForeignPromotion(typeof(mixed), "seal", "byValue.V")]
[assembly: GoForeignPromotion(typeof(mixedAgain), "seal", "byValue.V")]
[assembly: GoForeignPromotion(typeof(overText), "seal", "V")]
[assembly: GoForeignPromotion(typeof(renamed), "seal", "V")]
[assembly: GoForeignPromotion(typeof(server), "mark", "M")]
[assembly: GoForeignPromotion(typeof(server), "seal", "V")]
[assembly: GoForeignPromotion(typeof(sharing), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(sibling), "seal", "V")]
[assembly: GoForeignPromotion(typeof(throughHidden), "seal", "Holder", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(throughMid), "seal", "Mid.V")]
[assembly: GoForeignPromotion(typeof(twice), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceAgain), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceBox<>), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceDeep), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceMid), "seal", "Twice.V")]
[assembly: GoForeignPromotion(typeof(twoPointers), "seal", "V")]
[assembly: GoImplement(typeof(box<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed))]
[assembly: GoImplement(typeof(box<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(counterBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(gated<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Gate), Promoted = true)]
[assembly: GoImplement(typeof(twiceBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed))]
[assembly: GoImplement(typeof(twiceBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement<Exported, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<Exported, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<belowHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<belowHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<belowHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<byPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<byPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<byValue, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<byValue, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<counterFirst, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<counterPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<counterPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<counting, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<deep, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<deep, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<extra, Mine>(Pointer = true)]
[assembly: GoImplement<extra, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<extra, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<gated<nint>, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<gated<nint>, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<go.SealedInterfaceThroughEmbed.lib_package.Door, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<inHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<inHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<inHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<main_local, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<main_local, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<marked, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<marked, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<markedAgain, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<markedAgain, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<mixed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<mixed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<mixedAgain, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<mixedAgain, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overText, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overText, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<renamed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<renamed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<server, error>(Promoted = true)]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<sharing, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<sharing, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<sibling, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<sibling, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<throughHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<throughHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<throughMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<throughMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<twice, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<twice, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<twiceAgain, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<twiceAgain, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<twiceDeep, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<twiceDeep, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<twiceMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<twiceMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<twoPointers, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<twoPointers, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(counterFirst))]
[assembly: GoFieldAccess(typeof(counting))]
[assembly: GoFieldAccess(typeof(go.SealedInterfaceThroughEmbed.lib_package.Counter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACs2gtoAGzIAESYAFSoAMVKCgoLmgpSCgoKCgpSCgpSCgoKUgoKCgoKUgoKClIKSgoKCgoKUgoKCgoKCgoKCgoKCgoKUgoKCgoKCgoKCgoKCgoKCgoKUgoKChISUgpSCgpQADRaCgoKCgg==")]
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
    internal partial struct belowHall {}
    internal partial struct besideInterface {}
    [GoValueClone("value")] internal partial struct box<T> {}
    internal partial struct byPointer {}
    internal partial struct byValue {}
    [GoValueClone("value")] internal partial struct counterBox<T> {}
    [GoBoxViews] internal partial struct counterFirst {}
    internal partial struct counterPointer {}
    [GoBoxViews] internal partial struct counting {}
    internal partial struct deep {}
    internal partial struct extra {}
    [GoValueClone("value")] internal partial struct gated<T> {}
    internal partial struct inHall {}
    [GoLocalName("local")] internal partial struct main_local {}
    internal partial struct marked {}
    internal partial struct markedAgain {}
    internal partial struct mixed {}
    internal partial struct mixedAgain {}
    internal partial struct noText {}
    internal partial struct otherText {}
    internal partial struct overText {}
    internal partial struct plain {}
    internal partial struct renamed {}
    internal partial struct server {}
    internal partial struct sharing {}
    internal partial struct sibling {}
    internal partial struct text {}
    internal partial struct textBelow {}
    internal partial struct throughHidden {}
    internal partial struct throughMid {}
    internal partial struct tied {}
    internal partial struct twice {}
    internal partial struct twiceAgain {}
    [GoValueClone("value")] internal partial struct twiceBox<T> {}
    internal partial struct twiceDeep {}
    internal partial struct twiceMid {}
    internal partial struct twoPointers {}
    internal partial struct wrongDecode {}
    public partial interface Mine {}
    public partial struct Exported {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceThroughEmbedꓸlib() => builtin.initPackage(typeof(SealedInterfaceThroughEmbed.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceThroughEmbedꓸmid() => builtin.initPackage(typeof(SealedInterfaceThroughEmbed.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
