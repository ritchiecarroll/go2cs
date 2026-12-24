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
[assembly: GoDynamicTypeLift("7374727563747b46205b325d676f3263732f5265666c6563744e616d656441727261794964656e746974792e717561647d", "main_type")]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABIugoKCpqaClIKClIKUpKSCpKaClILGgsaCxqSmgoKCgoKSkpKSgpSUkpKSlgANCIKC2gAJDAAJDNgACQwACQwACRD+AAoQ6gAJDoIACQwACA6CkoKUkoKUloK+koKClIKCgoKmABIigoKUgoKCgoaCgoKCgpQ=", "24-28:1;77-77:1;78-78:2;79-79:3;80-85:4;86-86:5;87-87:6;88-88:7;89-91:8;92-92:9;99-99:1;100-100:2;101-101:3;104-104:4;105-105:5;106-106:6;107-107:7;110-110:8;111-111:9;112-112:10;113-113:11;116-116:12;117-117:13;120-120:14;121-121:15;122-122:16;123-123:17;126-126:18;127-127:19;128-128:20;129-129:21;132-132:22;133-133:23;134-134:24;135-135:25;140-140:26;141-141:27;142-144:28;147-147:29;148-148:30;148-148:30.1;149-149:31;150-152:32;155-155:33;156-156:34;157-157:35;160-160:36;161-161:37;162-162:38;163-163:39;168-168:40;169-169:41;170-170:42;171-171:43;174-174:44;175-175:45;176-176:46;181-184:47;185-188:48;189-191:49;193-195:50;200-204:51;205-210:52;230-232:1;231-231:1.1;233-233:2;234-234:3;235-235:4;236-236:5;237-239:6;240-240:7;241-241:8;242-242:9;243-246:10;247-249:11", "", "", "", "20:40,21:9")]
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
    [GoValueClone("F")] internal partial struct main_type {}
    [GoValueClone("M")] internal partial struct main_typeᴛ1 {}
    internal partial struct pair<T> {}
    internal partial struct route {}
    public partial struct ByName {}
    [GoValueClone("V")] public partial struct Fields {}
    public partial struct M {}
    public partial struct Pairs {}
    public partial struct Triple {}
    public partial struct Two {}
    public partial struct Vec {}
    public partial struct quad {}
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
