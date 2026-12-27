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
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f416e6f6e53747275637454797065546578742e496e6e65727d", "main_vᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f416e6f6e53747275637454797065546578742f6c69622e496e6e65727d", "main_vᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b426f7820676f3263732f416e6f6e53747275637454797065546578742e426f785b696e745d7d", "main_vᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e6572202a676f3263732f416e6f6e53747275637454797065546578742e496e6e65727d", "main_vᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e657220676f3263732f416e6f6e53747275637454797065546578742e496e6e657220226a736f6e3a5c22696e6e65725c22223b20676f3263732f416e6f6e53747275637454797065546578742e636f756e7420226a736f6e3a5c226e5c22227d", "main_vᴛ25")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e657220676f3263732f416e6f6e53747275637454797065546578742e496e6e65727d", "Tree_Inner")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e657220676f3263732f416e6f6e53747275637454797065546578742f6c69622e496e6e65723b202a676f3263732f416e6f6e53747275637454797065546578742e426f785b696e745d7d", "main_vᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e657220676f3263732f416e6f6e53747275637454797065546578742f6c69622e496e6e65727d", "main_vᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e6572207374727563747b496e6e657220676f3263732f416e6f6e53747275637454797065546578742e496e6e65727d7d", "main_vᴛ26")]
[assembly: GoDynamicTypeLift("7374727563747b4e616d657220676f3263732f416e6f6e53747275637454797065546578742f6c69622e4e616d65727d", "main_vᴛ12")]
[assembly: GoDynamicTypeLift("7374727563747b52656164657220676f3263732f416e6f6e53747275637454797065546578742e5265616465727d", "main_vᴛ8")]
[assembly: GoDynamicTypeLift("7374727563747b52656164657220696f2e5265616465727d", "main_vᴛ11")]
[assembly: GoDynamicTypeLift("7374727563747b616c69617320676f3263732f416e6f6e53747275637454797065546578742e616c6961737d", "main_vᴛ24")]
[assembly: GoDynamicTypeLift("7374727563747b616e797d", "main_vᴛ22")]
[assembly: GoDynamicTypeLift("7374727563747b6279746520627974657d", "main_vᴛ19")]
[assembly: GoDynamicTypeLift("7374727563747b627974657d", "main_vᴛ18")]
[assembly: GoDynamicTypeLift("7374727563747b636f756e7420676f3263732f416e6f6e53747275637454797065546578742e636f756e747d", "main_vᴛ13")]
[assembly: GoDynamicTypeLift("7374727563747b6572726f72206572726f727d", "main_vᴛ20")]
[assembly: GoDynamicTypeLift("7374727563747b6572726f727d", "main_vᴛ21")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f416e6f6e53747275637454797065546578742e426f785b737472696e675d7d", "main_vᴛ7")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f416e6f6e53747275637454797065546578742e496e6e65727d", "main_v")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f416e6f6e53747275637454797065546578742e5265616465727d", "main_vᴛ9")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f416e6f6e53747275637454797065546578742e616c6961737d", "main_vᴛ23")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f416e6f6e53747275637454797065546578742e636f756e747d", "main_vᴛ14")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f416e6f6e53747275637454797065546578742f6c69622e496e6e65727d", "Tree_Lib")]
[assembly: GoDynamicTypeLift("7374727563747b696e7420696e747d", "main_vᴛ15")]
[assembly: GoDynamicTypeLift("7374727563747b696e747d", "main_vᴛ16")]
[assembly: GoDynamicTypeLift("7374727563747b696f2e5265616465727d", "main_vᴛ10")]
[assembly: GoDynamicTypeLift("7374727563747b737472696e6720737472696e677d", "main_vᴛ17")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<main_vᴛ10, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<main_vᴛ21, error>(Promoted = true)]
[assembly: GoImplement<main_vᴛ9, Reader>(Promoted = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "AJUBOIKCgoKCgoKCiIKCgoKCgoKCgoKCgoKCgoKCgoKIgoKCgoKClIKClICSgoKUgoKCgoKUlA==", "66-66:1;75-75:2", "", "", "", "191:40,192:9")]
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
    internal partial struct count {}
    internal partial struct main_v {}
    internal partial struct main_vᴛ1 {}
    internal partial struct main_vᴛ10 {}
    internal partial struct main_vᴛ11 {}
    internal partial struct main_vᴛ12 {}
    internal partial struct main_vᴛ13 {}
    internal partial struct main_vᴛ14 {}
    internal partial struct main_vᴛ15 {}
    internal partial struct main_vᴛ16 {}
    internal partial struct main_vᴛ17 {}
    internal partial struct main_vᴛ18 {}
    internal partial struct main_vᴛ19 {}
    internal partial struct main_vᴛ2 {}
    internal partial struct main_vᴛ20 {}
    internal partial struct main_vᴛ21 {}
    internal partial struct main_vᴛ22 {}
    internal partial struct main_vᴛ23 {}
    internal partial struct main_vᴛ24 {}
    internal partial struct main_vᴛ25 {}
    internal partial struct main_vᴛ26 {}
    internal partial struct main_vᴛ3 {}
    internal partial struct main_vᴛ4 {}
    internal partial struct main_vᴛ5 {}
    internal partial struct main_vᴛ6 {}
    internal partial struct main_vᴛ7 {}
    internal partial struct main_vᴛ8 {}
    internal partial struct main_vᴛ9 {}
    public partial interface Reader {}
    [GoValueClone("V")] public partial struct Box<T> {}
    public partial struct Inner {}
    public partial struct Tree {}
    public partial struct Tree_Inner {}
    public partial struct Tree_Lib {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
