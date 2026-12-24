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
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f73652829207374727563747b45727220737472696e677d7d", "box_v")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920676f3263732f416e6f6e4c6966745075626c69634d656d6265722e6d696c653b206e616d65282920737472696e677d", "ifaceᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b546f74616c282920696e747d", "rawA_I")]
[assembly: GoDynamicTypeLift("7374727563747b41205b325d696e743b204e20696e747d", "vanᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b41205b5d543b204220676f3263732f416e6f6e4c6966745075626c69634d656d6265722e6d696c657d", "Vals_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e743b204220696e747d", "call_x")]
[assembly: GoDynamicTypeLift("7374727563747b4220627974653b204120616e797d", "spelledᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b422075696e74383b204120696e746572666163657b7d7d", "spelledᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4465657020696e747d", "rawA_L_Low")]
[assembly: GoDynamicTypeLift("7374727563747b45727220737472696e677d", "box_vR0")]
[assembly: GoDynamicTypeLift("7374727563747b496e666f207374727563747b53697a6520696e747d3b20526f7720696e746572666163657b546f74616c282920696e747d3b20462066756e632829207374727563747b5374617420696e747d7d", "earlyᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4b20696e747d", "main_type")]
[assembly: GoDynamicTypeLift("7374727563747b4b696e20696e747d", "rawA_K")]
[assembly: GoDynamicTypeLift("7374727563747b4b6f757420696e747d", "rawA_Kᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4c697374205b5d737472696e673b2050616420626f6f6c7d", "rawA_Security")]
[assembly: GoDynamicTypeLift("7374727563747b4c6f77207374727563747b4465657020696e747d7d", "rawA_L")]
[assembly: GoDynamicTypeLift("7374727563747b4d20676f3263732f416e6f6e4c6966745075626c69634d656d6265722e6d696c653b206e20696e747d", "ganᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4f6e20626f6f6c7d", "optᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5120547d", "take_p")]
[assembly: GoDynamicTypeLift("7374727563747b53697a6520696e747d", "earlyᴛ1_Info")]
[assembly: GoDynamicTypeLift("7374727563747b5374617420696e747d", "earlyᴛ1_F")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205920696e747d", "lit_x")]
[assembly: GoDynamicTypeLift("7374727563747b5a20696e747d", "Aliasᴛ1")]
[assembly: GoTypeAlias("Alias", "go.main_package.Aliasᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<H, User>(Pointer = true)]
[assembly: GoImplement<H, User>]
[assembly: GoImplement<closer, box_v>]
[assembly: GoImplement<mile, ifaceᴛ1>]
[assembly: GoImplement<total, rawA_I>]
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<Pt, lit_x>]
[assembly: GoImplicitConv<lit_x, Pt>]
[assembly: GoImplicitConv<main_type, queue_at<nint>>]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Wan))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("generic.go", "generic.cs", "ABQgguyUoICklKiCgpSmiAALFKCkiKaI/KgADBaUlILigoKSgoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0YiAAJHKimgoKCgurUlAAKEJSCgoIAFh4ADAyC5s7UlNSCgoKCgoKCsoKCgoKSgoKCgoIAIyKUgoKCgoKCtoKCABEG", "112-112:1;139-139:1")]
[assembly: GoPositionMap("public.go", "public.cs", "AA0ciKaIpoimlJSUAA8QiAANGoiCiIiIggAJEA==")]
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
    internal partial struct box {}
    internal partial struct closer {}
    internal partial struct earlyᴛ1 {}
    internal partial struct hidden {}
    internal partial struct main_type {}
    [GoValueClone("at")] internal partial struct queue<T> {}
    internal partial struct rawA {}
    internal partial struct rawA_K {}
    internal partial struct rawA_Kᴛ1 {}
    internal partial struct rawA_L {}
    internal partial struct rawA_L_Low {}
    internal partial struct rawA_Security {}
    internal partial struct rawB {}
    internal partial struct total {}
    public partial interface User {}
    public partial interface box_v {}
    public partial interface ifaceᴛ1 {}
    public partial interface rawA_I {}
    public partial struct Aliasᴛ1 {}
    [GoValueClone("In")] public partial struct Couple<A, B> {}
    [GoValueClone("X", "Y")] public partial struct Couple_In<A, B> {}
    public partial struct Gen<T> {}
    public partial struct H {}
    public partial struct Pt {}
    public partial struct Shown {}
    [GoValueClone("@in")] public partial struct Table<T> {}
    [GoValueClone("H")] public partial struct Table_in<T> {}
    public partial struct Vals_R0<T> {}
    [GoValueClone("In", "As")] public partial struct Van {}
    [GoBoxViews] public partial struct Wan {}
    public partial struct box_vR0 {}
    public partial struct call_x {}
    public partial struct earlyᴛ1_F {}
    public partial struct earlyᴛ1_Info {}
    public partial struct ganᴛ1 {}
    public partial struct lit_x {}
    public partial struct mile {}
    public partial struct optᴛ1 {}
    [GoValueClone("V")] public partial struct queue_Items<T> {}
    [GoValueClone("K")] public partial struct queue_at<T> {}
    public partial struct spelledᴛ1 {}
    [GoValueClone("Q")] public partial struct take_p<T> {}
    [GoValueClone("A")] public partial struct vanᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
