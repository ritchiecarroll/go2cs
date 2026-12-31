global using structArms_h = go.main_package.exactArms_type;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct boxOf<T>
    where T : /* holder */ new()
{
    internal nint n;
    internal T v;
}

internal static boxOf<T> boxVar<T>()
    where T : /* holder */ new()
{
    boxOf<T> b = golib.GoTypeArgZero.Of<boxOf<T>>();
    return b;
}

internal static (boxOf<T> b, error err) boxResult<T>()
    where T : /* holder */ new()
{
    boxOf<T> b = golib.GoTypeArgZero.Of<boxOf<T>>();
    error err = default;

    return (b, err);
}

internal static ж<boxOf<T>> boxNew<T>()
    where T : /* holder */ new()
{ return @new<boxOf<T>>(); }

internal static slice<boxOf<T>> boxMade<T>()
    where T : /* holder */ new()
{ return new slice<boxOf<T>>(1); }

internal static boxOf<T> boxMiss<T>(map<nint, boxOf<T>> m)
    where T : /* holder */ new()
{ return m[0].ΔClone(); }

internal partial struct boxLocal_loc<T> /*dyn*/ {
    internal T v;
}

internal static any boxLocal<T>()
    where T : /* holder */ new()
{
    boxLocal_loc<T> l = golib.GoTypeArgZero.Of<boxLocal_loc<T>>();
    return l;
}

internal partial struct boxUnnamed_s<T> /*dyn*/ {
    public T V;
}

internal static any boxUnnamed<T>()
    where T : /* holder */ new()
{
    boxUnnamed_s<T> s = golib.GoTypeArgZero.Of<boxUnnamed_s<T>>();
    return s;
}

internal static void structArms() {
    var (r, _) = boxResult<structArms_h>();
    var evalᴛ1 = boxVar<structArms_h>();
    var evalᴛ2 = boxNew<structArms_h>();
    var evalᴛ3 = boxMade<structArms_h>();
    var evalᴛ4 = boxMiss<structArms_h>(new map<nint, boxOf<structArms_h>>{});
    var evalᴛ5 = boxLocal<structArms_h>();
    var evalᴛ6 = boxUnnamed<structArms_h>();
    fmt.Println(evalᴛ1, r.ΔClone(), evalᴛ2.Value.ΔClone(), evalᴛ3, evalᴛ4, evalᴛ5, evalᴛ6);
    var b = boxVar<structArms_h>();
    b.v.A[1] = 7;
    var c = b.ΔClone();
    c.v.A[0] = 8;
    fmt.Println(b, c, new boxOf<structArms_h>().v.A);
}

} // end main_package
