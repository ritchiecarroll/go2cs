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
[assembly: GoImplement<point, sayer>(Pointer = true)]
[assembly: GoImplement<point, shower>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.PromotedPointerEmbedDeferGo.lib_package.Counter))]
[assembly: GoFieldAccess(typeof(go.PromotedPointerEmbedDeferGo.lib_package.Tally))]
[assembly: GoFieldAccess(typeof(midv))]
[assembly: GoFieldAccess(typeof(outer))]
[assembly: GoFieldAccess(typeof(point))]
[assembly: GoFieldAccess(typeof(ptrThenValue))]
[assembly: GoFieldAccess(typeof(valueBelow))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 217, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 243, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 432, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 440, 5, 3)]
[assembly: GoBoundedGoroutine("main.cs", 453, 5, 4)]
[assembly: GoBoundedGoroutine("main.cs", 462, 5, 5, false)]
[assembly: GoBoundedGoroutine("main.cs", 431, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 439, 5, 3)]
[assembly: GoBoundedGoroutine("main.cs", 452, 5, 4)]
[assembly: GoBoundedGoroutine("main.cs", 461, 5, 5)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAwalJSUloKCpoKCqABYXIKSpoKSgpSCkpSCgpSCkKKSqIKSgoKUgpKClIKSgpSCkoKUgpKWooKClIKSgpiigoKUgpKClIKSgpSigqyigoKUgpKClIKSgpSigqqCkoKUgpKClIKSgpSikoKmopKCpqKSgqaigoKClKKCgoKWooKCgpaCkoKmgpKCqIKSgpSCkoKUgpKCqKKCksSC2IKCtJaigoKUgqiCgpKC7IKAkoKqgoCSgpKClIKAkoKSgpSCgoKCkpKCgoKCkpKCkoKQkIKSkoKCgoKCkpKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "98-98:1;308-308:1;316-316:1;323-323:1;344-344:1", "", "", "198:17,204:17,210:17,217:21,224:17,230:17,236:17,243:21,249:17,255:17,295:17,303:17,311:17,352:17,387:17,390:17,412:17,422:17", "143:39,144:9,399:56,400:9,407:47,408:9,417:44,418:9")]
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
    internal partial interface sayer {}
    internal partial interface shower {}
    internal partial struct alt {}
    internal partial struct chained {}
    internal partial struct counted {}
    internal partial struct deep {}
    [GoBoxViews] internal partial struct midv {}
    internal partial struct mixed {}
    internal partial struct outer {}
    internal partial struct panelHolder {}
    internal partial struct panelValue {}
    internal partial struct point {}
    internal partial struct ptrThenValue {}
    internal partial struct pvpv {}
    internal partial struct twoPtr {}
    internal partial struct twoPtrValue {}
    internal partial struct valueBelow {}
    internal partial struct wrap2 {}
    public partial struct Counter {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸPromotedPointerEmbedDeferGoꓸlib() => builtin.initPackage(typeof(PromotedPointerEmbedDeferGo.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
