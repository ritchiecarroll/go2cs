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
using static go.NilInterfaceMethodValue.bind_package;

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
[assembly: GoImplement(typeof(G<>), typeof(Speaker))]
[assembly: GoImplement(typeof(G<>), typeof(Speaker), Promoted = true)]
[assembly: GoImplement(typeof(G<>), typeof(Speaker1))]
[assembly: GoImplement<D, Speaker>(Promoted = true)]
[assembly: GoImplement<DP, Speaker>(Promoted = true)]
[assembly: GoImplement<S, Speaker1>]
[assembly: GoImplement<S, Speaker>(Promoted = true)]
[assembly: GoImplement<S, Speaker>]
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
[assembly: GoPositionMap("bind.go", "bind.cs", "ACI0goKCgpSCgtyCwoKkwKaCgoKCgpSCgoKQoJKQgJKQgJKQ0KKQgJCSkKCSkKCSkKCSkKCSkKCSgJCSgJCSkLKAkJKQkqKAoraQoICSkKCQkJKAgJKAkoCSgJKAkoCAkoCSgJKAkoCSgJKAgJKAgJKAkoCSgJKAkoCSgJKAkoCSkJKAkoCAooCigICSgICigICAgpCAgIKAkJKAkJKAkJI=", "27-31:1;58-58:1;59-59:2;60-60:3;61-61:4;62-62:5;63-63:6;64-64:7;65-65:8;66-66:9;67-67:10;68-68:11;69-69:12;70-70:13;71-71:14;72-72:15;73-77:16;78-78:17;79-79:18;79-79:18.1;80-80:19;81-81:20;82-82:21;83-83:22;84-84:23;85-85:24;86-86:25;87-87:26;88-88:27;89-89:28;90-90:29;91-91:30;92-92:31;93-93:32;94-94:33;95-95:34;96-96:35;97-97:36;98-98:37;99-99:38;100-100:39;101-101:40;102-102:41;103-103:42;104-104:43;104-104:43.1;105-105:44;106-106:45;106-106:45.1;107-107:46;108-108:47;109-109:48;110-110:49;111-111:50", "", "", "", "36:39,37:9")]
[assembly: GoPositionMap("uses.go", "uses.cs", "AA8SgoKCpoKCkqDGgoKQkpCSkJKQkpCAkpCSkJKQgJKQgJKQgJCSkICSkICikICSkICSkKCQkJKQgJKSooKmkKCAkpKCgqSClJCSkICSkICSkICSgpKAkoI=", "23-23:1;24-24:2;25-25:3;26-26:4;27-27:5;28-28:6;29-29:7;30-30:8;31-31:9;32-32:10;33-33:11;34-34:12;35-35:13;36-36:14;37-37:15;37-37:15.1;38-38:16;39-44:17;45-45:18;45-45:18.1;46-53:19;51-51:19.1;54-54:20;55-55:21;56-56:22;57-57:23;59-62:24;60-60:24.1", "", "166=Invoke/1/1/3", "", "168:54,169:17")]
// </GoSourcePositionMaps>

namespace go.NilInterfaceMethodValue;

[GoPackage("bind")]
public static partial class bind_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct hold {}
    public partial interface Speaker {}
    public partial interface Speaker1 {}
    public partial struct D {}
    public partial struct DP {}
    [GoValueClone("v")] public partial struct G<T> {}
    public partial struct M {}
    public partial struct Named {}
    public partial struct S {}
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
