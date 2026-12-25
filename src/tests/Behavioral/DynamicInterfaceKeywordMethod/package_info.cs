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
[assembly: GoDynamicTypeLift("696e746572666163657b446561646c696e6528292028696e742c20626f6f6c293b20676f3263732f44796e616d6963496e746572666163654b6579776f72644d6574686f642e54427d", "commandContext_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4b696e64282920737472696e673b207072697661746528297d", "direct_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(go.DynamicInterfaceKeywordMethod.wide_package.Door), "lock")]
[assembly: GoForeignPromotion(typeof(mine), "lock", "Gate")]
[assembly: GoForeignPromotion(typeof(mineWide), "lock", "Wide")]
[assembly: GoForeignPromotion(typeof(mineWide), "seal", "Wide")]
[assembly: GoForeignPromotion(typeof(overBeside), "base", "Tag")]
[assembly: GoForeignPromotion(typeof(overDoor), "lock", "Door")]
[assembly: GoForeignPromotion(typeof(overDoorPointer), "lock", "Door")]
[assembly: GoForeignPromotion(typeof(overFarLock), "lock", "Far.Holds.Gate")]
[assembly: GoForeignPromotion(typeof(overKnob), "lock", "Knob", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(overNamed), "lock", "Holds.Gate")]
[assembly: GoForeignPromotion(typeof(wideUnsealed), "lock", "HoldsLocker.Locker")]
[assembly: GoForeignPromotion(typeof(wideUnsealed), "seal", "Unsealed")]
[assembly: GoImplement(typeof(apartGeneric<>), typeof(go.DynamicInterfaceKeywordMethod.wide_package.Locker), Promoted = true)]
[assembly: GoImplement(typeof(apartGeneric<>), typeof(go.DynamicInterfaceKeywordMethod.wide_package.Titler), Promoted = true)]
[assembly: GoImplement(typeof(genericCloser<>), typeof(closer), Promoted = true)]
[assembly: GoImplement(typeof(genericGate<>), typeof(go.DynamicInterfaceKeywordMethod.lib_package.Gate), Promoted = true)]
[assembly: GoImplement(typeof(genericTwo<>), typeof(onlySealed), Promoted = true)]
[assembly: GoImplement(typeof(overFarGeneric<>), typeof(go.DynamicInterfaceKeywordMethod.lib_package.Gate), Promoted = true)]
[assembly: GoImplement<apart, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<apart, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<apart, go.DynamicInterfaceKeywordMethod.wide_package.Titler>(Promoted = true)]
[assembly: GoImplement<apart, onlyGate>(Pointer = true)]
[assembly: GoImplement<apart, onlyGate>]
[assembly: GoImplement<apartGeneric<nint>, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<apartGeneric<nint>, go.DynamicInterfaceKeywordMethod.wide_package.Gate>]
[assembly: GoImplement<apartMore, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<apartMore, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<apartMore, go.DynamicInterfaceKeywordMethod.wide_package.Titler>(Promoted = true)]
[assembly: GoImplement<apartMore, onlyGate>(Pointer = true)]
[assembly: GoImplement<apartMore, onlyGate>]
[assembly: GoImplement<apartNamed, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<apartNamed, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<apartNamed, go.DynamicInterfaceKeywordMethod.wide_package.Titler>(Promoted = true)]
[assembly: GoImplement<apartNamed, onlyGate>(Pointer = true)]
[assembly: GoImplement<apartNamed, onlyGate>]
[assembly: GoImplement<apartOwn, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<apartOwn, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<apartOwn, onlyGate>(Pointer = true)]
[assembly: GoImplement<apartOwn, onlyGate>]
[assembly: GoImplement<apartPointers, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<apartPointers, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<apartPointers, go.DynamicInterfaceKeywordMethod.wide_package.Titler>(Promoted = true)]
[assembly: GoImplement<apartPointers, onlyGate>(Pointer = true)]
[assembly: GoImplement<apartPointers, onlyGate>]
[assembly: GoImplement<belowCloser, closer>(Promoted = true)]
[assembly: GoImplement<belowCloser, nameSealed>(Pointer = true)]
[assembly: GoImplement<belowCloser, nameSealed>]
[assembly: GoImplement<belowGeneric, closer>(Promoted = true)]
[assembly: GoImplement<belowGeneric, nameSealed>(Pointer = true)]
[assembly: GoImplement<belowGeneric, nameSealed>]
[assembly: GoImplement<belowPointer, closer>(Promoted = true)]
[assembly: GoImplement<belowPointer, nameSealed>(Pointer = true)]
[assembly: GoImplement<belowPointer, nameSealed>]
[assembly: GoImplement<door, closer>]
[assembly: GoImplement<door, onlySealed>]
[assembly: GoImplement<gateBeside, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<gateBeside, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Promoted = true)]
[assembly: GoImplement<gateBeside, onlyGate>(Pointer = true)]
[assembly: GoImplement<gateBeside, onlyGate>]
[assembly: GoImplement<genericCloser<@string>, nameSealed>(Pointer = true)]
[assembly: GoImplement<genericCloser<nint>, nameSealed>(Pointer = true)]
[assembly: GoImplement<genericCloser<nint>, nameSealed>]
[assembly: GoImplement<genericGate<nint>, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<genericGate<nint>, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<genericTwo<@string>, nameSealed>(Pointer = true)]
[assembly: GoImplement<genericTwo<nint>, nameSealed>]
[assembly: GoImplement<go.DynamicInterfaceKeywordMethod.wide_package.Door, go.DynamicInterfaceKeywordMethod.wide_package.Gate>]
[assembly: GoImplement<go.DynamicInterfaceKeywordMethod.wide_package.Door, onlyGate>]
[assembly: GoImplement<harness, TB>]
[assembly: GoImplement<holdsCloser, closer>(Promoted = true)]
[assembly: GoImplement<holdsCloser, nameSealed>(Pointer = true)]
[assembly: GoImplement<holdsCloser, nameSealed>]
[assembly: GoImplement<holdsOnly, onlySealed>(Promoted = true)]
[assembly: GoImplement<mine, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<mine, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Pointer = true)]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Locker>]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Sealer>(Pointer = true)]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Sealer>]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<mineWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<mineWide, onlyGate>(Pointer = true)]
[assembly: GoImplement<mineWide, onlyGate>]
[assembly: GoImplement<onlyBeside, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<onlyBeside, onlyGate>(Pointer = true)]
[assembly: GoImplement<onlyBeside, onlyGate>(Promoted = true)]
[assembly: GoImplement<onlyBeside, onlyGate>]
[assembly: GoImplement<overApart, go.DynamicInterfaceKeywordMethod.wide_package.Gate>(Pointer = true)]
[assembly: GoImplement<overApart, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<overApart, go.DynamicInterfaceKeywordMethod.wide_package.Titler>(Promoted = true)]
[assembly: GoImplement<overApart, onlyGate>(Pointer = true)]
[assembly: GoImplement<overApart, onlyGate>]
[assembly: GoImplement<overBelow, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overBelow, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overBelow, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overBelowPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overBelowPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overBelowPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overBeside, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overBeside, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overBeside, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overBeside, go.DynamicInterfaceKeywordMethod.lib_package.Mark>(Pointer = true)]
[assembly: GoImplement<overBeside, go.DynamicInterfaceKeywordMethod.lib_package.Mark>]
[assembly: GoImplement<overBoth, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overBoth, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overBoth, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overBoth, go.DynamicInterfaceKeywordMethod.lib_package.Mark>(Promoted = true)]
[assembly: GoImplement<overDoor, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overDoor, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overDoorPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overDoorPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFar, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFar, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overFar, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFarDefined, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFarDefined, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overFarDefined, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFarGeneric<nint>, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFarGeneric<nint>, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFarLock, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFarLock, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overFarLock, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFarNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFarNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overFarNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFarValue, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFarValue, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overFarValue, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overFarther, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overFarther, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overFarther, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overGate, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overGate, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overGate, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overKnob, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overKnob, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overLibNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overLibNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overLibNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overMine, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overMine, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overMine, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overMineWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<overMineWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Promoted = true)]
[assembly: GoImplement<overMineWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<overMineWide, onlyGate>(Pointer = true)]
[assembly: GoImplement<overMineWide, onlyGate>]
[assembly: GoImplement<overNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overNamed, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overOverWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<overOverWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Promoted = true)]
[assembly: GoImplement<overOverWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<overOverWide, onlyGate>(Pointer = true)]
[assembly: GoImplement<overOverWide, onlyGate>]
[assembly: GoImplement<overPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overPointer, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overPointers, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overPointers, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overPointers, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overTwice, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overTwice, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overTwice, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overValue, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Pointer = true)]
[assembly: GoImplement<overValue, go.DynamicInterfaceKeywordMethod.lib_package.Gate>(Promoted = true)]
[assembly: GoImplement<overValue, go.DynamicInterfaceKeywordMethod.lib_package.Gate>]
[assembly: GoImplement<overWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<overWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Promoted = true)]
[assembly: GoImplement<overWide, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<overWide, onlyGate>(Pointer = true)]
[assembly: GoImplement<overWide, onlyGate>]
[assembly: GoImplement<overWidePointer, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<overWidePointer, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Promoted = true)]
[assembly: GoImplement<overWidePointer, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<overWidePointer, onlyGate>(Pointer = true)]
[assembly: GoImplement<overWidePointer, onlyGate>]
[assembly: GoImplement<ownSealed, closer>(Promoted = true)]
[assembly: GoImplement<ownSealed, nameSealed>(Pointer = true)]
[assembly: GoImplement<ownSealed, nameSealed>]
[assembly: GoImplement<turnstile, closer>(Pointer = true)]
[assembly: GoImplement<turnstile, onlySealed>(Pointer = true)]
[assembly: GoImplement<twoBelow, nameSealed>(Pointer = true)]
[assembly: GoImplement<twoBelow, nameSealed>]
[assembly: GoImplement<twoBelow, onlySealed>(Promoted = true)]
[assembly: GoImplement<twoEmbeds, nameSealed>(Pointer = true)]
[assembly: GoImplement<twoEmbeds, nameSealed>]
[assembly: GoImplement<twoEmbeds, onlySealed>(Promoted = true)]
[assembly: GoImplement<wideApart, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<wideApart, go.DynamicInterfaceKeywordMethod.wide_package.Sealer>(Promoted = true)]
[assembly: GoImplement<wideApart, go.DynamicInterfaceKeywordMethod.wide_package.Titler>(Promoted = true)]
[assembly: GoImplement<wideApart, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<wideApart, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<wideApart, onlyGate>(Pointer = true)]
[assembly: GoImplement<wideApart, onlyGate>]
[assembly: GoImplement<wideUnsealed, go.DynamicInterfaceKeywordMethod.wide_package.Locker>(Promoted = true)]
[assembly: GoImplement<wideUnsealed, go.DynamicInterfaceKeywordMethod.wide_package.Sealer>(Pointer = true)]
[assembly: GoImplement<wideUnsealed, go.DynamicInterfaceKeywordMethod.wide_package.Sealer>]
[assembly: GoImplement<wideUnsealed, go.DynamicInterfaceKeywordMethod.wide_package.Wide>(Pointer = true)]
[assembly: GoImplement<wideUnsealed, go.DynamicInterfaceKeywordMethod.wide_package.Wide>]
[assembly: GoImplement<wideUnsealed, onlyGate>(Pointer = true)]
[assembly: GoImplement<wideUnsealed, onlyGate>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(door))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("apart.go", "apart.cs", "AAwWAF16goKClJSCooKy0rKy0rKyxIKCgoKCgoKCgoKCgoKCgpSC")]
[assembly: GoPositionMap("behind.go", "behind.cs", "AEJCgoKC0tLSAAgEgoKCgoKCgoKCgoKClIKm")]
[assembly: GoPositionMap("far.go", "far.cs", "ADo8lKKygvLSsoKUgoKCgoKCgoKCgpSC")]
[assembly: GoPositionMap("main.go", "main.cs", "ABAogoL8goiClAAHKILkgoiClKaClpaUlJQ=")]
[assembly: GoPositionMap("promoted.go", "promoted.cs", "ABgogoLYgICigICigIDYACc8lKKUgpSCpoCCosimgoKClIKCgoKCgoKC")]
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
    internal partial interface closer {}
    internal partial interface commandContext_type {}
    internal partial interface direct_type {}
    internal partial interface nameSealed {}
    internal partial interface onlyGate {}
    internal partial interface onlySealed {}
    internal partial struct apart {}
    [GoValueClone("v")] internal partial struct apartGeneric<T> {}
    internal partial struct apartMore {}
    internal partial struct apartNamed {}
    internal partial struct apartOwn {}
    internal partial struct apartPointers {}
    internal partial struct belowCloser {}
    internal partial struct belowGeneric {}
    internal partial struct belowPointer {}
    internal partial struct beside {}
    internal partial struct door {}
    internal partial struct gate {}
    internal partial struct gateBeside {}
    [GoValueClone("value")] internal partial struct genericCloser<T> {}
    [GoValueClone("v")] internal partial struct genericGate<T> {}
    [GoValueClone("value")] internal partial struct genericTwo<T> {}
    internal partial struct harness {}
    internal partial struct holdsCloser {}
    internal partial struct holdsOnly {}
    internal partial struct mine {}
    internal partial struct mineWide {}
    internal partial struct named {}
    internal partial struct onlyBeside {}
    internal partial struct overApart {}
    internal partial struct overBelow {}
    internal partial struct overBelowPointer {}
    internal partial struct overBeside {}
    internal partial struct overBoth {}
    internal partial struct overDoor {}
    internal partial struct overDoorPointer {}
    internal partial struct overFar {}
    internal partial struct overFarDefined {}
    [GoValueClone("v")] internal partial struct overFarGeneric<T> {}
    internal partial struct overFarLock {}
    internal partial struct overFarNamed {}
    internal partial struct overFarValue {}
    internal partial struct overFarther {}
    internal partial struct overGate {}
    internal partial struct overKnob {}
    internal partial struct overLibNamed {}
    internal partial struct overMine {}
    internal partial struct overMineWide {}
    internal partial struct overNamed {}
    internal partial struct overOverWide {}
    internal partial struct overPointer {}
    internal partial struct overPointers {}
    internal partial struct overTwice {}
    internal partial struct overValue {}
    internal partial struct overWide {}
    internal partial struct overWidePointer {}
    internal partial struct ownSealed {}
    internal partial struct turnstile {}
    internal partial struct twoBelow {}
    internal partial struct twoEmbeds {}
    internal partial struct wideApart {}
    internal partial struct wideUnsealed {}
    public partial interface TB {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸDynamicInterfaceKeywordMethodꓸwide() => builtin.initPackage(typeof(DynamicInterfaceKeywordMethod.wide_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
