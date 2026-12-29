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
using lib = go.ForeignPromotionAtRunTime.trees.lib_package;
// </ImportedTypeAliases>

using go;
using static go.ForeignPromotionAtRunTime.trees_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoForeignPromotion(typeof(S0), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S1), "m", "S0.L4")]
[assembly: GoForeignPromotion(typeof(S101), "m", "L0")]
[assembly: GoForeignPromotion(typeof(S102), "m", "L2")]
[assembly: GoForeignPromotion(typeof(S103), "m", "E7")]
[assembly: GoForeignPromotion(typeof(S107), "m", "L3", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S11), "m", "S9.L4")]
[assembly: GoForeignPromotion(typeof(S111), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S113), "m", "S84.S47.S24.L4")]
[assembly: GoForeignPromotion(typeof(S115), "m", "L2")]
[assembly: GoForeignPromotion(typeof(S117), "m", "S99.L4")]
[assembly: GoForeignPromotion(typeof(S118), "m", "L3", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S12), "m", "E4.E0.L0")]
[assembly: GoForeignPromotion(typeof(S14), "m", "S1.S0.L4")]
[assembly: GoForeignPromotion(typeof(S15), "m", "E7")]
[assembly: GoForeignPromotion(typeof(S16), "m", "L0")]
[assembly: GoForeignPromotion(typeof(S17), "m", "L3", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S18), "m", "E1")]
[assembly: GoForeignPromotion(typeof(S19), "m", "E7")]
[assembly: GoForeignPromotion(typeof(S2), "m", "E4.E0.L0")]
[assembly: GoForeignPromotion(typeof(S20), "m", "L0")]
[assembly: GoForeignPromotion(typeof(S21), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S22), "m", "L5", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S24), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S25), "m", "L2")]
[assembly: GoForeignPromotion(typeof(S27), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S28), "m", "S18.E1")]
[assembly: GoForeignPromotion(typeof(S29), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S3), "m", "L0")]
[assembly: GoForeignPromotion(typeof(S33), "m", "L2")]
[assembly: GoForeignPromotion(typeof(S34), "m", "S33.L2")]
[assembly: GoForeignPromotion(typeof(S38), "m", "L3", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S40), "m", "L3", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S42), "m", "L0")]
[assembly: GoForeignPromotion(typeof(S44), "m", "S42.L0")]
[assembly: GoForeignPromotion(typeof(S45), "m", "S7.E2")]
[assembly: GoForeignPromotion(typeof(S46), "m", "E6.L2")]
[assembly: GoForeignPromotion(typeof(S47), "m", "S24.L4")]
[assembly: GoForeignPromotion(typeof(S48), "m", "E0.L0")]
[assembly: GoForeignPromotion(typeof(S5), "m", "S3.L0")]
[assembly: GoForeignPromotion(typeof(S51), "m", "S48.E0.L0")]
[assembly: GoForeignPromotion(typeof(S54), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S55), "m", "S3.L0")]
[assembly: GoForeignPromotion(typeof(S56), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S57), "m", "S6.L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S59), "m", "S29.L4")]
[assembly: GoForeignPromotion(typeof(S6), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S62), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S7), "m", "E2")]
[assembly: GoForeignPromotion(typeof(S72), "m", "E7")]
[assembly: GoForeignPromotion(typeof(S73), "m", "L2")]
[assembly: GoForeignPromotion(typeof(S74), "m", "S54.L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S75), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S76), "m", "L3", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S77), "m", "E6.L2")]
[assembly: GoForeignPromotion(typeof(S78), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S8), "m", "S5.S3.L0")]
[assembly: GoForeignPromotion(typeof(S80), "m", "L5", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S81), "m", "L1", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S84), "m", "S47.S24.L4")]
[assembly: GoForeignPromotion(typeof(S85), "m", "S24.L4")]
[assembly: GoForeignPromotion(typeof(S87), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S9), "m", "L4")]
[assembly: GoForeignPromotion(typeof(S91), "m", "S47.S24.L4")]
[assembly: GoForeignPromotion(typeof(S93), "m", "E7")]
[assembly: GoForeignPromotion(typeof(S95), "m", "E0.L0")]
[assembly: GoForeignPromotion(typeof(S97), "m", "L5", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(S99), "m", "L4")]
[assembly: GoImplement<S0, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S0, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S1, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S1, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S101, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S101, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S102, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S102, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S103, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S103, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S107, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S11, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S11, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S111, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S111, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S113, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S113, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S115, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S115, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S117, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S117, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S118, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S12, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S12, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S14, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S14, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S15, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S15, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S16, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S16, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S17, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S17, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S18, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S18, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S19, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S19, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S2, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S2, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S20, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S20, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S21, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S21, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S22, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S24, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S24, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S25, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S25, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S27, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S27, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S28, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S28, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S29, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S29, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S3, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S3, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S33, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S33, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S34, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S34, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S38, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S40, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S42, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S42, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S44, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S44, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S45, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S45, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S46, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S46, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S47, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S47, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S48, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S48, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S5, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S5, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S51, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S51, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S54, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S55, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S55, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S56, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S57, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S57, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S59, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S59, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S6, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S62, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S7, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S7, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S72, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S72, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S73, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S73, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S74, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S75, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S75, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S76, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S77, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S77, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S78, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S78, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S79, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Promoted = true)]
[assembly: GoImplement<S8, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S8, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S80, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S81, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S81, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S84, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S84, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S85, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S85, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S87, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S87, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S9, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S9, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S91, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S91, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S93, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S93, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S95, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S95, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
[assembly: GoImplement<S97, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S99, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>(Pointer = true)]
[assembly: GoImplement<S99, go.ForeignPromotionAtRunTime.trees.lib_package.Mer>]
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
[assembly: GoPositionMap("trees.go", "trees.cs", "ANgDzAWUgoKClIK0tIKCxuyCgoKCgrI=")]
// </GoSourcePositionMaps>

namespace go.ForeignPromotionAtRunTime;

using static go.ForeignPromotionAtRunTime.trees_package;
using lib = go.ForeignPromotionAtRunTime.trees.lib_package;

[GoPackage("trees")]
public static partial class trees_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct S0 {}
    public partial struct S1 {}
    public partial struct S10 {}
    public partial struct S100 {}
    public partial struct S101 {}
    public partial struct S102 {}
    public partial struct S103 {}
    public partial struct S104 {}
    public partial struct S105 {}
    public partial struct S106 {}
    public partial struct S107 {}
    public partial struct S108 {}
    public partial struct S109 {}
    public partial struct S11 {}
    public partial struct S110 {}
    public partial struct S111 {}
    public partial struct S112 {}
    public partial struct S113 {}
    public partial struct S114 {}
    public partial struct S115 {}
    public partial struct S116 {}
    public partial struct S117 {}
    public partial struct S118 {}
    public partial struct S119 {}
    public partial struct S12 {}
    public partial struct S13 {}
    public partial struct S14 {}
    public partial struct S15 {}
    public partial struct S16 {}
    public partial struct S17 {}
    public partial struct S18 {}
    public partial struct S19 {}
    public partial struct S2 {}
    public partial struct S20 {}
    public partial struct S21 {}
    public partial struct S22 {}
    public partial struct S23 {}
    public partial struct S24 {}
    public partial struct S25 {}
    public partial struct S26 {}
    public partial struct S27 {}
    public partial struct S28 {}
    public partial struct S29 {}
    public partial struct S3 {}
    public partial struct S30 {}
    public partial struct S31 {}
    public partial struct S32 {}
    public partial struct S33 {}
    public partial struct S34 {}
    public partial struct S35 {}
    public partial struct S36 {}
    public partial struct S37 {}
    public partial struct S38 {}
    public partial struct S39 {}
    public partial struct S4 {}
    public partial struct S40 {}
    public partial struct S41 {}
    public partial struct S42 {}
    public partial struct S43 {}
    public partial struct S44 {}
    public partial struct S45 {}
    public partial struct S46 {}
    public partial struct S47 {}
    public partial struct S48 {}
    public partial struct S49 {}
    public partial struct S5 {}
    public partial struct S50 {}
    public partial struct S51 {}
    public partial struct S52 {}
    public partial struct S53 {}
    public partial struct S54 {}
    public partial struct S55 {}
    public partial struct S56 {}
    public partial struct S57 {}
    public partial struct S58 {}
    public partial struct S59 {}
    public partial struct S6 {}
    public partial struct S60 {}
    public partial struct S61 {}
    public partial struct S62 {}
    public partial struct S63 {}
    public partial struct S64 {}
    public partial struct S65 {}
    public partial struct S66 {}
    public partial struct S67 {}
    public partial struct S68 {}
    public partial struct S69 {}
    public partial struct S7 {}
    public partial struct S70 {}
    public partial struct S71 {}
    public partial struct S72 {}
    public partial struct S73 {}
    public partial struct S74 {}
    public partial struct S75 {}
    public partial struct S76 {}
    public partial struct S77 {}
    public partial struct S78 {}
    public partial struct S79 {}
    public partial struct S8 {}
    public partial struct S80 {}
    public partial struct S81 {}
    public partial struct S82 {}
    public partial struct S83 {}
    public partial struct S84 {}
    public partial struct S85 {}
    public partial struct S86 {}
    public partial struct S87 {}
    public partial struct S88 {}
    public partial struct S89 {}
    public partial struct S9 {}
    public partial struct S90 {}
    public partial struct S91 {}
    public partial struct S92 {}
    public partial struct S93 {}
    public partial struct S94 {}
    public partial struct S95 {}
    public partial struct S96 {}
    public partial struct S97 {}
    public partial struct S98 {}
    public partial struct S99 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignPromotionAtRunTimeꓸtreesꓸlib() => builtin.initPackage(typeof(go.ForeignPromotionAtRunTime.trees.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(trees_package.S119)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class treesᴛS119;
[GoMethodHost(typeof(trees_package.S26)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class treesᴛS26;
[GoMethodHost(typeof(trees_package.S37)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class treesᴛS37;
[GoMethodHost(typeof(trees_package.S53)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class treesᴛS53;
[GoMethodHost(typeof(trees_package.S90)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class treesᴛS90;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class treesᴛS119 {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this S119 recvᴛ) => trees_package.M⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.ForeignPromotionAtRunTime.trees.lib_package.Mer))] [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static @string m(this S119 recvᴛ) => trees_package.m⁔(recvᴛ);
}
partial class treesᴛS26 {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this S26 recvᴛ) => trees_package.M⁔(recvᴛ);
}
partial class treesᴛS37 {
    [global::go.GoPromoted(Depth = 3)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this S37 recvᴛ) => trees_package.M⁔(recvᴛ);
}
partial class treesᴛS53 {
    [global::go.GoPromoted(Depth = 4)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this S53 recvᴛ) => trees_package.M⁔(recvᴛ);
}
partial class treesᴛS90 {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this S90 recvᴛ) => trees_package.M⁔(recvᴛ);
}
// </MethodForwarders>
