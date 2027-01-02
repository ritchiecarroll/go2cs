namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using sync;

partial class main_package {

partial struct parent {
    internal nint index;
}

partial struct function {
    internal uint32 typeID;
    internal @string name;
    internal ж<parent> parent;
}

partial struct Reference /*num:uintptr*/;
partial struct fptr /*ж<function>*/;

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<function> kept(uintptr ptrʗp) {
    ref var ptr = ref heap(ptrʗp, out var Ꮡptr);

    ж<uintptr> wrapped = Ꮡptr;
    return ~wrapped.Reinterpret<uintptr, ж<function>>();
}

partial struct cell {
    internal nint n;
    internal uintptr word;
    internal @string name;
}

internal static uintptr global;

internal static void keptNumbers() {
    ref var a = ref heap<ж<function>>(Ꮡ(new function(typeID: 1, name: "a", parent: Ꮡ(new parent(7)))), out var Ꮡa);
    var b = Ꮡ(new function(typeID: 2, name: "b", parent: Ꮡ(new parent(8))));
    var ua = (uintptr)a;
    ref var ub = ref heap<uintptr>(out var Ꮡub);
    ub = (uintptr)b;

    var ubʗ1 = ub;
    @try("kept", [GoFunc("keptNumbers.func1")] () => {
        var evalᴛ1 = kept(ua);
        var evalᴛ2 = evalᴛ1 == Ꮡa.ValueSlot;
        var evalᴛ3 = kept(ubʗ1);
        var evalᴛ4 = kept(0);
        fmt.Println(evalᴛ2, evalᴛ3.parent.index, evalᴛ4 == nil);
    });
    @try("uint64", [GoFunc("keptNumbers.func2")] () => {
        ref var w = ref heap<uint64>((uint64)ua, out var Ꮡw);
        var p = Ꮡw;
        var q = ~p.Reinterpret<uint64, ж<function>>();
        q.name += "1"u8;
        fmt.Println(Ꮡa.ValueSlot.name, q == Ꮡa.ValueSlot);
    });
    var ubʗ2 = ub;
    @try("defined", [GoFunc("keptNumbers.func3")] () => {
        ref var w = ref heap<Reference>((Reference)ubʗ2, out var Ꮡw);
        var p = Ꮡw;
        fmt.Println((~p.Reinterpret<Reference, ж<function>>()).name);
    });
    var bʗ1 = b;
    var ubʗ3 = ub;
    @try("element", [GoFunc("keptNumbers.func4")] () => {
        var refs = slice<uintptr>([ua, ubʗ3, 0]);
        foreach (var i in range(len(refs))) {
            var f = @unsafe.Pointer.To<function>((@unsafe.Pointer)refs[i]);
            fmt.Println(i, f == nil, f == Ꮡa.ValueSlot, f == bʗ1);
        }
        var p = Ꮡ(refs, 1);
        fmt.Println((~p.Reinterpret<uintptr, ж<function>>()).name);
    });
    var ubʗ4 = ub;
    @try("field", [GoFunc("keptNumbers.func5")] () => {
        var c = Ꮡ(new cell(word: ubʗ4, name: "c"));
        fmt.Println(((@unsafe.Pointer.To<function>((@unsafe.Pointer)c.word))).name);
        var w = c.Ꮡword;
        fmt.Println((~w.Reinterpret<uintptr, ж<function>>()).name);
    });
    @try("global", [GoFunc("keptNumbers.func6")] () => {
        global = ua;
        fmt.Println(((@unsafe.Pointer.To<function>((@unsafe.Pointer)global))).typeID);
    });
    var ubʗ5 = ub;
    @try("carried", [GoFunc("keptNumbers.func7")] () => {
        ref var w = ref heap<uintptr>(ubʗ5, out var Ꮡw);
        @unsafe.Pointer p = @unsafe.Pointer.FromBox(Ꮡw);
        fmt.Println((~@unsafe.Pointer.To<ж<function>>(p)).typeID);
        var pp = @unsafe.Pointer.To<ж<function>>(p);
        fmt.Println((pp.ValueSlot).typeID, ((pp.ValueSlot).Value).name);
        w = ua;
        fmt.Println((pp.ValueSlot).typeID, pp.ValueSlot == Ꮡa.ValueSlot);
    });
    var bʗ2 = b;
    var ubʗ6 = ub;
    @try("store", [GoFunc("keptNumbers.func8")] () => {
        ref var w = ref heap<uintptr>(ubʗ6, out var Ꮡw);
        var p = Ꮡw;
        global::go.golib.HeaderStore.StoreSlot(p.Reinterpret<uintptr, ж<function>>(), Ꮡa.ValueSlot);
        fmt.Println(w == ua, kept(w).typeID);
        global::go.golib.HeaderStore.StoreSlot(Ꮡw.Reinterpret<uintptr, ж<function>>(), bʗ2);
        fmt.Println(w == ubʗ6);
        global::go.golib.HeaderStore.StoreSlot<ж<function>>(p.Reinterpret<uintptr, ж<function>>(), default);
        fmt.Println(w);
    });
    var bʗ3 = b;
    var ubʗ7 = ub;
    @try("store kept", [GoFunc("keptNumbers.func9")] () => {
        ref var w = ref heap<uintptr>(ubʗ7, out var Ꮡw);
        var p = Ꮡw;
        var pp = p.Reinterpret<uintptr, ж<function>>();
        global::go.golib.HeaderStore.StoreSlot(pp, Ꮡa.ValueSlot);
        fmt.Println(w == ua, pp.ValueSlot == Ꮡa.ValueSlot);
        w = ubʗ7;
        fmt.Println(pp.ValueSlot == bʗ3);
    });
    @try("scalar", [GoFunc("keptNumbers.func10")] () => {
        ref var x = ref heap<nint>(41, out var Ꮡx);
        ref var w = ref heap<uintptr>((uintptr)Ꮡx, out var Ꮡw);
        var p = Ꮡw;
        (~p.Reinterpret<uintptr, ж<nint>>()).Value++;
        fmt.Println(x);
    });
    @try("string", [GoFunc("keptNumbers.func11")] () => {
        ref var s = ref heap<@string>("hello", out var Ꮡs);
        ref var w = ref heap<uintptr>((uintptr)Ꮡs, out var Ꮡw);
        var p = Ꮡw;
        fmt.Println((~p.Reinterpret<uintptr, ж<@string>>()).Value);
    });
    @try("element pointer", [GoFunc("keptNumbers.func12")] () => {
        var xs = slice<int32>([1, 2, 3]);
        ref var w = ref heap<uintptr>((uintptr)Ꮡ(xs, 1), out var Ꮡw);
        var p = Ꮡw;
        var q = ~p.Reinterpret<uintptr, ж<int32>>();
        q.Value = 20;
        fmt.Println(xs, q == Ꮡ(xs, 1));
    });
    @try("pointer to pointer", [GoFunc("keptNumbers.func13")] () => {
        ref var w = ref heap<uintptr>((uintptr)@unsafe.Pointer.FromBox(Ꮡa), out var Ꮡw);
        var p = Ꮡw;
        var pp = ~p.Reinterpret<uintptr, ж<ж<function>>>();
        fmt.Println((pp.ValueSlot).typeID, pp.ValueSlot == Ꮡa.ValueSlot);
    });
    var ubʗ8 = ub;
    @try("unsafe pointer", [GoFunc("keptNumbers.func14")] () => {
        ref var w = ref heap<uintptr>(ubʗ8, out var Ꮡw);
        var p = Ꮡw;
        @unsafe.Pointer q = ~Ꮡ(new @unsafe.Pointer(~p));
        fmt.Println((@unsafe.Pointer.To<function>(q)).typeID, (uintptr)q == ubʗ8);
    });
    var ubʗ9 = ub;
    @try("defined pointer", [GoFunc("keptNumbers.func15")] () => {
        ref var w = ref heap<uintptr>(ubʗ9, out var Ꮡw);
        var p = Ꮡw;
        var q = ~p.Reinterpret<uintptr, fptr>();
        fmt.Println(q.typeID);
    });
    var ubʗ10 = ub;
    @try("back", [GoFunc("keptNumbers.func16")] () => {
        ref var w = ref heap<uintptr>(ubʗ10, out var Ꮡw);
        var p = Ꮡw;
        var pp = p.Reinterpret<uintptr, ж<function>>();
        fmt.Println(pp.Reinterpret<ж<function>, uintptr>() == p, ~pp.Reinterpret<ж<function>, uintptr>() == ubʗ10, @unsafe.Pointer.FromBox(pp) == @unsafe.Pointer.FromBox(p));
    });
    var ubʗ11 = ub;
    @try("atomic", [GoFunc("keptNumbers.func17")] () => {
        ref var w = ref heap<uintptr>(ubʗ11, out var Ꮡw);
        var p = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡw));
        fmt.Println((@unsafe.Pointer.To<function>(atomic.LoadPointer(p))).typeID);
    });
    more(a, b, ua, ub);
    buffers(a, b, ua, ub);
    slices(a, b, ua, ub);
}

internal static void set(ж<ж<function>> pp, ж<function> f) { global::go.golib.HeaderStore.StoreSlot(pp, f); }
internal static void setDefined(ж<fptr> pp, ж<function> f) { global::go.golib.HeaderStore.StoreSlot<fptr>(pp, f); }

internal static void swap(ж<ж<function>> a, ж<ж<function>> b) {
    var aᴛ1 = a;
    var bᴛ1 = b;
    (ж<function> aᴛ2, ж<function> bᴛ2) = (b.ValueSlot, a.ValueSlot);
    global::go.golib.HeaderStore.StoreSlot(aᴛ1, aᴛ2);
    global::go.golib.HeaderStore.StoreSlot(bᴛ1, bᴛ2);
}

internal static uint32 twice(this ref function f) { return 2 * f.typeID; }

internal partial struct more_table /*dyn*/ {
    internal slice<uintptr> refs;
    internal @string name;
}

internal partial struct more_rec /*dyn*/ {
    internal uintptr word;
    internal nint n;
}

internal partial struct more_named /*dyn*/ {
    internal uintptr word;
    internal @string s;
}

internal static void more(ж<function> a, ж<function> b, uintptr ua, uintptr ub) {
    @try("defined store", [GoFunc("more.func1")] () => {
        ref var w = ref heap<uintptr>(ub, out var Ꮡw);
        var p = Ꮡw;
        global::go.golib.HeaderStore.StoreSlot<fptr>(p.Reinterpret<uintptr, fptr>(), a);
        fmt.Println(w == ua);
        global::go.golib.HeaderStore.StoreSlot(Ꮡw.Reinterpret<uintptr, fptr>(), new fptr(b));
        fmt.Println(w == ub);
        global::go.golib.HeaderStore.StoreSlot<fptr>(p.Reinterpret<uintptr, fptr>(), default);
        fmt.Println(w);
        var q = p.Reinterpret<uintptr, fptr>();
        fmt.Println(q.ValueSlot == nil);
        global::go.golib.HeaderStore.StoreSlot<fptr>(q, a);
        var evalᴛ1 = w == ua;
        var evalᴛ2 = ((ж<function>)(q.ValueSlot)).twice();
        fmt.Println(evalᴛ1, (q.ValueSlot).typeID, evalᴛ2);
        setDefined(q, b);
        fmt.Println(w == ub, (q.ValueSlot).typeID);
    });
    @try("given", [GoFunc("more.func2")] () => {
        ref var w = ref heap<uintptr>(out var Ꮡw);
        w = ub;
        ref var x = ref heap<uintptr>(out var Ꮡx);
        x = ua;
        set(Ꮡw.Reinterpret<uintptr, ж<function>>(), a);
        fmt.Println(w == ua);
        set(Ꮡx.Reinterpret<uintptr, ж<function>>(), b);
        var (pw, px) = (Ꮡw.Reinterpret<uintptr, ж<function>>(), Ꮡx.Reinterpret<uintptr, ж<function>>());
        swap(pw, px);
        fmt.Println(w == ub, x == ua, (pw.ValueSlot).twice());
        var pwᴛ1 = pw;
        var pxᴛ1 = px;
        (ж<function> pwᴛ2, ж<function> pxᴛ2) = (px.ValueSlot, pw.ValueSlot);
        global::go.golib.HeaderStore.StoreSlot(pwᴛ1, pwᴛ2);
        global::go.golib.HeaderStore.StoreSlot(pxᴛ1, pxᴛ2);
        fmt.Println(w == ua, x == ub);
    });
    @try("word", [GoFunc("more.func3")] () => {
        ref var w = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(b), out var Ꮡw);
        var q = ~Ꮡw.Reinterpret<@unsafe.Pointer, fptr>();
        fmt.Println(q.typeID);
        global::go.golib.HeaderStore.StoreSlot<fptr>(Ꮡw.Reinterpret<@unsafe.Pointer, fptr>(), a);
        fmt.Println(w == @unsafe.Pointer.FromPinnedBox(a));
    });
    @try("integers", [GoFunc("more.func4")] () => {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = (nint)ua;
        ref var j = ref heap<int64>(out var Ꮡj);
        j = (int64)ub;
        ref var k = ref heap<nuint>(out var Ꮡk);
        k = (nuint)ua;
        var (pi, pj, pk) = (Ꮡi, Ꮡj, Ꮡk);
        fmt.Println((~pi.Reinterpret<nint, ж<function>>()).name, (~pj.Reinterpret<int64, ж<function>>()).name, (~pk.Reinterpret<nuint, ж<function>>()).name);
        global::go.golib.HeaderStore.StoreSlot(pj.Reinterpret<int64, ж<function>>(), a);
        fmt.Println(j == (int64)ua);
    });
    @try("table", [GoFunc("more.func5")] () => {
        var t = Ꮡ(new more_table(refs: new slice<uintptr>(4), name: "t"));
        foreach (var i in range(len(t.refs))) {
            var p = Ꮡ(t.refs, i);
            if (i % 2 == 0) {
                global::go.golib.HeaderStore.StoreSlot(p.Reinterpret<uintptr, ж<function>>(), a);
            } else {
                global::go.golib.HeaderStore.StoreSlot(p.Reinterpret<uintptr, ж<function>>(), b);
            }
        }
        var n = (uint32)0;
        foreach (var i in range(len(t.refs))) {
            var p = Ꮡ(t.refs, i);
            n = n * 10 + (~p.Reinterpret<uintptr, ж<function>>()).typeID;
        }
        fmt.Println(n, t.refs[0] == ua, t.refs[3] == ub);
    });
    @try("first field", [GoFunc("more.func6")] () => {
        var r = Ꮡ(new more_rec(word: ub, n: 5));
        var p = r.Reinterpret<more_rec, ж<function>>();
        fmt.Println((p.ValueSlot).typeID, r.n);
        global::go.golib.HeaderStore.StoreSlot(p, a);
        fmt.Println(r.word == ua, r.n);
        var m = Ꮡ(new more_named(word: ub, s: "s"));
        var q = m.Reinterpret<more_named, ж<function>>();
        fmt.Println((q.ValueSlot).typeID);
        global::go.golib.HeaderStore.StoreSlot(q, a);
        fmt.Println(m.word == ua, m.s);
    });
    @try("array", [GoFunc("more.func7")] () => {
        ref var w = ref heap<array<uintptr>>(array<uintptr>([ua, ub, 0]), out var Ꮡw);
        var p = Ꮡw.Reinterpret<array<uintptr>, ж<function>>();
        fmt.Println((p.ValueSlot).typeID);
        var q = Ꮡw.at<uintptr>(1).Reinterpret<uintptr, ж<function>>();
        fmt.Println((q.ValueSlot).typeID);
        var r = @unsafe.Pointer.To<ж<function>>(@unsafe.Add(@unsafe.Pointer.FromBox(Ꮡw.at<uintptr>(0)), 8));
        fmt.Println((r.ValueSlot).typeID);
    });
    @try("fields of the pointer", [GoFunc("more.func8")] () => {
        ref var w = ref heap<uintptr>(ub, out var Ꮡw);
        var p = Ꮡw;
        (~p.Reinterpret<uintptr, ж<function>>()).name = "bb";
        (~p.Reinterpret<uintptr, ж<function>>()).parent.index++;
        var n = (~p.Reinterpret<uintptr, ж<function>>()).ᏑtypeID;
        n.Value += 10;
        fmt.Println(b.Value.name, b.Value.parent.index, b.Value.typeID);
    });
}

internal static void buffers(ж<function> a, ж<function> b, uintptr ua, uintptr ub) {
    @try("bytes", [GoFunc("buffers.func1")] () => {
        var buf = new slice<byte>(24);
        (Ꮡ(buf, 8).Reinterpret<byte, uintptr>()).Value = ub;
        fmt.Println((~Ꮡ(buf, 8).Reinterpret<byte, ж<function>>()).name);
        global::go.golib.HeaderStore.StoreSlot(Ꮡ(buf, 16).Reinterpret<byte, ж<function>>(), a);
        fmt.Println(~Ꮡ(buf, 16).Reinterpret<byte, uintptr>() == ua, buf[0]);
        ref var arr = ref heap(new array<byte>(16), out var Ꮡarr);
        global::go.golib.HeaderStore.StoreSlot(Ꮡarr.at<byte>(8).Reinterpret<byte, ж<function>>(), b);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡarr);
        fmt.Println(~@unsafe.Pointer.To<ж<function>>(@unsafe.Add(p, 8)) == b, ~@unsafe.Pointer.To<ж<function>>(p) == nil);
    });
    @try("words", [GoFunc("buffers.func2")] () => {
        var w = slice<uint32>([0, 0, 0, 0]);
        global::go.golib.HeaderStore.StoreSlot(Ꮡ(w, 2).Reinterpret<uint32, ж<function>>(), b);
        fmt.Println((~Ꮡ(w, 2).Reinterpret<uint32, ж<function>>()).typeID, w[0], w[1], (uintptr)((uintptr)w[2] | (uintptr)w[3] << 32) == ub);
    });
}

internal static void slices(ж<function> a, ж<function> b, uintptr ua, uintptr ub) {
    [GoFunc("slices.func1")] void show(slice<ж<function>> s) {
        fmt.Println(len(s), cap(s), s[0] == a, s[1] == b, s[1].name);
    }
    var showʗ1 = show;
    @try("slice of uintptrs", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("slices.func2")] () => {
        var w = slice<uintptr>([0, ua, ub]);
        showʗ1(@unsafe.Slice(Ꮡ(w, 1).Reinterpret<uintptr, ж<function>>(), 2));
        var p = Ꮡ(w, 0);
        var s = @unsafe.Slice(p.Reinterpret<uintptr, ж<function>>(), 3);
        fmt.Println(s[0] == nil, s[2] == b);
    });
    var showʗ2 = show;
    @try("slice of uint64s", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("slices.func3")] () => {
        var w = slice<uint64>([(uint64)ua, (uint64)ub]);
        showʗ2(@unsafe.Slice(Ꮡ(w, 0).Reinterpret<uint64, ж<function>>(), 2));
    });
    var showʗ3 = show;
    @try("slice of an array's elements", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("slices.func4")] () => {
        ref var w = ref heap<array<uintptr>>(array<uintptr>([ua, ub]), out var Ꮡw);
        showʗ3(@unsafe.Slice(Ꮡw.at<uintptr>(0).Reinterpret<uintptr, ж<function>>(), 2));
    });
    var showʗ4 = show;
    @try("slice of bytes", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("slices.func5")] () => {
        var buf = new slice<byte>(24);
        (Ꮡ(buf, 8).Reinterpret<byte, uintptr>()).Value = ua;
        (Ꮡ(buf, 16).Reinterpret<byte, uintptr>()).Value = ub;
        showʗ4(@unsafe.Slice(Ꮡ(buf, 8).Reinterpret<byte, ж<function>>(), 2));
        showʗ4(@unsafe.Slice(@unsafe.Pointer.To<ж<function>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), 8)), 2));
    });
}

} // end main_package
