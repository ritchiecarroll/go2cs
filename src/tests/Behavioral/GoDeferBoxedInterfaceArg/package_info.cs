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
[assembly: GoImplement<point, Invoker>]
[assembly: GoImplement<removeAll, Invoker>]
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
[assembly: GoPositionMap("GoDeferBoxedInterfaceArg.go", "GoDeferBoxedInterfaceArg.cs", "AA0egoLqgoKmooK8mKKCgqaCgoKCgoKCgoKUgoKCgoKUgoKCgoKClIKCpoKCgpSCgoKUvKKCgoKUwICUoICU0oKCgpSCgqaCgoKCgoKClA==", "65-68:1", "", "", "41:23,50:17,51:17,52:17,61:21,73:21,94:17,104:17,110:17,121:21,125:21")]
[assembly: GoPositionMap("generic.go", "generic.cs", "ABMolKKCppSAgKSUoKSAgKSUlJSAgKSUguSCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpKCgpSApKKSgoKikoKCooKSgoKCkpKCgpKSgoKikoKC", "48-48:1;78-78:2;80-83:3;84-87:4;88-93:5;94-97:6;98-101:7;102-105:8", "", "103=Invoke/1/1/3;110=Invoke/1/1/3;117=Invoke/1/1/5;126=Invoke/1/1/3;132=Invoke/1/1/3;138=Invoke/1/1/3", "72:15,75:15,77:15,83:15,85:15,87:15,89:15,91:15,108:21,115:21,123:21,130:21,136:21,143:21")]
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
    internal partial struct grid {}
    internal partial struct list<T> {}
    internal partial struct names {}
    internal partial struct pipe {}
    internal partial struct point {}
    internal partial struct removeAll {}
    internal partial struct table {}
    public partial interface Invoker {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
