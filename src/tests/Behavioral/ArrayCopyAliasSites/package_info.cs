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
[assembly: GoImplement<A, F>(Pointer = true)]
[assembly: GoImplement<A, F>]
[assembly: GoImplement<AE, F>]
[assembly: GoImplement<B, F>]
[assembly: GoImplement<NA, F>(Pointer = true)]
[assembly: GoImplement<NA, F>]
[assembly: GoImplement<Plain, F>(Pointer = true)]
[assembly: GoImplement<Plain, F>]
[assembly: GoImplement<bumpErr, error>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(A))]
[assembly: GoFieldAccess(typeof(AE))]
[assembly: GoFieldAccess(typeof(Counter))]
[assembly: GoFieldAccess(typeof(H))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 321, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 323, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 325, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 341, 5, 3)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA0aoKSgpAAOFsqUAAsSoKSgpKKCuJSCgoKClIKClKSCtoKCgpSCgqTEtoKCppSCgoKWgoKmgoKygpSCsoKUgrKClIKygpaCooKmgoKCgpSCgoKUgoKUgoKUgoKClIKCgpSCgpSCgpSCgpSCgpaCgpSCgpSCgpaCgoKUgoKCgpSCgpSCgoKmgoKClIKCloKCpoKCgoKCkoKC3KCApLCkoKSgpIKCgpKSkoKSkpKCgoKClIKUgoKCgrKClIKCAAcQooLKgoLugoL+goKmhIKCgpaCloKCgpYADhyCgoKCgoKUgoKCgoKUgoKCqoKCooKkgoKUpoKCgoKCgoKCgoI=", "272-275:1;374-374:1", "106=main.A.First;111=main.A.First;116=main.A.First;121=main.NA.First", "", "271:17,273:17,275:23,314:17,316:23,318:23,321:21,323:21,325:21")]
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
    internal partial struct bumpErr {}
    public partial interface F {}
    [GoBoxViews] [GoValueClone("Arr")] public partial struct A {}
    public partial struct A2 {}
    [GoBoxViews] [GoValueClone("A")] public partial struct AE {}
    [GoValueClone("A")] public partial struct B {}
    [GoValueClone("V")] public partial struct Cell<T> {}
    [GoValueClone("C", "D")] public partial struct CellPair {}
    [GoBoxViews] [GoValueClone("hits")] public partial struct Counter {}
    [GoBoxViews] [GoValueClone("a")] public partial struct H {}
    public partial struct Holder {}
    public partial struct NA {}
    public partial struct Plain {}
    public partial struct Tick {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
