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
    global::go.golib.GoValueAssign.CopyInto(ref p.Value.A[1], (~p).A[0]);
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
internal partial struct mkNested_type_In<T> /*dyn*/ {
    public T Y;
}

internal partial struct mkNested_type<T> /*dyn*/ {
    public mkNested_type_In<T> In;
}

internal static any mkNested<T>(T v) { return Ꮡ(new mkNested_type<T>(new mkNested_type_In<T>(v.ΔCopy()))); }
internal partial struct askNested_type_In<E> /*dyn*/ {
    public E Y;
}

internal partial struct askNested_type<E> /*dyn*/ {
    public askNested_type_In<E> In;
}

internal static bool askNested<E>(any a) {
    var (_, ok) = a._<ж<askNested_type<E>>>(ᐧ);
    return ok;
}
internal partial struct mkRows_type_Rows<T> /*dyn*/ {
    public T Y;
}

internal partial struct mkRows_type<T> /*dyn*/ {
    public slice<mkRows_type_Rows<T>> Rows;
}

internal static any mkRows<T>(T v) { return Ꮡ(new mkRows_type<T>([new(v.ΔCopy()), new(Y: v.ΔCopy())])); }
internal partial struct askRows_type_Rows<E> /*dyn*/ {
    public E Y;
}

internal partial struct askRows_type<E> /*dyn*/ {
    public slice<askRows_type_Rows<E>> Rows;
}

internal static bool askRows<E>(any a) {
    var (_, ok) = a._<ж<askRows_type<E>>>(ᐧ);
    return ok;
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
    fmt.Println(askNested<@string>(mkNested<nint>(1)), askRows<@string>(mkRows<nint>(1)));
    var p = mk<nint>(5);
    var m = new map<any, nint>{[p] = 1};
    var evalᴛ2 = AreEqual(p, p);
    var evalᴛ3 = mk<nint>(5);
    fmt.Println(m[p], evalᴛ2, AreEqual(p, evalᴛ3));
}

} // end main_package
