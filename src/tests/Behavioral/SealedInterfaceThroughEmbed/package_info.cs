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
[assembly: GoDynamicTypeLift("7374727563747b2a5365616c6564496e746572666163655468726f756768456d6265642f6c69622e436f756e7465727d", "holdsUnnamed_List")]
[assembly: GoDynamicTypeLift("7374727563747b2a5365616c6564496e746572666163655468726f756768456d6265642f6c69622e563b206b657920737472696e677d", "aliasedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b2a5365616c6564496e746572666163655468726f756768456d6265642f6c69622e567d", "unnamed_value")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642e627956616c75657d", "unnamed_valueᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642e686f6c6465723b205365616c656420696e747d", "behindField_value")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642f6c69622e436f756e7465727d", "unnamed_valueᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642f6c69622e4d3b205365616c6564496e746572666163655468726f756768456d6265642f6c69622e567d", "unnamed_valueᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642f6c69622e4d7d", "unnamed_valueᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642f6c69622e563b206520457d", "unnamedOver_value")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642f6c69622e563b2073697a6520696e747d", "packagedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5365616c6564496e746572666163655468726f756768456d6265642f6c69622e567d", "holdsUnnamed_Field")]
[assembly: GoDynamicTypeLift("7374727563747b6e20696e747d", "unnamed_valueᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b76205365616c6564496e746572666163655468726f756768456d6265642f6c69622e563b206520457d", "unnamedOver_valueᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(Exported), "seal", "V")]
[assembly: GoForeignPromotion(typeof(besideBox<>), "mark", "Counted", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(besideBox<>), "seal", "holder.Sealed")]
[assembly: GoForeignPromotion(typeof(besideCounted), "mark", "Counted", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(besideCounted), "seal", "holder.Sealed")]
[assembly: GoForeignPromotion(typeof(besideMarker), "mark", "M")]
[assembly: GoForeignPromotion(typeof(besideMarker), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(box<>), "seal", "V")]
[assembly: GoForeignPromotion(typeof(byPointer), "seal", "V")]
[assembly: GoForeignPromotion(typeof(byValue), "seal", "V")]
[assembly: GoForeignPromotion(typeof(counterBox<>), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counterFirst), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counterPointer), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counting), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(deep), "seal", "byValue.V")]
[assembly: GoForeignPromotion(typeof(extra), "seal", "V")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceThroughEmbed.mid_package.OpenBox), "seal", "Sealed")]
[assembly: GoForeignPromotion(typeof(main_local), "seal", "V")]
[assembly: GoForeignPromotion(typeof(markedAgain), "mark", "M")]
[assembly: GoForeignPromotion(typeof(mixed), "seal", "byValue.V")]
[assembly: GoForeignPromotion(typeof(mixedAgain), "seal", "byValue.V")]
[assembly: GoForeignPromotion(typeof(overText), "seal", "V")]
[assembly: GoForeignPromotion(typeof(ownBelow), "seal", "ownHidden")]
[assembly: GoForeignPromotion(typeof(ownBelow), "seal", "ownHidden.HiddenBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(ownField), "seal", "FieldBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(ownGeneric<>), "seal", "GenericBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(ownHidden), "seal", "HiddenBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(ownHiddenPointer), "seal", "HiddenBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(ownMark), "mark", "Marked")]
[assembly: GoForeignPromotion(typeof(ownMark), "seal", "Marked")]
[assembly: GoForeignPromotion(typeof(ownMid), "seal", "SealedBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(ownSeal), "seal", "holder.Sealed")]
[assembly: GoForeignPromotion(typeof(ownUnnamed), "seal", "UnnamedBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(renamed), "seal", "V")]
[assembly: GoForeignPromotion(typeof(server), "mark", "M")]
[assembly: GoForeignPromotion(typeof(server), "seal", "V")]
[assembly: GoForeignPromotion(typeof(sharing), "seal", "Counter", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(sibling), "seal", "V")]
[assembly: GoForeignPromotion(typeof(throughHidden), "seal", "Holder", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(throughHiddenBox), "seal", "HiddenBox", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(throughMid), "seal", "Mid.V")]
[assembly: GoForeignPromotion(typeof(twice), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceAgain), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceBox<>), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceDeep), "seal", "V")]
[assembly: GoForeignPromotion(typeof(twiceMid), "seal", "Twice.V")]
[assembly: GoForeignPromotion(typeof(twoPointers), "seal", "V")]
[assembly: GoImplement(typeof(besideBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Marked), Pointer = true)]
[assembly: GoImplement(typeof(besideBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Marker), Pointer = true)]
[assembly: GoImplement(typeof(besideBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(box<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed))]
[assembly: GoImplement(typeof(box<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(counterBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(gated<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Gate), Promoted = true)]
[assembly: GoImplement(typeof(overMidBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(ownGeneric<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed))]
[assembly: GoImplement(typeof(ownGeneric<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement(typeof(ownGeneric<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Promoted = true)]
[assembly: GoImplement(typeof(twiceBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed))]
[assembly: GoImplement(typeof(twiceBox<>), typeof(go.SealedInterfaceThroughEmbed.lib_package.Sealed), Pointer = true)]
[assembly: GoImplement<Doc, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<Exported, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<Exported, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<PointerDoc, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<Sealed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<Step, go.SealedInterfaceThroughEmbed.lib_package.Step>(Promoted = true)]
[assembly: GoImplement<belowHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<belowHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<belowHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<besideCounted, go.SealedInterfaceThroughEmbed.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<besideCounted, go.SealedInterfaceThroughEmbed.lib_package.Marked>]
[assembly: GoImplement<besideCounted, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<besideCounted, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<besideCounted, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<besideMarker, go.SealedInterfaceThroughEmbed.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<besideMarker, go.SealedInterfaceThroughEmbed.lib_package.Marked>]
[assembly: GoImplement<besideMarker, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<besideMarker, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<besideMarker, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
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
[assembly: GoImplement<docBox<nint>, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<extra, Mine>(Pointer = true)]
[assembly: GoImplement<extra, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<extra, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<gated<nint>, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<gated<nint>, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<go.SealedInterfaceThroughEmbed.mid_package.OpenBox, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<holder, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<inHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<inHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<inHall, go.SealedInterfaceThroughEmbed.lib_package.Gate>]
[assembly: GoImplement<main_local, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<main_local, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<marked, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<marked, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<markedAgain, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<markedAgain, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<mineBox, Mine>(Promoted = true)]
[assembly: GoImplement<mixed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<mixed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<mixedAgain, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<mixedAgain, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overMidBox<nint>, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overMidBox<nint>, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overMidValue, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overMidValue, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overMidValue, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overOverMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overOverMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overOverMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overOverMidPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overOverMidPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<overOverMidPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<overText, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<overText, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownBelow, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownBelow, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<ownBelow, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownBelow, sealer>(Pointer = true)]
[assembly: GoImplement<ownBelow, sealer>]
[assembly: GoImplement<ownField, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownField, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownGeneric<nint>, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownGeneric<nint>, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<ownHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownHiddenPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownHiddenPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<ownHiddenPointer, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownMark, go.SealedInterfaceThroughEmbed.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<ownMark, go.SealedInterfaceThroughEmbed.lib_package.Marked>(Promoted = true)]
[assembly: GoImplement<ownMark, go.SealedInterfaceThroughEmbed.lib_package.Marked>]
[assembly: GoImplement<ownMark, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<ownMark, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<ownMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<ownMid, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownSeal, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownSeal, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<ownUnnamed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<ownUnnamed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<renamed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<renamed, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<server, error>(Promoted = true)]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Marked>]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Marker>(Pointer = true)]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Marker>]
[assembly: GoImplement<server, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<sharing, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<sharing, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<sibling, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<sibling, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<throughHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<throughHidden, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
[assembly: GoImplement<throughHiddenBox, go.SealedInterfaceThroughEmbed.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<throughHiddenBox, go.SealedInterfaceThroughEmbed.lib_package.Sealed>]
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
[assembly: GoFieldAccess(typeof(go.SealedInterfaceThroughEmbed.lib_package.Counted))]
[assembly: GoFieldAccess(typeof(go.SealedInterfaceThroughEmbed.lib_package.Counter))]
[assembly: GoFieldAccess(typeof(holdsUnnamed))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("behind.go", "behind.cs", "AF9KAAkKAEZEAAkKoAAfHKAAGwSCgpSCgoKCgoKCgoKCgoKCgoKCgoKEhJqCgpSCgoKClIKClIKClJQ=")]
[assembly: GoPositionMap("beside.go", "beside.cs", "ACcsgoKCgoIAHiSCgoKCgoKUgqiCpoKCgoKCgoKClIKCgoKCgoKCgoKClIKUgoKmppQ=")]
[assembly: GoPositionMap("main.go", "main.cs", "ACs2gtoAGzIAESYAFSoANFKCgoLmgpSCgoKCgpSCgpSCgoKUgoKCgoKUgoKClIKSgoKCgoKUgoKCgoKCgoKCgoKCgoKUgoKCgoKCgoKCgoKCgoKCgoKUgoKChISUgpSCgpSCggANFoKCgoKC")]
[assembly: GoPositionMap("unnamed.go", "unnamed.cs", "ABAWADYgooKCgoiCgpaCgoKUgoKCgoKCgpSIgoKCgoKCABEIooiIgoI=")]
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
    internal partial interface sealer {}
    internal partial struct aliasedᴛ1 {}
    [GoLocalName("local")] internal partial struct behindField_local {}
    internal partial struct behindField_value {}
    internal partial struct belowHall {}
    [GoValueClone("value")] internal partial struct besideBox<T> {}
    internal partial struct besideCounted {}
    internal partial struct besideInterface {}
    internal partial struct besideMarker {}
    internal partial struct both {}
    [GoValueClone("value")] internal partial struct box<T> {}
    internal partial struct byPointer {}
    internal partial struct byValue {}
    [GoValueClone("value")] internal partial struct counterBox<T> {}
    [GoBoxViews] internal partial struct counterFirst {}
    internal partial struct counterPointer {}
    [GoBoxViews] internal partial struct counting {}
    internal partial struct deep {}
    [GoValueClone("value")] internal partial struct docBox<T> {}
    internal partial struct extra {}
    [GoValueClone("value")] internal partial struct gated<T> {}
    internal partial struct hiddenByField {}
    internal partial struct holder {}
    [GoBoxViews] internal partial struct holdsUnnamed {}
    internal partial struct holdsUnnamed_Field {}
    internal partial struct holdsUnnamed_List {}
    internal partial struct inHall {}
    internal partial struct keepsBelow<E> {}
    internal partial struct keepsHolder<E> {}
    [GoLocalName("local")] internal partial struct main_local {}
    internal partial struct marked {}
    internal partial struct markedAgain {}
    internal partial struct mineBox {}
    internal partial struct mineDoc {}
    internal partial struct mixed {}
    internal partial struct mixedAgain {}
    internal partial struct noText {}
    internal partial struct otherText {}
    internal partial struct overMid {}
    internal partial struct overMidBeside {}
    [GoValueClone("value")] internal partial struct overMidBox<T> {}
    internal partial struct overMidValue {}
    internal partial struct overOverMid {}
    internal partial struct overOverMidPointer {}
    internal partial struct overText {}
    internal partial struct ownBelow {}
    internal partial struct ownDecode {}
    internal partial struct ownField {}
    [GoValueClone("GenericBox")] internal partial struct ownGeneric<T> {}
    internal partial struct ownHidden {}
    internal partial struct ownHiddenPointer {}
    internal partial struct ownKept<E> {}
    internal partial struct ownMark {}
    internal partial struct ownMid {}
    internal partial struct ownSeal {}
    internal partial struct ownUnnamed {}
    internal partial struct packagedᴛ1 {}
    internal partial struct plain {}
    internal partial struct renamed {}
    internal partial struct server {}
    internal partial struct sharing {}
    internal partial struct sibling {}
    internal partial struct stepDoc {}
    internal partial struct text {}
    internal partial struct textBelow {}
    internal partial struct throughBox {}
    internal partial struct throughHidden {}
    internal partial struct throughHiddenBox {}
    internal partial struct throughMid {}
    internal partial struct tied {}
    internal partial struct twice {}
    internal partial struct twiceAgain {}
    [GoValueClone("value")] internal partial struct twiceBox<T> {}
    internal partial struct twiceDeep {}
    internal partial struct twiceMid {}
    internal partial struct twoPointers {}
    internal partial struct unnamedOver_counted<E> {}
    [GoValueClone("e")] internal partial struct unnamedOver_value<E> {}
    [GoValueClone("e")] internal partial struct unnamedOver_valueᴛ1<E> {}
    internal partial struct unnamed_local {}
    internal partial struct unnamed_type {}
    internal partial struct unnamed_value {}
    internal partial struct unnamed_valueᴛ1 {}
    internal partial struct unnamed_valueᴛ2 {}
    internal partial struct unnamed_valueᴛ3 {}
    internal partial struct unnamed_valueᴛ4 {}
    internal partial struct unnamed_valueᴛ5 {}
    internal partial struct wrongDecode {}
    public partial interface Mine {}
    public partial struct DeepDoc {}
    public partial struct Doc {}
    public partial struct Exported {}
    public partial struct PointerDoc {}
    public partial struct Sealed {}
    public partial struct Step {}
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
