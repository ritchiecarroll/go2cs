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
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "Δtypeᴛ8")]
[assembly: GoTypeAlias("Alias", "go.GenericNamedPointers.lib_package.Ref<go.@string>")]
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
[assembly: GoFieldAccess(typeof(box<>))]
[assembly: GoFieldAccess(typeof(go.GenericNamedPointers.lib_package.PairRef<,>))]
[assembly: GoFieldAccess(typeof(inner_ep<,>))]
[assembly: GoFieldAccess(typeof(link<>))]
[assembly: GoFieldAccess(typeof(pairRef))]
[assembly: GoFieldAccess(typeof(pointRef))]
[assembly: GoFieldAccess(typeof(tree<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("foreign.go", "foreign.cs", "ABYogoKUgoIABxKUoKSigqaCgoKSlIKCgpSCgoKCgoKCgpSCgoKUgoKCgJKUgoKClIKClIKCgpSSgoKUgoKUpIKCgoKUgoKCgoKCgoKCgoCCpII=", "73-73:1;95-95:2")]
[assembly: GoPositionMap("main.go", "main.cs", "ACVSwoKmppSigqamoIDGgsiCyKKEgoIACQaCjIKCAAgKgqiCgoKCgpKSlIKCgoKCgoKUgoKUgoKCgpSCgoKCgoKCgoKCgoKClIKUgqKkgpSCgoKCgoKUlLS0toKCgoK0goKCgpSCgoCSgoKCgg==", "182-186:1;183-183:1.1", "", "211=Invoke/1/1/4", "", "212:46,213:13")]
[assembly: GoPositionMap("unnamed.go", "unnamed.cs", "AD9OABEagqyUlPSChIKmgoKCgoKIgoKCgoiCgoKCgoKClIKCgoKCgoKCgpSCgoKkiIiUgoKUioKClIiCgpSIgpSCgpSCgoKUgoKCgoI=")]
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
    internal partial interface num<ΔT> {}
    [GoValueClone("B")] internal partial struct @base<T> {}
    internal partial struct @ref<T> {}
    internal partial struct again<T> {}
    internal partial struct block<T> {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct branch<K, V> {}
    internal partial struct byName<K> {}
    internal partial struct cell<T> {}
    internal partial struct cells<T> {}
    internal partial struct count<N> {}
    internal partial struct embeds<T> {}
    internal partial struct entry<K, V> {}
    internal partial struct flag {}
    internal partial struct fun<T> {}
    [GoLocalName("local")] internal partial struct inFunction_local<T> {}
    [GoValueClone("v")] internal partial struct inFunction_type<T> {}
    [GoLocalName("entry")] [GoValueClone("k", "v")] internal partial struct inner_entry<K, V> {}
    [GoLocalName("ep")] internal partial struct inner_ep<K, V> {}
    internal partial struct link<T> {}
    internal partial struct list<T> {}
    [GoLocalName("ptr")] internal partial struct localLive_ptr<T> {}
    [GoLocalName("ptr")] internal partial struct local_ptr<T> {}
    [GoLocalName("pt")] internal partial struct named_pt<T> {}
    [GoValueClone("val")] internal partial struct node<T> {}
    internal partial struct other<U> {}
    internal partial struct own<T> {}
    internal partial struct pair {}
    internal partial struct pairRef {}
    internal partial struct plain<T> {}
    internal partial struct point {}
    internal partial struct pointRef {}
    internal partial struct sameName<V> {}
    internal partial struct self<T> {}
    internal partial struct table<K, V> {}
    internal partial struct tagOnly<T> {}
    internal partial struct tagged<K, V> {}
    [GoValueClone("val")] internal partial struct tree<T> {}
    internal partial struct twice<T> {}
    [GoLocalName("vp")] internal partial struct typed_vp<T> {}
    public partial struct chained<T> {}
    [GoValueClone("A", "B")] public partial struct typeᴛ5_Inner<V> {}
    [GoValueClone("Key", "Val")] public partial struct Δtype<K, V> {}
    [GoValueClone("Val")] public partial struct Δtypeᴛ1<T> {}
    [GoValueClone("ΔV")] public partial struct Δtypeᴛ2<T> {}
    [GoValueClone("A")] public partial struct Δtypeᴛ3<T> {}
    [GoValueClone("Name")] public partial struct Δtypeᴛ4<K> {}
    [GoValueClone("Key", "Inner")] public partial struct Δtypeᴛ5<K, V> {}
    [GoValueClone("V")] public partial struct Δtypeᴛ6<T> {}
    [GoBoxViews] [GoValueClone("@base")] public partial struct Δtypeᴛ7<T> {}
    public partial struct Δtypeᴛ8 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.@base<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbase;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbase {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T get<T>(this ref @base<T> b) => main_package.get⁔<T>(ref b);
}
// </MethodForwarders>
