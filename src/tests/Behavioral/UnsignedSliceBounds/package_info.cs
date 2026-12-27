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
[assembly: GoPositionMap("main.go", "main.cs", "AAkagoCSgpSQAAsYoJSQlJCUkOSCgoKCgoKCgoKCgoKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSgJKAkoCSkJKQkoCSgJKAkoCSkJKQktKCgoKQkpCSkJKAkoCSkJKAkoCSkJKAkoCSgJKAkpCSkICAkpCSkJKQgJKQkpCSgoCSgoCSgJKAkoCAgJKAkoCSgJKQkpCSgpCSkJKQkoCSkoKClJCAkoCSgpQ=", "14-14:1;50-50:1;51-51:2;52-52:3;53-53:4;54-54:5;55-55:6;56-56:7;57-57:8;58-58:9;59-59:10;60-60:11;61-61:12;62-62:13;63-63:14;64-64:15;65-65:16;66-66:17;67-67:18;68-68:19;69-69:20;70-70:21;71-71:22;72-72:23;73-73:24;74-74:25;79-79:26;80-80:27;81-81:28;82-82:29;83-83:30;84-84:31;85-85:32;86-86:33;87-87:34;88-88:35;89-89:36;90-90:37;91-91:38;92-92:39;93-93:40;94-94:41;95-95:42;96-96:43;97-97:44;98-98:45;100-100:46;102-102:47;103-103:48;104-104:49;105-105:50;106-106:51;107-107:52;108-108:53;109-109:54;110-110:55;112-112:56;113-113:57;114-114:58;115-115:59;116-120:60;121-121:61;122-122:62", "", "", "", "11:39,12:9,305:41,306:9")]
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
    internal partial struct board {}
    internal partial struct grid {}
    internal partial struct idx {}
    internal partial struct names {}
    [GoValueClone("b")] internal partial struct rec {}
    internal partial struct text {}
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
