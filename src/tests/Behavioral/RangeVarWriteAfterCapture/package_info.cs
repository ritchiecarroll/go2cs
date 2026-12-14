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
[assembly: GoFieldAccess(typeof(T))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 140, 9, 0)]
[assembly: GoBoundedGoroutine("main.cs", 265, 5, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABEelIKCsoKUpoKCsoKUpoKCsoKUpoKCsoKUpoKCsoKUpoKCooKUpoKCgrKClIKCpoKCkoKUpoKygJKUgpSCgrKCgoKigoKUgoKUpoKCsoCSgpSmgoKAgICAgoKCkIKmgoKCgoKCsoKUqIKCooKkpoKCooKkqIKCsoKkpoKCsqSqgoKCsoKmpoKCgoKCgrKClIKCpoKCgrKAkoKmpoKCsoCSlIKCrIKCgoKCooKkooKksoKkgoKUqpSCgpKCpKaCgpKCpKaCgpKAkqSCggAKFIKCkoKCpKaCgpKCpKaCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKC", "20-20:1;29-29:1;38-38:1;47-47:1;56-56:1;65-65:1;76-76:1;86-86:1;94-94:1;106-110:1;121-121:1;122-122:2;130-133:1;131-131:1.1;144-144:1;154-154:1;163-163:1;174-174:1;182-182:1;191-196:1;193-193:1.1;204-210:1;207-207:1.1;217-223:1;219-219:1.1;221-221:1.2;228-234:1;230-230:1.1;245-261:1;247-247:1.1;251-251:1.2;256-256:1.3;259-259:1.4;272-272:1;281-281:1;288-294:1;290-290:1.1;308-308:1;318-318:1", "", "249=Invoke/1/1/5;281=Invoke/1/1/6;297=Invoke/1/1/6;316=Invoke/1/1/16;371=Invoke/1/1/6", "", "121:48,122:13,302:63,303:17,374:63,375:17")]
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
    internal partial struct counterPair {}
    internal partial struct nested {}
    public partial struct Counter {}
    [GoBoxViews] public partial struct T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
