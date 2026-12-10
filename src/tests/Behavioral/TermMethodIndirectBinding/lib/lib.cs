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

} // end lib_package
