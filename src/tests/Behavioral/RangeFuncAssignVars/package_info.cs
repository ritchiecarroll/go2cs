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
[assembly: GoFieldAccess(typeof(assigned))]
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(grid))]
[assembly: GoFieldAccess(typeof(wrap<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("goeson.go", "goeson.cs", "AAwYgoKCpoKCyoCApIKAkoKClIKAkoKUgICkgoKCgoKCgICAgIKSlIKCgICAgoKSlIKCgICAgICCkpSCgoCAgICCgpKUgpKAgJCAgpKUgpKAgJCQgpKUgpKAgJCAgpKUgoKCgICQgIKSlIKAgICAgpCClIKCgIKAgICAgIKAgJKAgJKmgoKAgICAgpKUgoKCgJKCgICAgIKAgICAgoCSgICAkpCCgoKCgICAgICCgJKAgICSlIKCgICAgIKSlIKCgoCAgICCkpSCgoKAgICAgoKClJCU", "28-28:1;34-34:1;45-49:1;46-48:1.1;51-56:2;52-55:2.1;58-62:3;59-61:3.1;64-69:4;65-68:4.1;71-75:5;72-74:5.1;77-81:6;78-80:6.1;83-87:7;84-86:7.1;89-94:8;91-93:8.1;95-99:9;96-97:9.1;101-108:10;102-107:10.1;103-105:10.1.1;110-114:11;111-113:11.1;116-125:12;118-118:12.1;120-124:12.2;121-123:12.2.1;127-132:13;128-130:13.1;134-138:14;135-137:14.1;141-145:15;142-144:15.1;148-155:16;149-154:16.1", "", "167=Invoke/1/1/5", "", "32:44,33:9,40:43,41:9,200:64,201:13")]
[assembly: GoPositionMap("main.go", "main.cs", "AAoSgpSCgICAgIKQgoCAgICAgpCCpoKCspSClIKCwpSylLKUgpSCgoKylAAHEJSCgoKCgoKCgrKUwpTClLKUgoKUopCylIKUgoKCgoKClII=", "13-14:1;15-16:2;83-83:1", "", "", "41:21,53:21,59:21,65:21,101:21,108:21,115:21,121:21,136:21", "", "", "23-23:deferring-range1;31-31:deferring2-range1;34-34:deferring2-range2;37-37:deferring2-range3;46-46:blocking-range1;67-67:elements-range1;70-70:elements-range2;73-73:elements-range3;76-76:elements-range4;84-84:pointer-range1")]
[assembly: GoPositionMap("valuecopies.go", "valuecopies.cs", "ABougoKCgpS4goKClLiCgLaC0oKClJSC0pCkgpSCgrKCgoKUgqaCgtKAkoKUgpSC8oKQkoKClJSCgoKCwoKCgpSCwpSCgpSiwoKClMKCgpSWgoKCtIKUgrSClIK0gpSCgrSUgrSmgoKCgoKCgoCSgJKAkoI=", "43-43:1;56-56:1;76-76:1;86-86:1;164-164:1;165-165:2;166-166:3", "", "", "59:21,141:21,152:21,166:21,175:21", "73:49,74:13,103:49,104:13,123:44,124:13", "", "48-50:written-range1;56-56:readLater-range1;64-67:blocks-range1;76-78:addressed-range1;85-89:both-range1;98-101:assignedValue-range1;105-105:assignedValue-range2;113-115:genericCopy[...]-range1;118-120:genericCopy[...]-range2")]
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
    internal partial struct assigned {}
    [GoValueClone("pair")] internal partial struct cell {}
    [GoValueClone("a")] internal partial struct grid {}
    internal partial struct pairs {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct wrap<E> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    // </ImportInitializers>
}
