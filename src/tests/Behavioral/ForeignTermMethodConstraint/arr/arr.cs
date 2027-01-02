global using Days = go.ForeignTermMethodConstraint.arr_package.@base<go.ForeignTermMethodConstraint.num_package.Day, go.ForeignTermMethodConstraint.arr_package.base_TΔshapeDyn<go.ForeignTermMethodConstraint.num_package.Day, go.ForeignTermMethodConstraint.num_package.Day>>;

namespace go.ForeignTermMethodConstraint;

using num = go.ForeignTermMethodConstraint.num_package;
using go.ForeignTermMethodConstraint;
using ꓸꓸꓸnumꓸWeek = variadic<go.ForeignTermMethodConstraint.num_package.Week>;

partial class arr_package {

public partial interface base_T<T> /*dyn*/ :
    num.Stepper<T>
{
    //  Type constraints: num.Steps
    // Derived operators: none
}

public partial struct @base<T, TΔbase_T>
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{
    internal slice<T> vs;
}

internal static ж<@base<T, TΔbase_T>> newBase<T, TΔbase_T>(params variadic<T> vsʗp)
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{
    var vs = vsʗp.slice();

    return Ꮡ(new @base<T, TΔbase_T>(vs));
}

internal static partial T At⁔<T, TΔbase_T>(/*this*/ ref @base<T, TΔbase_T> b, nint i)
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{ return TΔbase_T.Next(b.vs[i], 0); }

internal static partial @string /*s*/ Text⁔<T, TΔbase_T>(/*this*/ ref @base<T, TΔbase_T> b)
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{
    @string s = default;

    foreach (var (_, v) in range(b.vs)) {
        s += TΔbase_T.Text(TΔbase_T.Next(v, 1)) + ";"u8;
    }
    return s;
}

public static readonly ж<Funcꓸꓸꓸ<num.Day, ж<@base<num.Day, base_TΔshapeDyn<num.Day, num.Day>>>>> ᏑNewDays = new StaticBox<Funcꓸꓸꓸ<num.Day, ж<@base<num.Day, base_TΔshapeDyn<num.Day, num.Day>>>>>(newBase<num.Day, base_TΔshapeDyn<num.Day, num.Day>>);
public static ref Funcꓸꓸꓸ<num.Day, ж<@base<num.Day, base_TΔshapeDyn<num.Day, num.Day>>>> NewDays => ref ((StaticBox<Funcꓸꓸꓸ<num.Day, ж<@base<num.Day, base_TΔshapeDyn<num.Day, num.Day>>>>>)ᏑNewDays).ValueSlot;

public static ж<@base<num.Week, base_TΔshapeDyn<num.Week, num.Week>>> NewWeeks(params ꓸꓸꓸnumꓸWeek vsʗp) {
    var vs = vsʗp;

    return newBase<num.Week, base_TΔshapeDyn<num.Week, num.Week>>(vs.ꓸꓸꓸ);
}

partial struct builder<T, TΔbase_T>
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{
    /*embed*/ public Days Days;
    internal T last;
}

internal static partial void Append⁔<T, TΔbase_T>(/*this*/ ref builder<T, TΔbase_T> b, T v)
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{ assign(ref b.last, TΔbase_T.Next(v, 10)); }
internal static T Last⁔<T, TΔbase_T>(/*this*/ ref builder<T, TΔbase_T> b)
    where T : /* num.Steps = Day | Week */ new()
    where TΔbase_T : struct, base_TΔshape<T, T>
{ return b.last.ΔCopy(); }

partial struct DayBuilder {
    /*embed*/ internal ж<builder<ForeignTermMethodConstraint.num_package.Day, base_TΔshapeDyn<ForeignTermMethodConstraint.num_package.Day, ForeignTermMethodConstraint.num_package.Day>>> builder;
}

public static DayBuilder NewDayBuilder() { return new DayBuilder(Ꮡ(new builder<num.Day, base_TΔshapeDyn<num.Day, num.Day>>())); }

} // end arr_package
