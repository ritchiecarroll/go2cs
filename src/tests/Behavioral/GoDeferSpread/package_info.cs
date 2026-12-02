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
[assembly: GoFieldAccess(typeof(conn))]
[assembly: GoFieldAccess(typeof(fns))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 57, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 60, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 64, 5, 2)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAkWooKClIKCpqKmouqigoKUpqKmgoKCgpSClIKCmIKCgrKCgpSCgoLmooKCloKCgpSClIKSlIKkgqSClJKmoqqiAAgSgoKmgoKmgoKQtqKCgoKSgpKCkoKCgoKipIKCgoKCkoKUgpKClIKClIKCAAcYgpDWlIKCpoKCkLaigoKSgpKCgpKCgpKCgoKSgoKCgoKipIKCgpCSkpCSlJCSkpCSlIKSgqCApIIABBCygoKCgoKCgoCSgICSgJLmooKSooCipIKAkoKClIKygqKkgoKAkqKkgoKCkJKAkoKCkJLOlIKClKaAxICAtNiUooKCkoKCgoKiAAgQgqaUgqaCpqKCgoCkgoKApIKCgoCkgpKClIKCgJKirIKCgoKCAAcQooKSkoCkgpKApIKSkoCkgpKApIKCkoCSgqKkgoKCgoKCgoKCgoI=", "61-65:1;99-101:1;131-131:1;183-183:1;195-195:1;225-225:1;227-227:2;230-230:3;232-232:4;236-239:5;238-238:5.1;257-257:1;258-258:2;259-259:3;266-266:1;267-267:2;268-268:3;271-271:4;277-280:5;284-284:6;291-291:1;292-292:2;295-295:3;314-314:1;356-356:1;360-360:2;365-365:3;368-371:4;374-374:5;399-399:1;403-403:2;408-408:3;412-412:4;417-417:5", "", "369=Invoke/1/1/3", "57:25,60:25,64:25,72:15,92:27,93:27,96:27,101:27,105:21,110:21,114:27,117:21,119:21,167:27,170:27,173:27,175:27,176:31,177:39,190:25,196:25,200:25,204:25,244:31,247:39,251:31,255:31,260:31,262:31,264:31,265:21,280:25,292:25,301:15,321:31,322:31,323:21,324:21,325:21,365:31,373:39,381:31,402:25,444:21,447:21,448:19,450:19,537:21,544:35,551:21")]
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
    internal partial struct acc {}
    internal partial struct conn {}
    internal partial struct fns {}
    internal partial struct hold {}
    internal partial struct holder {}
    internal partial struct user {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
