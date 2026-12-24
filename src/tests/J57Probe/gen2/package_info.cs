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
[assembly: GoFieldAccess(typeof(store))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("gen2@/main.go", "main.cs", "AA8cgoKC6oKCgqaigqaigoKClIKmgoKCpoKCgqaCAGpoAB8gAAsMgoCigKKAooCigKKAooCigKKAooCigKKAooCigKKAooKCgpSCgKKAooCigKKAooKAooKGgoKC", "50-54:1;131-131:1;132-132:2;133-133:3;134-134:4;135-135:5;136-136:6;137-137:7;138-138:8;139-139:9;140-140:10;141-141:11;142-142:12;143-143:13;144-144:14;145-145:15;146-150:16;152-152:17;153-153:18;154-154:19;155-155:20;156-156:21;157-157:22;158-158:23;159-159:24;160-162:25;163-167:26", "", "", "", "58:39,59:9")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct client<T> {}
    internal partial struct reply {}
    internal partial struct store {}
    public partial struct L1 {}
    public partial struct L2 {}
    public partial struct L3 {}
    public partial struct L4 {}
    public partial struct L5 {}
    public partial struct L6 {}
    public partial struct L7 {}
    public partial struct R1 {}
    public partial struct R2 {}
    public partial struct R3 {}
    public partial struct T01 {}
    public partial struct T02 {}
    public partial struct T03 {}
    public partial struct T04 {}
    public partial struct T05 {}
    public partial struct T06 {}
    public partial struct T07 {}
    public partial struct T08 {}
    public partial struct T09 {}
    public partial struct T10 {}
    public partial struct T11 {}
    public partial struct T20 {}
    public partial struct T21 {}
    public partial struct T22 {}
    public partial struct T23 {}
    public partial struct T24 {}
    public partial struct X01 {}
    public partial struct X02 {}
    public partial struct X03 {}
    public partial struct X04 {}
    public partial struct X05 {}
    public partial struct X06 {}
    public partial struct X07 {}
    public partial struct X08 {}
    public partial struct X09 {}
    public partial struct X10 {}
    public partial struct X11 {}
    public partial struct X20 {}
    public partial struct X21 {}
    public partial struct X22 {}
    public partial struct X23 {}
    public partial struct X24 {}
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
    [GoInit] internal static void initᴛᴛimportꓸgen2ꓸlib() => builtin.initPackage(typeof(gen2.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
