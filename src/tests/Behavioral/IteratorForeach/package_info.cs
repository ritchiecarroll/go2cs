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
using iter = go.iter_package;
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Grid))]
[assembly: GoFieldAccess(typeof(Stack))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABMqgpKCAAQQgqKCmP6CkoIABBCCkoKCgpSGlLqCkpKChsyCkoIABBCCooIABBCCkoaGvoKiggAEEIKClKiCooIABBCCgoKCgqaogoKCuIKCrIKSAAoegpKCgoKGgsqCkoKChsyCgqKCgoKUgoKSgoKUgoKSgpSCgrKClKaCgoKCuKaCgpSClJSCgpSCgoKmlIKClICAgIKCkIKagqKCzqKCgoKmqIKCgoKUgpaCgpSogoKUgoKmgpSUgoKCgoCAgIKCkIKCgpSUgoKCpoKAgICCgoKSgoCAgIKCkJSCgrKClICSlIKClJSSpIKCgoKUgpTYgoKilIKClIKUgpSCqIKClIKCgoKUlIKUgoKCgoKClKaAgICAgoKUgpCCgoKClICAgICCgpKClIKClIKCpoKCgoKC", "22-28:1;33-40:1;47-53:1;58-70:1;75-83:1;88-94:1;99-105:1;110-120:1;125-131:1;144-150:1;155-162:1;167-170:1;182-186:1;199-209:1;213-221:1;249-249:1;267-269:1;276-278:1;288-290:1;291-293:2;300-306:1;323-325:1;339-341:1;356-358:1;372-376:2;377-379:3;387-387:4;427-427:5;432-435:6;458-463:7;465-473:8;466-468:8.1;469-472:8.2", "", "474=Invoke/1/1/8;495=ValueOf/3/4/1,Pointer/3/4/1,ValueOf/4/4/1,Pointer/4/4/1", "137:21,258:21", "245:45,246:9,254:42,255:9,266:43,267:9,304:43,305:9,318:44,319:9,475:46,476:13", "", "228-231:copies-range1;236-238:copies-range2;243-244:copies-range3;249-250:copies-range4;257-261:find-range1;258-260:find-range2;271-271:recovered-range1;280-283:inBody-range1;311-314:take-range1;344-344:rangeNil-range1;348-348:rangeNil-range2;360-363:main-range2;367-368:main-range3;384-388:main-range6;401-409:main-range7;402-408:main-range8;415-415:main-range9;419-419:main-range10;422-422:main-range11;425-425:main-range12;428-428:main-range13;452-455:main-range14;476-477:main-range16")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;
using iter = go.iter_package;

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
    [GoValueClone("a")] public partial struct Cell {}
    [GoValueClone("cells")] public partial struct Grid {}
    public partial struct Stack {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.Grid)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛGrid;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛGrid {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static iter.Seq<nint> Cells(this ж<Grid> Ꮡg) => main_package.Cells⁔(Ꮡg);
}
// </MethodForwarders>
