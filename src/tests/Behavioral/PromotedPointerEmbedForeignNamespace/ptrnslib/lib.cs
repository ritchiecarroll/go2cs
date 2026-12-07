namespace go.go;

partial class ptrembedns_package {

partial struct Counter {
    internal slice<nint> hits;
    internal @string name;
}

public static ж<Counter> NewCounter(@string name) {
    return Ꮡ(new Counter(hits: new slice<nint>(1), name: name));
}

internal static void Bump⁔(/*this*/ ref Counter c, nint n) { c.hits[0] += n; }

internal static void Rename⁔(/*this*/ ref Counter c, @string s) { c.name = s; }

internal static nint Total⁔(/*this*/ Counter c) { return c.hits[0]; }

internal static void Stamp⁔(/*this*/ Counter c, nint n) { c.hits[0] = c.hits[0] * 10 + n; }

internal static @string Name⁔(/*this*/ Counter c) { return c.name; }

partial struct Gauge {
    internal slice<nint> levels;
}

public static ж<Gauge> NewGauge() { return Ꮡ(new Gauge(levels: new slice<nint>(1))); }

internal static void Raise⁔(/*this*/ ref Gauge g, nint n) { g.levels[0] += n; }

internal static nint Level⁔(/*this*/ Gauge g) { return g.levels[0]; }

internal static void Mark⁔(/*this*/ Gauge g, nint n) { g.levels[0] = g.levels[0] * 100 + n; }

} // end ptrembedns_package
