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
using static go.AliasOverHiddenWitness.lib_package;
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
[assembly: GoTypeAlias("Gauge", "go.AliasOverHiddenWitness.lib_package.gauge")]
[assembly: GoTypeAlias("Int8Flag", "go.AliasOverHiddenWitness.lib_package.FlagBase<sbyte, go.AliasOverHiddenWitness.lib_package.IntegerConfig, go.AliasOverHiddenWitness.lib_package.intValue<sbyte>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.intValue<sbyte>, sbyte, go.AliasOverHiddenWitness.lib_package.IntegerConfig>>")]
[assembly: GoTypeAlias("IntFlag", "go.AliasOverHiddenWitness.lib_package.FlagBase<nint, go.AliasOverHiddenWitness.lib_package.IntegerConfig, go.AliasOverHiddenWitness.lib_package.intValue<nint>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.intValue<nint>, nint, go.AliasOverHiddenWitness.lib_package.IntegerConfig>>")]
[assembly: GoTypeAlias("Levels", "go.map<go.@string, go.AliasOverHiddenWitness.lib_package.level>")]
[assembly: GoTypeAlias("StringFlag", "go.AliasOverHiddenWitness.lib_package.FlagBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>")]
[assembly: GoTypeAlias("StringSlice", "go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>")]
[assembly: GoTypeAlias("StringSliceFlag", "go.AliasOverHiddenWitness.lib_package.FlagBase<go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig>>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(SliceBase<,,,>), typeof(Value), Pointer = true)]
[assembly: GoImplement(typeof(intValue<>), typeof(Value), Pointer = true)]
[assembly: GoImplement<stringValue, Value>(Pointer = true)]
[assembly: GoImplement<stringValue, ValueCreator<@string, StringConfig>>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ADRSkJSigoKUpqKClKagAAkeooKmlIKClIKmAAgOwoKmkJSigoKUgpSCppAAChTSgoKCgqaigoKClKaigoKUgpSCppDYlJq4mA==")]
// </GoSourcePositionMaps>

namespace go.AliasOverHiddenWitness;

using static go.AliasOverHiddenWitness.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Flag {}
    public partial interface Value {}
    public partial interface ValueCreator<T, C> {}
    [GoTypeArgs("T", "C", "VC")] [GoValueClone("Value", "Config", "creator")] public partial struct FlagBase<T, C, VC, VCΔValueCreator> {}
    public partial struct IntegerConfig {}
    [GoTypeArgs("T", "C", "VC")] public partial struct SliceBase<T, C, VC, VCΔValueCreator> {}
    public partial struct StringConfig {}
    public partial struct gauge {}
    public partial struct intValue<T> {}
    public partial struct level {}
    public partial struct stringValue {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ValueCreatorΔshape<TΔself, T, C> { static abstract Value Create(TΔself self, T p0, ж<T> p1, C p2); static abstract @string ΔToString(TΔself self, T p0); }
    public readonly partial struct ValueCreatorΔshapeDyn<TΔself, T, C> : ValueCreatorΔshape<TΔself, T, C> { static global::System.Func<TΔself, T, ж<T>, C, Value> ᴛCreate; public static Value Create(TΔself self, T p0, ж<T> p1, C p2) => global::go.golib.GoShapeWitness.Bind(ref ᴛCreate, typeof(TΔself), "Create")(self, p0, p1, p2); static global::System.Func<TΔself, T, @string> ᴛΔToString; public static @string ΔToString(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛΔToString, typeof(TΔself), "ΔToString")(self, p0); }
    public readonly partial struct ValueCreatorΔshapeOf<TΔself, T, C> : ValueCreatorΔshape<TΔself, T, C> where TΔself : ValueCreator<T, C> { public static Value Create(TΔself self, T p0, ж<T> p1, C p2) => self.Create(p0, p1, p2); public static @string ΔToString(TΔself self, T p0) => self.ΔToString(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.FlagBase<,,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFlagBase;
[GoMethodHost(typeof(lib_package.SliceBase<,,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSliceBase;
[GoMethodHost(typeof(lib_package.gauge)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛgauge;
[GoMethodHost(typeof(lib_package.intValue<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛintValue;
[GoMethodHost(typeof(lib_package.level)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛlevel;
[GoMethodHost(typeof(lib_package.stringValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛstringValue;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛFlagBase {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Names<T, C, VC, VCΔValueCreator>(this ref FlagBase<T, C, VC, VCΔValueCreator> f) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.Names⁔<T, C, VC, VCΔValueCreator>(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Set<T, C, VC, VCΔValueCreator>(this ref FlagBase<T, C, VC, VCΔValueCreator> f, @string s) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.Set⁔<T, C, VC, VCΔValueCreator>(ref f, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T Get<T, C, VC, VCΔValueCreator>(this ref FlagBase<T, C, VC, VCΔValueCreator> f) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.Get⁔<T, C, VC, VCΔValueCreator>(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Show<T, C, VC, VCΔValueCreator>(this ref FlagBase<T, C, VC, VCΔValueCreator> f) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.Show⁔<T, C, VC, VCΔValueCreator>(ref f);
}
partial class libᴛSliceBase {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static Value Create<T, C, VC, VCΔValueCreator>(this SliceBase<T, C, VC, VCΔValueCreator> s, slice<T> val, ж<slice<T>> Ꮡp, C c) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.Create⁔<T, C, VC, VCΔValueCreator>(s, val, Ꮡp, c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string ΔToString<T, C, VC, VCΔValueCreator>(this SliceBase<T, C, VC, VCΔValueCreator> s, slice<T> val) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.ΔToString⁔<T, C, VC, VCΔValueCreator>(s, val);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Set<T, C, VC, VCΔValueCreator>(this ref SliceBase<T, C, VC, VCΔValueCreator> s, @string val) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.Set⁔<T, C, VC, VCΔValueCreator>(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<T, C, VC, VCΔValueCreator>(this ref SliceBase<T, C, VC, VCΔValueCreator> s) where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C> => lib_package.String⁔<T, C, VC, VCΔValueCreator>(ref s);
}
partial class libᴛgauge {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref gauge g, @string s) => lib_package.Set⁔(ref g, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Show(this gauge g) => lib_package.Show⁔(g);
}
partial class libᴛintValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Value Create<T>(this intValue<T> i, T val, ж<T> Ꮡp, IntegerConfig c) where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() => lib_package.Create⁔<T>(i, val, Ꮡp, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ΔToString<T>(this intValue<T> i, T val) where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() => lib_package.ΔToString⁔<T>(i, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Set<T>(this ref intValue<T> i, @string s) where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() => lib_package.Set⁔<T>(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<T>(this ref intValue<T> i) where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() => lib_package.String⁔<T>(ref i);
}
partial class libᴛlevel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Show(this level l) => lib_package.Show⁔(l);
}
partial class libᴛstringValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Value Create(this stringValue s, @string val, ж<@string> Ꮡp, StringConfig c) => lib_package.Create⁔(s, val, Ꮡp, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ΔToString(this stringValue s, @string val) => lib_package.ΔToString⁔(s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Set(this ref stringValue s, @string val) => lib_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref stringValue s) => lib_package.String⁔(ref s);
}
// </MethodForwarders>
