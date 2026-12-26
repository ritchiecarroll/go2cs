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
[assembly: GoImplement<fail, error>(Pointer = true)]
[assembly: GoImplement<fail, error>]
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
[assembly: GoPositionMap("failure.go", "failure.cs", "ABwuooKCpqiigoKmpqKCgoLIgoKCgoKCgoKClIKCgoKCgg==", "24-28:1;34-38:1", "", "", "", "32:48,33:9,43:48,44:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABUmlIKCgriCgpSCgoKCgpSUgIK2gIKCtpCSkJKQpoKCgoKClIKCgpSCgoKQAAsGgpCkgoKCgpSCgoKUgoKClIKCgpSCgoKUgoKUgoKClIKCgpSCgoKUgoKClIKCgoKUgoKClIKCgpSAkoCSgLaCpLS0tKSkpKTEpKSmpoKCgoKClJKCgpSCgoKWgoKCgpSUtLaQkpCUopS0grSCtLTaooLWopSmzIKCgoKCgoKQpIKCgoKUgoKCpoKCgpSCgoKCguqUkJSQloKCgqaCgoKClKS2goKCpqCkoKSClKSkpKSkpKaogoKCgoKCgoKUgqaCgoKUgpSCpoKmgoKUlKaCgoKCgg==", "22-26:1;50-50:1;51-51:2;52-52:3;70-70:4;74-74:1;142-142:2;143-143:3;144-144:4;177-177:1;183-183:2;188-188:3;194-194:4;207-207:5;208-208:6;210-210:7;210-210:8;252-252:1;267-267:1;268-268:2;269-269:3;269-269:4;289-292:1;338-338:1;339-339:2;340-340:3;341-341:4;342-342:5;343-343:6;344-344:7;344-344:7.1;345-345:8;356-356:9;356-356:10;357-357:11;357-357:12;359-359:13;359-359:14", "", "", "", "25:41,26:9")]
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
    [GoLocalName("box", Underlying = typeof(object))] internal partial interface boxᴅ {}
    internal partial struct arrayPointer {}
    internal partial struct chanOfArray {}
    internal partial struct fail {}
    [GoValueClone("v")] internal partial struct holder<T> {}
    [GoValueClone("tags")] internal partial struct item {}
    internal partial struct mapByArray {}
    internal partial struct mapOfArray {}
    internal partial struct namedArray {}
    [GoValueClone("a")] internal partial struct nested_type {}
    [GoValueClone("a")] internal partial struct nested_typeᴛ1 {}
    internal partial struct pointerToSlice {}
    internal partial struct quad {}
    internal partial struct sliceOfArray {}
    [GoValueClone("a")] internal partial struct structOfArray {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
