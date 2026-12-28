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
[assembly: GoImplement<fault, error>(Pointer = true)]
[assembly: GoImplement<node, error>(Pointer = true)]
[assembly: GoImplement<ring, shape>(Pointer = true)]
[assembly: GoImplement<sq, shape>(Pointer = true)]
[assembly: GoImplement<tri, shape>(Pointer = true)]
[assembly: GoImplement<tri, shape>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAoklIKCloKCgpaCgoKCgpaClIKCgqaCgqY=")]
[assembly: GoPositionMap("nilholders.go", "nilholders.cs", "AAoU2NgADh6UgpSkpKaCgoKClKSkpAAICIKCgoKCgoKUlIKCgoKCpoKCgoKClIKCgoKCgpSCgoKCgoKCgoKCgoKmgoKCgpS0toKCgoKCgoKAgqSAkoKCgoKCgg==", "125-125:1;131-131:2")]
[assembly: GoPositionMap("nilpointers.go", "nilpointers.cs", "AA0W2LjkgoKCgoKCgoKCgoKCgoKCgoKCgoKClLS0gpS0tIqCgoI=")]
[assembly: GoPositionMap("switchlabels.go", "switchlabels.cs", "AAgSgpSkpKaClKSkpoKUpKSmgpSkpMiilIKkpKSkpoKClKSUpoKUpKailKSkpqKUpKSmgqSkqIKUpKSkpoKUpKSkpoKUpKSmgpSkpqKClKSmgoKCpqaCgoKClIKyACQS6qK2goI=", "66-72:1;165-169:1;182-182:1;183-183:2;184-184:3;185-185:4;186-186:5;187-187:6;188-188:7;189-189:8;190-190:9;190-190:9.1;191-191:10;192-192:11;193-193:12;195-195:13;196-196:14", "", "222=labelTry/1/12/1,labelTry/2/12/2,labelTry/3/12/3,labelTry/4/12/4,labelTry/5/12/5,labelTry/6/12/6,labelTry/7/12/7,labelTry/8/12/8,labelTry/9/12/9,labelTry/10/12/10,labelTry/11/12/11,labelTry/12/12/12", "", "203:44,204:9")]
[assembly: GoPositionMap("typeparameters.go", "typeparameters.cs", "AAcSgqaClKSkpoKUpAAIEJCUopSkpKaClKSk+qKUpKaClKSmoKSClKSUpKaCgoKCgoKSkpKSkpKSkoKCgoKSkoKCkpKSkpKSkpKSkpKSgpKSkoKS", "76-76:1;125-125:1;126-126:2;127-127:3")]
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
    internal partial interface num<ΔT> {}
    internal partial interface shape {}
    internal partial struct drawing {}
    internal partial struct fault {}
    internal partial struct namedPair {}
    internal partial struct nilPointerHolders_sp {}
    [GoLocalName("pair")] internal partial struct nilPointers_pair {}
    internal partial struct node {}
    internal partial struct outer {}
    internal partial struct ring {}
    internal partial struct set<T, P> {}
    internal partial struct sq {}
    internal partial struct squarePointer {}
    internal partial struct tri {}
    internal partial struct valueFault {}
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
// </MethodHolders>
