namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using ꓸꓸꓸbool = variadic<bool>;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] partial struct T {
    [FieldOffset(0)] public int64 A;
    [FieldOffset(8)] public array2<uint64> C;
}
public partial struct key /*[4]int32*/;
[global::go.golib.GoInlineLayout(Size = 24, Align = 4), StructLayout(LayoutKind.Explicit, Size = 24)] partial struct V {
    [FieldOffset(0)] [GoInlineArrayNamed<key>] public array4<int32> K;
    [FieldOffset(16)] public int16 S;
    [FieldOffset(18)] public array3<uint16> D;
}
partial struct Ts /*[2]T*/;
partial struct Vs /*[3]V*/;
[global::go.golib.GoInlineLayout(Size = 36, Align = 4), StructLayout(LayoutKind.Explicit, Size = 36)] partial struct W {
    [FieldOffset(0)] public int32 H;
    [FieldOffset(4)] public V V;
    [FieldOffset(28)] public array2<uint32> E;
}
[global::go.golib.GoInlineLayout(Size = 304, Align = 8), StructLayout(LayoutKind.Explicit, Size = 304)] partial struct U {
    [FieldOffset(0)] public int64 H;
    [FieldOffset(8)] public array2<T> Arr;
    [FieldOffset(56)] [GoInlineArrayNamed<Ts>] public array2<T> N;
    [FieldOffset(104)] public array2<V> Vp;
    [FieldOffset(152)] [GoInlineArrayNamed<Vs>] public array3<V> Vn;
    [FieldOffset(224)] public array2<W> Ws;
    [FieldOffset(296)] public array5<byte> Q;
}

partial struct way {
    internal @string name;
    internal Func<@unsafe.Pointer> f;
}

internal static nint answers, unlike;

internal static void check(@string name, params ꓸꓸꓸbool gotʗp) {
    var got = gotʗp.sslice();

    foreach (var (i, ok) in range(got)) {
        answers++;
        if (!ok) {
            unlike++;
            fmt.Println("  unlike:", name, i);
        }
    }
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            unlike++;
            fmt.Println("  panic:", name, e);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pairs(slice<way> ways) {
    foreach (var (i, vᴛ1) in range(ways)) {
        ref var a = ref heap(new way(), out var Ꮡa);
        a = vᴛ1;

        foreach (var (_, vᴛ2) in range(ways.slice(i + 1))) {
            ref var b = ref heap(new way(), out var Ꮡb);
            b = vᴛ2;

            var aʗ1 = a;
            var bʗ1 = b;
            @try(a.name + " "u8 + b.name, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func1")] () => {
                @unsafe.Pointer s = aʗ1.f();
                @unsafe.Pointer t = bʗ1.f();
                check(aʗ1.name + " "u8 + bʗ1.name, s == t, new map<@unsafe.Pointer, nint>{[s] = 1}[t] == 1, new map<@unsafe.Pointer, nint>{[t] = 1}[s] == 1, (uintptr)s == (uintptr)t);
            });
        }
    }
}

internal static bool same<T>(T a, T b) { return AreEqual(a, b); }

internal static void words(@string name, ж<U> x, reflect.Value v, uintptr o) {
    (answers, unlike) = (0, 0);
    var p = v.Addr().Interface()._<ж<array<uint64>>>(2);
    @unsafe.Pointer add = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o);
    var num = (uintptr)x + o;
    var q = @unsafe.Pointer.ToArray<uint64>(add, 2);
    var l = @unsafe.Pointer.ToArray<uint64>(add, 1);
        var pʗ1 = p;

        var qʗ1 = q;

        var lʗ1 = l;



        var vʗ1 = v;

        var vʗ2 = v;

        var pʗ2 = p;

        var qʗ2 = q;

        var vʗ3 = v;

        var vʗ4 = v;



    pairs(new way[]{
        new("reflect", [GoFunc("words.func1")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ1)),
        new("converted", [GoFunc("words.func2")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ1)),
        new("shorter", [GoFunc("words.func3")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(lʗ1)),
        new("moved", [GoFunc("words.func4")] @unsafe.Pointer () => add),
        new("number", [GoFunc("words.func5")] @unsafe.Pointer () => (@unsafe.Pointer)num),
        new("UnsafePointer", [GoFunc("words.func6")] @unsafe.Pointer () => vʗ1.Addr().UnsafePointer()),
        new("UnsafeAddr", [GoFunc("words.func7")] @unsafe.Pointer () => (@unsafe.Pointer)vʗ2.UnsafeAddr()),
        new("first of reflect's", [GoFunc("words.func8")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ2.at<uint64>(0))),
        new("first of converted", [GoFunc("words.func9")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ2.at<uint64>(0))),
        new("Index(0)", [GoFunc("words.func10")] @unsafe.Pointer () => vʗ3.Index(0).Addr().UnsafePointer()),
        new("Index(0) as pointer", [GoFunc("words.func11")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(vʗ4.Index(0).Addr().Interface()._<ж<uint64>>())),
        new("element", [GoFunc("words.func12")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint64>(add))),
        new("number as element", [GoFunc("words.func13")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint64>((@unsafe.Pointer)num))),
        new("number as bytes", [GoFunc("words.func14")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 1)))
    }.slice());
    var pʗ3 = p;
    var qʗ3 = q;
    @try("typed", [GoFunc("words.func15")] () => {
        var n = @unsafe.Pointer.ToArray<uint64>((@unsafe.Pointer)num, 2);
        var (a, b) = (n.Value.Clone(), n.ElementRef(0));
        n.ElementRef(0)++;
        var c = pʗ3.Value[0] - b;
        n.ElementRef(0)--;
        var evalᴛ1 = same(b, pʗ3.Value[0]);
        check("typed", pʗ3 == qʗ3, GoReflect.WithMapKeyDims(new map<ж<array<uint64>>, nint>{[pʗ3] = 1}, 2)[qʗ3] == 1, AreEqual(((any)pʗ3.OrTypedNil(2L)), ((any)qʗ3.OrTypedNil(2L))), pʗ3 == n, qʗ3 == n, AreEqual(((any)pʗ3.OrTypedNil(2L)), ((any)n.OrTypedNil(2L))), new map<any, nint>{[n.OrTypedNil(2L)] = 1}[pʗ3.OrTypedNil(2L)] == 1,
            GoReflect.WithMapKeyDims(new map<ж<array<uint64>>, nint>{[pʗ3] = 1}, 2)[n] == 1, a == pʗ3.Value, evalᴛ1, c == 1, /* len(n) */ 2 == 2);
    });
    var pʗ4 = p;
    var qʗ4 = q;
    @try("last element", [GoFunc("words.func16")] () => {
        var n = @unsafe.Pointer.ToArray<uint64>((@unsafe.Pointer)num, 2);
        @unsafe.Pointer e = @unsafe.Add(add, 1 * /* unsafe.Sizeof(q[0]) */ (uintptr)8);
        check("last element", pʗ4.Ꮡelem<uint64>(1) == qʗ4.Ꮡelem<uint64>(1), n.Ꮡelem<uint64>(1) == pʗ4.Ꮡelem<uint64>(1), Ꮡelem(pʗ4.slice(), 1) == qʗ4.Ꮡelem<uint64>(1), @unsafe.Pointer.FromPinnedBox(qʗ4.at<uint64>(1)) == e, @unsafe.Pointer.FromPinnedBox(pʗ4.at<uint64>(1)) == e, pʗ4.Ꮡelem<uint64>(0) != qʗ4.Ꮡelem<uint64>(1));
    });
    var lʗ2 = l;
    var pʗ5 = p;
    var qʗ5 = q;
    var vʗ5 = v;
    @try("store", [GoFunc("words.func17")] () => {
        qʗ5.ElementRef(1) = 7;
        pʗ5.Value[0] = 8;
        lʗ2.ElementRef(0)++;
        (@unsafe.Pointer.To<uint64>((@unsafe.Pointer)num)).Value++;
        var evalᴛ2 = vʗ5.Interface();
        fmt.Println(name, answers, unlike, evalᴛ2, pʗ5.Value.Clone(), qʗ5.Value.Clone(), lʗ2.Value.Clone(), pʗ5.slice(), qʗ5.slice());
    });
}

internal static void keys(@string name, ж<U> x, reflect.Value v, uintptr o) {
    (answers, unlike) = (0, 0);
    var p = v.Addr().Interface()._<ж<key>>();
    @unsafe.Pointer add = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o);
    var num = (uintptr)x + o;
    var q = @unsafe.Pointer.To<key>(add);
    var l = @unsafe.Pointer.ToArray<int32>(add, 3);
        var pʗ1 = p;

        var qʗ1 = q;

        var lʗ1 = l;



        var vʗ1 = v;

        var vʗ2 = v;

        var pʗ2 = p;

        var qʗ2 = q;

        var vʗ3 = v;

        var vʗ4 = v;



    pairs(new way[]{
        new("reflect", [GoFunc("keys.func1")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ1)),
        new("converted", [GoFunc("keys.func2")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ1)),
        new("shorter", [GoFunc("keys.func3")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(lʗ1)),
        new("moved", [GoFunc("keys.func4")] @unsafe.Pointer () => add),
        new("number", [GoFunc("keys.func5")] @unsafe.Pointer () => (@unsafe.Pointer)num),
        new("UnsafePointer", [GoFunc("keys.func6")] @unsafe.Pointer () => vʗ1.Addr().UnsafePointer()),
        new("UnsafeAddr", [GoFunc("keys.func7")] @unsafe.Pointer () => (@unsafe.Pointer)vʗ2.UnsafeAddr()),
        new("first of reflect's", [GoFunc("keys.func8")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ2.at<int32>(0))),
        new("first of converted", [GoFunc("keys.func9")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ2.at<int32>(0))),
        new("Index(0)", [GoFunc("keys.func10")] @unsafe.Pointer () => vʗ3.Index(0).Addr().UnsafePointer()),
        new("Index(0) as pointer", [GoFunc("keys.func11")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(vʗ4.Index(0).Addr().Interface()._<ж<int32>>())),
        new("element", [GoFunc("keys.func12")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int32>(add))),
        new("number as element", [GoFunc("keys.func13")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int32>((@unsafe.Pointer)num))),
        new("number as bytes", [GoFunc("keys.func14")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 1)))
    }.slice());
    var pʗ3 = p;
    var qʗ3 = q;
    @try("typed", [GoFunc("keys.func15")] () => {
        var n = @unsafe.Pointer.To<key>((@unsafe.Pointer)num);
        var (a, b) = (n.Value.Clone(), n.Value[0]);
        n.Value[0]++;
        var c = pʗ3.Value[0] - b;
        n.Value[0]--;
        var evalᴛ1 = same(b, pʗ3.Value[0]);
        check("typed", pʗ3 == qʗ3, GoReflect.WithMapKeyDims(new map<ж<key>, nint>{[pʗ3] = 1}, 4)[qʗ3] == 1, AreEqual(((any)pʗ3.OrTypedNil(4L)), ((any)qʗ3.OrTypedNil(4L))), pʗ3 == n, qʗ3 == n, AreEqual(((any)pʗ3.OrTypedNil(4L)), ((any)n.OrTypedNil(4L))), new map<any, nint>{[n.OrTypedNil(4L)] = 1}[pʗ3.OrTypedNil(4L)] == 1,
            GoReflect.WithMapKeyDims(new map<ж<key>, nint>{[pʗ3] = 1}, 4)[n] == 1, a == pʗ3.Value, evalᴛ1, c == 1, /* len(n) */ 4 == 4);
    });
    var pʗ4 = p;
    var qʗ4 = q;
    @try("last element", [GoFunc("keys.func16")] () => {
        var n = @unsafe.Pointer.To<key>((@unsafe.Pointer)num);
        @unsafe.Pointer e = @unsafe.Add(add, 3 * /* unsafe.Sizeof(q[0]) */ (uintptr)4);
        check("last element", pʗ4.at<int32>(3) == qʗ4.at<int32>(3), n.at<int32>(3) == pʗ4.at<int32>(3), Ꮡ(pʗ4.Value[..], 3) == qʗ4.at<int32>(3), @unsafe.Pointer.FromPinnedBox(qʗ4.at<int32>(3)) == e, @unsafe.Pointer.FromPinnedBox(pʗ4.at<int32>(3)) == e, pʗ4.at<int32>(0) != qʗ4.at<int32>(3));
    });
    var lʗ2 = l;
    var pʗ5 = p;
    var qʗ5 = q;
    var vʗ5 = v;
    @try("store", [GoFunc("keys.func17")] () => {
        qʗ5.Value[3] = 7;
        pʗ5.Value[0] = 8;
        lʗ2.ElementRef(0)++;
        (@unsafe.Pointer.To<int32>((@unsafe.Pointer)num)).Value++;
        var evalᴛ2 = vʗ5.Interface();
        fmt.Println(name, answers, unlike, evalᴛ2, pʗ5.Value.Clone(), qʗ5.Value.Clone(), lʗ2.Value.Clone(), pʗ5.Value[..], qʗ5.Value[..]);
    });
}

internal static void shorts(@string name, ж<U> x, reflect.Value v, uintptr o) {
    (answers, unlike) = (0, 0);
    var p = v.Addr().Interface()._<ж<array<uint16>>>(3);
    @unsafe.Pointer add = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o);
    var num = (uintptr)x + o;
    var q = @unsafe.Pointer.ToArray<uint16>(add, 3);
    var l = @unsafe.Pointer.ToArray<uint16>(add, 2);
        var pʗ1 = p;

        var qʗ1 = q;

        var lʗ1 = l;



        var vʗ1 = v;

        var vʗ2 = v;

        var pʗ2 = p;

        var qʗ2 = q;

        var vʗ3 = v;

        var vʗ4 = v;



    pairs(new way[]{
        new("reflect", [GoFunc("shorts.func1")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ1)),
        new("converted", [GoFunc("shorts.func2")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ1)),
        new("shorter", [GoFunc("shorts.func3")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(lʗ1)),
        new("moved", [GoFunc("shorts.func4")] @unsafe.Pointer () => add),
        new("number", [GoFunc("shorts.func5")] @unsafe.Pointer () => (@unsafe.Pointer)num),
        new("UnsafePointer", [GoFunc("shorts.func6")] @unsafe.Pointer () => vʗ1.Addr().UnsafePointer()),
        new("UnsafeAddr", [GoFunc("shorts.func7")] @unsafe.Pointer () => (@unsafe.Pointer)vʗ2.UnsafeAddr()),
        new("first of reflect's", [GoFunc("shorts.func8")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ2.at<uint16>(0))),
        new("first of converted", [GoFunc("shorts.func9")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ2.at<uint16>(0))),
        new("Index(0)", [GoFunc("shorts.func10")] @unsafe.Pointer () => vʗ3.Index(0).Addr().UnsafePointer()),
        new("Index(0) as pointer", [GoFunc("shorts.func11")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(vʗ4.Index(0).Addr().Interface()._<ж<uint16>>())),
        new("element", [GoFunc("shorts.func12")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint16>(add))),
        new("number as element", [GoFunc("shorts.func13")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint16>((@unsafe.Pointer)num))),
        new("number as bytes", [GoFunc("shorts.func14")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 1)))
    }.slice());
    var pʗ3 = p;
    var qʗ3 = q;
    @try("typed", [GoFunc("shorts.func15")] () => {
        var n = @unsafe.Pointer.ToArray<uint16>((@unsafe.Pointer)num, 3);
        var (a, b) = (n.Value.Clone(), n.ElementRef(0));
        n.ElementRef(0)++;
        var c = (uint16)(pʗ3.Value[0] - b);
        n.ElementRef(0)--;
        var evalᴛ1 = same(b, pʗ3.Value[0]);
        check("typed", pʗ3 == qʗ3, GoReflect.WithMapKeyDims(new map<ж<array<uint16>>, nint>{[pʗ3] = 1}, 3)[qʗ3] == 1, AreEqual(((any)pʗ3.OrTypedNil(3L)), ((any)qʗ3.OrTypedNil(3L))), pʗ3 == n, qʗ3 == n, AreEqual(((any)pʗ3.OrTypedNil(3L)), ((any)n.OrTypedNil(3L))), new map<any, nint>{[n.OrTypedNil(3L)] = 1}[pʗ3.OrTypedNil(3L)] == 1,
            GoReflect.WithMapKeyDims(new map<ж<array<uint16>>, nint>{[pʗ3] = 1}, 3)[n] == 1, a == pʗ3.Value, evalᴛ1, c == 1, /* len(n) */ 3 == 3);
    });
    var pʗ4 = p;
    var qʗ4 = q;
    @try("last element", [GoFunc("shorts.func16")] () => {
        var n = @unsafe.Pointer.ToArray<uint16>((@unsafe.Pointer)num, 3);
        @unsafe.Pointer e = @unsafe.Add(add, 2 * /* unsafe.Sizeof(q[0]) */ (uintptr)2);
        check("last element", pʗ4.Ꮡelem<uint16>(2) == qʗ4.Ꮡelem<uint16>(2), n.Ꮡelem<uint16>(2) == pʗ4.Ꮡelem<uint16>(2), Ꮡelem(pʗ4.slice(), 2) == qʗ4.Ꮡelem<uint16>(2), @unsafe.Pointer.FromPinnedBox(qʗ4.at<uint16>(2)) == e, @unsafe.Pointer.FromPinnedBox(pʗ4.at<uint16>(2)) == e, pʗ4.Ꮡelem<uint16>(0) != qʗ4.Ꮡelem<uint16>(2));
    });
    var lʗ2 = l;
    var pʗ5 = p;
    var qʗ5 = q;
    var vʗ5 = v;
    @try("store", [GoFunc("shorts.func17")] () => {
        qʗ5.ElementRef(2) = 7;
        pʗ5.Value[0] = 8;
        lʗ2.ElementRef(0)++;
        (@unsafe.Pointer.To<uint16>((@unsafe.Pointer)num)).Value++;
        var evalᴛ2 = vʗ5.Interface();
        fmt.Println(name, answers, unlike, evalᴛ2, pʗ5.Value.Clone(), qʗ5.Value.Clone(), lʗ2.Value.Clone(), pʗ5.slice(), qʗ5.slice());
    });
}

internal static void halves(@string name, ж<U> x, reflect.Value v, uintptr o) {
    (answers, unlike) = (0, 0);
    var p = v.Addr().Interface()._<ж<array<uint32>>>(2);
    @unsafe.Pointer add = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o);
    var num = (uintptr)x + o;
    var q = @unsafe.Pointer.ToArray<uint32>(add, 2);
    var l = @unsafe.Pointer.ToArray<uint32>(add, 1);
        var pʗ1 = p;

        var qʗ1 = q;

        var lʗ1 = l;



        var vʗ1 = v;

        var vʗ2 = v;

        var pʗ2 = p;

        var qʗ2 = q;

        var vʗ3 = v;

        var vʗ4 = v;



    pairs(new way[]{
        new("reflect", [GoFunc("halves.func1")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ1)),
        new("converted", [GoFunc("halves.func2")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ1)),
        new("shorter", [GoFunc("halves.func3")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(lʗ1)),
        new("moved", [GoFunc("halves.func4")] @unsafe.Pointer () => add),
        new("number", [GoFunc("halves.func5")] @unsafe.Pointer () => (@unsafe.Pointer)num),
        new("UnsafePointer", [GoFunc("halves.func6")] @unsafe.Pointer () => vʗ1.Addr().UnsafePointer()),
        new("UnsafeAddr", [GoFunc("halves.func7")] @unsafe.Pointer () => (@unsafe.Pointer)vʗ2.UnsafeAddr()),
        new("first of reflect's", [GoFunc("halves.func8")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ2.at<uint32>(0))),
        new("first of converted", [GoFunc("halves.func9")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ2.at<uint32>(0))),
        new("Index(0)", [GoFunc("halves.func10")] @unsafe.Pointer () => vʗ3.Index(0).Addr().UnsafePointer()),
        new("Index(0) as pointer", [GoFunc("halves.func11")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(vʗ4.Index(0).Addr().Interface()._<ж<uint32>>())),
        new("element", [GoFunc("halves.func12")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint32>(add))),
        new("number as element", [GoFunc("halves.func13")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<uint32>((@unsafe.Pointer)num))),
        new("number as bytes", [GoFunc("halves.func14")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 1)))
    }.slice());
    var pʗ3 = p;
    var qʗ3 = q;
    @try("typed", [GoFunc("halves.func15")] () => {
        var n = @unsafe.Pointer.ToArray<uint32>((@unsafe.Pointer)num, 2);
        var (a, b) = (n.Value.Clone(), n.ElementRef(0));
        n.ElementRef(0)++;
        var c = pʗ3.Value[0] - b;
        n.ElementRef(0)--;
        var evalᴛ1 = same(b, pʗ3.Value[0]);
        check("typed", pʗ3 == qʗ3, GoReflect.WithMapKeyDims(new map<ж<array<uint32>>, nint>{[pʗ3] = 1}, 2)[qʗ3] == 1, AreEqual(((any)pʗ3.OrTypedNil(2L)), ((any)qʗ3.OrTypedNil(2L))), pʗ3 == n, qʗ3 == n, AreEqual(((any)pʗ3.OrTypedNil(2L)), ((any)n.OrTypedNil(2L))), new map<any, nint>{[n.OrTypedNil(2L)] = 1}[pʗ3.OrTypedNil(2L)] == 1,
            GoReflect.WithMapKeyDims(new map<ж<array<uint32>>, nint>{[pʗ3] = 1}, 2)[n] == 1, a == pʗ3.Value, evalᴛ1, c == 1, /* len(n) */ 2 == 2);
    });
    var pʗ4 = p;
    var qʗ4 = q;
    @try("last element", [GoFunc("halves.func16")] () => {
        var n = @unsafe.Pointer.ToArray<uint32>((@unsafe.Pointer)num, 2);
        @unsafe.Pointer e = @unsafe.Add(add, 1 * /* unsafe.Sizeof(q[0]) */ (uintptr)4);
        check("last element", pʗ4.Ꮡelem<uint32>(1) == qʗ4.Ꮡelem<uint32>(1), n.Ꮡelem<uint32>(1) == pʗ4.Ꮡelem<uint32>(1), Ꮡelem(pʗ4.slice(), 1) == qʗ4.Ꮡelem<uint32>(1), @unsafe.Pointer.FromPinnedBox(qʗ4.at<uint32>(1)) == e, @unsafe.Pointer.FromPinnedBox(pʗ4.at<uint32>(1)) == e, pʗ4.Ꮡelem<uint32>(0) != qʗ4.Ꮡelem<uint32>(1));
    });
    var lʗ2 = l;
    var pʗ5 = p;
    var qʗ5 = q;
    var vʗ5 = v;
    @try("store", [GoFunc("halves.func17")] () => {
        qʗ5.ElementRef(1) = 7;
        pʗ5.Value[0] = 8;
        lʗ2.ElementRef(0)++;
        (@unsafe.Pointer.To<uint32>((@unsafe.Pointer)num)).Value++;
        var evalᴛ2 = vʗ5.Interface();
        fmt.Println(name, answers, unlike, evalᴛ2, pʗ5.Value.Clone(), qʗ5.Value.Clone(), lʗ2.Value.Clone(), pʗ5.slice(), qʗ5.slice());
    });
}

internal static void bytes5(@string name, ж<U> x, reflect.Value v, uintptr o) {
    (answers, unlike) = (0, 0);
    var p = v.Addr().Interface()._<ж<array<byte>>>(5);
    @unsafe.Pointer add = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), o);
    var num = (uintptr)x + o;
    var q = @unsafe.Pointer.ToArray<byte>(add, 5);
    var l = @unsafe.Pointer.ToArray<byte>(add, 4);
        var pʗ1 = p;

        var qʗ1 = q;

        var lʗ1 = l;



        var vʗ1 = v;

        var vʗ2 = v;

        var pʗ2 = p;

        var qʗ2 = q;

        var vʗ3 = v;

        var vʗ4 = v;



    pairs(new way[]{
        new("reflect", [GoFunc("bytes5.func1")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ1)),
        new("converted", [GoFunc("bytes5.func2")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ1)),
        new("shorter", [GoFunc("bytes5.func3")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(lʗ1)),
        new("moved", [GoFunc("bytes5.func4")] @unsafe.Pointer () => add),
        new("number", [GoFunc("bytes5.func5")] @unsafe.Pointer () => (@unsafe.Pointer)num),
        new("UnsafePointer", [GoFunc("bytes5.func6")] @unsafe.Pointer () => vʗ1.Addr().UnsafePointer()),
        new("UnsafeAddr", [GoFunc("bytes5.func7")] @unsafe.Pointer () => (@unsafe.Pointer)vʗ2.UnsafeAddr()),
        new("first of reflect's", [GoFunc("bytes5.func8")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(pʗ2.at<byte>(0))),
        new("first of converted", [GoFunc("bytes5.func9")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(qʗ2.at<byte>(0))),
        new("Index(0)", [GoFunc("bytes5.func10")] @unsafe.Pointer () => vʗ3.Index(0).Addr().UnsafePointer()),
        new("Index(0) as pointer", [GoFunc("bytes5.func11")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(vʗ4.Index(0).Addr().Interface()._<ж<byte>>())),
        new("element", [GoFunc("bytes5.func12")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<byte>(add))),
        new("number as element", [GoFunc("bytes5.func13")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<byte>((@unsafe.Pointer)num))),
        new("number as bytes", [GoFunc("bytes5.func14")] @unsafe.Pointer () => @unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 1)))
    }.slice());
    var pʗ3 = p;
    var qʗ3 = q;
    @try("typed", [GoFunc("bytes5.func15")] () => {
        var n = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 5);
        var (a, b) = (n.Value.Clone(), n.ElementRef(0));
        n.ElementRef(0)++;
        var c = (byte)(pʗ3.Value[0] - b);
        n.ElementRef(0)--;
        var evalᴛ1 = same(b, pʗ3.Value[0]);
        check("typed", pʗ3 == qʗ3, GoReflect.WithMapKeyDims(new map<ж<array<byte>>, nint>{[pʗ3] = 1}, 5)[qʗ3] == 1, AreEqual(((any)pʗ3.OrTypedNil(5L)), ((any)qʗ3.OrTypedNil(5L))), pʗ3 == n, qʗ3 == n, AreEqual(((any)pʗ3.OrTypedNil(5L)), ((any)n.OrTypedNil(5L))), new map<any, nint>{[n.OrTypedNil(5L)] = 1}[pʗ3.OrTypedNil(5L)] == 1,
            GoReflect.WithMapKeyDims(new map<ж<array<byte>>, nint>{[pʗ3] = 1}, 5)[n] == 1, a == pʗ3.Value, evalᴛ1, c == 1, /* len(n) */ 5 == 5);
    });
    var pʗ4 = p;
    var qʗ4 = q;
    @try("last element", [GoFunc("bytes5.func16")] () => {
        var n = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)num, 5);
        @unsafe.Pointer e = @unsafe.Add(add, 4 * /* unsafe.Sizeof(q[0]) */ (uintptr)1);
        check("last element", pʗ4.Ꮡelem<byte>(4) == qʗ4.Ꮡelem<byte>(4), n.Ꮡelem<byte>(4) == pʗ4.Ꮡelem<byte>(4), Ꮡelem(pʗ4.slice(), 4) == qʗ4.Ꮡelem<byte>(4), @unsafe.Pointer.FromPinnedBox(qʗ4.at<byte>(4)) == e, @unsafe.Pointer.FromPinnedBox(pʗ4.at<byte>(4)) == e, pʗ4.Ꮡelem<byte>(0) != qʗ4.Ꮡelem<byte>(4));
    });
    var lʗ2 = l;
    var pʗ5 = p;
    var qʗ5 = q;
    var vʗ5 = v;
    @try("store", [GoFunc("bytes5.func17")] () => {
        qʗ5.ElementRef(4) = 7;
        pʗ5.Value[0] = 8;
        lʗ2.ElementRef(0)++;
        (@unsafe.Pointer.To<byte>((@unsafe.Pointer)num)).Value++;
        var evalᴛ2 = vʗ5.Interface();
        fmt.Println(name, answers, unlike, evalᴛ2, pʗ5.Value.Clone(), qʗ5.Value.Clone(), lʗ2.Value.Clone(), pʗ5.slice(), qʗ5.slice());
    });
}

internal static void all(@string root, ж<U> Ꮡx) {
    ref var x = ref Ꮡx.DerefOrNull();

    U u = new();
    var r = reflect.ValueOf(Ꮡx.OrTypedNil()).Elem();
    words(root + " Arr[0].C"u8, Ꮡx, r.FieldByName("Arr").Index(0).FieldByName("C"), /* unsafe.Offsetof(u.Arr) */ (uintptr)8 + /* unsafe.Offsetof(u.Arr[0].C) */ (uintptr)8);
    words(root + " Arr[1].C"u8, Ꮡx, r.FieldByName("Arr").Index(1).FieldByName("C"), /* unsafe.Offsetof(u.Arr) */ (uintptr)8 + /* unsafe.Sizeof(u.Arr[0]) */ (uintptr)24 + /* unsafe.Offsetof(u.Arr[1].C) */ (uintptr)8);
    words(root + " N[0].C"u8, Ꮡx, r.FieldByName("N").Index(0).FieldByName("C"), /* unsafe.Offsetof(u.N) */ (uintptr)56 + /* unsafe.Offsetof(u.N[0].C) */ (uintptr)8);
    words(root + " N[1].C"u8, Ꮡx, r.FieldByName("N").Index(1).FieldByName("C"), /* unsafe.Offsetof(u.N) */ (uintptr)56 + /* unsafe.Sizeof(u.N[0]) */ (uintptr)24 + /* unsafe.Offsetof(u.N[1].C) */ (uintptr)8);
    keys(root + " Vp[0].K"u8, Ꮡx, r.FieldByName("Vp").Index(0).FieldByName("K"), /* unsafe.Offsetof(u.Vp) */ (uintptr)104 + /* unsafe.Offsetof(u.Vp[0].K) */ (uintptr)0);
    shorts(root + " Vp[0].D"u8, Ꮡx, r.FieldByName("Vp").Index(0).FieldByName("D"), /* unsafe.Offsetof(u.Vp) */ (uintptr)104 + /* unsafe.Offsetof(u.Vp[0].D) */ (uintptr)18);
    keys(root + " Vp[1].K"u8, Ꮡx, r.FieldByName("Vp").Index(1).FieldByName("K"), /* unsafe.Offsetof(u.Vp) */ (uintptr)104 + /* unsafe.Sizeof(u.Vp[0]) */ (uintptr)24 + /* unsafe.Offsetof(u.Vp[1].K) */ (uintptr)0);
    shorts(root + " Vp[1].D"u8, Ꮡx, r.FieldByName("Vp").Index(1).FieldByName("D"), /* unsafe.Offsetof(u.Vp) */ (uintptr)104 + /* unsafe.Sizeof(u.Vp[0]) */ (uintptr)24 + /* unsafe.Offsetof(u.Vp[1].D) */ (uintptr)18);
    keys(root + " Vn[0].K"u8, Ꮡx, r.FieldByName("Vn").Index(0).FieldByName("K"), /* unsafe.Offsetof(u.Vn) */ (uintptr)152 + /* unsafe.Offsetof(u.Vn[0].K) */ (uintptr)0);
    shorts(root + " Vn[0].D"u8, Ꮡx, r.FieldByName("Vn").Index(0).FieldByName("D"), /* unsafe.Offsetof(u.Vn) */ (uintptr)152 + /* unsafe.Offsetof(u.Vn[0].D) */ (uintptr)18);
    keys(root + " Vn[2].K"u8, Ꮡx, r.FieldByName("Vn").Index(2).FieldByName("K"), /* unsafe.Offsetof(u.Vn) */ (uintptr)152 + 2 * /* unsafe.Sizeof(u.Vn[0]) */ (uintptr)24 + /* unsafe.Offsetof(u.Vn[2].K) */ (uintptr)0);
    shorts(root + " Vn[2].D"u8, Ꮡx, r.FieldByName("Vn").Index(2).FieldByName("D"), /* unsafe.Offsetof(u.Vn) */ (uintptr)152 + 2 * /* unsafe.Sizeof(u.Vn[0]) */ (uintptr)24 + /* unsafe.Offsetof(u.Vn[2].D) */ (uintptr)18);
    keys(root + " Ws[0].V.K"u8, Ꮡx, r.FieldByName("Ws").Index(0).FieldByName("V").FieldByName("K"), /* unsafe.Offsetof(u.Ws) */ (uintptr)224 + /* unsafe.Offsetof(u.Ws[0].V) */ (uintptr)4 + /* unsafe.Offsetof(u.Ws[0].V.K) */ (uintptr)0);
    shorts(root + " Ws[0].V.D"u8, Ꮡx, r.FieldByName("Ws").Index(0).FieldByName("V").FieldByName("D"), /* unsafe.Offsetof(u.Ws) */ (uintptr)224 + /* unsafe.Offsetof(u.Ws[0].V) */ (uintptr)4 + /* unsafe.Offsetof(u.Ws[0].V.D) */ (uintptr)18);
    halves(root + " Ws[0].E"u8, Ꮡx, r.FieldByName("Ws").Index(0).FieldByName("E"), /* unsafe.Offsetof(u.Ws) */ (uintptr)224 + /* unsafe.Offsetof(u.Ws[0].E) */ (uintptr)28);
    keys(root + " Ws[1].V.K"u8, Ꮡx, r.FieldByName("Ws").Index(1).FieldByName("V").FieldByName("K"), /* unsafe.Offsetof(u.Ws) */ (uintptr)224 + /* unsafe.Sizeof(u.Ws[0]) */ (uintptr)36 + /* unsafe.Offsetof(u.Ws[1].V) */ (uintptr)4 + /* unsafe.Offsetof(u.Ws[1].V.K) */ (uintptr)0);
    shorts(root + " Ws[1].V.D"u8, Ꮡx, r.FieldByName("Ws").Index(1).FieldByName("V").FieldByName("D"), /* unsafe.Offsetof(u.Ws) */ (uintptr)224 + /* unsafe.Sizeof(u.Ws[0]) */ (uintptr)36 + /* unsafe.Offsetof(u.Ws[1].V) */ (uintptr)4 + /* unsafe.Offsetof(u.Ws[1].V.D) */ (uintptr)18);
    halves(root + " Ws[1].E"u8, Ꮡx, r.FieldByName("Ws").Index(1).FieldByName("E"), /* unsafe.Offsetof(u.Ws) */ (uintptr)224 + /* unsafe.Sizeof(u.Ws[0]) */ (uintptr)36 + /* unsafe.Offsetof(u.Ws[1].E) */ (uintptr)28);
    bytes5(root + " Q"u8, Ꮡx, r.FieldByName("Q"), /* unsafe.Offsetof(u.Q) */ (uintptr)296);
    fmt.Println(root, x);
}

internal static void main() {
    all("new", @new<U>());
    ref var u = ref heap(new U(), out var Ꮡu);
    all("variable", Ꮡu);
    var s = new slice<U>(2, () => new());
    all("slice", Ꮡ(s, 1));
    var a = Ꮡ(new array<U>(2, () => new()));
    all("array", a.at<U>(1));
    var n = /* unsafe.Sizeof(u) */ (uintptr)304;
    var b = new slice<byte>((nint)(n));
    all("over bytes", Ꮡ(b, 0).Reinterpret<byte, U>());
    var c = new slice<byte>((nint)(3 * n));
    all("inside bytes", Ꮡ(c, n).Reinterpret<byte, U>());
    var w = new slice<uint64>((nint)(n / 8 + 1));
    all("over words", Ꮡ(w, 0).Reinterpret<uint64, U>());
    fmt.Println(b[8..24], w[1..3]);
}

} // end main_package
