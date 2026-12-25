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
[assembly: GoDynamicTypeLift("7374727563747b4820676f3263732f5265666c656374417272617944696d7343617272696572732e686f6c6c6f777d", "main_a")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(G<>), typeof(I))]
[assembly: GoImplement<Arr4, I>(Pointer = true)]
[assembly: GoImplement<Arr4, I>]
[assembly: GoImplement<G<nint>, I>]
[assembly: GoImplement<SA, I>(Pointer = true)]
[assembly: GoImplement<SA, I>]
[assembly: GoImplement<SP, I>(Pointer = true)]
[assembly: GoImplement<SP, I>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABEsoMig6KDoAAcQgoKCpoKUguaCgoKCgoKCgoKGgoKClIKCkoKCgoKCgoKUgqKCgoKCgoKCgoKkgoKSkoKClIKCgoKCkpKCgpKCgoKCkoKUkoKCpIKCkpaCgpSCgoKCgpSC3KKC", "43-47:1;57-57:1;58-58:2;59-59:3;60-60:4;61-61:5;62-62:6;63-63:7;64-66:8;67-71:9;72-72:10;74-74:11;76-76:12;78-78:13;80-80:14;82-82:15;86-86:16;88-88:17;90-90:18;92-92:19;93-93:20;95-95:21;99-99:22;100-100:23;101-101:24;102-102:25;103-103:26;110-110:27;111-111:28;114-114:29;116-116:30;119-122:31;123-123:32;125-125:33;126-126:34;130-130:35;131-133:36;134-137:37;138-138:38;139-139:39;140-140:40;141-144:41;145-145:42;146-146:43", "", "", "", "55:40,56:9")]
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
    internal partial struct holder {}
    internal partial struct hollow {}
    internal partial struct inner {}
    internal partial struct main_a {}
    internal partial struct quad {}
    public partial interface I {}
    public partial struct Arr4 {}
    public partial struct G<T> {}
    public partial struct P {}
    [GoValueClone("a")] public partial struct SA {}
    public partial struct SP {}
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
