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
[assembly: GoImplement(typeof(go.main_package.Action<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.ArraySegment<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.Comparison<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Converter<,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.EventHandler<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Func<,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IAdditionOperators<,,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IAdditiveIdentity<,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IBinaryFloatingPointIeee754<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IBinaryInteger<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IBinaryNumber<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IBitwiseOperators<,,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IComparable<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IComparisonOperators<,,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IDecrementOperators<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IDivisionOperators<,,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IEqualityOperators<,,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IEquatable<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IExponentialFunctions<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IFloatingPoint<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IFloatingPointConstants<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IFloatingPointIeee754<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IHyperbolicFunctions<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IIncrementOperators<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.ILogarithmicFunctions<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IMinMaxValue<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IModulusOperators<,,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IMultiplicativeIdentity<,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IMultiplyOperators<,,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.INumber<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.INumberBase<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IObservable<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IObserver<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IParsable<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IPowerFunctions<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IProgress<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IRootFunctions<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IShiftOperators<,,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.ISignedNumber<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.ISpanParsable<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.ISubtractionOperators<,,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.ITrigonometricFunctions<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IUnaryNegationOperators<,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IUnaryPlusOperators<,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.IUnsignedNumber<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.IUtf8SpanParsable<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.Lazy<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Memory<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.Nullable<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Predicate<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.Progress<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.ReadOnlyMemory<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.ReadOnlySpan<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Span<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.TotalOrderIeee754Comparer<>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Tuple<,>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.ValueTuple<,>), typeof(message))]
[assembly: GoImplement(typeof(go.main_package.Vector<>), typeof(message), Pointer = true)]
[assembly: GoImplement(typeof(go.main_package.WeakReference<>), typeof(message))]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA4goOzcoP7coP4ABxCg/tyi7tygAAgQ3KAACBCC7qAACBCCAAgSoOzcoOzcou6C7qDs3KDsAAcQoP6CAAgSoOzcoOzcoOzcoOzcoAAIENyg7AAHEKLuggAHEKIABxDcoOzcoOzcoOzcoOzcoOzcogAHEO6g7NygpIIABn6CgqaC")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface message {}
    [GoValueClone("a")] public partial struct Action<A> {}
    [GoValueClone("a")] public partial struct ArraySegment<A> {}
    [GoValueClone("a")] public partial struct Comparison<A> {}
    [GoValueClone("a", "b")] public partial struct Converter<A, B> {}
    [GoValueClone("a")] public partial struct EventHandler<A> {}
    [GoValueClone("a", "b")] public partial struct Func<A, B> {}
    [GoValueClone("a", "b", "c")] public partial struct IAdditionOperators<A, B, C> {}
    [GoValueClone("a", "b")] public partial struct IAdditiveIdentity<A, B> {}
    [GoValueClone("a")] public partial struct IBinaryFloatingPointIeee754<A> {}
    [GoValueClone("a")] public partial struct IBinaryInteger<A> {}
    [GoValueClone("a")] public partial struct IBinaryNumber<A> {}
    [GoValueClone("a", "b", "c")] public partial struct IBitwiseOperators<A, B, C> {}
    [GoValueClone("a")] public partial struct IComparable<A> {}
    [GoValueClone("a", "b", "c")] public partial struct IComparisonOperators<A, B, C> {}
    [GoValueClone("a")] public partial struct IDecrementOperators<A> {}
    [GoValueClone("a", "b", "c")] public partial struct IDivisionOperators<A, B, C> {}
    [GoValueClone("a", "b", "c")] public partial struct IEqualityOperators<A, B, C> {}
    [GoValueClone("a")] public partial struct IEquatable<A> {}
    [GoValueClone("a")] public partial struct IExponentialFunctions<A> {}
    [GoValueClone("a")] public partial struct IFloatingPoint<A> {}
    [GoValueClone("a")] public partial struct IFloatingPointConstants<A> {}
    [GoValueClone("a")] public partial struct IFloatingPointIeee754<A> {}
    [GoValueClone("a")] public partial struct IHyperbolicFunctions<A> {}
    [GoValueClone("a")] public partial struct IIncrementOperators<A> {}
    [GoValueClone("a")] public partial struct ILogarithmicFunctions<A> {}
    [GoValueClone("a")] public partial struct IMinMaxValue<A> {}
    [GoValueClone("a", "b", "c")] public partial struct IModulusOperators<A, B, C> {}
    [GoValueClone("a", "b")] public partial struct IMultiplicativeIdentity<A, B> {}
    [GoValueClone("a", "b", "c")] public partial struct IMultiplyOperators<A, B, C> {}
    [GoValueClone("a")] public partial struct INumber<A> {}
    [GoValueClone("a")] public partial struct INumberBase<A> {}
    [GoValueClone("a")] public partial struct IObservable<A> {}
    [GoValueClone("a")] public partial struct IObserver<A> {}
    [GoValueClone("a")] public partial struct IParsable<A> {}
    [GoValueClone("a")] public partial struct IPowerFunctions<A> {}
    [GoValueClone("a")] public partial struct IProgress<A> {}
    [GoValueClone("a")] public partial struct IRootFunctions<A> {}
    [GoValueClone("a", "b", "c")] public partial struct IShiftOperators<A, B, C> {}
    [GoValueClone("a")] public partial struct ISignedNumber<A> {}
    [GoValueClone("a")] public partial struct ISpanParsable<A> {}
    [GoValueClone("a", "b", "c")] public partial struct ISubtractionOperators<A, B, C> {}
    [GoValueClone("a")] public partial struct ITrigonometricFunctions<A> {}
    [GoValueClone("a", "b")] public partial struct IUnaryNegationOperators<A, B> {}
    [GoValueClone("a", "b")] public partial struct IUnaryPlusOperators<A, B> {}
    [GoValueClone("a")] public partial struct IUnsignedNumber<A> {}
    [GoValueClone("a")] public partial struct IUtf8SpanParsable<A> {}
    [GoValueClone("a")] public partial struct Lazy<A> {}
    [GoValueClone("a")] public partial struct Memory<A> {}
    [GoValueClone("a")] public partial struct Nullable<A> {}
    [GoValueClone("a")] public partial struct Predicate<A> {}
    [GoValueClone("a")] public partial struct Progress<A> {}
    [GoValueClone("a")] public partial struct ReadOnlyMemory<A> {}
    [GoValueClone("a")] public partial struct ReadOnlySpan<A> {}
    [GoValueClone("a")] public partial struct Span<A> {}
    [GoValueClone("a")] public partial struct TotalOrderIeee754Comparer<A> {}
    [GoValueClone("a", "b")] public partial struct Tuple<A, B> {}
    [GoValueClone("a", "b")] public partial struct ValueTuple<A, B> {}
    [GoValueClone("a")] public partial struct Vector<A> {}
    [GoValueClone("a")] public partial struct WeakReference<A> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
