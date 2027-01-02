namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct Text {
    public @string T;
    public nint K;
}

public static void Set(this ref Text t, @string s) { t.T = s; }
public static @string Get(this Text t) { return t.T; }

partial struct Pair<T> {
    public T Held;
    /*embed*/ public Text Text;
}
partial struct Two<K, V> {
    public K Key;
    /*embed*/ public ж<Text> Text;
    public V Val;
}
partial struct Shadow<T> {
    public T ΔT;
    /*embed*/ public Text Text;
}
partial struct Over {
    /*embed*/ public Pair<nint> Pair;
}
partial struct Again<T> {
    /*embed*/ public Pair<T> Pair;
}
partial struct Inner<T> {
    public slice<T> ΔT;
}
partial struct Gen<T> {
    /*embed*/ public Inner<T> Inner;
    internal nint x;
}

internal static @string read<T>(this Pair<T> p) { return p.ΔT + "!"u8; }
internal static void write<T>(this ref Pair<T> p, @string s) { p.ΔT = s; }
internal static ж<@string> addr<T>(ж<Pair<T>> p) { return p.of(Pair<T>.ᏑΔT); }
internal static Pair<T> make2<T>(T v) { return new Pair<T>(Held: v.ΔCopy(), Text: new Text(T: "m", K: 1)); }

internal partial struct local_loc<T> /*dyn*/ {
    internal T h;
    /*embed*/ public Text Text;
}

internal static @string local<T>(T v) {
    ref var l = ref heap<local_loc<T>>(new local_loc<T>(v.ΔCopy(), new Text("l", 2)), out var Ꮡl);
    l.ΔT += "z"u8;
    var r = Ꮡl;
    r.ΔT += "w"u8;
    return fmt.Sprint(l.ΔT, l.K, (l.h.ΔCopy()).OrTypedNilOf());
}

internal static partial void parameters() { GoFrame ᒐ = default; try {
    ref var p = ref heap<Pair<nint>>(new Pair<nint>(Held: 1, Text: new Text(T: "t")), out var Ꮡp);
    p.ΔT += "x"u8;
    var q = Ꮡp.of(Pair<nint>.ᏑΔT);
    q.Value += "y"u8;
    var r = Ꮡp;
    r.ΔT += "z"u8;
    var evalᴛ1 = p.read();
    var evalᴛ2 = p.Get();
    fmt.Println(p.ΔT, p.Held, p, r.ΔT, evalᴛ1, evalᴛ2);
    p.write("w");
    Ꮡp.of(Pair<nint>.ᏑText).Set(p.ΔT + "s"u8);
    addr(Ꮡp).Value += "a"u8;
    fmt.Println(p.ΔT, p.Text.T, len(p.ΔT), p.ΔT == "wsa"u8);
    var t = new Two<@string, nint>("k", Ꮡ(new Text(T: "two", K: 7)), 9);
    t.ΔK++;
    t.T = "TWO";
    var k = Ꮡ(t).of(Two<@string, nint>.ᏑΔK);
    k.Value *= 2;
    fmt.Println(t.ΔK, t.T, t.Key, t.Val, t.Text.Value);
    var s = new Shadow<nint>(ΔT: 5, Text: new Text(T: "hid"));
    s.ΔT++;
    fmt.Println(s.ΔT, s.Text.T, s.Get());
    ref var o = ref heap<Over>(new Over(p), out var Ꮡo);
    o.T += "o"u8;
    var op = Ꮡo.of(Over.ᏑT);
    op.Value += "p"u8;
    fmt.Println(o.T, o.K, o.Held);
    ref var a = ref heap<Again<bool>>(new Again<bool>(make2<bool>(true)), out var Ꮡa);
    a.ΔT += "g"u8;
    var ap = Ꮡa;
    ap.ΔT += "h"u8;
    var aq = ap.of(Again<bool>.ᏑΔT);
    aq.Value += "i"u8;
    fmt.Println(a.ΔT, a.Held, a.K);
    var g = new Gen<nint>(new Inner<nint>([1]), 2);
    g.ΔT = append(g.ΔT, (nint)4);
    g.ΔT[0] = 9;
    fmt.Println(g.ΔT, len(g.ΔT), g.Inner.ΔT);
    fmt.Println(local<nint>(3));
    var c = p;
    c.ΔT = "copy";
    fmt.Println(c.ΔT, p.ΔT, c == p);
    fmt.Printf("%+v %v\n"u8, p, s);
    var m = new map<@string, Pair<nint>>{["a"] = p};
    fmt.Println(m["a"].ΔT);
    var xs = slice<Pair<nint>>([p, c]);
    xs[1].ΔT += "el"u8;
    var e = Ꮡ(xs, 1).of(Pair<nint>.ᏑΔT);
    e.Value += "em"u8;
    fmt.Println(xs[1].ΔT, xs[0].ΔT);
    [GoFunc("parameters.func1")] void f() {
        Ꮡp.Value.ΔT += "cl"u8;
    }
    f();
    defer([GoFunc("parameters.func2")] () => {
        fmt.Println(Ꮡp.Value.ΔT);
    }, ref ᒐ);
    p.ΔT += "end"u8;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct Own<T> {
    public T ΔT;
    internal nint n;
}
partial struct Out {
    /*embed*/ public Own<@string> Own;
    internal nint m;
}
partial struct Deep {
    /*embed*/ public Out Out;
}
partial struct Ptr {
    /*embed*/ public ж<Out> Out;
}

internal static void outward() {
    ref var o = ref heap<Out>(new Out(Own: new Own<@string>(ΔT: "a", n: 2), m: 3), out var Ꮡo);
    o.ΔT += "x"u8;
    var p = Ꮡo.of(Out.ᏑΔT);
    p.Value += "y"u8;
    fmt.Println(o, o.ΔT, o.Own.ΔT);
    ref var d = ref heap<Deep>(new Deep(o), out var Ꮡd);
    d.ΔT = "d";
    var q = Ꮡd.of(Deep.ᏑΔT);
    q.Value += "e"u8;
    var r = new Ptr(Ꮡo);
    r.ΔT = "r";
    fmt.Println(d.ΔT, r.ΔT, o.ΔT, len(r.ΔT));
}

partial struct Func {
    internal nint v;
}
partial struct Sym {
    public ж<Func> Func;
    internal nint n;
}
partial struct Node {
    /*embed*/ public Sym2 Sym2;
}
partial struct Sym2 {
    public nint Node;
}
partial struct Outer {
    /*embed*/ public Node Node;
}

internal static void ownName() {
    ref var n = ref heap<Node>(new Node(new Sym2(4)), out var Ꮡn);
    n.ΔNode++;
    var p = Ꮡn.of(Node.ᏑΔNode);
    p.Value++;
    fmt.Println(n.ΔNode, n);
    var o = new Outer(n);
    fmt.Println(o.Node);
    fmt.Println(o.Node.ΔNode);
}

partial struct Def /*Pair<@string>*/;

// Go method set entry for 'Def.Get()', which Pair promotes from an embedded field; Def is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Get(this Def recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Def, Pair<@string>>(ref recvᴛ).Text.Get();

// Go method set entry for 'Def.Set()', which Pair promotes from an embedded field; Def is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Set(this ref Def recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<Def, Pair<@string>>(ref recvᴛ).Text.Set(s);
partial struct DefG<T> /*Pair<T>*/;

// Go method set entry for 'DefG.Get()', which Pair promotes from an embedded field; DefG is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Get<T>(this DefG<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefG<T>, Pair<T>>(ref recvᴛ).Text.Get();

// Go method set entry for 'DefG.Set()', which Pair promotes from an embedded field; DefG is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void Set<T>(this ref DefG<T> recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<DefG<T>, Pair<T>>(ref recvᴛ).Text.Set(s);
partial struct T {
    public nint Q;
}

public static void Inc(this ref T t) { t.Q++; }

partial struct HoldsT {
    /*embed*/ public T T;
}
partial struct Third<T> {
    /*embed*/ public HoldsT HoldsT;
    internal T v;
}

internal static void deeper() {
    ref var d = ref heap<Def>(new Def(new Pair<@string>(Held: "h", Text: new Text(T: "def"))), out var Ꮡd);
    d.ΔT += "1"u8;
    var p = Ꮡd.of(Def.ᏑΔT);
    p.Value += "2"u8;
    ref var g = ref heap<DefG<nint>>(new DefG<nint>(new Pair<nint>(Held: 1, Text: new Text(T: "gen"))), out var Ꮡg);
    g.ΔT += "3"u8;
    var q = Ꮡg.of(DefG<nint>.ᏑΔT);
    q.Value += "4"u8;
    fmt.Println(d.ΔT, g.ΔT, d.K, g.Held);
    ref var t = ref heap<Third<nint>>(new Third<nint>(v: 1), out var Ꮡt);
    t.ΔT.Q = 4;
    Ꮡt.of(Third<nint>.ᏑΔT).Inc();
    var r = Ꮡt.of(Third<nint>.ᏑΔT);
    r.Inc();
    fmt.Println(t.ΔT.Q, t.Q, t.ΔT, t.v);
    ref var x = ref heap<Pair<nint>>(new Pair<nint>(Text: new Text(T: "same")), out var Ꮡx);
    fmt.Println(Ꮡx.of(Pair<nint>.ᏑΔT) == Ꮡx.ᏑText.ᏑT, Ꮡx.of(Pair<nint>.ᏑK) == Ꮡx.ᏑText.ᏑK);
}

partial struct Placed<T> {
    internal nint n;
    public T ΔT;
}
partial struct PlacedOut {
    /*embed*/ public Placed<@string> Placed;
}
partial struct Arr<T> {
    internal @string s;
    public array<T> ΔT = new(3);
}
partial struct ArrOut<T> {
    internal nint n;
    /*embed*/ public Arr<T> Arr;
}

internal static partial void places() {
    ref var o = ref heap<Placed<@string>>(new Placed<@string>(ΔT: "a"), out var Ꮡo);
    fmt.Println((uintptr)Ꮡo.ᏑΔT - (uintptr)Ꮡo, /* unsafe.Offsetof(o.T) */ (uintptr)8);
    ref var u = ref heap<PlacedOut>(new PlacedOut(o), out var Ꮡu);
    fmt.Println(Ꮡu.of(PlacedOut.ᏑΔT) == Ꮡu.ᏑPlaced.ᏑΔT, (uintptr)Ꮡu.of(PlacedOut.ᏑΔT) - (uintptr)Ꮡu);
    fmt.Println(AreEqual(reflect.ValueOf(Ꮡo).Elem().Field(1).Addr().Interface(), ((any)(Ꮡo.ᏑΔT))), reflect.TypeOf(o).Field(1).Name);
    var seen = new map<ж<@string>, nint>{[Ꮡu.of(PlacedOut.ᏑΔT)] = 1};
    fmt.Println(seen[Ꮡu.ᏑPlaced.ᏑΔT]);
    ref var a = ref heap<ArrOut<nint>>(new ArrOut<nint>(Arr: new Arr<nint>(ΔT: array<nint>([1, 2, 3]))), out var Ꮡa);
    var p = Ꮡa.of(ArrOut<nint>.ᏑΔT);
    p.Value[1] = 20;
    var e = Ꮡa.at(ArrOut<nint>.ᏑΔT, 2);
    e.Value = 30;
    fmt.Println(a.ΔT, /* len(p) */ (nint)3, len(a.ΔT[..]), p == Ꮡa.ᏑArr.ᏑΔT);
    var (f, ok) = reflect.TypeOf(a.ΔClone()).FieldByName("T");
    fmt.Println(f.Name, f.Type, f.Index, ok);
}

internal static void main() {
    places();
    parameters();
    outward();
    ownName();
    deeper();
}

} // end main_package
