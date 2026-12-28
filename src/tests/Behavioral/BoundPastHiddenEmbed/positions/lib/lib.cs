namespace go.BoundPastHiddenEmbed.positions;

using fmt = fmt_package;

partial class lib_package {

partial struct counter {
    public nint N;
}

internal static nint Read⁔(/*this*/ counter c) { return c.N; }
internal static nint Add⁔(/*this*/ counter c, nint d) { return c.N + d; }
internal static void Show⁔(/*this*/ counter c) { fmt.Println("show", c.N); }
internal static void Inc⁔(/*this*/ ref counter c) { c.N++; }

internal static nint Next⁔(/*this*/ ref counter c) {
    c.N++;
    return c.N;
}

partial struct In {
    /*embed*/ internal ж<counter> counter;
}

public static ж<In> NewIn(nint n) { return Ꮡ(new In(Ꮡ(new counter(n)))); }
internal static void Swap⁔(/*this*/ ref In i, nint n) { i.counter = Ꮡ(new counter(n)); }

partial struct Tally {
    public nint N;
}

internal static void Bump⁔(/*this*/ ref Tally t) { t.N++; }
internal static nint Get⁔(/*this*/ ref Tally t) { return t.N; }

partial struct cell {
    /*embed*/ public Tally Tally;
}
partial struct Row {
    /*embed*/ internal ж<cell> cell;
}

public static ж<Row> NewRow(nint n) { return Ꮡ(new Row(Ꮡ(new cell(new Tally(n))))); }
internal static void Swap⁔(/*this*/ ref Row r, nint n) { r.cell = Ꮡ(new cell(new Tally(n))); }

} // end lib_package
