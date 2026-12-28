namespace go;

using fmt = fmt_package;
using doelib = DefinedTypeOverEmbed.doelib_package;
using DefinedTypeOverEmbed;

partial class main_package {

partial struct V {
    internal nint z;
}

partial struct T {
    /*embed*/ public V V;
    internal nint n;
}

internal static void set(this ref T t, nint v) { t.n = v; }

internal static nint get(this T t) { return t.n; }

partial struct U {
    internal nint hits;
}

internal static void bump(this ref U u) { u.hits++; }

partial struct S {
    /*embed*/ public T T;
    /*embed*/ public ж<U> U;
    internal nint own;
}

partial struct D /*S*/;

// Go method set entry for 'D.bump()', which S promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void bump(this D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, S>(ref recvᴛ).U.Value.bump();

// Go method set entry for 'D.get()', which S promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint get(this D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, S>(ref recvᴛ).T.get();

// Go method set entry for 'D.set()', which S promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void set(this ref D recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<D, S>(ref recvᴛ).T.set(v);

internal static @string show(this D d) { return fmt.Sprint("show ", d.n, d.get(), d.hits, d.own); }

internal static void poke(this ref D d) {
    d.T.set(7);
    d.n++;
    d.bump();
    d.hits += 10;
    d.own = 2;
}

partial struct E /*S*/;

// Go method set entry for 'E.bump()', which S promotes from an embedded field; E is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void bump(this E recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<E, S>(ref recvᴛ).U.Value.bump();

// Go method set entry for 'E.get()', which S promotes from an embedded field; E is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint get(this E recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<E, S>(ref recvᴛ).T.get();

// Go method set entry for 'E.set()', which S promotes from an embedded field; E is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void set(this ref E recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<E, S>(ref recvᴛ).T.set(v);

internal static nint hits(this E e) { return e.n * 100; }

partial struct S2 {
    /*embed*/ public DefinedTypeOverEmbed.doelib_package.Inner Inner;
    internal nint k;
}

partial struct D2 /*S2*/;

// Go method set entry for 'D2.Get()', which S2 promotes from an embedded field; D2 is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Get(this D2 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D2, S2>(ref recvᴛ).Inner.Get();

// Go method set entry for 'D2.Set()', which S2 promotes from an embedded field; D2 is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Set(this ref D2 recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<D2, S2>(ref recvᴛ).Inner.Set(v);

partial struct Y /*global::go.DefinedTypeOverEmbed.doelib_package.Outer*/;

// Go method set entry for 'Y.Bump()', which Outer promotes from an embedded field; Y is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Bump(this Y recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Y, doelib.Outer>(ref recvᴛ).Counter.Value.Bump();

// Go method set entry for 'Y.Get()', which Outer promotes from an embedded field; Y is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Get(this Y recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Y, doelib.Outer>(ref recvᴛ).Inner.Get();

// Go method set entry for 'Y.Set()', which Outer promotes from an embedded field; Y is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Set(this ref Y recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<Y, doelib.Outer>(ref recvᴛ).Inner.Set(v);

public static nint Hits(this Y y) { return y.N * 100; }

partial struct X /*global::go.DefinedTypeOverEmbed.doelib_package.Outer*/;

// Go method set entry for 'X.Bump()', which Outer promotes from an embedded field; X is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Bump(this X recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<X, doelib.Outer>(ref recvᴛ).Counter.Value.Bump();

// Go method set entry for 'X.Get()', which Outer promotes from an embedded field; X is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Get(this X recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<X, doelib.Outer>(ref recvᴛ).Inner.Get();

// Go method set entry for 'X.Set()', which Outer promotes from an embedded field; X is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Set(this ref X recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<X, doelib.Outer>(ref recvᴛ).Inner.Set(v);

internal static @string show(this X x) { return fmt.Sprint("xshow ", x.N, x.Get(), x.Hits, x.Own); }

internal static void poke(this ref X x) {
    x.Inner.Set(4);
    x.N++;
    x.Counter.Bump();
    x.Hits += 20;
    x.Own = 3;
}

internal static partial void main() {
    ref var d = ref heap<D>(new D(new S(U: Ꮡ(new U()))), out var Ꮡd);
    Ꮡd.of(D.ᏑT).set(3);
    fmt.Println(d.get());
    fmt.Println(d.n);
    d.bump();
    fmt.Println(d.hits);
    d.hits = 5;
    d.n = 9;
    fmt.Println(d.show());
    d.poke();
    fmt.Println(d.show());
    var p = Ꮡd;
    p.of(D.ᏑT).set(11);
    p.bump();
    var evalᴛ1 = p.get();
    fmt.Println((~p).n, (~p).hits, evalᴛ1);
    var (pn, ph) = (Ꮡd.of(D.Ꮡn), Ꮡd.of(D.Ꮡhits));
    (pn.Value, ph.Value) = (40, 50);
    fmt.Println(d.n, d.hits);

    d.z = 13;
    var pz = Ꮡd.of(D.Ꮡz);
    pz.Value += 1;
    fmt.Println("depth2", d.z, d.T.V.z);

    var e = new E(new S(U: Ꮡ(new U(hits: 4))));
    e.n = 2;
    fmt.Println("shadow", e.hits(), e.n, e.U.hits);

    ref var d2 = ref heap<D2>(new D2(new S2(k: 1)), out var Ꮡd2);
    d2.N = 5;
    Ꮡd2.of(D2.ᏑInner).Set(d2.N + 1);
    var pN = Ꮡd2.of(D2.ᏑN);
    pN.Value *= 3;
    var evalᴛ2 = d2.Inner.Get();
    fmt.Println("foreign", d2.N, evalᴛ2, d2.k);

    var y = new Y(new doelib.Outer(Counter: Ꮡ(new doelib.Counter(Hits: 4))));
    y.N = 2;
    
    var yʗ1 = y;
    var hitsOf = [GoWrapper("Y.Hits-fm")] () => yʗ1.Hits();
    fmt.Println("foreign shadow", y.Hits(), hitsOf(), y.Counter.Hits);

    fmt.Println("identity", Ꮡd.of(D.Ꮡhits) == d.U.Ꮡhits);

    ref var x = ref heap<X>(new X(new doelib.Outer(Counter: Ꮡ(new doelib.Counter()))), out var Ꮡx);
    Ꮡx.of(X.ᏑInner).Set(6);
    fmt.Println(x.Get(), x.N);
    x.Counter.Bump();
    x.Hits = 8;
    fmt.Println(x.show());
    x.poke();
    fmt.Println(x.show());
    var q = Ꮡx;
    q.of(X.ᏑInner).Set(12);
    q.Value.Counter.Bump();
    var evalᴛ3 = q.Get();
    fmt.Println((~q).N, (~q).Hits, evalᴛ3);
    var (qn, qh) = (Ꮡx.of(X.ᏑN), Ꮡx.of(X.ᏑHits));
    (qn.Value, qh.Value) = (60, 70);
    fmt.Println(x.N, x.Hits);
}

} // end main_package
