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
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoPositionMap("main.go", "main.cs", "ABc8goCAgpCSpoKAgIKSpoKAgIKQkpKmgoCAgpCSpoKAgIKSpoKAgIKQkqaCgICCkqaCgICCkqaCgICCkqaCgJKQkqaCgICSkqaCgJKSpoKAgIKQkqaCgICCkqaigICAgpCSpqKAgICCkqaikICAgpCSppSCgICCkJKmgoCAgoCSpoKAgIKCpoKAgIKQkqaCgICCkqaCgICCkoKAgIKSlKaCgICCkoCSpoKCgJKC5oIABxSQoqKQ7JKCgpSCgoK2lII=", "31-31:1;32-32:2;37-37:1;43-43:1;44-44:2;50-50:1;51-51:2;56-56:1;62-62:1;63-63:2;68-68:1;74-74:1;80-80:1;86-86:1;87-87:2;92-92:1;98-98:1;104-104:1;105-105:2;110-110:1;116-116:1;117-117:2;122-122:1;128-128:1;129-129:2;136-136:1;137-137:2;142-142:1;143-143:2;148-148:1;154-154:1;155-155:2;160-160:1;166-166:1;168-172:2;169-169:2.1;177-177:1;179-179:2;185-185:1;201-201:1;201-201:2;202-202:3;203-203:4;203-203:5", "204=main.box[...].called", "", "93:17,102:17,111:17,132:17,141:17", "29:42,30:9,62:47,63:9,82:49,83:9,120:48,121:9,150:51,151:9,173:54,174:9,200:51,201:9,213:90,214:9,223:48,224:9,242:54,243:9,263:42,264:9,280:42,281:9,288:42,289:9")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct holder {}
    internal partial struct main_cases {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbox;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void called<T>(this box<T> b) => main_package.called⁔<T>(b);
}
// </MethodForwarders>
