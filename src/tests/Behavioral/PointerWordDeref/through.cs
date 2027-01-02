namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct leaf {
    internal int32 a, b;
    internal uintptr c;
}

partial struct oneLeaf {
    internal ж<leaf> p;
}
partial struct oneFunc {
    internal Func<nint, nint> f;
}
internal delegate nint hook(nint _);
partial struct leafPtr /*ж<leaf>*/;

partial struct methods {
    internal int32 n;
    internal uintptr open;
}

internal static ж<leaf> heapLeaf, heapOther, heapThird;
internal static slice<uint64> heapMemory;

partial struct wordHolder {
    internal uintptr w;
}
partial struct wordOuter {
    internal wordHolder h;
}

internal static @unsafe.Pointer at(uintptr p) { return (@unsafe.Pointer)p; }
internal static @unsafe.Pointer over(ж<uintptr> p) { return @unsafe.Pointer.FromPinnedBox(p); }

internal static @unsafe.Pointer parameter(uintptr pʗp) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    return @unsafe.Pointer.FromBox(Ꮡp);
}

internal static ж<T> atGeneric<T>(uintptr p) { return @unsafe.Pointer.To<T>((@unsafe.Pointer)p); }
internal static @unsafe.Pointer place(this ж<wordHolder> Ꮡh) { return @unsafe.Pointer.FromBox(Ꮡh.Ꮡw); }

internal static partial uintptr load(ж<uintptr> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return p;
}

internal static uintptr funcWord(Func<nint, nint> f) {
    return (uintptr)GoFuncCookie.Of(f);
}

internal static nint @double(nint a) { return 2 * a; }
internal static nint triple(nint a) { return 3 * a; }

internal static void throughFunctions() {
    var n = Ꮡ(new leaf(a: 1, b: 2, c: 3));
    heapLeaf = n;
    ref var u = ref heap<uintptr>((uintptr)n, out var Ꮡu);

    var nʗ1 = n;
    @try("through a function", [GoFunc("throughFunctions.func1")] () => {
        var h = Ꮡ(new wordHolder(Ꮡu.Value));
        var evalᴛ1 = over(Ꮡu);
        var evalᴛ2 = parameter(Ꮡu.Value);
        var evalᴛ3 = h.place();
        var evalᴛ4 = over(Ꮡu);
        fmt.Println((~@unsafe.Pointer.To<ж<leaf>>(evalᴛ1)).a, (~@unsafe.Pointer.To<ж<leaf>>(evalᴛ2)).b, (~@unsafe.Pointer.To<ж<leaf>>(evalᴛ3)).c, (~@unsafe.Pointer.To<leafPtr>(evalᴛ4)).a);
        var evalᴛ5 = over(Ꮡu);
        var evalᴛ6 = parameter(Ꮡu.Value);
        fmt.Println((@unsafe.Pointer.To<oneLeaf>(evalᴛ5)).p.b, (@unsafe.Pointer.To<oneLeaf>(evalᴛ6)).p == nʗ1);
    });
    @try("numbers", [GoFunc("throughFunctions.func2")] () => {
        ref var w = ref heap<uintptr>(Ꮡu.Value, out var Ꮡw);
        var (p, q) = (Ꮡw.Reinterpret<uintptr, ж<leaf>>(), @unsafe.Pointer.To<ж<leaf>>(over(Ꮡw)));
        fmt.Println((uintptr)@unsafe.Pointer.FromBox(p) == (uintptr)@unsafe.Pointer.FromBox(Ꮡw), (uintptr)@unsafe.Pointer.FromBox(q) == (uintptr)@unsafe.Pointer.FromBox(Ꮡw));
        fmt.Println(p == q, p.Reinterpret<ж<leaf>, uintptr>() == Ꮡw, ~q.Reinterpret<ж<leaf>, uintptr>() == Ꮡu.Value);
        var s = slice<uintptr>([0, Ꮡu.Value, 0]);
        var r = Ꮡ(s, 1).Reinterpret<uintptr, ж<leaf>>();
        fmt.Println((uintptr)@unsafe.Pointer.FromBox(r) == (uintptr)@unsafe.Pointer.FromBox(Ꮡ(s, 1)), r == @unsafe.Pointer.To<ж<leaf>>(over(Ꮡ(s, 1))), r == @unsafe.Pointer.To<ж<leaf>>(over(Ꮡ(s, 2))));
        fmt.Println(~@unsafe.Pointer.To<uintptr>(@unsafe.Add(@unsafe.Pointer.FromBox(r), 8)), @unsafe.Pointer.ElementRef<byte>(@unsafe.Pointer.FromBox(r), 0, 8) == (byte)Ꮡu.Value);
    });
    @try("funcs", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("throughFunctions.func3")] () => {
        ref var w = ref heap<uintptr>(funcWord(@double), out var Ꮡw);
        fmt.Println((@unsafe.Pointer.To<Func<nint, nint>>(over(Ꮡw))).ValueSlot(5), (@unsafe.Pointer.To<hook>(parameter(w))).ValueSlot(6), (@unsafe.Pointer.To<oneFunc>(over(Ꮡw))).f(7));
        var p = @unsafe.Pointer.To<Func<nint, nint>>(over(Ꮡw));
        global::go.golib.HeaderStore.StoreSlot(p, triple);
        fmt.Println(load(Ꮡw) == funcWord(triple), p.ValueSlot(5), GoFuncCookie.Func<Func<nint, nint>>(load(Ꮡw))(6));
        global::go.golib.HeaderStore.StoreSlot<Func<nint, nint>>(p, default);
        fmt.Println(load(Ꮡw), p.ValueSlot == nil);
        var q = Ꮡw.Reinterpret<uintptr, Func<nint, nint>>();
        global::go.golib.HeaderStore.StoreSlot(q, @double);
        fmt.Println(load(Ꮡw) == funcWord(@double), p.ValueSlot(8), p == q);
    });
    var nʗ2 = n;
    @try("one-field stores", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("throughFunctions.func4")] () => {
        ref var w = ref heap(new uintptr(), out var Ꮡw);
        var headerᴛ1 = @unsafe.Pointer.To<oneLeaf>(over(Ꮡw));
        headerᴛ1.p = nʗ2;
        global::go.golib.HeaderStore.Commit(headerᴛ1);
        fmt.Println(load(Ꮡw) == Ꮡu.Value);
        heapOther = Ꮡ(new leaf(b: 9));
        global::go.golib.HeaderStore.StoreSlot(@unsafe.Pointer.To<oneLeaf>(over(Ꮡw)), new oneLeaf(heapOther));
        var evalᴛ7 = load(Ꮡw);
        var evalᴛ8 = load(Ꮡw);
        fmt.Println((@unsafe.Pointer.To<leaf>((@unsafe.Pointer)evalᴛ7)).b, evalᴛ8 != Ꮡu.Value);
        w = 0;
        var s = @unsafe.Pointer.To<oneFunc>(over(Ꮡw));
        s.f = triple;
        global::go.golib.HeaderStore.Commit(s);
        fmt.Println(load(Ꮡw) == funcWord(triple), s.f(3));
        global::go.golib.HeaderStore.StoreSlot(s, new oneFunc(@double));
        fmt.Println(load(Ꮡw) == funcWord(@double), s.f(3));
    });
    @try("the struct of a field", [GoFunc("throughFunctions.func5")] () => {
        var (h, o) = (Ꮡ(new wordHolder(Ꮡu.Value)), Ꮡ(new wordOuter(new wordHolder(Ꮡu.Value))));
        fmt.Println(h.Ꮡw.Reinterpret<uintptr, wordHolder>() == h, @unsafe.Pointer.To<wordHolder>(h.place()) == h, h.Reinterpret<wordHolder, uintptr>() == h.Ꮡw);
        fmt.Println(o.Ꮡh.Ꮡw.Reinterpret<uintptr, wordOuter>() == o, o.Ꮡh.Ꮡw.Reinterpret<uintptr, wordHolder>() == o.Ꮡh);
        fmt.Println((h.Ꮡw.Reinterpret<uintptr, ж<leaf>>()).Reinterpret<ж<leaf>, wordHolder>() == h);
        var hs = slice<wordHolder>([new(1), new(2)]);
        fmt.Println(Ꮡ(hs, 1).Ꮡw.Reinterpret<uintptr, wordHolder>() == Ꮡ(hs, 1), Ꮡ(hs, 1).Ꮡw.Reinterpret<uintptr, wordHolder>() == Ꮡ(hs, 0));
        var seen = new map<ж<wordHolder>, @string>{[h] = "h"};
        fmt.Println(seen[h.Ꮡw.Reinterpret<uintptr, wordHolder>()]);
    });
    inMemory();
}

internal static void inMemory() {
    var memory = new slice<uint64>(64);
    heapMemory = memory;
    var p = (uintptr)Ꮡ(memory, 0);

    @try("pointers in memory", [GoFunc("inMemory.func1")] () => {
        (@unsafe.Pointer.To<leaf>(at(p))).Value = new leaf(4, 5, 6);
        (@unsafe.Pointer.To<uintptr>(at(p + 32))).Value = p;
        var l = ~@unsafe.Pointer.To<ж<leaf>>(at(p + 32));
        l.b++;
        var evalᴛ1 = at(p);
        var evalᴛ2 = (uintptr)l == p;
        var evalᴛ3 = at(p + 32);
        fmt.Println((@unsafe.Pointer.To<leaf>(evalᴛ1)).b, evalᴛ2, (~@unsafe.Pointer.To<ж<leaf>>((@unsafe.Pointer)(p + 32))).c, (~@unsafe.Pointer.To<leafPtr>(evalᴛ3)).a);
        var evalᴛ4 = at(p + 32);
        var evalᴛ5 = atGeneric<ж<leaf>>(p + 32);
        var evalᴛ6 = at(p + 40);
        fmt.Println((@unsafe.Pointer.To<oneLeaf>(evalᴛ4)).p.b, ((evalᴛ5.ValueSlot).Value).a, ~@unsafe.Pointer.To<ж<leaf>>(evalᴛ6) == nil);
        global::go.golib.HeaderStore.StoreSlot(@unsafe.Pointer.To<ж<leaf>>(at(p + 48)), @unsafe.Pointer.To<leaf>(at(p)));
        fmt.Println(load(@unsafe.Pointer.To<uintptr>(at(p + 48))) == p);
        var g = Ꮡ(new leaf(a: 7));
        heapThird = g;
        global::go.golib.HeaderStore.StoreSlot(@unsafe.Pointer.To<ж<leaf>>(at(p + 56)), g);
        fmt.Println(~@unsafe.Pointer.To<ж<leaf>>(at(p + 56)) == g, (uintptr)@unsafe.Pointer.FromBox(@unsafe.Pointer.To<ж<leaf>>(at(p + 56))) == p + 56);
    });
    var memoryʗ1 = memory;
    @try("funcs in memory", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("inMemory.func2")] () => {
        (@unsafe.Pointer.To<uintptr>(at(p + 80))).Value = funcWord(@double);
        fmt.Println((@unsafe.Pointer.To<Func<nint, nint>>(at(p + 80))).ValueSlot(5), (@unsafe.Pointer.To<hook>(at(p + 80))).ValueSlot(6), atGeneric<Func<nint, nint>>(p + 80).ValueSlot(7), (@unsafe.Pointer.To<oneFunc>(at(p + 80))).f(8));
        @unsafe.Pointer.StoreFunc(at(p + 88), (Func<nint, nint>)triple);
        fmt.Println(load(@unsafe.Pointer.To<uintptr>(at(p + 88))) == funcWord(triple), (@unsafe.Pointer.To<Func<nint, nint>>(at(p + 96))).ValueSlot == nil);
        var t = @unsafe.Pointer.To<methods>(at(p + 128));
        t.open = (uintptr)GoFuncCookie.Of((Func<nint, nint>)@double);
        fmt.Println(load(t.Ꮡopen) == funcWord(@double), (t.Ꮡopen.Reinterpret<uintptr, Func<nint, nint>>()).ValueSlot(3));
        memoryʗ1[20] = 12345;
        @unsafe.Pointer.StoreFunc(at(p + 160), (Func<nint, nint>)triple);
        fmt.Println((@unsafe.Pointer.To<Func<nint, nint>>(at(p + 160))).ValueSlot(2));
    });
    fmt.Println(len(memory));
}

} // end main_package
