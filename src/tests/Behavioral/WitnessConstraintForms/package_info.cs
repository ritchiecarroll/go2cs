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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "row_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b53697a65282920696e747d", "sizedOf_T")]
[assembly: GoInlineConstraintLift("again", 0, "again_T")]
[assembly: GoInlineConstraintLift("grow", 0, "grow_T")]
[assembly: GoInlineConstraintLift("row", 0, "row_T")]
[assembly: GoInlineConstraintLift("sizedOf", 0, "sizedOf_T")]
[assembly: GoInlineConstraintLift("steps", 1, "steps_M")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(again<,>), typeof(again_T))]
[assembly: GoImplement(typeof(again<,>), typeof(row_T))]
[assembly: GoImplement(typeof(again<,>), typeof(sizer))]
[assembly: GoImplement<city, fmt_package.Stringer>]
[assembly: GoImplement<city, go.WitnessConstraintForms.lib_package.Stringish>]
[assembly: GoImplement<city, sizedOf_T>]
[assembly: GoImplement<tag, go.WitnessConstraintForms.lib_package.Stringish>(ConstraintProxy = true)]
[assembly: GoImplement<word, again_T>]
[assembly: GoImplement<word, row_T>]
[assembly: GoImplement<word, sizer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(cache<>))]
[assembly: GoFieldAccess(typeof(filler<,>))]
[assembly: GoFieldAccess(typeof(sized))]
[assembly: GoFieldAccess(typeof(steps<,,>))]
[assembly: GoFieldAccess(typeof(up))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("foreign.go", "foreign.cs", "AAwWlMKCAAgKkJSCgg==")]
[assembly: GoPositionMap("generic.go", "generic.cs", "ABEaopSCpur4kPiQAAsIkNiCAAoSgvjCgpSmogANGgAICLKCgqaCgoKUgoKClIKClIKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwauAALCMKClAAMCpAADA6iguqAgOSigqaCgoKCgoKCgoKCgoKC")]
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
    internal partial interface again_T {}
    internal partial interface grow_T {}
    internal partial interface row_T {}
    internal partial interface setter<T> {}
    internal partial interface sizedOf_T {}
    internal partial interface sizer {}
    internal partial interface steps_M<T> {}
    internal partial interface store<K, V> {}
    [GoValueClone("val")] internal partial struct @ref<V> {}
    [GoTypeArgs("T")] [GoValueClone("one")] internal partial struct again<T, TΔagain_T> {}
    internal partial struct box<T> {}
    internal partial struct cache<V> {}
    internal partial struct city {}
    [GoTypeArgs("T", "*T")] internal partial struct filler<T, PΔsetter> {}
    [GoTypeArgs("K", "V", "S")] [GoValueClone("upper", "lower")] internal partial struct layered<K, V, S, SΔstore> {}
    [GoValueClone("val")] internal partial struct named<T> {}
    [GoTypeArgs("T")] internal partial struct rack<T, TΔsizer> {}
    [GoTypeArgs("T")] internal partial struct row<T, TΔrow_T> {}
    [GoTypeArgs("T")] internal partial struct shelf<T, TΔStringish> {}
    internal partial struct sized {}
    [GoValueClone("val")] internal partial struct sizedOf<T> {}
    internal partial struct sorted<T> {}
    [GoTypeArgs("T", "M")] [GoValueClone("m", "v")] internal partial struct steps<T, M, MΔsteps_M> {}
    internal partial struct tag {}
    internal partial struct up {}
    internal partial struct word {}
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
    internal interface again_TΔshape<T> { static abstract nint Len(T self); }
    internal interface row_TΔshape<T> { static abstract nint Len(T self); }
    internal interface setterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
    internal interface sizerΔshape<T> { static abstract nint Len(T self); }
    internal interface steps_MΔshape<TΔself, T> { static abstract T Move(TΔself self, T p0); }
    internal interface storeΔshape<T, K, V> { static abstract V Get(T self, K p0); static abstract void Put(T self, K p0, V p1); }
    internal readonly partial struct @refжsetterΔshape<V> : setterΔshape<ж<@ref<V>>, @ref<V>> { public static void Set(ж<@ref<V>> self, @string p0) => self.Set(p0); }
    internal readonly partial struct again_TΔshapeOf<T> : again_TΔshape<T> where T : again_T { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct boxжsizerΔshape<T> : sizerΔshape<ж<box<T>>> { public static nint Len(ж<box<T>> self) => self.Len(); }
    internal readonly partial struct cacheжstoreΔshape<V> : storeΔshape<ж<cache<V>>, @string, V> { public static V Get(ж<cache<V>> self, @string p0) => self.Get(p0); public static void Put(ж<cache<V>> self, @string p0, V p1) => self.Put(p0, p1); }
    internal readonly partial struct namedжsizerΔshape<T> : sizerΔshape<ж<named<T>>> where T : fmt_package.Stringer { public static nint Len(ж<named<T>> self) => self.Len(); }
    internal readonly partial struct row_TΔshapeOf<T> : row_TΔshape<T> where T : row_T { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct setterΔshapeOf<TΔself, T> : setterΔshape<TΔself, T> where TΔself : setter<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); }
    internal readonly partial struct sizedOfжsizerΔshape<T> : sizerΔshape<ж<sizedOf<T>>> where T : sizedOf_T { public static nint Len(ж<sizedOf<T>> self) => self.Len(); }
    internal readonly partial struct sizedжagain_TΔshape : again_TΔshape<ж<sized>> { public static nint Len(ж<sized> self) => self.Len(); }
    internal readonly partial struct sizedжrow_TΔshape : row_TΔshape<ж<sized>> { public static nint Len(ж<sized> self) => self.Len(); }
    internal readonly partial struct sizerΔshapeOf<T> : sizerΔshape<T> where T : sizer { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct sortedжsizerΔshape<T> : sizerΔshape<ж<sorted<T>>> where T : IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() { public static nint Len(ж<sorted<T>> self) => self.Len(); }
    internal readonly partial struct steps_MΔshapeOf<TΔself, T> : steps_MΔshape<TΔself, T> where TΔself : steps_M<T> { public static T Move(TΔself self, T p0) => self.Move(p0); }
    internal readonly partial struct storeΔshapeOf<T, K, V> : storeΔshape<T, K, V> where T : store<K, V> { public static V Get(T self, K p0) => self.Get(p0); public static void Put(T self, K p0, V p1) => self.Put(p0, p1); }
    internal readonly partial struct tagжlibꓸStringishΔshape : libꓸStringishΔshape<ж<tag>> { public static @string String(ж<tag> self) => self.String(); }
    internal readonly partial struct upжsteps_MΔshape : steps_MΔshape<ж<up>, nint> { public static nint Move(ж<up> self, nint p0) => self.Move(p0); }
    public interface libꓸStringishΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct libꓸStringishΔshapeOf<T> : libꓸStringishΔshape<T> where T : WitnessConstraintForms.lib_package.Stringish { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}
