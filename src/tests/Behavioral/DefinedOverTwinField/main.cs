namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct A {
    public B B;
    public nint Tag;
}

partial struct B {
    [global::go.golib.GoTwinField(typeof(slice<A>), "List")] internal global::go.golib.GoSliceCell ᵂList;
    public slice<A> List { readonly get => global::go.golib.GoTwin.Slice<A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList)); set => global::go.golib.GoTwin.Slice<A>(ref ᵂList) = value; }
    [global::go.golib.GoTwinField(typeof(map<@string, A>), "M")] internal global::go.golib.GoMapCell ᵂM;
    public map<@string, A> M { readonly get => global::go.golib.GoTwin.Map<@string, A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂM)); set => global::go.golib.GoTwin.Map<@string, A>(ref ᵂM) = value; }
    public nint V;
}

partial struct DB /*B*/;

partial struct DD /*DB*/;

public static void Push(this ref DB d, nint tag) { d.List = append(d.List, new A(Tag: tag)); }

public static void Put(this ref DB d, @string key, nint tag) {
    if (d.M == nil) {
        d.M = new map<@string, A>{};
    }
    d.M[key] = new A(Tag: tag);
}

public static nint Sum(this DB d) {
    nint total = d.V;
    foreach (var (_, a) in range(d.List)) {
        total += a.Tag;
    }
    foreach (var (_, a) in d.M) {
        total += a.Tag;
    }
    return total;
}

partial struct S {
    public Nodes Next;
    public nint V;
}

[global::go.golib.GoTwinValue] partial struct Nodes /*[]S*/;

partial struct DS /*S*/;

public static void Grow(this ref DS d, nint v) { d.Next = append(d.Next, new S(V: v)); }

internal static slice<nint> tags(slice<A> list) {
    var @out = new slice<nint>(len(list));
    foreach (var (i, a) in range(list)) {
        @out[i] = a.Tag;
    }
    return @out;
}

internal static @string keys(map<@string, A> m) {
    var ks = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        ks = append(ks, k);
    }
    sort.Strings(ks);
    @string s = "";
    foreach (var (_, k) in range(ks)) {
        s += fmt.Sprintf("%s=%d "u8, k, m[k].Tag);
    }
    return s;
}

internal static slice<nint> vs(Nodes list) {
    var @out = new slice<nint>(len(list));
    foreach (var (i, s) in range<S>(list)) {
        @out[i] = s.V;
    }
    return @out;
}

internal static void main() {
    ref var d = ref heap(new DB(), out var Ꮡd);
    var p = Ꮡd.of(DB.ᏑList);
    p.ValueSlot = append(p.ValueSlot, new A(Tag: 1));
    p.ValueSlot = append(p.ValueSlot, new A(Tag: 2));
    (p.ValueSlot)[0].Tag = 10;
    fmt.Println("addr list:", tags(d.List), len(d.List), tags(p.ValueSlot));

    var pm = Ꮡd.of(DB.ᏑM);
    pm.ValueSlot = new map<@string, A>{["a"] = new(Tag: 3)};
    (pm.ValueSlot)["b"] = new A(Tag: 4);
    fmt.Println("addr map:", keys(d.M), len(pm.ValueSlot));

    var pd = Ꮡd;
    pd.Value.List = append((~pd).List, new A(Tag: 5));
    pd.Push(6);
    pd.Put("c", 7);
    pd.Value.V = 100;
    fmt.Println("methods:", tags(d.List), keys(d.M), d.Sum());

    var pl = pd.of(DB.ᏑList);
    pl.ValueSlot = append(pl.ValueSlot, new A(Tag: 8));
    (pl.ValueSlot)[0].Tag = 15;
    var pmm = pd.of(DB.ᏑM);
    (pmm.ValueSlot)["d"] = new A(Tag: 9);
    var h = @new<DB>();
    var hl = h.of(DB.ᏑList);
    hl.ValueSlot = append(hl.ValueSlot, new A(Tag: 16));
    var hm = h.of(DB.ᏑM);
    hm.ValueSlot = new map<@string, A>{["h"] = new(Tag: 17)};
    fmt.Println("ptr addr:", tags(d.List), keys(d.M), tags((~h).List), keys((~h).M), pl == Ꮡd.of(DB.ᏑList), hl == h.of(DB.ᏑList));

    var pu = Ꮡd;
    pu.List = append(pu.List, new A(Tag: 22));
    pu.List[0].Tag = 23;
    var pul = pu.of(DB.ᏑList);
    pul.ValueSlot = append(pul.ValueSlot, new A(Tag: 24));
    pu.M["u"] = new A(Tag: 25);
    fmt.Println("unsafe:", tags(d.List), keys(d.M), len(pu.List), pul == Ꮡd.of(DB.ᏑList));
    ref var bb = ref heap<B>(new B(List: [new(Tag: 1)], M: new map<@string, A>{}), out var Ꮡbb);
    var pb = Ꮡbb.Reinterpret<B, DB>();
    pb.List = append(pb.List, new A(Tag: 2));
    var pbl = pb.of(DB.ᏑList);
    (pbl.ValueSlot)[0].Tag = 3;
    var pbm = pb.of(DB.ᏑM);
    (pbm.ValueSlot)["b"] = new A(Tag: 4);
    fmt.Println("unsafe over B:", tags(bb.List), keys(bb.M), pbl == Ꮡbb.ᏑList);

    ref var dd = ref heap(new DD(), out var Ꮡdd);
    var dl = Ꮡdd.of(DD.ᏑList);
    dl.ValueSlot = append(dl.ValueSlot, new A(Tag: 18));
    dd.M = new map<@string, A>{["dd"] = new(Tag: 19)};
    (~(Ꮡdd)).List[0].Tag = 20;
    var pdd = Ꮡdd;
    var pdl = pdd.of(DD.ᏑList);
    pdl.ValueSlot = append(pdl.ValueSlot, new A(Tag: 21));
    fmt.Println("chain:", tags(dd.List), keys(dd.M), tags(((DB)dd).List), reflect.TypeOf(dd),
        reflect.DeepEqual(dd, new DD(new B(List: [new(Tag: 20), new(Tag: 21)], M: new map<@string, A>{["dd"] = new(Tag: 19)}))));

    d.List[1].B.List = append(d.List[1].B.List, new A(Tag: 42));
    var q = Ꮡ(d.List, 1).ᏑB.ᏑList;
    (q.ValueSlot)[0].Tag = 43;
    fmt.Println("nested:", tags(d.List[1].B.List));

    var b = (B)d;
    b.List[0].Tag = 11;
    var bm = b.M;
    bm["a"] = new A(Tag: 33);
    fmt.Println("convert:", tags(d.List), keys(d.M), b.V);
    var back = (DB)b;
    back.List = append(back.List[..1], new A(Tag: 12));
    fmt.Println("back:", tags(back.List), tags(d.List));

    var c = d;
    c.List = appendꓸꓸꓸ(slice<A>(default), d.List);
    c.List[0].Tag = 99;
    fmt.Println("copy:", tags(c.List), tags(d.List));

    var rv = reflect.ValueOf(Ꮡd).Elem();
    fmt.Println("reflect type:", rv.Type(), rv.Kind(), rv.NumField(), rv.Type().Field(0).Name, rv.Type().Field(0).Type);
    var lf = rv.Field(0);
    var lp = lf.Addr().Interface()._<ж<slice<A>>>();
    lp.ValueSlot = append(lp.ValueSlot, new A(Tag: 13));
    fmt.Println("reflect addr:", tags(d.List), lf.Len());
    lf.Set(reflect.Append(lf, reflect.ValueOf(new A(Tag: 14))));
    lf.Index(0).Field(1).SetInt(20);
    fmt.Println("reflect set:", tags(d.List), lf.Len());
    var mf = rv.FieldByName("M");
    mf.SetMapIndex(reflect.ValueOf("z"), reflect.ValueOf(new A(Tag: 26)));
    fmt.Println("reflect map:", keys(d.M), mf.Len());
    rv.Field(1).Set(reflect.ValueOf(new map<@string, A>{["only"] = new(Tag: 1)}));
    fmt.Println("reflect map set:", keys(d.M));
    fmt.Println("reflect read:", rv.Field(0).Index(1).Field(1).Int(), rv.Field(2).Int());

    var x = new DB(new B(List: [new(Tag: 1), new(Tag: 2)], M: new map<@string, A>{["k"] = new(Tag: 3)}, V: 4));
    var y = new DB(new B(List: [new(Tag: 1), new(Tag: 2)], M: new map<@string, A>{["k"] = new(Tag: 3)}, V: 4));
    fmt.Println("deepequal same:", reflect.DeepEqual(x, y));
    y.List[1].Tag = 9;
    fmt.Println("deepequal list differs:", reflect.DeepEqual(x, y));
    y.List[1].Tag = 2;
    y.M["k"] = new A(Tag: 8);
    fmt.Println("deepequal map differs:", reflect.DeepEqual(x, y));
    DB nilD = default;
    fmt.Println("deepequal nil vs empty:", reflect.DeepEqual(nilD, new DB(new B(List: []))), reflect.DeepEqual(nilD, new DB(new B())));

    fmt.Printf("%v\n"u8, x);
    fmt.Printf("%+v\n"u8, new DB(new B(List: [new(Tag: 1)], V: 2)));

    ref var s = ref heap(new DS(), out var Ꮡs);
    var sp = Ꮡs.of(DS.ᏑNext);
    sp.ValueSlot = append(sp.ValueSlot, new S(V: 1));
    s.Grow(2);
    (sp.ValueSlot)[0].V = 5;
    s.Next[1].Next = append(s.Next[1].Next, new S(V: 7));
    fmt.Println("ds:", vs(s.Next), vs(s.Next[1].Next), len(sp.ValueSlot));
    var ss = (S)s;
    ss.Next[0].V = 6;
    fmt.Println("ds convert:", vs(s.Next));
    var srv = reflect.ValueOf(Ꮡs).Elem().Field(0);
    srv.Set(reflect.Append(srv, reflect.ValueOf(new S(V: 8))));
    var np = srv.Addr().Interface()._<ж<Nodes>>();
    np.ValueSlot = append(np.ValueSlot, new S(V: 9));
    fmt.Println("ds reflect:", vs(s.Next), srv.Type(), srv.Len());
    var t1 = new DS(new S(Next: new Nodes(new S[]{new(V: 1), new(V: 2)}.slice())));
    var t2 = new DS(new S(Next: new Nodes(new S[]{new(V: 1), new(V: 3)}.slice())));
    fmt.Println("ds deepequal:", reflect.DeepEqual(t1, t1), reflect.DeepEqual(t1, t2));
    fmt.Printf("%v %+v\n"u8, t1, t2);
}

} // end main_package
