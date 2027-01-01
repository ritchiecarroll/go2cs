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
using static go.SealedInterfaceHiddenField.generic_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoForeignPromotion(typeof(D), "g", "Deep", Forwarded = true, Signature = new[] { "T" })]
[assembly: GoForeignPromotion(typeof(GF<>), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(GH<>), "g", "Hol", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(GP<,>), "g", "Pair", Signature = new[] { "Func<K, (V, bool)>" })]
[assembly: GoForeignPromotion(typeof(GU<>), "all", "Box", Signature = new[] { "nint", "go.variadic<E>" })]
[assembly: GoForeignPromotion(typeof(GU<>), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(GU<>), "mark", "Box")]
[assembly: GoForeignPromotion(typeof(GU<>), "set", "Box", PointerReceiver = true, Signature = new[] { "(E, error)", "slice<E>", "map<@string, E>" })]
[assembly: GoForeignPromotion(typeof(H), "g", "Hid", Forwarded = true, Signature = new[] { "B" })]
[assembly: GoForeignPromotion(typeof(O), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(P), "g", "Pair", Signature = new[] { "Func<K, (V, bool)>" })]
[assembly: GoForeignPromotion(typeof(PU), "all", "Box", Signature = new[] { "nint", "go.variadic<E>" })]
[assembly: GoForeignPromotion(typeof(PU), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(PU), "mark", "Box")]
[assembly: GoForeignPromotion(typeof(PU), "set", "Box", PointerReceiver = true, Signature = new[] { "(E, error)", "slice<E>", "map<@string, E>" })]
[assembly: GoForeignPromotion(typeof(R), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(U), "all", "Box", Signature = new[] { "nint", "go.variadic<E>" })]
[assembly: GoForeignPromotion(typeof(U), "g", "Box", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(U), "mark", "Box")]
[assembly: GoForeignPromotion(typeof(U), "set", "Box", PointerReceiver = true, Signature = new[] { "(E, error)", "slice<E>", "map<@string, E>" })]
[assembly: GoImplement(typeof(GU<>), typeof(go.SealedInterfaceHiddenField.generic.lib_package.J<>), Pointer = true)]
[assembly: GoImplement<D, go.SealedInterfaceHiddenField.generic.lib_package.G<@string>>]
[assembly: GoImplement<GF<@string>, go.SealedInterfaceHiddenField.generic.lib_package.G<bool>>]
[assembly: GoImplement<GF<bool>, go.SealedInterfaceHiddenField.generic.lib_package.G<bool>>(Pointer = true)]
[assembly: GoImplement<GF<nint>, go.SealedInterfaceHiddenField.generic.lib_package.G<bool>>(Pointer = true)]
[assembly: GoImplement<GH<nint>, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>(Pointer = true)]
[assembly: GoImplement<GH<nint>, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>]
[assembly: GoImplement<GP<@string, nint>, go.SealedInterfaceHiddenField.generic.lib_package.G<Func<@string, (slice<nint>, bool)>>>(Pointer = true)]
[assembly: GoImplement<GU<@string>, go.SealedInterfaceHiddenField.generic.lib_package.J<@string>>(Pointer = true)]
[assembly: GoImplement<GU<bool>, go.SealedInterfaceHiddenField.generic.lib_package.J<bool>>(Pointer = true)]
[assembly: GoImplement<H, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>]
[assembly: GoImplement<O, go.SealedInterfaceHiddenField.generic.lib_package.G<own>>]
[assembly: GoImplement<P, go.SealedInterfaceHiddenField.generic.lib_package.G<Func<@string, (slice<nint>, bool)>>>]
[assembly: GoImplement<PU, go.SealedInterfaceHiddenField.generic.lib_package.J<@string>>]
[assembly: GoImplement<R, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>(Pointer = true)]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.generic.lib_package.G<nint>>]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.generic.lib_package.J<nint>>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(GU<>))]
[assembly: GoFieldAccess(typeof(U))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("generic.go", "generic.cs", "ACUuAAwSgoKmgpKCgoKSgqiCgoKCgoKCgoKCgpKCgg==")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceHiddenField;

using static go.SealedInterfaceHiddenField.generic_package;

[GoPackage("generic")]
public static partial class generic_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct D {}
    [GoValueClone("t")] public partial struct GF<T> {}
    public partial struct GH<T> {}
    [GoValueClone("Pair")] public partial struct GP<A, B> {}
    [GoBoxViews] [GoValueClone("Box")] public partial struct GU<T> {}
    public partial struct H {}
    public partial struct O {}
    public partial struct P {}
    public partial struct PU {}
    public partial struct R {}
    [GoBoxViews] public partial struct U {}
    public partial struct own {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceHiddenFieldꓸgenericꓸlib() => builtin.initPackage(typeof(go.SealedInterfaceHiddenField.generic.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(generic_package.R)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class genericᴛR;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class genericᴛR {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint g(this R _) => generic_package.g⁔(_);
}
// </MethodForwarders>
