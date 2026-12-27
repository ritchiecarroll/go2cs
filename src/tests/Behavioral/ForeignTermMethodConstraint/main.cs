namespace go;

using fmt = fmt_package;
using dec = ForeignTermMethodConstraint.dec_package;
using ForeignTermMethodConstraint;

partial class main_package {

partial struct Own /*num:int64*/;

public static @string Name(this Own o) { return fmt.Sprint("Own:", (int64)o); }
public static bool Less(this Own o, Own p) { return o < p; }
public static Own Scale(this Own o, nint n) { return o * ((Own)(int64)n); }

partial struct vec<T>
    where T : dec.Num<T>, new()
{
    internal slice<T> vs;
}

internal static ж<vec<T>> newVec<T>(params variadic<T> vsʗp)
    where T : dec.Num<T>, new()
{
    var vs = vsʗp.slice();

    return Ꮡ(new vec<T>(vs));
}

internal static T /*s*/ sum⁔<T>(/*this*/ ref vec<T> v)
    where T : dec.Num<T>, new()
{
    T s = builtin.GoZero<T>();

    foreach (var (_, x) in range(v.vs)) {
        s = s.Add(x);
    }
    return s;
}

internal static partial @string show<T>(params variadic<T> vsʗp)
    where T : dec.Num<T>, dec.Named, new()
{
    var vs = vsʗp.slice();

    var v = newVec(vs.ꓸꓸꓸ);
    return v.sum().Name() + "/"u8 + dec.Join(vs);
}

internal static partial T scale<T>(T v, nint n)
    where T : dec.Scaled<T>, IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return v.Scale(n) + builtin.ConvertToType<T>(1);
}

internal static S scaleAll<S, T>(S s, nint n)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where T : dec.Scaled<T>, IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var @out = make<S>(len(s));
    foreach (var (i, v) in range(s)) {
        @out[i] = scale(v, n);
    }
    return @out;
}

internal static partial @string name<T>(T v)
    where T : dec.Shown<T>, new()
{ return (v + builtin.ConvertToType<T>(1)).Name(); }

internal static partial T all<T>(T a, T b)
    where T : dec.All<T>, new()
{ return a.Add(b); }

partial interface ints<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: dec.D32 | Own
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static partial @string mixed<T>(T v)
    where T : dec.Named, IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return (v * builtin.ConvertToType<T>(2)).Name();
}

partial struct key<K, V>
    where V : dec.Num<V>, new()
{
    internal map<K, V> m;
}

internal static partial void add<K, V>(this key<K, V> k, K at, V v)
    where V : dec.Num<V>, new()
{
    at = at.ΔCopy();

    k.m[at] = k.m[at].Add(v);
}

partial struct ds /*[]global::go.ForeignTermMethodConstraint.dec_package.D32*/;

internal static partial void main() {
    fmt.Println(newVec((dec.D32)1, (dec.D32)2).sum(), newVec(new dec.Pair(1, 2), new dec.Pair(3, 4)).sum(), newVec<dec.D64>().sum());
    fmt.Println(show((dec.D32)1, (dec.D32)2), show((dec.D64)5), show(new dec.Pair(1, 1)));
    fmt.Println(scale((dec.D32)4, 3), scale((Own)4, 3), scaleAll<ds, dec.D32>(new ds(new dec.D32[]{1, 2}.slice()), 5), scaleAll<slice<Own>, Own>(slice<Own>([3]), 2));
    fmt.Println(name((dec.D64)7), name((Own)8), all((dec.D32)1, (dec.D32)2), all(new dec.Pair(1, 1), new dec.Pair(2, 2)));
    fmt.Println(mixed((dec.D32)3), mixed((Own)3));
    fmt.Println(dec.Min((dec.D32)4, (dec.D32)3), dec.Min((Own)4, (Own)9), dec.Total((dec.D32)1, (dec.D32)2, (dec.D32)3), dec.Twice((dec.D64)4), dec.Twice((Own)4));
    var k = new key<@string, dec.D64>(new map<@string, dec.D64>{});
    k.add((@string)"a", (dec.D64)1);
    k.add((@string)"a", (dec.D64)2);
    fmt.Println(k.m, dec.Join(slice<dec.D64>([1, 2])));
    var f = scale<dec.D32>;
    fmt.Println(f(1, 1), fmt.Sprintf("%T"u8, k));
    local();
    third();
}

} // end main_package
