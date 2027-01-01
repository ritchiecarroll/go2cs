namespace go;

using fmt = fmt_package;
using dec = ForeignTermMethodConstraint.dec_package;
using ForeignTermMethodConstraint;

partial class main_package {

partial struct Own /*num:int64*/;

public static @string Name(this Own o) { return fmt.Sprint("Own:", (int64)o); }
public static bool Less(this Own o, Own p) { return o < p; }
public static Own Scale(this Own o, nint n) { return o * ((Own)(int64)n); }

partial interface vec_T<T> /*dyn*/ :
    dec.Num<T>
{
    //  Type constraints: dec.Types
    // Derived operators: none
}

partial struct vec<T, TΔvec_T>
    where T : /* dec.Types = D32 | D64 | Pair */ new()
    where TΔvec_T : struct, vec_TΔshape<T, T>
{
    internal slice<T> vs;
}

internal static ж<vec<T, TΔvec_T>> newVec<T, TΔvec_T>(params variadic<T> vsʗp)
    where T : /* dec.Types = D32 | D64 | Pair */ new()
    where TΔvec_T : struct, vec_TΔshape<T, T>
{
    var vs = vsʗp.slice();

    return Ꮡ(new vec<T, TΔvec_T>(vs));
}

internal static partial T /*s*/ sum⁔<T, TΔvec_T>(/*this*/ ref vec<T, TΔvec_T> v)
    where T : /* dec.Types = D32 | D64 | Pair */ new()
    where TΔvec_T : struct, vec_TΔshape<T, T>
{
    T s = builtin.GoZero<T>();

    foreach (var (_, x) in range(v.vs)) {
        s = TΔvec_T.Add(s, x);
    }
    return s;
}

internal partial interface show_T<T> /*dyn*/ :
    dec.Num<T>,
    dec.Named
{
    //  Type constraints: dec.Types
    // Derived operators: none
}

internal static partial @string show<T, TΔshow_T, TΔvec_T, TΔdecꓸJoin_T>(params variadic<T> vsʗp)
    where T : /* dec.Types = D32 | D64 | Pair */ new()
    where TΔshow_T : struct, show_TΔshape<T, T>
    where TΔvec_T : struct, vec_TΔshape<T, T>
    where TΔdecꓸJoin_T : struct, dec.Join_TΔshape<T, T>
{
    var vs = vsʗp.slice();

    var v = newVec<T, TΔvec_T>(vs.ꓸꓸꓸ);
    return TΔshow_T.Name(v.sum()) + "/"u8 + dec.Join<T, TΔdecꓸJoin_T>(vs);
}

internal partial interface scale_T<T> /*dyn*/ :
    dec.Scaled<T>
{
    //  Type constraints: ~int32 | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static partial T scale<T, TΔscale_T>(T v, nint n)
    where T : /* interface{~int32 | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔscale_T : struct, scale_TΔshape<T, T>
{
    return TΔscale_T.Scale(v, n) + builtin.ConvertToType<T>(1);
}

internal partial interface scaleAll_type<T> /*dyn*/ :
    dec.Scaled<T>
{
    //  Type constraints: ~int32 | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static S scaleAll<S, T, TΔscale_T>(S s, nint n)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where T : /* interface{~int32 | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔscale_T : struct, scale_TΔshape<T, T>
{
    var @out = make<S>(len(s));
    foreach (var (i, v) in range(s)) {
        @out[i] = scale<T, TΔscale_T>(v, n);
    }
    return @out;
}

internal static partial @string name<T, TΔShown>(T v)
    where T : /* dec.Ints */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔShown : struct, decꓸShownΔshape<T>
{ return TΔShown.Name((v + builtin.ConvertToType<T>(1))); }

internal static partial T all<T, TΔAll>(T a, T b)
    where T : /* dec.Types = D32 | D64 | Pair */ new()
    where TΔAll : struct, decꓸAllΔshape<T, T>
{ return TΔAll.Add(a, b); }

partial interface ints<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: dec.D32 | Own
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal partial interface mixed_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    dec.Named
{
    //  Type constraints: ints
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static partial @string mixed<T, TΔmixed_T>(T v)
    where T : /* ints */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔmixed_T : struct, mixed_TΔshape<T>
{
    return TΔmixed_T.Name((v * builtin.ConvertToType<T>(2)));
}

partial struct key<K, V, VΔvec_T>
    where V : /* dec.Types = D32 | D64 | Pair */ new()
    where VΔvec_T : struct, vec_TΔshape<V, V>
{
    internal map<K, V> m;
}

internal static partial void add<K, V, VΔvec_T>(this key<K, V, VΔvec_T> k, K at, V v)
    where V : /* dec.Types = D32 | D64 | Pair */ new()
    where VΔvec_T : struct, vec_TΔshape<V, V>
{
    at = at.ΔCopy();

    k.m[at] = VΔvec_T.Add(k.m[at], v);
}

partial struct ds /*[]global::go.ForeignTermMethodConstraint.dec_package.D32*/;

internal static partial void main() {
    fmt.Println(newVec<dec.D32, decꓸD32ᴠvec_TΔshape>((dec.D32)1, (dec.D32)2).sum(), newVec<dec.Pair, decꓸPairᴠvec_TΔshape>(new dec.Pair(1, 2), new dec.Pair(3, 4)).sum(), newVec<dec.D64, decꓸD64ᴠvec_TΔshape>().sum());
    fmt.Println(show<dec.D32, decꓸD32ᴠshow_TΔshape, decꓸD32ᴠvec_TΔshape, dec.Join_TΔshapeOf<dec.D32, dec.D32>>((dec.D32)1, (dec.D32)2), show<dec.D64, decꓸD64ᴠshow_TΔshape, decꓸD64ᴠvec_TΔshape, dec.Join_TΔshapeOf<dec.D64, dec.D64>>((dec.D64)5), show<dec.Pair, decꓸPairᴠshow_TΔshape, decꓸPairᴠvec_TΔshape, dec.Join_TΔshapeOf<dec.Pair, dec.Pair>>(new dec.Pair(1, 1)));
    fmt.Println(scale<dec.D32, decꓸD32ᴠscale_TΔshape>((dec.D32)4, 3), scale<Own, scale_TΔshapeOf<Own, Own>>((Own)4, 3), scaleAll<ds, dec.D32, decꓸD32ᴠscale_TΔshape>(new ds(new dec.D32[]{1, 2}.slice()), 5), scaleAll<slice<Own>, Own, scale_TΔshapeOf<Own, Own>>(slice<Own>([3]), 2));
    fmt.Println(name<dec.D64, decꓸD64ᴠdecꓸShownΔshape>((dec.D64)7), name<Own, decꓸShownΔshapeOf<Own>>((Own)8), all<dec.D32, decꓸD32ᴠdecꓸAllΔshape>((dec.D32)1, (dec.D32)2), all<dec.Pair, decꓸPairᴠdecꓸAllΔshape>(new dec.Pair(1, 1), new dec.Pair(2, 2)));
    fmt.Println(mixed<dec.D32, decꓸD32ᴠmixed_TΔshape>((dec.D32)3), mixed<Own, mixed_TΔshapeOf<Own>>((Own)3));
    fmt.Println(dec.Min<dec.D32, dec.lessΔshapeOf<dec.D32, dec.D32>>((dec.D32)4, (dec.D32)3), dec.Min<Own, dec.lessΔshapeDyn<Own, Own>>((Own)4, (Own)9), dec.Total<dec.D32, dec.Total_TΔshapeOf<dec.D32, dec.D32>>((dec.D32)1, (dec.D32)2, (dec.D32)3), dec.Twice<dec.D64, dec.Twice_TΔshapeOf<dec.D64>>((dec.D64)4), dec.Twice<Own, dec.Twice_TΔshapeDyn<Own>>((Own)4));
    var k = new key<@string, dec.D64, decꓸD64ᴠvec_TΔshape>(new map<@string, dec.D64>{});
    k.add((@string)"a", (dec.D64)1);
    k.add((@string)"a", (dec.D64)2);
    fmt.Println(k.m, dec.Join<dec.D64, dec.Join_TΔshapeOf<dec.D64, dec.D64>>(slice<dec.D64>([1, 2])));
    var f = scale<dec.D32, decꓸD32ᴠscale_TΔshape>;
    fmt.Println(f(1, 1), fmt.Sprintf("%T"u8, k));
    local();
    third();
}

} // end main_package
