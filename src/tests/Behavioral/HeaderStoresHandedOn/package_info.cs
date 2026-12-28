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
[assembly: GoFieldAccess(typeof(eface))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(sliceHeader))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("clauses.go", "clauses.cs", "AA0UgrKCgoKUgoKCgoKmgoKCgpSmkoKClIKmoqKmksaSxqKSppKQoqaSkMaitLaigrTooJKgpLKilIKkgqSWspKCopSCgrS4goKCgoKkgoKk", "17-32:1;19-26:1.1;20-24:1.1.1;34-41:2;43-47:3;48-51:4;52-55:5;56-60:6;61-65:7;62-62:7.1;66-69:8;67-67:8.1;70-75:9;76-83:10;84-84:11;85-85:12", "", "26=Invoke/1/1/7", "", "27:55,28:17", "", "63-63:clauses.func7-range1:clauses.func7")]
[assembly: GoPositionMap("generics.go", "generics.cs", "ABQolJDokJbCgoKmmIKCgoKCgoKCpoKCgoKUlICSgJKAkoCSgJKQgJKAkoCSgICSgJKAkoCSgJKQpLKCgoKCgoKClLKCgrKCgoKCsoKSgoKCgoKCgoKC", "40-57:1;44-51:1.1;45-49:1.1.1;58-58:2;59-59:3;60-60:4;61-61:5;62-62:6;63-63:7;64-64:8;65-65:9;66-66:10;67-67:11;68-68:12;69-69:13;70-70:14;71-71:15", "", "53=Invoke/1/1/7", "", "54:56,55:17")]
[assembly: GoPositionMap("main.go", "main.cs", "AA4e2IKCkpKCgoKmgoKmgJKAgJCigICigICygJKAkoCSgJKAgJKAkoCSgJKAkoKCpoKWgoKCkoKS", "20-32:1;23-30:1.1;24-28:1.1.1;34-34:2;35-35:3;36-36:4;37-37:5;38-38:6;39-39:7;40-40:8;41-41:9;42-42:10;43-43:11;44-44:12;45-45:13;46-46:14;47-50:15", "", "27=Invoke/1/1/7", "", "28:52,29:17")]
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
    internal partial interface pointerTo<T> {}
    internal partial struct eface {}
    internal partial struct msg {}
    internal partial struct node {}
    internal partial struct sliceHeader {}
    public partial struct Enum {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
