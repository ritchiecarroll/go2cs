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
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(gPKey))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AD2mAZSCgoIAaegBggAMIIKCgqaCgoKmgpSCgriCgoKCgoKCuKKCgoKCgrigpIKCgpSUgpSClIKUgoKCgoKCgqaClIKCgoKCgoKmgpSClIKUgqaClIKmgoKUgqaCgoKCgoKCpoKCgoKCgoKCgqaCgoKCpoKUgqaCgoKCpoKCgoI=", "228-232:1;243-250:1;254-260:1;270-270:1;282-289:2;295-302:3;315-315:4;323-330:5;333-340:6;344-352:7;355-359:8;369-373:9;376-380:10", "", "", "", "194:39,195:9")]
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
    [GoLocalName("Alias")] internal partial struct UnmarshalJSON_Alias {}
    [GoValueClone("Arr")] internal partial struct gArrayElem {}
    internal partial struct gKeyed {}
    internal partial struct gMapValue {}
    internal partial struct gNested {}
    internal partial struct gPointerKey {}
    internal partial struct gSliceElem {}
    internal partial struct genOuter {}
    [GoValueClone("Arr")] internal partial struct jArrayElem {}
    internal partial struct jChanField {}
    internal partial struct jKeyed {}
    internal partial struct jMapValue {}
    internal partial struct jNested {}
    internal partial struct jSliceElem {}
    internal partial struct nNamed {}
    internal partial struct stamped {}
    internal partial struct xOrder {}
    public partial struct Event {}
    public partial struct Meta {}
    public partial struct Trace {}
    public partial struct celsius {}
    public partial struct gArr {}
    public partial struct gElem {}
    public partial struct gInner {}
    public partial struct gKey {}
    public partial struct gLeaf {}
    public partial struct gMid {}
    public partial struct gPKey {}
    public partial struct genInner {}
    public partial struct jArr {}
    public partial struct jElem {}
    public partial struct jInner {}
    public partial struct jKey {}
    public partial struct jLeaf {}
    public partial struct jMid {}
    public partial struct label {}
    public partial struct tags {}
    public partial struct xItem {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸgob() => builtin.initPackage(typeof(encoding.gob_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸxml() => builtin.initPackage(typeof(encoding.xml_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
