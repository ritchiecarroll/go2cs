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
[assembly: GoImplement<code, error>]
[assembly: GoImplement<inner, speaker>]
[assembly: GoImplement<small, speaker>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(shape))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABtAggANIIKCgoKCgoKCqIKCgoKCgoKCgqiAgKaAgKaAgKaAgKSCgICSlIKCgoKCgoKCgpaSkpKkgoKCgoKCloKCgoKClpKCkoKS7pSAtIKClIKmgqaCgrSCgoKCgpSCgqKClIKCgsqUoICmgoCSgriCgKKCgKKCpoKAkpSCgJKUgKKUgJKUgoCygoCSgpSUgoKClICSgoKCgJKUgqKClJSCkoKAkoKClIKCgJKUgpSCgoKQkpSmgoKCppSEkLSCgoKCptiCgJKCgoKmgoKClIKC", "86-86:1;140-149:1;159-159:2;182-182:1;189-189:1;191-191:2;197-197:1;201-201:2;204-204:3;207-207:4;210-216:5;211-211:5.1;213-213:5.2;224-224:6;227-230:7;228-228:7.1;232-235:8;239-243:9;241-241:9.1;246-251:10;247-250:10.1;248-248:10.1.1;254-261:11;255-259:11.1;257-257:11.1.1;263-270:12;273-273:13;275-275:14;277-277:15;287-287:1;301-301:1", "", "246=Invoke/1/1/6;271=Invoke/1/1/3;278=Invoke/1/1/3;297=Invoke/1/1/5;307=Invoke/1/1/7;319=Invoke/1/1/7", "289:21", "272:50,273:13,298:51,299:13,308:51,309:13")]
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
    internal partial interface speaker {}
    internal partial struct anys {}
    internal partial struct code {}
    internal partial struct holder {}
    internal partial struct inner {}
    internal partial struct list<T> {}
    internal partial struct shape {}
    internal partial struct small {}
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
