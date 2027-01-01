namespace go;

using fmt = fmt_package;
using lib = GenericConstraintProxy.lib_package;
using GenericConstraintProxy;

partial class main_package {

partial struct sum<T>
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T total;
}

internal static lib.Acc<T> Add<T>(this ж<sum<T>> Ꮡr, T v)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var r = ref Ꮡr.DerefOrNull();

    r.total += v;
    return new sumжAcc<T>(Ꮡr);
}

internal static T Sum<T>(this ref sum<T> r)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return r.total; }

internal static T Put<T>(this ref sum<T> r, T v)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    r.total += v;
    return r.total;
}

internal static lib.Num<T> Take<T>(this ref sum<T> r, lib.Num<T> n)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    r.total += n.V;
    return new lib.Num<T>(V: r.total);
}

partial struct label /*@string*/;

internal static @string String(this label l) { return "label "u8 + ((@string)l); }

partial interface adder<T> 
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new(){
    T Put(T _);
}

internal static partial (A, T) twice<T, A>(A a, T v)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where A : adder<T>
{
    a = a.ΔCopy();

    a.Put(v);
    return (a.ΔCopy(), a.Put(v));
}

partial interface taker<T> 
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new(){
    lib.Num<T> Take(lib.Num<T> _);
}

internal static partial @string take<T, A>(A a, lib.Num<T> n)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where A : taker<T>
{
    a = a.ΔCopy();

    a.Take(n);
    return a.Take(n).String();
}

partial struct tagged<T>
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal lib.Num<T> last;
}

internal static nint Put<T>(this ref tagged<T> t, lib.Num<T> k, T v)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    k.V += v;
    t.last = k;
    return 1;
}

internal static lib.Num<T> Key<T>(this ref tagged<T> t)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t.last; }

partial interface stocker<K, V> 
    where V : /* lib.Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new(){
    nint Put(K _Δp0, V _Δp1);
    K Key();
}

internal static partial (nint, K) stock<K, V, M>(M m, K k, V v)
    where V : /* lib.Number */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
    where M : stocker<K, V>
{
    m = m.ΔCopy();
    k = k.ΔCopy();

    m.Put(k, v);
    return (m.Put(k, v), m.Key());
}

internal static T inside<T>(T v)
    where T : /* lib.Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var (a, t) = (twice<T, sumжadderᴾ<T>>(Ꮡ(new sum<T>()), v) switch { var ᴛr => ((ж<sum<T>>)ᴛr.Item1, ᴛr.Item2) });
    var evalᴛ1 = lib.Fold<T, RunningжAccᴾ<T>>(Ꮡ(new lib.Running<T>()), v, v);
    var evalᴛ2 = lib.Fold<T, sumжAccᴾ<T>>(Ꮡ(new sum<T>()), v);
    return a.total + t + evalᴛ1 + evalᴛ2;
}

internal static void numeric() {
    fmt.Println(lib.Fold<nint, RunningжAccᴾ<nint>>(Ꮡ(new lib.Running<nint>()), 1, 1, 1), lib.Fold<float64, RunningжAccᴾ<float64>>(Ꮡ(new lib.Running<float64>()), 1.5D, (float64)1D));
    fmt.Println(lib.Fold<nint, sumжAccᴾ<nint>>(Ꮡ(new sum<nint>()), 1, 1, 1), lib.Fold<float64, sumжAccᴾ<float64>>(Ꮡ(new sum<float64>()), 1.5D, (float64)1D));
    var t = Ꮡ(new lib.Table<nint, label>());
    var (ᴛ1, ᴛ2) = lib.Fill<label, nint, ж<lib.Table<nint, label>>, lib.fmtꓸStringerΔshapeDyn<label>, lib.KeyedΔshapeDyn<ж<lib.Table<nint, label>>, label, nint>>(t, (label)((@string)"a"), 4);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(t.Total());
    var (ᴛ3, ᴛ4) = lib.Fill<lib.Num<nint>, float64, ж<lib.Table<float64, lib.Num<nint>>>, lib.fmtꓸStringerΔshapeOf<lib.Num<nint>>, lib.KeyedΔshapeDyn<ж<lib.Table<float64, lib.Num<nint>>>, lib.Num<nint>, float64>>(Ꮡ(new lib.Table<float64, lib.Num<nint>>()), new lib.Num<nint>(V: 3), (float64)4D);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = lib.Fill<lib.Num<nint>, nint, ж<tagged<nint>>, lib.fmtꓸStringerΔshapeOf<lib.Num<nint>>, lib.KeyedΔshapeDyn<ж<tagged<nint>>, lib.Num<nint>, nint>>(Ꮡ(new tagged<nint>()), new lib.Num<nint>(V: 3), 4);
    fmt.Println(ᴛ5, ᴛ6);
    var u = Ꮡ(new lib.Table<float64, label>());
    var (ᴛ7, ᴛ8) = stock<label, float64, Tableжstockerᴾ<float64, label>>(u, (label)((@string)"b"), (float64)2D);
    fmt.Println(ᴛ7, ᴛ8);
    fmt.Println(u.Total());
    var (ᴛ9, ᴛ10) = stock<lib.Num<float64>, float64, taggedжstockerᴾ<float64>>(Ꮡ(new tagged<float64>()), new lib.Num<float64>(V: 3D), .5D);
    fmt.Println(ᴛ9, ᴛ10);
    var w = Ꮡ(new lib.Walker<float64>());
    fmt.Println(lib.Total<float64, WalkerжEachᴾ<float64>>(w, 1.5D, (float64)2D), w.N);
    var o = Ꮡ(new sum<nint>());
    var (p, n) = (twice<nint, sumжadderᴾ<nint>>(o, 5) switch { var ᴛr => ((ж<sum<nint>>)ᴛr.Item1, ᴛr.Item2) });
    fmt.Println(p == o, n, o.total);
    fmt.Println(take<nint, sumжtakerᴾ<nint>>(o, new lib.Num<nint>(V: 2)), take<float64, sumжtakerᴾ<float64>>(Ꮡ(new sum<float64>()), new lib.Num<float64>(V: .5D)));
    fmt.Println(inside<nint>(3), inside(.5D));
}

} // end main_package
