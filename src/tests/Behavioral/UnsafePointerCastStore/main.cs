namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct node {
    internal nint n;
}

partial struct holder {
    internal nint pad;
    internal @unsafe.Pointer up;
    internal ж<node> np;
}

internal static readonly ж<@unsafe.Pointer> ᏑglobalUp = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
internal static ref @unsafe.Pointer globalUp => ref ((StaticBox<@unsafe.Pointer>)ᏑglobalUp).ValueSlot;
internal static readonly ж<ж<node>> ᏑglobalNp = new StaticBox<ж<node>>(default(ж<node>));
internal static ref ж<node> globalNp => ref ((StaticBox<ж<node>>)ᏑglobalNp).ValueSlot;

internal static void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Println(name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint at(@unsafe.Pointer p) {
    if (p == nil) {
        return -1;
    }
    return (@unsafe.Pointer.To<node>(p)).n;
}

internal static void each(@string name, ж<@unsafe.Pointer> p) {
    var (one, two) = (Ꮡ(new node(1)), Ꮡ(new node(2)));
    @try(name + ": load nil"u8, [GoFunc("each.func1")] () => atomic.LoadPointer(p) == nil);
    var oneʗ1 = one;
    @try(name + ": store over nil"u8, [GoFunc("each.func2")] () => {
        atomic.StorePointer(p, @unsafe.Pointer.FromPinnedBox(oneʗ1));
        return at(@unsafe.Pointer.LoadWord(p));
    });
    @try(name + ": load live"u8, [GoFunc("each.func3")] () => at(atomic.LoadPointer(p)));
    @try(name + ": store nil"u8, [GoFunc("each.func4")] () => {
        atomic.StorePointer(p, nil);
        return @unsafe.Pointer.LoadWord(p) == nil;
    });
    var twoʗ1 = two;
    @try(name + ": swap over nil"u8, [GoFunc("each.func5")] () => {
        @unsafe.Pointer old = atomic.SwapPointer(p, @unsafe.Pointer.FromPinnedBox(twoʗ1));
        return fmt.Sprint(old == nil, at(@unsafe.Pointer.LoadWord(p)));
    });
    @try(name + ": swap to nil"u8, [GoFunc("each.func6")] () => {
        @unsafe.Pointer old = atomic.SwapPointer(p, nil);
        return fmt.Sprint(at(old), @unsafe.Pointer.LoadWord(p) == nil);
    });
    var oneʗ2 = one;
    @try(name + ": cas from nil"u8, [GoFunc("each.func7")] () => {
        var ok = atomic.CompareAndSwapPointer(p, nil, @unsafe.Pointer.FromPinnedBox(oneʗ2));
        return fmt.Sprint(ok, at(@unsafe.Pointer.LoadWord(p)));
    });
    var twoʗ2 = two;
    @try(name + ": cas miss"u8, [GoFunc("each.func8")] () => {
        var ok = atomic.CompareAndSwapPointer(p, nil, @unsafe.Pointer.FromPinnedBox(twoʗ2));
        return fmt.Sprint(ok, at(@unsafe.Pointer.LoadWord(p)));
    });
    var oneʗ3 = one;
    @try(name + ": cas to nil"u8, [GoFunc("each.func9")] () => {
        var ok = atomic.CompareAndSwapPointer(p, @unsafe.Pointer.FromPinnedBox(oneʗ3), nil);
        return fmt.Sprint(ok, @unsafe.Pointer.LoadWord(p) == nil);
    });
}

partial struct table /*map[@string, nint]*/;

partial struct cell {
    internal @unsafe.Pointer p;
    internal nint n;
}

partial struct nodePtr /*ж<node>*/;

internal static void deferStore(ж<ж<node>> p, @unsafe.Pointer w) { GoFrame ᒐ = default; try {
    defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), p, @unsafe.Pointer.To<node>(w), ref ᒐ);
    w = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object storedˢ = (@string)"stored"u8;

internal static void main() {
    ref var ap = ref heap<@unsafe.Pointer>(out var Ꮡap);
    each("local", Ꮡap);
    each("new", @new<@unsafe.Pointer>());
    each("global", ᏑglobalUp);
    var h = Ꮡ(new holder());
    each("field", h.Ꮡup);
    var s = new slice<@unsafe.Pointer>(2);
    each("element", Ꮡ(s, 1));
    ref var a = ref heap(new array<@unsafe.Pointer>(2), out var Ꮡa);
    each("array element", Ꮡa.at<@unsafe.Pointer>(1));

    ref var np = ref heap<ж<node>>(out var Ꮡnp);
    @try("*node local: load nil", [GoFunc("main.func1")] () => atomic.LoadPointer(Ꮡnp) == nil);
    @try("*node local: store over nil", [GoFunc("main.func2")] () => {
        atomic.StorePointer(Ꮡnp, Ꮡ(new node(3)));
        return Ꮡnp.ValueSlot.n;
    });
    @try("*node local: load live", [GoFunc("main.func3")] () => atomic.LoadPointer(Ꮡnp) != nil);
    @try("*node local: store nil", [GoFunc("main.func4")] () => {
        atomic.StorePointer(Ꮡnp, nil);
        return Ꮡnp.ValueSlot == nil;
    });
    @try("*node global: load nil", [GoFunc("main.func5")] () => atomic.LoadPointer(ᏑglobalNp) == nil);
    @try("*node global: store over nil", [GoFunc("main.func6")] () => {
        atomic.StorePointer(ᏑglobalNp, Ꮡ(new node(4)));
        return globalNp.n;
    });
    var hʗ1 = h;
    @try("*node field: load nil", [GoFunc("main.func7")] () => atomic.LoadPointer(hʗ1.Ꮡnp) == nil);
    var hʗ2 = h;
    @try("*node field: store over nil", [GoFunc("main.func8")] () => {
        atomic.StorePointer(hʗ2.Ꮡnp, Ꮡ(new node(5)));
        return hʗ2.np.n;
    });
    @try("*node local: swap over nil", [GoFunc("main.func9")] () => {
        @unsafe.Pointer old = atomic.SwapPointer(Ꮡnp, Ꮡ(new node(6)));
        return fmt.Sprint(old == nil, Ꮡnp.ValueSlot.n);
    });
    np = default;
    @try("*node local: cas from nil", [GoFunc("main.func10")] () => {
        var ok = atomic.CompareAndSwapPointer(Ꮡnp, nil, Ꮡ(new node(7)));
        return fmt.Sprint(ok, Ꮡnp.ValueSlot.n);
    });

    ref var tp = ref heap(new atomic.Pointer<node>(), out var Ꮡtp);
    @try("Pointer[node]: load nil", [GoFunc("main.func11")] () => Ꮡtp.Load() == nil);
    @try("Pointer[node]: store, swap", [GoFunc("main.func12")] () => {
        Ꮡtp.Store(Ꮡ(new node(8)));
        var old = Ꮡtp.Swap(nil);
        var evalᴛ1 = Ꮡtp.Load();
        return fmt.Sprint(old.n, evalᴛ1 == nil);
    });

    ж<@unsafe.Pointer> none = default;
    var noneʗ1 = none;
    @try("nil address: load", [GoFunc("main.func13")] () => @unsafe.Pointer.OrTypedNil(atomic.LoadPointer(noneʗ1)));
    var noneʗ2 = none;
    @try("nil address: store", [GoFunc("main.func14")] () => {
        atomic.StorePointer(noneʗ2, @unsafe.Pointer.FromPinnedBox(Ꮡ(new node(9))));
        return storedˢ;
    });
    var noneʗ3 = none;
    @try("nil address: swap", [GoFunc("main.func15")] () => @unsafe.Pointer.OrTypedNil(atomic.SwapPointer(noneʗ3, @unsafe.Pointer.FromPinnedBox(Ꮡ(new node(9))))));
    var noneʗ4 = none;
    @try("nil address: cas", [GoFunc("main.func16")] () => atomic.CompareAndSwapPointer(noneʗ4, nil, @unsafe.Pointer.FromPinnedBox(Ꮡ(new node(9)))));
    var noneʗ5 = none;
    @try("nil address: read", [GoFunc("main.func17")] () => @unsafe.Pointer.OrTypedNil(@unsafe.Pointer.LoadWord(noneʗ5)));

    np = Ꮡ(new node(12));
    @try("*node local: load passed on", [GoFunc("main.func18")] () => at(atomic.LoadPointer(Ꮡnp)));
    @try("*node local: swap old passed on", [GoFunc("main.func19")] () => {
        @unsafe.Pointer old = atomic.SwapPointer(Ꮡnp, Ꮡ(new node(13)));
        return fmt.Sprint(at(old), Ꮡnp.ValueSlot.n);
    });
    @unsafe.Pointer cur = @unsafe.Pointer.FromPinnedBox(np);
    @try("*node local: cas hit by variable", [GoFunc("main.func20")] () => {
        var ok = atomic.CompareAndSwapPointer(Ꮡnp, @unsafe.Pointer.To<node>(cur), Ꮡ(new node(14)));
        return fmt.Sprint(ok, Ꮡnp.ValueSlot.n);
    });
    @try("*node local: cas miss by variable", [GoFunc("main.func21")] () => {
        var ok = atomic.CompareAndSwapPointer(Ꮡnp, @unsafe.Pointer.To<node>(cur), nil);
        return fmt.Sprint(ok, Ꮡnp.ValueSlot.n);
    });
    @unsafe.Pointer w = @unsafe.Pointer.FromPinnedBox(Ꮡ(new node(15)));
    @try("*node local: store variable", [GoFunc("main.func22")] () => {
        atomic.StorePointer(Ꮡnp, @unsafe.Pointer.To<node>(w));
        return Ꮡnp.ValueSlot.n;
    });
    @try("*node local: cas to nil", [GoFunc("main.func23")] () => {
        var ok = atomic.CompareAndSwapPointer(Ꮡnp, @unsafe.Pointer.To<node>(w), nil);
        return fmt.Sprint(ok, Ꮡnp.ValueSlot == nil);
    });

    @try("plain: local", [GoFunc("main.func24")] () => {
        ref var q = ref heap<ж<node>>(out var Ꮡq);
        q = Ꮡ(new node(16));
        return q.n;
    });
    @try("plain: local nil", [GoFunc("main.func25")] () => {
        ref var q = ref heap<ж<node>>(Ꮡ(new node(17)), out var Ꮡq);
        q = nil;
        return q == nil;
    });
    @try("plain: local variable", [GoFunc("main.func26")] () => {
        ref var q = ref heap<ж<node>>(out var Ꮡq);
        q = @unsafe.Pointer.To<node>(w);
        return q.n;
    });
    var hʗ3 = h;
    @try("plain: field", [GoFunc("main.func27")] () => {
        hʗ3.np = Ꮡ(new node(18));
        return hʗ3.np.n;
    });
    @try("plain: global", [GoFunc("main.func28")] () => {
        globalNp = Ꮡ(new node(19));
        return globalNp.n;
    });
    @try("plain: element", [GoFunc("main.func29")] () => {
        var e = new slice<ж<node>>(2);
        e[1] = Ꮡ(new node(20));
        return e[1].n;
    });
    @try("plain: through pointer", [GoFunc("main.func30")] () => {
        ref var q = ref heap<ж<node>>(out var Ꮡq);
        var pq = Ꮡq;
        pq.ValueSlot = Ꮡ(new node(21));
        return q.n;
    });
    @try("plain: uintptr", [GoFunc("main.func31")] () => {
        ref var u = ref heap(new uintptr(), out var Ꮡu);
        u = (uintptr)w;
        return u != 0;
    });
    @try("plain: uintptr nil", [GoFunc("main.func32")] () => {
        ref var u = ref heap<uintptr>((uintptr)1, out var Ꮡu);
        u = 0;
        return u == 0;
    });

    @try("plain: through pointer live", [GoFunc("main.func33")] () => {
        ref var q = ref heap<ж<node>>(Ꮡ(new node(22)), out var Ꮡq);
        var pq = Ꮡq;
        pq.ValueSlot = Ꮡ(new node(23));
        return q.n;
    });
    @try("plain: through pointer nil", [GoFunc("main.func34")] () => {
        ref var q = ref heap<ж<node>>(Ꮡ(new node(24)), out var Ꮡq);
        var pq = Ꮡq;
        pq.ValueSlot = nil;
        return q == nil;
    });
    @try("map: store nil", [GoFunc("main.func35")] () => {
        ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
        m = default;
        return m == nil;
    });
    @try("map: store another map's word", [GoFunc("main.func36")] () => {
        ref var m2 = ref heap<map<@string, nint>>(new map<@string, nint>{["b"] = 2}, out var Ꮡm2);
        ref var m3 = ref heap<map<@string, nint>>(new map<@string, nint>{}, out var Ꮡm3);
        m3 = m2;
        m2["c"] = 3;
        return fmt.Sprint(m3["b"], m3["c"]);
    });
    @try("map: through pointer nil", [GoFunc("main.func37")] () => {
        ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
        var pm = Ꮡm;
        pm.ValueSlot = default;
        return m == nil;
    });
    @try("named map: store nil", [GoFunc("main.func38")] () => {
        ref var m = ref heap<table>(out var Ꮡm);

        m = new table(new map<@string, nint>{["a"] = 1});
        m = default;
        return m == nil;
    });
    @try("chan: store nil", [GoFunc("main.func39")] () => {
        ref var c = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡc);
        c = default;
        return c == nil;
    });
    @try("chan: store another chan's word", [GoFunc("main.func40")] () => {
        ref var c1 = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡc1);
        ref var c2 = ref heap<channel<nint>>(out var Ꮡc2);
        c2 = c1;
        c1.ᐸꟷ(4);
        return ᐸꟷ(c2);
    });
    @try("func: store nil", [GoFunc("main.func41")] () => {
        ref var f = ref heap<Func<nint>>([GoFunc("main.func41.1")] nint () => 1, out var Ꮡf);
        f = @unsafe.Pointer.FuncOfWord<Func<nint>>(default);
        return f == nil;
    });
    @try("uintptr: through pointer", [GoFunc("main.func42")] () => {
        ref var u = ref heap(new uintptr(), out var Ꮡu);
        var pu = Ꮡu;
        pu.Value = (uintptr)w;
        return u != 0;
    });
    @try("map: another map's word through pointers", [GoFunc("main.func43")] () => {
        ref var m2 = ref heap<map<@string, nint>>(new map<@string, nint>{["b"] = 2}, out var Ꮡm2);
        ref var m3 = ref heap<map<@string, nint>>(out var Ꮡm3);
        var (p2, p3) = (Ꮡm2, Ꮡm3);
        p3.ValueSlot = p2.ValueSlot;
        return m3["b"];
    });
    @try("plain: a for loop's post statement", [GoFunc("main.func44")] () => {
        ref var q = ref heap<ж<node>>(out var Ꮡq);
        for (nint i = 0; i < 1; q = @unsafe.Pointer.To<node>(w)) {
            i++;
        }
        return q.n;
    });
    @try("*node through pointer: deferred store of a variable", [GoFunc("main.func45")] () => {
        ref var q = ref heap<ж<node>>(out var Ꮡq);
        deferStore(Ꮡq, w);
        return q.n;
    });
    @try("literal: a nil variable by position", [GoFunc("main.func46")] () => {
        @unsafe.Pointer z = default;
        var c = new cell(z, 2);
        var cs = slice<cell>([new(z, 3), new(w, 4)]);
        return fmt.Sprint(c.p == nil, c.n, cs[0].p == nil, at(cs[1].p));
    });
    @try("named pointer: load", [GoFunc("main.func47")] () => {
        ref var q = ref heap<nodePtr>(out var Ꮡq);
        var isNil = atomic.LoadPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox<node>(q))) == nil;
        q = Ꮡ(new node(25));
        return fmt.Sprint(isNil, at(atomic.LoadPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox<node>(q)))));
    });
}

} // end main_package
