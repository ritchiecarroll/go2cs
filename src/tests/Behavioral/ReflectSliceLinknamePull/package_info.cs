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
[assembly: GoDynamicTypeLift("7374727563747b4d206d61705b737472696e675d696e747d", "one_obj")]
[assembly: GoDynamicTypeLift("7374727563747b74797020756e736166652e506f696e7465723b206461746120756e736166652e506f696e7465727d", "inlineViews_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<named, fmt_package.Stringer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(eface))]
[assembly: GoFieldAccess(typeof(efacePointer))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(iface))]
[assembly: GoFieldAccess(typeof(inlineViews_type))]
[assembly: GoFieldAccess(typeof(itab))]
[assembly: GoFieldAccess(typeof(pair))]
[assembly: GoFieldAccess(typeof(sliceHeader))]
[assembly: GoFieldAccess(typeof(sliceType))]
[assembly: GoFieldAccess(typeof(stamp))]
[assembly: GoFieldAccess(typeof(Δrecord))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABM2oqaCqIKCgpKSqLa2tgAIEIKCpoKCpoKmgoKCgqaCgqaCgoKClIKClIKUgoKCgqaCgoIAFSyUgoKCgoKUloKCgoKClIKCspSCgoKUloKCgpaCgoKCgpSClIKCgoKClLKCgoKWgoKCgpSSgJKCpoKCgoKWgoKWgoKCgpaCgpKSlpKSlpKCgqKCgpaCgpKmoraCgoKCgoKCqIKCgoKCAAkUgoKCgJKUgoKAkpSCgJKUgoCSlIKCgJKUgoKAkoKCgoKCloKClIKAkpSCgoKWgoKSgoKCgoKSlpKSpoSCgoKCgoKCgoKCloKCgoKWgoKCAA4OgoKCgoKCgpS0goKWgqaUgoKCAAgOgAAIBoKygpSitJK0ooKkooKUooK00oKU5sKioqKiloLygsLCwpaCgICS0oLigvKW0oKCgpKm4qKCkpKCAAwegoKClAAJFoKSgpSCgoLUopSSloKipoKCgoKCgoKC", "201-204:1;202-202:1.1;286-286:1;291-291:2;295-295:3;299-299:4;304-304:5;309-309:6;323-323:7;334-334:8;340-340:9;419-419:1;464-464:2", "", "202=Invoke/1/1/3", "", "204:48,205:13")]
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
    internal partial struct eface {}
    internal partial struct efacePointer {}
    [GoBoxViews] internal partial struct holder {}
    internal partial struct iface {}
    internal partial struct inlineViews_type {}
    internal partial struct itab {}
    internal partial struct named {}
    internal partial struct oneWord {}
    internal partial struct one_obj {}
    internal partial struct one_type {}
    internal partial struct rawB {}
    internal partial struct sliceHeader {}
    internal partial struct sliceType {}
    internal partial struct stamp {}
    internal partial struct tags {}
    internal partial struct viewer {}
    [GoBoxViews] internal partial struct Δrecord {}
    public partial struct pair {}
    public partial struct rawA {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
