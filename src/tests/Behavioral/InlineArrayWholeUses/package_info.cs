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
[assembly: GoDynamicTypeLift("7374727563747b4720696e7433323b204b20696e7433327d", "grid_E")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayAnonymous("d343968732f0f6de")]
[assembly: go.golib.GoInlineArrayKeys(22, "014a1e21b78ed369")]
[assembly: go.golib.GoInlineArrayType("block")]
[assembly: go.golib.GoInlineArrayType("book")]
[assembly: go.golib.GoInlineArrayType("buoy")]
[assembly: go.golib.GoInlineArrayType("cell")]
[assembly: go.golib.GoInlineArrayType("channel")]
[assembly: go.golib.GoInlineArrayType("deck")]
[assembly: go.golib.GoInlineArrayType("frame")]
[assembly: go.golib.GoInlineArrayType("gauge")]
[assembly: go.golib.GoInlineArrayType("gauges")]
[assembly: go.golib.GoInlineArrayType("grid")]
[assembly: go.golib.GoInlineArrayType("house")]
[assembly: go.golib.GoInlineArrayType("packet")]
[assembly: go.golib.GoInlineArrayType("plate")]
[assembly: go.golib.GoInlineArrayType("pulleys")]
[assembly: go.golib.GoInlineArrayType("rivet")]
[assembly: go.golib.GoInlineArrayType("screw")]
[assembly: go.golib.GoInlineArrayType("sheet")]
[assembly: go.golib.GoInlineArrayType("square")]
[assembly: go.golib.GoInlineArrayType("stair")]
[assembly: go.golib.GoInlineArrayType("step")]
[assembly: go.golib.GoInlineArrayType("stern")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(barge))]
[assembly: GoFieldAccess(typeof(book))]
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(deck))]
[assembly: GoFieldAccess(typeof(frame))]
[assembly: GoFieldAccess(typeof(framed))]
[assembly: GoFieldAccess(typeof(go.InlineArrayWholeUses.sockaddr_package.Inet4))]
[assembly: GoFieldAccess(typeof(go.InlineArrayWholeUses.sockaddr_package.Luid))]
[assembly: GoFieldAccess(typeof(go.InlineArrayWholeUses.sockaddr_package.Privileges))]
[assembly: GoFieldAccess(typeof(go.InlineArrayWholeUses.sockaddr_package.Record))]
[assembly: GoFieldAccess(typeof(go.InlineArrayWholeUses.sockaddr_package.Service))]
[assembly: GoFieldAccess(typeof(go.InlineArrayWholeUses.sockaddr_package.Unix))]
[assembly: GoFieldAccess(typeof(grid))]
[assembly: GoFieldAccess(typeof(house))]
[assembly: GoFieldAccess(typeof(hull))]
[assembly: GoFieldAccess(typeof(owner))]
[assembly: GoFieldAccess(typeof(packet))]
[assembly: GoFieldAccess(typeof(plate))]
[assembly: GoFieldAccess(typeof(rivet))]
[assembly: GoFieldAccess(typeof(screw))]
[assembly: GoFieldAccess(typeof(sheet))]
[assembly: GoFieldAccess(typeof(square))]
[assembly: GoFieldAccess(typeof(stair))]
[assembly: GoFieldAccess(typeof(step))]
[assembly: GoFieldAccess(typeof(stern))]
[assembly: GoFieldAccess(typeof(tackle))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("distances.go", "distances.cs", "AB42loKClIKCppSCgpSClIKC")]
[assembly: GoPositionMap("main.go", "main.cs", "ABkwgtqigpSmlKKCpoKUgoKCgpSCgpSCgpSCgoKCgqSCgoKigqaCgpSCpoKClIKCgqaCgoKCgoKkgoKC1IKClIKCqIKUgoKClIKCgpSCgpSCgoKCgoIABxSCgpSCgpSCgoKCgoKCxIKCgoKCgpSClIIADBKClIKmgoKCgoKCgsaCgoKCgoKCgoKCgoKCgoKCgpSCgoKCgoKklIKCgpSCgoKCgoKUgpSigJKCgg==", "250-254:1;251-251:1.1", "", "272=Invoke/1/1/4", "", "275:46,276:13")]
[assembly: GoPositionMap("numbers.go", "numbers.cs", "AC1YlIKsgoKUqoKCgoIAGxaCtIKCgpSUgqaCuILUlIKClIKUgriUgqamqoKCgoIACgiCyoKCgoKClJSCgrjugoIACQ6kgoKClIK4pg==", "67-67:1;68-68:2;69-69:3;70-70:4;71-71:5;72-72:6;73-73:7;74-74:8;75-75:9;132-132:1;133-133:2;134-137:3;138-138:4;166-168:1;169-169:2;170-170:3", "", "181=at/2/2/1")]
[assembly: GoPositionMap("offsets.go", "offsets.cs", "AClSgpSCgoKCgqaCkoKogoLCgoKCgpSClIKUgoKUgoKmuKKUgrKSuIKCgoK4opSCspKCgpSCgoKUgv6CgoKCgoKCgoKCgoKCgg==", "92-92:1;110-110:1", "", "104=Invoke/5/13/1,Invoke/6/13/1,Invoke/7/13/1,Invoke/8/13/1,Invoke/9/13/2,Invoke/10/13/2,Invoke/11/13/2,Invoke/12/13/2,Invoke/13/13/3;130=Invoke/1/3/1,Invoke/2/3/1,Invoke/3/3/1")]
[assembly: GoPositionMap("places.go", "places.cs", "AB86ggAJFIKCAAkUgoKCgoKCgoKUgpSCpriigpSCgoKCgoKClKaCgoKCgvyigpSCgpSmgoKCpoKCgoKCgoKCgpSCgpSCgpSCgoKqgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpQ=", "119-119:1")]
[assembly: GoPositionMap("pointers.go", "pointers.cs", "ABQmlJSigqbagpSCgoKCkoKUgoKCgpSCgoKClIKCgoKUgoKC1IKClIKC")]
[assembly: GoPositionMap("spellings.go", "spellings.cs", "ACdGggAIHIKCgpQADh6CtIKCgpSUgqaCuII=", "40-40:1;41-41:2;42-44:3;45-45:4;46-46:5;47-47:6")]
[assembly: GoPositionMap("steps.go", "steps.cs", "ABcslKLCgoKCgoKCpoKCgoKCgoKCgoKCgg==")]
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
    internal partial struct @base {}
    [GoBoxViews] internal partial struct barge {}
    [GoBoxViews] internal partial struct book {}
    internal partial struct capture {}
    [GoBoxViews] internal partial struct deck {}
    [GoBoxViews] internal partial struct frame {}
    [GoBoxViews] internal partial struct framed {}
    internal partial struct gauge {}
    internal partial struct gauges {}
    internal partial struct grid {}
    internal partial struct grid_E {}
    [GoBoxViews] internal partial struct house {}
    [GoBoxViews] [GoValueClone("Rows", "Tail", "Deep")] internal partial struct hull {}
    [GoBoxViews] internal partial struct owner {}
    internal partial struct pulleys {}
    internal partial struct spellings_firsts {}
    internal partial struct spot {}
    [GoBoxViews] internal partial struct stair {}
    [GoBoxViews] internal partial struct step {}
    [GoBoxViews] internal partial struct stern {}
    [GoBoxViews] internal partial struct tackle {}
    internal partial struct Δchannel {}
    public partial struct block {}
    public partial struct buoy {}
    [GoBoxViews] public partial struct cell {}
    [GoBoxViews] public partial struct packet {}
    [GoBoxViews] public partial struct plate {}
    [GoBoxViews] public partial struct rivet {}
    [GoBoxViews] public partial struct screw {}
    [GoBoxViews] public partial struct sheet {}
    [GoBoxViews] public partial struct square {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸInlineArrayWholeUsesꓸkept() => builtin.initPackage(typeof(InlineArrayWholeUses.kept_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸInlineArrayWholeUsesꓸviews() => builtin.initPackage(typeof(InlineArrayWholeUses.views_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
