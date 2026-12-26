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
[assembly: GoPositionMap("main.go", "main.cs", "AAgkgpSkpKSkpKaigoKmgoKUggBRBIKCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoIARAqCgoKCgqaCgoKCpoKCgoKmgoKCgriCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmgoKCgriCgoKCpoKCgoKmgoKCgqaCgoKCuIKCgoKmgoKCggAgCoKCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoK4goKCgqaCgoKCyoKCgg==", "35-39:1", "", "130=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;137=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;144=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;151=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;158=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;165=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;172=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;179=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;186=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;193=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;200=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;207=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;214=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;221=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;228=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;235=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;242=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;249=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;256=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;263=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;337=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;344=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;351=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;358=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;366=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;373=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;380=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;387=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;394=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;401=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;409=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;416=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;423=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;430=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;438=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;445=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;483=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;490=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;497=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;504=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;511=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;519=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1;526=TypeOf/4/6/1,TypeOf/5/6/1,Field/1/1/1,TypeOf/6/6/1,Elem/2/2/1", "", "33:40,34:9")]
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
    [GoValueClone("F")] internal partial struct part0_s {}
    [GoValueClone("F")] internal partial struct part0_sᴛ1 {}
    [GoValueClone("F")] internal partial struct part0_sᴛ10 {}
    [GoValueClone("F")] internal partial struct part0_sᴛ11 {}
    internal partial struct part0_sᴛ12 {}
    internal partial struct part0_sᴛ13 {}
    internal partial struct part0_sᴛ14 {}
    internal partial struct part0_sᴛ15 {}
    internal partial struct part0_sᴛ16 {}
    internal partial struct part0_sᴛ17 {}
    internal partial struct part0_sᴛ18 {}
    internal partial struct part0_sᴛ19 {}
    internal partial struct part0_sᴛ2 {}
    internal partial struct part0_sᴛ3 {}
    internal partial struct part0_sᴛ4 {}
    internal partial struct part0_sᴛ5 {}
    internal partial struct part0_sᴛ6 {}
    internal partial struct part0_sᴛ7 {}
    [GoValueClone("F")] internal partial struct part0_sᴛ8 {}
    [GoValueClone("F")] internal partial struct part0_sᴛ9 {}
    internal partial struct part1_s {}
    internal partial struct part1_sᴛ1 {}
    internal partial struct part1_sᴛ10 {}
    internal partial struct part1_sᴛ11 {}
    internal partial struct part1_sᴛ12 {}
    internal partial struct part1_sᴛ13 {}
    internal partial struct part1_sᴛ14 {}
    internal partial struct part1_sᴛ15 {}
    internal partial struct part1_sᴛ2 {}
    internal partial struct part1_sᴛ3 {}
    internal partial struct part1_sᴛ4 {}
    internal partial struct part1_sᴛ5 {}
    internal partial struct part1_sᴛ6 {}
    internal partial struct part1_sᴛ7 {}
    internal partial struct part1_sᴛ8 {}
    internal partial struct part1_sᴛ9 {}
    internal partial struct part2_s {}
    internal partial struct part2_sᴛ1 {}
    internal partial struct part2_sᴛ2 {}
    internal partial struct part2_sᴛ3 {}
    internal partial struct part2_sᴛ4 {}
    internal partial struct part2_sᴛ5 {}
    internal partial struct part2_sᴛ6 {}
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
