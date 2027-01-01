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
using kinds = go.TermMethodForeignType.kinds_package;
// </ImportedTypeAliases>

using go;
using static go.TermMethodForeignType.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b207e5b335d696e747d", "Third_A")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b207e5b5d457d", "Items_S")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b207e6d61705b4b5d567d", "Keys_M")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b207e737472696e67207c207e5b5d627974657d", "Bytes_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b54657874282920737472696e673b205465726d4d6574686f64466f726569676e547970652f6b696e64732e446174653332207c205465726d4d6574686f64466f726569676e547970652f6b696e64732e4461746536347d", "dateArray_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b636f6d70617261626c653b205465726d4d6574686f64466f726569676e547970652f6c69622e6e616d65647d", "Set_K")]
[assembly: GoDynamicTypeLift("696e746572666163657b7e696e74207c207e696e7436343b205465726d4d6574686f64466f726569676e547970652f6c69622e6e616d65647d", "Best_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b7e696e7436343b20666d742e537472696e6765727d", "Shown_T")]
[assembly: GoInlineConstraintLift("Best", 0, "Best_T")]
[assembly: GoInlineConstraintLift("Bytes", 0, "Bytes_T")]
[assembly: GoInlineConstraintLift("Items", 0, "Items_S")]
[assembly: GoInlineConstraintLift("Keys", 0, "Keys_M")]
[assembly: GoInlineConstraintLift("Pair", 0, "Pair_T")]
[assembly: GoInlineConstraintLift("Set", 0, "Set_K")]
[assembly: GoInlineConstraintLift("Shown", 0, "Shown_T")]
[assembly: GoInlineConstraintLift("Third", 0, "Third_A")]
[assembly: GoInlineConstraintLift("Unused", 0, "Shown_T")]
[assembly: GoInlineConstraintLift("baseBuilder", 0, "baseDecimal_T")]
[assembly: GoInlineConstraintLift("baseDecimal", 0, "baseDecimal_T")]
[assembly: GoInlineConstraintLift("dateArray", 0, "dateArray_T")]
[assembly: GoInlineConstraintLift("equal", 0, "baseDecimal_T")]
[assembly: GoInlineConstraintLift("newDecimal", 0, "baseDecimal_T")]
[assembly: GoTypeAlias("Date64", "go.TermMethodForeignType.lib_package.dateArray<go.TermMethodForeignType.kinds_package.Date64, go.TermMethodForeignType.lib_package.dateArray_TΔshapeDyn<go.TermMethodForeignType.kinds_package.Date64>>")]
[assembly: GoTypeAlias("Decimal128", "go.TermMethodForeignType.lib_package.baseDecimal<go.TermMethodForeignType.kinds_package.Dec128, go.TermMethodForeignType.lib_package.baseDecimal_TΔshapeDyn<go.TermMethodForeignType.kinds_package.Dec128, go.TermMethodForeignType.kinds_package.Dec128>>")]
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
[assembly: GoFieldAccess(typeof(baseDecimal<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "ABwgoJSglNKClO6gpKAAEA64goKm0oKUprAACgS4goKm7qCkoKSClKSU6pQACRSygqag2AAOFrioqAAIBrgACAa4gqKUAAgGuIIACAbYACImoJSgAAgIoJTSgpQACQa4gpSm4oKUAAwQ4KTg")]
// </GoSourcePositionMaps>

namespace go.TermMethodForeignType;

using static go.TermMethodForeignType.lib_package;
using kinds = go.TermMethodForeignType.kinds_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface whole<ΔT> {}
    [GoTypeArgs("T")] [GoValueClone("sum")] internal partial struct baseBuilder<T, TΔbaseDecimal_T> {}
    internal partial struct builder {}
    public partial interface Best_T<ΔT> {}
    public partial interface Builder {}
    public partial interface Bytes_T<ΔT> {}
    public partial interface Items_S<ΔT> {}
    public partial interface Keys_M<ΔT> {}
    public partial interface Pair_T<T> {}
    public partial interface Set_K {}
    public partial interface Shown_T<ΔT> {}
    public partial interface Third_A<ΔT> {}
    public partial interface baseDecimal_T<T> {}
    public partial interface counted<ΔT> {}
    public partial interface dateArray_T<ΔT> {}
    public partial interface equal_type<T> {}
    public partial interface named {}
    public partial struct Date32 {}
    public partial struct Dec128Builder {}
    public partial struct Decimal32 {}
    [GoTypeArgs("T")] public partial struct Pair<T, TΔPair_T> {}
    [GoTypeArgs("K", "V")] public partial struct Set<K, V, KΔSet_K, VΔcounted> {}
    [GoTypeArgs("T")] public partial struct Tally<T, TΔcounted> {}
    [GoTypeArgs("T")] public partial struct baseDecimal<T, TΔbaseDecimal_T> {}
    [GoTypeArgs("T")] public partial struct dateArray<T, TΔdateArray_T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸTermMethodForeignTypeꓸkinds() => builtin.initPackage(typeof(go.TermMethodForeignType.kinds_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface Best_TΔshape<T> : namedΔshape<T> {  }
    public interface Bytes_TΔshape<T> { static abstract @string Name(T self); }
    public interface Items_SΔshape<T> { static abstract @string Name(T self); }
    public interface Keys_MΔshape<T> { static abstract @string Name(T self); }
    public interface Pair_TΔshape<TΔself, T> : namedΔshape<TΔself> { static abstract T Next(TΔself self, T p0); }
    public interface Set_KΔshape<T> : namedΔshape<T> {  }
    public interface Shown_TΔshape<T> { static abstract @string String(T self); }
    public interface Third_AΔshape<T> { static abstract @string Name(T self); }
    public interface baseDecimal_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract bool Less(TΔself self, T p0); static abstract @string String(TΔself self); }
    public interface countedΔshape<T> : namedΔshape<T> { static abstract nint Count(T self); }
    public interface dateArray_TΔshape<T> { static abstract @string Text(T self); }
    public interface namedΔshape<T> { static abstract @string Name(T self); }
    public readonly partial struct Best_TΔshapeDyn<T> : Best_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Best_TΔshapeOf<T> : Best_TΔshape<T> where T : Best_T<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct Best_TΔshapeViacounted<T, W> : Best_TΔshape<T> where W : struct, countedΔshape<T> { public static @string Name(T self) => W.Name(self); }
    public readonly partial struct Bytes_TΔshapeDyn<T> : Bytes_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Bytes_TΔshapeOf<T> : Bytes_TΔshape<T> where T : Bytes_T<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct Items_SΔshapeDyn<T> : Items_SΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Items_SΔshapeOf<T> : Items_SΔshape<T> where T : Items_S<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct Keys_MΔshapeDyn<T> : Keys_MΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Keys_MΔshapeOf<T> : Keys_MΔshape<T> where T : Keys_M<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct Pair_TΔshapeDyn<TΔself, T> : Pair_TΔshape<TΔself, T> { static global::System.Func<TΔself, @string> ᴛName; public static @string Name(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(TΔself), "Name")(self); static global::System.Func<TΔself, T, T> ᴛNext; public static T Next(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(TΔself), "Next")(self, p0); }
    public readonly partial struct Pair_TΔshapeOf<TΔself, T> : Pair_TΔshape<TΔself, T> where TΔself : Pair_T<T> { public static @string Name(TΔself self) => self.Name(); public static T Next(TΔself self, T p0) => self.Next(p0); }
    public readonly partial struct Set_KΔshapeDyn<T> : Set_KΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Set_KΔshapeOf<T> : Set_KΔshape<T> where T : Set_K { public static @string Name(T self) => self.Name(); }
    public readonly partial struct Shown_TΔshapeDyn<T> : Shown_TΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct Shown_TΔshapeOf<T> : Shown_TΔshape<T> where T : Shown_T<T> { public static @string String(T self) => self.String(); }
    public readonly partial struct Third_AΔshapeDyn<T> : Third_AΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Third_AΔshapeOf<T> : Third_AΔshape<T> where T : Third_A<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct baseDecimal_TΔshapeDyn<TΔself, T> : baseDecimal_TΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛAdd; public static T Add(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛAdd, typeof(TΔself), "Add")(self, p0); static global::System.Func<TΔself, T, bool> ᴛLess; public static bool Less(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLess, typeof(TΔself), "Less")(self, p0); static global::System.Func<TΔself, @string> ᴛString; public static @string String(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(TΔself), "String")(self); }
    public readonly partial struct baseDecimal_TΔshapeOf<TΔself, T> : baseDecimal_TΔshape<TΔself, T> where TΔself : baseDecimal_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static bool Less(TΔself self, T p0) => self.Less(p0); public static @string String(TΔself self) => self.String(); }
    public readonly partial struct countedΔshapeDyn<T> : countedΔshape<T> { static global::System.Func<T, nint> ᴛCount; public static nint Count(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛCount, typeof(T), "Count")(self); static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct countedΔshapeOf<T> : countedΔshape<T> where T : counted<T> { public static nint Count(T self) => self.Count(); public static @string Name(T self) => self.Name(); }
    public readonly partial struct dateArray_TΔshapeDyn<T> : dateArray_TΔshape<T> { static global::System.Func<T, @string> ᴛText; public static @string Text(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛText, typeof(T), "Text")(self); }
    public readonly partial struct dateArray_TΔshapeOf<T> : dateArray_TΔshape<T> where T : dateArray_T<T> { public static @string Text(T self) => self.Text(); }
    public readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPair;
[GoMethodHost(typeof(lib_package.Set<,,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSet;
[GoMethodHost(typeof(lib_package.Tally<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTally;
[GoMethodHost(typeof(lib_package.baseBuilder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛbaseBuilder;
[GoMethodHost(typeof(lib_package.baseDecimal<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛbaseDecimal;
[GoMethodHost(typeof(lib_package.builder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛbuilder;
[GoMethodHost(typeof(lib_package.dateArray<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛdateArray;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛPair {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T Sum<T, TΔPair_T>(this Pair<T, TΔPair_T> p) where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔPair_T : struct, Pair_TΔshape<T, T> => lib_package.Sum⁔<T, TΔPair_T>(p);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Text<T, TΔPair_T>(this Pair<T, TΔPair_T> p) where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔPair_T : struct, Pair_TΔshape<T, T> => lib_package.Text⁔<T, TΔPair_T>(p);
}
partial class libᴛSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Put<K, V, KΔSet_K, VΔcounted>(this Set<K, V, KΔSet_K, VΔcounted> s, K k, V v) where V : /* whole */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IModulusOperators<V, V, V>, IBitwiseOperators<V, V, V>, IShiftOperators<V, int, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new() where KΔSet_K : struct, Set_KΔshape<K> where VΔcounted : struct, countedΔshape<V> => lib_package.Put⁔<K, V, KΔSet_K, VΔcounted>(s, k, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Text<K, V, KΔSet_K, VΔcounted>(this Set<K, V, KΔSet_K, VΔcounted> s, K k) where V : /* whole */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IModulusOperators<V, V, V>, IBitwiseOperators<V, V, V>, IShiftOperators<V, int, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new() where KΔSet_K : struct, Set_KΔshape<K> where VΔcounted : struct, countedΔshape<V> => lib_package.Text⁔<K, V, KΔSet_K, VΔcounted>(s, k);
}
partial class libᴛTally {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add<T, TΔcounted>(this ref Tally<T, TΔcounted> t, T v) where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔcounted : struct, countedΔshape<T> => lib_package.Add⁔<T, TΔcounted>(ref t, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T /*n*/ Total<T, TΔcounted>(this ref Tally<T, TΔcounted> t) where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔcounted : struct, countedΔshape<T> => lib_package.Total⁔<T, TΔcounted>(ref t);
}
partial class libᴛbaseBuilder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Append<T, TΔbaseDecimal_T>(this ref baseBuilder<T, TΔbaseDecimal_T> b, T v) where T : /* kinds.Decimals = Dec32 | Dec128 */ new() where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T> => lib_package.Append⁔<T, TΔbaseDecimal_T>(ref b, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Text<T, TΔbaseDecimal_T>(this ref baseBuilder<T, TΔbaseDecimal_T> b) where T : /* kinds.Decimals = Dec32 | Dec128 */ new() where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T> => lib_package.Text⁔<T, TΔbaseDecimal_T>(ref b);
}
partial class libᴛbaseDecimal {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T /*t*/ Total<T, TΔbaseDecimal_T>(this ref baseDecimal<T, TΔbaseDecimal_T> a) where T : /* kinds.Decimals = Dec32 | Dec128 */ new() where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T> => lib_package.Total⁔<T, TΔbaseDecimal_T>(ref a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<T, TΔbaseDecimal_T>(this ref baseDecimal<T, TΔbaseDecimal_T> a) where T : /* kinds.Decimals = Dec32 | Dec128 */ new() where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T> => lib_package.String⁔<T, TΔbaseDecimal_T>(ref a);
}
partial class libᴛbuilder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Retain(this ref builder b) => lib_package.Retain⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref builder b) => lib_package.Len⁔(ref b);
}
partial class libᴛdateArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T Value<T, TΔdateArray_T>(this ref dateArray<T, TΔdateArray_T> a, nint i) where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔdateArray_T : struct, dateArray_TΔshape<T> => lib_package.Value⁔<T, TΔdateArray_T>(ref a, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string ValueStr<T, TΔdateArray_T>(this ref dateArray<T, TΔdateArray_T> a, nint i) where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔdateArray_T : struct, dateArray_TΔshape<T> => lib_package.ValueStr⁔<T, TΔdateArray_T>(ref a, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T /*s*/ Sum<T, TΔdateArray_T>(this ref dateArray<T, TΔdateArray_T> a) where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔdateArray_T : struct, dateArray_TΔshape<T> => lib_package.Sum⁔<T, TΔdateArray_T>(ref a);
}
// </MethodForwarders>
