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
[assembly: GoPositionMap("main.go", "main.cs", "AAkWooKClIKCpqKmouqigoKUpqKmgoKCgpSClIKCmIKCgrKCgpSCgoLmgoKCloKCgpSClIKSlIKkgqSClJKmgpqiAAgSgoKmgoKmgoKQtoKCgoKSgpKCkoKCgoKClIKCgoKCkoKUgpKClIKClIKCAAcYgpDWlIKCpoKCkLaCgoKSgpKCgpKCgpKCgoKSgoKCgoKClIKCgpCSkpCSlJCSkpCSloKCooKwgICkgoIABBCCgoKCgoKCgoCSgICSgJKmgoKSooCipIKAkoKClIKSgoKUgoKAkoKUgoKCkJKAkoKCkJLOlIKClKaAxICAtNiUgoKCkoKCgoKCAAcQgqaUgqaCpoKCgoCkgoKApIKCgoCkgpKClIKCgJKCnIKCgoKCAAcQgoKSkoCkgpKApIKSkoCkgpKApIKCkoCSgoKUgoKCgoKCgoKCgoI=", "61-65:1;99-101:1;131-131:1;183-183:1;195-195:1;225-225:1;227-227:2;230-230:3;232-232:4;238-241:5;240-240:5.1;260-260:1;261-261:2;262-262:3;269-269:1;270-270:2;271-271:3;274-274:4;280-283:5;287-287:6;294-294:1;295-295:2;298-298:3;317-317:1;359-359:1;363-363:2;368-368:3;371-374:4;377-377:5;402-402:1;406-406:2;411-411:3;415-415:4;420-420:5", "", "350=Invoke/1/1/3", "57:25,60:25,64:25,72:15,90:23,91:23,94:23,99:23,103:17,108:17,112:23,115:17,117:17,160:23,163:23,166:23,168:23,169:27,170:35,180:25,186:25,190:25,194:25,232:27,235:35,239:27,243:27,248:27,250:27,252:27,253:17,265:25,277:25,288:15,308:27,309:27,310:17,311:17,312:17,346:27,352:31,357:27,375:25,415:17,418:17,419:15,421:15,498:17,505:31,512:17")]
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
    [GoBoxViews] internal partial struct conn {}
    [GoBoxViews] internal partial struct fns {}
    internal partial struct hold {}
    internal partial struct holder {}
    internal partial struct user {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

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
