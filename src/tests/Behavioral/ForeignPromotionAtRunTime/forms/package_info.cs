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
using static go.ForeignPromotionAtRunTime.forms_package;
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
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e50726f6d6f74696f6e417452756e54696d652f666f726d732f6c69622e547d", "Run_v")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b20466f726569676e50726f6d6f74696f6e417452756e54696d652f666f726d732e557d", "Run_vᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(A), "m", "U.T")]
[assembly: GoForeignPromotion(typeof(B), "m", "U.T")]
[assembly: GoForeignPromotion(typeof(D2), "m", "T")]
[assembly: GoForeignPromotion(typeof(Deep), "m", "U.T")]
[assembly: GoForeignPromotion(typeof(G<>), "m", "T")]
[assembly: GoForeignPromotion(typeof(U), "m", "T")]
[assembly: GoForeignPromotion(typeof(UP), "m", "T")]
[assembly: GoForeignPromotion(typeof(hid), "m", "Hid", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(libOwn), "m", "Own")]
[assembly: GoForeignPromotion(typeof(ownM), "m", "T")]
[assembly: GoForeignPromotion(typeof(tieDeep), "m", "Q")]
[assembly: GoForeignPromotion(typeof(twoPkgs), "m", "T")]
[assembly: GoForeignPromotion(typeof(viaMid), "m", "Deep.T")]
[assembly: GoForeignPromotion(typeof(viaMidPtr), "m", "Ptr.T")]
[assembly: GoImplement(typeof(G<>), typeof(go.ForeignPromotionAtRunTime.forms.lib_package.Exp))]
[assembly: GoImplement(typeof(G<>), typeof(go.ForeignPromotionAtRunTime.forms.lib_package.Exp), Pointer = true)]
[assembly: GoImplement<A, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<A, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<B, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<B, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<D2, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<D2, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<Deep, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<Deep, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<U, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<UP, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<UP, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<hid, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<hid, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<libOwn, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<libOwn, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<ownM, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<ownM, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<tieDeep, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<tieDeep, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<twoPkgs, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<twoPkgs, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<viaMid, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<viaMid, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
[assembly: GoImplement<viaMidPtr, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>(Pointer = true)]
[assembly: GoImplement<viaMidPtr, go.ForeignPromotionAtRunTime.forms.lib_package.Exp>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(U))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("forms.go", "forms.cs", "ABciADxIgoIACwiCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCiIKCgoKCgoKAkoKCgoCSgg==", "97-100:1;98-98:1.1;101-104:2;102-102:2.1", "", "134=Invoke/1/1/3;140=Invoke/1/1/3", "", "135:45,136:13,141:45,142:13")]
// </GoSourcePositionMaps>

namespace go.ForeignPromotionAtRunTime;

using static go.ForeignPromotionAtRunTime.forms_package;

[GoPackage("forms")]
public static partial class forms_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface mainM {}
    internal partial struct Run_v {}
    internal partial struct Run_vᴛ1 {}
    internal partial struct field {}
    internal partial struct hid {}
    internal partial struct libOwn {}
    internal partial struct ownM {}
    internal partial struct sameName {}
    internal partial struct server {}
    internal partial struct serverPtr {}
    internal partial struct tie {}
    internal partial struct tieDeep {}
    internal partial struct twoPkgs {}
    internal partial struct viaMid {}
    internal partial struct viaMidPtr {}
    public partial struct A {}
    public partial struct B {}
    public partial struct D {}
    public partial struct D2 {}
    public partial struct Deep {}
    [GoValueClone("ΔX")] public partial struct G<X> {}
    public partial struct Other {}
    [GoBoxViews] public partial struct U {}
    public partial struct UP {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignPromotionAtRunTimeꓸformsꓸlib() => builtin.initPackage(typeof(go.ForeignPromotionAtRunTime.forms.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignPromotionAtRunTimeꓸformsꓸmid() => builtin.initPackage(typeof(go.ForeignPromotionAtRunTime.forms.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignPromotionAtRunTimeꓸformsꓸother() => builtin.initPackage(typeof(go.ForeignPromotionAtRunTime.forms.other_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(forms_package.D2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class formsᴛD2;
[GoMethodHost(typeof(forms_package.ownM)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class formsᴛownM;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class formsᴛD2 {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Shown(this D2 recvᴛ) => forms_package.Shown⁔(recvᴛ);
}
partial class formsᴛownM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this ownM _) => forms_package.m⁔(_);
}
// </MethodForwarders>
