namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct gauges {
    [FieldOffset(0)] public array2<float64> Marks;
    [FieldOffset(16)] public array4<float32> Levels;
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct screw {
    [FieldOffset(0)] public int32 N;
    [FieldOffset(4)] public uint8 B;
}

[global::go.golib.GoInlineLayout(Size = 36, Align = 4), StructLayout(LayoutKind.Explicit, Size = 36)] partial struct stern {
    [FieldOffset(0)] public array4<screw> Screws;
    [FieldOffset(32)] public int16 Last;
}

partial struct barge {
    public map<@string, nint> Crew;
    /*embed*/ internal gauges gauges;
    public int64 N;
    /*embed*/ internal stern stern;
}

internal static uintptr number;

internal partial struct spellings_firsts /*dyn*/ {
    internal @string name;
    internal Func<ж<barge>, uintptr> take;
}

internal static partial void spellings() {
    var firsts = new spellings_firsts[]{
        new("none", [GoFunc("spellings.func1")] (ж<barge> b) => (uintptr)(0)),
        new("last", [GoFunc("spellings.func2")] (ж<barge> b) => (uintptr)b.Ꮡstern.ᏑLast),
        new("moved last", [GoFunc("spellings.func3")] (ж<barge> b) => (uintptr)@unsafe.Pointer.To<int16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡstern), 32))),
        new("stern", [GoFunc("spellings.func4")] (ж<barge> b) => (uintptr)b.Ꮡstern),
        new("second screw", [GoFunc("spellings.func5")] (ж<barge> b) => (uintptr)@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 56))),
        new("gauges", [GoFunc("spellings.func6")] (ж<barge> b) => (uintptr)b.Ꮡgauges)
    }.slice();

    foreach (var (_, first) in range(firsts)) {
        var b = @new<barge>();
        number = first.take(b);
        var names = slice<@string>(["cast", "add 0", "from b", "from Last", "from gauges", "from N", "in two steps", "from a level",
            "screw", "moved screw", "array", "moved array", "slice"]);
        var ways = slice<ж<int32>>([
            b.Ꮡstern.Reinterpret<stern, int32>(),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡstern), 0)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 48)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡstern.ᏑLast), -32)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡgauges), 40)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.ᏑN), 8)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡgauges), 16), 24)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡgauges), 16))), 24)),
            b.Ꮡstern.Reinterpret<stern, screw>().ᏑN,
            @unsafe.Pointer.To<screw>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 48)).ᏑN,
            @unsafe.Pointer.Element<screw>(@unsafe.Pointer.FromPinnedBox(b.Ꮡstern), 0, 4).ᏑN,
            @unsafe.Pointer.Element<screw>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 48), 0, 4).ᏑN,
            Ꮡ(@unsafe.Slice(b.Ꮡstern.Reinterpret<stern, screw>(), 4), 0).ᏑN
        ]);
        var second = @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 56));
        nint equal = 0;
        nint asKeys = 0;
        nint others = 0;

        foreach (var (i, p) in range(ways)) {
            foreach (var (j, q) in range(ways)) {
                if (p == q) {
                    equal++;
                } else {
                    fmt.Println("spellings: unequal:", first.name, names[i], names[j]);
                }
                if ((new map<ж<int32>, nint>{[p] = 1})[q] == 1) {
                    asKeys++;
                }
            }
            if (p != second && second != p) {
                others++;
            }
        }

        ways[0].Value = 7;
        fmt.Println("spellings:", first.name, equal, asKeys, others, ways[7].Value, ways[12].Value);
    }
}

} // end main_package
