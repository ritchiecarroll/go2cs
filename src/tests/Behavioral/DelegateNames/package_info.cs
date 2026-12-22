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
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f6e65282920737472696e677d", "more_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Pipe<>), typeof(transformer<>))]
[assembly: GoImplement<@base, Invoker>]
[assembly: GoImplement<Handler, Invoker>(Pointer = true)]
[assembly: GoImplement<Handler, Invoker>]
[assembly: GoImplement<Handler, go.DelegateNames.lib_package.Invoker>]
[assembly: GoImplement<Middle, Invoker>(Pointer = true)]
[assembly: GoImplement<Middle, Invoker>]
[assembly: GoImplement<Pipe<nint>, transformer<nint>>]
[assembly: GoImplement<boxed, Invoker>(Pointer = true)]
[assembly: GoImplement<boxed, Invoker>]
[assembly: GoImplement<deep, Invoker>]
[assembly: GoImplement<foreign, Invoker>]
[assembly: GoImplement<go.DelegateNames.lib_package.Boxed, Invoker>(Pointer = true)]
[assembly: GoImplement<go.DelegateNames.lib_package.Boxed, Invoker>]
[assembly: GoImplement<go.DelegateNames.lib_package.Handler, Invoker>(Pointer = true)]
[assembly: GoImplement<go.DelegateNames.lib_package.Handler, Invoker>]
[assembly: GoImplement<go.DelegateNames.lib_package.Middle, Invoker>(Pointer = true)]
[assembly: GoImplement<go.DelegateNames.lib_package.Middle, Invoker>]
[assembly: GoImplement<mixed, Invoker>(Pointer = true)]
[assembly: GoImplement<mixed, Invoker>]
[assembly: GoImplement<named, invoker>]
[assembly: GoImplement<nearer, Invoker>]
[assembly: GoImplement<renamed, Invoker>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA0aAAwWgoKCpoLKkqCigoKCgoKCgoKCgoKUoOSCgoLCgoKCooKClIKCgoKCgrKEkKKAkoKCgJKUgoKUooKClIKCgoKCgoKUgoKC", "25-29:1;36-36:1;51-51:1;54-54:1;74-74:2;74-74:3;75-75:4;76-79:5;78-78:5.1;81-81:6;90-90:7", "56=main.Handler.Invoke;71=main.Handler.Invoke;85=main.bits.Target", "107=Invoke/1/1/3;116=EnumerateInvocationList/1/1/1,GetObjectData/1/1/1", "108:27,109:21", "28:48,29:9,104:40,105:9")]
[assembly: GoPositionMap("more.go", "more.cs", "AAsakoCA6pQADBSCABoy2gALEqKCgqKUgoKClIKCgoKCgoKUgoKClIKCgoKCgoKClIKCgoKCgoKCgoKCgpSCgoKUgpSCgpSCgpSUpIKUgoKCgoKClJSC", "72-72:1;77-77:2;106-106:3;130-130:4", "74=main.Pipe[...].Invoke")]
[assembly: GoPositionMap("names.go", "names.cs", "AAcUgoLKgoKCgoCAktqW2IKCgg==", "21-21:1", "", "", "", "19:48,20:9")]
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
    internal partial interface invoker {}
    internal partial interface more_type {}
    internal partial interface transformer<T> {}
    internal partial struct @base {}
    internal partial struct boxed {}
    internal partial struct caught {}
    internal partial struct deep {}
    internal partial struct foreign {}
    internal partial struct holder<T> {}
    internal partial struct main_lm {}
    internal partial struct mixed {}
    internal partial struct nearer {}
    internal partial struct renamed {}
    internal partial struct same {}
    internal partial struct value {}
    public partial interface Invoker {}
    public partial struct Middle {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸDelegateNamesꓸalias() => builtin.initPackage(typeof(DelegateNames.alias_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
