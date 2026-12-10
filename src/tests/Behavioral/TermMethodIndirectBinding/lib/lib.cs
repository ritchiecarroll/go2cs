namespace go.TermMethodIndirectBinding;

using fmt = fmt_package;
using strings = strings_package;

partial class lib_package {

partial interface Shower<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

public static @string Join<T>(slice<T> xs)
    where T : Shower<T>, new()
{
    var parts = slice<@string>([]);
    foreach (var (_, x) in range(xs)) {
        parts = append(parts, x.String());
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

public static @string Total<T>(slice<T> xs)
    where T : shower<T>, new()
{
    T sum = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        sum += x;
    }
    return sum.String();
}

} // end lib_package
