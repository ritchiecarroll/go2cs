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
using cmp = go.cmp_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f73652829206572726f727d", "closeIt_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b20636d702e4f7264657265647d", "htree_K")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b20636f6d70617261626c657d", "d_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b207e696e74207c207e737472696e677d", "L_K")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "ia_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b53697a65282920696e743b20537472696e67282920737472696e677d", "str_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b636d702e4f7264657265643b20666d742e537472696e6765727d", "sorted_T")]
[assembly: GoInlineConstraintLift("L", 0, "L_K")]
[assembly: GoInlineConstraintLift("Y", 0, "Y_T")]
[assembly: GoInlineConstraintLift("Z", 0, "Z_T")]
[assembly: GoInlineConstraintLift("big", 0, "L_K")]
[assembly: GoInlineConstraintLift("closeIt", 0, "closeIt_T")]
[assembly: GoInlineConstraintLift("d", 0, "d_T")]
[assembly: GoInlineConstraintLift("htree", 0, "htree_K")]
[assembly: GoInlineConstraintLift("ia", 0, "ia_T")]
[assembly: GoInlineConstraintLift("ib", 0, "ib_T")]
[assembly: GoInlineConstraintLift("sorted", 0, "sorted_T")]
[assembly: GoInlineConstraintLift("str", 0, "str_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(IX), typeof(L_K<IX>))]
[assembly: GoImplement(typeof(PX), typeof(Num<PX>))]
[assembly: GoImplement(typeof(PX), typeof(OrdStr<PX>))]
[assembly: GoImplement(typeof(hid), typeof(Num<hid>))]
[assembly: GoImplement(typeof(hid), typeof(OrdStr<hid>))]
[assembly: GoImplement(typeof(hid), typeof(go.ConstraintHandedOn.lib_package.Num<hid>))]
[assembly: GoImplement(typeof(hid), typeof(go.ConstraintHandedOn.lib_package.Ord<hid>))]
[assembly: GoImplement(typeof(hid), typeof(hnum<hid>))]
[assembly: GoImplement(typeof(hid), typeof(htree_K<hid>))]
[assembly: GoImplement(typeof(id), typeof(Num<id>))]
[assembly: GoImplement(typeof(id), typeof(OrdStr<id>))]
[assembly: GoImplement(typeof(id), typeof(sorted_T<id>))]
[assembly: GoImplement(typeof(mVal), typeof(mTyped<mVal>))]
[assembly: GoImplement(typeof(name), typeof(OrdStr<name>))]
[assembly: GoImplement(typeof(name), typeof(sorted_T<name>))]
[assembly: GoImplement(typeof(temp), typeof(Num<temp>))]
[assembly: GoImplement(typeof(temp), typeof(OrdStr<temp>))]
[assembly: GoImplement(typeof(temp), typeof(sorted_T<temp>))]
[assembly: GoImplement<HW, d_T>]
[assembly: GoImplement<HW, e1>]
[assembly: GoImplement<HW, hthree>]
[assembly: GoImplement<IX, Y_T>]
[assembly: GoImplement<IX, d_T>]
[assembly: GoImplement<PW, d_T>]
[assembly: GoImplement<PW, wide>]
[assembly: GoImplement<PX, str_T>]
[assembly: GoImplement<go.ConstraintHandedOn.sealed_package.S, go.ConstraintHandedOn.sealed_package.Pub>]
[assembly: GoImplement<go.ConstraintHandedOn.sealed_package.S, go.ConstraintHandedOn.sealed_package.Sealed>]
[assembly: GoImplement<hid, d_T>]
[assembly: GoImplement<hid, e2>]
[assembly: GoImplement<hid, hthree>]
[assembly: GoImplement<mVal, mBoth>]
[assembly: GoImplement<sorter<hid>, sort_package.Interface>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(conn))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("handed.go", "handed.cs", "ABQkgoKCgoKSgICiggAZJMCiwKKQgpDC6IKCggALDsKClJTCgpQAEBSggKKigtqQgpCCkJSCkoKCgoKCkpKCgoKCgoKCgoKCkoKCgoKCAA8UgpSQ+JCUwAAJAqiUkLiClA==")]
[assembly: GoPositionMap("inplace.go", "inplace.cs", "AAgU9JDCkAAOCMAADgzAABAOkIKogpSm")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwegoIADw7IgoKUlKIACAqQ+JCUkAAJDpCC0oKUlJAACRDSgpSktLS0lMKCgoK4goKCgqaCgpKSgpKSkoKClICS", "109-109:1")]
[assembly: GoPositionMap("merged.go", "merged.cs", "ABswgICigpSygoKCAAoUgoKU0oKmgoKCkpIADRKQwpCCkA==")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;
using cmp = go.cmp_package;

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
    internal partial interface closeIt_T {}
    internal partial interface d_T {}
    internal partial interface e1 {}
    internal partial interface e2 {}
    internal partial interface fresh<T> {}
    internal partial interface hboth {}
    internal partial interface hnum<ΔT> {}
    internal partial interface hthree {}
    internal partial interface htree_K<ΔT> {}
    internal partial interface mBoth {}
    internal partial interface mOne {}
    internal partial interface mTwo {}
    internal partial interface mTyped<ΔT> {}
    internal partial interface sorted_T<ΔT> {}
    internal partial interface str_T {}
    internal partial interface wide {}
    internal partial struct conn {}
    internal partial struct hid {}
    internal partial struct htree<K> {}
    internal partial struct id {}
    internal partial struct mVal {}
    internal partial struct name {}
    internal partial struct sorter<T> {}
    internal partial struct temp {}
    public partial interface L_K<ΔT> {}
    public partial interface Num<ΔT> {}
    public partial interface OrdStr<ΔT> {}
    public partial interface Y_T {}
    public partial interface Z_T {}
    public partial interface ia_T {}
    public partial interface ib_T {}
    public partial interface namer {}
    public partial struct Box<T> {}
    public partial struct HP {}
    public partial struct HW {}
    [GoValueClone("v")] public partial struct Hold<T> {}
    public partial struct IX {}
    public partial struct L<K> {}
    public partial struct PW {}
    public partial struct PX {}
    [GoValueClone("v")] public partial struct Str<T> {}
    [GoValueClone("v")] public partial struct Tree<K, V> {}
    [GoValueClone("v")] public partial struct Y<T> {}
    [GoValueClone("v")] public partial struct Z<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸConstraintHandedOnꓸlib() => builtin.initPackage(typeof(ConstraintHandedOn.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface d_TΔshape<T> { static abstract @string Name(T self); }
    internal interface freshΔshape<TΔself, T> : mOneΔshape<TΔself>, mTwoΔshape<TΔself> { new static abstract error Close(TΔself self); }
    internal interface mOneΔshape<T> { static abstract error Close(T self); static abstract nint One(T self); }
    internal interface mTwoΔshape<T> { static abstract error Close(T self); static abstract nint Two(T self); }
    internal readonly partial struct connжfreshΔshape : freshΔshape<ж<conn>, conn> { public static error Close(ж<conn> self) => self.Close(); public static nint One(ж<conn> self) => self.One(); public static nint Two(ж<conn> self) => self.Two(); }
    internal readonly partial struct d_TΔshapeOf<T> : d_TΔshape<T> where T : d_T { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct freshΔshapeOf<TΔself, T> : freshΔshape<TΔself, T> where TΔself : fresh<T> { public static error Close(TΔself self) => self.Close(); public static nint One(TΔself self) => self.One(); public static nint Two(TΔself self) => self.Two(); }
    internal readonly partial struct mOneΔshapeOf<T> : mOneΔshape<T> where T : mOne { public static error Close(T self) => self.Close(); public static nint One(T self) => self.One(); }
    internal readonly partial struct mTwoΔshapeOf<T> : mTwoΔshape<T> where T : mTwo { public static error Close(T self) => self.Close(); public static nint Two(T self) => self.Two(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.htree<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛhtree;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛhtree {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void put<K>(this ref htree<K> t, K k) where K : htree_K<K>, new() => main_package.put⁔<K>(ref t, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string /*s*/ str<K>(this ref htree<K> t) where K : htree_K<K>, new() => main_package.str⁔<K>(ref t);
}
// </MethodForwarders>
