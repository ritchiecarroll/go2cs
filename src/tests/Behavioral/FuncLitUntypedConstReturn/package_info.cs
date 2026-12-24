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
[assembly: GoPositionMap("defined.go", "defined.cs", "AAsUAAgegoKCgqaCgoKCgpSUgoKClJSCgpSkpJSCgoKUlIKCgoKmlIKCgpSUgoKAkpSCgoKUpoSCgpSC", "33-33:1;35-40:2;42-47:3;49-57:4;59-64:5;66-73:6;75-80:7;82-85:8;83-83:8.1;87-92:9;96-99:10;97-97:10.1", "", "", "", "81:56,82:13")]
[assembly: GoPositionMap("main.go", "main.cs", "AAtOlJSUlJQACRaUlIKUpKSkpKaGgpaCgpSClJSCgpaCgpSUmoKWgpqCgoKClJSWgoKUlJqCnIKYgoKUlJaWgpL4lIKCgoKClJSCgoKCgoKCgoKCloKCgoKCgoKCgoKCgoKCgoKEgoKCgoKCgoKUlIKEgoKCgoKCgoSCgpSUgoKClJSCgoKUlIKCgpSUhIKClJSC", "81-81:1;85-93:2;99-104:3;110-110:4;114-114:5;120-127:6;131-136:7;142-142:8;149-149:9;154-159:10;163-163:11;167-173:12;175-175:13;177-182:14;184-184:15;186-186:16;188-188:17;190-190:18;192-192:19;196-196:20;198-198:21;200-200:22;202-202:23;204-204:24;206-206:25;208-208:26;210-210:27;214-214:28;216-216:29;218-218:30;220-225:31;229-229:32;231-231:33;233-233:34;235-235:35;238-243:36;245-250:37;252-257:38;259-264:39;267-272:40")]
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
    internal partial struct flag {}
    internal partial struct handle {}
    internal partial struct level {}
    internal partial struct mark {}
    internal partial struct name {}
    internal partial struct ratio {}
    internal partial struct small {}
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
