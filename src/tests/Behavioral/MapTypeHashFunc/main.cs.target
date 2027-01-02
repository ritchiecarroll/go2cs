namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal delegate uintptr hashFunc(@unsafe.Pointer _Δp0, uintptr _Δp1);

partial struct mapIface {
    internal ж<mapType> typ;
    internal ж<mapHeader> val;
}

partial struct mapType {
    internal typeHeader typ;
    internal ж<typeHeader> key;
    internal ж<typeHeader> elem;
    internal ж<typeHeader> bucket;
    internal Func<@unsafe.Pointer, uintptr, uintptr> hasher;
    internal array<uint8> sizes = new(2);
}

partial struct mapHeader {
    internal nint count;
}

partial struct typeHeader {
    internal uintptr size;
    internal uintptr ptrdata;
    internal uint32 hash;
    internal uint8 tflag;
    internal uint8 align;
    internal uint8 fieldAlign;
    internal uint8 kind;
    internal Func<@unsafe.Pointer, @unsafe.Pointer, bool> equal;
    internal ж<byte> gcdata;
    internal int32 str;
    internal int32 ptrToThis;
}

internal static hashFunc hasherOf<K>() {
    ref var a = ref heap<any>(((any)new map<K, EmptyStruct>()), out var Ꮡa);
    var i = Ꮡa.Reinterpret<any, mapIface>();

    return (i.typ.hasher is {} fnᴛ1 ? new hashFunc(fnᴛ1) : null);
}

public partial struct rtType {
    public uintptr Size_;
    public uintptr PtrBytes;
    public uint32 Hash;
    public uint8 TFlag;
    public uint8 Align_;
    public uint8 FieldAlign_;
    public uint8 Kind_;
    public Func<@unsafe.Pointer, @unsafe.Pointer, bool> Equal;
    public ж<byte> GCData;
    public int32 Str;
    public int32 PtrToThis;
}

partial struct rtMapType {
    /*embed*/ internal rtType rtType;
    public ж<rtType> Key;
    public ж<rtType> Elem;
    public ж<rtType> Bucket;
    public Func<@unsafe.Pointer, uintptr, uintptr> Hasher;
}

partial struct rtEface {
    internal ж<rtMapType> typ;
    internal @unsafe.Pointer data;
}

internal static hashFunc hasherOf2<K>() {
    ref var a = ref heap<any>((any)((map<K, EmptyStruct>)default), out var Ꮡa);
    return (((Ꮡa.Reinterpret<any, rtEface>()).typ.Hasher) is {} fnᴛ1 ? new hashFunc(fnᴛ1) : null);
}

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    return p;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);

    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct point {
    internal nint x, y;
}

partial struct mixed {
    internal @string name;
    internal point at;
    internal any any;
}

partial struct id /*@string*/;

internal static partial void same<K>(@string name, K aʗp, K bʗp, K cʗp) {
    ref var a = ref heap(aʗp.ΔCopy(), out var Ꮡa);
    ref var b = ref heap(bʗp.ΔCopy(), out var Ꮡb);
    ref var c = ref heap(cʗp.ΔCopy(), out var Ꮡc);

    @try(name, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("same[...].func1")] () => {
        foreach (var (_, h) in range(slice<hashFunc>([hasherOf<K>(), hasherOf2<K>()]))) {
            var (x, y, z) = (h(noescape(@unsafe.Pointer.FromPinnedBox(Ꮡa)), 7), h(@unsafe.Pointer.FromPinnedBox(Ꮡb), 7), h(@unsafe.Pointer.FromPinnedBox(Ꮡc), 7));
            System.GC.KeepAlive(Ꮡa);
            fmt.Print(x == y, " ", x == z, " ", x == h(@unsafe.Pointer.FromPinnedBox(Ꮡa), 8), " ");
        }

        fmt.Println(hasherOf<K>()(@unsafe.Pointer.FromPinnedBox(Ꮡa), 9) == hasherOf2<K>()(@unsafe.Pointer.FromPinnedBox(Ꮡb), 9));
    });
}

internal static void main() {
    var text = slice<byte>("go"u8);

    same<nint>("int", 1, 1, 2);
    same("uint8", (uint8)4, (uint8)4, (uint8)5);
    same<int64>("int64", (int64)Δmath.MinInt64, (int64)(Δmath.MinInt64), (int64)0);
    same("string", (@string)"go", (@string)text, (@string)"GO");
    same("id", (id)(@string)"go", (id)text, (id)((@string)"og"));
    same("bool", true, true, false);
    same("float64", 0.0D, Δmath.Copysign(0D, -1D), (float64)1D);
    same("NaN", Δmath.NaN(), Δmath.NaN(), (float64)1D);
    same("complex128", 1D.i(), 1D.i(), 2D.i());
    same("struct", new point(1, 2), new point(1, 2), new point(2, 1));
    same("array", array<nint>([1, 2, 3]), array<nint>([1, 2, 3]), array<nint>([3, 2, 1]));
    same("mixed", new mixed("a", new point(1, 2), (nint)3), new mixed("a", new point(1, 2), (nint)3), new mixed("a", new point(1, 2), (@string)"3"));
    same<any>("any", (nint)1, (nint)1, (@string)"1");
    same<any>("nil", default, default, (nint)1);
    same<fmt.Stringer>("an interface", default, default, default);

    var (p, q) = (@new<nint>(), @new<nint>());
    same("pointer", p, p, q);

    var ch = new channel<nint>(0);
    same("chan", ch, ch, new channel<nint>(0));

    @try("a slice in an any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
        ref var key = ref heap<any>(out var Ꮡkey);

        key = slice<nint>([1]);
        fmt.Println(hasherOf<any>()(@unsafe.Pointer.FromPinnedBox(Ꮡkey), 1));
    });

    @try("an element and a field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        var all = slice<point>([new(1, 2), new(3, 4), new(1, 2)]);
        var (h, w) = (hasherOf<point>(), hasherOf<nint>());
        fmt.Println(h(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 0)), 3) == h(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 2)), 3), h(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 0)), 3) == h(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 1)), 3));
        ref var two = ref heap<nint>(2, out var Ꮡtwo);
        fmt.Println(w(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 0).Ꮡy), 3) == w(@unsafe.Pointer.FromPinnedBox(Ꮡtwo), 3));
    });

    @try("spread", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
        var h = hasherOf<nint>();
        array<nint> used = new(64);

        foreach (var iᴛ1 in range(6400)) {
            ref var i = ref heap(new nint(), out var Ꮡi);
            i = iᴛ1;

            used[h(@unsafe.Pointer.FromPinnedBox(Ꮡi), 11) % 64]++;
        }

        nint least = used[0];
        nint most = used[0];

        foreach (var (_, n) in range(used.ΔRangeSnapshot())) {
            (least, most) = (min(least, n), max(most, n));
        }

        fmt.Println(least > 40, most < 200);
    });

    @try("the header", [GoFunc("main.func4")] () => {
        ref var a = ref heap<any>(((any)new map<@string, nint>{["a"] = 1, ["b"] = 2}), out var Ꮡa);
        var i = Ꮡa.Reinterpret<any, mapIface>();
        fmt.Println(i.typ.typ.size, (uint8)(i.typ.typ.kind & 31), i.typ.key.size, i.typ.elem.size, (uint8)(i.typ.key.kind & 31), i.typ.typ.equal == nil, i.typ.key == i.typ.key);
    });

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    var sums = new slice<bool>(8);

    foreach (var g in range(len(sums))) {
        var sumsʗ1 = sums;
        Ꮡwg.Go([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => {
            var ok = true;

            foreach (var i in range(2000)) {
                ref var a = ref heap<@string>(out var Ꮡa);
                a = fmt.Sprint(i);
                ref var b = ref heap<@string>(out var Ꮡb);
                b = fmt.Sprint(i);
                ok = ok && hasherOf<@string>()(@unsafe.Pointer.FromPinnedBox(Ꮡa), 5) == hasherOf2<@string>()(@unsafe.Pointer.FromPinnedBox(Ꮡb), 5);
            }

            sumsʗ1[g] = ok;
        });
    }

    Ꮡwg.Wait();
    fmt.Println(sums);
}

} // end main_package
