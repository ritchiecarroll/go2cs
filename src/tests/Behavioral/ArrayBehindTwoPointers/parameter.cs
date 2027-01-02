namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] partial struct rec {
    [FieldOffset(0)] internal int32 a;
    [FieldOffset(4)] internal array3<int16> n;
    [FieldOffset(16)] internal uintptr p;
}

partial struct holder {
    internal @string s;
    internal ж<holder> next;
}

internal static @unsafe.Pointer address(uintptr nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    return @unsafe.Pointer.FromBox(Ꮡn);
}

internal static @unsafe.Pointer ofPointer(@unsafe.Pointer pʗp) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    return @unsafe.Pointer.FromBox(Ꮡp);
}

internal static nint calls;

internal static uintptr next(uintptr p) {
    calls++;
    return p + (uintptr)calls * 4;
}

internal partial struct parameter_type /*dyn*/ {
    internal Func<@string> f;
}

internal static void parameter() {
    var bp = mem + 4096;
    for (var i = (uintptr)0; i < 8; i++) {
        (@unsafe.Pointer.To<int32>((@unsafe.Pointer)(bp + i * 4))).Value = (int32)(i * 3);
    }
    (@unsafe.Pointer.To<int32>((@unsafe.Pointer)(bp + 4))).Value += 100;
    (@unsafe.Pointer.To<int32>((@unsafe.Pointer)bp)).Value++;
    @try("read", [GoFunc("parameter.func1")] () => ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)(bp + 4)));
    @try("inc", [GoFunc("parameter.func2")] () => ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)bp));
    @try("once", [GoFunc("parameter.func3")] () => {
        (@unsafe.Pointer.To<int32>((@unsafe.Pointer)next(bp))).Value += 1;
        return calls;
    });
    ((@unsafe.Pointer.To<int32>((@unsafe.Pointer)next(bp))).Value, (@unsafe.Pointer.To<int32>((@unsafe.Pointer)next(bp))).Value) = (~@unsafe.Pointer.To<int32>((@unsafe.Pointer)next(bp)), 9);
    fmt.Println(calls, @unsafe.Pointer.LoadArray<byte>((@unsafe.Pointer)bp, 32));
    (@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)(bp + 64))).Value = bp;
    @try("chain", [GoFunc("parameter.func4")] () => ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)(~@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)(bp + 64)) + 4)));
    (@unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 96))).n[1] = 7;
    (@unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 128))).Value = (@unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 96))).Value;
    (@unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 128))).p = bp + 96;
    @try("rec", [GoFunc("parameter.func5")] () => ~@unsafe.Pointer.To<rec>((@unsafe.Pointer)(@unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 128))).p));
    var q = @unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 96));
    q.a = 11;
    @try("kept", [GoFunc("parameter.func6")] () => ~@unsafe.Pointer.To<rec>((@unsafe.Pointer)(bp + 96)));
    @try("nil", [GoFunc("parameter.func7")] () => @unsafe.Pointer.To<rec>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(address(0)))) == nil);
    @try("nil read", [GoFunc("parameter.func8")] () => (~@unsafe.Pointer.To<ж<int32>>(address(0))).Value);
    uintptr z = default;
    @try("nil var", [GoFunc("parameter.func9")] () => ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)z));
    var h = Ꮡ(new holder(s: "h"));
    h.next = h;
    var hʗ1 = h;
    @try("go memory", [GoFunc("parameter.func10")] () => ((hʗ1)).next.s);
    (h).s = "i";
    var hʗ2 = h;
    @try("same", [GoFunc("parameter.func11")] () => hʗ2 == hʗ2);
    var hʗ3 = h;
    @try("number", [GoFunc("parameter.func12")] () => ((@unsafe.Pointer.To<holder>((@unsafe.Pointer)(uintptr)hʗ3))).s);
    global::go.golib.HeaderStore.StoreSlot<ж<holder>>(@unsafe.Pointer.To<ж<holder>>(ofPointer(@unsafe.Pointer.FromPinnedBox(h))), default);
    fmt.Println(h.s);
    var f = (Ꮡ(new parameter_type([GoFunc("parameter.func13")] () => "called")).Reinterpret<parameter_type, Func<@string>>()).ValueSlot;
    fmt.Println(f());
    order(bp);
}

internal static uintptr place;

internal static int32 move() {
    place += 4;
    return 1;
}

internal static int64 widen(int32 n) { return (int64)n; }

internal static int64 moveAndWiden(int32 n) {
    place += 4;
    return (int64)n;
}

internal static void order(uintptr bp) {
    for (var i = (uintptr)0; i < 16; i++) {
        (@unsafe.Pointer.To<int32>((@unsafe.Pointer)(bp + i * 4))).Value = (int32)(i * 10);
    }
    place = bp;
    var evalᴛ1 = address(place);
    var evalᴛ2 = move();
    var evalᴛ3 = address(place);
    var evalᴛ4 = move();
    fmt.Println((~@unsafe.Pointer.To<ж<int32>>(evalᴛ1)).Value, evalᴛ2, (~@unsafe.Pointer.To<ж<int32>>(evalᴛ3)).Value, evalᴛ4);
    var evalᴛ5 = address(place);
    var evalᴛ6 = move();
    var sum = (~@unsafe.Pointer.To<ж<int32>>(evalᴛ5)).Value * 100 + evalᴛ6;
    fmt.Println(sum, move() + ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)place));
    place = bp + 4;
    fmt.Println(widen(~@unsafe.Pointer.To<int32>((@unsafe.Pointer)place)) << 8 | widen(~@unsafe.Pointer.To<int32>((@unsafe.Pointer)(place + 4))));
    fmt.Println(widen((~@unsafe.Pointer.To<ж<int32>>(address(place))).Value) << 8 | moveAndWiden(~@unsafe.Pointer.To<int32>((@unsafe.Pointer)(place + 4))));
    fmt.Println(~@unsafe.Pointer.To<int32>((@unsafe.Pointer)place) > 0 && move() > 0 && ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)place) > 20);
    var local = bp;
    [GoFunc("order.func1")] int32 step() {
        local += 8;
        return 2;
    }
    var evalᴛ7 = address(local);
    var evalᴛ8 = step();
    var (a, b) = ((~@unsafe.Pointer.To<ж<int32>>(evalᴛ7)).Value, evalᴛ8);
    var evalᴛ9 = address(local + 4);
    var evalᴛ10 = step();
    fmt.Println(a, b, (~@unsafe.Pointer.To<ж<int32>>(evalᴛ9)).Value, evalᴛ10);
    var evalᴛ11 = address(local);
    var evalᴛ12 = step();
    (~@unsafe.Pointer.To<ж<int32>>(evalᴛ11)).Value = evalᴛ12;
    fmt.Println(@unsafe.Pointer.LoadArray<int32>((@unsafe.Pointer)bp, 7));
    var r = Ꮡ(new rec(p: bp + 8));
    var rʗ1 = r;
    [GoFunc("order.func2")] int32 grow() {
        rʗ1.p += 4;
        return 3;
    }
    var evalᴛ13 = address(r.p);
    var evalᴛ14 = grow();
    var evalᴛ15 = grow();
    fmt.Println((~@unsafe.Pointer.To<ж<int32>>(evalᴛ13)).Value, evalᴛ14, ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)(bp + 12)), evalᴛ15);
    ref var other = ref heap<uintptr>(bp + 16, out var Ꮡother);
    var pointer = Ꮡother;
    var pointerʗ1 = pointer;
    [GoFunc("order.func3")] int32 set() {
        pointerʗ1.Value = bp;
        return 4;
    }
    var evalᴛ16 = address(other);
    var evalᴛ17 = set();
    fmt.Println((~@unsafe.Pointer.To<ж<int32>>(evalᴛ16)).Value, evalᴛ17, ~@unsafe.Pointer.To<int32>((@unsafe.Pointer)other));
}

} // end main_package
