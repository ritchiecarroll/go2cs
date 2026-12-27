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
global using ifacelibꓸFigure = go.EmbeddedIfaceSecondAssert.shapes_package.Shape;
global using ifacelibꓸOpen = go.EmbeddedIfaceSecondAssert.ifacelib_package.hidden;
// </ImportedTypeAliases>

using go;
using static go.main_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4d697373696e6728297d", "main_typeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b4f74686572282920737472696e677d", "main_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b5365636f6e64282920737472696e677d", "main_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b6e616d65282920737472696e677d", "describe_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<DeepDoc, io_package.Reader>]
[assembly: GoImplement<NV, Namer>]
[assembly: GoImplement<NV, Worker>(Promoted = true)]
[assembly: GoImplement<NV, Worker>]
[assembly: GoImplement<ReadWriter, io_package.Reader>]
[assembly: GoImplement<ReadWriter, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<ReadWriter, io_package.Writer>]
[assembly: GoImplement<Reader, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<Registry, go.EmbeddedIfaceSecondAssert.ifacelib_package.Registry>]
[assembly: GoImplement<figure, Namer>]
[assembly: GoImplement<hiddenByNumber, go.EmbeddedIfaceSecondAssert.ifacelib_package.Registry>]
[assembly: GoImplement<impl, Namer>]
[assembly: GoImplement<impl, Worker>]
[assembly: GoImplement<impl, worker>]
[assembly: GoImplement<libHolder, go.EmbeddedIfaceSecondAssert.ifacelib_package.Pair>(Promoted = true)]
[assembly: GoImplement<lowOption, go.EmbeddedIfaceSecondAssert.ifacelib_package.Registry>(Promoted = true)]
[assembly: GoImplement<nameOwn, Namer>]
[assembly: GoImplement<nearPair, pair>(Pointer = true)]
[assembly: GoImplement<nearPairOnly, pair>(Promoted = true)]
[assembly: GoImplement<nearPairOnly, pair>]
[assembly: GoImplement<nv, worker>(Promoted = true)]
[assembly: GoImplement<otherPair, pair>]
[assembly: GoImplement<outer, go.EmbeddedIfaceSecondAssert.ifacelib_package.Hidden>(Promoted = true)]
[assembly: GoImplement<outerG, Source<nint>>(Promoted = true)]
[assembly: GoImplement<outerp, go.EmbeddedIfaceSecondAssert.ifacelib_package.Hidden>(Promoted = true)]
[assembly: GoImplement<ownHolder, Pair>(Promoted = true)]
[assembly: GoImplement<ownHolder, Pair>]
[assembly: GoImplement<pairHolder, pair>(Promoted = true)]
[assembly: GoImplement<pairImpl, pair>]
[assembly: GoImplement<partialG, Namer>]
[assembly: GoImplement<sourceImpl, Namer>]
[assembly: GoImplement<sourceImpl, Source<nint>>]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<third, Pair>]
[assembly: GoImplement<throughNear, pair>(Pointer = true)]
[assembly: GoImplement<throughNear, pair>]
[assembly: GoImplement<wrap, go.EmbeddedIfaceSecondAssert.ifacelib_package.Hidden>(Promoted = true)]
[assembly: GoImplement<wrapG, Namer>]
[assembly: GoImplement<wrapG, Source<nint>>(Promoted = true)]
[assembly: GoImplement<wrapG, Source<nint>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Doc))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("EmbeddedIfaceSecondAssert.go", "EmbeddedIfaceSecondAssert.cs", "ACdKgoKCABgoABIeggAIDAAUHgARFoIAGhYAEBQAFhIAiAGMAYIADBAADg6CgpSmgpSmgpSClJS0xAAtFoKClIKCgpSCgoKCgoKCgoKCgoKCgpaCgoKWgoKCgpSUgIKUpIKUlJSCgpSClKKCgoKCgoKCgoKmgoKCgoKCgpSCgoKCpoKCgpSyiqKCgoKmgoKCgrKCgoKClICClKSUgoKSgpSkgpSS", "387-392:1", "", "580=Invoke/1/1/5")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface describe_type {}
    internal partial interface lacker {}
    internal partial interface localTagger {}
    internal partial interface main_type {}
    internal partial interface main_typeᴛ1 {}
    internal partial interface main_typeᴛ2 {}
    internal partial interface namer {}
    internal partial interface pair {}
    internal partial interface worker {}
    internal partial struct figure {}
    internal partial struct firstOwn {}
    internal partial struct hiddenByField {}
    internal partial struct hiddenByMethod {}
    internal partial struct hiddenByNumber {}
    internal partial struct hiddenByTwo {}
    internal partial struct hiddenInLib {}
    internal partial struct impl {}
    internal partial struct libHolder {}
    internal partial struct lowEntry {}
    internal partial struct lowOption {}
    internal partial struct lowerEntry {}
    [GoLocalName("local")] internal partial struct main_local {}
    internal partial struct mixedPair {}
    internal partial struct nameOwn {}
    internal partial struct nearPair {}
    internal partial struct nearPairOnly {}
    internal partial struct nv {}
    internal partial struct otherPair {}
    internal partial struct outer {}
    internal partial struct outerG {}
    internal partial struct outerp {}
    internal partial struct overOpen {}
    internal partial struct overOpenPointer {}
    internal partial struct overShown {}
    internal partial struct ownHolder {}
    internal partial struct ownOther {}
    internal partial struct pairHolder {}
    internal partial struct pairImpl {}
    internal partial struct partialG {}
    internal partial struct sourceImpl {}
    internal partial struct third {}
    internal partial struct throughNear {}
    internal partial struct twoDepths {}
    internal partial struct twoProviders {}
    internal partial struct wrap {}
    internal partial struct wrapG {}
    internal partial struct Δpartial {}
    public partial interface Namer {}
    public partial interface Pair {}
    public partial interface Source<T> {}
    public partial interface Worker {}
    public partial struct DeepDoc {}
    [GoBoxViews] public partial struct Doc {}
    public partial struct Drawing {}
    public partial struct NV {}
    public partial struct PointerDoc {}
    public partial struct PointerDrawing {}
    public partial struct ReadWriter {}
    public partial struct Reader {}
    public partial struct Registry {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.hiddenByMethod)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛhiddenByMethod;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛhiddenByMethod {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string First(this hiddenByMethod recvᴛ) => main_package.First⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Second(this hiddenByMethod recvᴛ) => main_package.Second⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string pair(this hiddenByMethod _) => main_package.pair⁔(_);
}
// </MethodForwarders>
