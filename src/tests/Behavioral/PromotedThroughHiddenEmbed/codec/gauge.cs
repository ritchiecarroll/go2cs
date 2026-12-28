namespace go.PromotedThroughHiddenEmbed;

partial class codec_package {

partial struct Gauge {
    /*embed*/ internal ж<meter> meter;
}

partial struct Dial {
    /*embed*/ internal face face;
}

partial struct face {
    /*embed*/ internal ж<meter> meter;
}

partial struct meter {
    internal nint n;
}

internal static nint Turn⁔(/*this*/ ref meter m, nint d) {
    m.n += d;
    return m.n;
}

internal static (nint, @string) Both⁔(/*this*/ ref meter m) { return (m.n, "both"); }
internal static void Reset⁔(/*this*/ ref meter m) { m.n = 0; }

internal static Func<nint> Counter⁔(/*this*/ ж<meter> Ꮡm) {
    return [GoFunc("(*meter).Counter.func1")] () => {
        Ꮡm.Value.n++;
        return Ꮡm.Value.n;
    };
}

internal static nint Read⁔(/*this*/ meter m) { return m.n; }

public static Gauge NewGauge(nint n) { return new Gauge(Ꮡ(new meter(n))); }
public static Dial NewDial(nint n) { return new Dial(new face(Ꮡ(new meter(n)))); }

} // end codec_package
