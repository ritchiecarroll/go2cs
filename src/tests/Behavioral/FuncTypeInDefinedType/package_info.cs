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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "shapes_func_v")]
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "main_func_s")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e7420226a736f6e3a5c22615c22227d", "taggedᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "bothᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4220737472696e677d", "bothᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b4320626f6f6c7d", "bothᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b4420696e747d", "Deepᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4520696e747d", "g1ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4620696e747d", "Fnsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4720696e747d", "Mᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4820696e747d", "Retᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4920696e747d", "Chᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b5a20696e747d7d", "nestedFieldsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4a20696e747d", "Arrᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4b20696e747d", "Pᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4c20696e747d", "local_fns")]
[assembly: GoDynamicTypeLift("7374727563747b5220696e747d", "local_m")]
[assembly: GoDynamicTypeLift("7374727563747b5620696e747d", "Varᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5920696e747d", "FNᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5a20696e747d", "nestedFieldsᴛ1_In")]
[assembly: GoDynamicTypeLift("7374727563747b5a20737472696e677d", "Nestedᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<name, main_func_s>]
[assembly: GoImplement<named, shapes_func_v>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.FuncTypeInDefinedType.lib_package.Point))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AEU4AAoQooKU5oKCgoKCgoKCgoKAkoKCgoKCgoKCgoKCgoKCkJKCgoKCgoKCgoIAKyIADQSChoKCxoKSkgAKBoKCgoKCopKCgoKClIKCgoKCgoKCgpaCgoKCnoKCgoKCgoKCgqKCgoKCgoI=", "44-44:1;44-44:2;46-46:3;48-48:4;50-50:5;53-53:6;57-57:7;59-59:8;62-62:9;64-64:10;66-66:11;68-68:12;70-70:13;71-71:14;72-72:15;100-100:1;101-101:2;108-108:1;114-114:1;115-115:2;117-117:3;118-118:4;121-124:5;128-128:6;130-130:7;133-133:8;134-136:9;139-139:10;141-145:11;148-148:12;149-149:13;157-157:14;163-163:15", "", "248=Invoke/1/1/4")]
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
    internal partial interface main_func_s {}
    internal partial struct both {}
    internal partial struct bothᴛ1 {}
    internal partial struct bothᴛ2 {}
    internal partial struct bothᴛ3 {}
    internal partial struct g1 {}
    internal partial struct g1ᴛ1 {}
    internal partial struct g2 {}
    [GoLocalName("fns")] internal partial struct generic_fns<T> {}
    internal partial struct holder {}
    internal partial struct local_fns {}
    [GoLocalName("fns")] internal partial struct local_fnsᴛ1 {}
    internal partial struct local_m {}
    [GoLocalName("m")] internal partial struct local_mᴛ1 {}
    internal partial struct main_func_sᴛ1 {}
    internal partial struct name {}
    internal partial struct named {}
    internal partial struct nestedFields {}
    internal partial struct nestedFieldsᴛ1 {}
    internal partial struct nestedFieldsᴛ1_In {}
    internal partial struct outer {}
    internal partial struct same {}
    internal partial struct stringers {}
    internal partial struct tagged {}
    internal partial struct taggedᴛ1 {}
    public partial interface shapes_func_v {}
    public partial struct Arr {}
    public partial struct Arrᴛ1 {}
    public partial struct Ch {}
    public partial struct Chᴛ1 {}
    public partial struct Deep {}
    public partial struct Deepᴛ1 {}
    public partial struct FN {}
    public partial struct FNᴛ1 {}
    public partial struct Fns {}
    public partial struct Fnsᴛ1 {}
    public partial struct Iface {}
    public partial struct M {}
    public partial struct Mᴛ1 {}
    public partial struct Nested {}
    public partial struct Nestedᴛ1 {}
    public partial struct P {}
    public partial struct Pᴛ1 {}
    public partial struct Ret {}
    public partial struct Retᴛ1 {}
    public partial struct Var {}
    public partial struct Varᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
