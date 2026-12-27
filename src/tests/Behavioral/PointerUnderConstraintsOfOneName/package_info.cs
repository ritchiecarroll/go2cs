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
[assembly: GoDynamicTypeLift("696e746572666163657b636f6d70617261626c653b20506f696e746572556e646572436f6e73747261696e74734f664f6e654e616d652f6170692e4f626a6563747d", "eq_T")]
[assembly: GoInlineConstraintLift("eq", 0, "eq_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(box<>), typeof(go.PointerUnderConstraintsOfOneName.api_package.Closed<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true, ProxyName = "boxжapiꓸClosedᴾ")]
[assembly: GoImplement(typeof(box<>), typeof(go.PointerUnderConstraintsOfOneName.api_package.Object), ConstraintProxy = true, ProxyName = "boxжapiꓸObjectᴾ")]
[assembly: GoImplement(typeof(box<>), typeof(go.PointerUnderConstraintsOfOneName.meta_package.Closed<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true, ProxyName = "boxжmetaꓸClosedᴾ")]
[assembly: GoImplement(typeof(box<>), typeof(go.PointerUnderConstraintsOfOneName.meta_package.Object), ConstraintProxy = true, ProxyName = "boxжmetaꓸObjectᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.api_package.Node, go.PointerUnderConstraintsOfOneName.api_package.Closed<nint>>(Closed = true, ConstraintProxy = true, ProxyName = "apiꓸNodeжapiꓸClosedᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.api_package.Node, go.PointerUnderConstraintsOfOneName.api_package.Object>(ConstraintProxy = true, ProxyName = "apiꓸNodeжapiꓸObjectᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.api_package.Node, go.PointerUnderConstraintsOfOneName.meta_package.Closed<nint>>(Closed = true, ConstraintProxy = true, ProxyName = "apiꓸNodeжmetaꓸClosedᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.api_package.Node, go.PointerUnderConstraintsOfOneName.meta_package.Object>(ConstraintProxy = true, ProxyName = "apiꓸNodeжmetaꓸObjectᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.gen_package.Pod, go.PointerUnderConstraintsOfOneName.api_package.Object>(ConstraintProxy = true, ProxyName = "genꓸPodжapiꓸObjectᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.gen_package.Pod, go.PointerUnderConstraintsOfOneName.meta_package.Object>(ConstraintProxy = true, ProxyName = "genꓸPodжmetaꓸObjectᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.meta_package.Node, go.PointerUnderConstraintsOfOneName.api_package.Closed<@string>>(Closed = true, ConstraintProxy = true, ProxyName = "metaꓸNodeжapiꓸClosedᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.meta_package.Node, go.PointerUnderConstraintsOfOneName.api_package.Object>(ConstraintProxy = true, ProxyName = "metaꓸNodeжapiꓸObjectᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.meta_package.Node, go.PointerUnderConstraintsOfOneName.meta_package.Closed<@string>>(Closed = true, ConstraintProxy = true, ProxyName = "metaꓸNodeжmetaꓸClosedᴾ")]
[assembly: GoImplement<go.PointerUnderConstraintsOfOneName.meta_package.Node, go.PointerUnderConstraintsOfOneName.meta_package.Object>(ConstraintProxy = true, ProxyName = "metaꓸNodeжmetaꓸObjectᴾ")]
[assembly: GoImplement<item, go.PointerUnderConstraintsOfOneName.api_package.Closed<float64>>(Closed = true, ConstraintProxy = true, ProxyName = "itemжapiꓸClosedᴾ")]
[assembly: GoImplement<item, go.PointerUnderConstraintsOfOneName.api_package.Object>(ConstraintProxy = true, ProxyName = "itemжPointerUnderConstraintsOfOneName_apiꓸObjectᴾ")]
[assembly: GoImplement<item, go.PointerUnderConstraintsOfOneName.meta_package.Closed<float64>>(Closed = true, ConstraintProxy = true, ProxyName = "itemжmetaꓸClosedᴾ")]
[assembly: GoImplement<item, go.PointerUnderConstraintsOfOneName.meta_package.Object>(ConstraintProxy = true, ProxyName = "itemжmetaꓸObjectᴾ")]
[assembly: GoImplement<item, go.PointerUnderConstraintsOfOneName.v1.api_package.Object>(ConstraintProxy = true, ProxyName = "itemжPointerUnderConstraintsOfOneName_v1_apiꓸObjectᴾ")]
[assembly: GoImplement<item, go.main_package.Object>(ConstraintProxy = true, ProxyName = "itemжObjectᴾ")]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.PointerUnderConstraintsOfOneName.api_package.Node))]
[assembly: GoFieldAccess(typeof(item))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABYkgICigoKC2IKClJCCkIKQgpCSsKKQgpCCkJKggPKIpoKCgoKCgoLigoKCgoKCgoKChJSSgoCSgg==", "62-66:1;69-69:2", "", "109=Invoke/1/1/4", "", "116:40,117:9")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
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
    internal partial interface eq_T {}
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct item {}
    public partial interface Object {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct itemжmetaꓸObjectΔshape : metaꓸObjectΔshape<ж<item>> { public static @string Kind(ж<item> self) => self.Kind(); }
    public interface metaꓸObjectΔshape<T> { static abstract @string Kind(T self); }
    public readonly partial struct metaꓸObjectΔshapeOf<T> : metaꓸObjectΔshape<T> where T : PointerUnderConstraintsOfOneName.meta_package.Object { public static @string Kind(T self) => self.Kind(); }
    // </ShapeWitnesses>
}
