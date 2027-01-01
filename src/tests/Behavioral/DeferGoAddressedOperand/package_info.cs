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
[assembly: GoImplement<cell, shape>(Pointer = true)]
[assembly: GoImplement<printer, shower>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(pair))]
[assembly: GoFieldAccess(typeof(store))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 676, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 684, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 691, 5, 3)]
[assembly: GoBoundedGoroutine("main.cs", 697, 5, 4)]
[assembly: GoBoundedGoroutine("main.cs", 704, 5, 5)]
[assembly: GoBoundedGoroutine("main.cs", 734, 5, 9)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACdOgICigICigICigICAooCAgICygoKCgICkgoKCgKSCgoKQtICAooCAooCAooCAgIDaoICAgLKggICkgICAgLKAgKKCgpSCkqCogoKCpoKCgqaCgqaCgqaCgqaCgoKmgoKCgoKmgoKmgoKmgoKmooKmgoKCpoKCgtqCgqaCgoCSgoKmooKCgoKCpoKCgqaCgoKmgoKSpoKCgqaCgoKCpoKCgoKClKaCgoKAkpKCgoKCpoKCgqaCgJKCqoCAgKKAgICigICAgICigICigICigICigICAooCAgKKAgICigICAgKKAgICigICAooCAgKKAgICigICAooCAgKKAgICigICAooCAgJCigoKAkJKSpoKCgpIACRiAgKSAgLKCkLaCgoKmgoKCpqKCpoKCgoKmgoKSkoKmgoKSgqaCgoKSpoCQAAgSoICAooCAoqKCgLaCgoK2ooK2ooKSloKCgoKCgoKkpoKCgqaCgoCAgraCgoLKlJKAgICAsoKCgoCAtICAgICylICAgLKigrSAgICygICygoKAkrSAgICygICAsoCAgLKAgIC0goKCgoKCgoKSkpKCgoKCgoKCgoKCgoKUgoKUgoKCgoKSgoKCgoKCgoKCgoKCgoKUgoKCkoKUgoKCkoKCgpSCgoKSgoKCgoI=", "43-43:1;47-47:1;52-52:1;57-57:1;62-62:1;67-67:1;70-70:1;164-164:1;171-175:1;223-223:1;228-228:2;239-239:1;267-267:1;267-267:2;290-290:1;292-292:1;341-341:1;354-354:1;394-394:1;409-409:1;413-413:1;415-415:1;427-427:1", "", "258=Invoke/1/1/4", "316:17,317:23,318:17,325:23,374:17,386:27,405:17,441:23,469:17,537:27,720:21,734:15", "311:61,312:9,319:58,330:46,331:9")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface shape {}
    internal partial interface shower {}
    [GoValueClone("v")] internal partial struct box {}
    [GoBoxViews] internal partial struct cell {}
    internal partial struct named {}
    [GoValueClone("pair")] internal partial struct outer {}
    [GoBoxViews] [GoValueClone("k")] internal partial struct pair {}
    internal partial struct printer {}
    [GoBoxViews] internal partial struct store {}
    [GoValueClone("funcs")] internal partial struct table {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.cell)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛcell;
[GoMethodHost(typeof(main_package.printer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛprinter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛcell {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Action next(this ref cell c) => main_package.next⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static printer more(this ref cell c) => main_package.more⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void close(this ref cell c) => main_package.close⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint receiver(this cell c) => main_package.receiver⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint pointerReceiver(this ж<cell> Ꮡc) => main_package.pointerReceiver⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Action spawn(this ref cell c) => main_package.spawn⁔(ref c);
}
partial class mainᴛprinter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void show(this printer p) => main_package.show⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void with(this printer p, nint n) => main_package.with⁔(p, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void send(this printer p) => main_package.send⁔(p);
}
// </MethodForwarders>
