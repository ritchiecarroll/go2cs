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
[assembly: GoFieldAccess(typeof(node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAoggIAAFiKCgoKCgpSmgpSCgriUgoKCgpCSkICAkoKCgpSSgoKCgpSQgJKCgoKCgpSQgICAgJKQgJKSgpSQgICSkJCSkICSkICAgJKQgJKCgqK0oJKggJKgkqKCpKCSoJKgkqKCgoKUoJKggJKSlJKUgpCSgoKClJCAgJKCxIKgkoKgkoKgkqCmgqKClIKClIKCgpSSgpSQgJKigoKCgoKSlJKCgoKUkoKCtKKClKKClJKSAAkEkpSSgoKCgoKUkoKClIKCgpSCgoKUoqKCgpSSgoKUgoLKgoKU", "34-42:1;58-58:1;59-59:2;60-64:3;65-71:4;72-72:5;73-79:6;80-80:7;81-81:8;82-85:9;86-86:10;87-87:11;88-88:12;89-89:13;90-90:14;90-90:14.1;93-95:15;96-96:16;97-97:17;98-98:18;99-102:19;103-103:20;104-104:21;105-105:22;106-111:23;112-112:24;113-113:25;114-116:26;117-119:27;121-121:28;122-126:29;127-127:30;128-130:31;132-132:32;134-134:33;136-136:34;137-137:35;141-144:36;145-148:37;149-153:38;154-157:39;158-158:40;159-164:41;165-167:42;168-173:43;174-178:44;179-182:45;183-186:46;187-190:47;191-193:48;194-201:49;202-211:50;212-216:51;217-222:52;223-227:53", "", "", "", "37:39,38:9")]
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
    [GoBoxViews] internal partial struct node {}
    internal partial struct three {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}
