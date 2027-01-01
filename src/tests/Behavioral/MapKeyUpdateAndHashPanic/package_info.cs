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
[assembly: GoImplement<nkNamer, fmt_package.Stringer>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAkulIKClOaCgoKCgqaCgoKCpoKCgoKmgoKCgpaEgoKCqIKCloKCgoKUgoKCgpSCgoKCAAkWgoKCgoKCgpSCgoKUgoKClgAIEqKUgqaCppSugqKGgoKUlIKCgoKCgoKCppSCpoKCuJaCgoKClJSCgoKCgoKCgqaUgqaCgrimgoKGgqaCgpSCgoKClKCSkJKQoqCSoJKQkqCSoJKQkqaCgoKgkqCSgqCSoKSCgoKCgriCgoKCgpQ=", "223-230:1;241-241:1;242-242:2;243-243:3;243-243:3.1;244-244:4;245-245:5;246-246:6;247-247:7;248-248:8;249-249:9;256-256:1;257-257:2;259-259:3;260-260:4", "", "107=manyNaNs/5/9/1,manyNaNs/6/9/1,manyNaNs/7/9/1,manyNaNs/8/9/1,manyNaNs/9/9/1", "", "205:39,206:9")]
[assembly: GoPositionMap("nilfunckey.go", "nilfunckey.cs", "AAwa2IKAkoKUgpKCgqCSoJKgkqCSkJKCoJKgkqCSgqCSpoKQkoKCgg==", "18-18:1;23-23:1;26-26:2;27-27:3;28-28:4;29-29:5;30-30:6;32-32:7;33-33:8;34-34:9;36-36:10;41-41:11", "", "", "", "20:41,21:9")]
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
    [GoLocalName("pt")] internal partial struct keyUpdate_pt {}
    internal partial struct nanField {}
    internal partial struct nkBox {}
    public partial struct C128 {}
    public partial struct F32 {}
    public partial struct F64 {}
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
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
