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
[assembly: GoFieldAccess(typeof(pair))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABo6goKCgpSCgqiigoKmooKCqIKCpoKCgqaC5IKCgoKCgrKUgoKCgqaUgoKClIKCgpSCgoKUgoKCgoKClIKCgoLugoKUgoiCgoKClIKCgoKClIKCgoKCgsqmlIKClIbOgoKSAAkUsoKSkg==", "60-64:1;69-85:1;86-90:2;91-95:3;96-100:4;101-108:5;109-123:6;124-134:7;135-141:8;142-157:9;158-161:10;162-164:11;187-187:1;188-188:2;189-189:3", "", "121=UnsafeAddr/1/5/1,UnsafeAddr/2/5/1,UnsafeAddr/3/5/2,Addr/1/3/3,Pointer/1/3/3,Addr/2/3/3,Pointer/2/3/3,Addr/3/3/4,Pointer/3/3/4,UnsafeAddr/4/5/5,UnsafeAddr/5/5/5;177=ValueOf/1/33/1,ValueOf/2/33/1,ValueOf/3/33/1,ValueOf/4/33/1,ValueOf/5/33/1,ValueOf/6/33/2,ValueOf/7/33/2,ValueOf/8/33/2,ValueOf/9/33/2,ValueOf/10/33/2,ValueOf/11/33/3,ValueOf/12/33/3,ValueOf/13/33/3,ValueOf/14/33/3,ValueOf/15/33/3,ValueOf/16/33/4,ValueOf/17/33/4,ValueOf/18/33/4,ValueOf/19/33/4,ValueOf/20/33/4,Elem/1/2/4,ValueOf/21/33/5,ValueOf/22/33/5,ValueOf/23/33/5,ValueOf/24/33/5,ValueOf/25/33/5,ValueOf/26/33/6,ValueOf/27/33/6,ValueOf/28/33/6,Elem/2/2/6,Field/1/1/6,ValueOf/29/33/7,ValueOf/30/33/7,ValueOf/31/33/7,ValueOf/32/33/7,ValueOf/33/33/8", "", "60:39,61:9")]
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
    internal partial struct main_x {}
    internal partial struct named {}
    [GoBoxViews] internal partial struct pair {}
    internal partial struct rec {}
    internal partial struct sliceHeader {}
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
    // </ImportInitializers>
}
