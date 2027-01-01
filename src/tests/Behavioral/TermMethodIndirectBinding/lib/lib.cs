namespace go.TermMethodIndirectBinding;

using fmt = fmt_package;
using strings = strings_package;

partial class lib_package {

partial interface Shower<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

public static partial @string Join<T, TΔShower>(slice<T> xs)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔShower : struct, ShowerΔshape<T>
{
    var parts = slice<@string>([]);
    foreach (var (_, x) in range(xs)) {
        parts = append(parts, TΔShower.String(x));
    }
    return strings.Join(parts, "+");
}

partial struct Mark /*num:nint*/;

internal static @string String⁔(/*this*/ Mark m) { return fmt.Sprintf("s%d"u8, (nint)m); }

public partial interface shower<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

partial struct Tally /*num:nint*/;

internal static @string String⁔(/*this*/ Tally t) { return fmt.Sprintf("t%d"u8, (nint)t); }

public static partial @string Total<T, TΔshower>(slice<T> xs)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔshower : struct, showerΔshape<T>
{
    T sum = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        sum += x;
    }
    return TΔshower.String(sum);
}

} // end lib_package
