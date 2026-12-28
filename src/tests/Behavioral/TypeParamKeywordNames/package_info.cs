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
global using libꓸFrom = go.TypeParamKeywordNames.lib_package.Δfrom;
global using libꓸNotInt = go.TypeParamKeywordNames.lib_package.Δnot<nint>;
global using libꓸRune = go.TypeParamKeywordNames.lib_package.Δrune;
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
[assembly: GoImplement<bell, go.TypeParamKeywordNames.lib_package.Eventer<@string>>]
[assembly: GoImplement<click, namer>]
[assembly: GoImplement<counter, source<nint>>(Pointer = true)]
[assembly: GoImplement<holder, getter>]
[assembly: GoImplement<id, ordered<id>>]
[assembly: GoImplement<id, stringer>]
[assembly: GoImplement<left<nint, @string>, either<nint, @string>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.TypeParamKeywordNames.lib_package.Stream<,>))]
[assembly: GoFieldAccess(typeof(go.TypeParamKeywordNames.lib_package.Δclosed<>))]
[assembly: GoFieldAccess(typeof(go.TypeParamKeywordNames.lib_package.Δnint<>))]
[assembly: GoFieldAccess(typeof(go.TypeParamKeywordNames.lib_package.Δrune))]
[assembly: GoFieldAccess(typeof(node<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("containers.go", "containers.cs", "ABMokqD+goC2ogAMCIKKiIKCooKSgoKCkpiUgqCSyqKilKaCysKClKaippCUgoKUAAgSsoKCgpSCgqaCgpSUAAgM+JCCwoKU1oKCkpKClIKCgoKCgoKCgoKCgpSCgpSkkpKCkoKAkoKC", "29-29:1;51-60:1;63-63:2;114-118:1;153-153:1;154-154:2;164-169:3;175-175:4", "", "71=Invoke/1/1/3", "", "146:53,147:9")]
[assembly: GoPositionMap("forms.go", "forms.cs", "AAoWlLD+lKLCqNKCgoKCooKClJSigpSCgoKClISClIKUgqaCpKSklIKU/tKClAAIDpSigoKUAAwWlLKCguqUwoKigqYADByUgoKCgpQAChLCgpSCpqKCgpSSugAJDICApKKClKaCgpKCgoKCgoKCgoKCgoCAgIKCkIKCgoKCgoI=", "33-39:1;173-173:1;179-179:1;195-195:1;195-195:2;199-199:3;201-201:4;203-203:5;208-210:6;215-215:7;215-215:8")]
[assembly: GoPositionMap("main.go", "main.cs", "ABUwooKC2pSUooKCgoCSpqCk0pTSlOKU4pTClOKU4pQACwKksNSCgpSCgoKSgoKCgoKCgpKSgoKCkg==", "40-40:1;76-76:1")]
[assembly: GoPositionMap("words.go", "words.cs", "ABcqgoKCsoKAkoKCgoKCkICSgoKCgpTUtKQ=", "26-26:1;32-32:2")]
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
    internal partial interface either<Δin, Δout> {}
    internal partial interface getter {}
    internal partial interface namer {}
    internal partial interface number<ΔT> {}
    internal partial interface ordered<Δlock> {}
    internal partial interface setter<Δbase> {}
    internal partial interface source<Δout> {}
    internal partial interface stringer {}
    internal partial struct bell {}
    internal partial struct bus<Δevent> {}
    [GoBoxViews] internal partial struct cache<Δin, Δout> {}
    internal partial struct click {}
    internal partial struct conf {}
    internal partial struct counter {}
    internal partial struct holder {}
    internal partial struct id {}
    [GoValueClone("v")] internal partial struct left<Δin, Δout> {}
    internal partial struct list<Δobject> {}
    [GoValueClone("@in", "@out")] internal partial struct local_cells<Δparams, Δout> {}
    [GoLocalName("row", Number = 1)] [GoValueClone("key", "val")] internal partial struct local_row<Δparams, Δout> {}
    internal partial struct named<Δis, Δoperator> {}
    [GoValueClone("value")] internal partial struct node<Δobject> {}
    internal partial struct own {}
    [GoValueClone("a", "b")] internal partial struct pair<string_, Δevent> {}
    internal partial struct set<Δlock> {}
    [GoValueClone("v")] internal partial struct tree<Δobject> {}
    internal partial struct vec<Δfixed> {}
    [GoValueClone("@object")] internal partial struct wrap<Δin> {}
    internal partial struct Δnot {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸTypeParamKeywordNamesꓸlib() => builtin.initPackage(typeof(TypeParamKeywordNames.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface setterΔshape<T, Δbase> { static abstract void Set(T self, @string p0); }
    internal readonly partial struct confжsetterΔshape : setterΔshape<ж<conf>, conf> { public static void Set(ж<conf> self, @string p0) => self.Set(p0); }
    internal readonly partial struct setterΔshapeOf<T, Δbase> : setterΔshape<T, Δbase> where T : setter<Δbase> { public static void Set(T self, @string p0) => self.Set(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛpair;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛpair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static pair<Δevent, string_> swap<string_, Δevent>(this pair<string_, Δevent> p) => main_package.swap⁔<string_, Δevent>(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<pair<string_, Δevent>> set<string_, Δevent>(this ж<pair<string_, Δevent>> Ꮡp, string_ a, Δevent b) => main_package.set⁔<string_, Δevent>(Ꮡp, a, b);
}
// </MethodForwarders>
