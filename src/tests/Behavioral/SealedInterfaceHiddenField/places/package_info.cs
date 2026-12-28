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
using lib = go.SealedInterfaceHiddenField.places.lib_package;
// </ImportedTypeAliases>

using go;
using static go.SealedInterfaceHiddenField.places_package;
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
[assembly: GoForeignPromotion(typeof(G), "n", "Of", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(G), "put", "Of", PointerReceiver = true, Signature = new[] { "void", "E" })]
[assembly: GoForeignPromotion(typeof(G), "v", "Of", Signature = new[] { "E" })]
[assembly: GoForeignPromotion(typeof(U), "m", "Wrap", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(W), "m", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(X), "m", "Wrap", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceHiddenField.places.lib_package.Of<>), "put", PointerReceiver = true, Signature = new[] { "void", "E" })]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceHiddenField.places.lib_package.Of<>), "v", Signature = new[] { "E" })]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.places.lib_package.Of<>), typeof(go.SealedInterfaceHiddenField.places.lib_package.Putter<>), Pointer = true)]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.places.lib_package.Of<>), typeof(go.SealedInterfaceHiddenField.places.lib_package.Putter<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.places.lib_package.Of<>), typeof(go.SealedInterfaceHiddenField.places.lib_package.Valuer<>))]
[assembly: GoImplement<G, go.SealedInterfaceHiddenField.places.lib_package.Counter>(Pointer = true)]
[assembly: GoImplement<G, go.SealedInterfaceHiddenField.places.lib_package.Putter<nint>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<G, go.SealedInterfaceHiddenField.places.lib_package.Putter<nint>>(Pointer = true)]
[assembly: GoImplement<G, go.SealedInterfaceHiddenField.places.lib_package.Valuer<nint>>]
[assembly: GoImplement<U, J>(Pointer = true)]
[assembly: GoImplement<U, J>]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.places.lib_package.I>(ConstraintProxy = true)]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.places.lib_package.I>(Pointer = true)]
[assembly: GoImplement<W, go.SealedInterfaceHiddenField.places.lib_package.I>(Pointer = true)]
[assembly: GoImplement<W, go.SealedInterfaceHiddenField.places.lib_package.I>]
[assembly: GoImplement<X, go.SealedInterfaceHiddenField.places.lib_package.I>(Pointer = true)]
[assembly: GoImplement<X, go.SealedInterfaceHiddenField.places.lib_package.I>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(G))]
[assembly: GoFieldAccess(typeof(go.SealedInterfaceHiddenField.places.lib_package.Of<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("places.go", "places.cs", "ABAYABUOgoKCkoCygrKClAAIEoKCgoKCgoKCgoKCgoKSgrKigoKUtJS0goKCgoK0goKCgoKCgoKCgoKCgoKCgoKSgJKCgoKAkoKCgg==", "48-48:1;89-92:2;90-90:2.1;93-96:3;94-94:3.1", "", "129=Invoke/1/1/3;136=Invoke/1/1/3", "", "131:45,132:13,137:45,138:13")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceHiddenField;

using static go.SealedInterfaceHiddenField.places_package;
using lib = go.SealedInterfaceHiddenField.places.lib_package;

[GoPackage("places")]
public static partial class places_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface J {}
    [GoBoxViews] public partial struct G {}
    public partial struct H {}
    public partial struct U {}
    public partial struct W {}
    public partial struct X {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceHiddenFieldꓸplacesꓸlib() => builtin.initPackage(typeof(go.SealedInterfaceHiddenField.places.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    [GoInit] internal static void initᴛᴛж_go_SealedInterfaceHiddenField_places_lib_package_Of_nint_go_SealedInterfaceHiddenField_places_lib_package_Putter_nint_() => global::go.AdapterRegistry.Register(typeof(ж<go.SealedInterfaceHiddenField.places.lib_package.Of<nint>>), typeof(go.SealedInterfaceHiddenField.places.lib_package.Putter<nint>), static value => new lib_OfжPutter<nint>(((ж<go.SealedInterfaceHiddenField.places.lib_package.Of<nint>>)value)));
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(places_package.U)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class placesᴛU;
[GoMethodHost(typeof(places_package.W)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class placesᴛW;
[GoMethodHost(typeof(places_package.X)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class placesᴛX;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class placesᴛU {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this U recvᴛ) => places_package.Name⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this U _) => places_package.m⁔(_);
}
partial class placesᴛW {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this W recvᴛ) => places_package.Name⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceHiddenField.places.lib_package.I))] [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static @string m(this W recvᴛ) => places_package.m⁔(recvᴛ);
}
partial class placesᴛX {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this X recvᴛ) => places_package.Name⁔(recvᴛ);
}
// </MethodForwarders>
