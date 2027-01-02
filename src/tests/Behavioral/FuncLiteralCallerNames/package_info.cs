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

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("rangeoverfunc.cs", 157, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAhKgpSCpoKUroKAkoCSgq6CgoCSgpSCgJKsgoCSrIKCgoCSgpSClKyCgoCSgJKClAACEJaCgAADEoKUgJKUgoKCgoKCgoI=", "55-55:1;56-56:2;66-70:1;67-67:1.1;72-72:2;80-80:1;88-96:1;89-93:1.1;90-90:1.1.1;104-109:1;105-105:1.1;106-106:1.2;122-122:1;134-134:1", "", "", "", "95:86,96:9")]
[assembly: GoPositionMap("rangeoverfunc.go", "rangeoverfunc.cs", "AAsWlpaWoPqAgKaClKK2gJKWgpSigLaAkpaClKKmooKAkpaClLKmgKSipoCksqaApKCSpoCkorKmgICAgpCmgKSAgICCgpCUgJLcgpaitoCkoraApJSitoCkgICAgpKUkqK2gJKClIKCgoKC", "35-35:1;43-43:1;46-46:2;59-59:1;70-70:1;76-76:2;82-82:3;84-84:4;88-88:5;95-96:6;99-99:7;101-103:8;105-105:9;120-120:1;126-126:2;134-134:3;136-138:4;140-146:5;145-145:5.1", "20=main.ring[...].Values;66=main.ring[...].Values;91=main.ring[...].Values", "", "", "55:102,56:13", "", "32-32:overMethod[...]-range1;43-43:deferredLiteral[...]-range1;54-54:methodValueAfter[...]-range1;67-67:overOthers[...]-range1;73-73:overOthers[...]-range2;79-79:overOthers[...]-range3;85-85:overOthers[...]-range4;91-96:overOthers[...]-range5;92-92:overOthers[...]-range6;117-117:overLocalTypeAndCalls[...]-range1;123-123:overLocalTypeAndCalls[...]-range2;131-131:overLocalTypeAndCalls[...]-range3;142-142:overLocalTypeAndCalls[...].func4-range1:overLocalTypeAndCalls[...].func4")]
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
    internal partial struct holder<T> {}
    [GoLocalName("pair", Number = 1)] [GoValueClone("a", "b")] internal partial struct overLocalTypeAndCalls_pair<T> {}
    [GoValueClone("v")] internal partial struct ring<T> {}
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
