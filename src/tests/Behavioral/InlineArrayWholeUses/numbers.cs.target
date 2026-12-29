namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 40, Align = 8), StructLayout(LayoutKind.Explicit, Size = 40)] public partial struct buoy {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] public array4<float64> Marks;
}

[global::go.golib.GoInlineLayout(Size = 344, Align = 8), StructLayout(LayoutKind.Explicit, Size = 344)] partial struct Δchannel {
    [FieldOffset(0)] public float64 Depth;
    [FieldOffset(8)] public array8<buoy> Buoys;
    [FieldOffset(328)] public array3<uint32> Tail;
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct block {
    [FieldOffset(0)] public int32 N;
    [FieldOffset(4)] public uint8 B;
}

[global::go.golib.GoInlineLayout(Size = 36, Align = 4), StructLayout(LayoutKind.Explicit, Size = 36)] partial struct pulleys {
    [FieldOffset(0)] public array4<block> Blocks;
    [FieldOffset(32)] public int16 Last;
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct gauge {
    [FieldOffset(0)] public array2<float64> Marks;
    [FieldOffset(16)] public array4<float32> Levels;
}

partial struct tackle {
    public map<@string, nint> Crew;
    /*embed*/ internal gauge gauge;
    public int64 N;
    /*embed*/ internal pulleys pulleys;
}

internal static @unsafe.Pointer at(uintptr number) { return (@unsafe.Pointer)number; }

internal static reflect.Value marks(ж<Δchannel> c) {
    return reflect.ValueOf(c.OrTypedNil()).Elem().FieldByName("Buoys").Index(2).FieldByName("Marks");
}

internal static partial ж<int64> alone() {
    var c = @new<Δchannel>();
    marks(c).Index(1).SetFloat(1.5D);

    return @unsafe.Pointer.To<int64>(marks(c).UnsafeAddrPointer());
}

internal static void numbers() {
    var c = @new<Δchannel>();
    var offset = /* unsafe.Offsetof(c.Buoys) */ (uintptr)8 + 2 * /* unsafe.Sizeof(buoy{}) */ (uintptr)40 + /* unsafe.Offsetof(buoy{}.Marks) */ (uintptr)8;
    var names = slice<@string>(["add", "reflect", "float64", "int64", "array", "array of bits", "in one step", "number", "uint32"]);
        var cʗ1 = c;

        var cʗ2 = c;

        var cʗ3 = c;

        var cʗ4 = c;

        var cʗ5 = c;

        var cʗ6 = c;

        var cʗ7 = c;

        var cʗ8 = c;

        var cʗ9 = c;
    var ways = new Func<@unsafe.Pointer>[]{
        [GoFunc("numbers.func1")] @unsafe.Pointer () => @unsafe.Add(@unsafe.Pointer.FromPinnedBox(cʗ1), offset),
        [GoFunc("numbers.func2")] @unsafe.Pointer () => marks(cʗ2).Addr().UnsafePointer(),
        [GoFunc("numbers.func3")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<float64>(at(marks(cʗ3).UnsafeAddr()))),
        [GoFunc("numbers.func4")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int64>(at(marks(cʗ4).UnsafeAddr()))),
        [GoFunc("numbers.func5")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<float64>(at(marks(cʗ5).UnsafeAddr()), 4)),
        [GoFunc("numbers.func6")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<uint64>(at(marks(cʗ6).UnsafeAddr()), 2)),
        [GoFunc("numbers.func7")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int64>(marks(cʗ7).UnsafeAddrPointer())),
        [GoFunc("numbers.func8")] @unsafe.Pointer () => at(marks(cʗ8).UnsafeAddr()),
        [GoFunc("numbers.func9")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint32>(at(marks(cʗ9).Addr().Pointer())))
    }.slice();
    @unsafe.Pointer second = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(c), offset + 8);
    nint equal = 0;
    nint asKeys = 0;
    nint others = 0;

    foreach (var (i, p) in range(ways)) {
        foreach (var (j, q) in range(ways)) {
            if (p() == q()) {
                equal++;
            } else {
                fmt.Println("numbers: unequal:", names[i], names[j]);
            }
            if ((new map<@unsafe.Pointer, nint>{[p()] = 1})[q()] == 1) {
                asKeys++;
            }
        }
        if (p() != second && second != p()) {
            others++;
        }
    }

    (@unsafe.Pointer.To<float64>(ways[3]())).Value = 2.5D;
    var evalᴛ1 = ways[8]();
    var evalᴛ2 = marks(c);
    var evalᴛ3 = evalᴛ2.Index(0);
    var evalᴛ4 = evalᴛ3.Float();
    fmt.Println("numbers:", equal, asKeys, others, ~@unsafe.Pointer.To<float64>(evalᴛ1), evalᴛ4);

    nint lost = 0;

    foreach (var _ᴛ1 in range(20)) {
        var p = alone();
        var junk = new slice<slice<byte>>(200);

        foreach (var i in range(len(junk))) {
            junk[i] = new slice<byte>(512);

            foreach (var j in range(len(junk[i]))) {
                junk[i][j] = 0xff;
            }
        }

        runtime.GC();

        if (~@unsafe.Pointer.To<float64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), 8)) != 1.5D) {
            lost++;
        }

        runtime.KeepAlive(junk);
    }

    fmt.Println("numbers: lost", lost);
}

internal static void moved() {
    var t = @new<tackle>();
    var place = /* unsafe.Offsetof(t.pulleys) */ (uintptr)48;
    var names = slice<@string>(["cast", "add", "from a level", "from the last"]);
        var tʗ1 = t;

        var tʗ2 = t;

        var tʗ3 = t;

        var tʗ4 = t;
    var ways = new Func<ж<int32>>[]{
        [GoFunc("moved.func1")] () => tʗ1.Ꮡpulleys.Reinterpret<pulleys, int32>(),
        [GoFunc("moved.func2")] () => @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(tʗ2), place)),
        [GoFunc("moved.func3")] () => {
            var level = @unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(tʗ3.Ꮡgauge), 16));
            return @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(level), 24));
        },
        [GoFunc("moved.func4")] () => @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(tʗ4.of(tackle.ᏑLast)), -32))
    }.slice();

    foreach (var (i, p) in range(ways)) {
        p().Value = (int32)(20 + i);
        var number = (uintptr)p();
        (@unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t.Ꮡgauge), 24))).Value = 1.5F;
        (@unsafe.Pointer.To<uint8>(at(number + 4))).Value = (uint8)(30 + i);
        runtime.GC();

        nint equal = 0;

        foreach (var (_, q) in range(ways)) {
            if (p() == q() && (uintptr)q() == number && fmt.Sprintf("%p"u8, q().OrTypedNil()) == fmt.Sprintf("%#x"u8, number)) {
                equal++;
            }
        }

        var evalᴛ1 = at(number);
        var evalᴛ2 = at(number - 16);
        fmt.Println("moved:", names[i], number - (uintptr)t, equal, ~@unsafe.Pointer.To<int32>(evalᴛ1),
            ~@unsafe.Pointer.To<float32>(evalᴛ2), t.Blocks[0].N, t.Blocks[0].B);
    }
}

internal static void converted() {
    var c = @new<Δchannel>();
        var cʗ1 = c;

        var cʗ2 = c;

        var cʗ3 = c;
    var ways = new Func<ж<array<float64>>>[]{
        [GoFunc("converted.func1")] [return: GoSigDims("func()([4])")] () => marks(cʗ1).Slice(0, 4).Convert(reflect.TypeOf(ж<ж<array<float64>>>.NilBoxOfDims(4L)).Elem()).Interface()._<ж<array<float64>>>(4),
        [GoFunc("converted.func2")] [return: GoSigDims("func()([4])")] () => Ꮡ(array<float64>.Alias(marks(cʗ2).Slice(0, 4).Interface()._<slice<float64>>(), 4)),
        [GoFunc("converted.func3")] [return: GoSigDims("func()([4])")] () => marks(cʗ3).Addr().Interface()._<ж<array<float64>>>(4)
    }.slice();
    nint equal = 0;
    nint asKeys = 0;

    foreach (var (_, p) in range(ways)) {
        foreach (var (_, q) in range(ways)) {
            if (p() == q() && @unsafe.Pointer.FromPinnedBox(p()) == @unsafe.Pointer.FromPinnedBox(q())) {
                equal++;
            }
            if ((GoReflect.WithMapKeyDims(new map<ж<array<float64>>, nint>{[p()] = 1}, 4))[q()] == 1) {
                asKeys++;
            }
        }

        p().Value[3] += 0.5D;
    }

    fmt.Println("converted:", equal, asKeys, marks(c).Index(3).Float());
}

} // end main_package
