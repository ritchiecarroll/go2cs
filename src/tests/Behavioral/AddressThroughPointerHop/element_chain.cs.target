namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct chainBase_s /*dyn*/ {
    internal nint x;
}

partial struct chainBase {
    internal nint n;
    internal array<nint> a = new(2);
    internal chainBase_s s;
    internal chainOther o;
}

partial struct chainOther {
    internal nint v;
}

internal static void Inc(this ref chainOther o) { o.v++; }

partial struct ChainMid {
    /*embed*/ internal ж<chainBase> chainBase;
}

partial struct ChainOuter {
    /*embed*/ public ChainMid ChainMid;
}

partial struct chainItem {
    internal ChainMid mid;
    internal array<ChainMid> arr = new(2, () => new(nil));
    internal ChainOuter @out;
}

partial struct chainEmb {
    /*embed*/ public ChainMid ChainMid;
}

partial struct chainHolder {
    internal array<chainItem> items = new(2, () => new());
}

internal static ж<nint> chainKept;

internal static void chainInc(ж<nint> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p++;
    chainKept = Ꮡp;
}

internal static void chainLocal(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    array<chainItem> r = new(2, () => new());
    r[1].mid = new ChainMid(Ꮡb);
    var p = Ꮡ(r[1].mid).of(ChainMid.Ꮡn);
    p.Value += 100;
    fmt.Println("local", b.n, r[1].mid.n, chainKept == p);
}

internal static void chainFields(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var r = ref heap(new array<chainItem>(2, () => new()), out var Ꮡr);
    r[0].@out.ChainMid = new ChainMid(Ꮡb);
    chainInc(Ꮡr.at<chainItem>(0).Ꮡout.of(ChainOuter.Ꮡn));
    chainInc(Ꮡr.at<chainItem>(0).Ꮡout.ᏑChainMid.of(ChainMid.Ꮡn));
    chainInc(Ꮡr.at<chainItem>(0).Ꮡout.at(ChainOuter.Ꮡa, 1));
    chainInc(Ꮡr.at<chainItem>(0).Ꮡout.of(ChainOuter.Ꮡs).of(chainBase_s.Ꮡx));
    r[0].@out.o.Inc();
    fmt.Println("chain", b.n, b.a, b.s, b.o);
}

internal static void chainInner(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var r = ref heap(new array<chainItem>(2, () => new()), out var Ꮡr);
    r[0].arr[1] = new ChainMid(Ꮡb);
    chainInc(Ꮡr.at<chainItem>(0).at(chainItem.Ꮡarr, 1).of(ChainMid.Ꮡn));
    fmt.Println("inner", b.n);
}

internal static void chainNested(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var m = ref heap(new array<array<chainItem>>(2, () => new(2, () => new())), out var Ꮡm);
    m[1][0].mid = new ChainMid(Ꮡb);
    chainInc(Ꮡm.at<array<chainItem>>(1).at<chainItem>(0).Ꮡmid.of(ChainMid.Ꮡn));
    fmt.Println("nested", b.n);
}

internal static void chainEmbedded(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var r = ref heap(new array<chainEmb>(2, () => new(nil)), out var Ꮡr);
    r[1].ChainMid = new ChainMid(Ꮡb);
    chainInc(Ꮡr.at<chainEmb>(1).ᏑChainMid.of(ChainMid.Ꮡn));
    chainInc(Ꮡr.at<chainEmb>(1).of(chainEmb.Ꮡn));
    fmt.Println("embedded", b.n);
}

internal static void chainInHolder(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var x = ref heap(new chainHolder(), out var Ꮡx);
    x.items[1].mid = new ChainMid(Ꮡb);
    chainInc(Ꮡx.at(chainHolder.Ꮡitems, 1).Ꮡmid.of(ChainMid.Ꮡn));
    fmt.Println("holder", b.n);
}

internal static void value(this chainHolder h) {
    h = h.ΔClone();

    chainInc(Ꮡ(h.items[1].mid).of(ChainMid.Ꮡn));
    fmt.Println("value", h.items[1].mid.n);
}

internal static void pointer(this ref chainHolder h) {
    chainInc(Ꮡ(h.items, 1).Ꮡmid.of(ChainMid.Ꮡn));
    fmt.Println("pointer", h.items[1].mid.n);
}

internal static /*[2]*/ array<chainItem> /*r*/ chainResult(ж<chainBase> b) {
    array<chainItem> r = new(2, () => new());

    r[1].mid = new ChainMid(b);
    chainInc(Ꮡ(r[1].mid).of(ChainMid.Ꮡn));
    return r;
}

internal static void chainParam(/*[2]*/ array<chainItem> r) {
    r = r.Clone();

    chainInc(Ꮡ(r[1].mid).of(ChainMid.Ꮡn));
}

internal static void chainLoops(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    chainItem x = new();
    x.mid = new ChainMid(Ꮡb);
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<chainItem>[]{array<chainItem>([x.ΔClone(), x.ΔClone()]), array<chainItem>([x.ΔClone(), x.ΔClone()])}.slice(), 2))) {
        ref var r = ref heap(new array<chainItem>(2, () => new()), out var Ꮡr);
        r = vᴛ1.Clone();

        chainInc(Ꮡr.at<chainItem>(1).Ꮡmid.of(ChainMid.Ꮡn));
    }
    for (var rᴛ1 = array<chainItem>([x.ΔClone(), x.ΔClone()]); rᴛ1[0].mid.n < 1000; ) {
        ref var r = ref heap<array<chainItem>>(out var Ꮡr);
        r = rᴛ1.Clone();
        chainInc(Ꮡr.at<chainItem>(1).Ꮡmid.of(ChainMid.Ꮡn));
        (Ꮡr.at<chainItem>(1).Ꮡmid.of(ChainMid.Ꮡn)).Value = 1000;
        rᴛ1 = r.Clone();
    }
    fmt.Println("loops", b.n);
}

internal static partial void chainOrder(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    array<chainItem> r = new(2, () => new());
    r[1].mid = new ChainMid(Ꮡb);
    nint i = 0;
    [GoFunc("chainOrder.func1")] nint next() {
        i++;
        return i;
    }
    var p = Ꮡ(r[next()].mid).of(ChainMid.Ꮡn);
    r[1].mid = new ChainMid(Ꮡ(new chainBase(n: -1)));
    p.Value = 7;
    fmt.Println("order", b.n, r[1].mid.n, i);
}

internal static partial void chainClosure(ж<chainBase> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var r = ref heap(new array<chainItem>(2, () => new()), out var Ꮡr);
    r[1].mid = new ChainMid(Ꮡb);
    [GoFunc("chainClosure.func1")] ж<nint> f() => Ꮡr.at<chainItem>(1).Ꮡmid.of(ChainMid.Ꮡn);
    r[1].mid = new ChainMid(Ꮡ(new chainBase(n: 50)));
    f().Value++;
    fmt.Println("closure", b.n, r[1].mid.n);
}

internal static void chainFails() { GoFrame ᒐ = default; try {
    defer([GoFunc("chainFails.func1")] () => {
        fmt.Println("nil", recover() != nil);
    }, ref ᒐ);
    array<chainItem> r = new(2, () => new());
    (Ꮡ(r[1].mid).of(ChainMid.Ꮡn)).Value = 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct chainGeneric_r<T> /*dyn*/ {
    internal ChainMid mid;
    internal T v;
}

internal static void chainGeneric<T>(ж<chainBase> Ꮡb, T v) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var r = ref heap(new array<chainGeneric_r<T>>(2, () => new()), out var Ꮡr);
    r[1].mid = new ChainMid(Ꮡb);
    chainInc(Ꮡr.at<chainGeneric_r<T>>(1).of(chainGeneric_r<T>.Ꮡmid).of(ChainMid.Ꮡn));
    fmt.Println("generic", b.n);
}

internal static void elementChains() {
    var b = Ꮡ(new chainBase(n: 1));
    chainLocal(b);
    chainFields(b);
    chainInner(b);
    chainNested(b);
    chainEmbedded(b);
    chainInHolder(b);
    var h = new chainHolder();
    h.items[1].mid = new ChainMid(b);
    h.value();
    h.pointer();
    fmt.Println(chainResult(b)[1].mid.n);
    chainParam(h.items);
    chainLoops(b);
    chainOrder(b);
    chainClosure(b);
    chainFails();
    chainGeneric(b, (@string)"x");
    fmt.Println(b.n);
}

} // end main_package
