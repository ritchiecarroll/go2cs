namespace go.GenericNamedPointers;

partial class lib_package {

partial struct Ref<T> /*ж<T>*/;

partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial struct Sum<N> /*ж<N>*/
    where N : /* Num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new();

partial struct Pair<A, B> {
    public A First;
    public B Second;
}

partial struct PairRef<A, B> /*ж<Pair<A, B>>*/;

partial struct Holder<T> {
    public Ref<T> Ref;
    public slice<Ref<T>> All;
}

public static Ref<T> New<T>(T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    return Ꮡv;
}

public static PairRef<B, A> Swap<A, B>(PairRef<A, B> p) {
    return Ꮡ(new Pair<B, A>(p.Second.ΔCopy(), p.First.ΔCopy()));
}

public static E Core<P, E>(P p)
    where P : /* ~*E */ ICorePointer<P, E>
{ return p.ValueSlot.ΔCopy(); }

public static void Store<P, E>(P p, E e)
    where P : /* ~*E */ ICorePointer<P, E>
{ assign(ref p.ValueSlot, e); }

} // end lib_package
