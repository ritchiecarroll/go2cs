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

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(12, "2baf09662c7e6627")]
[assembly: go.golib.GoInlineArrayType("board")]
[assembly: go.golib.GoInlineArrayType("half")]
[assembly: go.golib.GoInlineArrayType("holder")]
[assembly: go.golib.GoInlineArrayType("keyed")]
[assembly: go.golib.GoInlineArrayType("locker")]
[assembly: go.golib.GoInlineArrayType("onlyNamed")]
[assembly: go.golib.GoInlineArrayType("packet")]
[assembly: go.golib.GoInlineArrayType("plain")]
[assembly: go.golib.GoInlineArrayType("record")]
[assembly: go.golib.GoInlineArrayType("step")]
[assembly: go.golib.GoInlineArrayType("three")]
[assembly: go.golib.GoInlineArrayType("winch")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(crewed))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(locker))]
[assembly: GoFieldAccess(typeof(owner))]
[assembly: GoFieldAccess(typeof(packet))]
[assembly: GoFieldAccess(typeof(winch))]
[assembly: GoFieldAccess(typeof(Δrecord))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("laid.go", "laid.cs", "ABcwgoKCgoKCgoKUtLSCgg==")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0qgoKCgqaCgpSikoKCgoKkkoKUkoKUkoKUkoK4goKSgoKClJKCgoKUkoKClJKCAAgIgoKCgoKCgoKClIKCgoKygoKCgpSCgoKClIKCgpSCgoKCgoKUgoKCgoKCgoKUgoKCgoKCgoKClIKCgoKCgoKCgoKUgoKCgoKCgpKCgoKCgoKkgoKCgoKCkoKCgoKCkoKClIKCgpSCiIKCgqSCgoKCgoI=", "22-27:1;33-39:1;40-43:2;44-47:3;48-51:4;52-55:5;60-65:1;66-71:2;72-76:3;77-80:4;89-93:1;99-104:2;105-110:3;111-115:4;116-123:5;124-133:6;134-144:7;145-156:8;157-172:9;173-189:10;190-194:11;195-204:12", "", "", "", "15:39,16:9")]
[assembly: GoPositionMap("named.go", "named.cs", "ABkugoKQkoCSsoKCkJKigoKUkJKQkpCAkpCAgJKSgoKUkJKSgoKCgpSQyIKCgqKCgoKCgpSCkoKCgqaSgoKCgoKCgoKClJKCAAgSgoKCkoKCgpSSgoKCgoKCgoKClJKCvIKCgpSCgoKCgoKCgoKU", "25-25:1;26-26:2;30-30:3;31-35:4;36-36:5;37-37:6;38-38:7;39-39:8;40-44:9;45-45:10;46-52:11;53-53:12;60-67:1;69-74:2;76-87:3;88-91:4;102-107:1;108-119:2;120-123:3")]
[assembly: GoPositionMap("places.go", "places.cs", "AB04goKCgoKCgoKCvIKCgoKClIKCppKCppKCpoK4ooKCgoKCgrgAEiyCgoKCgoKC")]
[assembly: GoPositionMap("rows.go", "rows.cs", "ACA+goKCgoKCgqaCgoKCgoKCgoKUgoKCgoKCgoIACQKCgoKCgoKClKaCgoKClIKClJSCvIKCgpSCgoKCgoKCgg==")]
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
    [GoBoxViews] internal partial struct crewed {}
    internal partial struct holder {}
    internal partial struct ints {}
    [GoBoxViews] internal partial struct locker {}
    [GoValueClone("A")] internal partial struct main_h {}
    internal partial struct onlyNamed {}
    [GoBoxViews] internal partial struct owner {}
    internal partial struct packet {}
    internal partial struct pair {}
    internal partial struct plain {}
    internal partial struct three {}
    internal partial struct Δrecord {}
    public partial struct S {}
    public partial struct board {}
    public partial struct cube {}
    public partial struct grid {}
    public partial struct half {}
    public partial struct keyed {}
    public partial struct row {}
    public partial struct sheet {}
    public partial struct step {}
    public partial struct steps {}
    public partial struct strip {}
    [GoBoxViews] public partial struct winch {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
