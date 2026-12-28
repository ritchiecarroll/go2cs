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
[assembly: GoImplement<E, I>]
[assembly: GoImplement<T, I>(Pointer = true)]
[assembly: GoImplement<T, I>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAwcgoIAESCUgoKCgpKgoqCigpSCgoKmgpYAFgyCgpqCooIAExqygrKClNiygpKSlqKClLSCtoKmkpKShpSSpIKggJKCooKUoICSgpCAkoKggLiKgoKygqCApJCApJKS", "45-49:1;76-76:1;76-76:2;76-76:3;89-89:4;95-95:5;96-96:6;97-99:7;100-103:8;104-104:9;107-107:10;114-114:11;115-115:12;116-121:13;117-119:13.1;122-124:14;123-123:14.1;126-126:15;128-131:16;132-132:17;134-134:18;136-136:19;149-149:20;151-151:21;153-153:22;154-154:23", "77=main.T.Both;77=main.T.Recv;77=main.T.Send", "90=ValueOf/1/5/3,ValueOf/2/5/3,ValueOf/3/5/3,ValueOf/4/5/3,ValueOf/5/5/4,TypeOf/1/1/4,Zero/1/1/4;97=ValueOf/1/18/5,ValueOf/2/18/5,ValueOf/3/18/5,ValueOf/4/18/6,ValueOf/5/18/6,ValueOf/6/18/6,ValueOf/7/18/7,ValueOf/8/18/7,ValueOf/9/18/7,ValueOf/10/18/8,MethodByName/1/9/8,ValueOf/11/18/8,MethodByName/2/9/8,ValueOf/12/18/8,MethodByName/3/9/8,ValueOf/13/18/9,MethodByName/4/9/9,ValueOf/14/18/9,MethodByName/5/9/9,ValueOf/15/18/9,MethodByName/6/9/9,MethodByName/7/9/10,MethodByName/8/9/10,MethodByName/9/9/10,ValueOf/16/18/11,ValueOf/17/18/11,ValueOf/18/18/11", "", "57:39,58:9")]
[assembly: GoPositionMap("types.go", "types.cs", "ABMugoL0goKCgoKCgoIABxiCgrKCgpSCgoKigoKUoICAkqKCgpSUpqSCgpSCgoKUlMaGlIKClIKCggAQJIKUgoKUpIKClKSCgpSkgoKkgoKUpIKC", "57-61:1;62-62:2;63-69:3;70-72:4;73-73:5;79-85:6;86-86:7;89-91:8", "", "38=ValueOf/1/17/5,ValueOf/2/17/5,ValueOf/3/17/5,ValueOf/4/17/6,Field/1/3/6,ValueOf/5/17/6,Field/2/3/6,ValueOf/6/17/6,Field/3/3/6,ValueOf/7/17/7,ValueOf/8/17/7,MapIndex/1/1/7,ValueOf/9/17/7,Index/1/1/7,ValueOf/10/17/8,ValueOf/11/17/8,ValueOf/12/17/8,ValueOf/13/17/9,ValueOf/14/17/9,ValueOf/15/17/10,TypeOf/1/1/10,Convert/1/1/10,ValueOf/16/17/10,ValueOf/17/17/10,Call/1/1/10;104=Interface/1/1/2")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("A")] [GoMemberRecord("Rs", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("Ws", GoMemberFact.Descriptor, typeof(slice<global::go.golib.SendChanᴅ<nint>>))] [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(array<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("M", GoMemberFact.Descriptor, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))] [GoMemberRecord("MR", GoMemberFact.Descriptor, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("P", GoMemberFact.Descriptor, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("F", GoMemberFact.Descriptor, typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>))] internal partial struct deep {}
    internal partial struct holder {}
    internal partial struct main_args {}
    [GoValueClone("f")] internal partial struct main_callees {}
    internal partial struct main_st {}
    internal partial struct types_vals {}
    public partial interface I {}
    public partial struct E {}
    public partial struct Named {}
    public partial struct NamedR {}
    public partial struct RecvOnly {}
    public partial struct SendOnly {}
    public partial struct T {}
    public partial struct TwoWay {}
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
