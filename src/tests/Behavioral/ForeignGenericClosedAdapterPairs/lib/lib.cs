namespace go.ForeignGenericClosedAdapterPairs;

partial class lib_package {

partial interface Aggregation {
    void privateAggregation();
}

partial struct Hist<N>
    where N : /* int64 | float64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    public N Count;
}

internal static void privateAggregation⁔<N>(/*this*/ Hist<N> _)
    where N : /* int64 | float64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ }

internal static N Total⁔<N>(/*this*/ Hist<N> h)
    where N : /* int64 | float64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return h.Count; }

partial struct Stream<Req, Res> {
    internal slice<Req> sent;
    internal Res next;
}

internal static void Send⁔<Req, Res>(/*this*/ ref Stream<Req, Res> s, Req r) { s.sent = append(s.sent, r.ΔCopy()); }

internal static Res Recv⁔<Req, Res>(/*this*/ ref Stream<Req, Res> s) { return s.next.ΔCopy(); }

internal static nint Sent⁔<Req, Res>(/*this*/ ref Stream<Req, Res> s) { return len(s.sent); }

partial interface Bidi<Req, Res> {
    void Send(Req _);
    Res Recv();
}

partial interface Receiver<Res> {
    Res Recv();
}

public static @string Kind(Aggregation a) {
    switch (a.type()) {
    case Hist<int64>: {
        return "int64";
    }
    case Hist<float64>: {
        return "float64";
    }}

    return "other";
}

} // end lib_package
