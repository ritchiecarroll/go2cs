namespace go.GenericPointerToLiteralAssert;

partial class lib_package {

partial interface Number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

public static any Make<N>(N n)
    where N : /* Number */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return Ꮡ(new Ask_type<N>(n, n + n)); }

internal partial struct Ask_type<M> /*dyn*/ {
    public M N, Twice;
}

public static (M, bool) Ask<M>(any a)
    where M : /* Number */ IAdditionOperators<M, M, M>, ISubtractionOperators<M, M, M>, IMultiplyOperators<M, M, M>, IDivisionOperators<M, M, M>, IIncrementOperators<M>, IDecrementOperators<M>, IUnaryNegationOperators<M, M>, IEqualityOperators<M, M, bool>, IComparisonOperators<M, M, bool>, new()
{
    var (p, ok) = a._<ж<Ask_type<M>>>(ᐧ);
    if (!ok) {
        return (builtin.ConvertToType<M>(0), false);
    }
    return ((~p).Twice, true);
}

} // end lib_package
