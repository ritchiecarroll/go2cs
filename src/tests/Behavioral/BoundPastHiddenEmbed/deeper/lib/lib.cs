namespace go.BoundPastHiddenEmbed.deeper;

using fmt = fmt_package;

partial class lib_package {

partial struct counter {
    public nint N;
    public array<nint> A = new(3);
    public map<@string, nint> M;
}

internal static @string Read⁔(/*this*/ counter c) {
    c = c.ΔClone();

    return fmt.Sprint(c.N, c.A, len(c.M));
}

internal static nint Inc⁔(/*this*/ ref counter c, nint d) {
    c.N += d;
    c.A[1] += d;
    return c.N;
}

partial struct mid {
    /*embed*/ internal ж<counter> counter;
}
partial struct Two {
    /*embed*/ internal ж<mid> mid;
}

public static Two NewTwo(nint n) { return new Two(Ꮡ(new mid(Ꮡ(new counter(N: n, M: new map<@string, nint>{}))))); }
internal static void SwapLow⁔(/*this*/ Two t, nint n) { t.mid.counter = Ꮡ(new counter(N: n)); }
internal static void SwapHigh⁔(/*this*/ ref Two t, nint n) { t.mid = Ꮡ(new mid(Ꮡ(new counter(N: n)))); }

partial struct low {
    /*embed*/ internal counter counter;
}
partial struct wrap {
    /*embed*/ internal ж<low> low;
}
partial struct Mixed {
    /*embed*/ internal wrap wrap;
}

public static Mixed NewMixed(nint n) { return new Mixed(new wrap(Ꮡ(new low(new counter(N: n))))); }
internal static void Swap⁔(/*this*/ ref Mixed m, nint n) { m.wrap.low = Ꮡ(new low(new counter(N: n))); }

partial interface Namer {
    @string Name(@string p);
}
partial struct nm {
    internal @string s;
}

internal static @string Name⁔(/*this*/ nm n, @string p) { return p + n.s; }

partial struct holder {
    /*embed*/ public Namer Namer;
}
partial interface hidden {
    @string Hid();
}
partial struct hid {
    internal @string s;
}

internal static @string Hid⁔(/*this*/ ref hid h) { return h.s; }

partial struct holder2 {
    /*embed*/ internal hidden hidden;
}
partial struct Named {
    /*embed*/ internal ж<holder> holder;
    /*embed*/ internal ж<holder2> holder2;
}

public static Named NewNamed(@string s) { return new Named(Ꮡ(new holder(new nm(s))), Ꮡ(new holder2(new hidжhidden(Ꮡ(new hid(s)))))); }

internal static void Set⁔(/*this*/ Named n, @string s) {
    n.holder.Namer = new nm(s);
    n.holder2.hidden = new hidжhidden(Ꮡ(new hid(s)));
}

partial struct cell<T> {
    internal T v;
}

internal static T Get⁔<T>(/*this*/ cell<T> c) { return c.v.ΔCopy(); }
internal static void Put⁔<T>(/*this*/ ref cell<T> c, T v) { assign(ref c.v, v); }

partial struct Box<T> {
    /*embed*/ internal ж<cell<T>> cell;
}

public static ж<Box<T>> NewBox<T>(T v) { return Ꮡ(new Box<T>(Ꮡ(new cell<T>(v.ΔCopy())))); }
internal static void Swap⁔<T>(/*this*/ ref Box<T> b, T v) { b.cell = Ꮡ(new cell<T>(v.ΔCopy())); }

} // end lib_package
