namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using @unsafe = unsafe_package;
using weak = weak_package;
using go.sync;

partial class main_package {

partial struct emb {
    internal array<byte> key = new(16);
}

partial struct inner {
    internal nint n;
    internal array<byte> buf = new(32);
}

partial struct obj {
    internal @string name;
    internal array<byte> buf = new(64);
    internal inner @in;
    internal array<array<int32>> rows = new(2, () => new(4));
    internal nint n;
    /*embed*/ internal emb emb;
}

partial struct block /*[64]byte*/;

partial struct self {
    internal @string name;
    internal array<byte> buf = new(64);
    internal /*[64]*/ ж<array<byte>> q;
}

internal static UntypedInt count => 10;

internal static readonly ж<atomic.Int64> Ꮡfinalized = new StaticBox<atomic.Int64>(default(atomic.Int64));
internal static ref atomic.Int64 finalized => ref ((StaticBox<atomic.Int64>)Ꮡfinalized).ValueSlot;
internal static readonly ж<atomic.Int64> Ꮡcleaned = new StaticBox<atomic.Int64>(default(atomic.Int64));
internal static ref atomic.Int64 cleaned => ref ((StaticBox<atomic.Int64>)Ꮡcleaned).ValueSlot;
internal static slice<Func<bool>> weaks;
internal static slice<uintptr> numbers;
internal static slice<slice<byte>> kept;
internal static slice<slice<int32>> rowsKept;
internal static slice<ж<obj>> back;
internal static slice<slice<byte>> junk;

internal static @string state() {
    nint dead = 0;
    foreach (var (_, isNil) in range(weaks)) {
        if (isNil()) {
            dead++;
        }
    }
    return fmt.Sprint(Ꮡfinalized.Load(), " finalized, ", Ꮡcleaned.Load(), " cleaned, ", dead, " weak pointers nil");
}

internal static void collect(nint n) {
    for (nint i = 0; i < n; i++) {
        runtime.GC();
        time.Sleep(time.Millisecond);
    }
}

internal static @string settle(@string before) {
    for (nint i = 0; i < 200 && state() == before; i++) {
        collect(1);
    }
    collect(4);
    return state();
}

partial struct step {
    internal @string name;
    internal Action<ж<obj>> f;
}

[GoLazy] partial class lazyᴛaddresses { internal static slice<step> addresses = new step[]{
    new("none", [GoFunc("init.func1")] (ж<obj> o) => {
    }),
    new("buf", [GoFunc("init.func2")] (ж<obj> o) => {
        numbers = append(numbers, (uintptr)o.Ꮡbuf);
    }),
    new("three", [GoFunc("init.func3")] (ж<obj> o) => {
        numbers = append(numbers, (uintptr)o.Ꮡin.Ꮡbuf, (uintptr)o.of(obj.Ꮡkey), (uintptr)o.Ꮡemb.Ꮡkey,
            (uintptr)o.Ꮡrows, (uintptr)o.at(obj.Ꮡrows, 1), (uintptr)o.Ꮡbuf);
    }),
    new("converted", [GoFunc("init.func4")] (ж<obj> o) => {
        @unsafe.ArrayPointer<uint64>.Of(o.Ꮡbuf, 8).ElementRef(1) = 5;
    })
}.slice(); }

[GoLazy] partial class lazyᴛends { internal static slice<step> ends = new step[]{
    new("finalizer", [GoFunc("init.func5")] (ж<obj> o) => {
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("init.func5.1")] (ж<obj> _) => {
            Ꮡfinalized.Add(1);
        });
    }),
    new("cleanup", [GoFunc("init.func6")] (ж<obj> o) => {
        runtime.AddCleanup(o, [GoFunc("init.func6.1")] (nint _) => {
            Ꮡcleaned.Add(1);
        }, 1);
    }),
    new("both", [GoFunc("init.func7")] (ж<obj> o) => {
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("init.func7.1")] (ж<obj> _) => {
            Ꮡfinalized.Add(1);
        });
        runtime.AddCleanup(o, [GoFunc("init.func7.2")] (nint _) => {
            Ꮡcleaned.Add(1);
        }, 1);
    }),
    new("weak", [GoFunc("init.func8")] (ж<obj> o) => {
        ref var w = ref heap<weak.Pointer<obj>>(out var Ꮡw);
        w = weak.Make<obj>(o);
        ref var b = ref heap<weak.Pointer<array<byte>>>(out var Ꮡb);
        b = weak.Make<array<byte>>(o.Ꮡbuf);
        ref var e = ref heap<weak.Pointer<byte>>(out var Ꮡe);
        e = weak.Make<byte>(o.at(obj.Ꮡbuf, 3));
        var wʗ1 = w;

        var bʗ1 = b;

        var eʗ1 = e;
        weaks = append(weaks, [GoFunc("init.func8.1")] () => wʗ1.Value() == nil, [GoFunc("init.func8.2")] () => bʗ1.Value() == nil, [GoFunc("init.func8.3")] () => eʗ1.Value() == nil);
    })
}.slice(); }

internal static partial void makeObjects(step address, step end, bool addressFirst, bool Δslice) {
    for (nint i = 0; i < count; i++) {
        var o = Ꮡ(new obj(name: "o"));
        if (addressFirst) {
            address.f(o);
        }
        end.f(o);
        if (!addressFirst) {
            address.f(o);
        }
        if (Δslice) {
            kept = append(kept, o.buf[2..9]);
        }
    }
}

internal static partial void dropSlices() {
    nint n = 0;
    foreach (var (_, s) in range(kept)) {
        n += len(s);
    }
    kept = default;
    if (n != (nint)(7 * count)) {
        fmt.Println("slices", n);
    }
}

internal static void reset() {
    Ꮡfinalized.Store(0);
    Ꮡcleaned.Store(0);
    (weaks, numbers) = (default, default);
}

internal static void objects() {
    foreach (var (_, end) in range(ends)) {
        foreach (var (_, address) in range(addresses)) {
            foreach (var (_, first) in range(slice<bool>([true, false]))) {
                reset();
                makeObjects(address, end, first, false);
                fmt.Println(end.name, address.name, first, "|", settle("0 finalized, 0 cleaned, 0 weak pointers nil"));
                reset();
                makeObjects(address, end, first, true);
                collect(4);
                @string held = state();
                dropSlices();
                fmt.Println(end.name, address.name, first, "|", held, "|", settle(held));
            }
        }
    }
}

internal static void watch<T>(weak.Pointer<T> w) {
    var wʗ1 = w;
    weaks = append(weaks, [GoFunc("watch[...].func1")] () => wʗ1.Value() == nil);
}

internal static partial void makeRows(bool rowFirst, bool addressFirst, bool sliceOfRow) {
    for (nint i = 0; i < count; i++) {
        var o = Ꮡ(new obj(name: "r"));
        var oʗ1 = o;
        [GoFunc("makeRows.func1")] void address() {
            numbers = append(numbers, (uintptr)oʗ1.at(obj.Ꮡrows, 1), (uintptr)oʗ1.Ꮡbuf);
        }
        var oʗ2 = o;
        [GoFunc("makeRows.func2")] void row() {
            watch(weak.Make<array<int32>>(oʗ2.at(obj.Ꮡrows, 1)));
            runtime.AddCleanup(oʗ2.at(obj.Ꮡrows, 1), [GoFunc("makeRows.func2.1")] (nint _) => {
                Ꮡcleaned.Add(1);
            }, 1);
        }
        if (addressFirst) {
            address();
        }
        if (rowFirst) {
            row();
        }
        watch(weak.Make<obj>(o));
        runtime.AddCleanup(o, [GoFunc("makeRows.func3")] (nint _) => {
            Ꮡcleaned.Add(100);
        }, 1);
        if (!rowFirst) {
            row();
        }
        if (!addressFirst) {
            address();
        }
        if (sliceOfRow) {
            rowsKept = append(rowsKept, o.rows[1][1..3]);
        } else {
            kept = append(kept, o.buf[2..9]);
        }
    }
}

internal static partial void dropRows() {
    nint n = 0;
    foreach (var (_, s) in range(rowsKept)) {
        n += len(s);
    }
    rowsKept = default;
    if (n != (nint)(2 * count)) {
        fmt.Println("rows", n);
    }
}

internal static void rows() {
    for (nint i = 0; i < 8; i++) {
        reset();
        makeRows((i & 1) != 0, (i & 2) != 0, (i & 4) != 0);
        collect(4);
        @string held = state();
        if ((i & 4) != 0) {
            dropRows();
        } else {
            dropSlices();
        }
        fmt.Println("rows", i, "|", held, "|", settle(held));
    }
}

internal static partial void makeArrays() {
    for (nint i = 0; i < count; i++) {
        var (a, b) = (Ꮡ(new array<byte>(64)), @new<block>());
        numbers = append(numbers, (uintptr)a, (uintptr)b);
        runtime.SetFinalizer(a.OrTypedNil(64L), [GoFunc("makeArrays.func1")] ([GoArrayDims(64)] ж<array<byte>> _) => {
            Ꮡfinalized.Add(1);
        });
        runtime.SetFinalizer(b.OrTypedNil(64L), [GoFunc("makeArrays.func2")] (ж<block> _) => {
            Ꮡfinalized.Add(1);
        });
        ref var w = ref heap<weak.Pointer<block>>(weak.Make<block>(@new<block>()), out var Ꮡw);
        var c = Ꮡ(new array<byte>(64));
        ref var v = ref heap<weak.Pointer<array<byte>>>(weak.Make<array<byte>>(c), out var Ꮡv);
        numbers = append(numbers, (uintptr)c);
        var wʗ1 = w;

        var vʗ1 = v;
        weaks = append(weaks, [GoFunc("makeArrays.func3")] () => wʗ1.Value() == nil, [GoFunc("makeArrays.func4")] () => vʗ1.Value() == nil);
    }
}

internal static partial void makeSelves() {
    for (nint i = 0; i < count; i++) {
        var x = Ꮡ(new self(name: "x"));
        x.q = Ꮡ(array<byte>.Alias(x.buf[..], 64));
        numbers = append(numbers, (uintptr)x.q);
        runtime.SetFinalizer(x.OrTypedNil(), [GoFunc("makeSelves.func1")] (ж<self> _) => {
            Ꮡfinalized.Add(1);
        });
    }
}

internal static partial uintptr number(ж<obj> o) { return (uintptr)o.Ꮡbuf; }

internal static partial (slice<byte>, weak.Pointer<obj>, weak.Pointer<array<byte>>) sliced() {
    var o = Ꮡ(new obj(name: "s", n: 7));
    o.buf[5] = 9;
    number(o);
    return (o.buf[..], weak.Make<obj>(o), weak.Make<array<byte>>(o.Ꮡbuf));
}

internal static partial @string look(weak.Pointer<obj> w, weak.Pointer<array<byte>> b) {
    var (o, p) = (w.Value(), b.Value());
    if (o == nil || p == nil) {
        return fmt.Sprint(o == nil, p == nil);
    }
    number(o);
    o.n++;
    var evalᴛ1 = p == o.Ꮡbuf;
    var evalᴛ2 = weak.Make<obj>(o);
    var evalᴛ3 = w == evalᴛ2;
    var evalᴛ4 = weak.Make<array<byte>>(o.Ꮡbuf);
    return fmt.Sprint(o.name, o.n, o.buf[5], evalᴛ1, evalᴛ3, b == evalᴛ4);
}

internal static partial (weak.Pointer<obj>, weak.Pointer<array<byte>>) looks() {
    var (s, w, b) = sliced();
    for (nint i = 0; i < 5; i++) {
        runtime.GC();
        fmt.Println(look(w, b), s[5]);
    }
    return (w, b);
}

internal static partial bool steady(weak.Pointer<obj> w, weak.Pointer<array<byte>> b) {
    var o = w.Value();
    if (o == nil || b.Value() == nil) {
        return false;
    }
    var n = number(o);
    var j = new slice<byte>(100);
    runtime.Gosched();
    var same = n == number(o) && ~@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(o.Ꮡbuf), 5)) == 9;
    runtime.KeepAlive(o.OrTypedNil());
    runtime.KeepAlive(j);
    return same;
}

internal static partial void busy() {
    ref var group = ref heap(new Δsync.WaitGroup(), out var Ꮡgroup);
    ref var wrong = ref heap(new atomic.Int64(), out var Ꮡwrong);
    var stop = new channel<bool>(0);
    ref var w = ref heap<weak.Pointer<obj>>(out var Ꮡw);
    ref var b = ref heap<weak.Pointer<array<byte>>>(out var Ꮡb);
    (var s, w, b) = sliced();
    for (nint g = 0; g < 3; g++) {
        Ꮡgroup.Add(1);
        var bʗ1 = b;
        var stopʗ1 = stop;
        var wʗ1 = w;
        goǃ([GoFunc("busy.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡgroup.Done, ref ᒐ);
            for (;;) {
                var stopᴛ1 = stopʗ1;
                switch (builtin.trySelect(ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
                case 0 when stopᴛ1.ꟷᐳ(out _): {
                    return;
                }
                default: {
                    break;
                }}
                if (!steady(wʗ1, bʗ1)) {
                    Ꮡwrong.Add(1);
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    for (nint i = 0; i < 50; i++) {
        runtime.GC();
    }
    close(stop);
    Ꮡgroup.Wait();
    fmt.Println("read while collecting:", Ꮡwrong.Load(), "wrong", s[5]);
}

internal static void again(ж<obj> o) {
    if (Ꮡfinalized.Add(1) >= 5) {
        return;
    }
    number(o);
    runtime.SetFinalizer(o.OrTypedNil(), again);
}

internal static partial weak.Pointer<obj> makeAgain() {
    var o = Ꮡ(new obj(name: "again"));
    number(o);
    runtime.SetFinalizer(o.OrTypedNil(), again);
    return weak.Make<obj>(o);
}

internal static partial weak.Pointer<obj> makeBack() {
    var o = Ꮡ(new obj(name: "back"));
    number(o);
    runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("makeBack.func1")] (ж<obj> oΔ1) => {
        back = append(back, oΔ1);
        Ꮡfinalized.Add(1);
    });
    return weak.Make<obj>(o);
}

internal static partial (slice<byte>, weak.Pointer<obj>) takeBack(weak.Pointer<obj> old) {
    var o = back[0];
    back = default;
    number(o);
    var w = weak.Make<obj>(o);
    fmt.Println("a new weak pointer:", w.Value() == o, w == old, w == weak.Make<obj>(o));
    return (o.buf[..], w);
}

internal static partial weak.Pointer<obj> heldAgain(weak.Pointer<obj> old) {
    var (s, w) = takeBack(old);
    collect(4);
    fmt.Println("held by a slice:", w.Value() != nil, old.Value() == nil, s[5]);
    return w;
}

internal static partial (/*[64]*/ ж<array<byte>>, uintptr) makeView() {
    var o = Ꮡ(new obj(name: "v"));
    runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("makeView.func1")] (ж<obj> _) => {
        Ꮡfinalized.Add(1);
    });
    number(o);
    var q = Ꮡ(array<byte>.Alias(o.buf[..], 64));
    return (q, (uintptr)q);
}

internal static partial void view() {
    var (q, n) = makeView();
    collect(3);
    for (nint i = 0; i < 1000; i++) {
        junk = append(junk, new slice<byte>(64));
    }
    collect(3);
    fmt.Println("a pointer to the array:", n == (uintptr)q, Ꮡfinalized.Load());
    runtime.KeepAlive(q.OrTypedNil(64L));
}

internal static void main() {
    objects();
    rows();

    @string none = "0 finalized, 0 cleaned, 0 weak pointers nil";
    reset();
    makeArrays();
    fmt.Println("arrays |", settle(none));
    reset();
    makeSelves();
    fmt.Println("a pointer in the object |", settle(none));

    var (w, b) = looks();
    collect(4);
    fmt.Println(look(w, b));
    busy();

    reset();
    var wa = makeAgain();
    for (nint i = 0; i < 500 && Ꮡfinalized.Load() < 5; i++) {
        collect(1);
    }
    collect(4);
    fmt.Println("set again:", Ꮡfinalized.Load(), wa.Value() == nil);

    reset();
    var wb = makeBack();
    fmt.Println("brought back |", settle(none), "|", len(back), wb.Value() == nil);
    w = heldAgain(wb);
    collect(4);
    fmt.Println("gone:", w.Value() == nil);

    reset();
    view();
    fmt.Println("no pointer |", settle(none));
}

} // end main_package
