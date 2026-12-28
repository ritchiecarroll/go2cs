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
[assembly: GoTypeAlias("AttrNode", "go.main_package.Node")]
[assembly: GoTypeAlias("Chain", "go.main_package.Node")]
[assembly: GoTypeAlias("ListAlias", "go.main_package.List")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<beside, namer>(Pointer = true)]
[assembly: GoImplement<beside, namer>]
[assembly: GoImplement<besideOver, namer>(Pointer = true)]
[assembly: GoImplement<besideOver, namer>]
[assembly: GoImplement<byAlias, namer>(Pointer = true)]
[assembly: GoImplement<byAlias, namer>]
[assembly: GoImplement<byBox, namer>(Pointer = true)]
[assembly: GoImplement<byBoxOf, namer>(Pointer = true)]
[assembly: GoImplement<byBoxPtr, namer>(Pointer = true)]
[assembly: GoImplement<byBoxPtr, namer>]
[assembly: GoImplement<byChain, namer>(Pointer = true)]
[assembly: GoImplement<byChain, namer>]
[assembly: GoImplement<byDirect, namer>(Pointer = true)]
[assembly: GoImplement<byDirectPtr, namer>(Pointer = true)]
[assembly: GoImplement<byDirectPtr, namer>]
[assembly: GoImplement<byName, namer>(Pointer = true)]
[assembly: GoImplement<byName, namer>]
[assembly: GoImplement<byPointer, namer>(Pointer = true)]
[assembly: GoImplement<byPointer, namer>]
[assembly: GoImplement<direct, named>(Pointer = true)]
[assembly: GoImplement<generic<bool>, namer>(Pointer = true)]
[assembly: GoImplement<generic<bool>, namer>]
[assembly: GoImplement<keepByAlias, keeper>(Pointer = true)]
[assembly: GoImplement<keepByAlias, keeper>]
[assembly: GoImplement<keepByName, keeper>]
[assembly: GoImplement<keepByValue, keeper>(Pointer = true)]
[assembly: GoImplement<over, named>(Pointer = true)]
[assembly: GoImplement<said, named>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(AttrNode))]
[assembly: GoFieldAccess(typeof(directAlias))]
[assembly: GoFieldAccess(typeof(inn))]
[assembly: GoFieldAccess(typeof(keepByValue))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("embeds.go", "embeds.cs", "ABokgt6CAAoSooKC6oIAQ0KCgoKClIKU5oKC8oKCgoKCgoKUgoKCgpTygoKCgoKUgoKCgoKUAAgQoICAAA8QgoKCgoKCgoKCgoKC")]
[assembly: GoPositionMap("main.go", "main.cs", "ABZKooKUqKKClKiWooKUppSWlqCmlpaCgqiigpSolpaUooKUqKKCgqaoooKUpoKCgqaC7oKCgKKAooCSgJKAgJKAgICSgICAkoCAgJKAgKKAkoCSgJKAkoCSgICSgJKAkoC2goKElIKCgpQAAhCCgqiWlg==", "74-74:1;111-115:1;128-132:1;143-143:1;144-144:2;145-145:3;146-146:4;147-147:5;148-148:6;149-149:7;150-150:8;151-151:9;152-152:10;153-153:11;154-154:12;155-155:13;156-156:14;157-157:15;158-158:16;159-159:17;160-160:18;188-188:1;191-191:1;194-194:1", "", "", "", "100:52,101:9,118:39,119:9")]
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
    internal partial interface keeper {}
    internal partial interface labeler {}
    internal partial interface named {}
    internal partial interface namer {}
    internal partial struct beside {}
    internal partial struct besideOver {}
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct byAlias {}
    internal partial struct byBox {}
    internal partial struct byBoxOf {}
    internal partial struct byBoxPtr {}
    internal partial struct byChain {}
    internal partial struct byDirect {}
    internal partial struct byDirectPtr {}
    internal partial struct byName {}
    internal partial struct byPointer {}
    internal partial struct deep {}
    [GoBoxViews] internal partial struct direct {}
    internal partial struct empty {}
    internal partial struct generic<T> {}
    internal partial struct holder {}
    internal partial struct inn {}
    internal partial struct keepByAlias {}
    internal partial struct keepByName {}
    [GoBoxViews] internal partial struct keepByValue {}
    internal partial struct over {}
    internal partial struct said {}
    public partial struct List {}
    [GoBoxViews] public partial struct Node {}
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
