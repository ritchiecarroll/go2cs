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
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABgogoKCppKUgoKUqIKCgpCAkoKAgJKQgJKAgJKSgpSSgpSSggAHEIKCgsSCgoKCgoKCgoKCloKCgoKUgoKClIKCgpSSkoKUgoKUgoKCqIKCgICAtoKSkICSkpKmgoKCgpSCgoKUgoKUgoKClIKCpoKCgpSCgoKUgoKClJKClIKClIKCgpSCgoKClIKCgpSCgoKmgoKCgpSCgoKClIKCgpSCgoKCgpSCgoKClIKigpSCgoKUgoKCgoKUgoKClIKCgoKUgoKCgoKUgoKClJSCgoKUgoKCgg==", "21-25:1;39-39:1;40-40:2;41-41:3;42-42:4;43-43:5;44-44:6;45-48:7;49-52:8;53-56:9;82-82:1;83-86:2;87-87:3;88-91:4;92-92:5;93-96:6;97-97:7;98-101:8;102-105:9;107-110:10;114-114:11;115-115:12;119-119:13;120-120:14;121-121:15;122-122:16;123-123:17;127-127:18;128-131:19;133-136:20;137-140:21;142-145:22;146-149:23;151-155:24;156-160:25;161-165:26;166-169:27;170-173:28;174-178:29;179-184:30;185-189:31;190-194:32;196-201:33;202-207:34;208-212:35;213-219:36;220-225:37;226-230:38;231-235:39;236-242:40;243-247:41;244-244:41.1;248-253:42;254-260:43;261-267:44;268-272:45;273-278:46", "", "", "86:23", "26:39,27:9")]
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
    [GoBoxViews] internal partial struct holder {}
    internal partial struct node {}
    internal partial struct nodePtr {}
    internal partial struct table {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}
