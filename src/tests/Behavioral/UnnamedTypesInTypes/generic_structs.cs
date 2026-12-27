namespace go;

using fmt = fmt_package;

partial class main_package {


partial struct H_b<T> /*dyn*/ {
    public T Px, Py;
}

partial struct H_c<T> /*dyn*/ {
    public slice<T> Z;
}

partial struct H_d<T> /*dyn*/ {
    public T E;
}

partial struct H<T> {
    internal map<GKᴛ1<T>, Gᴛ1<T>> m;
    internal Box<H_b<T>> b;
    internal slice<Box<H_c<T>>> c;
    internal map<H_dᴛ1, H_d<T>> d;
    internal Box<H_e> e;
}

internal static void put<T>(this ref H<T> g, T k, T v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    if (g.m == nil) {
        g.m = new map<GKᴛ1<T>, Gᴛ1<T>>{};
    }
    g.m[new GKᴛ1<T>(k.ΔCopy())] = new Gᴛ1<T>(v.ΔCopy());
    g.c = append(g.c, new Box<H_c<T>>(new H_c<T>([k.ΔCopy(), v.ΔCopy()])));
    assign(ref g.b.V.Py, v);
}

internal partial struct use_x<T> /*dyn*/ {
    public T Vb;
}

internal partial struct use_type<T> /*dyn*/ {
    public T Ka;
}

internal partial struct use_y<T> /*dyn*/ {
    internal map<embeds__ᴛ1<T>, Box<embeds__<T>>> p;
}

internal static void use<T>(T v) {
    v = v.ΔCopy();

    var g = new H<T>(m: new map<GKᴛ1<T>, Gᴛ1<T>>{[new(v.ΔCopy())] = new(v.ΔCopy())}, b: golib.GoTypeArgZero.Of<Box<H_b<T>>>());
    g.put(v, v);
    fmt.Println(g.ΔClone());
    var b = new Box<GAᴛ1<T>>(new GAᴛ1<T>(v.ΔCopy()));
    fmt.Println((b.V.W.ΔCopy()).OrTypedNilOf());
    var x = new map<use_type<T>, use_x<T>>{[new(v.ΔCopy())] = new(v.ΔCopy())};
    fmt.Println(x);
    use_y<T> y = default;
    fmt.Println(y);
}

internal static map<GKᴛ1<K>, Gᴛ1<V>> pair<K, V>(K k, V v) {
    return new map<GKᴛ1<K>, Gᴛ1<V>>{[new(k.ΔCopy())] = new(v.ΔCopy())};
}

internal static void structs() {
    use<nint>(1);
    use((@string)"s");
    fmt.Println(pair<nint, @string>(1, (@string)"a"));
}

internal partial struct same_m<T> /*dyn*/ {
    public T Vb;
}

internal partial struct same_type<T> /*dyn*/ {
    public T Ka;
}

internal static bool same<T>(T v) {
    v = v.ΔCopy();

    var m = new map<same_type<T>, same_m<T>>{};
    var k = new same_type<T>(v.ΔCopy());
    m[k] = new same_m<T>(v.ΔCopy());
    return len(m) == 1 && AreEqual(m[k, builtin.GoZero<same_m<T>, T>].Vb, v);
}

internal static void structFields() {
    fmt.Println(same((@string)"q"), same<nint>(2));
    var g = new H<nint>();
    g.c = default;
    g.e.V.F = 3;
    fmt.Println(g);
}

partial struct embeds_Two<T> /*dyn*/ {
    public T L;
}

partial struct embeds_Twoᴛ1<T> /*dyn*/ {
    public T R;
}


partial struct embeds__<T> /*dyn*/ {
    public T Q;
}

partial struct embeds__ᴛ1<T> /*dyn*/ {
    public T P;
}

partial struct embeds<T> {
    /*embed*/ public ж<Two<embeds_Two<T>, embeds_Twoᴛ1<T>>> Two;
    internal map<embeds_Two<T>, embeds_Twoᴛ1<T>> n, m;
    internal map<embeds__ᴛ1<T>, embeds__<T>> _;
    /*embed*/ public Box<GAᴛ1<T>> Box;
}

internal static void set<T>(this ref embeds<T> e, T k, T v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    e.n = new map<embeds_Two<T>, embeds_Twoᴛ1<T>>{[new(k.ΔCopy())] = new(v.ΔCopy())};
    e.m = e.n;
    e.Two = Ꮡ(new Two<embeds_Two<T>, embeds_Twoᴛ1<T>>(new embeds_Two<T>(k.ΔCopy()), new embeds_Twoᴛ1<T>(v.ΔCopy())));
    assign(ref e.Box.V.W, v);
}

internal static void embedded() {
    embeds<@string> e = new(nil);
    e.set((@string)"a", (@string)"b");
    fmt.Println(e.n, e.m, e.Two.Value, e.Box);
}

partial struct H_dᴛ1 /*dyn*/ {
    public nint D;
}

partial struct H_e /*dyn*/ {
    public nint F;
}

} // end main_package
