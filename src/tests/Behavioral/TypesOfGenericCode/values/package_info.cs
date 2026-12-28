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
using static go.TypesOfGenericCode.values_package;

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
[assembly: GoDynamicTypeLift("7374727563747b442054797065734f6647656e65726963436f64652f76616c7565732e443b20522054797065734f6647656e65726963436f64652f76616c7565732e44523b20462054797065734f6647656e65726963436f64652f76616c7565732e46447d", "Run_d")]
[assembly: GoTypeAlias("Any", "object")]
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
[assembly: GoPositionMap("values.go", "values.cs", "ABwyoKKgoqCigoKUgoKCpoL2goKigoKCkpKCkpKCgpCAkqCAkpCAkpCAkpCAkpCAkpCAkoqCkICSoICSkICSkICShqCAkoCAkoCAgJKAgICSkICAkoKQgJKQgJKCoICSkJKSkpKQkqKigoKSloaCkpaCgpSCgoKUksSGsoKCgoKUgICSgICAgJKSgoKUgg==", "33-37:1;45-45:1;46-46:2;47-47:3;48-48:4;49-49:5;50-50:6;51-51:7;52-52:8;55-55:9;56-56:10;57-57:11;58-58:12;58-58:12.1;59-59:13;60-60:14;61-61:15;68-68:16;69-69:17;70-70:18;70-70:18.1;71-71:19;72-74:20;73-73:20.1;75-75:21;76-76:22;77-77:23;78-78:24;79-79:25;81-81:26;82-82:27;84-84:28;85-85:29;86-86:30;87-87:31;88-88:32;89-89:33;90-90:34;91-91:35;92-92:36;93-93:37;94-94:38;95-97:39;98-100:40;101-101:41;102-102:42;103-105:43;104-104:43.1;106-109:44;107-107:44.1;108-108:44.2;110-114:45;115-117:46;118-120:47;121-127:48;128-128:49;129-129:50;130-137:51", "", "", "", "52:39,53:9")]
// </GoSourcePositionMaps>

namespace go.TypesOfGenericCode;

[GoPackage("values")]
public static partial class values_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    [GoValueClone("V")] public partial struct Box<T> {}
    [GoDescriptorType(Self = typeof(slice<Anyᴅ>))] public partial struct D {}
    [GoDescriptorType(Self = typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] public partial struct DR {}
    public partial struct Run_d {}
    [GoValueClone("A")] [GoMemberRecord("L", GoMemberFact.Descriptor, typeof(slice<Anyᴅ>))] [GoMemberRecord("C", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("M", GoMemberFact.Descriptor, typeof(map<@string, Anyᴅ>))] [GoMemberRecord("F", GoMemberFact.Descriptor, typeof(Func<slice<Anyᴅ>, nint>))] [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(array<Anyᴅ>))] [GoMemberRecord("P", GoMemberFact.Descriptor, typeof(ж<slice<Anyᴅ>>))] public partial struct S {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    // </ImportInitializers>
}
