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

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("index.go", "index.cs", "AAcYoJaQlpCWwKbApqCWkJaigpTKgpSokJaigoCSgICSgJKAkoCSkJKAkoC2goKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKCgoKC", "54-54:1;55-55:2;56-56:3;57-57:4;58-58:5;59-59:6;60-60:7;61-61:8;66-66:1;67-67:2;68-68:3;69-69:4;70-70:5;71-71:6;72-72:7;73-73:8;74-74:9;75-75:10;76-76:11;77-77:12")]
[assembly: GoPositionMap("main.go", "main.cs", "ABQyoqbCgoKCgoKCpqKmsoKCgqaiprKmwpSmopSmoqaipqKmoqaipoKAkoKWgoKClIK4ooKAkoCSgJKAkoCSgJKAgJKAkoCSgJKAkoCSgLaigoCSgJKAkoC2woKAkoAAEhiipqKmouailKaigpQACAqUptKCpqaipoKCgoKCgpSCgpSCgpSCgpKkkpKClIKCgoKSkpKUgoKCgoKUgoKCgpSCgoKClIKCgoKUgpQ=", "91-91:1;97-100:1;108-108:1;109-109:2;110-110:3;111-111:4;112-112:5;113-113:6;114-114:7;115-115:8;116-116:9;117-117:10;118-118:11;119-119:12;120-120:13;125-125:1;126-126:2;127-127:3;128-128:4;133-133:1;134-134:2", "", "", "", "119:42,120:9,126:47,127:9")]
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
    internal partial struct box<E> {}
    internal partial struct bytes {}
    internal partial struct counts {}
    internal partial struct i64 {}
    internal partial struct names {}
    internal partial struct pair<S, E> {}
    internal partial struct small {}
    internal partial struct table<K, V> {}
    internal partial struct text {}
    internal partial struct triple {}
    internal partial struct u32 {}
    internal partial struct u64 {}
    internal partial struct unnamed_x<E> {}
    internal partial struct uptr {}
    internal partial struct word {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
