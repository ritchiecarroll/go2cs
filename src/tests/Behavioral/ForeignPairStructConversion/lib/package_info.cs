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
using static go.ForeignPairStructConversion.lib_package;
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
[assembly: GoDynamicTypeLift("7374727563747b4120696e743b204220696e747d", "Holder_In")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "Table_In")]
[assembly: GoDynamicTypeLift("7374727563747b4220737472696e677d", "Table_Make")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b4120696e747d3b204d616b652066756e6328696e7429207374727563747b4220737472696e677d3b204d6170206d61705b737472696e675d7374727563747b4120696e747d3b20507472202a7374727563747b4120696e747d3b204c697374205b5d7374727563747b4120696e747d3b20417272205b325d7374727563747b4120696e747d3b204e20696e747d", "Rowsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b4120696e747d3b204e205b325d696e747d", "Pairsᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAgO3gAMGA==")]
[assembly: GoPositionMap("nested.go", "nested.cs", "AC84goKCgoKCggAaJg==", "30-30:1")]
// </GoSourcePositionMaps>

namespace go.ForeignPairStructConversion;

using static go.ForeignPairStructConversion.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("Value")] public partial struct Defined {}
    public partial struct Holder {}
    public partial struct Holder_In {}
    public partial struct Note {}
    [GoValueClone("N")] public partial struct Pair {}
    [GoValueClone("N")] public partial struct Pairsᴛ1 {}
    public partial struct Pitch {}
    [GoValueClone("Arr")] public partial struct Record {}
    public partial struct Rest {}
    [GoValueClone("Arr")] public partial struct Rowsᴛ1 {}
    [GoValueClone("N")] public partial struct Signals {}
    [GoValueClone("Arr")] public partial struct Table {}
    public partial struct Table_In {}
    public partial struct Table_Make {}
    public partial struct Twin {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Pitch)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPitch;
[GoMethodHost(typeof(lib_package.Twin)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTwin;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛPitch {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Double(this Pitch p) => lib_package.Double⁔(p);
}
partial class libᴛTwin {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Half(this Twin t) => lib_package.Half⁔(t);
}
// </MethodForwarders>
