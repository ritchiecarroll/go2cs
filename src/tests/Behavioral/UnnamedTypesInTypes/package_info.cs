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
global using libꓸRow = go.UnnamedTypesInTypes.lib_package.Box<go.UnnamedTypesInTypes.lib_package.Page_Two>;
global using libꓸRows = go.map<go.UnnamedTypesInTypes.lib_package.Tableᴛ1, go.UnnamedTypesInTypes.lib_package.Box<go.UnnamedTypesInTypes.lib_package.Page_Two>>;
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
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920696e747d", "setters_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d28297d", "shapes_vᴛ10")]
[assembly: GoDynamicTypeLift("696e746572666163657b53657428696e74297d", "ng_type")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f556e6e616d65645479706573496e54797065732e426f785b676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b4120696e747d5d5d7d", "shapes_vᴛ7")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f556e6e616d65645479706573496e54797065732e426f785b696e746572666163657b4d28297d5d7d", "shapes_vᴛ9")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f556e6e616d65645479706573496e54797065732e426f785b6d61705b7374727563747b4120696e747d5d7374727563747b4220696e747d5d7d", "shapes_vᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b4120696e747d5d7d", "g22ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e496e6e65727d5d7d", "shapes_v")]
[assembly: GoDynamicTypeLift("7374727563747b2a676f3263732f556e6e616d65645479706573496e54797065732e446f677d", "kennel_dogs")]
[assembly: GoDynamicTypeLift("7374727563747b4220696e747d", "members_m")]
[assembly: GoDynamicTypeLift("7374727563747b4320696e747d", "aliases_func_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4320737472696e677d", "packages_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b436f646520696e747d", "kennel_errsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4420696e747d", "H_dᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b45205b325d7374727563747b4620696e747d7d", "tree_kidsᴛ1_Inner")]
[assembly: GoDynamicTypeLift("7374727563747b46205b5d2a676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e496e6e65727d5d7d", "shapes_vᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b462066756e63286d61705b7374727563747b4120696e747d5d7374727563747b4220696e747d297d", "shapes_vᴛ8")]
[assembly: GoDynamicTypeLift("7374727563747b4620676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e496e6e65727d5d7d", "shapes_vᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b4620676f3263732f556e6e616d65645479706573496e54797065732e54776f5b7374727563747b4120696e747d2c207374727563747b4220696e747d5d7d", "shapes_vᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b4620696e747d", "H_e")]
[assembly: GoDynamicTypeLift("7374727563747b46206d61705b7374727563747b5520696e747d5d676f3263732f556e6e616d65645479706573496e54797065732e506169725b7374727563747b5620696e747d2c205b5d7374727563747b5720696e747d5d7d", "packages_typeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b4720737472696e677d", "generic_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4869747320696e747d", "members_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4920676f3263732f556e6e616d65645479706573496e54797065732e496e6e65727d", "shapes_vᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b494420696e747d", "packages_type")]
[assembly: GoDynamicTypeLift("7374727563747b496e6e6572206d61705b7374727563747b4420696e747d5d7374727563747b45205b325d7374727563747b4620696e747d7d7d", "tree_kidsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4c20676f3263732f556e6e616d65645479706573496e54797065732e6c6f63616c7d", "packages_typeᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b4c20696e743b205220696e747d", "tree_kids")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "_ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4e616d6520737472696e677d", "packages_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5520696e747d", "packages_typeᴛ3_F")]
[assembly: GoDynamicTypeLift("7374727563747b5620696e747d", "packages_typeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205920696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205a20696e747d", "members_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b6572726f727d", "kennel_errs")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b4120696e747d5d7d", "f20_m")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e426f785b7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e496e6e65727d5d7d", "shapes_vᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e446f673b2041676520696e7420226a736f6e3a5c226167655c22227d", "members_type")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e446f677d", "kennel_dogsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f556e6e616d65645479706573496e54797065732e496e6e65727d", "D13ᴛ1")]
[assembly: GoTypeAlias("BS", "go.main_package.Box<go.UnnamedTypesInTypes.lib_package.Page_Two>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(box<>), typeof(getter<>), Pointer = true)]
[assembly: GoImplement(typeof(box<>), typeof(gm_type<>))]
[assembly: GoImplement(typeof(box<>), typeof(gp_type<>), Pointer = true)]
[assembly: GoImplement(typeof(box<>), typeof(gr_i<>), Pointer = true)]
[assembly: GoImplement(typeof(box<>), typeof(gv_type<>))]
[assembly: GoImplement<Dog, Named>(Pointer = true)]
[assembly: GoImplement<Dog, Named>]
[assembly: GoImplement<S, Named>]
[assembly: GoImplement<box<nint>, ng_type>(Pointer = true, Closed = true)]
[assembly: GoImplement<box<nint>, setters_type>(Pointer = true, Closed = true)]
[assembly: GoImplement<kennel_dogs, Named>]
[assembly: GoImplement<kennel_dogsᴛ1, Named>]
[assembly: GoImplement<kennel_errs, error>(Promoted = true)]
[assembly: GoImplement<kennel_errs, error>]
[assembly: GoImplement<time_package.Duration, go.UnnamedTypesInTypes.lib_package.Tableᴛ2>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(box<>))]
[assembly: GoFieldAccess(typeof(kennel))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("aliases.go", "aliases.cs", "ABIigoSCgoLGgoSC6tSg5KKCgubUgoKCgoKCgoKCgoKCgoKWgoKCgoKSkoLqgoLmgoKmlNSigoKC5oKCgoKC", "57-57:1;59-59:2;61-63:3;67-67:4")]
[assembly: GoPositionMap("generic_containers.go", "generic_containers.cs", "ACIqlKCkooKCgoKCgoKCgoKCgoKCgqaCgoKCgoKCgoIADgqihIKEgoSEgoSmgIA=", "71-71:1")]
[assembly: GoPositionMap("generic_structs.go", "generic_structs.cs", "ABsasoKUgoIADgaigoKCgoKCgoamgqaCgoIACgaigoKCpoKCgoKCABoUsoKCgqaCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "yIKCgoKCgoKCgoKCgg==")]
[assembly: GoPositionMap("members.go", "members.cs", "ABgiABwklJTCgpSmsoLmggAXBoKCgoKUiIKCgpKCgoKCgoKCgpKCkoKCgoKCgpaCgoiClIKCsoKUgoKC6oKCgoKCgoKC", "79-79:1;90-97:2", "", "140=Invoke/1/1/7")]
[assembly: GoPositionMap("packages.go", "packages.cs", "AA8eoP6CgriyguYAHQSCgoKCgoKCgqaCgoKUgoKCgoKCooKCgpS0pISChg==", "41-45:1")]
[assembly: GoPositionMap("shapes.go", "shapes.cs", "ACc+lNSgAA4WgoKClAAuCIKCgoKChoKCgoKCgpSCgpSCgpSCgoKCgoKCgoKCgoKUgoKGgoaC")]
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
    internal partial interface getter<T> {}
    internal partial interface gm_type<T> {}
    internal partial interface gp_type<T> {}
    internal partial interface gr_i<T> {}
    internal partial interface gv_type<T> {}
    internal partial interface ng_type {}
    internal partial interface setters_type {}
    internal partial interface shapes_vᴛ10 {}
    internal partial struct _ᴛ1 {}
    [GoValueClone("v")] internal partial struct box<T> {}
    [GoValueClone("Box")] internal partial struct embeds<T> {}
    [GoValueClone("L")] internal partial struct embeds_Two<T> {}
    [GoValueClone("R")] internal partial struct embeds_Twoᴛ1<T> {}
    [GoValueClone("Q")] internal partial struct embeds__<T> {}
    [GoValueClone("P")] internal partial struct embeds__ᴛ1<T> {}
    [GoValueClone("done")] internal partial struct events {}
    internal partial struct f20_m {}
    internal partial struct g22ᴛ1 {}
    [GoLocalName("L")] internal partial struct genS_L<T> {}
    [GoLocalName("L")] internal partial struct gen_L<T> {}
    internal partial struct generic_R0 {}
    [GoBoxViews] internal partial struct kennel {}
    internal partial struct kennel_dogs {}
    internal partial struct kennel_dogsᴛ1 {}
    internal partial struct kennel_errs {}
    internal partial struct kennel_errsᴛ1 {}
    [GoLocalName("A")] internal partial struct locals_A<T> {}
    [GoLocalName("C")] internal partial struct locals_C<T> {}
    [GoLocalName("M")] internal partial struct locals_M<T> {}
    [GoLocalName("S")] internal partial struct locals_S<T> {}
    internal partial struct members_pair {}
    internal partial struct members_type {}
    internal partial struct members_typeᴛ1 {}
    internal partial struct members_typeᴛ2 {}
    [GoLocalName("local")] internal partial struct packages_local {}
    internal partial struct packages_type {}
    internal partial struct packages_typeᴛ1 {}
    internal partial struct packages_typeᴛ2 {}
    internal partial struct packages_typeᴛ3 {}
    internal partial struct packages_typeᴛ3_F {}
    internal partial struct packages_typeᴛ4 {}
    internal partial struct packages_typeᴛ5 {}
    internal partial struct packages_z {}
    [GoValueClone("Vb")] internal partial struct same_m<T> {}
    [GoValueClone("Ka")] internal partial struct same_type<T> {}
    internal partial struct shapes_v {}
    internal partial struct shapes_vᴛ1 {}
    internal partial struct shapes_vᴛ2 {}
    internal partial struct shapes_vᴛ3 {}
    internal partial struct shapes_vᴛ4 {}
    internal partial struct shapes_vᴛ5 {}
    internal partial struct shapes_vᴛ6 {}
    internal partial struct shapes_vᴛ7 {}
    internal partial struct shapes_vᴛ8 {}
    internal partial struct shapes_vᴛ9 {}
    internal partial struct tree {}
    internal partial struct tree_kids {}
    internal partial struct tree_kidsᴛ1 {}
    [GoValueClone("E")] internal partial struct tree_kidsᴛ1_Inner {}
    [GoValueClone("Ka")] internal partial struct use_type<T> {}
    [GoValueClone("Vb")] internal partial struct use_x<T> {}
    internal partial struct use_y<T> {}
    public partial interface I23 {}
    public partial interface Named {}
    [GoValueClone("V")] public partial struct Box<T> {}
    public partial struct D13 {}
    public partial struct D13ᴛ1 {}
    public partial struct D14 {}
    public partial struct D15 {}
    public partial struct D16 {}
    public partial struct D17 {}
    public partial struct Dog {}
    public partial struct FC {}
    public partial struct FM {}
    public partial struct FN {}
    public partial struct G<T> {}
    public partial struct GA<T> {}
    [GoValueClone("W")] public partial struct GAᴛ1<T> {}
    public partial struct GB<T> {}
    [GoValueClone("N")] public partial struct GBᴛ1<T> {}
    public partial struct GC<T> {}
    public partial struct GK<K, V> {}
    [GoValueClone("ΔK")] public partial struct GKᴛ1<K> {}
    public partial struct GL<T> {}
    public partial struct GP<T> {}
    public partial struct GS<T> {}
    [GoValueClone("ΔV")] public partial struct Gᴛ1<T> {}
    [GoValueClone("b")] public partial struct H<T> {}
    [GoValueClone("Px", "Py")] public partial struct H_b<T> {}
    public partial struct H_c<T> {}
    [GoValueClone("E")] public partial struct H_d<T> {}
    public partial struct H_dᴛ1 {}
    public partial struct H_e {}
    public partial struct Inner {}
    [GoValueClone("Key", "Val")] public partial struct Pair<K, V> {}
    public partial struct S {}
    [GoValueClone("ΔK", "ΔV")] public partial struct Two<K, V> {}
    public partial struct aliases_func_R0 {}
    public partial struct members_m {}
    public partial struct Δtype {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸUnnamedTypesInTypesꓸlib() => builtin.initPackage(typeof(UnnamedTypesInTypes.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
