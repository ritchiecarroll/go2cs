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
[assembly: GoFieldAccess(typeof(counter))]
[assembly: GoFieldAccess(typeof(hooks))]
[assembly: GoFieldAccess(typeof(item))]
[assembly: GoFieldAccess(typeof(table<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AB0ygoKCuIKClpKSkpKSAA8aopSkxLS0tLS2AB08goIABxCCgJKAkoCSgJKAkoCSgJKAkoCSgLaCgoKClIKCgoKUgoKAgJKClIKCgJKCgoKUgoKCgpSCgoKUgoKClIKCgpSClJSCgoKCgpSCgoKUgoCAgJKCgoKUgpKUgoKUgoCAkoKCsrSCgoKClIKCooKClIKCgoKUgoCSuIKCgoKCgoKUgoKClIKCgpSCgoKUgoKCgpSCgoKCgsSCgoKClIKCgoKCgpSCgoKUgoKClIKCuIKClJSClKKUgtSmgqaCgoKC", "26-30:1;114-114:1;115-115:2;116-116:3;117-117:4;118-118:5;119-119:6;120-120:7;121-121:8;122-122:9;123-123:10;127-131:1;128-128:1.1;132-137:2;133-133:2.1;138-143:3;140-140:3.1;144-151:4;146-146:4.1;152-157:5;153-153:5.1;158-162:6;159-159:6.1;163-167:7;164-164:7.1;168-184:8;169-177:8.1;185-189:9;186-186:9.1;190-196:10;191-191:10.1;197-204:11;198-200:11.1;205-211:12;206-206:12.1;212-217:13;213-213:13.1;218-224:14;225-230:15;231-234:16;232-232:16.1;238-245:1;239-239:1.1;242-242:1.2;246-250:2;247-247:2.1;251-255:3;256-260:4;257-257:4.1;258-258:4.2;261-266:5;262-262:5.1;264-264:5.2;267-273:6;270-270:6.1;271-271:6.2;274-279:7;275-275:7.1;280-287:8;281-281:8.1;283-283:8.2;288-297:9;289-292:9.1;298-301:10;299-299:10.1;313-319:1", "", "", "", "31:39,32:9")]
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
    internal partial interface key<ΔT> {}
    internal partial struct counter {}
    internal partial struct counts {}
    internal partial struct half {}
    [GoBoxViews] internal partial struct hooks {}
    internal partial struct id {}
    internal partial struct item {}
    internal partial struct list {}
    internal partial struct name {}
    internal partial struct other {}
    internal partial struct pair32 {}
    internal partial struct span {}
    internal partial struct table<K> {}
    internal partial struct tally {}
    internal partial struct ulist {}
    internal partial struct wide {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
