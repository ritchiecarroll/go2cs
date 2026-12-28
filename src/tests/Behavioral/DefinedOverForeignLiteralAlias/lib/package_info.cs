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
using static go.DefinedOverForeignLiteralAlias.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920696e747d", "S5ᴛ1_V")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e743b204220696e743b2043205b5d446566696e65644f766572466f726569676e4c69746572616c416c6961732f6661722e5420226a736f6e3a5c22632c6f6d6974656d7074795c2220786d6c3a5c22785c22223b2044206d61705b737472696e675d2a446566696e65644f766572466f726569676e4c69746572616c416c6961732f6661722e543b2045206572726f7220226a736f6e3a5c222d5c22227d", "S1ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b446566696e65644f766572466f726569676e4c69746572616c416c6961732f6661722e506169725b696e742c20737472696e675d3b204620446566696e65644f766572466f726569676e4c69746572616c416c6961732f6c69622e46323b2044752074696d652e4475726174696f6e3b2047205b345d627974657d", "S4ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b446566696e65644f766572466f726569676e4c69746572616c416c6961732f6661722e506169725b696e742c737472696e675d3b20462066756e6328737472696e672c202e2e2e446566696e65644f766572466f726569676e4c69746572616c416c6961732f6661722e542920737472696e673b2044752074696d652e4475726174696f6e3b2047205b345d75696e74387d", "S4ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b446566696e65644f766572466f726569676e4c69746572616c416c6961732f6c69622e426173653b202a446566696e65644f766572466f726569676e4c69746572616c416c6961732f6661722e543b20696f2e5772697465723b204e20696e747d", "S2ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b5820696e743b205920696e747d3b20417272205b335d7374727563747b5a20737472696e677d3b2050202a7374727563747b5120696e747d3b20466e2066756e63287374727563747b5720696e747d2920696e747d", "S3ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4e657874202a446566696e65644f766572466f726569676e4c69746572616c416c6961732f6c69622e4e6f64657d", "Selfᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5120696e747d", "S3ᴛ1_P")]
[assembly: GoDynamicTypeLift("7374727563747b5620696e746572666163657b476574282920696e747d3b20696f2e5772697465727d", "S5ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5720696e747d", "S3ᴛ1_Fn")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205920696e747d", "S3ᴛ1_In")]
[assembly: GoDynamicTypeLift("7374727563747b5a20737472696e677d", "S3ᴛ1_Arr")]
[assembly: GoTypeAlias("F0", "System.Action")]
[assembly: GoTypeAlias("F1", "System.Func<go.DefinedOverForeignLiteralAlias.far_package.T, go.ж<go.DefinedOverForeignLiteralAlias.far_package.T>, (nint sum, go.error err)>")]
[assembly: GoTypeAlias("F2", "go.Funcꓸꓸꓸ<go.@string, go.DefinedOverForeignLiteralAlias.far_package.T, go.@string>")]
[assembly: GoTypeAlias("F3", "System.Func<System.Func<nint, go.@string>, go.map<go.@string, go.slice<go.DefinedOverForeignLiteralAlias.far_package.Pair<nint, go.@string>>>, go.array<nint>>")]
[assembly: GoTypeAlias("F4", "System.Func<go.io_package.Reader, go.time_package.Duration, (go.channel/*<-*/<nint>, go./*<-*/channel<go.DefinedOverForeignLiteralAlias.far_package.I>)>")]
[assembly: GoTypeAlias("F5", "System.Func<go.unsafe_package.Pointer, object, byte, int, go.uintptr>")]
[assembly: GoTypeAlias("F6", "System.Func<nint, nint, go.@string, (nint x, nint y)>")]
[assembly: GoTypeAlias("F7", "System.Func<go.DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1_V, nint, object>")]
[assembly: GoTypeAlias("S0", "go.EmptyStruct")]
[assembly: GoTypeAlias("S1", "go.DefinedOverForeignLiteralAlias.lib_package.S1ᴛ1")]
[assembly: GoTypeAlias("S2", "go.DefinedOverForeignLiteralAlias.lib_package.S2ᴛ1")]
[assembly: GoTypeAlias("S3", "go.DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1")]
[assembly: GoTypeAlias("S4", "go.DefinedOverForeignLiteralAlias.lib_package.S4ᴛ1")]
[assembly: GoTypeAlias("S5", "go.DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1")]
[assembly: GoTypeAlias("Self", "go.DefinedOverForeignLiteralAlias.lib_package.Selfᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<S2ᴛ1, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<S5ᴛ1, io_package.Writer>(Promoted = true)]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AB4aggBAaoCAooKSoKQ=")]
// </GoSourcePositionMaps>

namespace go.DefinedOverForeignLiteralAlias;

using static go.DefinedOverForeignLiteralAlias.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface S5ᴛ1_V {}
    public partial struct Base {}
    public partial struct Node {}
    public partial struct S1ᴛ1 {}
    public partial struct S2ᴛ1 {}
    [GoValueClone("Arr")] public partial struct S3ᴛ1 {}
    public partial struct S3ᴛ1_Arr {}
    public partial struct S3ᴛ1_Fn {}
    public partial struct S3ᴛ1_In {}
    public partial struct S3ᴛ1_P {}
    [GoValueClone("G")] public partial struct S4ᴛ1 {}
    public partial struct S5ᴛ1 {}
    public partial struct Selfᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Base)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBase;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBase {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Hello(this Base b) => lib_package.Hello⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Inc(this ref Base b) => lib_package.Inc⁔(ref b);
}
// </MethodForwarders>
