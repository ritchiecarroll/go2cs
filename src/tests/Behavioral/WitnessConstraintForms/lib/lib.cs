namespace go.WitnessConstraintForms;

partial class lib_package {

public partial interface Row_T /*dyn*/ {
    nint Len();
}

partial struct Row<T, TΔRow_T>
    where TΔRow_T : struct, Row_TΔshape<T>
{
    public slice<T> Items;
}

internal static nint /*n*/ Total⁔<T, TΔRow_T>(/*this*/ ref Row<T, TΔRow_T> r)
    where TΔRow_T : struct, Row_TΔshape<T>
{
    nint n = default;

    foreach (var (_, item) in range(r.Items)) {
        n += TΔRow_T.Len(item);
    }
    return n;
}

public partial interface Again_T /*dyn*/ {
    nint Len();
}

partial struct Again<T, TΔAgain_T>
    where TΔAgain_T : struct, Again_TΔshape<T>
{
    public T One;
}

internal static partial nint Len⁔<T, TΔAgain_T>(/*this*/ Again<T, TΔAgain_T> a)
    where TΔAgain_T : struct, Again_TΔshape<T>
{ return TΔAgain_T.Len(a.One); }

public partial interface Grow_T /*dyn*/ {
    nint Len();
}

public static slice<T> Grow<T>(slice<T> xs, T x) {
    x = x.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref xs[0], x);
    return append(xs, x.ΔCopy());
}

partial interface Stringish {
    @string String();
}

public static partial @string Ext<U>(U u)
    where U : Stringish
{ return u.String(); }

} // end lib_package
