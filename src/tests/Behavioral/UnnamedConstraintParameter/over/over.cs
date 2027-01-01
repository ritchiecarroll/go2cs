namespace go.UnnamedConstraintParameter;

using fmt = fmt_package;
using api = go.UnnamedConstraintParameter.api_package;
using go.UnnamedConstraintParameter;

partial class over_package {

public static partial @string M<T, U, TΔMarker, UΔStringer>(T t, U u)
    where TΔMarker : struct, apiꓸMarkerΔshape<T, U>
    where UΔStringer : struct, fmtꓸStringerΔshape<U>
{
    u = u.ΔCopy();

    return TΔMarker.Name(t) + " "u8 + UΔStringer.String(u);
}

public static partial @string F<T, U, TΔFree>(T t, U u)
    where TΔFree : struct, apiꓸFreeΔshape<T, U>
{
    u = u.ΔCopy();

    return TΔFree.Name(t) + fmt.Sprintf(" %T"u8, (u).OrTypedNilOf());
}

public static partial @string N<T, U, TΔNum>(T t, U u)
    where U : /* ~int | ~string */ IAdditionOperators<U, U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
    where TΔNum : struct, apiꓸNumΔshape<T, U>
{ return TΔNum.Name(t) + fmt.Sprintf(" %v"u8, u); }

public static @string H<T, U, TΔHid>(T t, U u)
    where TΔHid : struct, apiꓸHidΔshape<T, U>
{
    t = t.ΔCopy();
    u = u.ΔCopy();

    api.Hid<U> m = ((any)(t).OrTypedNilOf())?._<api.Hid<U>>();
    return fmt.Sprintf("%T %T"u8, m, (u).OrTypedNilOf());
}

partial struct Reg<T, U, TΔFree>
    where TΔFree : struct, apiꓸFreeΔshape<T, U>
{
    public slice<T> Ts;
}

internal static ж<Reg<T, U, TΔFree>> Add⁔<T, U, TΔFree>(/*this*/ ж<Reg<T, U, TΔFree>> Ꮡr, T t)
    where TΔFree : struct, apiꓸFreeΔshape<T, U>
{
    ref var r = ref Ꮡr.DerefOrNull();

    r.Ts = append(r.Ts, t.ΔCopy());
    return Ꮡr;
}

internal static partial @string /*s*/ All⁔<T, U, TΔFree>(/*this*/ ref Reg<T, U, TΔFree> r)
    where TΔFree : struct, apiꓸFreeΔshape<T, U>
{
    @string s = default;

    foreach (var (_, t) in range(r.Ts)) {
        s += TΔFree.Name(t) + ","u8;
    }
    return s;
}
internal static partial @string inner<T, U, TΔFree>(T t)
    where TΔFree : struct, apiꓸFreeΔshape<T, U>
{ return "["u8 + TΔFree.Name(t) + "]"u8; }

public static @string Outer<T, U, TΔFree>(T t, U u)
    where TΔFree : struct, apiꓸFreeΔshape<T, U>
{
    t = t.ΔCopy();
    u = u.ΔCopy();

    return inner<T, U, TΔFree>(t) + F<T, U, TΔFree>(t, u);
}

} // end over_package
