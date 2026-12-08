namespace go;

using fmt = fmt_package;
using sort = sort_package;

partial class main_package {

partial struct A {
    public B B;
    public nint Tag;
}

partial struct B {
    [global::go.golib.GoTwinField(typeof(map<@string, A>), "M")] internal global::go.golib.GoMapCell ᵂM;
    public map<@string, A> M { readonly get => global::go.golib.GoTwin.Map<@string, A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂM)); set => global::go.golib.GoTwin.Map<@string, A>(ref ᵂM) = value; }
    [global::go.golib.GoTwinField(typeof(map<channel<A>, nint>), "N")] internal global::go.golib.GoMapCell ᵂN;
    public map<channel<A>, nint> N { readonly get => global::go.golib.GoTwin.Map<channel<A>, nint>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂN)); set => global::go.golib.GoTwin.Map<channel<A>, nint>(ref ᵂN) = value; }
    [global::go.golib.GoTwinField(typeof(slice<A>), "L")] internal global::go.golib.GoSliceCell ᵂL;
    public slice<A> L { readonly get => global::go.golib.GoTwin.Slice<A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂL)); set => global::go.golib.GoTwin.Slice<A>(ref ᵂL) = value; }
}

internal static channel<A> k = new channel<A>(0);

partial struct H {
    public B B;
}

partial struct E {
    /*embed*/ public B B;
}

partial struct DB /*B*/;

internal static B newB() { return new B(M: new map<@string, A>{}, N: new map<channel<A>, nint>{[k] = 10}); }

internal static B gb = newB();

internal static void valueRecv(this B b) {
    b.N[k]++;
    b.M["v"] = new A(Tag: 1);
}

internal static void pointerRecv(this ref B b) {
    b.N[k] += 2;
    b.M["p"] = new A(Tag: 2);
}

internal static void ptrParam(ref B p) {
    p.M["q"] = new A(Tag: 15);
    p.N[k] += 2;
}

internal static void ptrRepointed(ж<B> p) {
    var q = p;
    var qʗ1 = q;
    [GoFunc("ptrRepointed.func1")] void f() {
        p = qʗ1;
    }
    p.DerefOrNull().M["r"] = new A(Tag: 16);
    f();
}

internal static void ptrCaptured(ж<B> p) {
    [GoFunc("ptrCaptured.func1")] void f() {
        p.Value.M["s"] = new A(Tag: 17);
        p.Value.N[k]++;
    }
    f();
}

internal static ж<B> /*p*/ ptrResult(ж<B> src) {
    ж<B> p = default;

    p = src;
    p.M["t"] = new A(Tag: 18);
    return p;
}

internal static void ptrAddressed(ж<B> pʗp) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    var pp = Ꮡp;
    (pp.ValueSlot).M["u"] = new A(Tag: 19);
    p.N[k]--;
}

internal static void show(@string label, B b) {
    var keys = new slice<@string>(0, len(b.M));
    foreach (var (kΔ1, _) in b.M) {
        keys = append(keys, kΔ1);
    }
    sort.Strings(keys);
    fmt.Println(label, keys, b.N[k]);
}

internal static void main() {
    ref var b = ref heap<B>(newB(), out var Ꮡb);
    b.M["a"] = new A(Tag: 1);
    b.N[k] += 5;
    b.N[k]++;
    b.N[k] -= 2;
    b.N[k]--;
    b.N[k] *= 3;
    show("local:", b);

    var p = Ꮡb;
    p.M["b"] = new A(Tag: 2);
    p.N[k] += 1;
    p.N[k]++;
    (p.Value).M["c"] = new A(Tag: 3);
    (p.Value).N[k]--;
    show("pointer:", b);

    ref var h = ref heap(new H(), out var Ꮡh);
    h.B = newB();
    h.B.M["d"] = new A(Tag: 4);
    h.B.N[k] += 7;
    h.B.N[k]++;
    var ph = Ꮡh;
    ph.B.M["e"] = new A(Tag: 5);
    ph.B.N[k]--;
    show("nested:", h.B);

    var list = slice<B>([newB(), newB()]);
    foreach (var (_, eΔ1) in range(list)) {
        eΔ1.M["f"] = new A(Tag: 6);
        eΔ1.N[k] += 1;
        eΔ1.N[k]++;
    }
    show("range:", list[1]);
    fmt.Println("range read back:", list[0].M["f"].Tag, list[1].M["f"].Tag, list[0].N[k], list[1].N[k]);

    newB().M["g"] = new A(Tag: 7);
    newB().N[k]++;
    [GoFunc("main.func1")] B get() => gb;
    get().M["g"] = new A(Tag: 7);
    get().N[k] += 4;
    get().N[k]++;
    show("result:", gb);

    array<B> arr = new(2);
    arr[0] = newB();
    arr[0].M["h"] = new A(Tag: 8);
    arr[0].N[k] += 2;
    arr[0].N[k]++;
    show("array:", arr[0]);
    list[0].M["i"] = new A(Tag: 9);
    list[0].N[k]--;
    show("slice:", list[0]);

    var r = newB();
    r.valueRecv();
    r.pointerRecv();
    show("recv:", r);

    gb.M["j"] = new A(Tag: 10);
    gb.N[k]--;
    show("global:", gb);
    var byName = new map<@string, ж<B>>{["x"] = Ꮡb};
    byName["x"].M["k"] = new A(Tag: 11);
    byName["x"].N[k]++;
    show("map of ptr:", b);

    E e = new(nil);
    e.B = newB();
    e.M["l"] = new A(Tag: 12);
    e.N[k]++;
    show("promoted:", e.B);
    ref var d = ref heap<DB>((DB)newB(), out var Ꮡd);
    d.M["m"] = new A(Tag: 13);
    d.N[k] += 3;
    var pd = Ꮡd;
    pd.Value.M["n"] = new A(Tag: 14);
    pd.Value.N[k]--;
    show("defined:", (B)d);

    ref var pb = ref heap<B>(newB(), out var Ꮡpb);
    ptrParam(ref pb);
    ptrRepointed(Ꮡpb);
    ptrCaptured(Ꮡpb);
    ptrResult(Ꮡpb);
    ptrAddressed(Ꮡpb);
    func([GoFunc("main.func2")] (ж<B> q) => {
        q.M["v"] = new A(Tag: 20);
        q.N[k] += 3;
    })(Ꮡpb);
    [GoFunc("main.func3")] ж<B> getp() => Ꮡpb;
    getp().M["w"] = new A(Tag: 21);
    show("params:", pb);
}

} // end main_package
