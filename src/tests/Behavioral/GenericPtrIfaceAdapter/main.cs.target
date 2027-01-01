namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Node {
    public nint Kind;
    public nint Pos;
}

partial interface Source<T> {
    (T, bool) Next();
    void Reset();
}

partial struct sliceSource<T> {
    internal slice<T> s;
    internal nint i;
}

internal static (T, bool) Next<T>(this ref sliceSource<T> s) {
    T zero = builtin.GoZero<T>();
    if (s.i >= len(s.s)) {
        return (zero, false);
    }
    var v = s.s[s.i].ΔCopy();
    s.i++;
    return (v, true);
}

internal static void Reset<T>(this ref sliceSource<T> s) { s.i = 0; }

partial struct ringSource<T> {
    internal slice<T> s;
    internal nint i;
}

internal static (T, bool) Next<T>(this ref ringSource<T> r) {
    T zero = builtin.GoZero<T>();
    if (r.i >= len(r.s)) {
        return (zero, false);
    }
    var v = r.s[r.i].ΔCopy();
    r.i++;
    return (v, true);
}

internal static void Reset<T>(this ref ringSource<T> r) { r.i = 0; }

partial struct nodeOnce {
    internal ж<Node> n;
    internal bool done;
}

internal static (ж<Node>, bool) Next(this ref nodeOnce o) {
    if (o.done) {
        return (default, false);
    }
    o.done = true;
    return (o.n, true);
}

internal static void Reset(this ref nodeOnce o) { o.done = false; }

partial struct chunker<T> {
    internal slice<T> s;
    internal nint size;
    internal nint i;
}

internal static (slice<T>, bool) Next<T>(this ref chunker<T> c) {
    if (c.i >= len(c.s)) {
        return (default, false);
    }
    nint end = min(c.i + c.size, len(c.s));
    var v = c.s.slice(c.i, end);
    c.i = end;
    return (v, true);
}

internal static void Reset<T>(this ref chunker<T> c) { c.i = 0; }

partial struct gxa<T> {
    /*embed*/ public Source<T> Source;
}

// Go method set entry for the promoted 'Source.Next()' - provided ONLY by the embedded
// interface field in *gxa's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static (T, bool) Next<T>(this gxa<T> recvᴛ) => recvᴛ.Source.Next();

internal static void Reset<T>(this ref gxa<T> g) { fmt.Println("gxa reset"); }

partial struct gxb<T> {
    /*embed*/ public Source<T> Source;
}

// Go method set entry for the promoted 'Source.Reset()' - provided ONLY by the embedded
// interface field in *gxb's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static void Reset<T>(this gxb<T> recvᴛ) => recvᴛ.Source.Reset();

internal static partial (T, bool) Next<T>(this ref gxb<T> g) {
    var (v, ok) = g.Source.Next();
    return (v, ok);
}

partial struct pair<K, V> {
    internal K k;
    internal slice<V> v;
    internal nint i;
}

internal static (V, bool) Next<K, V>(this ref pair<K, V> p) {
    V zero = builtin.GoZero<V>();
    if (p.i >= len(p.v)) {
        return (zero, false);
    }
    var x = p.v[p.i].ΔCopy();
    p.i++;
    return (x, true);
}

internal static void Reset<K, V>(this ref pair<K, V> p) { p.i = 0; }

internal static partial void drain<T>(@string name, Source<T> src) {
    src.Reset();
    nint n = 0;
    for (;;) {
        var (v, ok) = src.Next();
        if (!ok) {
            break;
        }
        fmt.Printf("%s %d: %v\n"u8, name, n, (v).OrTypedNilOf());
        n++;
    }
}

internal static partial void main() {
    var nodes = slice<ж<Node>>([Ꮡ(new Node(Kind: 1, Pos: 10)), Ꮡ(new Node(Kind: 2, Pos: 20))]);

    Source<ж<Node>> a = new sliceSourceжSource<ж<Node>>(Ꮡ(new sliceSource<ж<Node>>(s: nodes)));
    Source<nint> b = new sliceSourceжSource<nint>(Ꮡ(new sliceSource<nint>(s: [7, 8, 9])));
    Source<@string> c = new ringSourceжSource<@string>(Ꮡ(new ringSource<@string>(s: ["x", "y"])));
    Source<ж<Node>> d = new nodeOnceжSource(Ꮡ(new nodeOnce(n: nodes[1])));
    Source<slice<nint>> e = new chunkerжSource<nint>(Ꮡ(new chunker<nint>(s: [1, 2, 3, 4, 5], size: 2)));

    drain("nodes", a);
    drain("ints", b);
    drain("ring", c);
    drain("once", d);
    drain("chunks", e);

    drain("gxa", (Source<nint>)new gxaжSource<nint>(Ꮡ(new gxa<nint>(Source: new sliceSourceжSource<nint>(Ꮡ(new sliceSource<nint>(s: [4, 5])))))));
    drain("gxb", (Source<@string>)new gxbжSource<@string>(Ꮡ(new gxb<@string>(Source: new ringSourceжSource<@string>(Ꮡ(new ringSource<@string>(s: ["p"])))))));

    drain("pair int", ((Source<nint>)new pairжSource<nint, nint>(Ꮡ(new pair<nint, nint>(k: 1, v: [3, 4])))));
    drain("pair string", ((Source<@string>)new pairжSource<nint, @string>(Ꮡ(new pair<nint, @string>(k: 2, v: ["y"])))));

    drain("again", a);
    var (ᴛ1, ᴛ2) = a.Next();
    fmt.Println(ᴛ1.OrTypedNil(), ᴛ2);
}

} // end main_package
