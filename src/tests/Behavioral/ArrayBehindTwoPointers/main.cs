global using Tstat = go.main_package.Tstatᴛ1;

namespace go;

using fmt = fmt_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 8), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Ts {
    [FieldOffset(0)] public int64 Sec;
    [FieldOffset(8)] public int64 Nsec;
}
[global::go.golib.GoInlineLayout(Size = 56, Align = 8), StructLayout(LayoutKind.Explicit, Size = 56)] partial struct Tstatᴛ1 /*dyn*/ {
    [FieldOffset(0)] public uint64 Dev;
    [FieldOffset(8)] public uint32 Mode;
    [FieldOffset(16)] public Ts Atim;
    [FieldOffset(32)] public array3<int64> Unused;
}
[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Named_In /*dyn*/ {
    [FieldOffset(0)] public array2<int32> K;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Named {
    [FieldOffset(0)] public uint8 A;
    [FieldOffset(1)] public array5<int8> Name;
    [FieldOffset(8)] public Named_In In;
}
partial struct Plain {
    public int32 X;
    public int64 Y;
}
partial struct Arr /*[4]int32*/;

partial struct Held {
    internal @string s;
    internal array<nint> a = new(2);
    internal ж<Named> n;
}

internal static /*[2]*/ ж<array<T>> of<T>(@unsafe.Pointer p) { return @unsafe.Pointer.ToArrayOf<T>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p)), 2); }

internal static @unsafe.Pointer word(@unsafe.Pointer p) { return p; }

internal static @unsafe.Pointer up(uintptr nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    @unsafe.Pointer p = @unsafe.Pointer.FromBox(Ꮡn);
    return p;
}

internal static uintptr mem;

internal static void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panics:", e);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_h /*dyn*/ {
    internal uintptr p;
}

internal static void main() {
    var (b, err) = syscall.Mmap(-1, 0, 65536, (nint)((nint)syscall.PROT_READ | (nint)syscall.PROT_WRITE), (nint)((nint)syscall.MAP_ANON | (nint)syscall.MAP_PRIVATE));
    if (err != nil) {
        throw panic(err);
    }
    mem = (uintptr)Ꮡ(b, 0);
    var bp = mem;
    @try("plain", [GoFunc("main.func1")] () => {
        ((~@unsafe.Pointer.To<ж<Plain>>(up(bp))).Value).Y = 9;
        return ((~@unsafe.Pointer.To<ж<Plain>>(up(bp))).Value).Y;
    });
    @try("byte array store", [GoFunc("main.func2")] () => {
        @unsafe.Pointer.ElementRef<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 3, 70) = 7;
        return @unsafe.Pointer.ElementRef<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 3, 70);
    });
    @try("byte array var index", [GoFunc("main.func3")] () => {
        nint i = 3;
        return @unsafe.Pointer.ElementRef<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), i, 70);
    });
    @try("array len", [GoFunc("main.func4")] () => len(@unsafe.Pointer.LoadArray<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 70)));
    @try("array whole", [GoFunc("main.func5")] () => {
        @unsafe.Pointer.StoreArray<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 2, array<int32>([4, 5]));
        return @unsafe.Pointer.LoadArray<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 2);
    });
    @try("array addr", [GoFunc("main.func6")] () => {
        var p = @unsafe.Pointer.Element<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 1, 2);
        p.Value = 6;
        return @unsafe.Pointer.LoadArray<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 2);
    });
    @try("array op", [GoFunc("main.func7")] () => {
        @unsafe.Pointer.ElementRef<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 0, 2) += 3;
        @unsafe.Pointer.ElementRef<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 1, 2)++;
        return @unsafe.Pointer.LoadArray<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 2);
    });
    @try("array slice", [GoFunc("main.func8")] () => {
        var s = @unsafe.Pointer.View<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 2, 5, 70);
        return s;
    });
    @try("array range", [GoFunc("main.func9")] () => {
        nint n = 0;
        foreach (var (_, v) in range(@unsafe.Pointer.LoadArray<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 70))) {
            n += (nint)v;
        }
        return n;
    });
    @try("array pointer", [GoFunc("main.func10")] () => {
        var p = @unsafe.Pointer.ToArray<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 70);
        p.ElementRef(4) = 1;
        return fmt.Sprint(/* len(p) */ (nint)70, p.ElementRef(3), p.ElementRef(4));
    });
    @try("array of array", [GoFunc("main.func11")] () => {
        (@unsafe.Pointer.ToArrayOf<array<int16>>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 300))), 2, 3)).Value[1][2] = 8;
        return (~@unsafe.Pointer.ToArrayOf<array<int16>>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 300))), 2, 3)).Clone();
    });
    @try("array of struct", [GoFunc("main.func12")] () => {
        @unsafe.Pointer.ElementRef<Plain>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 400))), 1, 2).Y = 8;
        return @unsafe.Pointer.ElementRef<Plain>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 400))), 1, 2);
    });
    @try("stat store", [GoFunc("main.func13")] () => {
        (@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))))).Value.Dev = 11;
        return (@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))))).Value.Dev;
    });
    @try("stat nested", [GoFunc("main.func14")] () => {
        (@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))))).Value.Atim.Nsec = 12;
        return (@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))))).Value.Atim;
    });
    @try("stat array", [GoFunc("main.func15")] () => {
        (@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))))).Value.Unused[2] = 13;
        return (@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))))).Value.Unused[2];
    });
    @try("stat whole", [GoFunc("main.func16")] () => {
        var v = ~@unsafe.Pointer.To<Tstat>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 512))));
        return fmt.Sprint(v.Dev, v.Atim, v.Unused[2], /* len(v.Unused) */ (nint)3);
    });
    @try("named", [GoFunc("main.func17")] () => {
        (@unsafe.Pointer.To<Named>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 700))))).Name[1] = 3;
        (@unsafe.Pointer.To<Named>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 700))))).In.K[1] = 4;
        return ~@unsafe.Pointer.To<Named>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 700))));
    });
    @try("arr", [GoFunc("main.func18")] () => {
        @unsafe.Pointer.ElementRef<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 800))), 2, 4) = 5;
        return (Arr)@unsafe.Pointer.LoadArray<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 800))), 4);
    });
    @try("local word", [GoFunc("main.func19")] () => {
        var qΔ1 = bp + 900;
        @unsafe.Pointer.ElementRef<uint16>((@unsafe.Pointer)qΔ1, 1, 4) = 2;
        return @unsafe.Pointer.ElementRef<uint16>((@unsafe.Pointer)qΔ1, 1, 4);
    });
    @try("field word", [GoFunc("main.func20")] () => {
        var x = new main_h(bp + 64);
        return @unsafe.Pointer.ElementRef<int8>((@unsafe.Pointer)x.p, 3, 70);
    });
    ref var q = ref heap<ж<array<nint>>>(Ꮡ(array<nint>([1, 2, 3, 4])), out var Ꮡq);
    @try("managed array", [GoFunc("main.func21")] () => {
        var r = @unsafe.Pointer.ToArray<nint>(~Ꮡ(@unsafe.Pointer.FromPinnedBox(Ꮡq.ValueSlot)), 4);
        @unsafe.Pointer.ElementRef<nint>(~Ꮡ(@unsafe.Pointer.FromPinnedBox(Ꮡq.ValueSlot)), 2, 4) = 30;
        var evalᴛ1 = r == Ꮡq.ValueSlot;
        var evalᴛ2 = word(@unsafe.Pointer.FromBox(Ꮡq));
        var evalᴛ3 = word(@unsafe.Pointer.FromBox(Ꮡq));
        return fmt.Sprint(evalᴛ1, Ꮡq.ValueSlot.Value[2], @unsafe.Pointer.ElementRef<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(evalᴛ2)), 1, 4), @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(evalᴛ3)), 4) == Ꮡq.ValueSlot);
    });
    @try("managed store", [GoFunc("main.func22")] () => {
        var n = Ꮡ(array<nint>(4, [9]));
        global::go.golib.HeaderStore.StoreSlot(@unsafe.Pointer.To<ж<array<nint>>>(word(@unsafe.Pointer.FromBox(Ꮡq))), n);
        return fmt.Sprint(Ꮡq.ValueSlot == n, Ꮡq.ValueSlot.Value[0]);
    });
    ref var h = ref heap<ж<Held>>(Ꮡ(new Held(s: "x", n: Ꮡ(new Named(A: 2)))), out var Ꮡh);
    @try("managed struct", [GoFunc("main.func23")] () => {
        var r = @unsafe.Pointer.To<Named>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(word(@unsafe.Pointer.FromBox(Ꮡh.ValueSlot.Ꮡn)))));
        r.Name[4] = 6;
        var evalᴛ4 = r == Ꮡh.ValueSlot.n;
        var evalᴛ5 = word(@unsafe.Pointer.FromBox(Ꮡh.ValueSlot.Ꮡn));
        return fmt.Sprint(evalᴛ4, Ꮡh.ValueSlot.n.Name[4], (@unsafe.Pointer.To<Named>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(evalᴛ5)))).A);
    });
    @try("copy", [GoFunc("main.func24")] () => {
        nint n = @unsafe.Pointer.CopyInto<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 10, 70, slice<int8>([1, 2, 3]));
        return fmt.Sprint(n, @unsafe.Pointer.View<int8>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 64))), 9, 14, 70));
    });
    @try("generic", [GoFunc("main.func25")] () => {
        var evalᴛ6 = up(bp + 200);
        var evalᴛ7 = of<int32>(evalᴛ6);
        var evalᴛ8 = up(bp + 200);
        var evalᴛ9 = of<uint16>(evalᴛ8);
        return fmt.Sprint(evalᴛ7.Value.Clone(), evalᴛ9.Value.Clone());
    });
    @try("same place", [GoFunc("main.func26")] () => @unsafe.Pointer.ToArray<int32>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(up(bp + 200))), 2) == @unsafe.Pointer.ToArray<int32>((@unsafe.Pointer)(bp + 200), 2));
    var hp = Ꮡh;
    var hpʗ1 = hp;
    @try("struct with a string", [GoFunc("main.func27")] () => {
        var r = @unsafe.Pointer.To<Held>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(word(@unsafe.Pointer.FromBox(hpʗ1)))));
        r.of(Held.Ꮡa).ElementRef(1) = 5;
        var evalᴛ10 = r == Ꮡh.ValueSlot;
        var evalᴛ11 = word(@unsafe.Pointer.FromBox(hpʗ1));
        return fmt.Sprint(evalᴛ10, r.s, Ꮡh.ValueSlot.a[1], (@unsafe.Pointer.To<Held>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(evalᴛ11)))).s);
    });
    @try("nil", [GoFunc("main.func28")] () => {
        ref var z = ref heap(ж<array<nint>>.NilBoxOfDims(4L), out var Ꮡz);
        return @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(word(@unsafe.Pointer.FromBox(Ꮡz)))), 4) == nil;
    });
    @try("slots", [GoFunc("main.func29")] () => {
        var ps = GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡq.ValueSlot, Ꮡ(array<nint>(4, [5, 6]))]), 4);
        @unsafe.Pointer @base = @unsafe.Pointer.FromBox(Ꮡ(ps, 0));
        return fmt.Sprint(@unsafe.Pointer.ElementRef<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@base, 8))), 1, 4), @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@base, 8))), 4) == ps[1]);
    });
    var bʗ1 = b;
    @try("bytes", [GoFunc("main.func30")] () => fmt.Sprint(bʗ1[67], bʗ1[204], bʗ1[512], bʗ1[700 + 2]));
    parameter();
}

} // end main_package
