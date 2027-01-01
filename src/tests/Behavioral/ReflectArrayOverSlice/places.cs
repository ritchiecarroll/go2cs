namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using ꓸꓸꓸunsafeꓸPointer = variadic<unsafe_package.Pointer>;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] public partial struct half {
    [FieldOffset(0)] public int64 A;
    [FieldOffset(8)] public array2<uint64> C;
}

[global::go.golib.GoInlineLayout(Size = 24, Align = 4), StructLayout(LayoutKind.Explicit, Size = 24)] public partial struct keyed {
    [FieldOffset(0)] public array4<int32> K;
    [FieldOffset(16)] public array3<uint16> D;
}

[global::go.golib.GoInlineLayout(Size = 152, Align = 8), StructLayout(LayoutKind.Explicit, Size = 152)] partial struct holder {
    [FieldOffset(0)] public int64 H;
    [FieldOffset(8)] public array2<half> Arr;
    [FieldOffset(56)] public array3<keyed> Keys;
    [FieldOffset(128)] [GoInlineArrayNamed<array<array<int32>>>] public array3<array2<int32>> Mat;
}

internal static void moved() {
    var (b, n, a) = (new slice<byte>((nint)(/* unsafe.Sizeof(holder{}) */ (uintptr)152)), new slice<int64>((nint)(/* unsafe.Sizeof(holder{}) */ (uintptr)152 / 8 + 1)), Ꮡ(new array<uint32>(64)));
    foreach (var (_, x) in range(slice<ж<holder>>([Ꮡ(b, 0).Reinterpret<byte, holder>(), Ꮡ(n, 0).Reinterpret<int64, holder>(), a.Reinterpret<array<uint32>, holder>(), @new<holder>()]))) {
        x.Arr[1].C[1] = 7;
        var o = /* unsafe.Offsetof(x.Arr) */ (uintptr)8 + /* unsafe.Sizeof(half{}) */ (uintptr)24 + /* unsafe.Offsetof(x.Arr[1].C) */ (uintptr)8;
        var p = @unsafe.Pointer.ToArray<uint64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), 2);
        var q = @unsafe.Pointer.ToArray<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), 4);
        p.ElementRef(0)++;
        q.ElementRef(3)++;
        fmt.Println(p.Value, q.Value, x.Arr[1], @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(q));
    }
}

internal static void places() {
    var b = new slice<byte>((nint)(2 * /* unsafe.Sizeof(holder{}) */ (uintptr)152));
    var w = new slice<uint64>((nint)(/* unsafe.Sizeof(holder{}) */ (uintptr)152 / 8 + 1));
    foreach (var (_, x) in range(slice<ж<holder>>([@new<holder>(), Ꮡ(b, /* unsafe.Sizeof(holder{}) */ (uintptr)152).Reinterpret<byte, holder>(), Ꮡ(w, 0).Reinterpret<uint64, holder>()]))) {
        var v = reflect.ValueOf(x.OrTypedNil()).Elem();
        var n = (uintptr)x;

        var (c, o) = (v.Field(1).Index(1).Field(1), /* unsafe.Offsetof(x.Arr) */ (uintptr)8 + /* unsafe.Sizeof(half{}) */ (uintptr)24 + /* unsafe.Offsetof(x.Arr[1].C) */ (uintptr)8);
        var (p, q) = (c.Addr().Interface()._<ж<array<uint64>>>(2), @unsafe.Pointer.ToArray<uint64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), 2));
        same("array", c, p == q && AreEqual(((any)p.OrTypedNil(2L)), ((any)q.OrTypedNil(2L))) && GoReflect.WithMapKeyDims(new map<ж<array<uint64>>, nint>{[p] = 1}, 2)[q] == 1, @unsafe.Pointer.FromPinnedBox(p), @unsafe.Pointer.FromPinnedBox(q), (@unsafe.Pointer)(n + o),
            @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), @unsafe.Pointer.FromPinnedBox(p.at<uint64>(0)), @unsafe.Pointer.FromPinnedBox(q.at<uint64>(0)), @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint64>((@unsafe.Pointer)(n + o))));

        var k = v.Field(2).Index(2).Field(0);
        o = /* unsafe.Offsetof(x.Keys) */ (uintptr)56 + 2 * /* unsafe.Sizeof(keyed{}) */ (uintptr)24;
        var (r, s) = (k.Addr().Interface()._<ж<array<int32>>>(4), @unsafe.Pointer.ToArray<int32>((@unsafe.Pointer)(n + o), 4));
        same("first field", k, r == s && AreEqual(((any)r.OrTypedNil(4L)), ((any)s.OrTypedNil(4L))) && new map<any, nint>{[r.OrTypedNil(4L)] = 1}[s.OrTypedNil(4L)] == 1, @unsafe.Pointer.FromPinnedBox(r), @unsafe.Pointer.FromPinnedBox(s), (@unsafe.Pointer)(n + o),
            @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), @unsafe.Pointer.FromPinnedBox(r.at<int32>(0)), @unsafe.Pointer.FromPinnedBox(s.at<int32>(0)), @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), 3)));

        var m = v.Field(3).Index(1);
        o = /* unsafe.Offsetof(x.Mat) */ (uintptr)128 + 8;
        var (t, u) = (m.Addr().Interface()._<ж<array<int32>>>(2), @unsafe.Pointer.ToArray<int32>((@unsafe.Pointer)(n + o), 2));
        same("row", m, t == u && AreEqual(((any)t.OrTypedNil(2L)), ((any)u.OrTypedNil(2L))) && GoReflect.WithMapKeyDims(new map<ж<array<int32>>, nint>{[u] = 1}, 2)[t] == 1, @unsafe.Pointer.FromPinnedBox(t), @unsafe.Pointer.FromPinnedBox(u), (@unsafe.Pointer)(n + o),
            @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o), @unsafe.Pointer.FromPinnedBox(t.at<int32>(0)), @unsafe.Pointer.FromPinnedBox(u.at<int32>(0)), @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int32>((@unsafe.Pointer)(n + o))));

        (p.Value[1], q.ElementRef(0), r.Value[3], s.ElementRef(0), t.Value[1], u.ElementRef(0)) = (1, 2, 3, 4, 5, 6);
        fmt.Println(x.Value);
    }
}

internal static void same(@string name, reflect.Value v, bool typed, params ꓸꓸꓸunsafeꓸPointer psʗp) {
    var ps = psʗp.slice();

    ps = append(ps, v.Addr().UnsafePointer(), v.Index(0).Addr().UnsafePointer(), (@unsafe.Pointer)v.UnsafeAddr());
    nint wrong = 0;
    foreach (var (i, p) in range(ps)) {
        foreach (var (j, q) in range(ps)) {
            if (p != q || (new map<@unsafe.Pointer, nint>{[p] = 1})[q] != 1 || (uintptr)p != (uintptr)q) {
                fmt.Println(name, i, j, p == q, (new map<@unsafe.Pointer, nint>{[p] = 1})[q], (uintptr)p == (uintptr)q);
                wrong++;
            }
        }
    }
    fmt.Println(name, typed, len(ps), wrong);
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct winch {
    [FieldOffset(0)] public int32 N;
    [FieldOffset(4)] public uint8 B;
}

[global::go.golib.GoInlineLayout(Size = 36, Align = 4), StructLayout(LayoutKind.Explicit, Size = 36)] partial struct locker {
    [FieldOffset(0)] public array4<winch> Winches;
    [FieldOffset(32)] public int16 Last;
}

partial struct crewed {
    public map<@string, nint> Crew;
    public int64 N;
    /*embed*/ internal locker locker;
}

internal static void crew() {
    var b = @new<crewed>();
    var number = (uintptr)@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 24));
    var cast = @unsafe.Pointer.Element<winch>(@unsafe.Pointer.FromPinnedBox(b.Ꮡlocker), 1, 4).ᏑN;
    var added = @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 24));
    var back = @unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b.Ꮡlocker.ᏑLast), -24));
    cast.Value = 7;
    fmt.Println("crew", number != 0, cast == added, cast == back, added == back, @unsafe.Pointer.FromPinnedBox(cast) == @unsafe.Pointer.FromPinnedBox(added),
        (uintptr)cast == (uintptr)added, added.Value, back.Value);
}

} // end main_package
