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

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 53, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 58, 5, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA8agoKClIKUgpaCgICSgICSpoKCgoKUlKaCgpCAkpCAkuqAgKSCgICSgoKUlICQkoKClJSCgoKQgJCSgJKAkJIACQiCgICQkoKCgICSkpSCgICSpqKAkJKQkJKUgpCAkpCAkqaCgoCQpJaCgoKCgICAkoKQgICSkICAkpCAgJKSgpCAgJKUkICAkqCAgJKCpoKCgoKAkJKUpoKCgoLSgIKQgLSUgoKCgICAgoI=", "14-20:1;26-26:1;27-27:2;32-38:1;44-44:1;45-45:2;54-54:1;55-60:2;61-61:3;62-67:4;68-68:5;69-69:6;70-70:7;71-71:8;72-72:9;73-73:10;79-79:1;80-80:2;80-80:2.1;81-85:3;82-82:3.1;86-86:4;87-87:5;92-92:1;93-93:2;97-97:1;98-98:2;104-104:1;113-113:1;115-115:2;116-116:3;117-117:4;118-122:5;120-120:5.1;123-123:6;124-124:7;130-135:1;133-133:1.1;145-145:1;152-152:1;152-152:1.1", "", "", "53:15,166:17,171:23,200:15,218:15,229:15,235:21", "17:46,18:9,28:54,29:9,32:50,33:9,40:49,41:9,75:58,76:9,79:57,80:9,85:77,86:9,90:53,91:9,96:59,97:61,98:55,99:55,100:9,106:62,107:9,109:56,110:9,125:50,126:9,131:56,132:62,133:9,133:57,134:13,141:57,142:92,143:9,152:51,153:9,157:62,158:9,166:97,167:9,181:53,182:13,221:52,222:13,246:47,247:9,249:53,250:13,272:55,273:17,284:51")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct closer {}
    internal partial struct run_func_R0 {}
    public partial struct T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
