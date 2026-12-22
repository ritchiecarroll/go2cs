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
[assembly: GoImplement<both<@string, @string>, ends<@string>>(Pointer = true, Closed = true)]
[assembly: GoImplement<both<nint, nint>, ends<nint>>(Pointer = true, Closed = true, Ordinal = 2)]
[assembly: GoImplement<cell<nint, @string>, counter>(Pointer = true, Closed = true)]
[assembly: GoImplement<cell<nint, bool>, counter>(Pointer = true, Closed = true, Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Counted, go.ClosedAdapterInstantiations.boxlib_package.Tagged<bool>>(Pointer = true)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Counted, go.ClosedAdapterInstantiations.boxlib_package.Tagged<nint>>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Entry<@string, bool>, go.ClosedAdapterInstantiations.boxlib_package.Keyed>]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Entry<@string, nint>, go.ClosedAdapterInstantiations.boxlib_package.Keyed>(Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Fixed<@string>, go.ClosedAdapterInstantiations.boxlib_package.Conv<@string, nint>>(Pointer = true)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Fixed<nint>, go.ClosedAdapterInstantiations.boxlib_package.Conv<nint, nint>>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Getter<slice<@string>>, lister<@string>>]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Getter<slice<nint>>, lister<nint>>(Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Ints, go.ClosedAdapterInstantiations.boxlib_package.Getter<slice<nint>>>]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Plain, go.ClosedAdapterInstantiations.boxlib_package.Tagged<bool>>]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Plain, go.ClosedAdapterInstantiations.boxlib_package.Tagged<nint>>(Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Same<@string, bool>, go.ClosedAdapterInstantiations.boxlib_package.Tagged<bool>>]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Same<nint, nint>, go.ClosedAdapterInstantiations.boxlib_package.Tagged<nint>>(Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Strings, go.ClosedAdapterInstantiations.boxlib_package.Getter<slice<@string>>>(Pointer = true)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Wrap<@string>, go.ClosedAdapterInstantiations.boxlib_package.Named>(Pointer = true)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Wrap<@string>, go.ClosedAdapterInstantiations.boxlib_package.Named>]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Wrap<nint>, go.ClosedAdapterInstantiations.boxlib_package.Named>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<go.ClosedAdapterInstantiations.boxlib_package.Wrap<nint>, go.ClosedAdapterInstantiations.boxlib_package.Named>(Ordinal = 2)]
[assembly: GoImplement<intFlag, target<nint>>(Pointer = true)]
[assembly: GoImplement<label, go.ClosedAdapterInstantiations.boxlib_package.Tagged<bool>>(Pointer = true)]
[assembly: GoImplement<label, go.ClosedAdapterInstantiations.boxlib_package.Tagged<nint>>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<pair<point, @string>, valuer>(Closed = true)]
[assembly: GoImplement<pair<point, bool>, valuer>(Pointer = true, Closed = true)]
[assembly: GoImplement<pair<point, nint>, valuer>(Closed = true, Ordinal = 2)]
[assembly: GoImplement<pair<point, nint>, valuer>(Pointer = true, Closed = true, Ordinal = 2)]
[assembly: GoImplement<sliceFlag<ж<floatFlag>, slice<float64>, float64, floatFlagжtargetΔshape>, target<float64>>(Pointer = true, Closed = true)]
[assembly: GoImplement<sliceFlag<ж<intFlag>, slice<nint>, nint, intFlagжtargetΔshape>, target<nint>>(Pointer = true, Closed = true, Ordinal = 2)]
[assembly: GoImplement<sliceFlag<ж<stringFlag>, slice<@string>, @string, stringFlagжtargetΔshape>, target<@string>>(Pointer = true, Closed = true, Ordinal = 3)]
[assembly: GoImplement<tagFunc, go.ClosedAdapterInstantiations.boxlib_package.Tagged<bool>>]
[assembly: GoImplement<tagFunc, go.ClosedAdapterInstantiations.boxlib_package.Tagged<nint>>(Ordinal = 2)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.ClosedAdapterInstantiations.boxlib_package.Counted))]
[assembly: GoFieldAccess(typeof(go.ClosedAdapterInstantiations.boxlib_package.Fixed<>))]
[assembly: GoFieldAccess(typeof(intFlag))]
[assembly: GoFieldAccess(typeof(label))]
[assembly: GoFieldAccess(typeof(multiInt))]
[assembly: GoFieldAccess(typeof(multiString))]
[assembly: GoFieldAccess(typeof(pair<,>))]
[assembly: GoFieldAccess(typeof(stringFlag))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABsuoJKwgKKg2IKC2IKC2IKCAAESgpaiggAPGgAKEgALGoKUAAkQgIDIlIKUpKSmpoKCgoKCgoKUgoKUroKmloKCgoKWgpSCgpSCgoKUroKmgpaCgpaCgoKClIKUgoKWgoKClIKCgpSCgoKUgoKC", "218-218:1")]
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
    internal partial interface counter {}
    internal partial interface ends<T> {}
    internal partial interface lister<E> {}
    internal partial interface target<E> {}
    internal partial interface valuer {}
    [GoValueClone("k", "v")] internal partial struct both<K, V> {}
    [GoValueClone("v", "u")] internal partial struct cell<T, U> {}
    internal partial struct floatFlag {}
    internal partial struct intFlag {}
    internal partial struct label {}
    [GoValueClone("a", "b")] internal partial struct pair<T, U> {}
    internal partial struct point {}
    [GoTypeArgs("T", "S", "E")] [GoValueClone("inner")] internal partial struct sliceFlag<T, S, E, TΔtarget> {}
    internal partial struct stringFlag {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface targetΔshape<T, E> { static abstract slice<E> Get(T self); static abstract @string Name(T self); static abstract void SetValue(T self, slice<E> Δslice); }
    internal readonly partial struct floatFlagжtargetΔshape : targetΔshape<ж<floatFlag>, float64> { public static slice<float64> Get(ж<floatFlag> self) => self.Get(); public static @string Name(ж<floatFlag> self) => self.Name(); public static void SetValue(ж<floatFlag> self, slice<float64> Δslice) => self.SetValue(Δslice); }
    internal readonly partial struct intFlagжtargetΔshape : targetΔshape<ж<intFlag>, nint> { public static slice<nint> Get(ж<intFlag> self) => self.Get(); public static @string Name(ж<intFlag> self) => self.Name(); public static void SetValue(ж<intFlag> self, slice<nint> Δslice) => self.SetValue(Δslice); }
    internal readonly partial struct stringFlagжtargetΔshape : targetΔshape<ж<stringFlag>, @string> { public static slice<@string> Get(ж<stringFlag> self) => self.Get(); public static @string Name(ж<stringFlag> self) => self.Name(); public static void SetValue(ж<stringFlag> self, slice<@string> Δslice) => self.SetValue(Δslice); }
    internal readonly partial struct targetΔshapeOf<T, E> : targetΔshape<T, E> where T : target<E> { public static slice<E> Get(T self) => self.Get(); public static @string Name(T self) => self.Name(); public static void SetValue(T self, slice<E> Δslice) => self.SetValue(Δslice); }
    // </ShapeWitnesses>
}
