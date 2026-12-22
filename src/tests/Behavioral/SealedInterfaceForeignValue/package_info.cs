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
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Box<>), "describe")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.BoxHolder<>), "describe", "Box")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Counter), "describe", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.DeepHolder), "describe", "Holder", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Hits), "describe", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Holder), "describe", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Named), "describe")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.OptionFunc), "apply")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Path), "describe")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Renamed), "describe", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.SharedHits), "describe", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Twice), "describe", "Wrapped.Named")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.WithName), "apply")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.Wrapped), "describe", "Named")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.hits), "describe", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.mid_package.Plain), "describe", "Named")]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.mid_package.Rival), "describe", "Named")]
[assembly: GoForeignPromotion(typeof(holder), "describe", "Holder", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(shared), "describe", "SharedHits", Forwarded = true)]
[assembly: GoImplement(typeof(go.SealedInterfaceForeignValue.lib_package.Box<>), typeof(go.SealedInterfaceForeignValue.lib_package.describer))]
[assembly: GoImplement(typeof(go.SealedInterfaceForeignValue.lib_package.Box<>), typeof(go.SealedInterfaceForeignValue.lib_package.describer), Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.BoxHolder<bool>, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Counter, go.SealedInterfaceForeignValue.lib_package.describer>(Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.DeepHolder, go.SealedInterfaceForeignValue.lib_package.Describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.DeepHolder, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Hits, go.SealedInterfaceForeignValue.lib_package.describer>(Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Holder, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Named, go.SealedInterfaceForeignValue.lib_package.describer>(Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.OptionFunc, go.SealedInterfaceForeignValue.lib_package.Option>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.OptionFunc, go.SealedInterfaceForeignValue.lib_package.option>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Path, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Renamed, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.SharedHits, go.SealedInterfaceForeignValue.lib_package.describer>(Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.SharedHits, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Twice, go.SealedInterfaceForeignValue.lib_package.Describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Twice, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.WithName, go.SealedInterfaceForeignValue.lib_package.option>(Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.WithName, go.SealedInterfaceForeignValue.lib_package.option>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.Wrapped, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.lib_package.hits, go.SealedInterfaceForeignValue.lib_package.describer>(Pointer = true)]
[assembly: GoImplement<go.SealedInterfaceForeignValue.mid_package.Plain, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<go.SealedInterfaceForeignValue.mid_package.Rival, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<holder, go.SealedInterfaceForeignValue.lib_package.Describer>(Pointer = true)]
[assembly: GoImplement<holder, go.SealedInterfaceForeignValue.lib_package.Describer>]
[assembly: GoImplement<holder, go.SealedInterfaceForeignValue.lib_package.describer>(Pointer = true)]
[assembly: GoImplement<holder, go.SealedInterfaceForeignValue.lib_package.describer>]
[assembly: GoImplement<shared, go.SealedInterfaceForeignValue.lib_package.Describer>(Pointer = true)]
[assembly: GoImplement<shared, go.SealedInterfaceForeignValue.lib_package.Describer>]
[assembly: GoImplement<shared, go.SealedInterfaceForeignValue.lib_package.describer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.SealedInterfaceForeignValue.lib_package.Settings))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABEohICSgoCSloKCgoKWgoKUgoKCgpaClpaCloKWgoKCloCSgoI=", "22-22:1;24-24:2;67-67:3", "", "", "", "60:40,61:9")]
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
    internal partial struct holder {}
    internal partial struct shared {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceForeignValueꓸlib() => builtin.initPackage(typeof(SealedInterfaceForeignValue.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceForeignValueꓸmid() => builtin.initPackage(typeof(SealedInterfaceForeignValue.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
