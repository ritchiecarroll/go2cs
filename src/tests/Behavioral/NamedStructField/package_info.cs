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
[assembly: GoTypeAlias("Alias", "go.NamedStructField.lib_package.Namer")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Generic<>), typeof(go.NamedStructField.lib_package.Namer), Promoted = true)]
[assembly: GoImplement<Above, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Above, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Above, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Below, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Below, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Below, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Beside, go.NamedStructField.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<Beside, go.NamedStructField.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<Beside, go.NamedStructField.lib_package.Sealed>]
[assembly: GoImplement<BesidePointer, go.NamedStructField.lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<BesidePointer, go.NamedStructField.lib_package.Sealed>(Promoted = true)]
[assembly: GoImplement<BesidePointer, go.NamedStructField.lib_package.Sealed>]
[assembly: GoImplement<Deep, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Deep, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Deep, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<DeepAlias, Alias>(Promoted = true)]
[assembly: GoImplement<DeepAlias, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<DeepAlias, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Foreign, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Foreign, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Foreign, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<ForeignPointer, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<ForeignPointer, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<ForeignPointer, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Generic<nint>, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Generic<nint>, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Held, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Held, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<HeldBeside, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<HeldBeside, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<HeldEmbedded, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<HeldEmbedded, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<HeldEmbedded, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<HeldPointer, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<HeldPointer, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<M, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Namer, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Namer, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Other, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Other, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Other, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Pointer, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Pointer, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Pointer, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<Value, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<Value, go.NamedStructField.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Value, go.NamedStructField.lib_package.Namer>]
[assembly: GoImplement<aliased, Alias>(Promoted = true)]
[assembly: GoImplement<go.NamedStructField.lib_package.Pointer, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<go.NamedStructField.lib_package.Value, go.NamedStructField.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<mid, go.NamedStructField.lib_package.Namer>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Deep))]
[assembly: GoFieldAccess(typeof(DeepAlias))]
[assembly: GoFieldAccess(typeof(P))]
[assembly: GoFieldAccess(typeof(Q))]
[assembly: GoFieldAccess(typeof(go.NamedStructField.lib_package.Q))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AGC0AQAvYJSQlIK0goKClIKCgoKClKKCkpSyooKUstKClLKClIKCgoKUovKCgoKClIKUsoKC")]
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
    internal partial struct aliased {}
    internal partial struct mid {}
    public partial struct Above {}
    public partial struct Below {}
    public partial struct Beside {}
    public partial struct BesidePointer {}
    public partial struct D {}
    public partial struct Deep {}
    public partial struct DeepAlias {}
    public partial struct E {}
    public partial struct Foreign {}
    public partial struct ForeignPointer {}
    [GoValueClone("V")] public partial struct Generic<T> {}
    public partial struct Held {}
    public partial struct HeldBeside {}
    public partial struct HeldEmbedded {}
    public partial struct HeldPointer {}
    public partial struct Holder {}
    public partial struct In {}
    public partial struct M {}
    public partial struct Namer {}
    public partial struct Other {}
    public partial struct P {}
    public partial struct Pointer {}
    public partial struct Q {}
    public partial struct Value {}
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
