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
using static go.GenericHomePairs.lib_package;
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
[assembly: GoImplement(typeof(Flip<,,>), typeof(Merger<>), InterfaceArguments = new[] { 0 })]
[assembly: GoImplement(typeof(Last<>), typeof(Merger<>))]
[assembly: GoImplement(typeof(Named<>), typeof(Both<>))]
[assembly: GoImplement(typeof(Named<>), typeof(Lister<>))]
[assembly: GoImplement(typeof(Named<>), typeof(Plain))]
[assembly: GoImplement(typeof(Pair<,>), typeof(Keyed<,>), InterfaceArguments = new[] { 1, 0 })]
[assembly: GoImplement(typeof(Seq<>), typeof(Both<>))]
[assembly: GoImplement(typeof(Seq<>), typeof(Lister<>))]
[assembly: GoImplement(typeof(Seq<>), typeof(Plain))]
[assembly: GoImplement(typeof(Tag<>), typeof(Plain))]
[assembly: GoImplement<Add, Merger<nint>>]
[assembly: GoImplement<Counter, Plain>(Pointer = true)]
[assembly: GoImplement<Pick, Merger<ж<Node>>>]
[assembly: GoImplement<Words, Lister<@string>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "ACVAyrKClOyg2qAACAqQyoKCgqKmAAcSupSUuJQAChaU0oKClKaQlNKClKbApMKCgoKUgrKUgg==")]
// </GoSourcePositionMaps>

namespace go.GenericHomePairs;

using static go.GenericHomePairs.lib_package;

[GoPackage("lib", ImportPath = "go2cs/GenericHomePairs/lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Both<T> {}
    public partial interface Keyed<K, V> {}
    public partial interface Lister<T> {}
    public partial interface Merger<E> {}
    public partial interface Plain {}
    public partial struct Add {}
    public partial struct Counter {}
    [GoTypeArgs("E", "L")] [GoValueClone("l")] public partial struct Flip<E, L, LΔMerger> {}
    public partial struct Last<E> {}
    public partial struct Maps<K, V> {}
    public partial struct Named<T> {}
    public partial struct Node {}
    [GoValueClone("ΔV", "ΔK")] public partial struct Pair<V, K> {}
    public partial struct Pick {}
    public partial struct Seq<T> {}
    [GoValueClone("ΔK")] public partial struct Tag<K> {}
    public partial struct Words {}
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

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface KeyedΔshape<T, K, V> { static abstract (K, V) Entry(T self); }
    public interface MergerΔshape<T, E> { static abstract E Merge(T self, E a, E b); }
    public readonly partial struct KeyedΔshapeDyn<T, K, V> : KeyedΔshape<T, K, V> { static global::System.Func<T, (K, V)> ᴛEntry; public static (K, V) Entry(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛEntry, typeof(T), "Entry")(self); }
    public readonly partial struct KeyedΔshapeOf<T, K, V> : KeyedΔshape<T, K, V> where T : Keyed<K, V> { public static (K, V) Entry(T self) => self.Entry(); }
    public readonly partial struct MergerΔshapeDyn<T, E> : MergerΔshape<T, E> { static global::System.Func<T, E, E, E> ᴛMerge; public static E Merge(T self, E a, E b) => global::go.golib.GoShapeWitness.Bind(ref ᴛMerge, typeof(T), "Merge")(self, a, b); }
    public readonly partial struct MergerΔshapeOf<T, E> : MergerΔshape<T, E> where T : Merger<E> { public static E Merge(T self, E a, E b) => self.Merge(a, b); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Add)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛAdd;
[GoMethodHost(typeof(lib_package.Counter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCounter;
[GoMethodHost(typeof(lib_package.Flip<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFlip;
[GoMethodHost(typeof(lib_package.Last<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLast;
[GoMethodHost(typeof(lib_package.Maps<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMaps;
[GoMethodHost(typeof(lib_package.Pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPair;
[GoMethodHost(typeof(lib_package.Pick)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPick;
[GoMethodHost(typeof(lib_package.Seq<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSeq;
[GoMethodHost(typeof(lib_package.Tag<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTag;
[GoMethodHost(typeof(lib_package.Words)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛWords;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛAdd {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Merge(this Add _, nint a, nint b) => lib_package.Merge⁔(_, a, b);
}
partial class libᴛCounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Counter c) => lib_package.Name⁔(ref c);
}
partial class libᴛFlip {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static E Merge<E, L, LΔMerger>(this Flip<E, L, LΔMerger> f, E a, E b) where LΔMerger : struct, MergerΔshape<L, E> => lib_package.Merge⁔<E, L, LΔMerger>(f, a, b);
}
partial class libᴛLast {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static E Merge<E>(this Last<E> _, E a, E b) => lib_package.Merge⁔<E>(_, a, b);
}
partial class libᴛMaps {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<K, V> Merge<K, V>(this Maps<K, V> _, map<K, V> a, map<K, V> b) => lib_package.Merge⁔<K, V>(_, a, b);
}
partial class libᴛPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (K, V) Entry<V, K>(this Pair<V, K> p) => lib_package.Entry⁔<V, K>(p);
}
partial class libᴛPick {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Node> Merge(this Pick _, ж<Node> Ꮡa, ж<Node> Ꮡb) => lib_package.Merge⁔(_, Ꮡa, Ꮡb);
}
partial class libᴛSeq {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<T>(this Seq<T> s) => lib_package.Len⁔<T>(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T At<T>(this Seq<T> s, nint i) => lib_package.At⁔<T>(s, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name<T>(this Seq<T> s) => lib_package.Name⁔<T>(s);
}
partial class libᴛTag {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name<K>(this Tag<K> t) => lib_package.Name⁔<K>(t);
}
partial class libᴛWords {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this Words w) => lib_package.Len⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string At(this Words w, nint i) => lib_package.At⁔(w, i);
}
// </MethodForwarders>
