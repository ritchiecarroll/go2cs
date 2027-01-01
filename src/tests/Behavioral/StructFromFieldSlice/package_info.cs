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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(1, "f138b447e178fc2b")]
[assembly: go.golib.GoInlineArrayType("M")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cell))]
[assembly: GoFieldAccess(typeof(Grid))]
[assembly: GoFieldAccess(typeof(Hash))]
[assembly: GoFieldAccess(typeof(M))]
[assembly: GoFieldAccess(typeof(N))]
[assembly: GoFieldAccess(typeof(Pair<>))]
[assembly: GoFieldAccess(typeof(Ring))]
[assembly: GoFieldAccess(typeof(Row))]
[assembly: GoFieldAccess(typeof(T))]
[assembly: GoFieldAccess(typeof(W))]
[assembly: GoFieldAccess(typeof(go.StructFromFieldSlice.nodes_package.Node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABUwlIKCkICSkICSkICAkpCSkJKSgoKUkoKClJKCgpSSgpSCgoKCgpSCgoKCgoKUgoKCgpSCgoKCgpSSgoKmgg==", "28-28:1;29-29:2;30-30:3;31-31:4;32-32:5;33-37:6;38-42:7;43-47:8;48-51:9;52-58:10;59-66:11;67-72:12;73-79:13;80-84:14")]
[assembly: GoPositionMap("pointers.go", "pointers.cs", "AA8alJSUgICkkJSCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpSCgoKCpoKAkoKCuJSCgoKCgoKCgoKCgoKCgoKCgqaUkJSUgoKCgsKCgoKmgoKCgoKCgg==", "56-56:1", "", "", "", "64:46,65:9")]
[assembly: GoPositionMap("structs.go", "structs.cs", "ABYu7u4AChbIgqaCgoKmgpSCgoKClIKCgoKCgpSCgoKClIKCgoKClIKCgpSCgoKUgoKCgrSCgoKCgqSCgoKCgrSCgoKClIKClIKCgpSCgoKCgoKUgoKCgpSUgoKC", "57-61:1;66-70:1;71-78:2;79-84:3;85-91:4;92-96:5;97-101:6;102-107:7;108-114:8;115-121:9;122-127:10;128-131:11;132-136:12;137-144:13;145-152:14;153-157:15", "", "", "", "58:39,59:9")]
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
    [GoBoxViews] public partial struct Cell {}
    public partial struct D {}
    public partial struct Digest {}
    [GoBoxViews] [GoValueClone("cells")] public partial struct Grid {}
    [GoBoxViews] [GoValueClone("d")] public partial struct Hash {}
    [GoBoxViews] public partial struct M {}
    [GoBoxViews] [GoValueClone("d")] public partial struct N {}
    public partial struct P {}
    [GoBoxViews] [GoValueClone("both")] public partial struct Pair<T> {}
    [GoBoxViews] [GoValueClone("buf")] public partial struct Ring {}
    [GoBoxViews] [GoValueClone("rows")] public partial struct Row {}
    [GoBoxViews] [GoValueClone("arr")] public partial struct T {}
    [GoBoxViews] [GoValueClone("t")] public partial struct W {}
    // </TypeAccessibility>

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
[GoMethodHost(typeof(main_package.Grid)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛGrid;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛGrid {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Cell> Δslice(this ж<Grid> Ꮡg, nint lo, nint hi, nint max) => main_package.Δslice⁔(Ꮡg, lo, hi, max);
}
// </MethodForwarders>
