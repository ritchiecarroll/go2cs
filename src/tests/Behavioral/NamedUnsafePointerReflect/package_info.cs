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
[assembly: GoPositionMap("main.go", "main.cs", "ABIogoKCppLUgoKCgpDCkoKSAAwEkpKGhpKClIKChpKClJKCgpSSgoKUkoKClIKCgpSCgoKUgoKCgoKUgoKCgpSCgoKClIKClIKClIaChoKCAAgEkoKUgoKClIKCgoKClIKCgoKClIKCgpSCgpSCgpSklJSClpKCkoKUgoKCgpSCgoKCgoKCgoKCgoKClIKCkpSCgpKm", "21-25:1;33-33:1;34-34:2;35-35:3;36-38:4;39-39:5;40-40:6;41-43:7;44-46:8;47-50:9;51-51:10;52-52:11;53-55:12;56-59:13;60-64:14;65-69:15;70-74:16;75-79:17;80-84:18;85-91:19;92-97:20;98-103:21;104-107:22;108-111:23;112-114:24;115-115:25;116-118:26;119-122:27;123-126:28;127-131:29;128-128:29.1;132-138:30;139-145:31;146-150:32;151-154:33;155-164:34;165-168:35;169-174:36;175-180:37;181-195:38;196-200:39;198-198:39.1;201-205:40;203-203:40.1", "", "", "", "20:39,21:9")]
[assembly: GoPositionMap("pairs.go", "pairs.cs", "ACZMgqaCxIKCgpSCgoKUgoKClIKCgpSCgpSCgoKClIKCgoKUgoK0goKUgg==")]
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
    internal partial struct holder {}
    internal partial struct label {}
    [GoLocalName("one")] internal partial struct main_one {}
    internal partial struct named {}
    internal partial struct pair {}
    internal partial struct point {}
    internal partial struct slot {}
    internal partial struct vector {}
    public partial struct UP {}
    public partial struct UQ {}
    public partial struct intPtr {}
    public partial struct wrapped {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
