namespace go;

using fmt = fmt_package;
using lib = GenericPointerToLiteralAssert.lib_package;
using GenericPointerToLiteralAssert;

partial class main_package {

internal partial struct ask_type<T> /*dyn*/ {
    public T X;
}

internal static bool ask<T>(any a) {
    var (_, ok) = a._<ж<ask_type<T>>>(ᐧ);
    return ok;
}

internal static any mk<T>(T v) { return Ꮡ(new ask_type<T>(v.ΔCopy())); }

internal static any mkOther<E>(E v) { return Ꮡ(new ask_type<E>(v.ΔCopy())); }

internal partial struct askTwo_type<K, V> /*dyn*/ {
    public K Key;
    public V Val;
}

internal partial struct askTwo_typeᴛ1<V, K> /*dyn*/ {
    public V Val;
    public K Key;
}

internal static @string askTwo<K, V>(any a) {
    switch (a.type()) {
    case ж<askTwo_type<K, V>> p: {
        return fmt.Sprint("kv ", ((~p).Key.ΔCopy()).OrTypedNilOf(), ((~p).Val.ΔCopy()).OrTypedNilOf());
    }
    case ж<askTwo_typeᴛ1<V, K>> p: {
        return fmt.Sprint("vk ", ((~p).Key.ΔCopy()).OrTypedNilOf(), ((~p).Val.ΔCopy()).OrTypedNilOf());
    }}
    return "-";
}
internal static any mkTwo<V, K>(K k, V v) {
    return Ꮡ(new askTwo_type<K, V>(k.ΔCopy(), v.ΔCopy()));
}
internal static any mkSwapped<V, K>(K k, V v) {
    return Ꮡ(new askTwo_typeᴛ1<V, K>(v.ΔCopy(), k.ΔCopy()));
}

partial interface num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

internal partial struct askNum_type<N> /*dyn*/ {
    public slice<N> S;
}

internal static N /*sum*/ askNum<N>(any a)
    where N : /* num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    N sum = builtin.GoZero<N>();

    var (p, ok) = a._<ж<askNum_type<N>>>(ᐧ); if (ok) {
        foreach (var (_, x) in range((~p).S)) {
            sum += x;
        }
        p.Value.S = append((~p).S, sum);
    }
    return sum;
}

internal static any mkNum<N>(params variadic<N> xʗp)
    where N : /* num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    var x = xʗp.slice();

    return Ꮡ(new askNum_type<N>(x));
}

internal partial struct askArr_type<T> /*dyn*/ {
    public array<T> A = new(2);
}

internal static (T, bool) askArr<T>(any a) {
    var (p, ok) = a._<ж<askArr_type<T>>>(ᐧ);
    if (!ok) {
        T z = builtin.GoZero<T>();
        return (z, false);
    }
    p.Value.A[1] = (~p).A[0].ΔCopy();
    var q = p.Value.ΔClone();
    q.A[0] = q.A[1].ΔCopy();
    return ((~p).A[1].ΔCopy(), true);
}
internal static any mkArr<T>(T x) { return Ꮡ(new askArr_type<T>(array<T>(2, [x.ΔCopy()]))); }

partial struct box<T> {
    internal T v;
}

internal partial struct ask_typeᴛ1<T> /*dyn*/ {
    public box<T> B;
}

internal static bool ask⁔<T>(/*this*/ box<T> b, any a) {
    var (_, ok) = a._<ж<ask_typeᴛ1<T>>>(ᐧ);
    return ok;
}

internal static any mk⁔<E>(/*this*/ ref box<E> b) { return Ꮡ(new ask_typeᴛ1<E>(b.ΔClone())); }

internal static bool askVal<T>(any a) {
    var (_, ok) = a._<ask_type<T>>(ᐧ);
    return ok;
}

internal static any mkVal<T>(T v) { return new ask_type<T>(v.ΔCopy()); }

internal partial struct one_type<T> /*dyn*/ {
    public T Q;
}

internal static bool one<T>(T v) {
    any a = Ꮡ(new one_type<T>(v.ΔCopy()));
    var (_, ok) = a._<ж<one_type<T>>>(ᐧ);
    return ok;
}

internal partial struct nested_type_In<T> /*dyn*/ {
    public T Y;
}

internal partial struct nested_type<T> /*dyn*/ {
    public nested_type_In<T> In;
}

internal static (any, bool) nested<T>(T v) {
    any a = Ꮡ(new nested_type<T>(new nested_type_In<T>(v.ΔCopy())));
    var (p, ok) = a._<ж<nested_type<T>>>(ᐧ);
    return (((~p).In.Y.ΔCopy()).OrTypedNilOf(), ok);
}
internal static any mkNested<T>(T v) { return Ꮡ(new nested_type<T>(new nested_type_In<T>(v.ΔCopy()))); }
internal static (E y, bool ok) askNested<E>(any a) {
    E y = builtin.GoZero<E>();
    bool ok = default;

    (var p, ok) = a._<ж<nested_type<E>>>(ᐧ);
    if (ok) {
        (y, p.Value.In.Y) = (p.Value.In.Y, y);
    }
    return (y, ok);
}
internal static any mkRows<T>(T v) {
    var row = new nested_type_In<T>(v.ΔCopy());
    var @out = Ꮡ(new askRows_type<T>([new(v.ΔCopy()), new(Y: v.ΔCopy())]));
    @out.Value.Rows = append((~@out).Rows, row.ΔClone());
    return @out.OrTypedNil();
}
internal partial struct askRows_type<E> /*dyn*/ {
    public slice<nested_type_In<E>> Rows;
}

internal static nint askRows<E>(any a) {
    var (p, ok) = a._<ж<askRows_type<E>>>(ᐧ); if (ok) {
        return len((~p).Rows);
    }
    return -1;
}
internal partial struct mkDeep_type /*dyn*/ {
    public nint C;
}

internal static any mkDeep<K, T>(K k, T v) {
    k = k.ΔCopy();

    var d = Ꮡ(new askDeep_type<K, T>(N: new mkDeep_type(7)));
    d.Value.M = new map<K, ж<askDeep_type_M<T>>>{[k.ΔCopy()] = Ꮡ(new askDeep_type_M<T>(new one_type<T>(v.ΔCopy())))};
    return d.OrTypedNil();
}
internal partial struct askDeep_type_M<V> /*dyn*/ {
    public one_type<V> Z;
}

internal partial struct askDeep_type<K, V> /*dyn*/ {
    public mkDeep_type N;
    public map<K, ж<askDeep_type_M<V>>> M;
}

internal static any askDeep<V, K>(any a, K k) {
    k = k.ΔCopy();

    switch (a.type()) {
    case ж<askDeep_type<K, V>> d: {
        return fmt.Sprint((~d).N.C, ((~(~d).M[k]).Z.Q.ΔCopy()).OrTypedNilOf());
    }}
    return default;
}

internal static void main() {
    fmt.Println(ask<nint>(mk<nint>(1)), ask<@string>(mk<nint>(1)), ask<@string>(mkOther((@string)"s")), ask<slice<nint>>(mk(slice<nint>([1]))), ask<any>(mk<any>(default)));
    fmt.Println(askTwo<@string, nint>(mkTwo<nint, @string>((@string)"k", 1)), askTwo<@string, nint>(mkSwapped<nint, @string>((@string)"k", 2)), askTwo<nint, @string>(mkTwo<nint, @string>((@string)"k", 1)), askTwo<nint, nint>(mkTwo<nint, nint>(1, 2)));
    var n = mkNum(1.5D, (float64)2D);
    fmt.Println(askNum<float64>(n), askNum<float64>(n), askNum<nint>(n));
    var (ᴛ1, ᴛ2) = askArr<nint>(mkArr<nint>(4));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = askArr<@string>(mkArr<nint>(4));
    fmt.Println(ᴛ3, ᴛ4);
    var b = new box<nint>(3);
    var evalᴛ1 = b.mk();
    fmt.Println(b.ask(evalᴛ1), new box<@string>().ask(b.mk()));
    fmt.Println(askVal<nint>(mkVal<nint>(1)), askVal<nint>(mk<nint>(1)), one<nint>(1), one((@string)"s"));
    var (ᴛ5, ᴛ6) = lib.Ask<nint>(lib.Make<nint>(6));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = lib.Ask<float64>(lib.Make<nint>(6));
    fmt.Println(ᴛ7, ᴛ8);
    var e = mkEarlier(slice<@string>(["a", "b", "c"]));
    fmt.Println(askEarlier<@string>(e), askEarlier<@string>(e), askEarlier<nint>(e));
    var (ᴛ9, ᴛ10) = nested<nint>(3);
    fmt.Println(ᴛ9, ᴛ10);
    var i = mkNested<nint>(1);
    var (ᴛ11, ᴛ12) = askNested<nint>(i);
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14) = askNested<nint>(i);
    fmt.Println(ᴛ13, ᴛ14);
    var (ᴛ15, ᴛ16) = askNested<@string>(i);
    fmt.Println(ᴛ15, ᴛ16);
    fmt.Println(askRows<nint>(mkRows<nint>(1)), askRows<@string>(mkRows<nint>(1)));
    fmt.Println(askDeep<@string, nint>(mkDeep<nint, @string>(1, (@string)"q"), 1), askDeep<nint, nint>(mkDeep<nint, @string>(1, (@string)"q"), 1), askDeep<@string, nint>(mkDeep((@string)"1", (@string)"q"), 1));
    var p = mk<nint>(5);
    var m = new map<any, nint>{[p] = 1};
    var evalᴛ2 = AreEqual(p, p);
    var evalᴛ3 = mk<nint>(5);
    fmt.Println(m[p], evalᴛ2, AreEqual(p, evalᴛ3));
}

} // end main_package
