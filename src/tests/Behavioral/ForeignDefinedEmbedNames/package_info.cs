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
[assembly: GoImplement<a15M, markerM>(Pointer = true)]
[assembly: GoImplement<a15M, markerM>]
[assembly: GoImplement<a16M, markerM>(Pointer = true)]
[assembly: GoImplement<a16M, markerM>]
[assembly: GoImplement<a17M, markerM>(Pointer = true)]
[assembly: GoImplement<a17M, markerM>]
[assembly: GoImplement<bothM, markerM>(Pointer = true)]
[assembly: GoImplement<bothM, markerM>]
[assembly: GoImplement<dtopM, markerM>(Pointer = true)]
[assembly: GoImplement<dtopM, markerM>]
[assembly: GoImplement<go.ForeignDefinedEmbedNames.lib_package.MD, kinder>]
[assembly: GoImplement<hmLow, kinder>(Pointer = true)]
[assembly: GoImplement<hmLow, kinder>]
[assembly: GoImplement<says, namer>]
[assembly: GoImplement<says, tagger>]
[assembly: GoImplement<top2M, markerM>(Pointer = true)]
[assembly: GoImplement<top2M, markerM>]
[assembly: GoImplement<topM, markerM>(Pointer = true)]
[assembly: GoImplement<topM, markerM>]
[assembly: GoImplement<w1, namer>(Promoted = true)]
[assembly: GoImplement<w1, namer>]
[assembly: GoImplement<w2, namer>(Promoted = true)]
[assembly: GoImplement<w2, namer>]
[assembly: GoImplement<w3, namer>(Promoted = true)]
[assembly: GoImplement<w3, namer>]
[assembly: GoImplement<w4, namer>(Promoted = true)]
[assembly: GoImplement<w4, namer>]
[assembly: GoImplement<w5, tagger>(Promoted = true)]
[assembly: GoImplement<w5, tagger>]
[assembly: GoImplement<w6, namer>(Promoted = true)]
[assembly: GoImplement<w6, namer>]
[assembly: GoImplement<xg, kinder>(Pointer = true)]
[assembly: GoImplement<xg, kinder>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(AP))]
[assembly: GoFieldAccess(typeof(BP))]
[assembly: GoFieldAccess(typeof(CP))]
[assembly: GoFieldAccess(typeof(FP))]
[assembly: GoFieldAccess(typeof(GP))]
[assembly: GoFieldAccess(typeof(M13))]
[assembly: GoFieldAccess(typeof(M23))]
[assembly: GoFieldAccess(typeof(M33<>))]
[assembly: GoFieldAccess(typeof(a15M))]
[assembly: GoFieldAccess(typeof(aG))]
[assembly: GoFieldAccess(typeof(b))]
[assembly: GoFieldAccess(typeof(b2))]
[assembly: GoFieldAccess(typeof(b3))]
[assembly: GoFieldAccess(typeof(b4))]
[assembly: GoFieldAccess(typeof(b5))]
[assembly: GoFieldAccess(typeof(bothM))]
[assembly: GoFieldAccess(typeof(go.ForeignDefinedEmbedNames.lib3_package.AD16))]
[assembly: GoFieldAccess(typeof(go.ForeignDefinedEmbedNames.own_package.B19))]
[assembly: GoFieldAccess(typeof(go.ForeignDefinedEmbedNames.own_package.BD19))]
[assembly: GoFieldAccess(typeof(go.ForeignDefinedEmbedNames.own_package.Def))]
[assembly: GoFieldAccess(typeof(go.ForeignDefinedEmbedNames.own_package.PE))]
[assembly: GoFieldAccess(typeof(hmLow))]
[assembly: GoFieldAccess(typeof(onlyDeep))]
[assembly: GoFieldAccess(typeof(overDeep))]
[assembly: GoFieldAccess(typeof(overDef))]
[assembly: GoFieldAccess(typeof(overPtr))]
[assembly: GoFieldAccess(typeof(plain))]
[assembly: GoFieldAccess(typeof(plainO))]
[assembly: GoFieldAccess(typeof(x4G))]
[assembly: GoFieldAccess(typeof(x6G))]
[assembly: GoFieldAccess(typeof(x7G))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("generic.go", "generic.cs", "AC1EAAoOgoKCgoKCgrKCgoKCkoKCgoKCgoKCgoKCgoKCgoKCkoKCgoKCgoKCgoKSgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("hidden.go", "hidden.cs", "ABMogoIAOlKCgoKCgpSCgg==")]
[assembly: GoPositionMap("local.go", "local.cs", "ABAWAAkQ/LiCgoKCgoKCgoKCkoKCgoKCgoKCgoKSgoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AD1gACAmgoKCgoKCpoKCgoKCgoKSgoKCgpKCgoKCgoKSgoKCgoKCgoKkgoKCgoKCooKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgrKCgoKCgoKCgoKCgoKCgoKCgpSC")]
[assembly: GoPositionMap("methods.go", "methods.cs", "AA8SADE2ABAQgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoLCgoKCgoKClIKS", "", "80=main.a12M.Mark")]
[assembly: GoPositionMap("own.go", "own.cs", "ACw+AAgKAAkMlIKCgqKCsoKCkoKCgoKCgoKSlIKCgoKCgoKCgoKCgoKCgpSCgoKygoKCgoKCgoKCgoKCgoKUgoKCooKCgrLSgoKCgoKCgoI=", "", "49=ForeignDefinedEmbedNames/own.B19.Tag;60=ForeignDefinedEmbedNames/own.b20.Tag")]
[assembly: GoPositionMap("pointers.go", "pointers.cs", "AGiOAYKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpSCgoKCgoKSgoKCgoKCgoKCgoKCgg==")]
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
    internal partial interface kinder {}
    internal partial interface markerM {}
    internal partial interface namer {}
    internal partial interface tagger {}
    internal partial struct a12M {}
    [GoBoxViews] internal partial struct a15M {}
    internal partial struct a16M {}
    internal partial struct a17M {}
    internal partial struct a9 {}
    [GoBoxViews] internal partial struct aG {}
    [GoBoxViews] internal partial struct b {}
    [GoBoxViews] internal partial struct b2 {}
    [GoBoxViews] internal partial struct b3 {}
    [GoBoxViews] internal partial struct b4 {}
    [GoBoxViews] internal partial struct b5 {}
    internal partial struct baseM {}
    [GoBoxViews] internal partial struct bothM {}
    internal partial struct d1 {}
    internal partial struct d2 {}
    internal partial struct d3 {}
    internal partial struct deep {}
    internal partial struct deep1 {}
    internal partial struct deep2 {}
    internal partial struct diG {}
    internal partial struct dtopM {}
    internal partial struct h1 {}
    internal partial struct h2 {}
    internal partial struct h3 {}
    internal partial struct h4 {}
    internal partial struct h5 {}
    internal partial struct h6 {}
    internal partial struct hDef {}
    [GoValueClone("Name")] internal partial struct hGen<T> {}
    internal partial struct hInner {}
    internal partial struct hInst {}
    internal partial struct hMid {}
    internal partial struct hOver {}
    internal partial struct hPlain {}
    internal partial struct hm {}
    [GoBoxViews] internal partial struct hmLow {}
    internal partial struct hx {}
    internal partial struct inO {}
    internal partial struct innerL {}
    internal partial struct innerM {}
    internal partial struct l0P {}
    [GoValueClone("Value")] internal partial struct l2G<T> {}
    internal partial struct l3G {}
    internal partial struct l4G {}
    internal partial struct l5G {}
    [GoValueClone("linG")] internal partial struct lboxG<T> {}
    [GoValueClone("Value")] internal partial struct ldbG<T> {}
    [GoValueClone("Kind")] internal partial struct linG<T> {}
    internal partial struct low {}
    internal partial struct low2M {}
    internal partial struct low3M {}
    internal partial struct low4M {}
    internal partial struct low5M {}
    internal partial struct lowG {}
    internal partial struct lowM {}
    internal partial struct m0O {}
    internal partial struct mid {}
    internal partial struct midG {}
    internal partial struct midM {}
    internal partial struct myDef {}
    internal partial struct n0P {}
    internal partial struct n1P {}
    internal partial struct n2P {}
    internal partial struct n3P {}
    internal partial struct n4P {}
    internal partial struct namedL {}
    internal partial struct o1P {}
    internal partial struct o2P {}
    internal partial struct o3P {}
    internal partial struct o4P {}
    [GoBoxViews] internal partial struct onlyDeep {}
    internal partial struct outer2L {}
    [GoBoxViews] internal partial struct outerL {}
    [GoBoxViews] internal partial struct overDeep {}
    [GoBoxViews] internal partial struct overDef {}
    [GoBoxViews] internal partial struct overL {}
    internal partial struct overM {}
    [GoBoxViews] internal partial struct overPtr {}
    internal partial struct ownL {}
    [GoBoxViews] internal partial struct plain {}
    [GoBoxViews] internal partial struct plainO {}
    internal partial struct pnamedL {}
    [GoBoxViews] internal partial struct pouterL {}
    internal partial struct ptrsL {}
    internal partial struct px {}
    internal partial struct says {}
    internal partial struct top2M {}
    internal partial struct topM {}
    internal partial struct w1 {}
    internal partial struct w1P {}
    internal partial struct w2 {}
    internal partial struct w2P {}
    internal partial struct w3 {}
    internal partial struct w4 {}
    internal partial struct w5 {}
    internal partial struct w6 {}
    internal partial struct wrapL {}
    [GoBoxViews] internal partial struct x {}
    internal partial struct x2 {}
    [GoValueClone("Value")] internal partial struct x2G<T> {}
    [GoBoxViews] internal partial struct x3G {}
    [GoBoxViews] internal partial struct x4G {}
    internal partial struct x5G {}
    [GoBoxViews] internal partial struct x6G {}
    [GoBoxViews] internal partial struct x7G {}
    internal partial struct xG {}
    internal partial struct xe {}
    internal partial struct xg {}
    internal partial struct xo {}
    internal partial struct y {}
    [GoBoxViews] internal partial struct y2 {}
    internal partial struct y3 {}
    internal partial struct y4 {}
    internal partial struct z1P {}
    internal partial struct z2P {}
    internal partial struct zP {}
    [GoBoxViews] public partial struct AP {}
    [GoBoxViews] public partial struct BP {}
    [GoBoxViews] public partial struct CP {}
    public partial struct DP {}
    [GoBoxViews] public partial struct FP {}
    [GoBoxViews] public partial struct GP {}
    [GoBoxViews] public partial struct M13 {}
    [GoBoxViews] public partial struct M23 {}
    [GoBoxViews] [GoValueClone("v")] public partial struct M33<T> {}
    [GoBoxViews] public partial struct M40 {}
    public partial struct M41 {}
    public partial struct M42 {}
    public partial struct M43 {}
    public partial struct S {}
    [GoBoxViews] public partial struct T {}
    public partial struct U {}
    public partial struct V {}
    public partial struct XPP {}
    public partial struct XPQ {}
    public partial struct l1P {}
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
