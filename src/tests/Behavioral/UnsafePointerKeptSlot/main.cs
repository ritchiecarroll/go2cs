namespace go;

using fmt = fmt_package;
using atomic = go.sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using go.sync;

partial class main_package {

partial struct pair {
    internal ж<nint> p, q;
}

partial struct holder2 {
    internal @unsafe.Pointer p;
    internal nint n;
}

partial struct holder {
    internal nint n;
    internal ж<nint> p;
    internal @unsafe.Pointer up;
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void set(ж<@unsafe.Pointer> a, @unsafe.Pointer v) { @unsafe.Pointer.StoreWord(a, v); }

internal static void setT(ж<ж<nint>> a, ж<nint> v) { global::go.golib.HeaderStore.StoreSlot(a, v); }

internal static @unsafe.Pointer peek(ж<@unsafe.Pointer> a) { return @unsafe.Pointer.LoadWord(a); }
internal static void poke(ж<@unsafe.Pointer> a, @unsafe.Pointer v) { @unsafe.Pointer.StoreWord(a, v); }
internal static void pass(ж<@unsafe.Pointer> a, @unsafe.Pointer v) { poke(a, v); }
internal static nint peekT(ref ж<nint> a) { return a.Value; }

internal static @unsafe.Pointer swap(ж<@unsafe.Pointer> a, @unsafe.Pointer v) {
    @unsafe.Pointer old = @unsafe.Pointer.LoadWord(a);
    @unsafe.Pointer.StoreWord(a, v);
    return old;
}

internal static readonly ж<ж<nint>> Ꮡgp = new StaticBox<ж<nint>>(default(ж<nint>));
internal static ref ж<nint> gp => ref ((StaticBox<ж<nint>>)Ꮡgp).ValueSlot;
internal static readonly ж<@unsafe.Pointer> Ꮡgup = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
internal static ref @unsafe.Pointer gup => ref ((StaticBox<@unsafe.Pointer>)Ꮡgup).ValueSlot;

partial struct A {
    internal nint n;
    internal @string s;
}
partial struct B {
    internal nint n;
    internal @string s;
}

partial struct node {
    internal ж<node> next;
    internal nint v;
}

internal static void push(ж<@unsafe.Pointer> head, ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    for (;;) {
        @unsafe.Pointer old = atomic.LoadPointer(head);
        n.next = @unsafe.Pointer.To<node>(old);
        if (atomic.CompareAndSwapPointer(head, old, @unsafe.Pointer.FromPinnedBox(Ꮡn))) {
            return;
        }
    }
}

partial struct slots {
    internal ж<@unsafe.Pointer> a;
}

internal static ж<@unsafe.Pointer> ret(ж<ж<nint>> p) { return @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(p)); }

partial struct M {
    internal nint n;
    internal @string s;
}

partial struct W {
    internal ж<M> p;
}

partial struct N /*M*/;

internal static @string viaWrap(this ж<M> mʗp) {
    ref var m = ref heap(mʗp, out var Ꮡm);

    return (Ꮡm.Reinterpret<ж<M>, W>()).p.s;
}

internal static bool word(this ж<M> Ꮡm) { return ~Ꮡ(@unsafe.Pointer.FromPinnedBox(Ꮡm)) == @unsafe.Pointer.FromPinnedBox(Ꮡm); }

internal static nint named(this ж<M> mʗp) {
    ref var m = ref heap(mʗp, out var Ꮡm);

    return (~(~Ꮡm.Reinterpret<ж<M>, ж<N>>())).n;
}

internal static @string kept(this ж<M> mʗp, ж<M> o) {
    ref var m = ref heap(mʗp, out var Ꮡm);

    var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡm));
    @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(o));
    return m.s;
}

internal static @string atom(this ж<M> mʗp, ж<M> o) {
    ref var m = ref heap(mʗp, out var Ꮡm);

    atomic.StorePointer(Ꮡm, o);
    return m.s;
}

internal static nint paramKept(ж<nint> pʗp, ж<nint> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
    @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(v));
    return p.Value;
}

internal static nint paramHanded(ж<nint> pʗp, ж<nint> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    set(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)), @unsafe.Pointer.FromPinnedBox(v));
    return p.Value;
}

internal static nint paramDirect(ж<nint> pʗp, ж<nint> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    p = v;
    return p.Value;
}

internal static bool paramAtomic(ж<nint> pʗp, ж<nint> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    atomic.StorePointer(Ꮡp, v);
    return p == v && atomic.LoadPointer(Ꮡp) == @unsafe.Pointer.FromPinnedBox(v);
}

internal static (nint r, nint n) paramTuple(ж<nint> pʗp, ж<nint> v) {
    nint n = default;
    ref var p = ref heap(pʗp, out var Ꮡp);

    var valᴛ1 = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
    (@unsafe.Pointer valᴛ2, n) = (@unsafe.Pointer.FromPinnedBox(v), 4);
    @unsafe.Pointer.StoreWord(valᴛ1, valᴛ2);
    return (p.Value, n);
}

internal static nint paramClosure(ж<nint> pʗp, ж<nint> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    func([GoFunc("paramClosure.func1")] () => {
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(v));
    })();
    return p.Value;
}

internal static nint paramMap(map<@string, nint> mʗp, map<@string, nint> oʗp) {
    ref var m = ref heap(mʗp, out var Ꮡm);
    ref var o = ref heap(oʗp, out var Ꮡo);

    var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡm));
    @unsafe.Pointer.StoreWord(a, ~Ꮡ(@unsafe.Pointer.OfWordValue(o)));
    return m["o"];
}

internal static nint paramUnsafe(@unsafe.Pointer pʗp, ж<nint> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    global::go.golib.HeaderStore.StoreSlot(Ꮡp.Reinterpret<@unsafe.Pointer, ж<nint>>(), v);
    return ~@unsafe.Pointer.To<nint>(p);
}

internal static ж<nint> /*p*/ result(ж<nint> v) {
    ref var p = ref heap<ж<nint>>(out var Ꮡp);

    var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
    @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(v));
    return p;
}

internal partial struct main_v /*dyn*/ {
    internal pair @in;
}

internal partial struct main_vᴛ1 /*dyn*/ {
    internal Func<nint> f;
}

internal partial struct main_vᴛ2 /*dyn*/ {
    internal map<nint, nint> f;
}

internal partial struct main_vᴛ3 /*dyn*/ {
    internal uintptr a, b;
}

internal static void main() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 2;
    ref var f = ref heap<float64>(2.5D, out var Ꮡf);

    @try("saved", [GoFunc("main.func1")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return p.Value;
    });
    @try("saved twice", [GoFunc("main.func2")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        @unsafe.Pointer.StoreWord(a, default);
        var n = p == nil;
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        p.Value = 5;
        return fmt.Sprint(n, Ꮡy.Value, ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(a)));
    });
    @try("handed", [GoFunc("main.func3")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        set(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return p.Value;
    });
    @try("handed kept", [GoFunc("main.func4")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        nint first = ~@unsafe.Pointer.To<nint>(peek(a));
        poke(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        nint second = p.Value;
        pass(a, @unsafe.Pointer.FromPinnedBox(Ꮡx));
        var evalᴛ1 = peek(a);
        return fmt.Sprint(first, second, p.Value, evalᴛ1 == @unsafe.Pointer.FromPinnedBox(Ꮡx));
    });
    @try("handed kept map", [GoFunc("main.func5")] () => {
        ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
        m = new map<@string, nint>{["a"] = 1};
        ref var m2Δ1 = ref heap<map<@string, nint>>(out var Ꮡm2Δ1);
        m2Δ1 = new map<@string, nint>{["b"] = 2};
        var (a, b) = (@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡm)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡm2Δ1)));
        poke(a, peek(b));
        return m["b"];
    });
    @try("handed own", [GoFunc("main.func6")] () => {
        var s = slice<@unsafe.Pointer>([default, @unsafe.Pointer.FromPinnedBox(Ꮡy)]);
        var evalᴛ2 = peek(Ꮡ(s, 1));
        poke(Ꮡ(s, 0), evalᴛ2);
        return ~@unsafe.Pointer.To<nint>(s[0]);
    });
    @try("back handed kept", [GoFunc("main.func7")] () => {
        ref var up = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡy), out var Ꮡup);
        var a = Ꮡup.Reinterpret<@unsafe.Pointer, ж<nint>>();
        return peekT(ref (a).DerefOrNull());
    });
    @try("swap", [GoFunc("main.func8")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        @unsafe.Pointer old = swap(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return fmt.Sprint(p.Value, ~@unsafe.Pointer.To<nint>(old), old == @unsafe.Pointer.FromPinnedBox(Ꮡx));
    });
    @try("read after", [GoFunc("main.func9")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        p = Ꮡy;
        return @unsafe.Pointer.LoadWord(a) == @unsafe.Pointer.FromPinnedBox(Ꮡy);
    });
    @try("func value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var fΔ1 = atomic.StorePointer;
        fΔ1(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return p.Value;
    });
    @try("atomic saved", [GoFunc("main.func11")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        var ok = atomic.CompareAndSwapPointer(a, @unsafe.Pointer.FromPinnedBox(Ꮡx), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        @unsafe.Pointer old = atomic.SwapPointer(a, nil);
        var n = p == nil;
        atomic.StorePointer(a, @unsafe.Pointer.FromPinnedBox(Ꮡx));
        var evalᴛ3 = old == @unsafe.Pointer.FromPinnedBox(Ꮡy);
        var evalᴛ4 = atomic.LoadPointer(a);
        return fmt.Sprint(ok, evalᴛ3, n, p.Value, evalᴛ4 == @unsafe.Pointer.FromPinnedBox(Ꮡx));
    });
    @try("field", [GoFunc("main.func12")] () => {
        var h = Ꮡ(new holder(p: Ꮡx));
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(h.Ꮡp));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return h.p.Value;
    });
    @try("offset", [GoFunc("main.func13")] () => {
        var h = Ꮡ(new holder(p: Ꮡx));
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h), /* unsafe.Offsetof(h.p) */ (uintptr)8));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return h.p.Value;
    });
    @try("element", [GoFunc("main.func14")] () => {
        var s = slice<ж<nint>>([Ꮡx, Ꮡx]);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡ(s, 1)));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return s[1].Value;
    });
    @try("global", [GoFunc("main.func15")] () => {
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡgp));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return gp.Value;
    });
    @try("tuple", [GoFunc("main.func16")] () => {
        ref var p = ref heap<ж<nint>>(out var Ꮡp);
        p = Ꮡx;
        ref var q = ref heap<ж<nint>>(out var Ꮡq);
        q = Ꮡx;
        var (a, b) = (@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡq)));
        var aᴛ1 = a;
        var bᴛ1 = b;
        (@unsafe.Pointer aᴛ2, @unsafe.Pointer bᴛ2) = (@unsafe.Pointer.FromPinnedBox(Ꮡy), default);
        @unsafe.Pointer.StoreWord(aᴛ1, aᴛ2);
        @unsafe.Pointer.StoreWord(bᴛ1, bᴛ2);
        return fmt.Sprint(p.Value, q == nil);
    });
    @try("two swapped", [GoFunc("main.func17")] () => {
        ref var p = ref heap<ж<nint>>(out var Ꮡp);
        p = Ꮡx;
        ref var q = ref heap<ж<nint>>(out var Ꮡq);
        q = Ꮡy;
        var (a, b) = (@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡq)));
        var aᴛ3 = a;
        var bᴛ3 = b;
        (@unsafe.Pointer aᴛ4, @unsafe.Pointer bᴛ4) = (@unsafe.Pointer.LoadWord(b), @unsafe.Pointer.LoadWord(a));
        @unsafe.Pointer.StoreWord(aᴛ3, aᴛ4);
        @unsafe.Pointer.StoreWord(bᴛ3, bᴛ4);
        return fmt.Sprint(p.Value, q.Value);
    });
    @try("map", [GoFunc("main.func18")] () => {
        ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
        m = new map<@string, nint>{["a"] = 1};
        ref var m2Δ2 = ref heap<map<@string, nint>>(out var Ꮡm2Δ2);
        m2Δ2 = new map<@string, nint>{["b"] = 2};
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡm));
        @unsafe.Pointer.StoreWord(a, ~Ꮡ(@unsafe.Pointer.OfWordValue(m2Δ2)));
        return m["b"];
    });
    @try("struct first", [GoFunc("main.func19")] () => {
        ref var v = ref heap<pair>(new pair(p: Ꮡx), out var Ꮡv);
        return @unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)))) == Ꮡx;
    });
    @try("struct nested", [GoFunc("main.func20")] () => {
        ref var v = ref heap<main_v>(new main_v(new pair(p: Ꮡx)), out var Ꮡv);
        return @unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)))) == Ꮡx;
    });
    @try("struct unsafe", [GoFunc("main.func21")] () => {
        ref var v = ref heap<holder2>(new holder2(@unsafe.Pointer.FromPinnedBox(Ꮡx), 7), out var Ꮡv);
        return @unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)))) == Ꮡx;
    });
    @try("struct func", [GoFunc("main.func22")] () => {
        ref var v = ref heap<main_vᴛ1>(new main_vᴛ1(), out var Ꮡv);
        return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv))) == nil;
    });
    @try("struct map", [GoFunc("main.func23")] () => {
        ref var v = ref heap<main_vᴛ2>(new main_vᴛ2(new map<nint, nint>{}), out var Ꮡv);
        return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv))) == nil;
    });
    @try("struct number", [GoFunc("main.func24")] () => {
        ref var v = ref heap<main_vᴛ3>(new main_vᴛ3(16, 5), out var Ꮡv);
        return (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv))));
    });
    @try("struct store", [GoFunc("main.func25")] () => {
        ref var v = ref heap<pair>(new pair(p: Ꮡx), out var Ꮡv);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return v.p.Value;
    });
    @try("struct store direct", [GoFunc("main.func26")] () => {
        ref var v = ref heap<pair>(out var Ꮡv);
        v = new pair(p: Ꮡx);
        ref var w = ref heap<holder2>(out var Ꮡw);
        w = new holder2(@unsafe.Pointer.FromPinnedBox(Ꮡx), 3);
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡw)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return fmt.Sprint(v.p.Value, ~@unsafe.Pointer.To<nint>(w.p), w.n);
    });
    @try("struct atomic", [GoFunc("main.func27")] () => {
        ref var v = ref heap<pair>(new pair(p: Ꮡx), out var Ꮡv);
        atomic.StorePointer(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        var evalᴛ5 = atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)));
        return fmt.Sprint(v.p.Value, evalᴛ5 == @unsafe.Pointer.FromPinnedBox(Ꮡy));
    });
    @try("array store direct", [GoFunc("main.func28")] () => {
        ref var v = ref heap<array<ж<nint>>>(array<ж<nint>>([Ꮡx, Ꮡx]), out var Ꮡv);
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return fmt.Sprint(v[0].Value, v[1].Value);
    });
    @try("array first", [GoFunc("main.func29")] () => {
        ref var v = ref heap<array<ж<nint>>>(array<ж<nint>>([Ꮡx, Ꮡy]), out var Ꮡv);
        return @unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv)))) == Ꮡx;
    });
    @try("array number", [GoFunc("main.func30")] () => {
        ref var v = ref heap<array<uintptr>>(array<uintptr>([16, 5]), out var Ꮡv);
        return (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv))));
    });
    @try("back direct", [GoFunc("main.func31")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        global::go.golib.HeaderStore.StoreSlot(Ꮡup.Reinterpret<@unsafe.Pointer, ж<nint>>(), Ꮡy);
        return ~@unsafe.Pointer.To<nint>(up);
    });
    @try("back saved", [GoFunc("main.func32")] () => {
        ref var up = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡx), out var Ꮡup);
        var a = Ꮡup.Reinterpret<@unsafe.Pointer, ж<nint>>();
        nint first = (a.ValueSlot).Value;
        global::go.golib.HeaderStore.StoreSlot(a, Ꮡy);
        return fmt.Sprint(first, ~@unsafe.Pointer.To<nint>(up), up == @unsafe.Pointer.FromPinnedBox(Ꮡy));
    });
    @try("back handed", [GoFunc("main.func33")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        setT(Ꮡup.Reinterpret<@unsafe.Pointer, ж<nint>>(), Ꮡy);
        return ~@unsafe.Pointer.To<nint>(up);
    });
    @try("back field", [GoFunc("main.func34")] () => {
        var h = Ꮡ(new holder());
        global::go.golib.HeaderStore.StoreSlot(h.Ꮡup.Reinterpret<@unsafe.Pointer, ж<nint>>(), Ꮡy);
        return ~@unsafe.Pointer.To<nint>(h.up);
    });
    @try("back element", [GoFunc("main.func35")] () => {
        var s = new slice<@unsafe.Pointer>(2);
        global::go.golib.HeaderStore.StoreSlot(Ꮡ(s, 1).Reinterpret<@unsafe.Pointer, ж<nint>>(), Ꮡy);
        return ~@unsafe.Pointer.To<nint>(s[1]);
    });
    @try("back global", [GoFunc("main.func36")] () => {
        global::go.golib.HeaderStore.StoreSlot(Ꮡgup.Reinterpret<@unsafe.Pointer, ж<nint>>(), Ꮡy);
        return ~@unsafe.Pointer.To<nint>(gup);
    });
    @try("back nil", [GoFunc("main.func37")] () => {
        ref var up = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡx), out var Ꮡup);
        global::go.golib.HeaderStore.StoreSlot<ж<nint>>(Ꮡup.Reinterpret<@unsafe.Pointer, ж<nint>>(), default);
        return up == nil;
    });
    @try("float bits", [GoFunc("main.func38")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡf));
        return p.Value;
    });
    @try("other struct", [GoFunc("main.func39")] () => {
        ref var p = ref heap<ж<A>>(Ꮡ(new A(1, "a")), out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        var b = Ꮡ(new B(2, "b"));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(b));
        return p.s;
    });
    @try("list", [GoFunc("main.func40")] () => {
        ref var head = ref heap<ж<node>>(out var Ꮡhead);
        var h = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡhead));
        foreach (var iᴛ1 in range(3)) {
            ref var i = ref heap(new nint(), out var Ꮡi);
            i = iᴛ1;

            push(h, Ꮡ(new node(v: i)));
        }
        return fmt.Sprint(head.v, head.next.v, head.next.next.v, head.next.next.next == nil);
    });
    @try("map nil", [GoFunc("main.func41")] () => {
        ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡm));
        @unsafe.Pointer.StoreWord(a, default);
        return m == nil;
    });
    @try("uintptr", [GoFunc("main.func42")] () => {
        ref var u = ref heap<uintptr>((uintptr)5, out var Ꮡu);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡu));
        @unsafe.Pointer.StoreWord(a, (@unsafe.Pointer)(uintptr)16);
        return u;
    });
    @try("int", [GoFunc("main.func43")] () => {
        ref var u = ref heap<nint>(5, out var Ꮡu);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡu));
        @unsafe.Pointer.StoreWord(a, default);
        return u;
    });
    @try("uintptr atomic", [GoFunc("main.func44")] () => {
        ref var u = ref heap<uintptr>((uintptr)5, out var Ꮡu);
        atomic.StorePointer(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡu)), (@unsafe.Pointer)(uintptr)16);
        var evalᴛ6 = atomic.CompareAndSwapPointer(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡu)), (@unsafe.Pointer)(uintptr)16, nil);
        return fmt.Sprint(u, evalᴛ6, u);
    });
    @try("func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func45")] () => {
        ref var g = ref heap<Func<nint>>(out var Ꮡg);
        g = [GoFunc("main.func45.1")] nint () => 1;
        ref var h = ref heap<Func<nint>>(out var Ꮡh);
        h = [GoFunc("main.func45.2")] nint () => 2;
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡg));
        @unsafe.Pointer.StoreWord(a, ~Ꮡ(@unsafe.Pointer.OfFunc(h)));
        return g();
    });
    @try("chan", [GoFunc("main.func46")] () => {
        ref var c = ref heap<channel<nint>>(out var Ꮡc);
        c = new channel<nint>(1);
        ref var d = ref heap<channel<nint>>(out var Ꮡd);
        d = new channel<nint>(1);
        d.ᐸꟷ(4);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡc));
        @unsafe.Pointer.StoreWord(a, ~Ꮡ(@unsafe.Pointer.OfWordValue(d)));
        return ᐸꟷ(c);
    });
    @try("string read", [GoFunc("main.func47")] () => {
        ref var s = ref heap<@string>("abc", out var Ꮡs);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡs));
        return ~@unsafe.Pointer.To<byte>(@unsafe.Pointer.LoadWord(a));
    });
    @try("slice read", [GoFunc("main.func48")] () => {
        ref var s = ref heap<slice<nint>>(slice<nint>([7, 8]), out var Ꮡs);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡs));
        return ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(a));
    });
    @try("iface read", [GoFunc("main.func49")] () => {
        ref var e = ref heap<any>(out var Ꮡe);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡe));
        var n = @unsafe.Pointer.LoadWord(a) == nil;
        e = (nint)3;
        return fmt.Sprint(n, @unsafe.Pointer.LoadWord(a) == nil);
    });
    @try("int32 kept", [GoFunc("main.func50")] () => {
        ref var s = ref heap<array<int32>>(array<int32>([1, 0, 3, 0]), out var Ꮡs);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡs));
        @unsafe.Pointer.StoreWord(a, default);
        return s[0];
    });
    @try("returned", [GoFunc("main.func51")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        @unsafe.Pointer.StoreWord(ret(Ꮡp), @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return p.Value;
    });
    @try("compare", [GoFunc("main.func52")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        return fmt.Sprint(a == ret(Ꮡp), @unsafe.Pointer.FromBox(a) == @unsafe.Pointer.FromBox(Ꮡp), a != nil);
    });
    @try("back", [GoFunc("main.func53")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        var q = a.Reinterpret<@unsafe.Pointer, ж<nint>>();
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡy);
        return p.Value;
    });
    @try("slots", [GoFunc("main.func54")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var s = new slots(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp)));
        @unsafe.Pointer.StoreWord(s.a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
        return fmt.Sprint(p.Value, ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(s.a)));
    });
    @try("nil pointer", [GoFunc("main.func55")] () => {
        ж<ж<nint>> pp = default;
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(pp));
        return a == nil;
    });
    @try("nil deref", [GoFunc("main.func56")] () => {
        ж<ж<nint>> pp = default;
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(pp));
        return @unsafe.Pointer.OrTypedNil(@unsafe.Pointer.LoadWord(a));
    });
    @try("goroutine", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func57")] () => {
        ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        var done = new channel<bool>(0);
        var aʗ1 = a;
        var doneʗ1 = done;
        goǃ([GoFunc("main.func57.1")] () => {
            atomic.StorePointer(aʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡy));
            doneʗ1.ᐸꟷ(true);
        });
        ᐸꟷ(done);
        return p.Value;
    });
    var (m1, m2) = (Ꮡ(new M(1, "m")), Ꮡ(new M(2, "o")));
    var m1ʗ1 = m1;
    var m2ʗ1 = m2;
    @try("receiver", [GoFunc("main.func58")] () => fmt.Sprint(m1ʗ1.viaWrap(), m1ʗ1.word(), m1ʗ1.named(), m1ʗ1.kept(m2ʗ1), m1ʗ1.atom(m2ʗ1), m1ʗ1.s));
    @try("parameter", [GoFunc("main.func59")] () => fmt.Sprint(paramKept(Ꮡx, Ꮡy), paramHanded(Ꮡx, Ꮡy), paramDirect(Ꮡx, Ꮡy), paramAtomic(Ꮡx, Ꮡy), paramClosure(Ꮡx, Ꮡy)));
    @try("parameter tuple", [GoFunc("main.func60")] () => {
        var (r, n) = paramTuple(Ꮡx, Ꮡy);
        return fmt.Sprint(r, n);
    });
    @try("parameter other", [GoFunc("main.func61")] () => fmt.Sprint(paramMap(default, new map<@string, nint>{["o"] = 3}), paramUnsafe(@unsafe.Pointer.FromPinnedBox(Ꮡx), Ꮡy), result(Ꮡy).Value, Ꮡx.Value));
    otherViews();
}

} // end main_package
