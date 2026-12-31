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
[assembly: GoPositionMap("main.go", "main.cs", "AAocgoCSgpSQAAsYoJSQlJCUkJSyppDkgoKCgoKCgoKCgoKCkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkoCSgJKAkpCSkJKAkoCSgJKAkpCSkJLSgoKCkJKQkpCSgJKAkpCSgJKAkpCSgJKAkoCSgJKQkpCAgJKQkpCSkICSkJKQkpCSkJKQkpCSkJKQkpCSgoCSgoCSgJKAkoCAgJKAkoCSgJKQkpCSgpCSkJKQkoCSkoKClJCSgJKClA==", "15-15:1;57-57:1;58-58:2;59-59:3;60-60:4;61-61:5;62-62:6;63-63:7;64-64:8;65-65:9;66-66:10;67-67:11;68-68:12;69-69:13;70-70:14;71-71:15;72-72:16;73-73:17;74-74:18;75-75:19;76-76:20;77-77:21;78-78:22;79-79:23;80-80:24;81-81:25;86-86:26;87-87:27;88-88:28;89-89:29;90-90:30;91-91:31;92-92:32;93-93:33;94-94:34;95-95:35;96-96:36;97-97:37;98-98:38;99-99:39;100-100:40;101-101:41;102-102:42;103-103:43;104-104:44;105-105:45;106-106:46;107-107:47;108-108:48;109-109:49;110-110:50;111-111:51;112-112:52;114-114:53;116-116:54;117-117:55;118-118:56;119-119:57;120-120:58;121-121:59;122-122:60;123-123:61;124-124:62;126-126:63;127-127:64;128-128:65;129-129:66;130-134:67;135-135:68;136-136:69", "", "", "", "12:39,13:9,344:41,345:9")]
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
    internal partial struct off {}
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
