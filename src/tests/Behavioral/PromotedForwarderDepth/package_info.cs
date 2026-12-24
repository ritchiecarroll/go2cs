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
[assembly: GoImplement(typeof(generic<>), typeof(Plain))]
[assembly: GoImplement<V, Plain>(Pointer = true)]
[assembly: GoImplement<V, Plain>]
[assembly: GoImplement<V, go.PromotedForwarderDepth.lib_package.Plain>]
[assembly: GoImplement<above, Plain>(Pointer = true)]
[assembly: GoImplement<above, Plain>]
[assembly: GoImplement<abovePointer, Plain>]
[assembly: GoImplement<aboveViaPointer, Plain>]
[assembly: GoImplement<defined, Plain>]
[assembly: GoImplement<hereAbove, Plain>]
[assembly: GoImplement<libAbove, Plain>]
[assembly: GoImplement<libBoth, Plain>]
[assembly: GoImplement<libPointer, Plain>]
[assembly: GoImplement<overGeneric, Plain>]
[assembly: GoImplement<ptrWrap, Plain>(Pointer = true)]
[assembly: GoImplement<v1, Plain>]
[assembly: GoImplement<wrap, Plain>(Promoted = true)]
[assembly: GoImplement<wrap, Plain>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(middle))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABI2gtgACQoA0wGkAoKUgpSmgoKUuKaCgoKCgpSCgqKCgoKCgoKUgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpSCgoKCgoKCgoKCgg==", "", "212=main.V.Decode")]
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
    internal partial struct above {}
    internal partial struct aboveBothPointers {}
    internal partial struct aboveByOne {}
    internal partial struct aboveFourth {}
    internal partial struct aboveOne {}
    internal partial struct abovePointer {}
    internal partial struct aboveThird {}
    internal partial struct aboveViaPointer {}
    internal partial struct below {}
    internal partial struct belowOne {}
    internal partial struct belowPointer {}
    internal partial struct belowThird {}
    internal partial struct defined {}
    internal partial struct fourth {}
    [GoValueClone("held")] internal partial struct generic<T> {}
    [GoValueClone("held")] internal partial struct genericMiddle<T> {}
    internal partial struct hereAbove {}
    internal partial struct hereOverLib {}
    internal partial struct libAbove {}
    internal partial struct libAboveHidden {}
    internal partial struct libBelow {}
    internal partial struct libBoth {}
    internal partial struct libHidden {}
    internal partial struct libHiddenBelow {}
    internal partial struct libPointer {}
    internal partial struct libTied {}
    [GoBoxViews] internal partial struct middle {}
    internal partial struct otherOrder {}
    internal partial struct outside {}
    internal partial struct overGeneric {}
    internal partial struct ptrWrap {}
    internal partial struct third {}
    internal partial struct tied {}
    internal partial struct tiedOne {}
    internal partial struct tiedPointer {}
    internal partial struct tiedThird {}
    internal partial struct v1 {}
    internal partial struct v2 {}
    internal partial struct v3 {}
    internal partial struct v4 {}
    internal partial struct viaPointer {}
    internal partial struct wrap {}
    public partial interface Plain {}
    public partial struct V {}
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
