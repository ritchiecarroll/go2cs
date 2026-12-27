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
global using cryptoꓸPublicKey = object;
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
[assembly: GoDynamicTypeLift("7374727563747b4120676f3263732f5265666c656374446566696e6564496e74657266616365536c6f742e416e797d", "main_i")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e746572666163657b7d7d", "main_iᴛ1")]
[assembly: GoTypeAlias("Any", "object")]
[assembly: GoTypeAlias("Named", "go.main_package.Namer")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<user, Namer>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABMqAAgSlIKCgqaClIKCkoKUkoKCgoKUkICSkoKClJKCgpSQgICSkoKCgpSSgpSSgoIADgiCgoKClIKCloKCkICmgoKCgoKWgoKCgoKU", "33-37:1;43-46:1;47-53:2;54-54:3;55-59:4;60-64:5;65-65:6;66-71:7;72-75:8;73-73:8.1;76-80:9;96-96:1", "", "", "", "32:39,33:9")]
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
    [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(Anyᴅ))] internal partial struct main_i {}
    internal partial struct main_iᴛ1 {}
    internal partial struct user {}
    [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(Anyᴅ))] [GoMemberRecord("R", GoMemberFact.Descriptor, typeof(Namedᴅ))] [GoMemberRecord("K", GoMemberFact.Descriptor, typeof(go.crypto_package.PublicKeyᴅ))] internal partial struct Δrecord {}
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    [GoLocalName("Named", Stored = typeof(go.main_package.Namer))] public partial interface Namedᴅ {}
    public partial interface Namer {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸcrypto() => builtin.initPackage(typeof(crypto_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
