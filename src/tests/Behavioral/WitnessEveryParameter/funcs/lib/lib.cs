namespace go.WitnessEveryParameter.funcs;

partial class lib_package {

partial interface Handler {
    //  Type constraints: ~func(string) string
    // Derived operators: none
    @string Name();
}

partial struct Mux<H, HΔHandler>
    where H : /* interface{~func(string) string} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
{
    internal slice<H> hs;
}

internal static ж<Mux<H, HΔHandler>> Add⁔<H, HΔHandler>(/*this*/ ж<Mux<H, HΔHandler>> Ꮡm, H h)
    where H : /* interface{~func(string) string} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
{
    ref var m = ref Ꮡm.DerefOrNull();

    m.hs = append(m.hs, h);
    return Ꮡm;
}

internal static partial @string /*out*/ Run⁔<H, HΔHandler>(/*this*/ ref Mux<H, HΔHandler> m, @string s)
    where H : /* interface{~func(string) string} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
{
    @string @out = default;

    foreach (var (_, h) in range(m.hs)) {
        @out += HΔHandler.Name(h) + ":"u8 + global::go.golib.GoFuncConversion.As<Func<@string, @string>>(h)(s) + ";"u8;
    }
    return @out;
}

public static ж<Mux<H, HΔHandler>> NewMux<H, HΔHandler>(params variadic<H> hsʗp)
    where H : /* interface{~func(string) string} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
{
    var hs = hsʗp.slice();

    return Ꮡ(new Mux<H, HΔHandler>(hs));
}

public delegate @string Up(@string _);

internal static @string Name⁔(/*this*/ Up _) { return "up"; }

public static ж<Mux<Up, HandlerΔshapeDyn<Up>>> Ups = NewMux<Up, HandlerΔshapeDyn<Up>>([GoFunc("init.func1")] (@string s) => s + "^"u8);

public static ж<Mux<Up, HandlerΔshapeDyn<Up>>> Of(Up u) { return (Ꮡ(new Mux<Up, HandlerΔshapeDyn<Up>>())).Add(u); }

partial interface Doer {
    nint Do();
}
partial struct Pool<D, DΔDoer>
    where DΔDoer : struct, DoerΔshape<D>
{
    internal D d;
}

internal static partial nint Go⁔<D, DΔDoer>(/*this*/ Pool<D, DΔDoer> p)
    where DΔDoer : struct, DoerΔshape<D>
{ return DΔDoer.Do(p.d); }
public static Pool<D, DΔDoer> Put<D, DΔDoer>(D d)
    where DΔDoer : struct, DoerΔshape<D>
{ return new Pool<D, DΔDoer>(d.ΔCopy()); }
public static partial nint /*n*/ Do<D, DΔDoer>(slice<D> ds)
    where DΔDoer : struct, DoerΔshape<D>
{
    nint n = default;

    foreach (var (_, d) in range(ds)) {
        n += DΔDoer.Do(d);
    }
    return n;
}

partial interface Sealed {
    nint @do();
}

public delegate nint SF();

internal static partial nint do⁔(/*this*/ SF f) { return f() + 7; }

partial struct Keep<S, SΔSealed>
    where SΔSealed : struct, SealedΔshape<S>
{
    public S ΔS;
}

internal static partial nint Run⁔<S, SΔSealed>(/*this*/ Keep<S, SΔSealed> k)
    where SΔSealed : struct, SealedΔshape<S>
{ return SΔSealed.@do(k.ΔS); }

public static partial nint RunIt<S, SΔSealed>(params variadic<S> sʗp)
    where SΔSealed : struct, SealedΔshape<S>
{
    var s = sʗp.sslice();

    return SΔSealed.@do(s[0]);
}

internal static Keep<SF, SealedΔshapeDyn<SF>> _ᴛ1ʗ = new Keep<SF, SealedΔshapeDyn<SF>>();

} // end lib_package
