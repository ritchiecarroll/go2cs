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
using static go.ForeignPromotionAtRunTime.tail_package;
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
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e50726f6d6f74696f6e417452756e54696d652f7461696c2f6c69622e537d", "Run_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(A), "arg", "S")]
[assembly: GoForeignPromotion(typeof(B), "arg", "S")]
[assembly: GoForeignPromotion(typeof(C), "arg", "P", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(D), "arg", "P", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(E), "arg", "Mid.S")]
[assembly: GoForeignPromotion(typeof(F), "arg", "MidP.P", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(I), "arg", "A.S")]
[assembly: GoForeignPromotion(typeof(J<>), "arg", "G")]
[assembly: GoForeignPromotion(typeof(K), "arg", "G")]
[assembly: GoForeignPromotion(typeof(own), "arg", "S")]
[assembly: GoImplement(typeof(J<>), typeof(go.ForeignPromotionAtRunTime.tail.lib_package.Arger))]
[assembly: GoImplement(typeof(J<>), typeof(go.ForeignPromotionAtRunTime.tail.lib_package.Arger), Pointer = true)]
[assembly: GoImplement<A, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<A, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<B, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<B, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<C, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<D, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<D, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<E, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<E, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<F, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<F, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<G, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Promoted = true)]
[assembly: GoImplement<H, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Promoted = true)]
[assembly: GoImplement<I, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<I, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<K, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<K, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
[assembly: GoImplement<own, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>(Pointer = true)]
[assembly: GoImplement<own, go.ForeignPromotionAtRunTime.tail.lib_package.Arger>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(A))]
[assembly: GoFieldAccess(typeof(B))]
[assembly: GoFieldAccess(typeof(D))]
[assembly: GoFieldAccess(typeof(H))]
[assembly: GoFieldAccess(typeof(go.ForeignPromotionAtRunTime.tail.lib_package.S))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("generic.go", "generic.cs", "AA8YgoKCgoKCgg==")]
[assembly: GoPositionMap("tail.go", "tail.cs", "ADU0lIKCgqaC1IKCppKkgqSCkJCikJCikJCikJCikJCikJCiooI=", "29-33:1;42-42:1;43-43:2;46-46:3;49-49:4;49-49:4.1;50-50:5;50-50:5.1;51-51:6;51-51:6.1;52-52:7;52-52:7.1;53-53:8;53-53:8.1;54-54:9;54-54:9.1", "", "", "", "57:39,58:9")]
// </GoSourcePositionMaps>

namespace go.ForeignPromotionAtRunTime;

using static go.ForeignPromotionAtRunTime.tail_package;
using ꓸꓸꓸnint = variadic<nint>;

[GoPackage("tail")]
public static partial class tail_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct gA {}
    internal partial struct gB {}
    internal partial struct own {}
    [GoBoxViews] public partial struct A {}
    public partial struct B {}
    public partial struct C {}
    public partial struct D {}
    public partial struct E {}
    public partial struct F {}
    public partial struct G {}
    public partial struct H {}
    public partial struct I {}
    [GoValueClone("G")] public partial struct J<T> {}
    public partial struct K {}
    public partial struct Q {}
    [GoBoxViews] public partial struct R {}
    public partial struct Run_type {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignPromotionAtRunTimeꓸtailꓸlib() => builtin.initPackage(typeof(go.ForeignPromotionAtRunTime.tail.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(tail_package.own)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tailᴛown;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class tailᴛown {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string arg(this own _Δp0, nint _Δp1, @string _Δp2, params ꓸꓸꓸnint ʗp) => tail_package.arg⁔(_Δp0, _Δp1, _Δp2, ʗp);
}
// </MethodForwarders>
