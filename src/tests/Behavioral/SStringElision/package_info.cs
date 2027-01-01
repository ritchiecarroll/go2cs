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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(reader))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("captures.cs", 75, 5, 0)]
[assembly: GoBoundedGoroutine("captures.cs", 78, 5, 1)]
[assembly: GoBoundedGoroutine("order.cs", 204, 5, 0)]
[assembly: GoBoundedGoroutine("writes.cs", 118, 5, 0)]
[assembly: GoBoundedGoroutine("writes.cs", 194, 5, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("captures.go", "captures.cs", "AAcUloKCgoKUqIKCgLiCgoKogpKClKiCkoKClKiCgqaCgoCSpoKCgoKUlIKCgoKCkJKmlIKCgsqggOaCgoKAgICCgpSCkIKAgICAgoKUkIKogoKAgJCCgoKUkIKmgoKCgqS0xqaCgoKCpoKUpoKCgvikgpTKgoKSgoKmqIKCgICQgoKUkIKClKiCgoCAkIKCgqaQgqiigoCAgIKktLSQgqiCgqaCgoKCgoKWgoKCpoKC", "15-15:1;25-25:1;31-31:1;31-31:1.1;37-40:1;46-50:1;48-48:1.1;62-62:1;79-79:1;93-93:1;99-104:1;105-109:2;116-121:1;128-135:1;141-145:1;171-171:1;183-187:1;197-203:1;210-217:1;244-244:1", "", "153=Invoke/1/1/7", "66:27", "58:44,59:9,171:44,172:9")]
[assembly: GoPositionMap("main.go", "main.cs", "6oaCgoKogoKYgoKCgqiClpqSgq6Cgq6YmpiWmJiYlpqYmJaWlpiclpaWqoKqgoKogqiCqIKqgrqCpKSkqoKClKSkAAUSgqSkpKqCpKSmAAUSgoKqgoKqgqyCtoKCgqqCkoKClIKUgqaqkoKUgpSugoKUgpQ=", "80-80:1;113-113:2")]
[assembly: GoPositionMap("order.go", "order.cs", "AAYQgICklIKCgpSCkpKCgqaigoKCgoKClKamooKClIKClKSkpqKCgpSCgpSkpKaigoKkgoKUlKaigoKCgpSCgpSk1qaygoKCgpSCgoKUpqaygoKCgoKUgoKCgpTYqIKCgoKS5oKCgoKSqKKCgqKCgpSCgpSoooKCpKSkpKaipKSkqKKCgpSkyqKCgoIACAg=", "165-169:1", "", "17=fig/4/5/1,breakSelect/1/1/1,fig/5/5/1,breakLabel/1/1/1")]
[assembly: GoPositionMap("places.go", "places.cs", "AAcUgoKCgoKCpoCAooLmgoKCgoKCgoKCgoKCgoKSgoKKgoKCgoKCgqiCgoKCgoKUgoKCgpSCgpSCgpSogoKCgoKCkoKCgoKCkoKCgoKSgoKCooKCgqiCgqSkgoKkpKSkgoKUgrS0grTagoKSgpKCgoKCgoKCgoKCgoKCgoKCpoKCgoKCgoKCgoKCgoKCgoKCgg==")]
[assembly: GoPositionMap("writes.go", "writes.cs", "AAwalqKCgoKogpCSooKClKiCgoKmlJSCgoKogoKCgoKoopKCgoKooraAgKaygoKCgpSUqIKCgoKCgoKCqIKCgrCAgJKCgoKoooKCgoKCgoKCpoCA5oKCgoKCgoKCgoKCgoKCgqiigoKU5qiCgoKCgqKCgoKUgoKCqKKCgoCAkoKogoKCgoKogoKCgoKCgpSCgoKCppS0poKCgoKCgoKCkoKCkpKSkoKCgoKCgg==", "25-25:1;26-30:2;105-105:1;164-169:1;180-180:1;219-219:1", "", "", "", "211:58,212:9")]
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
    internal partial struct config {}
    [GoValueClone("@in")] internal partial struct declareStruct_h {}
    [GoLocalName("key")] internal partial struct maps_key {}
    internal partial struct reader {}
    [GoValueClone("@in")] internal partial struct viaPointer_h {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.reader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛreader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛreader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> change(this ref reader r) => main_package.change⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool yes(this ref reader r) => main_package.yes⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void next(this ref reader r) => main_package.next⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string changed(this ref reader r) => main_package.changed⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint zero(this ref reader r) => main_package.zero⁔(ref r);
}
// </MethodForwarders>
