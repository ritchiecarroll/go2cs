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
[assembly: GoPositionMap("main.go", "main.cs", "AAwYgoKCuIKClpKSkpKSAA8aopSkxLS0tLS2AB08goIABxCCgJKAkoCSgJKAkoCSgJKAkoCSgLaCgoKClIKCgoKUgoKAgJKClIKCgJKCgoKUgoKCgpSCgoKUgoKClIKAgJKCgrK0goKCgpSCgqKCgpSCgoKClIKAkriCgoKCgoKClIKCgpSCgoKUgoKClIKCgoKUgoKCgoKClIKCgpSCgoKUgoK4goKUlIKUopSC1KaCpoKCgoI=", "13-17:1;101-101:1;102-102:2;103-103:3;104-104:4;105-105:5;106-106:6;107-107:7;108-108:8;109-109:9;110-110:10;114-118:1;115-115:1.1;119-124:2;120-120:2.1;125-130:3;127-127:3.1;131-138:4;133-133:4.1;139-144:5;140-140:5.1;145-149:6;146-146:6.1;150-154:7;151-151:7.1;155-161:8;156-156:8.1;162-167:9;163-163:9.1;168-174:10;175-180:11;181-184:12;182-182:12.1;188-195:1;189-189:1.1;192-192:1.2;196-200:2;197-197:2.1;201-205:3;206-210:4;207-207:4.1;208-208:4.2;211-216:5;212-212:5.1;217-224:6;218-218:6.1;220-220:6.2;225-234:7;226-229:7.1;235-238:8;236-236:8.1;250-256:1", "", "", "", "14:39,15:9")]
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
    internal partial struct half {}
    [GoBoxViews] internal partial struct hooks {}
    internal partial struct id {}
    internal partial struct item {}
    internal partial struct name {}
    internal partial struct other {}
    internal partial struct pair32 {}
    internal partial struct table<K> {}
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
