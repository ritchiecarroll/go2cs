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
[assembly: GoFieldAccess(typeof(pnode))]
[assembly: GoFieldAccess(typeof(qstore))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAc0goKogoKogoKogoKogq6CpoKUgoKqgqaCgqaCpoKmgoKUgpSUgoKYgoKCgpSCgoKUlIKClIKClJSCgoKClIKUgoKUgqqCgoKmAAIUgoKqsoKCgoKCgoKUgqYAAhCCgoKCgoKCgoK4rIKCgpSqgoKCqoKClIKCgpSCpqiCgoIACByUlJg=")]
[assembly: GoPositionMap("panicframes.go", "panicframes.cs", "ABQsgoKUpqKCgoKCgoKClILMooKSgoKClIKSgoKCgqaCgoKCgoKmgoKClJSmgoKCpoKAkoKUgoKUpqCkgoCSgoKUpoKAkoKCgpSClIKAkoKCgpSCgoCSgoKCgoCSlIKCuIKAkoKUoICUgoKSgpSCsqKClJCSkJKQkoCSkJKQkoCSkJKAkpCSkJKQkpCSkJKAgJKAgJKAgJKAgJKAgJKAgJKAkoCAgJKAgJKAgICSgJKAkoCSgICSgJKQkoCSgoKCgoKCgpKCgoLa", "89-89:1;103-103:1;104-107:2;112-112:1;113-117:2;122-122:1;129-133:1;130-130:1.1;135-135:2;145-145:1;163-163:1;164-164:2;165-165:3;166-166:4;167-167:5;168-168:6;169-169:7;170-170:8;171-171:9;172-172:10;173-173:11;174-174:12;175-175:13;176-176:14;177-177:15;178-178:16;179-179:17;180-180:18;181-181:19;182-182:20;183-183:21;184-184:22;185-185:23;186-186:24;187-187:25;188-188:26;189-189:27;190-190:28;191-191:29;192-192:30;193-193:31;201-204:32", "", "145=Invoke/1/1/4", "139:17,321:21", "93:41,94:9,113:42,114:9,116:42,117:9,124:42,125:9,127:42,128:9,136:42,137:9,146:48,147:13,153:42,154:9,165:46,166:9")]
[assembly: GoPositionMap("panicpath.go", "panicpath.cs", "AA8kooKCgpSCgpSClIKSgoKUgpSCgoKmgpSikoKWloKCkoCSgqaCgJKCkoKUgoKQkpCSkJKQkKKQkJCQwpCSkJKQkKKCgoKSgpCSgoKC", "32-32:1;41-45:1;50-50:1;59-62:1;60-60:1.1;61-61:1.2;67-67:1;69-69:2;75-75:1;76-76:2;77-77:3;78-78:4;78-78:4.1;79-79:5;79-79:5.1;79-79:5.1.1;79-79:5.1.1.1;80-80:6;81-81:7;82-82:8;82-82:8.1;86-89:9;88-88:9.1", "", "", "26:21,75:17", "32:44,42:42,43:9,53:49,62:50,72:44,73:9,76:44")]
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
    internal partial interface pshape {}
    [GoValueClone("v")] internal partial struct genRecv<X> {}
    internal partial struct pcode {}
    internal partial struct pfail {}
    internal partial struct pname {}
    internal partial struct pnode {}
    [GoBoxViews] internal partial struct qstore {}
    internal partial struct recvT {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
