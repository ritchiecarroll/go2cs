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
[assembly: GoDynamicTypeLift("7374727563747b4620547d", "sameZero_i")]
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
[assembly: GoFieldAccess(typeof(counters))]
[assembly: GoFieldAccess(typeof(guarded))]
[assembly: GoFieldAccess(typeof(info))]
[assembly: GoFieldAccess(typeof(mark))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(point))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lengths.go", "lengths.cs", "ABAeooIACQqigoKUlOqCgoKClIKCgoKClIKCkpKUgoKClJSClJSCgoKCgoKCgoKCgoKCgoKClIKCgg==", "", "", "71=DeepEqual/3/4/1,DeepEqual/4/4/1;76=DeepEqual/3/4/1,DeepEqual/4/4/1;101=SliceOf/1/1/1,Zero/1/2/1,Interface/1/2/1,DeepEqual/3/4/1,TypeFor/1/1/2,MapOf/1/1/2,Zero/2/2/2,Interface/2/2/2,DeepEqual/4/4/2")]
[assembly: GoPositionMap("main.go", "main.cs", "ADZ0xAAPGoSCgoKCgpaCgoKCmIKCgpaCgoKCmIKCgoKCgoKCgpaCgoKCgoKCgoKWgoKCgoKCgpaCmoKCgoKCgoKCgoKCloKCgoKCgpiCgoKCgoKCgoKCgoKCAAEQgoKSgoKCgoKSgoKCAAIQgoKCgoKCgoKCgoKGgpIAARKCgoKCgoKCgoKYgoKCgoKCmIKCgpqCgoKagpqCgoKCgoKCmIKCgoKCgoKCgoKSlII=", "192-192:1;198-198:2;202-202:3;225-225:4;301-301:5")]
[assembly: GoPositionMap("state.go", "state.cs", "ABs2grKCgoKCgoKCgoKCgpSUkoKCgoKCgoKCgoKClJKCgoKClJKCgoKCgoKClJKCgoKClIIACRiCkqKCgoKCgoKogpKCgoKClIKCgg==", "79-79:1")]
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
    internal partial struct charData {}
    [GoBoxViews] internal partial struct counters {}
    [GoBoxViews] internal partial struct guarded {}
    internal partial struct hooks {}
    [GoBoxViews] internal partial struct info {}
    internal partial struct infoPtr {}
    internal partial struct listHolder {}
    [GoBoxViews] internal partial struct main_hold {}
    internal partial struct mark {}
    internal partial struct message {}
    internal partial struct myByte {}
    internal partial struct myBytes {}
    internal partial struct named {}
    internal partial struct namedAny {}
    internal partial struct namedSlices {}
    internal partial struct names {}
    internal partial struct node {}
    internal partial struct point {}
    internal partial struct recur {}
    internal partial struct rowHolder {}
    [GoValueClone("F")] internal partial struct sameZero_i<T> {}
    internal partial struct valueHolder {}
    internal partial struct wrap {}
    internal partial struct Δrecord {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸweak() => builtin.initPackage(typeof(weak_package));
    // </ImportInitializers>
}
