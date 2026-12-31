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
[assembly: GoTypeAlias("XA", "go.main_package.X")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<A3, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<A3, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<A6, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<A6, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<A9, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<A9, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<AX, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<AX, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<B4, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<B4, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<B5, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<B5, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<BG, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<BG, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<Both, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Both, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<Both, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Both, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>]
[assembly: GoImplement<BoxOuter, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<BoxOuter, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>]
[assembly: GoImplement<Dir5, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Dir5, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<DirD, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<DirD, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<DirG, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<DirG, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<DirH, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<DirH, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<H, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<H, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>]
[assembly: GoImplement<NA, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<NA, fmt_package.Stringer>]
[assembly: GoImplement<NB, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<NB, fmt_package.Stringer>]
[assembly: GoImplement<Outer, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Outer, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<PtrH, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<PtrH, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>]
[assembly: GoImplement<PtrOuter, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<PtrOuter, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<Shallow, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Shallow, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<W2, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<W2, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<Wrap, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Wrap, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<Y2WD, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<Y2WD, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<YD, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<YD, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<YD5, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<YD5, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<YG, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<YG, go.PromotedThroughExportedForeignEmbed.lib_package.Decoder>]
[assembly: GoImplement<go.PromotedThroughExportedForeignEmbed.lib_package.DayBuilder, counter>]
[assembly: GoImplement<outer, Bumper>(Pointer = true)]
[assembly: GoImplement<outer, go.PromotedThroughExportedForeignEmbed.lib_package.Namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Outer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("chain.go", "chain.cs", "ABAcgoKCgoKUgoKClJSCgoKCgoKC")]
[assembly: GoPositionMap("main.go", "main.cs", "AEFMAJAB3AEAIDiUAA4WgoKClMKClIKClIKUgoKUgpaCooKYgoKCgoKWgoKCgoKCgoKUgoKCgpSCgoKCgpSCgoKilIKCgoKClIKCgoKCggAIAoKClIKCgoKCgoKCggAIAoKCgoKCgoKCgpSCgoKCgoKCgoKCgpSCgoKCgoKCgoKCgpSCgoKWlA==", "", "194=PromotedThroughExportedForeignEmbed/lib.holder.N;254=main.X.Decode;270=main.X.Decode;284=main.X.Decode")]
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
    internal partial interface counter {}
    internal partial struct deep {}
    internal partial struct mid {}
    internal partial struct outer {}
    internal partial struct week {}
    public partial interface Bumper {}
    public partial struct A3 {}
    public partial struct A6 {}
    public partial struct A9 {}
    public partial struct AX {}
    public partial struct B4 {}
    public partial struct B5 {}
    public partial struct BG {}
    public partial struct Both {}
    public partial struct BoxOuter {}
    public partial struct D {}
    public partial struct D5 {}
    public partial struct DG {}
    public partial struct DH {}
    public partial struct Dir5 {}
    public partial struct DirD {}
    public partial struct DirG {}
    public partial struct DirH {}
    public partial struct Gn<T> {}
    public partial struct H {}
    public partial struct L {}
    public partial struct L6 {}
    public partial struct Mid9 {}
    public partial struct NA {}
    public partial struct NB {}
    [GoBoxViews] public partial struct Outer {}
    public partial struct PtrH {}
    public partial struct PtrOuter {}
    public partial struct Shallow {}
    public partial struct W2 {}
    public partial struct WD {}
    public partial struct Wrap {}
    public partial struct X {}
    public partial struct Y {}
    public partial struct Y2 {}
    public partial struct Y2WD {}
    public partial struct YD {}
    public partial struct YD5 {}
    public partial struct YG {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(net.netip_package));
    // </ImportInitializers>
}
