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
[assembly: GoFieldAccess(typeof(box))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(table))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("first.go", "first.cs", "AA0cgICigICigICigICAooCAooCAooKClKSAgKSigpKUkpSUooKigqK0kpSSlIKUpqKCooKCgqailKKUpqCyoKKgsqDYoLSikpKCkoKSkpKmooKigoKAooKmooKSlJKUkpTClLKUpqKClLS0pLS0pLS0poKCgoKCgoKCgICSkpSSlKKUpqKCgoKUgpSAgKKUpoKAoqKUpqKCgqKCkoKUgtgACxiAgKSCkpSkoKaCgpKmgpKmgJKCxoCSgJKClMaApIKCsoKCgoKSgoKCgoKCgoKUlIKC", "101-101:1;157-157:1;179-179:1;186-186:1;231-235:1;236-240:2;241-241:3;242-245:4;246-246:5;247-247:6;248-253:7;254-254:8", "", "", "", "320:44,321:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABAegoKWgICigICigICigICigoKSgICAooCAppKSkpKSkpKSkoKSgKKQkqKmgoKCwrKywqLWspSClLS0tLaUtpS0tpSUtOikpKSCpMiCgpSCpoKmgqa4gpSUtpS2xraClJS2pNiCgoKCgoKCgoKCgoKCgrykkpI=")]
[assembly: GoPositionMap("panics.go", "panics.cs", "/oCAoqCilIKAkoKUgLKAsoCygpKAgLKCgpKAsoKCkoCAooCygLKClIKAgJKAgJKAgJKAkoCAkoCAkoCSgICSgICSgJCigICSgICSgICSgICSgICSgICSgICSgIA=", "12-12:1;36-36:1;37-37:2;38-38:3;39-39:4;40-40:5;41-41:6;42-42:7;43-43:8;44-44:9;45-45:10;46-46:11;47-47:12;48-48:13;49-49:14;50-50:15;51-51:16;52-52:17;53-53:18", "", "", "", "22:39,23:9")]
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
    internal partial struct box {}
    internal partial struct flag {}
    internal partial struct node {}
    internal partial struct pair {}
    [GoValueClone("line", "grid")] internal partial struct table {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
