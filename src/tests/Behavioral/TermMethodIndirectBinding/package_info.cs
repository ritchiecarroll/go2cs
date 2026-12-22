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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b207e696e747d", "inlineSum_T")]
[assembly: GoInlineConstraintLift("inlineSum", 0, "inlineSum_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(aInt), typeof(numStringer<aInt>))]
[assembly: GoImplement(typeof(bInt), typeof(numStringer<bInt>))]
[assembly: GoImplement(typeof(cInt), typeof(numStringer<cInt>))]
[assembly: GoImplement(typeof(dInt), typeof(numStringer<dInt>))]
[assembly: GoImplement(typeof(eInt), typeof(numStringer<eInt>))]
[assembly: GoImplement(typeof(fInt), typeof(numStringer<fInt>))]
[assembly: GoImplement(typeof(gInt), typeof(numStringer<gInt>))]
[assembly: GoImplement(typeof(hInt), typeof(numStringer<hInt>))]
[assembly: GoImplement(typeof(iInt), typeof(numStringer<iInt>))]
[assembly: GoImplement(typeof(jInt), typeof(numStringer<jInt>))]
[assembly: GoImplement(typeof(kInt), typeof(numStringer<kInt>))]
[assembly: GoImplement(typeof(lInt), typeof(numStringer<lInt>))]
[assembly: GoImplement(typeof(mInt), typeof(numStringer<mInt>))]
[assembly: GoImplement(typeof(nInt), typeof(numStringer<nInt>))]
[assembly: GoImplement(typeof(oInt), typeof(inlineSum_T<oInt>))]
[assembly: GoImplement(typeof(oInt), typeof(numStringer<oInt>))]
[assembly: GoImplement(typeof(pInt), typeof(numStringer<pInt>))]
[assembly: GoImplement(typeof(qInt), typeof(numStringer<qInt>))]
[assembly: GoImplement(typeof(rInt), typeof(go.TermMethodIndirectBinding.lib_package.Shower<rInt>))]
[assembly: GoImplement(typeof(rInt), typeof(numStringer<rInt>))]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA8oooKCgoKUppCUwKKQgpCCkIKQkqCApJD2qIKClKqQ+JD4kLi4uLi4uLi4uLi4uLi4uLi4uJSCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoI=", "146-146:1;152-152:2;155-155:3")]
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
    internal partial interface inlineSum_T<ΔT> {}
    internal partial struct aInt {}
    internal partial struct bInt {}
    internal partial struct cInt {}
    internal partial struct dInt {}
    internal partial struct eInt {}
    internal partial struct fInt {}
    internal partial struct gInt {}
    internal partial struct hInt {}
    internal partial struct holder<T> {}
    internal partial struct iInt {}
    internal partial struct jInt {}
    internal partial struct kInt {}
    internal partial struct lInt {}
    internal partial struct mInt {}
    internal partial struct nInt {}
    internal partial struct oInt {}
    internal partial struct pInt {}
    internal partial struct qInt {}
    internal partial struct rInt {}
    public partial interface numStringer<ΔT> {}
    public partial struct Box<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸTermMethodIndirectBindingꓸlib() => builtin.initPackage(typeof(TermMethodIndirectBinding.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
