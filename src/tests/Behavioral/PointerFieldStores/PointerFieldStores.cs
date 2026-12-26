namespace go;

using fmt = fmt_package;
using strings = strings_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using @unsafe = unsafe_package;
using go.sync;

partial class main_package {

partial struct Enum /*num:int32*/;
partial struct word {
    internal @unsafe.Pointer p;
}
partial struct T {
    internal @string pre;
    internal ж<Enum> e;
    internal slice<ж<T>> s;
}

internal static void setT<X>(ref X p, X v) { global::go.golib.GoValueAssign.CopyInto(ref p, v); }
internal static void appT<X>(ref slice<X> p, X v) { p = append(p, v.ΔCopy()); }
internal static void swapT<X>(ref X p, ref X q) { global::go.golib.GoValueAssign.Swap(ref p, ref q); }

internal static void set(ж<ж<int32>> pʗp, ж<int32> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    global::go.golib.HeaderStore.StoreSlot(p, v);
}

internal static (ж<int32>, error) two() {
    ref var v = ref heap<int32>((int32)22, out var Ꮡv);
    return (Ꮡv, default);
}

internal static void setP<P>(P p, ж<int32> v)
    where P : /* ~**int32 */ ICorePointer<P, ж<int32>>
{ p.ValueSlot = v; }

partial struct named /*ж<ж<int32>>*/;

partial struct setter {
    internal ж<ж<int32>> vp;
}

internal static void set⁔(/*this*/ setter s, ж<int32> v) { global::go.golib.HeaderStore.StoreSlot(s.vp, v); }
internal static ж<int32> /*v*/ result(ж<ж<int32>> pʗp) {
    ж<int32> v = default;
    ref var p = ref heap(pʗp, out var Ꮡp);

    v = @new<int32>();
    v.Value = 9;
    global::go.golib.HeaderStore.StoreSlot(p, v);
    return v;
}
internal static void ranged(ж<ж<int32>> pʗp, slice<ж<int32>> vs) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    foreach (var (_, v) in range(vs)) {
        global::go.golib.HeaderStore.StoreSlot(p, v);
    }
}

internal static void captured(ж<ж<int32>> pʗp, ж<int32> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    func([GoFunc("captured.func1")] () => {
        global::go.golib.HeaderStore.StoreSlot(Ꮡp.ValueSlot, v);
    })();
}

internal static void values(ж<slice<word>> pʗp, ж<T> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    global::go.golib.HeaderStore.AppendSlot(p, new word(@unsafe.Pointer.FromPinnedBox(v)), new word());
}

internal static void condition(ж<ж<int32>> pʗp, ж<int32> v) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    global::go.golib.HeaderStore.StoreSlot(p, func([GoFunc("condition.func1")] ж<int32> () => {
        return v;
    })());
}

internal static partial void race() {
    for (nint i = 0; i < 200; i++) {
        var t = Ꮡ(new T());
        ref var won = ref heap(new atomic.Int32(), out var Ꮡwon);
        ref var sum = ref heap(new atomic.Int32(), out var Ꮡsum);
        ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
        var shared = at(t);
        for (nint gᴛ1 = 0; gᴛ1 < 8; gᴛ1++) {
            var g = gᴛ1;
            Ꮡwg.Add(1);
            var sharedʗ1 = shared;
            var tʗ1 = t;
            goǃ([GoFunc("race.func1")] () => { GoFrame ᒐ = default; try {
                defer(Ꮡwg.Done, ref ᒐ);
                ref var e = ref heap<Enum>((Enum)(int32)(g + 1), out var Ꮡe);
                if (atomic.CompareAndSwapPointer(sharedʗ1, nil, @unsafe.Pointer.To<int32>(@unsafe.Pointer.FromPinnedBox(Ꮡe)))) {
                    Ꮡwon.Add(1);
                }
                Ꮡsum.Add((at(tʗ1).ValueSlot).Value);
                _ = (sharedʗ1.ValueSlot).Value;
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        }
        Ꮡwg.Wait();
        if (Ꮡwon.Load() != 1 || Ꮡsum.Load() != 8 * (int32)(t.e.Value)) {
            fmt.Println("race", Ꮡwon.Load(), Ꮡsum.Load(), t.e.Value);
            return;
        }
    }
    fmt.Println("race right");
}

internal static ж<ж<int32>> at(ж<T> t) { return @unsafe.Pointer.To<ж<int32>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t), /* unsafe.Offsetof(t.e) */ (uintptr)16)); }
internal static ж<slice<word>> all(ж<T> t) { return @unsafe.Pointer.To<slice<word>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t), /* unsafe.Offsetof(t.s) */ (uintptr)24)); }

internal static void show(@string name, ref T t) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    if (t.e == nil) {
        fmt.Println(name, "nil", len(t.s));
    } else {
        fmt.Println(name, t.e.Value, len(t.s));
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pin(@string name, @string refusal, Func<bool> works) { GoFrame ᒐ = default; try {
    defer([GoFunc("pin.func1")] () => {
        var r = recover(); if (r != nil) {
            if (strings.Contains(fmt.Sprint(r), refusal)) {
                fmt.Println(name, "ok");
            } else {
                fmt.Println(name, "PANIC", r);
            }
        }
    }, ref ᒐ);
    if (works()) {
        fmt.Println(name, "ok");
    } else {
        fmt.Println(name, "WRONG");
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct kinds {
    internal slice<nint> ints;
    internal @string str;
    internal any any;
}

internal static void refusals() {
    @string lost = "cannot reach the variable";
    @string alone = "cannot be stored alone";
    ref var a = ref heap<int32>(out var Ꮡa);
    a = (int32)1;
    ref var b = ref heap<int32>(out var Ꮡb);
    b = (int32)2;
    pin("generic", lost, [GoFunc("refusals.func1")] () => {
        var t = Ꮡ(new T());
        var vp = at(t);
        setT(ref (vp).DerefOrNull(), Ꮡa);
        return vp.ValueSlot != nil && t.e != nil;
    });
    pin("generic zero", lost, [GoFunc("refusals.func2")] () => {
        ref var e = ref heap<Enum>((Enum)1, out var Ꮡe);
        var t = Ꮡ(new T(e: Ꮡe));
        var vp = at(t);
        setT(ref (vp).DerefOrNull(), (ж<int32>)(nil));
        return vp.ValueSlot == nil && t.e == nil;
    });
    pin("generic swap", lost, [GoFunc("refusals.func3")] () => {
        var (t, u) = (Ꮡ(new T()), Ꮡ(new T()));
        global::go.golib.HeaderStore.StoreSlot(at(t), Ꮡa);
        var (vp, wp) = (at(t), at(u));
        swapT(ref (vp).DerefOrNull(), ref (wp).DerefOrNull());
        return vp.ValueSlot == nil && (wp.ValueSlot).Value == 1 && t.e == nil;
    });
    pin("generic append", lost, [GoFunc("refusals.func4")] () => {
        var t = Ꮡ(new T());
        var sp = all(t);
        appT(ref (sp).DerefOrNull(), new word());
        return len(sp.ValueSlot) == 1 && len(t.s) == 1;
    });
    pin("a type parameter pointer", lost, [GoFunc("refusals.func5")] () => {
        var t = Ꮡ(new T());
        var vp = at(t);
        setP(vp, Ꮡa);
        return vp.ValueSlot != nil && t.e != nil;
    });
    pin("a range target", lost, [GoFunc("refusals.func6")] () => {
        var t = Ꮡ(new T());
        var vp = at(t);
        foreach (var (_, vᴛ1) in range(slice<ж<int32>>([Ꮡa, Ꮡb]))) {
            vp.ValueSlot = vᴛ1;

        }
        return (vp.ValueSlot).Value == 2 && t.e.Value == 2;
    });
    pin("an element", "was stored through it", [GoFunc("refusals.func7")] () => {
        var t = Ꮡ(new T(s: [default]));
        (all(t).ValueSlot)[0] = new word(@unsafe.Pointer.FromPinnedBox(t));
        return len(all(t).ValueSlot) == 1 && t.s[0] == t;
    });
    pin("a pointer of another type", "is not a pointer to a", [GoFunc("refusals.func8")] () => {
        var t = Ꮡ(new T());
        global::go.golib.HeaderStore.StoreSlot(all(t), [new(@unsafe.Pointer.FromPinnedBox(Ꮡa))]);
        return len(t.s) == 1;
    });
    var k = Ꮡ(new kinds(ints: [1, 2], str: "ab", any: Ꮡa));
    var kʗ1 = k;
    [GoFunc("refusals.func9")] ж<@unsafe.Pointer> atΔ1(uintptr offset) => @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(kʗ1), offset));
    var c = slice<byte>("cd"u8);
    var atʗ1 = atΔ1;
    var kʗ2 = k;
    pin("the word of a slice", alone, [GoFunc("refusals.func10")] () => {
        @unsafe.Pointer.StoreWord(atʗ1(/* unsafe.Offsetof(k.ints) */ (uintptr)0), @unsafe.Pointer.FromPinnedBox(Ꮡ(slice<nint>([3, 4]), 0)));
        return kʗ2.ints[0] == 3;
    });
    var atʗ2 = atΔ1;
    var cʗ1 = c;
    var kʗ3 = k;
    pin("the word of a string", alone, [GoFunc("refusals.func11")] () => {
        @unsafe.Pointer.StoreWord(atʗ2(/* unsafe.Offsetof(k.str) */ (uintptr)24), @unsafe.Pointer.FromPinnedBox(Ꮡ(cʗ1, 0)));
        return kʗ3.str == "cd"u8;
    });
    var atʗ3 = atΔ1;
    var kʗ4 = k;
    pin("the word of an interface", "can be compared and not read", [GoFunc("refusals.func12")] () => {
        _ = ~@unsafe.Pointer.To<uintptr>(@unsafe.Pointer.LoadWord(atʗ3(/* unsafe.Offsetof(k.any) */ (uintptr)40)));
        return true;
    });
    var atʗ4 = atΔ1;
    var kʗ5 = k;
    pin("the second word of an interface", "with no address", [GoFunc("refusals.func13")] () => @unsafe.Pointer.LoadWord(atʗ4(/* unsafe.Offsetof(k.any) */ (uintptr)40 + 8)) == @unsafe.Pointer.FromPinnedBox(Ꮡa));
    var atʗ5 = atΔ1;
    var kʗ6 = k;
    pin("an interface's word stored", alone, [GoFunc("refusals.func14")] () => {
        @unsafe.Pointer.StoreWord(atʗ5(/* unsafe.Offsetof(k.any) */ (uintptr)40), default);
        return kʗ6.any == nil;
    });
}

internal partial struct main_h /*dyn*/ {
    internal ж<ж<int32>> p;
}

internal static void main() { GoFrame ᒐ = default; try {
    defer(refusals, ref ᒐ);
    ref var a = ref heap<int32>(out var Ꮡa);
    a = (int32)1;
    ref var b = ref heap<int32>(out var Ꮡb);
    b = (int32)2;
    ref var t = ref heap<ж<T>>(Ꮡ(new T()), out var Ꮡt);
    global::go.golib.HeaderStore.StoreSlot(at(t), Ꮡa);
    show("a call", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    named np = at(t);
    global::go.golib.HeaderStore.StoreSlot(((ж<ж<int32>>)np), Ꮡb);
    show("a named pointer", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    var m = new map<nint, ж<int32>>{[1] = Ꮡb};
    bool ok = default;
    var valᴛ1 = at(t);
    (ж<int32> valᴛ2, ok) = m[1, ꟷ];
    global::go.golib.HeaderStore.StoreSlot(valᴛ1, valᴛ2);
    show("map comma ok", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    any x = Ꮡb;
    var valᴛ3 = at(t);
    (ж<int32> valᴛ4, ok) = x._<ж<int32>>(ᐧ);
    global::go.golib.HeaderStore.StoreSlot(valᴛ3, valᴛ4);
    show("assert comma ok", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    var c = new channel<ж<int32>>(2);
    c.ᐸꟷ(Ꮡa);
    c.ᐸꟷ(Ꮡb);
    var valᴛ5 = at(t);
    (ж<int32> valᴛ6, ok) = ᐸꟷ(c, ꟷ);
    global::go.golib.HeaderStore.StoreSlot(valᴛ5, valᴛ6);
    show("receive comma ok", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    global::go.golib.HeaderStore.StoreSlot(at(t), ᐸꟷ(c));
    show("receive", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    error err = default;
    var valᴛ7 = at(t);
    (ж<int32> valᴛ8, err) = two();
    global::go.golib.HeaderStore.StoreSlot(valᴛ7, valᴛ8);
    show("two results", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    [GoFunc("main.func1")] void f(ж<ж<int32>> q) {
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡb);
    }
    f(at(t));
    show("closure", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    func([GoFunc("main.func2")] (ж<ж<int32>> q) => {
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡa);
    })(at(t));
    show("literal", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    ref var e = ref heap<Enum>((Enum)5, out var Ꮡe);
    atomic.StorePointer(at(t), @unsafe.Pointer.To<int32>(@unsafe.Pointer.FromPinnedBox(Ꮡe)));
    show("atomic", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    fmt.Println(atomic.CompareAndSwapPointer(at(t), nil, @unsafe.Pointer.To<int32>(@unsafe.Pointer.FromPinnedBox(Ꮡe))));
    show("atomic cas", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    var h = new main_h(at(t));
    global::go.golib.HeaderStore.StoreSlot(h.p, Ꮡb);
    show("held in a field", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    var arr = slice<ж<ж<int32>>>([at(t)]);
    global::go.golib.HeaderStore.StoreSlot(arr[0], Ꮡa);
    show("held in a slice", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    defer([GoFunc("main.func3")] (ж<ж<int32>> p) => {
        global::go.golib.HeaderStore.StoreSlot(p, Ꮡa);
        show("deferred", ref (Ꮡt.ValueSlot).DerefOrNull());
    }, at(Ꮡt.ValueSlot), ref ᒐ);
    for (nint i = 0; i < 1; ) {
        var valᴛ9 = at(t);
        ж<int32> valᴛ10;
        (valᴛ10, i) = (Ꮡb, i + 1); global::go.golib.HeaderStore.StoreSlot(valᴛ9, valᴛ10);
    }
    show("for post", ref (t).DerefOrNull());
    global::go.golib.HeaderStore.StoreSlot(at(t), Ꮡa); if (ok) {
        show("if init", ref (t).DerefOrNull());
    }
    global::go.golib.HeaderStore.StoreSlot(at(t), Ꮡb);
    switch (ᐧ) {
    default: {
        show("switch init", ref (t).DerefOrNull());
        break;
    }}

    _ = err;
    t = Ꮡ(new T());
    new setter(at(t)).set(Ꮡa);
    show("a method", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    fmt.Println(result(at(t)) == t.e.Reinterpret<Enum, int32>());
    show("a result", ref (t).DerefOrNull());
    ranged(at(t), [Ꮡa, Ꮡb]);
    show("ranged", ref (t).DerefOrNull());
    captured(at(t), Ꮡa);
    show("captured", ref (t).DerefOrNull());
    condition(at(t), Ꮡb);
    show("condition", ref (t).DerefOrNull());
    t = Ꮡ(new T());
    values(all(t), t);
    show("values", ref (t).DerefOrNull());
    fmt.Println(t.s[0] == t, t.s[1] == nil);
    @unsafe.Pointer old = atomic.SwapPointer(at(t), Ꮡa);
    fmt.Println(old == nil, ~@unsafe.Pointer.To<int32>(atomic.LoadPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~at(t))))));
    old = atomic.SwapPointer(at(t), nil);
    fmt.Println(old == @unsafe.Pointer.FromPinnedBox(Ꮡa), t.e == nil, atomic.CompareAndSwapPointer(at(t), Ꮡa, Ꮡb));
    race();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
