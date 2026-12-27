global using Days = go.ForeignTermMethodConstraint.arr_package.@base<go.ForeignTermMethodConstraint.num_package.Day>;

namespace go.ForeignTermMethodConstraint;

using num = go.ForeignTermMethodConstraint.num_package;
using go.ForeignTermMethodConstraint;
using ꓸꓸꓸnumꓸWeek = variadic<go.ForeignTermMethodConstraint.num_package.Week>;

partial class arr_package {

public partial struct @base<T>
    where T : num.Stepper<T>, new()
{
    internal slice<T> vs;
}

internal static ж<@base<T>> newBase<T>(params variadic<T> vsʗp)
    where T : num.Stepper<T>, new()
{
    var vs = vsʗp.slice();

    return Ꮡ(new @base<T>(vs));
}

internal static partial T At⁔<T>(/*this*/ ref @base<T> b, nint i)
    where T : num.Stepper<T>, new()
{ return b.vs[i].Next(0); }

internal static @string /*s*/ Text⁔<T>(/*this*/ ref @base<T> b)
    where T : num.Stepper<T>, new()
{
    @string s = default;

    foreach (var (_, v) in range(b.vs)) {
        s += v.Next(1).Text() + ";"u8;
    }
    return s;
}

public static readonly ж<Funcꓸꓸꓸ<num.Day, ж<@base<num.Day>>>> ᏑNewDays = new StaticBox<Funcꓸꓸꓸ<num.Day, ж<@base<num.Day>>>>(newBase<num.Day>);
public static ref Funcꓸꓸꓸ<num.Day, ж<@base<num.Day>>> NewDays => ref ((StaticBox<Funcꓸꓸꓸ<num.Day, ж<@base<num.Day>>>>)ᏑNewDays).ValueSlot;

public static ж<@base<num.Week>> NewWeeks(params ꓸꓸꓸnumꓸWeek vsʗp) {
    var vs = vsʗp;

    return newBase(vs.ꓸꓸꓸ);
}

partial struct builder<T>
    where T : num.Stepper<T>, new()
{
    /*embed*/ public Days Days;
    internal T last;
}

internal static partial void Append⁔<T>(/*this*/ ref builder<T> b, T v)
    where T : num.Stepper<T>, new()
{ assign(ref b.last, v.Next(10)); }
internal static T Last⁔<T>(/*this*/ ref builder<T> b)
    where T : num.Stepper<T>, new()
{ return b.last.ΔCopy(); }

partial struct DayBuilder {
    /*embed*/ internal ж<builder<ForeignTermMethodConstraint.num_package.Day>> builder;
}

public static DayBuilder NewDayBuilder() { return new DayBuilder(Ꮡ(new builder<num.Day>())); }

} // end arr_package
