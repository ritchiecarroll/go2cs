namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct @in {
    [FieldOffset(0)] public uint32 X;
    [FieldOffset(4)] public uint32 Y;
}
[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct box_N /*dyn*/ {
    [FieldOffset(0)] public array2<@in> T;
}

[global::go.golib.GoInlineLayout(Size = 56, Align = 8), StructLayout(LayoutKind.Explicit, Size = 56)] partial struct box {
    [FieldOffset(0)] public uint64 A;
    [FieldOffset(8)] public array2<@in> S;
    [FieldOffset(24)] public box_N N;
    [FieldOffset(40)] public array4<uint16> F;
    [FieldOffset(48)] public uint64 Z;
}

internal static ж<T> at<T>(@unsafe.Pointer p, uintptr o) { return @unsafe.Pointer.To<T>(@unsafe.Add(p, o)); }
internal static nint find(slice<ж<uint32>> ps, ж<uint32> p) {
    foreach (var (i, q) in range(ps)) {
        if (p == q) {
            return i;
        }
    }
    return -1;
}

internal static void places(@string name, ж<box> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    @unsafe.Pointer b = @unsafe.Pointer.FromPinnedBox(Ꮡh);
    var q = at<uint32>(b, 20);
    var r = Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑY;
    var s = Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(1);
    fmt.Println(name, q == r, r == Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑY, r == s.ᏑY, at<@in>(b, 16) == s, q == s.ᏑY, q == at<@in>(b, 16).ᏑY);
    fmt.Println((uintptr)q == (uintptr)r, @unsafe.Pointer.FromPinnedBox(q) == @unsafe.Pointer.FromPinnedBox(r), AreEqual(((any)q.OrTypedNil()), ((any)r.OrTypedNil())));
    var m = new map<ж<uint32>, nint>{[r] = 1};
    m[q]++;
    var evalᴛ1 = len(m);
    var evalᴛ2 = find([Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(0).ᏑY, r, q], q);
    fmt.Println(evalᴛ1, m[r], evalᴛ2);
    q.Value = 5;
    r.Value++;
    var evalᴛ3 = at<uint32>(b, 28);
    fmt.Println(h.S.ΔCopy(), q.Value, evalᴛ3 == Ꮡh.ᏑN.of(box_N.ᏑT).ΔInlineArray<@in>().at<@in>(0).ᏑY, @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(0).ᏑX), 12) == @unsafe.Pointer.FromPinnedBox(r));
    var e = @unsafe.ArrayPointer<uint32>.Of(Ꮡh.ᏑS.ΔInlineArray<@in>(), 4);
    fmt.Println(e.at<uint32>(3) == r, e.at<uint32>(3) == q);
    var t = @unsafe.Slice(Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(0).ᏑX, 4);
    fmt.Println(Ꮡ(t, 3) == r, Ꮡ(t, 3) == q, Ꮡ(t, 2) == Ꮡh.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑX);
}

internal static void pointers() {
    places("new", Ꮡ(new box()));
    ref var v = ref heap(new box(), out var Ꮡv);
    places("var", Ꮡv);
    var vs = new slice<box>(2, () => new());
    places("slice", Ꮡ(vs, 1));
    var raw = new slice<byte>(72);
    places("bytes", Ꮡ(raw, 8).Reinterpret<byte, box>());
}

partial struct flat {
    public uint32 A, B;
    public uint64 C;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "PANIC", e);
        }
    }, ref ᒐ);
    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void slices(ж<box> h) {
    @try("elem field, same type", [GoFunc("slices.func1")] () => {
        var t = @unsafe.Slice(h.ᏑS.ΔInlineArray<@in>().at<@in>(0).ᏑX, 4);
        t[3] = 7;
        fmt.Println(t, h.Value.S.ΔCopy());
    });
    @try("elem field, one", [GoFunc("slices.func2")] () => {
        var t = @unsafe.Slice(h.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑY, 1);
        t[0]++;
        fmt.Println(t, h.Value.S.ΔCopy());
    });
    @try("elem field as bytes", [GoFunc("slices.func3")] () => {
        var t = @unsafe.Slice(h.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑX.Reinterpret<uint32, byte>(), 8);
        t[0] = 9;
        fmt.Println(t, h.Value.S.ΔCopy());
    });
    @try("elem", [GoFunc("slices.func4")] () => {
        var t = @unsafe.Slice(h.ᏑS.ΔInlineArray<@in>().at<@in>(0), 2);
        t[1].X = 1;
        fmt.Println(t, h.Value.S.ΔCopy());
    });
    @try("elem as bytes", [GoFunc("slices.func5")] () => {
        var t = @unsafe.Slice(h.ᏑS.ΔInlineArray<@in>().at<@in>(1).Reinterpret<@in, byte>(), 8);
        t[4] = 3;
        fmt.Println(t, h.Value.S.ΔCopy());
    });
    @try("nested elem field", [GoFunc("slices.func6")] () => {
        var t = @unsafe.Slice(h.ᏑN.of(box_N.ᏑT).ΔInlineArray<@in>().at<@in>(0).ᏑY, 2);
        t[1] = 2;
        fmt.Println(t, h.Value.N);
    });
    @try("field", [GoFunc("slices.func7")] () => {
        var t = @unsafe.Slice(h.ᏑZ, 1);
        t[0] = 2;
        fmt.Println(t, h.Value.Z);
    });
    @try("field as bytes", [GoFunc("slices.func8")] () => {
        var t = @unsafe.Slice(h.ᏑZ.Reinterpret<uint64, byte>(), 8);
        t[1] = 2;
        fmt.Println(t, h.Value.Z);
    });
    @try("whole as bytes", [GoFunc("slices.func9")] () => {
        var t = @unsafe.Slice(h.Reinterpret<box, byte>(), 56);
        t[8] = 5;
        fmt.Println(t, h.Value.S.ΔCopy());
    });
    @try("array elem", [GoFunc("slices.func10")] () => {
        var t = @unsafe.Slice(h.ᏑF.ΔInlineArray<uint16>().at<uint16>(1), 3);
        t[2] = 5;
        fmt.Println(t, h.Value.F.ΔCopy());
    });
    @try("array of field cast", [GoFunc("slices.func11")] () => {
        var t = array<uint32>.AliasPointer(h.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑX, 2);
        t.Value[1] = 8;
        fmt.Println(t.Value, h.Value.S.ΔCopy());
    });
    @try("string", [GoFunc("slices.func12")] () => {
        @string s = @unsafe.String(h.ᏑS.ΔInlineArray<@in>().at<@in>(1).ᏑX.Reinterpret<uint32, byte>(), 4);
        fmt.Println(len(s), s[0]);
    });
}

internal static void cuts() {
    fmt.Println("new");
    slices(Ꮡ(new box()));
    fmt.Println("var");
    ref var v = ref heap(new box(), out var Ꮡv);
    slices(Ꮡv);
    fmt.Println("slice");
    var vs = new slice<box>(2, () => new());
    slices(Ꮡ(vs, 1));
    fmt.Println("bytes");
    var raw = new slice<byte>(72);
    slices(Ꮡ(raw, 8).Reinterpret<byte, box>());
    fmt.Println("flat");
    var f = Ꮡ(new flat(1, 2, 3));
    var fʗ1 = f;
    @try("flat field", [GoFunc("cuts.func1")] () => {
        var t = @unsafe.Slice(fʗ1.ᏑA, 2);
        t[1] = 9;
        fmt.Println(t, fʗ1.Value);
    });
    var fs = new slice<flat>(2);
    var fsʗ1 = fs;
    @try("flat slice", [GoFunc("cuts.func2")] () => {
        var t = @unsafe.Slice(Ꮡ(fsʗ1, 0).ᏑA, 4);
        t[1] = 9;
        fmt.Println(t, fsʗ1[0]);
    });
    ref var fa = ref heap<array<flat>>(new flat[]{}.array(3), out var Ꮡfa);
    @try("flat array", [GoFunc("cuts.func3")] () => {
        var t = @unsafe.Slice(Ꮡfa.at<flat>(1).ᏑA, 4);
        t[1] = 9;
        fmt.Println(t, Ꮡfa.Value);
    });
}

internal static void main() {
    pointers();
    cuts();
}

} // end main_package
