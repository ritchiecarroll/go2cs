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
using iter = go.iter_package;
// </ImportedTypeAliases>

using go;
using static go.WitnessOperatorClause.store_package;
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

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("store.go", "store.cs", "ABckoJTiopKUpuKClKaglNKClKaygoKC3NKAgICAgpKQggAVIuKigrQ=", "45-51:1;55-57:1")]
// </GoSourcePositionMaps>

namespace go.WitnessOperatorClause;

using static go.WitnessOperatorClause.store_package;
using cmp = go.cmp_package;
using iter = go.iter_package;

[GoPackage("store")]
public static partial class store_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Keyer<K> {}
    public partial interface Measured<N> {}
    public partial interface Number<ΔT> {}
    [GoTypeArgs("K", "V")] public partial struct Store<K, V, VΔKeyer> {}
    [GoTypeArgs("N", "M")] public partial struct Total<N, M, MΔMeasured> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface KeyerΔshape<T, K> { static abstract K Key(T self); }
    public interface MeasuredΔshape<T, N> { static abstract N Scale(T self, N by); static abstract N Size(T self); }
    public readonly partial struct KeyerΔshapeDyn<T, K> : KeyerΔshape<T, K> { static global::System.Func<T, K> ᴛKey; public static K Key(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛKey, typeof(T), "Key")(self); }
    public readonly partial struct KeyerΔshapeOf<T, K> : KeyerΔshape<T, K> where T : Keyer<K> where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() { public static K Key(T self) => self.Key(); }
    public readonly partial struct MeasuredΔshapeDyn<T, N> : MeasuredΔshape<T, N> { static global::System.Func<T, N, N> ᴛScale; public static N Scale(T self, N by) => global::go.golib.GoShapeWitness.Bind(ref ᴛScale, typeof(T), "Scale")(self, by); static global::System.Func<T, N> ᴛSize; public static N Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct MeasuredΔshapeOf<T, N> : MeasuredΔshape<T, N> where T : Measured<N> where N : /* Number */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new() { public static N Scale(T self, N by) => self.Scale(by); public static N Size(T self) => self.Size(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(store_package.Store<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class storeᴛStore;
[GoMethodHost(typeof(store_package.Total<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class storeᴛTotal;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class storeᴛStore {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<Store<K, V, VΔKeyer>> Put<K, V, VΔKeyer>(this ж<Store<K, V, VΔKeyer>> Ꮡs, params variadic<V> vsʗp) where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() where VΔKeyer : struct, KeyerΔshape<V, K> => store_package.Put⁔<K, V, VΔKeyer>(Ꮡs, vsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V old, bool ok) Delete<K, V, VΔKeyer>(this ref Store<K, V, VΔKeyer> s, K k) where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() where VΔKeyer : struct, KeyerΔshape<V, K> => store_package.Delete⁔<K, V, VΔKeyer>(ref s, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<K> Keys<K, V, VΔKeyer>(this ref Store<K, V, VΔKeyer> s) where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() where VΔKeyer : struct, KeyerΔshape<V, K> => store_package.Keys⁔<K, V, VΔKeyer>(ref s);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static K /*k*/ Max<K, V, VΔKeyer>(this ref Store<K, V, VΔKeyer> s) where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() where VΔKeyer : struct, KeyerΔshape<V, K> => store_package.Max⁔<K, V, VΔKeyer>(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static iter.Seq2<K, V> All<K, V, VΔKeyer>(this ж<Store<K, V, VΔKeyer>> Ꮡs) where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() where VΔKeyer : struct, KeyerΔshape<V, K> => store_package.All⁔<K, V, VΔKeyer>(Ꮡs);
}
partial class storeᴛTotal {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<Total<N, M, MΔMeasured>> Add<N, M, MΔMeasured>(this ж<Total<N, M, MΔMeasured>> Ꮡt, params variadic<M> msʗp) where N : /* Number */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new() where MΔMeasured : struct, MeasuredΔshape<M, N> => store_package.Add⁔<N, M, MΔMeasured>(Ꮡt, msʗp);
}
// </MethodForwarders>
