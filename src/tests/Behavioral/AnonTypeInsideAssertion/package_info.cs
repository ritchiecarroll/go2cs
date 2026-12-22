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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "ask_typeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b496e20696e743b204f757420696e747d", "main_typeᴛ1_Cases")]
[assembly: GoDynamicTypeLift("7374727563747b4b20737472696e677d", "ask_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4c205b5d7374727563747b5120696e747d7d", "ask_typeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b4d20696e747d", "main_a")]
[assembly: GoDynamicTypeLift("7374727563747b4d20737472696e677d", "ask_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e7420226a736f6e3a5c226e5c22227d", "ask_typeᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e7436347d", "ask_typeᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "ask_type")]
[assembly: GoDynamicTypeLift("7374727563747b4e616d6520737472696e673b204361736573205b5d7374727563747b496e20696e743b204f757420696e747d7d", "MakeTable_R0")]
[assembly: GoDynamicTypeLift("7374727563747b5020696e747d", "main_typeᴛ2_Next")]
[assembly: GoDynamicTypeLift("7374727563747b5120696e747d", "ask_typeᴛ3_L")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<label, ask_typeᴛ4>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAoYoKSCggAiBoKClICCpICCpICCpICCpIKUgpSClIKUgpSCloCGpICCyIKUpMSkgqSkpJQAHQaC7AAYDIKogoKCgoKCgoKCgpaIgoiCiJaCgJKCloKCgoI=", "92-92:1;133-136:2;134-134:2.1", "", "220=Invoke/1/1/3", "", "221:46,222:13")]
[assembly: GoPositionMap("zmakers.go", "zmakers.cs", "6siUgoKClIKUgoKClKaCgoKClIKCgqaCppSCpoKClJSCqtjkgvyC/Iis", "40-40:1")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial struct ask_typeᴛ1 {}
    internal partial struct ask_typeᴛ2 {}
    internal partial struct ask_typeᴛ3 {}
    internal partial struct ask_typeᴛ3_L {}
    internal partial struct ask_typeᴛ5 {}
    internal partial struct ask_typeᴛ6 {}
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct label {}
    internal partial struct main_a {}
    internal partial struct main_type {}
    internal partial struct main_typeᴛ1 {}
    internal partial struct main_typeᴛ2 {}
    internal partial struct main_typeᴛ2_Next {}
    internal partial struct makeNode_type {}
    internal partial struct makeTable_type {}
    internal partial struct maker {}
    internal partial struct row {}
    public partial interface ask_typeᴛ4 {}
    public partial struct MakeTable_R0 {}
    public partial struct ask_type {}
    public partial struct main_typeᴛ1_Cases {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.maker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛmaker;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛmaker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any rows(this maker _) => main_package.rows⁔(_);
}
// </MethodForwarders>
