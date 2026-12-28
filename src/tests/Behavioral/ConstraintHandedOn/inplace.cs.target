namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct IX /*num:nint*/;

public static @string Name(this IX _) { return "x"; }

public partial interface ia_T /*dyn*/ :
    ib_T
{
    new @string Name();
}

internal static @string ia<T>(T t)
    where T : ia_T
{ return "ia"u8 + ib(t); }
public partial interface ib_T /*dyn*/ {
    @string Name();
}

internal static partial @string ib<T>(T t)
    where T : ib_T
{ return "ib"u8 + t.Name(); }

public partial interface Y_T /*dyn*/ :
    ia_T,
    Z_T
{
    new @string Name();
}

partial struct Y<T>
    where T : Y_T
{
    internal T v;
}

public static @string S<T>(this Y<T> y)
    where T : Y_T
{
    y = y.ΔClone();

    return ia(y.v) + new Z<T>(y.v.ΔCopy()).S();
}

public partial interface Z_T /*dyn*/ :
    ib_T
{
    new @string Name();
}

partial struct Z<T>
    where T : Z_T
{
    internal T v;
}

public static partial @string S<T>(this Z<T> z)
    where T : Z_T
{
    z = z.ΔClone();

    return ib(z.v) + z.v.Name();
}

public partial interface L_K<ΔT> /*dyn; operators = Sum, Comparable, Ordered*/ :
    ia_T
{
    //  Type constraints: ~int | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    new @string Name();
}

partial struct L<K>
    where K : L_K<K>, new()
{
    internal K k;
}

public static partial @string Get<K>(this L<K> l, K m)
    where K : L_K<K>, new()
{ return big(l.k, m).Name() + ia(m); }
internal static K big<K>(K x, K y)
    where K : L_K<K>, new()
{
    if (x > y) {
        return x;
    }
    return y;
}

internal static void inPlace() { fmt.Println(ia((IX)1), new Y<IX>(2).S(), new L<IX>(3).Get((IX)4)); }

} // end main_package
