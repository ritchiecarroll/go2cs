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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "faceᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743b206220696e747d", "byNameᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6620696e747d", "firstᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6820696e747d", "derefedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6b20737472696e673b207620737472696e677d", "listᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6c6162656c20737472696e673b206275696c642066756e6328737472696e672920676f3263732f5061636b61676556617246756e634c6974547970654c6966742e477265657465727d", "makersᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6d20696e747d", "ptrᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206e20696e747d", "tableᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7120696e747d", "namedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b713220696e747d", "twiceᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320696e747d", "passedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e677d", "secondᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7420696e747d", "takingᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7520696e747d", "uncalledᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b76205b325d696e747d", "addressedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7720696e747d", "chosenᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7a20696e747d", "makerᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<makers_type, Greeter>(Promoted = true)]
[assembly: GoImplement<makers_type, Greeter>]
[assembly: GoImplement<namedGreeter, Greeter>]
[assembly: GoImplement<stringer, faceᴛ1>]
[assembly: GoImplement<varFirst_type, Greeter>(Promoted = true)]
[assembly: GoImplement<varFirst_type, Greeter>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA4+ggALCgAEHIKCppI=")]
[assembly: GoPositionMap("results.go", "results.cs", "AAsQiOyA5IDkgOSAyNSA5JCA5IDQgLTUgAAIBoD0gPSA9ICQpKDm9oC0gOSUgoKixIiCgg==", "", "", "12=Invoke/1/1/8")]
[assembly: GoPositionMap("varfirst.go", "varfirst.cs", "AAkYgg==", "", "", "10=Invoke/1/1/2")]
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
    internal partial interface faceᴛ1 {}
    [GoValueClone("v")] internal partial struct addressedᴛ1 {}
    internal partial struct byNameᴛ1 {}
    internal partial struct chosenᴛ1 {}
    internal partial struct derefedᴛ1 {}
    internal partial struct firstᴛ1 {}
    internal partial struct listᴛ1 {}
    internal partial struct makers_type {}
    internal partial struct makersᴛ1 {}
    internal partial struct makerᴛ1 {}
    internal partial struct namedGreeter {}
    internal partial struct namedᴛ1 {}
    internal partial struct passedᴛ1 {}
    internal partial struct ptrᴛ1 {}
    internal partial struct secondᴛ1 {}
    internal partial struct stringer {}
    internal partial struct tableᴛ1 {}
    internal partial struct takingᴛ1 {}
    internal partial struct twiceᴛ1 {}
    internal partial struct uncalled_func_R0 {}
    internal partial struct uncalledᴛ1 {}
    internal partial struct varFirst_type {}
    public partial interface Greeter {}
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

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
