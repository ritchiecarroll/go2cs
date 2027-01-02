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
[assembly: GoDynamicTypeLift("7374727563747b4120616e797d", "main_i")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<label, fmt_package.Stringer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(main_holder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("ReflectValueSingles.go", "ReflectValueSingles.cs", "AAxAgoKCgpSCAA4egoKCpoKCAC4MhIKCgpCSkJKQkpCSkJKCgoKCgoKQkpCSgpCSkJSCgoSAkoCShIKCgoSAkoCSgoKEiIKCgoKAkoKCgoCmgoKCloKCgoKCgoKChIKCgoKEgpKEgoKYgoKCgoKIhIKCgpaCgoKCgoKCgoKCgoKCgoSCgoKCgpCUgpCSkJKWgoKCgoKCgoKGgoKCmoKCgqaCgoKCgoKCgoKGgoKCnIKClIKCgoKCgoKCioKCmoKCgoKCioKCmIIAABSCgpSUlKiSkriClMo=", "33-37:1;55-59:1;73-73:1;74-74:2;75-75:3;76-76:4;77-77:5;84-84:6;85-85:7;87-87:8;88-88:9;94-94:10;95-95:11;103-103:12;104-104:13;117-117:14;121-121:15;194-194:16;197-197:17;198-198:18;221-230:19;222-226:19.1;249-251:20", "", "317=ValueOf/3/5/1,ValueOf/4/5/1,MapIndex/1/1/1,String/3/4/1,ValueOf/5/5/1,String/4/4/1;319=TypeOf/3/3/1,New/1/1/1,Elem/2/2/1,String/3/3/1;321=ValueOf/4/5/1,Elem/1/2/1,String/3/4/1,ValueOf/5/5/1,Index/1/1/1,Elem/2/2/1,String/4/4/1;328=ValueOf/1/6/1,Elem/1/2/1,ValueOf/2/6/1,Elem/2/2/1,ValueOf/3/6/1,Index/1/1/1,ValueOf/4/6/2,ValueOf/5/6/2,MapIndex/1/1/2,ValueOf/6/6/2,Field/1/1/2", "", "14:47,15:9,36:43,37:9,264:47,265:13")]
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
    internal partial struct gA {}
    internal partial struct gB<T> {}
    internal partial struct integer {}
    internal partial struct label {}
    [GoLocalName("A")] internal partial struct main_A {}
    [GoLocalName("AB")] internal partial struct main_AB {}
    [GoLocalName("B")] internal partial struct main_B {}
    [GoLocalName("MyBuffer")] internal partial struct main_MyBuffer {}
    [GoLocalName("S")] internal partial struct main_S {}
    [GoLocalName("SB")] internal partial struct main_SB {}
    [GoLocalName("chanSlots")] internal partial struct main_chanSlots {}
    [GoBoxViews] [GoLocalName("holder")] internal partial struct main_holder {}
    internal partial struct main_i {}
    internal partial struct main_nils {}
    [GoLocalName("ptrSlots")] internal partial struct main_ptrSlots {}
    public partial struct IntChan {}
    public partial struct IntChanRecv {}
    public partial struct IntChanSend {}
    public partial struct MyBuffer {}
    public partial struct MyBytes {}
    public partial struct MyBytesArray {}
    public partial struct MyBytesArray0 {}
    public partial struct MyBytesArrayPtr {}
    public partial struct MyBytesArrayPtr0 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
