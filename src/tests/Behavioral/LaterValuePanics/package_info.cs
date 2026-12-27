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
[assembly: GoPositionMap("main.go", "main.cs", "AA0agrqCgJKCgpSCgJKCgqaCgJKCgqaCgJKCpoKAkpKCpoKAkoKmgoCSgqaCgJKCpoKAkoKmgoCSgqaCgJKCpoKAkpKmgoCSgoKWgoCSgqaCgJKCppSCgJKCloKAkoKmgoCSkqaCgJKCtqKAkoKClrKAkoKCpqKAkoKCloKAkoKSyIKAkpKUpoKAkpSYgoKUgpSClIKClIK4goKCgpCSkJKQkpCSkKKQkpCSkICSkKKQkpCSkKSCgKKAkoC0gJKAkoCAkoCSgKKAkpCSgJKAkoCSgJKAkoCSgJKQpIKQgICSgpKAkpKSgoKAkoKQkoKQkoKCgoKgkpCSkJKAkqCSoJKgkoKgkpbAgJKCgoKCgoKClqCSoJI=", "20-20:1;26-26:1;33-33:1;40-40:1;46-46:1;53-53:1;59-59:1;65-65:1;71-71:1;77-77:1;83-83:1;89-89:1;95-95:1;102-102:1;108-108:1;116-116:1;122-122:1;128-128:1;134-134:1;140-140:1;147-147:1;154-154:1;155-155:2;161-161:1;169-169:1;177-177:1;207-207:1;208-208:2;209-209:3;210-210:4;211-211:5;212-212:6;213-213:7;214-214:8;215-215:9;216-216:10;217-217:11;218-218:12;221-221:13;222-222:14;223-223:15;225-225:16;226-226:17;227-227:18;228-228:19;229-229:20;230-230:21;231-231:22;232-232:23;233-233:24;234-234:25;235-235:26;236-236:27;237-237:28;238-238:29;239-239:30;242-242:31;244-248:32;245-245:32.1;250-250:33;252-252:34;254-254:35;259-259:36;260-260:37;261-261:38;262-262:39;263-263:40;264-264:41;265-265:42;267-267:43;271-271:44;282-282:45;283-283:46", "", "388=Invoke/1/1/4", "", "20:39,21:9,28:41,29:9,37:42,38:9,46:42,47:9,54:44,55:9,64:42,65:9,72:41,73:9,80:41,81:9,88:41,89:9,96:43,97:9,104:41,105:9,112:42,113:9,121:43,122:9,129:42,130:9,137:40,138:9,147:41,148:9,154:42,155:9,162:41,163:9,171:40,172:9,182:39,183:9,193:41,194:9,204:38,205:9,212:40,213:9,224:40,225:9,235:42,236:9,390:47,391:13")]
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
    [GoValueClone("a")] internal partial struct node {}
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
