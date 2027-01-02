namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

partial struct Plain<T> {
    public T A;
    public array<int16> Arr = new(4);
    public int32 B;
}

partial struct Mixed<T> {
    public T A;
    public array<int16> Arr = new(4);
    public @string B;
}

internal static @unsafe.Pointer at(uintptr u) { return (@unsafe.Pointer)u; }

partial struct way {
    internal @string name;
    internal Func<ж<int16>> of;
}

internal static slice<way> ways<S>(ж<S> x, uintptr offset) {
    var start = offset - 4;
    [GoFunc("ways[...].func1")] reflect.Value arr() => reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("Arr");
    var arrʗ1 = arr;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func2")] reflect.Value elem() => arrʗ1().Index(2);
    @unsafe.Pointer up = @unsafe.Pointer.FromPinnedBox(x);



        var elemʗ1 = elem;

        var elemʗ2 = elem;

        var elemʗ3 = elem;

        var elemʗ4 = elem;

        var elemʗ5 = elem;

        var elemʗ6 = elem;






        var elemʗ7 = elem;

        var arrʗ2 = arr;

        var arrʗ3 = arr;



        var arrʗ4 = arr;

        var arrʗ5 = arr;

        var arrʗ6 = arr;

        var arrʗ7 = arr;

        var arrʗ8 = arr;
    return new way[]{
        new("moved from the struct", [GoFunc("ways[...].func3")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(up, offset))),
        new("the struct's number and the offset", [GoFunc("ways[...].func4")] () => @unsafe.Pointer.To<int16>(at((uintptr)up + offset))),
        new("the same in one expression", [GoFunc("ways[...].func5")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), offset))),
        new("reflect's pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func6")] () => elemʗ1().Addr().Interface()._<ж<int16>>()),
        new("UnsafeAddr, kept", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func7")] () => @unsafe.Pointer.To<int16>(at(elemʗ2().UnsafeAddr()))),
        new("Pointer, kept", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func8")] () => @unsafe.Pointer.To<int16>(at(elemʗ3().Addr().Pointer()))),
        new("UnsafePointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func9")] () => @unsafe.Pointer.To<int16>(elemʗ4().Addr().UnsafePointer())),
        new("UnsafeAddr", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func10")] () => @unsafe.Pointer.To<int16>((@unsafe.Pointer)elemʗ5().UnsafeAddr())),
        new("Pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func11")] () => @unsafe.Pointer.To<int16>((@unsafe.Pointer)elemʗ6().Addr().Pointer())),
        new("moved by nothing", [GoFunc("ways[...].func12")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int16>(@unsafe.Add(up, offset))), 0))),
        new("its number, moved by nothing", [GoFunc("ways[...].func13")] () => @unsafe.Pointer.To<int16>(at((uintptr)@unsafe.Pointer.To<int16>(@unsafe.Add(up, offset)) + 0))),
        new("moved from an element before", [GoFunc("ways[...].func14")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int16>(@unsafe.Add(up, start))), 4))),
        new("the number of an element before", [GoFunc("ways[...].func15")] () => @unsafe.Pointer.To<int16>(at((uintptr)@unsafe.Pointer.To<int16>(@unsafe.Add(up, start)) + 4))),
        new("moved back from behind", [GoFunc("ways[...].func16")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(@unsafe.Add(up, offset + 2), -2))),
        new("made as another type first", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func17")] () => (@unsafe.Pointer.To<int8>(at(elemʗ7().UnsafeAddr()))).Reinterpret<int8, int16>()),
        new("UnsafeAddr of the array, moved", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func18")] () => @unsafe.Pointer.To<int16>(@unsafe.Add((@unsafe.Pointer)arrʗ2().UnsafeAddr(), 4))),
        new("UnsafeAddr of the array, its number", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func19")] () => @unsafe.Pointer.To<int16>(at(arrʗ3().UnsafeAddr() + 4))),
        new("through an array pointer", [GoFunc("ways[...].func20")] () => @unsafe.Pointer.Element<int16>(@unsafe.Add(up, start), 2, 4)),
        new("through unsafe.Slice", [GoFunc("ways[...].func21")] () => Ꮡ(@unsafe.Slice(@unsafe.Pointer.To<int16>(@unsafe.Add(up, start)), 4), 2)),
        new("UnsafePointer of the array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func22")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(arrʗ4().Addr().UnsafePointer(), 4))),
        new("Pointer of the array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func23")] () => @unsafe.Pointer.To<int16>(@unsafe.Add((@unsafe.Pointer)arrʗ5().Addr().Pointer(), 4))),
        new("the array's own pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func24")] () => @unsafe.Pointer.To<int16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(arrʗ6().Addr().Interface()._<ж<array<int16>>>(4)), 4))),
        new("a slice of the array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func25")] () => Ꮡ(arrʗ7().Slice(0, 4).Interface()._<slice<int16>>(), 2)),
        new("a slice converted to an array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ways[...].func26")] () => arrʗ8().Slice(0, 4).Convert(reflect.TypeOf(ж<ж<array<int16>>>.NilBoxOfDims(4L)).Elem()).Interface()._<ж<array<int16>>>(4).at<int16>(2))
    }.slice();
}

internal static partial void ask<S>(@string what, Func<(ж<S>, Func<ж<int16>>)> mk, uintptr offset) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ask[...].func1")] (@string, @string, ж<int16>, ж<int16>) pair(nint i, nint j) {
        var (x, direct) = mk();
        var all = append(ways(x, offset), new way("the variable's own", direct));
        var evalᴛ1 = all[i].of();
        var evalᴛ2 = all[j].of();
        return (all[i].name, all[j].name, evalᴛ1, evalᴛ2);
    }

    nint typed = default, bare = default, typedKey = default, bareKey = default, number = default, stored = default;
    nint n = len(ways(@new<S>(), offset)) + 1;

    foreach (var i in range(n)) {
        foreach (var j in range(n)) {
            var (_, _, pΔ1, qΔ1) = pair(i, j); if (pΔ1 == qΔ1) {
                typed++;
            }

            var (_, _, pΔ2, qΔ2) = pair(i, j); if (@unsafe.Pointer.FromPinnedBox(pΔ2) == @unsafe.Pointer.FromPinnedBox(qΔ2)) {
                bare++;
            }

            var (_, _, pΔ3, qΔ3) = pair(i, j); if ((new map<ж<int16>, bool>{[pΔ3] = true})[qΔ3]) {
                typedKey++;
            }

            var (_, _, pΔ4, qΔ4) = pair(i, j); if ((new map<@unsafe.Pointer, bool>{[@unsafe.Pointer.FromPinnedBox(pΔ4)] = true})[@unsafe.Pointer.FromPinnedBox(qΔ4)]) {
                bareKey++;
            }

            var (_, _, pΔ5, qΔ5) = pair(i, j); if ((uintptr)pΔ5 == (uintptr)qΔ5) {
                number++;
            }

            var (a, b, p, q) = pair(i, j);
            p.Value = 7;

            if (q.Value == 7) {
                stored++;
            } else {
                fmt.Println(what, "apart:", a, "and", b);
            }
        }
    }

    fmt.Println(what, "pairs:", n * n, "==:", typed, bare, "keys:", typedKey, bareKey, "numbers:", number, "stores:", stored);
}

internal static void main() {
    var offset = /* unsafe.Offsetof(Plain[int64]{}.Arr) */ (uintptr)8 + 4;

    ask("no reference", [GoFunc("main.func1")] (ж<Plain<int64>>, Func<ж<int16>>) () => {
        var x = @new<Plain<int64>>();
        var xʗ1 = x;
        return (x, [GoFunc("main.func1.1")] () => xʗ1.at(Plain<int64>.ᏑArr, 2));
    }, offset);
    ask("a string", [GoFunc("main.func2")] (ж<Mixed<int64>>, Func<ж<int16>>) () => {
        var x = @new<Mixed<int64>>();
        var xʗ2 = x;
        return (x, [GoFunc("main.func2.1")] () => xʗ2.at(Mixed<int64>.ᏑArr, 2));
    }, offset);
    ask("no reference, in a slice", [GoFunc("main.func3")] (ж<Plain<int64>>, Func<ж<int16>>) () => {
        var s = new slice<Plain<int64>>(3, () => new());
        var sʗ1 = s;
        return (Ꮡ(s, 1), [GoFunc("main.func3.1")] () => Ꮡ(sʗ1, 1).at(Plain<int64>.ᏑArr, 2));
    }, offset);
    ask("a string, in a slice", [GoFunc("main.func4")] (ж<Mixed<int64>>, Func<ж<int16>>) () => {
        var s = new slice<Mixed<int64>>(3, () => new());
        var sʗ2 = s;
        return (Ꮡ(s, 1), [GoFunc("main.func4.1")] () => Ꮡ(sʗ2, 1).at(Mixed<int64>.ᏑArr, 2));
    }, offset);
    structsInAnArray();
}

[global::go.golib.GoInlineLayout(Size = 4, Align = 2), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct item {
    [FieldOffset(0)] public int8 F0;
    [FieldOffset(2)] public int16 F1;
}

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] internal partial struct structsInAnArray_type /*dyn*/ {
    [FieldOffset(0)] public float64 A0;
    [FieldOffset(8)] public array3<item> M;
}

internal static void structsInAnArray() {
    var x = @new<structsInAnArray_type>();

    foreach (var i in range(/* x.M */ 3)) {
        var p = @unsafe.Pointer.To<int8>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), 8 + (uintptr)i * /* unsafe.Sizeof(item{}) */ (uintptr)4));
        var q = reflect.ValueOf(x.OrTypedNil()).Elem().Field(1).Index(i).Field(0).Addr().Interface()._<ж<int8>>();
        p.Value = (int8)((int8)i + 1);
        fmt.Println("a struct in an array:", p == q, q == p, new map<ж<int8>, nint>{[q] = 1}[p], q.Value);
    }
}

} // end main_package
