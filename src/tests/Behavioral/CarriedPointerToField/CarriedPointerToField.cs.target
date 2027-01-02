namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

partial struct one {
    public int32 V;
}

partial struct two {
    public int32 A, B;
}

partial struct words {
    public uint32 A, B;
}

[global::go.golib.GoInlineLayout(Size = 40, Align = 8), StructLayout(LayoutKind.Explicit, Size = 40)] partial struct longer {
    [FieldOffset(0)] public uint32 A;
    [FieldOffset(4)] public uint32 B;
    [FieldOffset(8)] public array4<uint64> C;
}

partial struct Δrecord {
    internal @string name;
    internal int32 num;
    internal two pair;
    internal float64 rate;
    internal array<int32> tail = new(3);
    internal uint32 lo;
    internal uint32 hi;
}

partial struct outer {
    internal ж<outer> next;
    internal Δrecord @in;
}

internal static ж<T> view<T>(@unsafe.Pointer p) { return @unsafe.Pointer.To<T>(p); }

internal static ж<words> asWords(@unsafe.Pointer p) { return @unsafe.Pointer.To<words>(p); }

internal static /*[4]*/ ж<array<byte>> bytesOf(@unsafe.Pointer p) { return @unsafe.Pointer.ToArray<byte>(p, 4); }

internal static /*[3]*/ ж<array<uint32>> unsignedOf(@unsafe.Pointer p) { return @unsafe.Pointer.ToArray<uint32>(p, 3); }

internal static slice<slice<byte>> garbage;

internal static void churn() {
    for (nint i = 0; i < 3000; i++) {
        garbage = append(garbage, new slice<byte>(300 + i % 900));

        if (len(garbage) > 200) {
            garbage = default;
        }
    }

    garbage = default;
    runtime.GC();
    runtime.GC();
}

partial struct kept {
    internal ж<Δrecord> r;
    internal Action<nint> store;
    internal Func<nint, bool> right;
}

internal static kept /*k*/ make1(nint way, ж<Δrecord> Ꮡr) {
    kept k = default;
    ref var r = ref Ꮡr.DerefOrNull();

    k.r = Ꮡr;

    switch (way) {
    case 0: {
        var q = view<uint32>(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡnum));
        var qʗ1 = q;
        k.store = [GoFunc("make1.func1")] (nint n) => {
            qʗ1.Value = (uint32)n;
        };
        var qʗ2 = q;
        k.right = [GoFunc("make1.func2")] (nint n) => Ꮡr.Value.num == (int32)n && qʗ2.Value == (uint32)n;
        break;
    }
    case 1: {
        var q = asWords(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡpair));
        var qʗ3 = q;
        k.store = [GoFunc("make1.func3")] (nint n) => {
            qʗ3.B = (uint32)n;
        };
        var qʗ4 = q;
        k.right = [GoFunc("make1.func4")] (nint n) => Ꮡr.Value.pair.B == (int32)n && @unsafe.Pointer.FromPinnedBox(qʗ4) == @unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡpair);
        break;
    }
    case 2: {
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡrate);
        var q = @unsafe.Pointer.To<uint64>(p);
        var qʗ5 = q;
        k.store = [GoFunc("make1.func5")] (nint n) => {
            qʗ5.Value = (uint64)n;
        };
        k.right = [GoFunc("make1.func6")] (nint n) => ~Ꮡr.Ꮡrate.Reinterpret<float64, uint64>() == (uint64)n;
        break;
    }
    case 3: {
        var q = @unsafe.Pointer.To<one>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡnum), 0));
        var qʗ6 = q;
        k.store = [GoFunc("make1.func7")] (nint n) => {
            qʗ6.V = (int32)n;
        };
        var qʗ7 = q;
        k.right = [GoFunc("make1.func8")] (nint n) => Ꮡr.Value.num == (int32)n && qʗ7.V == (int32)n;
        break;
    }
    case 4: {
        var q = bytesOf(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡnum));
        var qʗ8 = q;
        k.store = [GoFunc("make1.func9")] (nint n) => {
            (qʗ8.Value[0], qʗ8.Value[1], qʗ8.Value[2], qʗ8.Value[3]) = ((byte)n, (byte)(n >> 8), 0, 0);
        };
        k.right = [GoFunc("make1.func10")] (nint n) => Ꮡr.Value.num == (int32)n;
        break;
    }
    case 5: {
        var q = unsignedOf(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡtail));
        var qʗ9 = q;
        k.store = [GoFunc("make1.func11")] (nint n) => {
            qʗ9.Value[2] = (uint32)n;
        };
        k.right = [GoFunc("make1.func12")] (nint n) => Ꮡr.Value.tail[2] == (int32)n;
        break;
    }
    case 6: {
        var q = view<uint64>(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡlo));
        var qʗ10 = q;
        k.store = [GoFunc("make1.func13")] (nint n) => {
            qʗ10.Value = (uint64)n << 32 | (uint64)n;
        };
        var qʗ11 = q;
        k.right = [GoFunc("make1.func14")] (nint n) => Ꮡr.Value.lo == (uint32)n && Ꮡr.Value.hi == (uint32)n && qʗ11.Value >> 32 == (uint64)n;
        break;
    }
    case 7: {
        var m = new map<@unsafe.Pointer, bool>{[@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡpair.ᏑB)] = true};
        ж<uint32> q = default;

        foreach (var (p, _) in m) {
            q = @unsafe.Pointer.To<uint32>(p);
        }

        var qʗ12 = q;
        k.store = [GoFunc("make1.func15")] (nint n) => {
            qʗ12.Value = (uint32)n;
        };
        k.right = [GoFunc("make1.func16")] (nint n) => Ꮡr.Value.pair.B == (int32)n;
        break;
    }
    case 8: {
        var q = @unsafe.Pointer.To<longer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡr.Ꮡlo), 0));
        var qʗ13 = q;
        k.store = [GoFunc("make1.func17")] (nint n) => {
            qʗ13.B = (uint32)n;
        };
        var qʗ14 = q;
        k.right = [GoFunc("make1.func18")] (nint n) => Ꮡr.Value.hi == (uint32)n && qʗ14.B == (uint32)n;
        break;
    }}

    return k;
}

internal static slice<@string> ways = ["generic function", "function", "variable", "moved by nothing", "array of bytes", "array", "two fields", "map key", "longer struct"];

internal static partial void main() {
    foreach (var (where, name) in range(slice<@string>(["variable", "element", "field of a struct"]))) {
        foreach (var (way, text) in range(ways)) {
            slice<kept> all = default;

            for (nint i = 0; i < 60; i++) {
                _ = new slice<byte>(200 + i % 7 * 40);
                ж<Δrecord> r = default;

                switch (where) {
                case 0: {
                    r = Ꮡ(new Δrecord(name: "r"));
                    break;
                }
                case 1: {
                    var s = new slice<Δrecord>(3, () => new());
                    s[1].name = "s";
                    r = Ꮡ(s, 1);
                    break;
                }
                case 2: {
                    r = Ꮡ((Ꮡ(new outer(@in: new Δrecord(name: "o")))).@in);
                    break;
                }}

                all = append(all, make1(way, r));
            }

            churn();
            nint lost = 0;

            foreach (var (i, k) in range(all)) {
                k.store(i + 1);
            }

            churn();

            foreach (var (i, k) in range(all)) {
                if (!k.right(i + 1)) {
                    lost++;
                }
            }

            fmt.Println(name + ",", text + ":", lost, "lost");
        }
    }
}

} // end main_package
