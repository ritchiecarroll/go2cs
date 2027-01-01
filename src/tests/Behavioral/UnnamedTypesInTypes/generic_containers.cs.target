namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Gᴛ1<T> /*dyn*/ {
    public T ΔV;
}

partial struct G<T> /*map[@string, Gᴛ1<T>]*/;

partial struct GS<T> /*[]map<@string, Gᴛ1<T>>*/;

partial struct GL<T> /*[]Gᴛ1<T>*/;

partial struct GAᴛ1<T> /*dyn*/ {
    public T W;
}

partial struct GA<T> /*[2]GAᴛ1<T>*/;

partial struct GP<T> /*map[@string, ж<Gᴛ1<T>>]*/;

partial struct GC<T> /*chan Gᴛ1<T>*/;

partial struct GKᴛ1<K> /*dyn*/ {
    public K ΔK;
}

partial struct GK<K, V> /*map[GKᴛ1<K>, Gᴛ1<V>]*/;

partial struct GB<T> /*map[@string, Box<GBᴛ1<T>>]*/;

internal static void add<T>(this G<T> g, @string k, T v) { g[k] = new Gᴛ1<T>(v.ΔCopy()); }

internal static void add<A, B>(this GK<A, B> g, A k, B v) {
    k = k.ΔCopy();

    g[new GKᴛ1<A>(k.ΔCopy())] = new Gᴛ1<B>(v.ΔCopy());
}

internal static void fill<T>(T v) {
    v = v.ΔCopy();

    var g = new G<T>(new map<@string, Gᴛ1<T>>{["a"] = new(ΔV: v.ΔCopy())});
    g.add("b", v);
    var x = g["b", builtin.GoZero<Gᴛ1<T>, T>].ΔClone();
    fmt.Println(len(g), (x.ΔV.ΔCopy()).OrTypedNilOf(), g);
    fmt.Println(new GS<T>(new map<@string, Gᴛ1<T>>[]{new map<@string, Gᴛ1<T>>{["q"] = new(v.ΔCopy())}}.slice()), new GL<T>(new Gᴛ1<T>[]{new(v.ΔCopy()), new(ΔV: v.ΔCopy())}.slice()));
    GA<T> a = default;
    a[1].W = v.ΔCopy();
    fmt.Println(a.Clone());
    var p = new GP<T>(new map<@string, ж<Gᴛ1<T>>>{["p"] = Ꮡ(new Gᴛ1<T>(v.ΔCopy()))});
    assign(ref p["p"].Value.ΔV, v);
    fmt.Println(((~p["p"]).ΔV.ΔCopy()).OrTypedNilOf());
    var c = new GC<T>(1);
    c.ᐸꟷ(new Gᴛ1<T>(v.ΔCopy()));
    fmt.Println(ᐸꟷ<Gᴛ1<T>>(c));
    var b = new GB<T>(new map<@string, Box<GBᴛ1<T>>>{["b"] = new(new GBᴛ1<T>(v.ΔCopy()))});
    fmt.Println(b);
}

internal static void containers() {
    fill<nint>(1);
    fill((@string)"s");
    var g = new G<nint>(new map<@string, Gᴛ1<nint>>{["a"] = new(ΔV: 7)});
    fmt.Println(g["a"].ΔV);
    var k = new GK<@string, nint>(new map<GKᴛ1<@string>, Gᴛ1<nint>>{[new("k")] = new(5)});
    k.add((@string)"l", 6);
    foreach (var (a, b) in k) {
        if (a.ΔK == "l"u8) {
            fmt.Println(a, b, b.ΔV);
        }
    }
}

internal partial struct locals_A<T> /*[2]Gᴛ1<T>*/;

internal partial struct locals_S<T> /*[]Gᴛ1<T>*/;

internal partial struct locals_M<T> /*map[@string, slice<Gᴛ1<T>>]*/;

internal partial struct locals_C<T> /*chan Gᴛ1<T>*/;

[GoLocalName("F")] internal delegate embeds_Twoᴛ1<T> locals_F<T>(Gᴛ1<T> _);

internal static partial void locals<T>(T v) {
    v = v.ΔCopy();

    locals_A<T> a = default;
    a[0].ΔV = v.ΔCopy();
    var s = new locals_S<T>(new Gᴛ1<T>[]{new(v.ΔCopy())}.slice());
    s = append(s, new Gᴛ1<T>(v.ΔCopy()));
    var m = new locals_M<T>(new map<@string, slice<Gᴛ1<T>>>{["a"] = [new(v.ΔCopy())]});
    var c = new locals_C<T>(1);
    c.ᐸꟷ(new Gᴛ1<T>(v.ΔCopy()));
    var f = new locals_F<T>([GoFunc("locals[...].func1")] (Gᴛ1<T> x) => new embeds_Twoᴛ1<T>(x.ΔV.ΔCopy()));
    fmt.Println(a.Clone(), s, m, ᐸꟷ<Gᴛ1<T>>(c), f(new Gᴛ1<T>(v.ΔCopy())));
}

internal static void localTypes() {
    locals<nint>(3);
    locals((@string)"l");
}

partial struct GBᴛ1<T> /*dyn*/ {
    public T N;
}

} // end main_package
