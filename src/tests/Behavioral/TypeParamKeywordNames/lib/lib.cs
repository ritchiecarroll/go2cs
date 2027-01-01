namespace go.TypeParamKeywordNames;

using fmt = fmt_package;

partial class lib_package {

partial struct Stream<Δin, Δout> {
    public Func<Δin, Δout> Map;
    internal slice<Δin> @in;
    public Δout Last;
}

public static ж<Stream<Δin, Δout>> New<Δin, Δout>(Func<Δin, Δout> f, params variadic<Δin> startʗp) {
    var start = startʗp.slice();

    return Ꮡ(new Stream<Δin, Δout>(Map: f, @in: start, Last: golib.GoTypeArgZero.Of<Δout>()));
}

internal static ж<Stream<Δin, Δout>> Push⁔<Δin, Δout>(/*this*/ ж<Stream<Δin, Δout>> Ꮡs, Δin v) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.@in = append(s.@in, v.ΔCopy());
    return Ꮡs;
}

internal static partial slice<Δout> All⁔<Δin, Δout>(/*this*/ ref Stream<Δin, Δout> s) {
    slice<Δout> r = default;
    foreach (var (_, @in) in range(s.@in)) {
        assign(ref s.Last, s.Map(@in));
        r = append(r, s.Last.ΔCopy());
    }
    return r;
}

internal static @string String⁔<Δin, Δout>(/*this*/ Stream<Δin, Δout> s) {
    s = s.ΔClone();

    return fmt.Sprintf("%d%+v"u8, len(s.@in), s.@in);
}

partial interface Eventer<Δevent> {
    Δevent Fire(Δevent _);
}

partial interface Setter<Δobject> {
    //  Type constraints: *Δobject
    // Derived operators: none
    void Set(@string _);
}

public static partial Δobject /*o*/ Build<Δobject, ΔrefΔSetter>(@string s)
    /* where Δref : Setter[Δobject] (erased: Δref renders as ж<Δobject>) */
    where ΔrefΔSetter : struct, SetterΔshape<ж<Δobject>, Δobject>
{
    ref var o = ref heap(builtin.GoZero<Δobject>(), out var Ꮡo);

    ΔrefΔSetter.Set(Ꮡo, s);
    return o.ΔCopy();
}

public static partial Δevent Fire<Δevent, E>(E e, Δevent v)
    where E : Eventer<Δevent>
{ return e.Fire(v); }

partial struct Num<Δoperator>
    where Δoperator : /* ~int | ~float64 */ IAdditionOperators<Δoperator, Δoperator, Δoperator>, ISubtractionOperators<Δoperator, Δoperator, Δoperator>, IMultiplyOperators<Δoperator, Δoperator, Δoperator>, IDivisionOperators<Δoperator, Δoperator, Δoperator>, IIncrementOperators<Δoperator>, IDecrementOperators<Δoperator>, IUnaryNegationOperators<Δoperator, Δoperator>, IEqualityOperators<Δoperator, Δoperator, bool>, IComparisonOperators<Δoperator, Δoperator, bool>, new()
{
    public Δoperator Sum;
}

internal static void Add⁔<Δoperator>(/*this*/ ref Num<Δoperator> n, Δoperator v)
    where Δoperator : /* ~int | ~float64 */ IAdditionOperators<Δoperator, Δoperator, Δoperator>, ISubtractionOperators<Δoperator, Δoperator, Δoperator>, IMultiplyOperators<Δoperator, Δoperator, Δoperator>, IDivisionOperators<Δoperator, Δoperator, Δoperator>, IIncrementOperators<Δoperator>, IDecrementOperators<Δoperator>, IUnaryNegationOperators<Δoperator, Δoperator>, IEqualityOperators<Δoperator, Δoperator, bool>, IComparisonOperators<Δoperator, Δoperator, bool>, new()
{ n.Sum += v; }

} // end lib_package
