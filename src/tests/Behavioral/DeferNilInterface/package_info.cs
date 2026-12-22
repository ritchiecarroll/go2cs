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
[assembly: GoImplement<@file, Closer>(Pointer = true)]
[assembly: GoImplement<outer, Closer>(Promoted = true)]
[assembly: GoImplement<outerValue, Closer>(Promoted = true)]
[assembly: GoImplement<wrap, Closer>(Promoted = true)]
[assembly: GoImplement<wrap, Closer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(wrap))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABUogICigoKCpKCAooCAABYaooKCgoK4goKUpoKCgqaCgoKUpoKUgICklIKClIKCkoKCgoKSgoKCgoKSgoKCgoKCkoKCgoKCgoKUkoKCgoKCgpKCgoKCgoKSgoKCgoKSgoKCgoKSgoKCgoKCkoKCgoKCkoKCgoKUgoKCgoKCgoKSgoKCgoKSgoKCgoKSgoKCgoKSgoKCgpKCgoKCgpKCgoKCgpKCgoKCgJKCgoKCgoKSlIKCgqKUgoKilIKCoriCgpKCgoKCkoKUlJKSlJKSlJKSlIKCkpSSkg==", "63-69:1;81-85:1;86-90:2;91-97:3;98-104:4;105-114:5;115-121:6;122-127:7;128-133:8;134-140:9;141-146:10;147-152:11;153-156:12;157-162:13;163-168:14;169-173:15;174-180:16;181-185:17;186-190:18;191-196:19;197-202:20;203-208:21;205-205:21.1;209-215:22;216-220:23;221-225:24;226-230:25;233-237:26;238-242:27;246-249:28;250-253:29;254-257:30;258-262:31;263-266:32", "", "", "114:25,127:25,135:25,146:25,154:25,162:25,169:25,176:25,191:25,200:25,207:25,228:25,234:25,241:25,248:25,256:25,263:29,293:21,299:21,308:19,320:19,326:19,332:19", "90:39,91:9,253:51,254:17")]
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
    internal partial struct @file {}
    internal partial struct holder {}
    internal partial struct outer {}
    internal partial struct outerValue {}
    internal partial struct server {}
    internal partial struct wrap {}
    public partial interface Closer {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
