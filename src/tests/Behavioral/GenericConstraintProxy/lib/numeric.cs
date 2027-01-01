namespace go.GenericConstraintProxy;

using fmt = fmt_package;

partial class lib_package {

partial interface Number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial interface Acc<T> 
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new(){
    Acc<T> Add(T _);
    T Sum();
}

partial struct Running<T>
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T total;
}

internal static Acc<T> Add⁔<T>(/*this*/ ж<Running<T>> Ꮡr, T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var r = ref Ꮡr.DerefOrNull();

    r.total += v;
    return new RunningжAcc<T>(Ꮡr);
}

internal static T Sum⁔<T>(/*this*/ ref Running<T> r)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return r.total; }

public static partial T Fold<T, A>(A a, params variadic<T> vsʗp)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where A : Acc<T>
{
    var vs = vsʗp.sslice();
    a = a.ΔCopy();

    Acc<T> acc = a;
    foreach (var (_, v) in range(vs)) {
        acc = acc.Add(v);
    }
    return acc.Sum();
}

partial struct Num<T>
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    public T V;
}

internal static @string String⁔<T>(/*this*/ Num<T> n)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return fmt.Sprint("num ", n.V); }

partial interface Keyed<K, V> 
    /* where K : fmt.Stringer (not a C# clause: a pointer does not implement fmt.Stringer) */
    where V : /* Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new(){
    nint Put(K _Δp0, V _Δp1);
    K Key();
}

partial struct Table<V, K>
    where V : /* Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
{
    internal slice<K> keys;
    internal V sum;
}

internal static nint Put⁔<V, K>(/*this*/ ref Table<V, K> t, K k, V v)
    where V : /* Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
{
    t.keys = append(t.keys, k.ΔCopy());
    t.sum += v;
    return len(t.keys);
}

internal static K Key⁔<V, K>(/*this*/ ref Table<V, K> t)
    where V : /* Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
{ return t.keys[len(t.keys) - 1].ΔCopy(); }
internal static V Total⁔<V, K>(/*this*/ ref Table<V, K> t)
    where V : /* Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
{ return t.sum; }

public static partial (nint, K) Fill<K, V, M, KΔStringer, MΔKeyed>(M m, K k, V v)
    where V : /* Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
    where KΔStringer : struct, fmtꓸStringerΔshape<K>
    where MΔKeyed : struct, KeyedΔshape<M, K, V>
{
    m = m.ΔCopy();
    k = k.ΔCopy();

    MΔKeyed.Put(m, k, v);
    return (MΔKeyed.Put(m, k, v), MΔKeyed.Key(m));
}

partial interface Each<E> 
    where E : /* Number */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new(){
    void Each(slice<E> _Δp0, Action<E> _Δp1);
}

partial struct Walker<E>
    where E : /* Number */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    public nint N;
}

internal static partial void Each⁔<E>(/*this*/ ref Walker<E> w, slice<E> es, Action<E> f)
    where E : /* Number */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    foreach (var (_, e) in range(es)) {
        w.N++;
        f(e);
    }
}

public static partial E /*sum*/ Total<E, W>(W w, params variadic<E> esʗp)
    where E : /* Number */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where W : Each<E>
{
    E sum = builtin.GoZero<E>();
    var es = esʗp.slice();

    w.Each(es, [GoFunc("Total[...].func1")] (E e) => {
        sum += e;
    });
    return sum;
}

} // end lib_package
