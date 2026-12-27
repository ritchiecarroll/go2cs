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
using static go.UnnamedTypeHomes.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f73652829206572726f727d", "Values_closer")]
[assembly: GoDynamicTypeLift("7374727563747b2a73796e632f61746f6d69632e496e7433327d", "Values_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b41205b325d696e747d", "Values_typeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "FaceR0")]
[assembly: GoDynamicTypeLift("7374727563747b427920696e747d", "Add_by")]
[assembly: GoDynamicTypeLift("7374727563747b462066756e6328696e7429206572726f727d", "Values_typeᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b462066756e63286e20696e7429206572726f727d", "Values_typeᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b59205b5d627974657d7d", "Values_nested")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b59205b5d75696e74387d7d", "Values_nested")]
[assembly: GoDynamicTypeLift("7374727563747b4e756d203d20696e747d", "Values_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5220696f2e5265616465727d", "Values_typeᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b556e6e616d656454797065486f6d65732f6c69622e4e756d7d", "Values_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b556e6e616d656454797065486f6d65732f6c69622e506f696e747d", "Values_type")]
[assembly: GoDynamicTypeLift("7374727563747b5820616e797d", "Values_typeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e7420226a736f6e3a5c22785c22227d", "Values_tagged")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "Values_x")]
[assembly: GoDynamicTypeLift("7374727563747b59205b5d627974657d", "Values_nested_In")]
[assembly: GoDynamicTypeLift("7374727563747b59205b5d75696e74387d", "Values_nested_In")]
[assembly: GoTypeAlias("Num", "nint")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<P, Face>(Pointer = true)]
[assembly: GoImplement<P, Face>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AB8o1gA0BIKChoKCgpCSABcSgqjU", "33-33:1")]
// </GoSourcePositionMaps>

namespace go.UnnamedTypeHomes;

using static go.UnnamedTypeHomes.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("V")] internal partial struct Of_type<T> {}
    [GoLocalName("Local")] internal partial struct Unshared_Local {}
    internal partial struct Unshared_type {}
    internal partial struct Unshared_typeᴛ1 {}
    internal partial struct Unshared_typeᴛ2 {}
    internal partial struct hidden {}
    public partial interface Face {}
    public partial interface Values_closer {}
    public partial struct Add_by {}
    public partial struct FaceR0 {}
    public partial struct P {}
    public partial struct Point {}
    public partial struct Values_nested {}
    public partial struct Values_nested_In {}
    public partial struct Values_tagged {}
    public partial struct Values_type {}
    public partial struct Values_typeᴛ1 {}
    public partial struct Values_typeᴛ2 {}
    [GoValueClone("A")] public partial struct Values_typeᴛ3 {}
    public partial struct Values_typeᴛ4 {}
    public partial struct Values_typeᴛ5 {}
    public partial struct Values_typeᴛ6 {}
    public partial struct Values_x {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.P)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛP;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static FaceR0 Get(this P p) => lib_package.Get⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Add(this P p, Add_by by) => lib_package.Add⁔(p, by);
}
// </MethodForwarders>
