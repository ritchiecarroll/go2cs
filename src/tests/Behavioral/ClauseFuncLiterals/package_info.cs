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
[assembly: GoImplement<E, error>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 247, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("loops.go", "loops.cs", "AAoSgpSUlIKAsKLIgoKAsKKAgLSCuIKAsICyyIKiuIKAsKKCgsiCgoKUpoKAoKLIgoKAwKKCgrSCtIK4goKAsICygLCAspTEtAAICoKAsKLKgoKAgJKAsKKkgrqCgoCAkoKCgpSClICgxIKAoKKCtoKAoKKkgoCgoqSCgMCigrSCgKCAgLKCpKSCgoCgooCgooKUgvimgoKCgoKCgoKCgoKC", "17-17:1;24-24:1;25-25:2;33-33:1;45-45:1;54-54:1;61-61:1;68-68:1;73-73:2;83-83:1;83-83:2;84-84:3;84-84:4;97-97:1;105-105:1;106-106:2;117-117:1;118-125:2;126-126:3;129-129:4;135-135:5;139-139:6;140-140:7;143-143:8;148-148:9;148-148:9.1;152-152:10;156-156:11;157-157:12", "39=main.T.val")]
[assembly: GoPositionMap("main.go", "main.cs", "AA4WlJSCgoCApMiCgoCAgICApNiCgoCAgLTYgoKAgIC02IKCgICk2IKCgICAtOiCgpKAktiCgoCAgJKkgICAkqSAgJK4goKAgJCAgICAkpSmgoKAgJK4goKCgoCypJKAsqSCgqKAgJLIgoKCgICSgoKAgJKCgICSgoCAkoKAgJKCgoCAkoKCgqCQgJKCgpCA5sSkkICktLSQgKS0gJCAtLTogoKCgoKCgoKCgoKCgg==", "17-17:1;25-25:1;33-33:1;41-41:1;49-49:1;57-57:1;66-66:1;73-73:1;76-76:2;79-79:3;86-86:1;86-86:2;86-86:3;94-94:1;103-103:1;107-107:2;113-113:3;121-121:1;124-124:2;126-126:3;128-128:4;130-130:5;132-134:6;133-133:6.1;137-137:7;137-137:8;140-140:9;147-147:10;153-153:11;157-157:12", "", "237=Invoke/1/1/2", "238:21")]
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
    public partial struct C {}
    public partial struct E {}
    public partial struct T {}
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
