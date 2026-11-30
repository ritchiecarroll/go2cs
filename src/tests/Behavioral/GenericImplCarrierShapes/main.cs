namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Stack<T> {
    internal slice<T> items;
}

public static void Push<T>(this ref Stack<T> s, T v) { s.items = append(s.items, v); }

public static nint Len<T>(this ref Stack<T> s) { return len(s.items); }

partial interface Getter<T> {
    T Get();
}

partial struct box<T> {
    internal T v;
}

internal static T Get<T>(this box<T> b) { return b.v; }

partial struct Wrapper<T> {
    /*embed*/ public Getter<T> Getter;
}

partial struct Pair<K, V> {
    /*embed*/ public Getter<V> Getter;
    internal K key;
}

partial struct Ptr<T> {
    /*embed*/ public Getter<T> Getter;
    internal nint n;
}

public static T Get<T>(this ref Ptr<T> p) {
    p.n++;
    return p.Getter.Get();
}

partial interface pusher {
    void Push(nint _);
}

internal partial interface main_p /*dyn*/ {
    void Push(nint _Δp0);
}

internal partial interface main_g /*dyn*/ {
    @string Get();
}

internal static void main() {
    main_p p = new Stackжmain_p<nint>(Ꮡ(new Stack<nint>()));
    p.Push(3);
    p.Push(4);
    fmt.Println("anon ptr:", p._<ж<Stack<nint>>>().Len());

    main_g g = new box<@string>("seven");
    fmt.Println("anon value:", g.Get());

    pusher n = new Stackжpusher(Ꮡ(new Stack<nint>()));
    n.Push(1);
    fmt.Println("named ptr:", n._<pusher, ж<Stack<nint>>>().Len());

    Getter<nint> w = new Wrapper<nint>(new box<nint>(7));
    fmt.Println("embed value:", w.Get());

    var w2 = new Wrapper<@string>(new box<@string>("direct"));
    fmt.Println("embed direct:", w2.Getter.Get());

    Getter<float64> q = new Pair<@string, float64>(new box<float64>(2.5D), "k");
    fmt.Println("embed pair:", q.Get());

    var (_, isWrapper) = w._<Wrapper<nint>>(ᐧ);
    fmt.Println("assert:", isWrapper);

    var pp = Ꮡ(new Ptr<nint>(Getter: new box<nint>(9)));
    Getter<nint> pg = new PtrжGetter<nint>(pp);
    fmt.Println("embed ptr:", pg.Get(), pp.n);
}

} // end main_package
