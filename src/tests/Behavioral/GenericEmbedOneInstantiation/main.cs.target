namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = GenericEmbedOneInstantiation.lib_package;
using GenericEmbedOneInstantiation;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct a<V> {
    internal V v;
}

internal static V get<V>(this ref a<V> r) { return r.v.ΔCopy(); }
internal static void set<V>(this ref a<V> r, V v) { global::go.golib.GoValueAssign.CopyInto(ref r.v, v); }
internal static V val<V>(this a<V> r) { return r.v.ΔCopy(); }

internal static (V, error) two<V>(this a<V> r, V v) {
    v = v.ΔCopy();

    return (v, errors.New("e"));
}

internal static slice<V> many<V>(this a<V> r, params variadic<V> vʗp) {
    var v = vʗp.slice();

    return append(v, r.v.ΔCopy());
}

internal static partial V fn<V>(this a<V> r, Func<V, V> f) { return f(r.v); }

partial struct b<K, V> {
    /*embed*/ internal a<V> a;
    internal K k;
}
partial struct pb<V> {
    /*embed*/ internal ж<a<V>> a;
}
partial struct deep<V> {
    internal nint n;
    /*embed*/ internal b<@string, slice<V>> b;
}
partial struct own<V> {
    /*embed*/ internal a<V> a;
    internal V w;
}

internal static V val<V>(this own<V> o) { return o.w.ΔCopy(); }

partial struct fo<V> {
    /*embed*/ public GenericEmbedOneInstantiation.lib_package.Box<V> Box;
    internal nint z;
}
partial struct foo<V> {
    /*embed*/ public ж<GenericEmbedOneInstantiation.lib_package.Outer<V>> Outer;
}

partial interface src<V> {
    V get();
}
partial struct emb<V> {
    /*embed*/ internal src<V> src;
    internal V k;
}

// Go method set entry for the promoted 'src.get()' - provided ONLY by the embedded
// interface field in *emb's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static V get<V>(this emb<V> recvᴛ) => recvᴛ.src.get();

partial interface vals {
    nint val();
    (nint, error) two(nint _);
    slice<nint> many(params ꓸꓸꓸnint ʗp);
    nint fn(Func<nint, nint> _);
}
partial interface ptrs :
    vals
{
    nint get();
    void set(nint _);
}
partial interface strs {
    @string val();
    void set(@string _);
}
partial interface ints {
    slice<nint> val();
}
partial interface libv {
    nint Val();
    slice<nint> Many(params ꓸꓸꓸnint ʗp);
    map<@string, nint> Map();
}
partial interface libp :
    libv
{
    nint Get();
    void Set(nint _);
}
partial interface gen<V> {
    V val();
}
partial interface getInt {
    nint get();
}

internal static void vv(@string n, vals i) {
    var (x, e) = i.two(5);
    fmt.Println(n, i.val(), x, e, i.many(1, 2), i.many(), i.fn([GoFunc("vv.func1")] (nint k) => k * 10));
}
internal static partial void pp(@string n, ptrs i) {
    i.set(i.get() + 1);
    vv(n, i);
}
internal static partial void lv(@string n, libv i) { fmt.Println(n, i.Val(), i.Many(4, 5), i.Map()); }

internal static partial void lp(@string n, libp i) {
    i.Set(i.Get() + 1);
    lv(n, i);
}

internal static partial void gv<V>(@string n, gen<V> g) { fmt.Println(n, (g.val()).OrTypedNilOf()); }

internal partial interface main_an /*dyn*/ {
    nint val();
}

internal static void main() {
    ref var x = ref heap<b<@string, nint>>(new b<@string, nint>(new a<nint>(1), "k"), out var Ꮡx);
    vv("value", new bᴠvals(x));
    pp("pointer", new bжptrs(Ꮡx));
    pp("again", new bжptrs(Ꮡx));
    ref var y = ref heap<b<nint, @string>>(new b<nint, @string>(new a<@string>("s"), 4), out var Ꮡy);
    strs s = new bжstrs(Ꮡy);
    s.set("t");
    fmt.Println(s.val(), y.v);
    ref var pe = ref heap<pb<nint>>(new pb<nint>(Ꮡ(new a<nint>(7))), out var Ꮡpe);
    pp("pointer embed value", new pbᴠptrs(pe));
    pp("pointer embed pointer", new pbжptrs(Ꮡpe));
    fmt.Println(pe.v);
    ints @is = new deepᴠints(new deep<nint>(1, new b<@string, slice<nint>>(new a<slice<nint>>([8]), "q")));
    fmt.Println(@is.val());
    var d = Ꮡ(new deep<nint>());
    d.v = [1, 2];
    @is = new deepжints(d);
    fmt.Println(@is.val());
    ref var o = ref heap<own<nint>>(new own<nint>(new a<nint>(1), 2), out var Ꮡo);
    vv("own", new ownᴠvals(o));
    pp("own pointer", new ownжptrs(Ꮡo));
    ref var f = ref heap<fo<nint>>(new fo<nint>(new lib.Box<nint>(ΔV: 3), 1), out var Ꮡf);
    lv("lib", new foᴠlibv(f));
    lp("lib pointer", new foжlibp(Ꮡf));
    ref var fp = ref heap<foo<nint>>(new foo<nint>(Ꮡ(new lib.Outer<nint>(Box: new lib.Box<nint>(ΔV: 6)))), out var Ꮡfp);
    lp("lib outer", new fooᴠlibp(fp));
    lp("lib outer pointer", new fooжlibp(Ꮡfp));
    getInt g = new embᴠgetInt(new emb<nint>(new aжsrc<nint>(Ꮡ(new a<nint>(11))), 1));
    fmt.Println(g.get());
    g = new embжgetInt(Ꮡ(new emb<nint>(new aжsrc<nint>(Ꮡ(new a<nint>(12))), 1)));
    fmt.Println(g.get());
    gv<nint>("gen", x);
    gv<nint>("gen", new bжgen<@string, nint>(Ꮡx));
    gv<@string>("gen", y);
    gv<slice<nint>>("gen", new deepжgen<nint>(d));
    main_an an = new bᴠmain_an(x);
    fmt.Println(an.val());
    an = new ownжmain_an(Ꮡo);
    fmt.Println(an.val());
    foreach (var (_, e) in range(slice<any>([x, Ꮡx, y, Ꮡy, pe, o, Ꮡo, f, d.OrTypedNil(), fp]))) {
        var (_, v) = e._<vals>(ᐧ);
        var (_, p) = e._<ptrs>(ᐧ);
        var (_, st) = e._<strs>(ᐧ);
        var (_, l) = e._<libp>(ᐧ);
        var (_, i) = e._<ints>(ᐧ);
        var (_, gi) = e._<gen<nint>>(ᐧ);
        fmt.Printf("%T %v %v %v %v %v %v\n"u8, e, v, p, st, l, i, gi);
    }
    vals i1 = new bᴠvals(x), i2 = new bᴠvals(x);
    fmt.Println(i1._<vals, b<@string, nint>>().k, fmt.Sprintf("%T"u8, i2));
    spawned();
}

} // end main_package
