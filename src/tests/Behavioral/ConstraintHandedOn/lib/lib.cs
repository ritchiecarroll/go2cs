namespace go.ConstraintHandedOn;

using cmp = cmp_package;
using fmt = fmt_package;

partial class lib_package {

partial interface Named {
    @string Name();
}
partial interface Sized {
    @string Name();
    nint Size();
}
partial interface Ord<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: cmp.Ordered
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string Name();
}
partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: ~int8 | ~int | ~float32
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

public static partial @string Show<T, TΔNamed>(T t)
    where TΔNamed : struct, NamedΔshape<T>
{ return "lib "u8 + TΔNamed.Name(t); }

public static partial @string ShowBig<T, TΔSized>(T t)
    where TΔSized : struct, SizedΔshape<T>
{
    t = t.ΔCopy();

    return Show<T, NamedΔshapeViaSized<T, TΔSized>>(t) + fmt.Sprint(TΔSized.Size(t));
}

public static T Max<T>(T a, T b)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    if (a > b) {
        return a;
    }
    return b;
}
public static @string Best<T, TΔOrd>(params variadic<T> xsʗp)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔOrd : struct, OrdΔshape<T>
{
    var xs = xsʗp.sslice();

    var m = xs[0];
    foreach (var (_, x) in range(xs)) {
        m = Max(m, x);
    }
    return Show<T, NamedΔshapeViaOrd<T, TΔOrd>>(m);
}
public static partial (T, @string) Half<T, TΔNum>(T x)
    where T : /* interface{~int8 | ~int | ~float32} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔNum : struct, NumΔshape<T>
{ return (x / builtin.ConvertToType<T>(2), TΔNum.String((x + x))); }

partial struct Keep<T, TΔNamed>
    where TΔNamed : struct, NamedΔshape<T>
{
    public slice<T> Vs;
}

internal static void Add⁔<T, TΔNamed>(/*this*/ ref Keep<T, TΔNamed> k, T v)
    where TΔNamed : struct, NamedΔshape<T>
{ k.Vs = append(k.Vs, v.ΔCopy()); }
internal static partial @string /*s*/ All⁔<T, TΔNamed>(/*this*/ Keep<T, TΔNamed> k)
    where TΔNamed : struct, NamedΔshape<T>
{
    @string s = default;

    foreach (var (_, v) in range(k.Vs)) {
        s += TΔNamed.Name(v) + ","u8;
    }
    return s;
}

} // end lib_package
