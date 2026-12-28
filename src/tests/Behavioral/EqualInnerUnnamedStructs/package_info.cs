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
[assembly: GoDynamicTypeLift("7374727563747b4164646564207374727563747b4974656d207374727563747b676f3263732f457175616c496e6e6572556e6e616d6564537472756374732e6e6f64657d7d7d", "pbᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4974656d207374727563747b676f3263732f457175616c496e6e6572556e6e616d6564537472756374732e6e6f64657d7d", "paᴛ1_Removed")]
[assembly: GoDynamicTypeLift("7374727563747b52656d6f766564207374727563747b4974656d207374727563747b676f3263732f457175616c496e6e6572556e6e616d6564537472756374732e6e6f64657d7d7d", "paᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f457175616c496e6e6572556e6e616d6564537472756374732e6e6f64657d", "paᴛ1_Removed_Item")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<paᴛ1_Removed_Item, setter>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(holder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAoUggANCIKCgoKCAAoIgoKCgoIACgaCgoaUhoIAGwaCAAAUAAAUAAAQgoKCAB4GgoKCgoaGgpIADgaCgoKCgoIADgaCgoKCgoKCgoKCgoIAEgaCgoKCggAOBoKCkoKCABMIgoKCgoKCgoKCgoKCgrKCggAWDpSCgoL8goKCgoKmgoKCgoLigoI=", "130-134:1")]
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
    internal partial interface setter {}
    internal partial struct addr_a {}
    [GoBoxViews] internal partial struct addr_b {}
    internal partial struct calls_a {}
    [GoBoxViews] internal partial struct calls_a_One {}
    [GoBoxViews] internal partial struct calls_b {}
    internal partial struct closure_a {}
    [GoBoxViews] internal partial struct closure_a_One {}
    [GoBoxViews] internal partial struct closure_b {}
    internal partial struct first_a {}
    [GoBoxViews] internal partial struct first_b {}
    [GoValueClone("One")] internal partial struct generic_a<T> {}
    [GoBoxViews] [GoValueClone("In")] internal partial struct generic_a_One<T> {}
    [GoBoxViews] [GoValueClone("V")] internal partial struct generic_a_One_In<T> {}
    [GoBoxViews] [GoValueClone("Two")] internal partial struct generic_b<T> {}
    [GoBoxViews] internal partial struct holder {}
    internal partial struct moreLevels_a {}
    [GoBoxViews] internal partial struct moreLevels_a_X {}
    [GoBoxViews] internal partial struct moreLevels_a_X_Y {}
    [GoBoxViews] internal partial struct moreLevels_a_X_Y_Z {}
    [GoBoxViews] internal partial struct moreLevels_b {}
    [GoBoxViews] internal partial struct moreLevels_c {}
    internal partial struct node {}
    internal partial struct paᴛ1 {}
    [GoBoxViews] internal partial struct paᴛ1_Removed {}
    [GoBoxViews] internal partial struct paᴛ1_Removed_Item {}
    [GoBoxViews] internal partial struct pbᴛ1 {}
    internal partial struct pointers_a {}
    [GoBoxViews] internal partial struct pointers_a_P {}
    internal partial struct pointers_b {}
    [GoBoxViews] internal partial struct second_a {}
    [GoBoxViews] internal partial struct second_b {}
    internal partial struct slices_a {}
    [GoBoxViews] internal partial struct slices_a_L {}
    internal partial struct slices_b {}
    [GoValueClone("A")] internal partial struct slices_c {}
    [GoBoxViews] internal partial struct slices_c_A {}
    [GoBoxViews] internal partial struct slices_c_A_In {}
    [GoBoxViews] [GoValueClone("B")] internal partial struct slices_d {}
    internal partial struct values_a {}
    [GoBoxViews] internal partial struct values_a_One {}
    internal partial struct values_a_One_In {}
    internal partial struct values_b {}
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
