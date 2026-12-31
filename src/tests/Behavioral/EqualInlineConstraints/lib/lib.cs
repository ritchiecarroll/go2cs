namespace go.EqualInlineConstraints;

partial class lib_package {

partial interface num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

public partial interface add_T<T> /*dyn*/ {
    T Add(T _);
}

internal static partial T add<T, TΔadd_T>(T a, T b)
    where TΔadd_T : struct, add_TΔshape<T, T>
{ return TΔadd_T.Add(a, b); }

public static U /*r*/ Sum<U, UΔadd_T>(params variadic<U> xsʗp)
    where UΔadd_T : struct, add_TΔshape<U, U>
{
    U r = builtin.GoZero<U>();
    var xs = xsʗp.sslice();

    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (i == 0) {
            r = x.ΔCopy();
        } else {
            r = add<U, UΔadd_T>(r, x);
        }
    }
    return r;
}

partial struct Box<T, TΔadd_T>
    where TΔadd_T : struct, add_TΔshape<T, T>
{
    public T V;
}

internal static void Grow⁔<T, TΔadd_T>(/*this*/ ref Box<T, TΔadd_T> b, T x)
    where TΔadd_T : struct, add_TΔshape<T, T>
{ assign(ref b.V, add<T, TΔadd_T>(b.V, x)); }

public partial interface next_T<T> /*dyn*/ {
    //  Type constraints: num
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
    T Add(T _);
}

internal static partial T next<T, TΔnext_T>(T a)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔnext_T : struct, next_TΔshape<T, T>
{
    return TΔnext_T.Add(a, a + builtin.ConvertToType<T>(1));
}

partial struct Pair<T, TΔnext_T>
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔnext_T : struct, next_TΔshape<T, T>
{
    public T A, B;
}

internal static partial T Sum⁔<T, TΔnext_T>(/*this*/ Pair<T, TΔnext_T> p)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔnext_T : struct, next_TΔshape<T, T>
{ return TΔnext_T.Add(next<T, TΔnext_T>(p.A), p.B); }

public partial interface Conv_B<A, B> /*dyn*/ {
    B From(A _);
}

partial struct Conv<A, B, BΔConv_B>
    where BΔConv_B : struct, Conv_BΔshape<B, A, B>
{
    public A ΔA;
    public B ΔB;
}

partial struct Back<B, A, BΔConv_B>
    where BΔConv_B : struct, Conv_BΔshape<B, A, B>
{
    public A ΔA;
    public B ΔB;
}

internal static partial B conv<A, B, BΔConv_B>(A a, B b)
    where BΔConv_B : struct, Conv_BΔshape<B, A, B>
{ return BΔConv_B.From(b, a); }

internal static partial B Do⁔<A, B, BΔConv_B>(/*this*/ Conv<A, B, BΔConv_B> c)
    where BΔConv_B : struct, Conv_BΔshape<B, A, B>
{ return conv<A, B, BΔConv_B>(c.ΔA, c.ΔB); }

internal static partial B Do⁔<B, A, BΔConv_B>(/*this*/ Back<B, A, BΔConv_B> c)
    where BΔConv_B : struct, Conv_BΔshape<B, A, B>
{ return conv<A, B, BΔConv_B>(c.ΔA, c.ΔB); }

public static partial B Turn<B, A, BΔConv_B>(B b, A a)
    where BΔConv_B : struct, Conv_BΔshape<B, A, B>
{ return conv<A, B, BΔConv_B>(a, b); }

public partial interface Named_T /*dyn*/ {
    @string Name();
}

partial struct Named<T, TΔNamed_T>
    where TΔNamed_T : struct, Named_TΔshape<T>
{
    public T V;
}

internal static partial @string nameOf<T, TΔNamed_T>(T v)
    where TΔNamed_T : struct, Named_TΔshape<T>
{ return TΔNamed_T.Name(v); }

internal static partial @string Name⁔<T, TΔNamed_T>(/*this*/ Named<T, TΔNamed_T> n)
    where TΔNamed_T : struct, Named_TΔshape<T>
{ return nameOf<T, TΔNamed_T>(n.V); }

public partial interface IDs_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string ID();
}

partial struct IDs<T, TΔIDs_T>
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔIDs_T : struct, IDs_TΔshape<T>
{
    public T V;
}

internal static partial @string idOf<T, TΔIDs_T>(T v)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔIDs_T : struct, IDs_TΔshape<T>
{
    return TΔIDs_T.ID(v);
}

internal static partial @string ID⁔<T, TΔIDs_T>(/*this*/ IDs<T, TΔIDs_T> n)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔIDs_T : struct, IDs_TΔshape<T>
{ return idOf<T, TΔIDs_T>(n.V); }

} // end lib_package
