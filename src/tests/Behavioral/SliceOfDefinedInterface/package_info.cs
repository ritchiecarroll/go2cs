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
global using libꓸAny = object;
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
[assembly: GoDynamicTypeLift("7374727563747b44205b5d536c6963654f66446566696e6564496e746572666163652e416e797d", "nest_C")]
[assembly: GoTypeAlias("Any", "object")]
[assembly: GoTypeAlias("Else", "object")]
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
[assembly: GoPositionMap("Arrays.go", "Arrays.cs", "ABQglKKCgviCgoKCgoKCgtCSgoKUgoKCgoKCpMTEgqSCgoKCgpS0tLSCgoKCgoKCgoKCgg==", "33-33:1;33-33:2;66-66:3")]
[assembly: GoPositionMap("Reflected.go", "Reflected.cs", "AAwQgoKCgoSCgtKCgoKClIKCgoKAkoKCgoKCgoKCgoKQkuKQkoCSkJKCgpSCkpS0xIKktIKCpLTEtoKAkg==", "27-27:1;34-34:2;38-38:3;40-40:4;41-41:5;42-42:6;72-72:7", "", "", "", "116:40,117:9")]
[assembly: GoPositionMap("SliceOfDefinedInterface.go", "SliceOfDefinedInterface.cs", "ABoyoKKAgKKCgpSkpKSkpKSkpKSkpKaCgoKmgpSCgoKSgoKCgpKSgoKCgoKQkoKCgoKCgoKCgoKCgoKCgoKClIKCgoKCgoKCgoKCgoKCgoKCgoKC", "57-61:1;68-68:1;73-73:2;80-80:3;93-93:4", "", "", "", "79:39,80:9")]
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
    [GoValueClone("X")] [GoMemberRecord("X", GoMemberFact.Descriptor, typeof(array<Anyᴅ>))] internal partial struct arrays_type {}
    [GoLocalName("pt")] [GoMemberRecord("X", GoMemberFact.Descriptor, typeof(Anyᴅ))] [GoMemberRecord("Y", GoMemberFact.Descriptor, typeof(Anyᴅ))] internal partial struct more_pt {}
    [GoValueClone("A")] [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(array<slice<Anyᴅ>>))] [GoMemberRecord("B", GoMemberFact.Descriptor, typeof(map<array<@string>, slice<global::go.golib.RecvChanᴅ<nint>>>))] [GoMemberRecord("E", GoMemberFact.Descriptor, typeof(ж<array<Anyᴅ>>))] [GoMemberRecord("F", GoMemberFact.Descriptor, typeof(slice<Funcꓸꓸꓸ<Anyᴅ, (global::go.golib.RecvChanᴅ<nint>, error)>>))] internal partial struct nest {}
    [GoMemberRecord("D", GoMemberFact.Descriptor, typeof(slice<Anyᴅ>))] internal partial struct nest_C {}
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    [GoLocalName("Else", Stored = typeof(object))] public partial interface Elseᴅ {}
    public partial interface Str {}
    [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(slice<Anyᴅ>))] [GoMemberRecord("M", GoMemberFact.Descriptor, typeof(map<@string, Anyᴅ>))] public partial struct Holder {}
    [GoDescriptorType(Self = typeof(slice<Anyᴅ>))] public partial struct Named {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSliceOfDefinedInterfaceꓸlib() => builtin.initPackage(typeof(SliceOfDefinedInterface.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    // </ImportInitializers>
}
