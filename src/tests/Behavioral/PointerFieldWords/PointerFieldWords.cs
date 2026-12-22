namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct pointer {
    internal @unsafe.Pointer p;
}

internal static bool IsNil(this pointer p) { return p.p == nil; }
internal static pointer Apply(this pointer p, uintptr f) {
    return new pointer(p: @unsafe.Add(p.p, f));
}
internal static pointer Elem(this pointer p) { return new pointer(p: @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p.p))); }
internal static void SetPointer(this pointer p, pointer v) { @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p.p), v.p); }
internal static ж<ж<int32>> Int32Ptr(this pointer p) { return @unsafe.Pointer.To<ж<int32>>(p.p); }
internal static ж<ж<uint8>> Uint8Ptr(this pointer p) { return @unsafe.Pointer.To<ж<uint8>>(p.p); }
internal static ж<ж<@string>> StringPtr(this pointer p) { return @unsafe.Pointer.To<ж<@string>>(p.p); }
internal static ж<slice<int32>> Int32Slice(this pointer p) { return @unsafe.Pointer.To<slice<int32>>(p.p); }
internal static ж<slice<byte>> Bytes(this pointer p) { return @unsafe.Pointer.To<slice<byte>>(p.p); }
internal static slice<pointer> PointerSlice(this pointer p) { return ~@unsafe.Pointer.To<slice<pointer>>(p.p); }
internal static void AppendPointerSlice(this pointer p, pointer v) {
    global::go.golib.HeaderStore.AppendSlot(@unsafe.Pointer.To<slice<pointer>>(p.p), v);
}

partial struct Enum /*num:int32*/;
partial struct Small /*num:uint8*/;
partial struct Name /*@string*/;
partial struct Blob /*[]byte*/;

partial struct msgs /*[]ж<msg>*/;

partial struct inner {
    internal slice<int64> s;
    internal ж<Enum> e;
}

partial struct msg {
    internal int64 n;
    internal slice<int32> ints;
    internal slice<byte> b;
    internal Blob blob;
    internal @string str;
    internal Name name;
    internal slice<ж<msg>> msgs;
    internal ж<Enum> e;
    internal ж<int32> pi;
    internal ж<Small> sm;
    internal ж<Name> pn;
    internal slice<Enum> es;
    internal inner @in;
    internal array<slice<int32>> arr = new(2);
    internal array<ж<Enum>> ae = new(2);
    internal map<@string, nint> m;
    internal any i;
    internal msgs nm;
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial uintptr off(@string name) {
    var (f, _) = reflect.TypeOf(new msg()).FieldByName(name);
    return f.Offset;
}

internal static void set(ж<ж<int32>> vpʗp, int32 vʗp) {
    ref var vp = ref heap(vpʗp, out var Ꮡvp);
    ref var v = ref heap(vʗp, out var Ꮡv);

    global::go.golib.HeaderStore.StoreSlot(vp, Ꮡv);
}

internal static void merge(this pointer p, pointer src) {
    var v = src.Int32Ptr().ValueSlot; if (v != nil) {
        ref var c = ref heap<int32>(v.Value, out var Ꮡc);
        global::go.golib.HeaderStore.StoreSlot(p.Int32Ptr(), Ꮡc);
    }
}

internal static void forms() {
    var x = Ꮡ(new msg());
    var p = new pointer(@unsafe.Pointer.FromPinnedBox(x));
    set(p.Apply(off("e")).Int32Ptr(), 41);
    fmt.Println("through a parameter", x.e.Value);
    var y = Ꮡ(new msg());
    new pointer(@unsafe.Pointer.FromPinnedBox(y)).Apply(off("e")).merge(p.Apply(off("e")));
    fmt.Println("the last store", y.e.Value, y.e == x.e);
    var vp = p.Apply(off("e")).Int32Ptr();
    var wp = p.Apply(off("pi")).Int32Ptr();
    nint n = 0;
    var vpᴛ1 = vp;
    (ж<int32> vpᴛ2, n) = (@new<int32>(), 3);
    global::go.golib.HeaderStore.StoreSlot(vpᴛ1, vpᴛ2);
    fmt.Println("in a tuple", x.e.Value, n);
    var wpᴛ1 = wp;
    var vpᴛ3 = vp;
    (ж<int32> wpᴛ2, ж<int32> vpᴛ4) = (vp.ValueSlot, default);
    global::go.golib.HeaderStore.StoreSlot(wpᴛ1, wpᴛ2);
    global::go.golib.HeaderStore.StoreSlot<ж<int32>>(vpᴛ3, vpᴛ4);
    fmt.Println("in a tuple", x.pi.Value, x.e == nil);
    global::go.golib.HeaderStore.StoreSlot(vp, wp.ValueSlot);
    (vp.ValueSlot).Value++;
    var evalᴛ1 = @unsafe.Pointer.FromPinnedBox(x.e) == @unsafe.Pointer.FromPinnedBox(x.pi);
    var evalᴛ2 = off("e");
    var evalᴛ3 = p.Apply(evalᴛ2);
    var evalᴛ4 = evalᴛ3.Int32Ptr();
    fmt.Println("from another", x.e.Value, x.pi.Value, evalᴛ1, vp == evalᴛ4);
    var q = vp; if (q.ValueSlot != nil) {
        global::go.golib.HeaderStore.StoreSlot<ж<int32>>(q, default);
    }
    fmt.Println("nil again", x.e == nil, vp.ValueSlot == nil);
}

internal static void messages() {
    var x = Ꮡ(new msg());
    var f = new pointer(@unsafe.Pointer.FromPinnedBox(x)).Apply(off("msgs"));
    for (nint i = 0; i < 3000; i++) {
        f.AppendPointerSlice(new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡ(new msg(n: (int64)i)))));
    }
    var sum = (int64)0;
    foreach (var (_, m) in range(f.PointerSlice())) {
        sum += (@unsafe.Pointer.To<msg>(m.p)).n;
    }
    fmt.Println("messages", len(x.msgs), sum, x.msgs[2999].n);
    x.msgs = x.msgs[1..3];
    x.msgs[0] = Ꮡ(new msg(n: 100));
    x.msgs = append(x.msgs, (ж<msg>)(nil));
    var s = f.PointerSlice();
    var evalᴛ1 = len(s);
    var evalᴛ2 = @unsafe.Pointer.To<msg>(s[1].p) == x.msgs[1];
    var evalᴛ3 = s[2].IsNil();
    fmt.Println("messages", evalᴛ1, (@unsafe.Pointer.To<msg>(s[0].p)).n, evalᴛ2, evalᴛ3);
    f.AppendPointerSlice(new pointer());
    f.AppendPointerSlice(s[1]);
    fmt.Println("messages", len(x.msgs), x.msgs[3] == nil, x.msgs[4] == x.msgs[1]);
    global::go.golib.HeaderStore.StoreSlot<slice<pointer>>(@unsafe.Pointer.To<slice<pointer>>(f.p), default);
    fmt.Println("messages", x.msgs == nil, f.PointerSlice() == nil);
    global::go.golib.HeaderStore.StoreSlot(@unsafe.Pointer.To<slice<pointer>>(f.p), [new(@unsafe.Pointer.FromPinnedBox(Ꮡ(new msg(n: 8))))]);
    fmt.Println("messages", len(x.msgs), x.msgs[0].n);
    var sp = @unsafe.Pointer.To<slice<pointer>>(new pointer(@unsafe.Pointer.FromPinnedBox(x)).Apply(off("nm")).p);
    global::go.golib.HeaderStore.AppendSlot(sp, new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡ(new msg(n: 4)))), new pointer());
    var more = append(sp.ValueSlot, (sp.ValueSlot)[0]);
    global::go.golib.HeaderStore.StoreSlot(sp, more);
    fmt.Println("a defined slice", len(x.nm), x.nm[1] == nil, x.nm[2] == x.nm[0], len(sp.ValueSlot), cap(x.nm) >= 3);
}

partial interface part {
    void mark();
}
partial struct oneof {
    internal nint n;
}
partial struct other /*num:nint*/;

internal static void mark(this ref oneof _) { }
internal static void mark(this other _) { }

partial struct holder {
    internal @string pre;
    internal part i;
    internal any e;
    internal ж<holder> m;
}

internal static @unsafe.Pointer word(@unsafe.Pointer p) { return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p)); }
internal static (@unsafe.Pointer i, @unsafe.Pointer e) words(ж<holder> v) {
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(v);
    return (word(@unsafe.Add(p, /* unsafe.Offsetof(v.i) */ (uintptr)16)), word(@unsafe.Add(p, /* unsafe.Offsetof(v.e) */ (uintptr)32)));
}

internal static void interfaces() {
    var x = Ꮡ(new oneof(1));
    var all = slice<ж<holder>>([Ꮡ(new holder()), Ꮡ(new holder(i: new oneofжpart(x), e: x.OrTypedNil())), Ꮡ(new holder(i: new oneofжpart(((ж<oneof>)nil)), e: ((ж<oneof>)nil))), Ꮡ(new holder(i: ((other)0), e: (nint)0)), Ꮡ(new holder(i: ((other)3), e: (@string)"x")), Ꮡ(new holder(i: new oneofжpart(Ꮡ(new oneof(2))), e: slice<nint>(default)))]);
    foreach (var (_, vΔ1) in range(all)) {
        var (iΔ1, eΔ1) = words(vΔ1);
        fmt.Println(iΔ1 == nil, eΔ1 == nil);
    }
    var (i1, e1) = words(all[1]);
    var (i2, e2) = words(all[2]);
    var (i3, e3) = words(all[3]);
    var (i5, _) = words(all[5]);
    fmt.Println("one type, one word", i1 == i2, i1 == i5, e1 == e2, i1 == i3, e1 == e3, i1 == e1);
    var v = all[1];
    (v.i, v.e) = (default, default);
    var (i, e) = words(v);
    fmt.Println(i == nil, e == nil);
    ref var l = ref heap<part>(out var Ꮡl);

    l = new oneofжpart(x);
    ref var k = ref heap<any>(out var Ꮡk);
    k = (nint)5;
    ref var z = ref heap<part>(out var Ꮡz);
    fmt.Println("variables", ~Ꮡ(@unsafe.Pointer.OfInterface<part>(l)) == nil, ~Ꮡ(@unsafe.Pointer.OfInterface<any>(k)) == nil, ~Ꮡ(@unsafe.Pointer.OfInterface<part>(z)) == nil);
    fmt.Println("elements", word(@unsafe.Pointer.FromPinnedBox(Ꮡ(slice<any>([default, (nint)1]), 1))) == nil, word(@unsafe.Pointer.FromPinnedBox(Ꮡ(slice<part>([default, new oneofжpart(x)]), 0))) == nil);
}

internal static void main() {
    interfaces();
    forms();
    messages();
    var x = Ꮡ(new msg());
    ref var p = ref heap<pointer>(new pointer(@unsafe.Pointer.FromPinnedBox(x)), out var Ꮡp);
    var y = Ꮡ(new msg(ints: [7, 8], b: [], blob: new Blob(new byte[]{5}.slice()), str: "hey", name: (@string)"nm", msgs: [Ꮡ(new msg(n: 3))]));
    y.arr[1] = [4];
    y.@in.s = [6];
    ref var q = ref heap<pointer>(new pointer(@unsafe.Pointer.FromPinnedBox(y)), out var Ꮡq);
    {
        @string n = default;
        foreach (var (_, vᴛ1) in range(slice<@string>(["ints", "b", "blob", "str", "name", "msgs", "es", "in", "arr", "m", "e"]))) {
            n = vᴛ1;

            var pʗ1 = p;
            var qʗ1 = q;
            @try("nil? "u8 + n, [GoFunc("main.func1")] () => {
                var evalᴛ1 = off(n);
                var evalᴛ2 = pʗ1.Apply(evalᴛ1);
                var evalᴛ3 = evalᴛ2.Elem();
                var evalᴛ4 = evalᴛ3.IsNil();
                var evalᴛ5 = off(n);
                var evalᴛ6 = qʗ1.Apply(evalᴛ5);
                var evalᴛ7 = evalᴛ6.Elem();
                var evalᴛ8 = evalᴛ7.IsNil();
                fmt.Println("nil?", n, evalᴛ4, evalᴛ8);
            });
        }
    }
    var pʗ2 = p;
    var qʗ2 = q;
    @try("arr1", [GoFunc("main.func2")] () => {
        var o = off("arr") + /* unsafe.Sizeof([]int32{}) */ (uintptr)24;
        fmt.Println("arr1", pʗ2.Apply(o).Elem().IsNil(), ~@unsafe.Pointer.To<int32>(qʗ2.Apply(o).Elem().p));
    });
    var qʗ3 = q;
    var yʗ1 = y;
    @try("data", [GoFunc("main.func3")] () => {
        var evalᴛ9 = off("ints");
        var d = qʗ3.Apply(evalᴛ9).Elem();
        var evalᴛ10 = d.p == @unsafe.Pointer.FromPinnedBox(Ꮡ(yʗ1.ints, 0));
        var evalᴛ11 = @unsafe.Add(d.p, 4);
        fmt.Println("data", ~@unsafe.Pointer.To<int32>(d.p), evalᴛ10, ~@unsafe.Pointer.To<int32>(evalᴛ11));
        (@unsafe.Pointer.To<int32>(d.p)).Value = 70;
        var evalᴛ12 = off("str");
        var evalᴛ13 = qʗ3.Apply(evalᴛ12);
        var evalᴛ14 = evalᴛ13.Elem();
        fmt.Println("data", yʗ1.ints, ~@unsafe.Pointer.To<byte>(evalᴛ14.p));
    });
    @try("slice var", [GoFunc("main.func4")] () => {
        ref var s = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡs);
        ref var z = ref heap<slice<nint>>(out var Ꮡz);
        fmt.Println("slice var", ~@unsafe.Pointer.To<nint>(~Ꮡ(@unsafe.Pointer.FromBox(@unsafe.SliceData(s)))), ~Ꮡ(@unsafe.Pointer.FromBox(@unsafe.SliceData(z))) == nil);
        var h = new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡs));
        var hz = new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡz));
        var evalᴛ15 = h.Elem();
        var evalᴛ16 = hz.Elem();
        var evalᴛ17 = evalᴛ16.IsNil();
        fmt.Println("slice var", ~@unsafe.Pointer.To<nint>(evalᴛ15.p), evalᴛ17);
        ref var e = ref heap<slice<nint>>(s[..0], out var Ꮡe);
        var he = new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡe));
        fmt.Println("slice var", he.Elem().p == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)));
    });

    var pʗ3 = p;
    var xʗ1 = x;
    @try("enum", [GoFunc("main.func5")] () => {
        var evalᴛ18 = off("e");
        var vp = pʗ3.Apply(evalᴛ18).Int32Ptr();
        fmt.Println("enum", vp.ValueSlot == nil);
        global::go.golib.HeaderStore.StoreSlot(vp, @new<int32>());
        (vp.ValueSlot).Value = 5;
        fmt.Println("enum", xʗ1.e.Value);
        xʗ1.e.Value = 6;
        fmt.Println("enum", (vp.ValueSlot).Value, vp.ValueSlot == xʗ1.e.Reinterpret<Enum, int32>());
        ref var e = ref heap<Enum>((Enum)9, out var Ꮡe);
        xʗ1.e = Ꮡe;
        var evalᴛ19 = off("e");
        fmt.Println("enum", (pʗ3.Apply(evalᴛ19).Int32Ptr().ValueSlot).Value);
        (vp.ValueSlot).Value = 10;
        fmt.Println("enum", e);
        global::go.golib.HeaderStore.StoreSlot<ж<int32>>(vp, default);
        fmt.Println("enum", xʗ1.e == nil);
    });
    var pʗ4 = p;
    var xʗ2 = x;
    @try("int32", [GoFunc("main.func6")] () => {
        var evalᴛ20 = off("pi");
        var vp = pʗ4.Apply(evalᴛ20).Int32Ptr();
        global::go.golib.HeaderStore.StoreSlot(vp, @new<int32>());
        (vp.ValueSlot).Value = 5;
        fmt.Println("int32", xʗ2.pi.Value);
    });
    var pʗ5 = p;
    var xʗ3 = x;
    @try("small", [GoFunc("main.func7")] () => {
        var evalᴛ21 = off("sm");
        var vp = pʗ5.Apply(evalᴛ21).Uint8Ptr();
        global::go.golib.HeaderStore.StoreSlot(vp, @new<uint8>());
        (vp.ValueSlot).Value = 200;
        fmt.Println("small", xʗ3.sm.Value);
    });
    var pʗ6 = p;
    var xʗ4 = x;
    @try("name", [GoFunc("main.func8")] () => {
        var evalᴛ22 = off("pn");
        var vp = pʗ6.Apply(evalᴛ22).StringPtr();
        global::go.golib.HeaderStore.StoreSlot(vp, @new<@string>());
        (vp.ValueSlot).Value = "abc";
        fmt.Println("name", xʗ4.pn.Value);
    });
    var pʗ7 = p;
    var xʗ5 = x;
    @try("nested enum", [GoFunc("main.func9")] () => {
        var evalᴛ23 = off("in");
        var vp = pʗ7.Apply(evalᴛ23 + /* unsafe.Offsetof(x.in.e) */ (uintptr)24).Int32Ptr();
        global::go.golib.HeaderStore.StoreSlot(vp, @new<int32>());
        (vp.ValueSlot).Value = 3;
        fmt.Println("nested enum", xʗ5.@in.e.Value);
    });
    var pʗ8 = p;
    var xʗ6 = x;
    @try("array enum", [GoFunc("main.func10")] () => {
        var evalᴛ24 = off("ae");
        var vp = pʗ8.Apply(evalᴛ24 + 8).Int32Ptr();
        global::go.golib.HeaderStore.StoreSlot(vp, @new<int32>());
        (vp.ValueSlot).Value = 4;
        fmt.Println("array enum", xʗ6.ae[1].Value, xʗ6.ae[0] == nil);
    });
    @try("enum var", [GoFunc("main.func11")] () => {
        ref var e = ref heap<ж<Enum>>(out var Ꮡe);
        var vp = new pointer(@unsafe.Pointer.FromBox(Ꮡe)).Int32Ptr();
        global::go.golib.HeaderStore.StoreSlot(vp, @new<int32>());
        (vp.ValueSlot).Value = 11;
        fmt.Println("enum var", Ꮡe.ValueSlot.Value);
        var dp = Ꮡe.Reinterpret<ж<Enum>, ж<int32>>();
        (dp.ValueSlot).Value = 12;
        fmt.Println("enum var", Ꮡe.ValueSlot.Value);
    });
    var pʗ9 = p;
    var xʗ7 = x;
    @try("enum slice", [GoFunc("main.func12")] () => {
        var evalᴛ25 = off("es");
        var sp = pʗ9.Apply(evalᴛ25).Int32Slice();
        sp.ValueSlot = append(sp.ValueSlot, (int32)1, (int32)2);
        fmt.Println("enum slice", xʗ7.es);
    });
    var pʗ10 = p;
    var xʗ8 = x;
    @try("blob", [GoFunc("main.func13")] () => {
        var evalᴛ26 = off("blob");
        var bp = pʗ10.Apply(evalᴛ26).Bytes();
        bp.ValueSlot = append(bp.ValueSlot, (byte)1, (byte)2);
        fmt.Println("blob", xʗ8.blob);
    });
    var pʗ11 = p;
    var qʗ4 = q;
    var xʗ9 = x;
    @try("messages", [GoFunc("main.func14")] () => {
        var evalᴛ27 = off("msgs");
        var s = qʗ4.Apply(evalᴛ27).PointerSlice();
        fmt.Println("messages", len(s), (@unsafe.Pointer.To<msg>(s[0].p)).n);
        var evalᴛ28 = off("msgs");
        pʗ11.Apply(evalᴛ28).AppendPointerSlice(new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡ(new msg(n: 21)))));
        fmt.Println("messages", len(xʗ9.msgs), xʗ9.msgs[0].n);
    });
    var pʗ12 = p;
    var xʗ10 = x;
    @try("set pointer", [GoFunc("main.func15")] () => {
        ref var e = ref heap<Enum>((Enum)33, out var Ꮡe);
        var evalᴛ29 = off("e");
        pʗ12.Apply(evalᴛ29).SetPointer(new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡe)));
        fmt.Println("set pointer", xʗ10.e.Value);
        var evalᴛ30 = off("e");
        pʗ12.Apply(evalᴛ30).SetPointer(new pointer());
        fmt.Println("set pointer", xʗ10.e == nil);
    });
}

} // end main_package
