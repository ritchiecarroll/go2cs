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
global using libꓸRd2 = go.ReflectDefinedInterfaceType.lib_package.Rd;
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
[assembly: GoTypeAlias("Any", "object")]
[assembly: GoTypeAlias("Any2", "object")]
[assembly: GoTypeAlias("Any3", "object")]
[assembly: GoTypeAlias("Err", "go.error")]
[assembly: GoTypeAlias("Rd2", "go.main_package.Rd")]
[assembly: GoTypeAlias("Rd3", "go.main_package.Rd")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<@file, Rd>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABpE2ICAABIkgoKCpoKWgoKCgoKCgoKigoKCgoKUooKU+oKCgpKCgpSSgoKClKKCgoLSgoKUkoKClJKCgoKUooKWgpSiloKClJKCgoKCgriUgoKCgrqCgoKUlKSklKaCgt6CgoKCgoKUgoKCooKCgsIACAyCgoKCgoKCgoI=", "57-61:1;74-81:1;82-85:2;94-98:1;99-104:2;105-113:3;114-118:4;119-124:5;125-132:6;127-129:6.1;133-140:7;134-136:7.1;141-148:8;154-158:1", "", "199=TypeFor/1/1/1,MapOf/1/1/1,MakeMap/1/1/1,Interface/3/5/1,kind/3/7/1,FuncOf/1/1/2,Zero/1/1/2,Interface/4/5/2,kind/4/7/2,New/2/2/3,Interface/5/5/3,kind/5/7/3,kind/6/7/3,kind/7/7/3;227=Field/5/14/1,Type/5/14/1,Field/6/14/1,Type/6/14/1,AssignableTo/3/4/1,Field/7/14/1,Type/7/14/1,TypeFor/1/2/1,Implements/1/1/1,TypeFor/2/2/2,Field/8/14/2,Type/8/14/2,AssignableTo/4/4/2,Field/9/14/2,Type/9/14/2,Field/10/14/2,Type/10/14/2,ConvertibleTo/1/1/2,Field/11/14/3,Type/11/14/3,Field/12/14/3,Type/12/14/3,Field/13/14/3,Type/13/14/3,Field/14/14/3,Type/14/14/3", "", "55:39,56:9")]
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
    internal partial struct @file {}
    internal partial struct ptrFile {}
    [GoValueClone("Arr")] [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(Anyᴅ))] [GoMemberRecord("B", GoMemberFact.Descriptor, typeof(Any2ᴅ))] [GoMemberRecord("C", GoMemberFact.Descriptor, typeof(Any3ᴅ))] [GoMemberRecord("R", GoMemberFact.Descriptor, typeof(Rd2ᴅ))] [GoMemberRecord("R3", GoMemberFact.Descriptor, typeof(Rd3ᴅ))] [GoMemberRecord("E", GoMemberFact.Descriptor, typeof(Errᴅ))] [GoMemberRecord("L", GoMemberFact.Descriptor, typeof(go.ReflectDefinedInterfaceType.lib_package.Anyᴅ))] [GoMemberRecord("LR", GoMemberFact.Descriptor, typeof(go.ReflectDefinedInterfaceType.lib_package.Rd2ᴅ))] [GoMemberRecord("M", GoMemberFact.Descriptor, typeof(map<@string, Anyᴅ>))] [GoMemberRecord("S", GoMemberFact.Descriptor, typeof(slice<Anyᴅ>))] [GoMemberRecord("P", GoMemberFact.Descriptor, typeof(ж<Anyᴅ>))] [GoMemberRecord("Arr", GoMemberFact.Descriptor, typeof(array<Anyᴅ>))] [GoMemberRecord("F", GoMemberFact.Descriptor, typeof(Func<Anyᴅ, Rd2ᴅ>))] internal partial struct rec {}
    [GoLocalName("Any2", Stored = typeof(object))] public partial interface Any2ᴅ {}
    [GoLocalName("Any3", Stored = typeof(object))] public partial interface Any3ᴅ {}
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    [GoLocalName("Err", Stored = typeof(go.error))] public partial interface Errᴅ {}
    public partial interface Rd {}
    [GoLocalName("Rd2", Stored = typeof(go.main_package.Rd))] public partial interface Rd2ᴅ {}
    [GoLocalName("Rd3", Stored = typeof(go.main_package.Rd))] public partial interface Rd3ᴅ {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
