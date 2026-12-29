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
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(fptr))]
[assembly: GoFieldAccess(typeof(function))]
[assembly: GoFieldAccess(typeof(more_named))]
[assembly: GoFieldAccess(typeof(more_rec))]
[assembly: GoFieldAccess(typeof(more_table))]
[assembly: GoFieldAccess(typeof(parent))]
[assembly: GoFieldAccess(typeof(rec))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("kept.go", "kept.cs", "ABYugoKCpoKUooIAChaCgoK0kNKCgoKCgpSSgoKUooKCgpSClJKCgoKUgoKUkoKCgoKCgpSigoKCgoKCgpSigoKCgoKClIKCgoKClIKCgoKUgoKCgoKClIKCgoKUkoKCgpSSgoKClJKCgoKUkoKClIKCpqCioKKw4gAQBIKCgoKCgoKCgoKCgoKigpSCsoKCgoKCgsKUgoKCgoKUgtKCgoKUgoqCgoKUpoKCgpSUgoqCgoKCioKCgpSCgoKCgoKClIKCgoKCgoK4goKCgoKCgoKCgpSCgoK6goCSkoKCgoKUkoKUkoKUkoKCgoI=", "24-28:1;50-50:1;51-57:2;58-62:3;63-71:4;72-77:5;78-81:6;82-90:7;91-100:8;101-109:9;110-116:10;117-122:11;123-130:12;131-136:13;137-142:14;143-148:15;149-154:16;155-159:17;171-186:1;187-197:2;198-204:3;205-211:4;212-232:5;233-252:6;253-261:7;262-270:8;274-284:1;285-289:2;294-294:1;295-301:2;302-305:3;306-309:4;310-316:5", "", "", "", "24:39,25:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABIqgoKCgoKClJSUlIKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "43-43:1")]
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
    [GoBoxViews] internal partial struct cell {}
    internal partial struct fptr {}
    [GoBoxViews] internal partial struct function {}
    [GoLocalName("named")] internal partial struct more_named {}
    [GoLocalName("rec")] internal partial struct more_rec {}
    [GoLocalName("table")] internal partial struct more_table {}
    internal partial struct parent {}
    [GoBoxViews] internal partial struct rec {}
    public partial struct Reference {}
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
