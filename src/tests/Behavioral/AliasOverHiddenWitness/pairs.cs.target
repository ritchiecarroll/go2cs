namespace go;

using fmt = fmt_package;
using lib = AliasOverHiddenWitness.lib_package;
using AliasOverHiddenWitness;

partial class main_package {

partial interface shower {
    @string Show();
}

partial interface setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

partial struct box<T, TΔshower>
    where TΔshower : struct, showerΔshape<T>
{
    internal T v;
}

internal static partial @string get<T, TΔshower>(this ref box<T, TΔshower> b)
    where TΔshower : struct, showerΔshape<T>
{ return TΔshower.Show(b.v); }

internal static partial T parse<T, PTΔsetter>(@string s)
    /* where PT : setter[T] (erased: PT renders as ж<T>) */
    where PTΔsetter : struct, setterΔshape<ж<T>, T>
{
    ref var t = ref heap(builtin.GoZero<T>(), out var Ꮡt);
    PTΔsetter.Set(Ꮡt, s);
    return t.ΔCopy();
}

internal static partial @string each<T, TΔshower>(params variadic<T> xsʗp)
    where TΔshower : struct, showerΔshape<T>
{
    var xs = xsʗp.sslice();

    @string @out = "";
    foreach (var (_, x) in range(xs)) {
        @out += TΔshower.Show(x) + ";"u8;
    }
    return @out;
}

internal static partial @string pick<T, TΔshower>(map<@string, T> m, @string k)
    where TΔshower : struct, showerΔshape<T>
{ return TΔshower.Show(m[k]); }

internal static void pairs() {
    ref var g = ref heap<libꓸGauge>(parse<libꓸGauge, libꓸgaugeжsetterΔshape>("42"), out var Ꮡg);
    fmt.Println(each<libꓸGauge, libꓸgaugeᴠshowerΔshape>(g, g), each<ж<lib.gauge>, libꓸgaugeжshowerΔshape>(lib.NewGauge(7)));

    var (b, p) = (Ꮡ(new box<libꓸGauge, libꓸgaugeᴠshowerΔshape>(g)), Ꮡ(new box<ж<libꓸGauge>, libꓸgaugeжshowerΔshape>(Ꮡg)));
    p.v.Set("5");
    fmt.Println(b.get(), p.get(), g.Show());

    fmt.Println(pick<lib.level, libꓸlevelᴠshowerΔshape>(lib.DefaultLevels(), "a"));
}

} // end main_package
