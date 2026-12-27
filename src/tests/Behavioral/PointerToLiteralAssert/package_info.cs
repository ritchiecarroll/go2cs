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
[assembly: GoDynamicTypeLift("696e746572666163657b446f285b325d696e74297d", "askIface_type")]
[assembly: GoDynamicTypeLift("7374727563747b416d6f756e7420696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b42205b325d696e747d", "askEarlier_type")]
[assembly: GoDynamicTypeLift("7374727563747b46205b325d696e747d", "makeFirst_type")]
[assembly: GoDynamicTypeLift("7374727563747b47205b325d696e747d", "pkgVarᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4720696e747d", "mk_type")]
[assembly: GoDynamicTypeLift("7374727563747b4720737472696e677d", "forms_type")]
[assembly: GoDynamicTypeLift("7374727563747b4772616d7320696e747d", "Δtypeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b48205b325d696e747d", "askPkgPtr_type")]
[assembly: GoDynamicTypeLift("7374727563747b4920696e747d", "a3_type")]
[assembly: GoDynamicTypeLift("7374727563747b4a20696e747d", "a4_type")]
[assembly: GoDynamicTypeLift("7374727563747b4b20696e747d", "a5_type")]
[assembly: GoDynamicTypeLift("7374727563747b4c205b325d696e747d", "askSlice_type")]
[assembly: GoDynamicTypeLift("7374727563747b4c697472657320696e747d", "Δtypeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b4d205b335d696e747d", "askMap_type")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "askPlain_type")]
[assembly: GoDynamicTypeLift("7374727563747b4f205b325d696e747d", "askOther_type")]
[assembly: GoDynamicTypeLift("7374727563747b5020696e747d", "askPlainPtr_type")]
[assembly: GoDynamicTypeLift("7374727563747b51205b325d696e747d", "askNested_type_In")]
[assembly: GoDynamicTypeLift("7374727563747b53205b325d737472696e677d", "askSwitch_type")]
[assembly: GoDynamicTypeLift("7374727563747b556e69747320696e747d", "Δtypeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b57205b325d696e747d", "askPtr_type")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "b1_type")]
[assembly: GoDynamicTypeLift("7374727563747b59205b5d696e747d", "Holder_F")]
[assembly: GoDynamicTypeLift("7374727563747b5a20696e7420226a736f6e3a5c227a5c22227d", "b3_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b5a20696e747d", "b3_type")]
[assembly: GoDynamicTypeLift("7374727563747b5a20737472696e677d", "b3_typeᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<T, askIface_type>]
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
[assembly: GoPositionMap("aaa.go", "aaa.cs", "AAgGgIA=")]
[assembly: GoPositionMap("functions.go", "functions.cs", "AAoKgICi1ICA4tSAgKLUgICi1IKUpKSUgtSAgKLUgICiyNSAgKKAoKSAgOSAgOTUgICkAAkEgIDi1ICA5ICA4tSSgIDUgoKCgoKCgoKCgoKCprg=", "72-79:1;73-77:1.1", "", "213=Invoke/1/1/7", "", "214:51,215:13")]
[assembly: GoPositionMap("localtype.go", "localtype.cs", "AAwSwsLCloCAooCAooCAooCAooCAAA4EgooACQqC6ILSgoKCgpY=", "42-45:1")]
[assembly: GoPositionMap("main.go", "main.cs", "7oCAooCA4oCA4oCA4oCAooCApIKCpILUgICigIAADgKClKSopKgACQiClICA5JSCgoLmgoaCgoKmgoKClII=")]
[assembly: GoPositionMap("other.go", "other.cs", "xg==")]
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
    internal partial interface askIface_type {}
    internal partial struct a3_type {}
    internal partial struct a4_type {}
    internal partial struct a5_type {}
    [GoValueClone("B")] internal partial struct askEarlier_type {}
    [GoValueClone("E")] internal partial struct askEmpty_type {}
    [GoValueClone("M")] internal partial struct askMap_type {}
    [GoValueClone("In")] internal partial struct askNested_type {}
    [GoValueClone("Q")] internal partial struct askNested_type_In {}
    [GoValueClone("O")] internal partial struct askOther_type {}
    [GoValueClone("H")] internal partial struct askPkgPtr_type {}
    [GoValueClone("G")] internal partial struct askPkg_type {}
    internal partial struct askPlainPtr_type {}
    internal partial struct askPlain_type {}
    [GoValueClone("W")] internal partial struct askPtr_type {}
    [GoValueClone("L")] internal partial struct askSlice_type {}
    [GoValueClone("S")] internal partial struct askSwitch_type {}
    [GoValueClone("V")] internal partial struct askVal_type {}
    internal partial struct b3_typeᴛ1 {}
    internal partial struct b3_typeᴛ2 {}
    internal partial struct forms_type {}
    [GoValueClone("E")] internal partial struct makeEmpty_type {}
    [GoValueClone("F")] internal partial struct makeFirst_type {}
    [GoValueClone("In")] internal partial struct makeNested_type {}
    [GoValueClone("V")] internal partial struct makeVal_type {}
    internal partial struct mk_type {}
    [GoLocalName("weight")] internal partial struct ownType_weight {}
    [GoLocalName("amount")] internal partial struct ownTypes_amount {}
    [GoLocalName("grams")] internal partial struct ownTypes_grams {}
    [GoLocalName("units")] internal partial struct ownTypes_units {}
    [GoValueClone("G")] internal partial struct pkgVarᴛ1 {}
    internal partial struct scale {}
    [GoLocalName("own")] internal partial struct unnamedAfterOwnTypes_own {}
    public partial struct Holder {}
    public partial struct Holder_F {}
    public partial struct T {}
    public partial struct b1_type {}
    public partial struct b3_type {}
    public partial struct Δtype {}
    public partial struct Δtypeᴛ1 {}
    public partial struct Δtypeᴛ2 {}
    public partial struct Δtypeᴛ3 {}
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
