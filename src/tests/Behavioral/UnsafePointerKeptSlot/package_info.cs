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
[assembly: GoFieldAccess(typeof(A))]
[assembly: GoFieldAccess(typeof(M))]
[assembly: GoFieldAccess(typeof(W))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(node))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 551, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABkygoKCpoKUlKCkgoKCABUoooKCgoIACA4ADBqgpJSgpKKCgqaigqaigoKmooKmooKmooKmsqKmooKClKaygoKmooKmooKCABIGgrKWgoKCgpSCgoKCgoKClIKCgpSCgoKUgoKCgpSCgoKClIKCgoKCgoK0goKCgpSCgoKClIKCgoKUgoKClIKygsKUgrKCwpSCsoKClIKClIKClIKClIKClIKClIKClIKCgoKUgrKCgpSCgoKkgoKClIKClIKCloKCgpSCgoKCgpSCgoKUgoKClIKCgpSCgpSCgoKUgoKCgpSCgoKCgpSCgoKylJSCgoKClIKCgoKUgoKCgpSCgoKkgrKCgpSCsoKCgpSCgoKUgoKClIKCgoKClIKCgoKUgoKClIKCgpSCgoKCgpSCgoKClIKCgpSCgoKUgoKCgqCAkoKUgqaGgoKU", "26-30:1;130-133:1;159-164:1;165-173:2;174-178:3;179-183:4;184-189:5;190-195:6;196-204:7;205-210:8;211-216:9;217-222:10;223-227:11;228-233:12;234-239:13;240-245:14;246-249:15;250-253:16;254-257:17;258-261:18;262-265:19;266-269:20;270-275:21;276-281:22;282-286:23;287-291:24;292-295:25;296-299:26;301-305:27;306-312:28;313-317:29;318-322:30;323-327:31;328-331:32;332-336:33;337-342:34;343-349:35;350-357:36;358-363:37;364-369:38;370-375:39;376-380:40;381-386:41;382-382:41.1;382-382:41.2;387-393:42;394-398:43;399-403:44;404-410:45;411-416:46;417-421:47;422-426:48;427-433:49;434-439:50;440-444:51;445-449:52;450-457:53;454-454:53.1;459-461:54;462-464:55;465-468:56;469-471:57", "", "168=Invoke/1/1/3", "", "27:39,28:9")]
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
    [GoBoxViews] internal partial struct holder {}
    internal partial struct holder2 {}
    internal partial struct main_v {}
    internal partial struct main_vᴛ1 {}
    internal partial struct main_vᴛ2 {}
    internal partial struct main_vᴛ3 {}
    internal partial struct node {}
    internal partial struct pair {}
    internal partial struct slots {}
    public partial struct A {}
    public partial struct B {}
    public partial struct M {}
    public partial struct N {}
    public partial struct W {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}
