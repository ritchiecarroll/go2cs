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
[assembly: GoDynamicTypeLift("696e746572666163657b41282920696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("696e746572666163657b42282920696e747d", "Δtypeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b43282920696e747d", "Δtypeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b44282920696e747d", "Δtypeᴛ3")]
[assembly: GoDynamicTypeLift("696e746572666163657b45282920696e747d", "e_func_v")]
[assembly: GoDynamicTypeLift("696e746572666163657b46282920696e747d", "Δtypeᴛ4")]
[assembly: GoDynamicTypeLift("696e746572666163657b47282920696e747d", "Δtypeᴛ5")]
[assembly: GoDynamicTypeLift("696e746572666163657b48282920696e747d", "Δtypeᴛ6")]
[assembly: GoDynamicTypeLift("696e746572666163657b49282920696e747d", "Δtypeᴛ7")]
[assembly: GoDynamicTypeLift("696e746572666163657b4a282920696e747d", "Δtypeᴛ8")]
[assembly: GoDynamicTypeLift("696e746572666163657b4b282920696e747d", "Δtypeᴛ9")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c282920696e747d", "local_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d282920696e747d", "local_typeᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<n, e_func_v>]
[assembly: GoImplement<n, local_type>]
[assembly: GoImplement<n, local_typeᴛ1>]
[assembly: GoImplement<n, Δtype>]
[assembly: GoImplement<n, Δtypeᴛ1>]
[assembly: GoImplement<n, Δtypeᴛ2>]
[assembly: GoImplement<n, Δtypeᴛ3>]
[assembly: GoImplement<n, Δtypeᴛ4>]
[assembly: GoImplement<n, Δtypeᴛ5>]
[assembly: GoImplement<n, Δtypeᴛ6>]
[assembly: GoImplement<n, Δtypeᴛ7>]
[assembly: GoImplement<n, Δtypeᴛ8>]
[assembly: GoImplement<n, Δtypeᴛ9>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAoQwsLCwsLCwsLCwrqCgoKCgoKCgoKCgoIACQSCgoKCgqaCgoKCgoKSgoKCgpI=")]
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
    internal partial interface e_func_v {}
    internal partial interface local_type {}
    internal partial interface local_typeᴛ1 {}
    internal partial struct n {}
    public partial interface Δtype {}
    public partial interface Δtypeᴛ1 {}
    public partial interface Δtypeᴛ2 {}
    public partial interface Δtypeᴛ3 {}
    public partial interface Δtypeᴛ4 {}
    public partial interface Δtypeᴛ5 {}
    public partial interface Δtypeᴛ6 {}
    public partial interface Δtypeᴛ7 {}
    public partial interface Δtypeᴛ8 {}
    public partial interface Δtypeᴛ9 {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
