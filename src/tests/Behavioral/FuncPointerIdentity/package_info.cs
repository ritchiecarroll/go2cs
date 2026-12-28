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
[assembly: GoDynamicTypeLift("7374727563747b6120696e747d", "instances_type")]
[assembly: GoDynamicTypeLift("7374727563747b6220696e747d", "instances_typeᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<server, opener>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABQkgoL8gpaUoKqAgIC2lJSWoOiCAAoSgLiCooLCAAwCxNIACwKC8sSilIKCABMetIKEAAkGgoSW5oKEAAsKgoKUgpSUlIKCgoKUgqIAEQaCkoKUgoKClIKUgpSCgpSClIKUgoKUAAgEgoKCgpSUlJSClIKUlII=", "37-37:1;40-40:1", "61=main.server.Name;68=main.server.Name;69=main.server.Name;70=main.server.Name;73=main.cell[...].Get;75=main.cell[...].Get;75=main.server.Name;76=main.server.Name;78=main.server.Name;83=FuncPointerIdentity/other.Label.Text;83=time.Duration.String;103=main.cell[...].Get;110=main.cell[...].Get;112=main.cell[...].Get;118=main.cell[...].Get;124=main.tag[...].Get;125=main.tag[...].Get;126=main.tag[...].Get;127=main.tag[...].Get;128=main.tag[...].Get;129=main.cell[...].Get;130=main.tag[...].Get;131=main.tag[...].Get;132=main.tag[...].Get;141=FuncPointerIdentity/other.hidden[...].H;142=FuncPointerIdentity/other.hidden[...].H;142=FuncPointerIdentity/other.plain.Plain", "212=pc/7/8/1,pc/8/8/1;215=pc/7/8/1,pc/8/8/1;217=pc/5/6/1,pc/6/6/1")]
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
    [GoLocalName("anything", Stored = typeof(object))] internal partial interface anythingᴅ {}
    internal partial interface namer {}
    internal partial interface opener {}
    [GoValueClone("x")] internal partial struct cell<X> {}
    [GoLocalName("key", Number = 4)] [GoValueClone("x")] internal partial struct inside_key<T> {}
    internal partial struct instances_type {}
    internal partial struct instances_typeᴛ1 {}
    [GoLocalName("key", Number = 1)] internal partial struct localA_key {}
    [GoLocalName("key", Number = 2)] internal partial struct localB_key {}
    [GoLocalName("key", Number = 3)] internal partial struct localB_keyᴛ1 {}
    [GoBoxViews] internal partial struct node {}
    internal partial struct pair {}
    internal partial struct server {}
    internal partial struct tag<X> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸFuncPointerIdentityꓸother() => builtin.initPackage(typeof(FuncPointerIdentity.other_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
