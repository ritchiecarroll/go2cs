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
[assembly: GoForeignPromotion(typeof(all), "mark", "V")]
[assembly: GoForeignPromotion(typeof(all), "number", "V")]
[assembly: GoForeignPromotion(typeof(all), "seal", "V")]
[assembly: GoForeignPromotion(typeof(asserted), "seal", "Own")]
[assembly: GoForeignPromotion(typeof(asserted), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(beside), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(beside), "seal", "value")]
[assembly: GoForeignPromotion(typeof(besideBox), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(besideBox), "seal", "counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(besideCounter), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(besideCounter), "seal", "counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(besideGeneric), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(besideGeneric), "seal", "of")]
[assembly: GoForeignPromotion(typeof(besideStruct), "mark", "V")]
[assembly: GoForeignPromotion(typeof(besideStruct), "number", "V")]
[assembly: GoForeignPromotion(typeof(besideStruct), "seal", "V")]
[assembly: GoForeignPromotion(typeof(besideStruct), "seal", "value")]
[assembly: GoForeignPromotion(typeof(besideWrapped), "mark", "Wrapped", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(besideWrapped), "number", "Wrapped", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(besideWrapped), "seal", "Wrapped", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(besideWrapped), "seal", "belowValue.value")]
[assembly: GoForeignPromotion(typeof(byPointer), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(deep), "seal", "own")]
[assembly: GoForeignPromotion(typeof(deep), "seal", "own.Sealed")]
[assembly: GoForeignPromotion(typeof(generic<>), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(genericBeside<,>), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(genericBeside<,>), "seal", "value")]
[assembly: GoForeignPromotion(typeof(genericDeep<>), "seal", "generic")]
[assembly: GoForeignPromotion(typeof(genericDeep<>), "seal", "generic.Sealed")]
[assembly: GoForeignPromotion(typeof(genericInterfaces<>), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(genericInterfaces<>), "seal", "Sealer")]
[assembly: GoForeignPromotion(typeof(genericOver<>), "seal", "own")]
[assembly: GoForeignPromotion(typeof(genericOver<>), "seal", "own.Sealed")]
[assembly: GoForeignPromotion(typeof(genericPointer<>), "seal", "own")]
[assembly: GoForeignPromotion(typeof(genericPointer<>), "seal", "own.Sealed")]
[assembly: GoForeignPromotion(typeof(go.UnexportedNameIdentity.mid_package.Own), "seal")]
[assembly: GoForeignPromotion(typeof(go.UnexportedNameIdentity.mid_package.Plain), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(half), "seal", "inner.Sealed")]
[assembly: GoForeignPromotion(typeof(holdsBoth), "seal", "sealedHere")]
[assembly: GoForeignPromotion(typeof(interfaces), "seal", "Only")]
[assembly: GoForeignPromotion(typeof(interfaces), "seal", "Sealer")]
[assembly: GoForeignPromotion(typeof(otherSignature), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(overMid), "seal", "Own")]
[assembly: GoForeignPromotion(typeof(overMid), "seal", "Own.Sealed")]
[assembly: GoForeignPromotion(typeof(overShelf), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(overShelf), "seal", "shelf.Own")]
[assembly: GoForeignPromotion(typeof(overThree), "seal", "Own")]
[assembly: GoForeignPromotion(typeof(overThree), "seal", "Own.Sealed")]
[assembly: GoForeignPromotion(typeof(own), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(ownMark), "mark", "Marker")]
[assembly: GoForeignPromotion(typeof(ownNumber), "number", "Numbered")]
[assembly: GoForeignPromotion(typeof(ownOnly), "seal", "Only")]
[assembly: GoForeignPromotion(typeof(ownPointer), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(quarter), "seal", "half")]
[assembly: GoForeignPromotion(typeof(quarter), "seal", "half.inner.Sealed")]
[assembly: GoForeignPromotion(typeof(renamed), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(renamedOwn), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(shelf), "seal", "Own")]
[assembly: GoForeignPromotion(typeof(shelf), "seal", "Own.Sealed")]
[assembly: GoForeignPromotion(typeof(throughHolder), "seal", "Holder.Sealed")]
[assembly: GoForeignPromotion(typeof(throughPointer), "seal", "Holder.Sealed")]
[assembly: GoImplement(typeof(generic<>), typeof(go.UnexportedNameIdentity.lib_package.Only))]
[assembly: GoImplement(typeof(generic<>), typeof(go.UnexportedNameIdentity.lib_package.Only), Pointer = true)]
[assembly: GoImplement(typeof(generic<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(generic<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(generic<>), typeof(sealedHere))]
[assembly: GoImplement(typeof(generic<>), typeof(sealedHere), Pointer = true)]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(go.UnexportedNameIdentity.lib_package.Only))]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(go.UnexportedNameIdentity.lib_package.Only), Pointer = true)]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(sealedHere))]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(sealedHere), Pointer = true)]
[assembly: GoImplement(typeof(genericBeside<,>), typeof(sealer), Pointer = true)]
[assembly: GoImplement(typeof(genericDeep<>), typeof(go.UnexportedNameIdentity.lib_package.Only))]
[assembly: GoImplement(typeof(genericDeep<>), typeof(go.UnexportedNameIdentity.lib_package.Only), Pointer = true)]
[assembly: GoImplement(typeof(genericDeep<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(genericDeep<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(genericDeep<>), typeof(sealedHere))]
[assembly: GoImplement(typeof(genericDeep<>), typeof(sealedHere), Pointer = true)]
[assembly: GoImplement(typeof(genericDeep<>), typeof(sealer), Pointer = true)]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.lib_package.Only))]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.lib_package.Only), Pointer = true)]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.mid_package.Sealer), Pointer = true)]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.mid_package.Sealer), Promoted = true)]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.mid_package.Sealing))]
[assembly: GoImplement(typeof(genericInterfaces<>), typeof(go.UnexportedNameIdentity.mid_package.Sealing), Pointer = true)]
[assembly: GoImplement(typeof(genericOver<>), typeof(go.UnexportedNameIdentity.lib_package.Only))]
[assembly: GoImplement(typeof(genericOver<>), typeof(go.UnexportedNameIdentity.lib_package.Only), Pointer = true)]
[assembly: GoImplement(typeof(genericOver<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(genericOver<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(genericOver<>), typeof(sealedHere))]
[assembly: GoImplement(typeof(genericOver<>), typeof(sealedHere), Pointer = true)]
[assembly: GoImplement(typeof(genericOver<>), typeof(sealer), Pointer = true)]
[assembly: GoImplement(typeof(genericPointer<>), typeof(go.UnexportedNameIdentity.lib_package.Only))]
[assembly: GoImplement(typeof(genericPointer<>), typeof(go.UnexportedNameIdentity.lib_package.Only), Pointer = true)]
[assembly: GoImplement(typeof(genericPointer<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(genericPointer<>), typeof(go.UnexportedNameIdentity.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(genericPointer<>), typeof(sealedHere))]
[assembly: GoImplement(typeof(genericPointer<>), typeof(sealedHere), Pointer = true)]
[assembly: GoImplement(typeof(genericPointer<>), typeof(sealer), Pointer = true)]
[assembly: GoImplement<all, genericSealed<float64>>]
[assembly: GoImplement<all, go.UnexportedNameIdentity.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<all, go.UnexportedNameIdentity.lib_package.Marker>]
[assembly: GoImplement<all, go.UnexportedNameIdentity.lib_package.Numbered>(Pointer = true)]
[assembly: GoImplement<all, go.UnexportedNameIdentity.lib_package.Numbered>]
[assembly: GoImplement<all, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<all, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<all, oneMore>(Pointer = true)]
[assembly: GoImplement<all, oneMore>]
[assembly: GoImplement<all, sealedHere>(Pointer = true)]
[assembly: GoImplement<all, severalTimes>(Pointer = true)]
[assembly: GoImplement<all, severalTimes>]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.mid_package.Sealer>(Pointer = true)]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.mid_package.Sealing>(Pointer = true)]
[assembly: GoImplement<asserted, go.UnexportedNameIdentity.mid_package.Sealing>]
[assembly: GoImplement<beside, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<beside, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<beside, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<beside, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<beside, sealedHere>(Pointer = true)]
[assembly: GoImplement<beside, sealedHere>]
[assembly: GoImplement<beside, sealer>(Pointer = true)]
[assembly: GoImplement<besideBox, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<besideBox, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<besideBox, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<besideBox, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<besideBox, sealedHere>(Pointer = true)]
[assembly: GoImplement<besideBox, sealedHere>]
[assembly: GoImplement<besideBox, sealer>(Pointer = true)]
[assembly: GoImplement<besideCounter, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<besideCounter, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<besideCounter, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<besideCounter, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<besideCounter, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<besideCounter, sealedHere>(Pointer = true)]
[assembly: GoImplement<besideCounter, sealer>(Pointer = true)]
[assembly: GoImplement<besideGeneric, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<besideGeneric, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<besideGeneric, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<besideGeneric, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<besideGeneric, sealedHere>(Pointer = true)]
[assembly: GoImplement<besideGeneric, sealedHere>]
[assembly: GoImplement<besideGeneric, sealer>(Pointer = true)]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Marker>]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Numbered>(Pointer = true)]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Numbered>]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<besideStruct, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<besideStruct, sealedHere>(Pointer = true)]
[assembly: GoImplement<besideStruct, sealedHere>]
[assembly: GoImplement<besideStruct, sealer>(Pointer = true)]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Marker>]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Numbered>(Pointer = true)]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Numbered>]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<besideWrapped, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<besideWrapped, sealedHere>(Pointer = true)]
[assembly: GoImplement<besideWrapped, sealedHere>]
[assembly: GoImplement<besideWrapped, sealer>(Pointer = true)]
[assembly: GoImplement<byPointer, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<byPointer, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<byPointer, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<byPointer, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<byPointer, sealedHere>(Pointer = true)]
[assembly: GoImplement<deep, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<deep, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<deep, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<deep, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<deep, sealedHere>(Pointer = true)]
[assembly: GoImplement<deep, sealedHere>]
[assembly: GoImplement<deep, sealer>(Pointer = true)]
[assembly: GoImplement<field, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<field, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<field, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<generic<@string>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<generic<@string>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<generic<nint>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<generic<nint>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<genericBeside<@string, nint>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericBeside<@string, nint>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<genericBeside<nint, bool>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericDeep<@string>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericDeep<@string>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<genericInterfaces<nint>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericInterfaces<nint>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<genericOver<nint>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericOver<nint>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<genericOver<own>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericPointer<nint>, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<genericPointer<nint>, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<go.UnexportedNameIdentity.lib_package.Sealed, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<go.UnexportedNameIdentity.mid_package.Own, go.UnexportedNameIdentity.mid_package.Sealer>]
[assembly: GoImplement<go.UnexportedNameIdentity.mid_package.Plain, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<half, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<half, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<half, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<half, sealedHere>(Pointer = true)]
[assembly: GoImplement<half, sealedHere>]
[assembly: GoImplement<halfPlain, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<halfPlain, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<holdsBoth, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<holdsBoth, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<holdsBoth, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<holdsBoth, sealedHere>(Pointer = true)]
[assembly: GoImplement<holdsBoth, sealedHere>(Promoted = true)]
[assembly: GoImplement<holdsBoth, sealedHere>]
[assembly: GoImplement<holdsBoth, sealer>(Pointer = true)]
[assembly: GoImplement<inner, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<interfaces, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<interfaces, go.UnexportedNameIdentity.lib_package.Only>(Promoted = true)]
[assembly: GoImplement<interfaces, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<interfaces, go.UnexportedNameIdentity.mid_package.Sealer>(Pointer = true)]
[assembly: GoImplement<interfaces, go.UnexportedNameIdentity.mid_package.Sealer>(Promoted = true)]
[assembly: GoImplement<interfaces, go.UnexportedNameIdentity.mid_package.Sealer>]
[assembly: GoImplement<otherSignature, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<otherSignature, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<otherSignature, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<otherSignature, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<otherSignature, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<overMid, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<overMid, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<overMid, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overMid, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overMid, go.UnexportedNameIdentity.mid_package.Sealer>(Pointer = true)]
[assembly: GoImplement<overMid, go.UnexportedNameIdentity.mid_package.Sealing>(Pointer = true)]
[assembly: GoImplement<overMid, sealedHere>(Pointer = true)]
[assembly: GoImplement<overMid, sealedHere>]
[assembly: GoImplement<overMid, threeSeals>(Pointer = true)]
[assembly: GoImplement<overMid, threeSeals>]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.mid_package.Sealer>(Pointer = true)]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.mid_package.Sealing>(Pointer = true)]
[assembly: GoImplement<overShelf, go.UnexportedNameIdentity.mid_package.Sealing>]
[assembly: GoImplement<overThree, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<overThree, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<overThree, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overThree, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overThree, go.UnexportedNameIdentity.mid_package.Sealer>(Pointer = true)]
[assembly: GoImplement<overThree, go.UnexportedNameIdentity.mid_package.Sealing>(Pointer = true)]
[assembly: GoImplement<overThree, sealedHere>(Pointer = true)]
[assembly: GoImplement<overThree, sealedHere>]
[assembly: GoImplement<overThree, threeSeals>(Pointer = true)]
[assembly: GoImplement<overThree, threeSeals>]
[assembly: GoImplement<own, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<own, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<own, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<own, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<own, sealedHere>(Pointer = true)]
[assembly: GoImplement<own, sealedHere>]
[assembly: GoImplement<own, sealer>(Pointer = true)]
[assembly: GoImplement<ownMark, go.UnexportedNameIdentity.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<ownMark, go.UnexportedNameIdentity.lib_package.Marker>(Promoted = true)]
[assembly: GoImplement<ownMark, go.UnexportedNameIdentity.lib_package.Marker>]
[assembly: GoImplement<ownNumber, go.UnexportedNameIdentity.lib_package.Numbered>(Pointer = true)]
[assembly: GoImplement<ownNumber, go.UnexportedNameIdentity.lib_package.Numbered>(Promoted = true)]
[assembly: GoImplement<ownNumber, go.UnexportedNameIdentity.lib_package.Numbered>]
[assembly: GoImplement<ownOnly, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<ownOnly, go.UnexportedNameIdentity.lib_package.Only>(Promoted = true)]
[assembly: GoImplement<ownOnly, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<ownPointer, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<ownPointer, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<ownPointer, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownPointer, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<ownPointer, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<ownPointer, sealedHere>(Pointer = true)]
[assembly: GoImplement<ownPointer, sealer>(Pointer = true)]
[assembly: GoImplement<plain, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<plain, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<plain, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<quarter, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<quarter, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<quarter, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<quarter, sealedHere>(Pointer = true)]
[assembly: GoImplement<quarter, sealedHere>]
[assembly: GoImplement<quarter, sealer>(Pointer = true)]
[assembly: GoImplement<renamed, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<renamed, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<renamed, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<renamed, go.UnexportedNameIdentity.lib_package.Sealed>]
[assembly: GoImplement<renamedOwn, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<renamedOwn, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<renamedOwn, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<renamedOwn, sealedHere>(Pointer = true)]
[assembly: GoImplement<renamedOwn, sealedHere>]
[assembly: GoImplement<shelf, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<shelf, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<shelf, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<shelf, go.UnexportedNameIdentity.mid_package.Sealer>(Pointer = true)]
[assembly: GoImplement<shelf, go.UnexportedNameIdentity.mid_package.Sealing>(Pointer = true)]
[assembly: GoImplement<shelf, go.UnexportedNameIdentity.mid_package.Sealing>]
[assembly: GoImplement<throughHolder, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<throughHolder, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<throughHolder, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<throughHolder, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<throughHolder, sealedHere>(Pointer = true)]
[assembly: GoImplement<throughHolder, sealedHere>]
[assembly: GoImplement<throughPointer, go.UnexportedNameIdentity.lib_package.Only>(Pointer = true)]
[assembly: GoImplement<throughPointer, go.UnexportedNameIdentity.lib_package.Only>]
[assembly: GoImplement<throughPointer, go.UnexportedNameIdentity.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<throughPointer, go.UnexportedNameIdentity.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<throughPointer, sealedHere>(Pointer = true)]
[assembly: GoImplement<throughPointer, sealedHere>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(byPointer))]
[assembly: GoFieldAccess(typeof(genericBeside<,>))]
[assembly: GoFieldAccess(typeof(go.UnexportedNameIdentity.lib_package.Counter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABIi2NjY2NjYAAkMACMu2NoACRTYgIDoACE+ggAMCgAbNoKClILCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpSCgoKUgoKCgoKCgoKCgoKCgoKCgpSCgoKClIKUgpaCgoKCgpaCgoKUqKKEuIKClKag", "", "166=main.own.seal")]
[assembly: GoPositionMap("twomethods.go", "twomethods.cs", "ADNWgoKC7oCA6NiSwKKClIKCgpSClIKClIKUgoKClIKWgoKCgoKU")]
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
    internal partial interface genericSealed<T> {}
    internal partial interface oneMore {}
    internal partial interface sealedHere {}
    internal partial interface sealer {}
    internal partial interface sealerToo {}
    internal partial interface severalTimes {}
    internal partial interface threeSeals {}
    internal partial struct all {}
    internal partial struct asserted {}
    internal partial struct belowValue {}
    internal partial struct beside {}
    internal partial struct besideBox {}
    [GoBoxViews] internal partial struct besideCounter {}
    internal partial struct besideGeneric {}
    internal partial struct besideStruct {}
    internal partial struct besideWrapped {}
    [GoBoxViews] internal partial struct byPointer {}
    internal partial struct counter {}
    internal partial struct deep {}
    internal partial struct field {}
    internal partial struct generic<T> {}
    internal partial struct genericBeside<K, T> {}
    internal partial struct genericDeep<T> {}
    [GoValueClone("item")] internal partial struct genericInterfaces<T> {}
    internal partial struct genericOver<T> {}
    [GoValueClone("item")] internal partial struct genericPointer<T> {}
    internal partial struct half {}
    internal partial struct halfPlain {}
    internal partial struct holdsBoth {}
    internal partial struct inner {}
    internal partial struct interfaces {}
    [GoValueClone("held")] internal partial struct of<T> {}
    internal partial struct otherSignature {}
    internal partial struct overMid {}
    internal partial struct overShelf {}
    internal partial struct overThree {}
    internal partial struct own {}
    internal partial struct ownMark {}
    internal partial struct ownNumber {}
    internal partial struct ownOnly {}
    internal partial struct ownPointer {}
    internal partial struct plain {}
    internal partial struct quarter {}
    internal partial struct renamed {}
    internal partial struct renamedOwn {}
    internal partial struct shelf {}
    internal partial struct throughHolder {}
    internal partial struct throughPointer {}
    internal partial struct value {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸUnexportedNameIdentityꓸlib() => builtin.initPackage(typeof(UnexportedNameIdentity.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸUnexportedNameIdentityꓸmid() => builtin.initPackage(typeof(UnexportedNameIdentity.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
