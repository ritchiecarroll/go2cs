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

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAw2lt6CgoKClKaClISCkKaQppCmkKaCkKaCkKaCkKaCkKiCkJKQppCSkJKwppY=", "38-45:1;52-52:1;55-55:2;58-58:3;61-61:4;65-65:5;69-69:6;73-73:7;77-77:8;82-82:9;83-83:10;86-86:11;87-87:12;88-88:13", "", "", "", "22:41,23:9")]
[assembly: GoPositionMap("slots.go", "slots.cs", "AA8egoKCgpSClKCAoqCAgKKgkKKggKKggKKggKSwgKSigJKmooKCpqKUpKaQlKKCppSCgqaigoKmgoKClJCSgJKAkoCSgJKAkoCSgJKQkpCSgJKAkoCSgJKAkoCSgJKApICSgJKAkoCSgJKAkoCSgJKQgKSAgJKAgJKAgICSgICAkoCAgJKAgJKAgJKAgJKCgpSogoKCgg==", "17-20:1;34-34:1;77-77:1;78-78:2;79-79:3;80-80:4;81-81:5;82-82:6;83-83:7;84-84:8;85-85:9;86-86:10;87-87:11;88-88:12;89-89:13;89-89:13.1;90-90:14;91-91:15;92-92:16;93-93:17;94-94:18;96-96:19;97-97:20;98-98:21;99-99:22;100-100:23;101-101:24;102-102:25;103-103:26;104-104:27;106-106:28;107-107:29;108-108:30;109-109:31;110-110:32;111-111:33;112-112:34;113-113:35;114-119:36;122-127:37", "", "", "", "18:39,19:9")]
// </GoSourcePositionMaps>

namespace go;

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
    internal partial struct box {}
    internal partial struct node {}
    internal partial struct pslice {}
    [GoValueClone("p")] internal partial struct slot<P> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
