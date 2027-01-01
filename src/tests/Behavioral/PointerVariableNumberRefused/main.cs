namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using sync;

partial class main_package {

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) { return p; }

internal static Func<@unsafe.Pointer, @unsafe.Pointer> hide = noescape;

internal static ж<T> typed<T>(ж<T> p) { return p; }

partial struct node {
    internal int64 v;
}

partial struct holder {
    internal uintptr w;
    internal @unsafe.Pointer p;
    internal ж<node> n;
}

partial struct field {
    internal int64 n;
    internal @unsafe.Pointer p;
    internal @string s;
}

internal static readonly ж<@unsafe.Pointer> Ꮡglobal = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
internal static ref @unsafe.Pointer global => ref ((StaticBox<@unsafe.Pointer>)Ꮡglobal).ValueSlot;

internal static void collect() {
    foreach (var _ᴛ1 in range(3)) {
        runtime.GC();
    }
}

internal static partial void sure(@string name, Func<bool> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("sure.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "right or refused:", true);
        }
    }, ref ᒐ);
    fmt.Println(name, "right or refused:", f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static int64 value(@unsafe.Pointer w) { return ~@unsafe.Pointer.To<int64>(w); }

internal static partial void main() {
    ref var a1 = ref heap<int64>(out var Ꮡa1);
    a1 = (int64)11;
    ref var a2 = ref heap<int64>(out var Ꮡa2);
    a2 = (int64)12;
    ref var x = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡa1), out var Ꮡx);
    sure("one expression", [GoFunc("main.func1")] () => value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromBox(Ꮡx)))) == 11);
    sure("the pointer kept", [GoFunc("main.func2")] () => {
        @unsafe.Pointer pΔ1 = (@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromBox(Ꮡx);
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ1))) == 11;
    });
    sure("noescape kept", [GoFunc("main.func3")] () => {
        @unsafe.Pointer pΔ2 = noescape(@unsafe.Pointer.FromBox(Ꮡx));
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ2))) == 11;
    });
    sure("func value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(hide(@unsafe.Pointer.FromBox(Ꮡx))))) == 11);
    sure("the number kept", [GoFunc("main.func5")] () => {
        var u = (uintptr)@unsafe.Pointer.FromBox(Ꮡx);
        runtime.GC();
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)u))) == 11;
    });
    ref var i = ref heap<ж<int64>>(out var Ꮡi);
    i = Ꮡa1;
    ref var n = ref heap<ж<node>>(out var Ꮡn);
    n = Ꮡ(new node(21));
    sure("a *int64", [GoFunc("main.func6")] () => {
        @unsafe.Pointer pΔ3 = noescape(@unsafe.Pointer.FromBox(Ꮡi));
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ3))) == 11;
    });
    sure("a *node", [GoFunc("main.func7")] () => {
        @unsafe.Pointer pΔ4 = noescape(@unsafe.Pointer.FromBox(Ꮡn));
        return (@unsafe.Pointer.To<node>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ4)))).v == 21;
    });
    var h = Ꮡ(new holder(1, x, n));
    var hʗ1 = h;
    sure("a field", [GoFunc("main.func8")] () => {
        @unsafe.Pointer pΔ5 = noescape(@unsafe.Pointer.FromBox(hʗ1.Ꮡp));
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ5))) == 11;
    });
    var es = slice<@unsafe.Pointer>([x, x, x]);
    var esʗ1 = es;
    sure("an element", [GoFunc("main.func9")] () => {
        @unsafe.Pointer pΔ6 = noescape(@unsafe.Pointer.FromBox(Ꮡ(esʗ1, 1)));
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ6))) == 11;
    });
    global = x;
    sure("a global", [GoFunc("main.func10")] () => {
        @unsafe.Pointer pΔ7 = noescape(@unsafe.Pointer.FromBox(Ꮡglobal));
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ7))) == 11;
    });
    sure("atomic load", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => value(atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>(hide(@unsafe.Pointer.FromBox(Ꮡx))))) == 11);
    foreach (var (_, between) in range(new Action[]{[GoFunc("main.func12")] () => {
    }, collect}.slice())) {
        var f = Ꮡ(new field(7, x, "s"));
        @unsafe.Pointer pΔ8 = (@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromBox(f.Ꮡp);
        var qΔ1 = @unsafe.Pointer.To<@unsafe.Pointer>(pΔ8);
        between();
        sure("through the load", [GoFunc("main.func13")] () => {
            (@unsafe.Pointer.To<int64>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ8)))).Value = 9;
            return Ꮡa1.Value == 9;
        });
        a1 = 11;
        var fʗ1 = f;
        sure("a store", [GoFunc("main.func14")] () => {
            @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ8), @unsafe.Pointer.FromPinnedBox(Ꮡa2));
            return value(fʗ1.p) == 12;
        });
        f.p = x;
        var fʗ2 = f;
        sure("a store of a number", [GoFunc("main.func15")] () => {
            @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ8), (@unsafe.Pointer)(uintptr)1234);
            return (uintptr)fʗ2.p == 1234;
        });
        f.p = x;
        var fʗ3 = f;
        sure("a store of nil", [GoFunc("main.func16")] () => {
            @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ8), default);
            return fʗ3.p == nil;
        });
        f.p = x;
        var qʗ1 = qΔ1;
        sure("atomic load of the field", [GoFunc("main.func17")] () => value(atomic.LoadPointer(qʗ1)) == 11);
        var fʗ4 = f;
        var qʗ2 = qΔ1;
        sure("atomic store of nil", [GoFunc("main.func18")] () => {
            atomic.StorePointer(qʗ2, nil);
            return fʗ4.p == nil;
        });
        f.p = x;
        var fʗ5 = f;
        var qʗ3 = qΔ1;
        sure("swap", [GoFunc("main.func19")] () => value(atomic.SwapPointer(qʗ3, nil)) == 11 && fʗ5.p == nil);
        f.p = x;
        var fʗ6 = f;
        var qʗ4 = qΔ1;
        sure("compare and swap", [GoFunc("main.func20")] () => atomic.CompareAndSwapPointer(qʗ4, Ꮡx.ValueSlot, nil) && fʗ6.p == nil);
        f.p = x;
        collect();
        var evalᴛ1 = value(f.p);
        fmt.Println("the field and its neighbours", f.n, evalᴛ1, f.s);
    }
    var hʗ2 = h;
    sure("converted twice", [GoFunc("main.func21")] () => {
        @unsafe.Pointer pΔ9 = (@unsafe.Pointer)(uintptr)(@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromBox(hʗ2.Ꮡp);
        return value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(pΔ9))) == 11;
    });
    sure("the old array of a grown slice", [GoFunc("main.func22")] () => {
        var xs = slice<@unsafe.Pointer>([Ꮡx.ValueSlot, @unsafe.Pointer.FromPinnedBox(Ꮡa2)]);
        var (u, old) = ((uintptr)@unsafe.Pointer.FromBox(Ꮡ(xs, 1)), xs);
        xs = append(xs, (@unsafe.Pointer)(nil), (@unsafe.Pointer)(nil));
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)u), default);
        return old[1] == nil && xs[1] != nil;
    });
    ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
    m = new map<@string, nint>{["a"] = 3};
    ref var c = ref heap<channel<nint>>(out var Ꮡc);
    c = new channel<nint>(4);
    ref var mw = ref heap<@unsafe.Pointer>(out var Ꮡmw);
    mw = ~Ꮡ(@unsafe.Pointer.OfWordValue(m));
    ref var cw = ref heap<@unsafe.Pointer>(out var Ꮡcw);
    cw = ~Ꮡ(@unsafe.Pointer.OfWordValue(c));
    sure("a map's word", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func23")] () => (@unsafe.Pointer.To<map<@string, nint>>(hide(@unsafe.Pointer.FromBox(Ꮡmw)))).Value["a"] == 3);
    sure("a channel's word", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func24")] () => cap(~@unsafe.Pointer.To<channel<nint>>(hide(@unsafe.Pointer.FromBox(Ꮡcw)))) == 4);
    collect();

    fmt.Println("direct", value(~Ꮡx), value(x), value(h.p), value(es[1]), value(global));
    fmt.Println("noescape in one expression", value(@unsafe.Pointer.LoadWord(Ꮡx)));
    var q = Ꮡx;
    fmt.Println("pointer to the variable", value(@unsafe.Pointer.LoadWord(q)), value(atomic.LoadPointer(q)));
    ref var y = ref heap<@unsafe.Pointer>(x, out var Ꮡy);
    q = Ꮡy;
    @unsafe.Pointer.StoreWord(q, @unsafe.Pointer.FromPinnedBox(Ꮡa2));
    fmt.Println("stored", value(y));
    fmt.Println("swapped", value(atomic.SwapPointer(q, @unsafe.Pointer.FromPinnedBox(Ꮡa1))), value(y));
    System.GC.KeepAlive(Ꮡa1);
    fmt.Println("compared", atomic.CompareAndSwapPointer(q, @unsafe.Pointer.FromPinnedBox(Ꮡa2), nil), atomic.CompareAndSwapPointer(q, @unsafe.Pointer.FromPinnedBox(Ꮡa1), @unsafe.Pointer.FromPinnedBox(Ꮡa2)), value(y));
    @unsafe.Pointer.StoreWord(q, default);
    fmt.Println("nil", y == nil);
    [GoFunc("main.func25")] void set(ж<@unsafe.Pointer> qΔ2, @unsafe.Pointer wΔ1) {
        collect();
        @unsafe.Pointer.StoreWord(qΔ2, wΔ1);
    }
    set(h.Ꮡp, @unsafe.Pointer.FromPinnedBox(Ꮡa2));
    set(Ꮡ(es, 2), nil);
    fmt.Println("a field and an element", value(h.p), es[2] == nil);
    fmt.Println("arithmetic in one expression", value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h), /* unsafe.Offsetof(h.p) */ (uintptr)8)))),
        value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromBox(Ꮡ(es, 0)), 8)))));
    fmt.Println("reflect", value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)reflect.ValueOf(h.OrTypedNil()).Elem().Field(1).UnsafeAddr()))),
        value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)reflect.ValueOf(h.Ꮡp).Pointer()))), value(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(reflect.ValueOf(h.Ꮡp).UnsafePointer()))));
    fmt.Println("a generic noescape", value(@unsafe.Pointer.LoadWord(typed(h.Ꮡp))));
    fmt.Println("a *int64 in one expression", value(~Ꮡ(@unsafe.Pointer.FromPinnedBox(i))));

    var w = slice<uintptr>([1, 2, 3]);
    @unsafe.Pointer p = (@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromBox(Ꮡ(w, 1));
    fmt.Println("a word", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p))));
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(hide(@unsafe.Pointer.FromBox(Ꮡ(w, 2)))), default);
    fmt.Println("a word stored", w);
    var @long = new slice<uintptr>(300);
    @long[299] = 6;
    fmt.Println("a word at the end of a slice", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(hide(@unsafe.Pointer.FromBox(Ꮡ(@long, 0))), 299 * 8)))));

    array<slice<@unsafe.Pointer>> others = new(8);
    ref var big = ref heap<slice<uintptr>>(new slice<uintptr>((1 << 16)), out var Ꮡbig);
    big[1] = 11;
    foreach (var round in range(3)) {
        foreach (var iΔ1 in range(len(others))) {
            others[iΔ1] = [x, x];
            hide(@unsafe.Pointer.FromBox(Ꮡ(others[iΔ1], 0)));
        }
        var qΔ3 = @unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)((Ꮡbig.Reinterpret<slice<uintptr>, reflect.SliceHeader>()).Data + 8));
        fmt.Println("a word by the header", round, (uintptr)atomic.LoadPointer(qΔ3), (uintptr)(@unsafe.Pointer.LoadWord(qΔ3)));
        atomic.StorePointer(qΔ3, (@unsafe.Pointer)(uintptr)22);
        var evalᴛ2 = atomic.SwapPointer(qΔ3, (@unsafe.Pointer)(uintptr)23);
        var evalᴛ3 = atomic.CompareAndSwapPointer(qΔ3, (@unsafe.Pointer)(uintptr)23, (@unsafe.Pointer)(uintptr)24);
        fmt.Println(big[1], (uintptr)evalᴛ2, evalᴛ3, big[1]);
        @unsafe.Pointer.StoreWord(qΔ3, (@unsafe.Pointer)(uintptr)11);
        fmt.Println(big[1]);
        hide(@unsafe.Pointer.FromBox(Ꮡ(big, round)));
        collect();
    }

    ref var pair = ref heap<two>(new two(4, 5), out var Ꮡpair);
    ref var b = ref heap(new array<byte>(32), out var Ꮡb);
    b[8] = 5;
    fmt.Println("a word of bytes", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(hide(@unsafe.Pointer.FromPinnedBox(Ꮡb)), 8)))));
    fmt.Println("a word of a struct", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(hide(@unsafe.Pointer.FromBox(Ꮡpair.Ꮡa))))));
    var evalᴛ4 = hide(@unsafe.Pointer.FromPinnedBox(Ꮡm));
    var evalᴛ5 = hide(@unsafe.Pointer.FromPinnedBox(Ꮡc));
    fmt.Println("a map", (@unsafe.Pointer.To<map<@string, nint>>(evalᴛ4)).Value["a"], cap(~@unsafe.Pointer.To<channel<nint>>(evalᴛ5)));
    runtime.KeepAlive(w);
}

partial struct two {
    internal uintptr a, b;
}

} // end main_package
