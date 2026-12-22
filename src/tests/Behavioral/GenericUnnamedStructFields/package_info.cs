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
[assembly: GoDynamicTypeLift("7374727563747b4b20413b205620427d", "Put_type")]
[assembly: GoDynamicTypeLift("7374727563747b4b20423b205620417d", "paired_type")]
[assembly: GoDynamicTypeLift("7374727563747b4b204b3b205620567d", "Pair_E")]
[assembly: GoDynamicTypeLift("7374727563747b5820427d", "Holder_F")]
[assembly: GoDynamicTypeLift("7374727563747b5820547d", "inner_F")]
[assembly: GoDynamicTypeLift("7374727563747b61205b335d567d", "Pair_arr")]
[assembly: GoDynamicTypeLift("7374727563747b662066756e63285629204b7d", "Pair_fn")]
[assembly: GoDynamicTypeLift("7374727563747b6b204b3b207620567d", "Cache_head")]
[assembly: GoDynamicTypeLift("7374727563747b6b204b7d", "Cache_deep_inner")]
[assembly: GoDynamicTypeLift("7374727563747b6e20696e743b20696e6e6572207374727563747b6b204b7d7d", "Cache_deep")]
[assembly: GoDynamicTypeLift("7374727563747b6e20696e747d", "Cache_plain")]
[assembly: GoDynamicTypeLift("7374727563747b732047656e65726963556e6e616d65645374727563744669656c64732e5365745b4b5d7d", "Pair_S")]
[assembly: GoDynamicTypeLift("7374727563747b73756d204e3b206e20696e747d", "Stat_acc")]
[assembly: GoDynamicTypeLift("7374727563747b7620543b20617420696e747d", "newQueue_type")]
[assembly: GoDynamicTypeLift("7374727563747b7620547d", "Queue_last")]
[assembly: GoDynamicTypeLift("7374727563747b7620563b206869747320696e747d", "Cache_entries")]
[assembly: GoDynamicTypeLift("7374727563747b7620567d", "Cache_pair")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<Put_type<A, B>, Put_type>]
[assembly: GoImplicitConv<newQueue_type<T>, newQueue_type>]
[assembly: GoImplicitConv<paired_type<A, B>, paired_type>]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Holder<,>))]
[assembly: GoFieldAccess(typeof(Pair<,>))]
[assembly: GoFieldAccess(typeof(Queue<>))]
[assembly: GoFieldAccess(typeof(go.GenericUnnamedStructFields.tablelib_package.Table<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("above.go", "above.cs", "AAkKsoKI")]
[assembly: GoPositionMap("main.go", "main.cs", "AA4cgoKIAAwWooiCpoKCACYqsoKsgoKCgoiCgoKmgoIACxKCgoIAMUCggPayiIKUgoKCgoKIgqaIiIKSpoLuogATFIKCgoKCgoKUgoKSgoKClIKCgpSCgoKClIKCgoKUgoKCpoKCgoCSlIKCgpKSlIKCgoKClIKCgoI=", "144-144:1;164-164:1;193-193:1;230-230:1")]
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
    [GoValueClone("K", "V")] internal partial struct Put_type<A, B> {}
    [GoValueClone("F")] internal partial struct inner<T> {}
    [GoValueClone("X")] internal partial struct inner_F {}
    [GoValueClone("X")] internal partial struct link_o<T> {}
    [GoValueClone("v")] internal partial struct newQueue_type<T> {}
    [GoBoxViews] [GoValueClone("inner")] internal partial struct outer<T> {}
    [GoValueClone("K", "V")] internal partial struct paired_type<A, B> {}
    public partial interface Num<ΔT> {}
    [GoValueClone("pair", "deep")] public partial struct Cache<K, V> {}
    [GoValueClone("inner")] public partial struct Cache_deep {}
    [GoValueClone("k")] public partial struct Cache_deep_inner {}
    [GoValueClone("v")] public partial struct Cache_entries {}
    [GoValueClone("k", "v")] public partial struct Cache_head {}
    [GoValueClone("v")] public partial struct Cache_pair {}
    public partial struct Cache_plain {}
    [GoBoxViews] [GoValueClone("F", "G")] public partial struct Holder<A, B> {}
    [GoValueClone("X")] public partial struct Holder_F {}
    [GoValueClone("arr")] public partial struct Pair<K, V> {}
    [GoValueClone("ΔK", "ΔV")] public partial struct Pair_E {}
    public partial struct Pair_S {}
    [GoValueClone("a")] public partial struct Pair_arr {}
    public partial struct Pair_fn {}
    [GoValueClone("last")] public partial struct Queue<T> {}
    [GoValueClone("v")] public partial struct Queue_last {}
    public partial struct Set<K> {}
    public partial struct Stat<N> {}
    public partial struct Stat_acc {}
    [GoValueClone("E")] public partial struct Swapped<V, K> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.Swapped<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛSwapped;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛSwapped {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set<V, K>(this ref Swapped<V, K> s, K k, V v) => main_package.Set⁔<V, K>(ref s, k, v);
}
// </MethodForwarders>
