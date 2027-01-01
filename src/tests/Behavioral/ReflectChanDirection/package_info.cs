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

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("elements.go", "elements.cs", "ABAglJiCgoKCgpSCgoKCgoKCgoKmgoKCgoKCgoKCgoKCgoKUlLS4goKCgoKCgoLogoKCgoKCggANDIKClIKCgg==", "29-39:1;87-87:1", "53=main.source.Done", "88=ValueOf/1/4/1,ValueOf/2/4/1,MapIndex/1/1/1,ValueOf/3/4/2,MapKeys/1/1/2,ValueOf/4/4/3,Call/1/1/3")]
[assembly: GoPositionMap("equal.go", "equal.cs", "ACNAgoKmgoKCgoKClIKCgoKUgpSWgoKClIKUgoKClIKCgg==", "", "", "56=DeepEqual/3/3/1;66=Field/3/4/1,Interface/3/4/1,Field/4/4/1,Interface/4/4/1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABJGgqqCgqaCppSCgoKUpqyCgpKClJSmgoKCpoKmhIKClIKCloKUgoSWgoKCroKCgpaCgoKCloKWloKQkrS0uIKCgoKCloKCgpaCgoKCgoKWkJKQppY=", "68-73:1;78-82:1;138-138:1;170-170:2;171-171:3", "", "", "", "58:45,59:9")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("Pair")] [GoMemberRecord("Pair", GoMemberFact.Descriptor, typeof(array<global::go.golib.RecvChanᴅ<nint>>))] internal partial struct group {}
    internal partial struct hidden {}
    internal partial struct holder {}
    internal partial struct nested {}
    internal partial struct ofNamed {}
    [GoBoxViews] internal partial struct oneChannelTwoWays_slot {}
    internal partial struct sender {}
    internal partial struct sink {}
    internal partial struct source {}
    [GoValueClone("Pair")] [GoMemberRecord("List", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("By", GoMemberFact.Descriptor, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))] [GoMemberRecord("Pair", GoMemberFact.Descriptor, typeof(array<global::go.golib.RecvChanᴅ<nint>>))] internal partial struct tables {}
    public partial struct closer {}
    public partial struct watcher {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
