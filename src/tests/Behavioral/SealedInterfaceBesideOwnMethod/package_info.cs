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
[assembly: GoForeignPromotion(typeof(Direct), "span", "Span")]
[assembly: GoForeignPromotion(typeof(Generic<>), "span", "Wrap.Span")]
[assembly: GoForeignPromotion(typeof(Has), "span", "Base")]
[assembly: GoForeignPromotion(typeof(Over), "span", "Wrap.Span")]
[assembly: GoForeignPromotion(typeof(OverPointer), "span", "Wrap.Span")]
[assembly: GoForeignPromotion(typeof(OverSpan), "span", "Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(OverSpanPointer), "span", "Span.ΔSpan")]
[assembly: GoForeignPromotion(typeof(Same), "span", "Wrap.Span")]
[assembly: GoForeignPromotion(typeof(Two), "span", "Wrap.Span")]
[assembly: GoImplement(typeof(Generic<>), typeof(go.SealedInterfaceBesideOwnMethod.emb_package.Span), Pointer = true)]
[assembly: GoImplement(typeof(Generic<>), typeof(go.SealedInterfaceBesideOwnMethod.trace_package.Span))]
[assembly: GoImplement(typeof(Generic<>), typeof(go.SealedInterfaceBesideOwnMethod.trace_package.Span), Pointer = true)]
[assembly: GoImplement(typeof(Generic<>), typeof(go.SealedInterfaceBesideOwnMethod.trace_package.Span), Promoted = true)]
[assembly: GoImplement<Direct, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<Direct, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Direct, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<Direct, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<Field, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<Has, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<Has, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Has, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<Has, go.SealedInterfaceBesideOwnMethod.wide_package.Counter>(Pointer = true)]
[assembly: GoImplement<Over, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<Over, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Over, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<Over, go.SealedInterfaceBesideOwnMethod.wide_package.Counter>(Pointer = true)]
[assembly: GoImplement<Over, go.SealedInterfaceBesideOwnMethod.wide_package.Counter>]
[assembly: GoImplement<OverPointer, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<OverPointer, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<OverPointer, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<OverPointer, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<OverPointer, go.SealedInterfaceBesideOwnMethod.wide_package.Counter>(Pointer = true)]
[assembly: GoImplement<OverSpan, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<OverSpan, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<OverSpan, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<OverSpanPointer, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<OverSpanPointer, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<OverSpanPointer, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<Same, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<Same, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Same, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<Same, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<Two, go.SealedInterfaceBesideOwnMethod.emb_package.Span>(Pointer = true)]
[assembly: GoImplement<Two, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<Two, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<Two, go.SealedInterfaceBesideOwnMethod.trace_package.Span>]
[assembly: GoImplement<Wrap, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
[assembly: GoImplement<go.main_package.Span, go.SealedInterfaceBesideOwnMethod.trace_package.Span>(Promoted = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABMigtiC2gAKEgARDgANCMgAChSCgu6AgKSCgpSCppSCgpSUxMiCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpQ=")]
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
    internal partial struct own {}
    public partial struct Direct {}
    public partial struct Field {}
    [GoValueClone("value")] public partial struct Generic<T> {}
    public partial struct Has {}
    public partial struct Over {}
    public partial struct OverPointer {}
    public partial struct OverSpan {}
    public partial struct OverSpanPointer {}
    public partial struct Same {}
    public partial struct Span {}
    public partial struct Two {}
    public partial struct Wrap {}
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
