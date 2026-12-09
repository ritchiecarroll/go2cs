namespace go;

using fmt = fmt_package;
using doelib = DefinedTypeOverEmbed.doelib_package;
using DefinedTypeOverEmbed;

partial class main_package {

partial struct T {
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
internal static void bump(this D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, S>(ref recvᴛ).U.Value.bump();

// Go method set entry for 'D.get()', which S promotes from an embedded field; D is defined over it.
internal static nint get(this D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, S>(ref recvᴛ).T.get();

// Go method set entry for 'D.set()', which S promotes from an embedded field; D is defined over it.
internal static void set(this ref D recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<D, S>(ref recvᴛ).T.set(v);

internal static @string show(this D d) { return fmt.Sprint("show ", d.n, d.get(), d.hits, d.own); }

internal static void poke(this ref D d) {
    d.T.set(7);
    d.n++;
    d.bump();
    d.hits += 10;
    d.own = 2;
}

partial struct X /*global::go.DefinedTypeOverEmbed.doelib_package.Outer*/;

// Go method set entry for 'X.Bump()', which Outer promotes from an embedded field; X is defined over it.
public static void Bump(this X recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<X, doelib.Outer>(ref recvᴛ).Counter.Value.Bump();

// Go method set entry for 'X.Get()', which Outer promotes from an embedded field; X is defined over it.
public static nint Get(this X recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<X, doelib.Outer>(ref recvᴛ).Inner.Get();

// Go method set entry for 'X.Set()', which Outer promotes from an embedded field; X is defined over it.
public static void Set(this ref X recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<X, doelib.Outer>(ref recvᴛ).Inner.Set(v);

internal static @string show(this X x) { return fmt.Sprint("xshow ", x.N, x.Get(), x.Hits, x.Own); }

internal static void poke(this ref X x) {
    x.Inner.Set(4);
    x.N++;
    x.Counter.Value.Bump();
    x.Hits += 20;
    x.Own = 3;
}

internal static void main() {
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

    ref var x = ref heap<X>(new X(new doelib.Outer(Counter: Ꮡ(new doelib.Counter()))), out var Ꮡx);
    Ꮡx.of(X.ᏑInner).Set(6);
    fmt.Println(x.Get(), x.N);
    x.Counter.Value.Bump();
    x.Hits = 8;
    fmt.Println(x.show());
    x.poke();
    fmt.Println(x.show());
    var q = Ꮡx;
    q.of(X.ᏑInner).Set(12);
    q.Value.Counter.Value.Bump();
    var evalᴛ2 = q.Get();
    fmt.Println((~q).N, (~q).Hits, evalᴛ2);
    var (qn, qh) = (Ꮡx.of(X.ᏑN), Ꮡx.of(X.ᏑHits));
    (qn.Value, qh.Value) = (60, 70);
    fmt.Println(x.N, x.Hits);
}

} // end main_package
