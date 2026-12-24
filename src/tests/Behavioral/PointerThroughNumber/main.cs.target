namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    var x = (uintptr)p;
    return (@unsafe.Pointer)((uintptr)(x ^ 0));
}

partial struct plain {
    internal nint a, b;
}

partial struct node {
    internal @string name;
    internal nint w;
    internal ж<node> next;
    internal uintptr u;
    internal array<int32> arr = new(3);
}

internal static slice<slice<byte>> junk;
internal static slice<slice<ж<node>>> sink;

internal static void move() {
    junk = default;
    foreach (var i in range(3000)) {
        sink = append(sink, new slice<ж<node>>(1 + i % 50));
    }
    sink = default;
    runtime.GC();
    runtime.GC();
}

internal static void kept(@string name, Func<nint, (any, @unsafe.Pointer)> make1) {
    const nint n = 200;
    slice<any> keeps = default;
    slice<@unsafe.Pointer> qs = default;

    foreach (var i in range(n)) {
        junk = append(junk, new slice<byte>(100 + i));
        var (keep, q) = make1(i);
        keeps = append(keeps, keep);
        qs = append(qs, q);
    }

    move();
    move();
    nint wrong = 0;

    foreach (var (i, q) in range(qs)) {
        if (~@unsafe.Pointer.To<int32>(q) != (int32)i) {
            wrong++;
        }

        (@unsafe.Pointer.To<int32>(q)).Value = (int32)(-i);
    }

    runtime.KeepAlive(keeps);
    fmt.Println(name, wrong);
}

internal static void keptPointers() {
    kept("variable", [GoFunc("keptPointers.func1")] (nint i) => {
        ref var v = ref heap<nint>(i, out var Ꮡv);
        return (Ꮡv, noescape(@unsafe.Pointer.FromPinnedBox(Ꮡv)));
    });
    kept("element", [GoFunc("keptPointers.func2")] (nint i) => {
        var v = slice<nint>([0, i]);
        var ᴛ1 = noescape(@unsafe.Pointer.FromPinnedBox(Ꮡ(v, 1)));
        return (v, ᴛ1);
    });
    kept("element, one expression", [GoFunc("keptPointers.func3")] (nint i) => {
        var v = slice<nint>([0, i]);
        var ᴛ2 = (@unsafe.Pointer)(uintptr)Ꮡ(v, 1);
        return (v, ᴛ2);
    });
    kept("element, moved", [GoFunc("keptPointers.func4")] (nint i) => {
        var v = slice<nint>([0, i]);
        var ᴛ3 = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(v, 0)), 8);
        return (v, ᴛ3);
    });
    kept("field of numbers", [GoFunc("keptPointers.func5")] (nint i) => {
        var v = Ꮡ(new plain(1, i));
        return (v.OrTypedNil(), noescape(@unsafe.Pointer.FromPinnedBox(v.Ꮡb)));
    });
    kept("field beside a string", [GoFunc("keptPointers.func6")] (nint i) => {
        var v = Ꮡ(new node(name: "x", w: i));
        return (v.OrTypedNil(), noescape(@unsafe.Pointer.FromPinnedBox(v.Ꮡw)));
    });
    kept("field beside a string, one expression", [GoFunc("keptPointers.func7")] (nint i) => {
        var v = Ꮡ(new node(name: "x", w: i));
        return (v.OrTypedNil(), (@unsafe.Pointer)(uintptr)v.Ꮡw);
    });
    kept("field beside a string, typed", [GoFunc("keptPointers.func8")] (nint i) => {
        var v = Ꮡ(new node(name: "x", w: i));
        var p = v.Ꮡw.Reinterpret<nint, int32>();
        return (v.OrTypedNil(), @unsafe.Pointer.FromPinnedBox(p));
    });
    kept("field of an element", [GoFunc("keptPointers.func9")] (nint i) => {
        var v = slice<node>([new(), new(w: i)]);
        var ᴛ4 = noescape(@unsafe.Pointer.FromPinnedBox(Ꮡ(v, 1).Ꮡw));
        return (v, ᴛ4);
    });
    kept("array field", [GoFunc("keptPointers.func10")] (nint i) => {
        var v = Ꮡ(new node(arr: array<int32>(3, [(int32)i])));
        return (v.OrTypedNil(), noescape(@unsafe.Pointer.FromPinnedBox(v.Ꮡarr)));
    });
}

internal static void used() {
    var v = Ꮡ(new node(name: "x", w: 7, u: 9));
    (v.Ꮡw).Value = 8;
    (v.Ꮡw.Reinterpret<nint, int32>()).Value++;
    var evalᴛ1 = noescape(@unsafe.Pointer.FromPinnedBox(v.Ꮡw));
    var evalᴛ2 = noescape(@unsafe.Pointer.FromPinnedBox(v.Ꮡw));
    fmt.Println(v.w, ~v.Ꮡw.Reinterpret<nint, uint8>(), evalᴛ2 == @unsafe.Pointer.FromPinnedBox(v.Ꮡw));

    @unsafe.Pointer q = noescape(@unsafe.Pointer.FromBox(v.Ꮡu));
    var word = @unsafe.Pointer.To<@unsafe.Pointer>(q);
    var evalᴛ3 = atomic.LoadPointer(word);
    var evalᴛ4 = atomic.CompareAndSwapPointer(word, nil, nil);
    fmt.Println((uintptr)(@unsafe.Pointer.LoadWord(word)), (uintptr)evalᴛ3, evalᴛ4);
    var evalᴛ5 = atomic.SwapPointer(word, nil);
    var evalᴛ6 = atomic.CompareAndSwapPointer(word, nil, nil);
    fmt.Println((uintptr)evalᴛ5, v.u, evalᴛ6);
    v.u = 11;
    fmt.Println((uintptr)(~Ꮡ(new @unsafe.Pointer(~v.Ꮡu))));
    atomic.StorePointer(word, @unsafe.Pointer.FromPinnedBox(v));
    fmt.Println(v.u == (uintptr)v, @unsafe.Pointer.LoadWord(word) == @unsafe.Pointer.FromPinnedBox(v));
    @unsafe.Pointer.StoreWord(word, default);
    fmt.Println(v.u, @unsafe.Pointer.LoadWord(word) == nil);
    fmt.Println(v.name, v.next == nil);

    var s = slice<uint16>([1, 2, 3, 4]);
    @unsafe.Pointer p = noescape(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)));
    fmt.Println(~@unsafe.Pointer.To<uint16>(@unsafe.Add(p, 2)), @unsafe.Slice(@unsafe.Pointer.To<uint16>(p), 3), ~@unsafe.Pointer.To<uint32>(p) == (uint32)(2 | 3 << 16));
}

internal static void main() {
    keptPointers();
    used();
}

} // end main_package
