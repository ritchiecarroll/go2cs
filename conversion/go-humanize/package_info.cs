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
using static go.github.com.dustin.go_humanize.humanize_package;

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
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/big.go", "big.cs", "AAcQsoKCgoKCgqaqsoKCgoKU")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/bigbytes.go", "bigbytes.cs", "AAoWhoSEhISEhISEhISYhoSEhISEhISEhISWACxclIKClIKCgoKCpgACEoKCAAIQgoIAAhSCgoKCgpSClKaCgqaCgoKmgoKCgoKCpg==")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/bytes.go", "bytes.cs", "ABxGABw8gqaCgoKClKaCgpSCgp6CgoKagqaCggACEIKCAAIWgoIAAhCCggACGIKCAAIUgoKCgoKUgpSmgoKmgoKmgoqCgoKUpoKClKY=")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/comma.go", "comma.cs", "AAsehIKogpaCgqaCgoKUgpSCgoKCgoKCgpS4goKUroKClIKUgqaCgoKmlIKCgoKClIKClJSCgpQAAhKCgoKmgoKAgqSqgoKCgoKmgoKCgpSCgoKClLS0lIKsgoKsgoI=")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/commaf.go", "commaf.cs", "AAkcooKClKaCgoKmlIKCgoKClIKClJSCgpQ=")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/ftoa.go", "ftoa.cs", "AAcQgoKUgoKCgpSClJSmgoKClIKClJSogqqC")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/number.go", "number.cs", "AAciAAsaAAxIqoKUgpSCqIKCgoKUgpiCloKCgrgAABKCgpSCAAISgoKUggACEoKCzIKCgoKClIKolpaCgoK6gqiEgqaqgg==")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/ordinals.go", "ordinals.cs", "AAYQgoKUgsaCxoLG")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/si.go", "si.cs", "AAkUABgwvIKCgoKUgqasuoKCgpSClMqCgoKUgpSUAAIUgoKUgoIAARCCgoKmmIKCppSCAAIWgoIAAhCCgqaegoKClIKUgg==")]
[assembly: GoPositionMap("github.com/dustin/go-humanize@v1.1.0/times.go", "times.cs", "ABAuggAIMAATNoIAAhKigpSCgqaogpSCgoKCgpS0tJSmgoiU", "94-96:1")]
// </GoSourcePositionMaps>

namespace go.github.com.dustin.go_humanize;

[GoPackage("humanize", ImportPath = "github.com/dustin/go-humanize")]
public static partial class humanize_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct RelTimeMagnitude {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(go.math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    // </ImportInitializers>
}
