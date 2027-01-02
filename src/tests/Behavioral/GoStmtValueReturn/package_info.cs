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
[assembly: GoBoundedGoroutine("main.cs", 32, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 35, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 38, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 42, 5, 3)]
[assembly: GoBoundedGoroutine("main.cs", 47, 5, 4)]
[assembly: GoBoundedGoroutine("main.cs", 50, 5, 5)]
[assembly: GoBoundedGoroutine("main.cs", 81, 5, 7)]
[assembly: GoBoundedGoroutine("main.cs", 86, 5, 8)]
[assembly: GoBoundedGoroutine("main.cs", 91, 5, 9)]
[assembly: GoBoundedGoroutine("main.cs", 97, 9, 10)]
[assembly: GoBoundedGoroutine("main.cs", 104, 5, 11)]
[assembly: GoBoundedGoroutine("main.cs", 109, 5, 12)]
[assembly: GoBoundedGoroutine("main.cs", 114, 5, 13)]
[assembly: GoBoundedGoroutine("main.cs", 119, 5, 14)]
[assembly: GoBoundedGoroutine("main.cs", 124, 5, 15)]
[assembly: GoBoundedGoroutine("main.cs", 138, 5, 17)]
[assembly: GoBoundedGoroutine("zero.cs", 49, 5, 0)]
[assembly: GoBoundedGoroutine("zero.cs", 54, 5, 1)]
[assembly: GoBoundedGoroutine("zero.cs", 59, 5, 2)]
[assembly: GoBoundedGoroutine("zero.cs", 64, 5, 3)]
[assembly: GoBoundedGoroutine("zero.cs", 69, 5, 4)]
[assembly: GoBoundedGoroutine("zero.cs", 74, 5, 5)]
[assembly: GoBoundedGoroutine("zero.cs", 79, 5, 6)]
[assembly: GoBoundedGoroutine("zero.cs", 84, 5, 7)]
[assembly: GoBoundedGoroutine("zero.cs", 90, 5, 8)]
[assembly: GoBoundedGoroutine("zero.cs", 95, 5, 9)]
[assembly: GoBoundedGoroutine("zero.cs", 100, 5, 10)]
[assembly: GoBoundedGoroutine("zero.cs", 105, 5, 11)]
[assembly: GoBoundedGoroutine("zero.cs", 110, 5, 12)]
[assembly: GoBoundedGoroutine("zero.cs", 115, 5, 13)]
[assembly: GoBoundedGoroutine("zero.cs", 120, 5, 14)]
[assembly: GoBoundedGoroutine("zero.cs", 125, 5, 15)]
[assembly: GoBoundedGoroutine("zero.cs", 130, 5, 16)]
[assembly: GoBoundedGoroutine("zero.cs", 135, 5, 17)]
[assembly: GoBoundedGoroutine("zero.cs", 140, 5, 18)]
[assembly: GoBoundedGoroutine("zero.cs", 145, 5, 19)]
[assembly: GoBoundedGoroutine("zero.cs", 150, 5, 20)]
[assembly: GoBoundedGoroutine("zero.cs", 155, 5, 21)]
[assembly: GoBoundedGoroutine("zero.cs", 160, 5, 22)]
[assembly: GoBoundedGoroutine("zero.cs", 170, 5, 23)]
[assembly: GoBoundedGoroutine("zero.cs", 175, 5, 24)]
[assembly: GoBoundedGoroutine("zero.cs", 180, 5, 25)]
[assembly: GoBoundedGoroutine("zero.cs", 185, 5, 26)]
[assembly: GoBoundedGoroutine("zero.cs", 190, 5, 27)]
[assembly: GoBoundedGoroutine("zero.cs", 195, 5, 28)]
[assembly: GoBoundedGoroutine("zero.cs", 200, 5, 29)]
[assembly: GoBoundedGoroutine("zero.cs", 205, 5, 30)]
[assembly: GoBoundedGoroutine("zero.cs", 210, 5, 31)]
[assembly: GoBoundedGoroutine("zero.cs", 215, 5, 32)]
[assembly: GoBoundedGoroutine("zero.cs", 221, 9, 33)]
[assembly: GoBoundedGoroutine("zero.cs", 227, 5, 34)]
[assembly: GoBoundedGoroutine("zero.cs", 263, 5, 41)]
[assembly: GoBoundedGoroutine("zero.cs", 268, 5, 42)]
[assembly: GoBoundedGoroutine("zero.cs", 273, 5, 43)]
[assembly: GoBoundedGoroutine("zero.cs", 278, 5, 44)]
[assembly: GoBoundedGoroutine("zero.cs", 283, 5, 45)]
[assembly: GoBoundedGoroutine("zero.cs", 288, 5, 46)]
[assembly: GoBoundedGoroutine("zero.cs", 293, 5, 47)]
[assembly: GoBoundedGoroutine("zero.cs", 299, 5, 48)]
[assembly: GoBoundedGoroutine("zero.cs", 304, 5, 49)]
[assembly: GoBoundedGoroutine("zero.cs", 309, 5, 50)]
[assembly: GoBoundedGoroutine("zero.cs", 321, 5, 52)]
[assembly: GoBoundedGoroutine("zero.cs", 326, 5, 53)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "7pyCgoKqgoKqgoKqgqaClIKUgpSClJCSlIIAARCCkJKUAAESgoKClJSUggAHEIKCgpCSgpCSgpCSgoKQgJKUkJKCkJKCkJKCkJKCkJKCkJKSgoKikJKCgoI=", "51-51:1;63-66:2;64-64:2.1;76-82:3;97-97:1;99-99:2;101-101:3;104-104:4;107-107:5;109-109:6;111-111:7;113-113:8;115-115:9;117-117:10;121-124:11;122-122:11.1", "", "", "32:15,35:15,38:15", "52:46,53:13,140:59,141:13")]
[assembly: GoPositionMap("zero.go", "zero.cs", "ABUigpSkpKSkrIKCkoKmkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKUkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKUmIKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCkJKCgpCSpqiQkoKQkoKQkoKQkoKQkoKQkpaCkJKCkJKCkJKCkJKCkJKCkJKCoJKCkJKCkJKCkICSgpCSkoKCgoKikJKCgoKm", "36-39:1;41-41:2;43-43:3;45-45:4;47-47:5;49-49:6;51-51:7;53-53:8;55-55:9;58-58:10;60-60:11;62-62:12;64-64:13;66-66:14;68-68:15;70-70:16;72-72:17;74-74:18;76-76:19;78-78:20;80-80:21;82-82:22;84-84:23;86-86:24;95-95:25;97-97:26;99-99:27;101-101:28;103-103:29;105-105:30;107-107:31;109-109:32;111-111:33;113-113:34;116-116:35;120-120:36;124-124:37;126-126:38;128-128:39;130-130:40;132-132:41;134-134:42;139-139:43;141-141:44;143-143:45;145-145:46;147-147:47;149-149:48;151-151:49;153-153:50;155-155:51;157-157:52;159-159:53;165-168:54;166-166:54.1", "", "", "293:15,321:15", "328:57,329:13")]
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
    internal partial interface failure {}
    internal partial struct label {}
    internal partial struct level {}
    internal partial struct ratio {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
