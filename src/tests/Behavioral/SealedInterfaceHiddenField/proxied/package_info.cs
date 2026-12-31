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
using static go.SealedInterfaceHiddenField.proxied_package;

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
[assembly: GoForeignPromotion(typeof(B), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(D), "g", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(U), "g", "T", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceHiddenField.proxied.lib_package.Box<>), "g", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceHiddenField.proxied.lib_package.T), "g", Forwarded = true)]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.proxied.lib_package.Box<>), typeof(go.SealedInterfaceHiddenField.proxied.lib_package.G<>))]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.proxied.lib_package.Box<>), typeof(go.SealedInterfaceHiddenField.proxied.lib_package.G<>), Pointer = true)]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.proxied.lib_package.Box<>), typeof(go.SealedInterfaceHiddenField.proxied.lib_package.G<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<B, go.SealedInterfaceHiddenField.proxied.lib_package.G<@string>>(Pointer = true)]
[assembly: GoImplement<B, go.SealedInterfaceHiddenField.proxied.lib_package.I>(ConstraintProxy = true)]
[assembly: GoImplement<B, go.SealedInterfaceHiddenField.proxied.lib_package.I>(Pointer = true)]
[assembly: GoImplement<B, go.SealedInterfaceHiddenField.proxied.lib_package.I>]
[assembly: GoImplement<D, go.SealedInterfaceHiddenField.proxied.lib_package.I>(ConstraintProxy = true)]
[assembly: GoImplement<D, go.SealedInterfaceHiddenField.proxied.lib_package.I>(Pointer = true)]
[assembly: GoImplement<D, go.SealedInterfaceHiddenField.proxied.lib_package.I>]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.proxied.lib_package.I>(ConstraintProxy = true)]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.proxied.lib_package.I>(Pointer = true)]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.proxied.lib_package.I>]
[assembly: GoImplement<go.SealedInterfaceHiddenField.proxied.lib_package.T, go.SealedInterfaceHiddenField.proxied.lib_package.I>(ConstraintProxy = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.SealedInterfaceHiddenField.proxied.lib_package.Box<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("proxied.go", "proxied.cs", "ABAckJaCgoKCgoKCgoKCgoKCgg==")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceHiddenField;

[GoPackage("proxied")]
public static partial class proxied_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct B {}
    public partial struct D {}
    public partial struct U {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceHiddenFieldꓸproxiedꓸlib() => builtin.initPackage(typeof(go.SealedInterfaceHiddenField.proxied.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    [GoInit] internal static void initᴛᴛж_go_SealedInterfaceHiddenField_proxied_lib_package_Box_nint_go_SealedInterfaceHiddenField_proxied_lib_package_G_nint_() => global::go.AdapterRegistry.Register(typeof(ж<go.SealedInterfaceHiddenField.proxied.lib_package.Box<nint>>), typeof(go.SealedInterfaceHiddenField.proxied.lib_package.G<nint>), static value => new lib_BoxжG<nint>(((ж<go.SealedInterfaceHiddenField.proxied.lib_package.Box<nint>>)value)));
    // </ShapeWitnesses>
}
