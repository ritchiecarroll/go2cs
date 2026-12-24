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
global using aliasedꓸAction = nint;
global using rootedꓸCheck = global::System.Func<go.@string, (bool, go.error)>;
global using rootedꓸDone = global::System.Action;
global using rootedꓸReporter = global::System.Action<nint>;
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
[assembly: GoImplement<Named, runner>(Pointer = true)]
[assembly: GoImplement<go.main_package.Exception, error>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABEmloKCgv4AESCCgpKmgqaCkoKUooKClKaA1IKAkoKCgJKUgLSCgoKUgoCkgoCklIKAkpSCgoKCgoCSlIKAkoKClIKAkJKQpICSgoKAkoKClICSlIKkgJKUgJCSgA==", "23-26:1;49-53:1;74-74:1;77-77:2;80-80:3;80-80:4;88-88:5;90-90:6;91-91:7;93-93:8;93-93:9;96-96:10;101-104:11;104-104:12;107-111:13;108-108:13.1;114-114:14;114-114:15;115-115:16;115-115:17;117-117:18;119-119:19;120-120:20;120-120:21;125-125:22;128-128:23;131-131:24;134-134:25;134-134:26;135-135:27;135-135:28", "", "132=Invoke/1/1/4", "", "50:39,51:9,133:47,134:13")]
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
    internal partial interface runner {}
    public partial struct Action {}
    public partial struct Exception {}
    public partial struct Func<T> {}
    [GoBoxViews] public partial struct Named {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸSystemTypeNameShadowsꓸaliased() => builtin.initPackage(typeof(SystemTypeNameShadows.aliased_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸSystemTypeNameShadowsꓸdotted() => builtin.initPackage(typeof(SystemTypeNameShadows.dotted_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸSystemTypeNameShadowsꓸnames() => builtin.initPackage(typeof(SystemTypeNameShadows.names_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
