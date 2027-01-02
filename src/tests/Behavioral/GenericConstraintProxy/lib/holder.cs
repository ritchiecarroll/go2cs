namespace go.GenericConstraintProxy;

partial class lib_package {

partial struct Holder<T, TΔMarked>
    where TΔMarked : struct, MarkedΔshape<T>
{
    public T V;
}

public static ж<Holder<T, TΔMarked>> NewHolder<T, TΔMarked>(T v)
    where TΔMarked : struct, MarkedΔshape<T>
{ return Ꮡ(new Holder<T, TΔMarked>(V: v.ΔCopy())); }

internal static partial nint Bump⁔<T, TΔMarked>(/*this*/ Holder<T, TΔMarked> h)
    where TΔMarked : struct, MarkedΔshape<T>
{
    h = h.ΔClone();

    TΔMarked.mark(h.V, "h");
    return TΔMarked.Open(h.V);
}

internal static nint Twice⁔<T, TΔMarked>(/*this*/ ж<Holder<T, TΔMarked>> Ꮡh)
    where TΔMarked : struct, MarkedΔshape<T>
{ return Ꮡh.Bump() + Ꮡh.Bump(); }

internal static Action<@string> Mark⁔<T, TΔMarked>(/*this*/ Holder<T, TΔMarked> h)
    where TΔMarked : struct, MarkedΔshape<T>
{
    h = h.ΔClone();

    var recvʗ1 = h.V.ΔReceiver();
    return [GoWrapper("Holder[...].Mark.func1")] (@string p1) => TΔMarked.mark(recvʗ1, p1);
}

partial struct Tally {
    /*embed*/ public Base Base;
}

public static nint Own() { return NewHolder<ж<Tally>, TallyжMarkedΔshape>(Ꮡ(new Tally(new Base(Sum: 3)))).Twice(); }

partial struct Deck<E, S, SΔSealed>
    where SΔSealed : struct, SealedΔshape<S, E>
{
    public S ΔS;
}

internal static partial (E, E) Seal⁔<E, S, SΔSealed>(/*this*/ Deck<E, S, SΔSealed> d, E v)
    where SΔSealed : struct, SealedΔshape<S, E>
{
    d = d.ΔClone();

    return (SΔSealed.seal(d.ΔS, v), SΔSealed.Open(d.ΔS));
}

} // end lib_package
