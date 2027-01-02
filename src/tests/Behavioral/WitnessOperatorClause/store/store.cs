namespace go.WitnessOperatorClause;

using cmp = cmp_package;
using iter = iter_package;
using maps = maps_package;
using slices = slices_package;
using System.Runtime.CompilerServices;

partial class store_package {

partial interface Keyer<K> 
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new(){
    K Key();
}

partial struct Store<K, V, VΔKeyer>
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{
    internal map<K, V> items;
    public nint Puts;
}

public static ж<Store<K, V, VΔKeyer>> New<K, V, VΔKeyer>()
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{ return Ꮡ(new Store<K, V, VΔKeyer>(items: new map<K, V>{})); }

internal static partial ж<Store<K, V, VΔKeyer>> Put⁔<K, V, VΔKeyer>(/*this*/ ж<Store<K, V, VΔKeyer>> Ꮡs, params variadic<V> vsʗp)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{
    var vs = vsʗp.sslice();
    ref var s = ref Ꮡs.DerefOrNull();

    foreach (var (_, vᴛ1) in range(vs)) {
        var v = vᴛ1.ΔCopy();

        var evalᴛ1 = VΔKeyer.Key(v);
        s.items[evalᴛ1] = v.ΔCopy();
        s.Puts++;
    }
    return Ꮡs;
}

internal static (V old, bool ok) Delete⁔<K, V, VΔKeyer>(/*this*/ ref Store<K, V, VΔKeyer> s, K k)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{
    V old = builtin.GoZero<V>();
    bool ok = default;

    (old, ok) = s.items[k, ꟷ].ΔCopy(); if (ok) {
        delete(s.items, k);
    }
    return (old, ok);
}

internal static slice<K> Keys⁔<K, V, VΔKeyer>(/*this*/ ref Store<K, V, VΔKeyer> s)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{ return slices.Sorted(maps.Keys<map<K, V>, K, V>(s.items)); }

internal static partial K /*k*/ Max⁔<K, V, VΔKeyer>(/*this*/ ref Store<K, V, VΔKeyer> s)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{
    K k = builtin.GoZero<K>();

    foreach (var (_, v) in s.items) {
        k = max(k, VΔKeyer.Key(v));
    }
    return k;
}

internal static iter.Seq2<K, V> All⁔<K, V, VΔKeyer>(/*this*/ ж<Store<K, V, VΔKeyer>> Ꮡs)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*Store[...]).All.func1")] (Func<K, V, bool> yield) => {
        foreach (var (_, k) in range(Ꮡs.Keys())) {
            if (!yield(k, Ꮡs.Value.items[k])) {
                return;
            }
        }
    };
    return (walk is {} fnᴛ1 ? new iter.Seq2<K, V>(fnᴛ1) : null);
}

public static partial slice<R> /*out*/ Map<K, V, R, VΔKeyer>(ж<Store<K, V, VΔKeyer>> s, Func<V, R> f)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where VΔKeyer : struct, KeyerΔshape<V, K>
{
    slice<R> @out = default;

    // for _, v := range s.All()
    var seqᴛ1 = s.All();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Map[...]-range1")] (K _, V v) => {
        rangeᴛ1.Enter();
        var evalᴛ1 = f(v);
        @out = append(@out, evalᴛ1);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return @out;
}

partial interface Number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial interface Measured<N> 
    where N : /* Number */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new(){
    N Size();
    N Scale(N by);
}

partial struct Total<N, M, MΔMeasured>
    where N : /* Number */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
    where MΔMeasured : struct, MeasuredΔshape<M, N>
{
    public slice<M> Items;
    public N Sum;
}

internal static partial ж<Total<N, M, MΔMeasured>> Add⁔<N, M, MΔMeasured>(/*this*/ ж<Total<N, M, MΔMeasured>> Ꮡt, params variadic<M> msʗp)
    where N : /* Number */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
    where MΔMeasured : struct, MeasuredΔshape<M, N>
{
    var ms = msʗp.sslice();
    ref var t = ref Ꮡt.DerefOrNull();

    foreach (var (_, vᴛ1) in range(ms)) {
        var m = vᴛ1.ΔCopy();

        t.Items = append(t.Items, m.ΔCopy());
        var evalᴛ1 = MΔMeasured.Size(m);
        var evalᴛ2 = MΔMeasured.Scale(m, builtin.ConvertToType<N>(2));
        t.Sum += evalᴛ1 + evalᴛ2;
    }
    return Ꮡt;
}

} // end store_package
