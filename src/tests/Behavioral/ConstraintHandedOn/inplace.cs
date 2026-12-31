namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct IX /*num:nint*/;

public static @string Name(this IX _) { return "x"; }

public partial interface ia_T /*dyn*/ {
    @string Name();
}

internal static @string ia<T, TΔia_T>(T t)
    where TΔia_T : struct, ia_TΔshape<T>
{ return "ia"u8 + ib<T, TΔia_T>(t); }
internal static partial @string ib<T, TΔia_T>(T t)
    where TΔia_T : struct, ia_TΔshape<T>
{ return "ib"u8 + TΔia_T.Name(t); }

partial struct Y<T, TΔia_T>
    where TΔia_T : struct, ia_TΔshape<T>
{
    internal T v;
}

public static @string S<T, TΔia_T>(this Y<T, TΔia_T> y)
    where TΔia_T : struct, ia_TΔshape<T>
{
    y = y.ΔClone();

    return ia<T, TΔia_T>(y.v) + new Z<T, TΔia_T>(y.v.ΔCopy()).S();
}

partial struct Z<T, TΔia_T>
    where TΔia_T : struct, ia_TΔshape<T>
{
    internal T v;
}

public static partial @string S<T, TΔia_T>(this Z<T, TΔia_T> z)
    where TΔia_T : struct, ia_TΔshape<T>
{
    z = z.ΔClone();

    return ib<T, TΔia_T>(z.v) + TΔia_T.Name(z.v);
}

public partial interface L_K<ΔT> /*dyn; operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string Name();
}

partial struct L<K, KΔL_K>
    where K : /* interface{~int | ~string} */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where KΔL_K : struct, L_KΔshape<K>
{
    internal K k;
}

public static partial @string Get<K, KΔL_K>(this L<K, KΔL_K> l, K m)
    where K : /* interface{~int | ~string} */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where KΔL_K : struct, L_KΔshape<K>
{ return KΔL_K.Name(big(l.k, m)) + ia<K, ia_TΔshapeViaL_K<K, KΔL_K>>(m); }
internal static K big<K>(K x, K y)
    where K : /* interface{~int | ~string} */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    if (x > y) {
        return x;
    }
    return y;
}

internal static void inPlace() { fmt.Println(ia<IX, ia_TΔshapeOf<IX>>((IX)1), new Y<IX, ia_TΔshapeOf<IX>>(2).S(), new L<IX, L_KΔshapeOf<IX>>(3).Get((IX)4)); }

} // end main_package
