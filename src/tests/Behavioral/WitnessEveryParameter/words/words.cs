namespace go.WitnessEveryParameter;

using fmt = fmt_package;

partial class words_package {

partial interface Value {
    @string Kind();
}

partial interface Word :
    Value
{
    nint Bits();
}

public partial interface wrap<T> :
    Value

    /* where T : Value (not a C# clause: a pointer does not implement Value) */{
    T Wrap(nint n);
}

partial struct W64 {
    internal nint n;
}

internal static @string Kind⁔(/*this*/ W64 _) { return "w64"; }
internal static nint Bits⁔(/*this*/ W64 w) { return w.n; }
internal static W64 Wrap⁔(/*this*/ W64 _, nint n) { return new W64(n); }

partial struct P64 {
    internal nint n;
}

internal static @string Kind⁔(/*this*/ ref P64 _) { return "p64"; }
internal static nint Bits⁔(/*this*/ ref P64 w) { return w.n * 2; }
internal static ж<P64> Wrap⁔(/*this*/ ref P64 _, nint n) { return Ꮡ(new P64(n)); }

public static partial T Arg<W, T, WΔwrap, TΔWord>(nint n)
    where WΔwrap : struct, wrapΔshape<W, T>
    where TΔWord : struct, WordΔshape<T>
{
    W x = builtin.GoZero<W>();
    return WΔwrap.Wrap(x, n + TΔWord.Bits(WΔwrap.Wrap(x, n)));
}

internal partial interface mix_W<T> /*dyn*/ :
    wrap<T>
{
    nint Bits();
}

internal static partial nint /*n*/ mix<T, W, TΔWord>(W w, params variadic<T> tsʗp)
    where W : mix_W<T>
    where TΔWord : struct, WordΔshape<T>
{
    nint n = default;
    var ts = tsʗp.slice();
    w = w.ΔCopy();

    foreach (var (_, t) in range(append(ts, w.Wrap(1)))) {
        n += TΔWord.Bits(t) + w.Bits();
    }
    return n;
}

public static void Run() {
    var evalᴛ1 = Arg<W64, W64, wrapΔshapeOf<W64, W64>, WordΔshapeOf<W64>>(1);
    var evalᴛ2 = Arg<ж<P64>, ж<P64>, P64жwrapΔshape, P64жWordΔshape>(1);
    var evalᴛ3 = Arg<W64, W64, wrapΔshapeOf<W64, W64>, WordΔshapeOf<W64>>(2);
    var evalᴛ4 = evalᴛ3.Kind();
    fmt.Println(evalᴛ1, evalᴛ2.n, evalᴛ4);
    fmt.Println(mix<W64, W64, WordΔshapeOf<W64>>(new W64(1), new W64(2)), mix<ж<P64>, P64жmix_Wᴾ, P64жWordΔshape>(Ꮡ(new P64(1)), Ꮡ(new P64(2))), mix<Value2, two, WordΔshapeOf<Value2>>(new two()));
}

partial interface Value2 :
    Word
{
}
partial struct two {
}

internal static @string Kind⁔(/*this*/ two _) { return "two"; }
internal static nint Bits⁔(/*this*/ two _) { return 5; }
internal static Value2 Wrap⁔(/*this*/ two _, nint n) { return new W64(n); }

} // end words_package
