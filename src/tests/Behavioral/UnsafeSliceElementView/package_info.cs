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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ConfigA))]
[assembly: GoFieldAccess(typeof(EnvB))]
[assembly: GoFieldAccess(typeof(Key4))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AF2yAYKCgqaSlIKCgoKCuIKUpoKCgqaCgoKClIKCgpSCgoKUgoKCgoKClIKCgoKClIKCgoKClIKCgoKUgoKCgpSCgoKCgpSCgoKCgpSCgoKClIKCgoKCgoKUgoKCgoKUlIKCgoKCgoKCgpSCgoKCkoK0goKCgoIACASCgoKUgoKCgoKUgoKCgoKCgpSClIKCgoKUgoKCgoKClIKCgoKClIKCgoKUgoKCgoKCgpSCgoKCgoKUgoKCgpSCgoKClIKCgoKCgpSCgoKCAAkGgpSkgKKAgA==", "90-94:1;99-106:1;120-124:1;125-129:2;130-134:3;135-142:4;143-149:5;150-156:6;157-162:7;163-168:8;169-175:9;176-182:10;183-188:11;189-197:12;198-206:13;207-217:14;218-225:15;222-222:15.1;226-232:16;233-237:17;238-244:18;245-256:19;257-262:20;263-270:21;271-277:22;278-283:23;284-292:24;293-300:25;301-306:26;307-312:27;313-320:28;321-336:29;326-326:29.1;327-332:29.2;333-333:29.3;334-334:29.4", "", "341=fourOrRefused/1/4/1,fourOrRefused/2/4/2,fourOrRefused/3/4/8,fourOrRefused/4/4/9", "", "95:39,96:9,105:49,106:9")]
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
    [GoBoxViews] [GoValueClone("Pair")] public partial struct ConfigA {}
    [GoValueClone("Pair")] public partial struct ConfigB {}
    public partial struct EnvA {}
    public partial struct EnvB {}
    public partial struct HeadA {}
    public partial struct HeadB {}
    [GoValueClone("K")] public partial struct Key3 {}
    [GoBoxViews] [GoValueClone("K")] public partial struct Key4 {}
    [GoValueClone("K")] public partial struct KeyA {}
    [GoValueClone("K")] public partial struct KeyB {}
    public partial struct NumA {}
    public partial struct NumB {}
    public partial struct PadA {}
    public partial struct PadB {}
    public partial struct Str {}
    public partial struct SwapA {}
    public partial struct SwapB {}
    public partial struct TreeA {}
    public partial struct TreeB {}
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
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
