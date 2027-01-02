namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

public partial struct strip /*[3]float32*/;
public partial struct sheet /*[2]strip*/;
/*[2][2][3]*/ public partial struct cube /*[2]array<array<int16>>*/;
[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct onlyNamed {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] [GoInlineArrayNamed<sheet>] public array2<array3<float32>> G;
}
[global::go.golib.GoInlineLayout(Size = 112, Align = 8), StructLayout(LayoutKind.Explicit, Size = 112)] partial struct three {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] [GoInlineArrayNamed<cube>] public array2<array2<array3<int16>>> C;
    [FieldOffset(32)] [GoInlineArrayNamed<array<array<array<uint32>>>>] public array2<array2<array2<uint32>>> D;
    [FieldOffset(64)] [GoInlineArrayNamed<array<sheet>>] public array2<array2<array3<float32>>> E;
}

internal static partial void look(@string name, any p) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(p).Elem(), out var Ꮡv);
    var vʗ1 = v;
    @try(name + " print"u8, [GoFunc("look.func1")] () => {
        fmt.Println(vʗ1.Interface());
    });
    @try(name + " print pointer"u8, [GoFunc("look.func2")] () => {
        fmt.Println(p);
    });
    for (nint iᴛ1 = 1; ; iᴛ1++) {
        var evalᴛ1 = v.NumField();
        if (!(iᴛ1 < evalᴛ1)) break;
        var i = iᴛ1;
        ref var f = ref heap<reflect.Value>(v.Field(i), out var Ꮡf);
        @string n = name + " "u8 + v.Type().Field(i).Name;
        var fʗ1 = f;
        @try(n + " value"u8, [GoFunc("look.func3")] () => {
            fmt.Println(fʗ1.Len(), fʗ1.Type(), fʗ1.Interface());
        });
        var fʗ2 = f;
        var vʗ2 = v;
        @try(n + " addr"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("look.func4")] () => {
            var a = fʗ2.Addr();
            fmt.Println(a.Type(), a.Elem().Interface(), a.UnsafePointer() == @unsafe.Add(reflect.ValueOf(p).UnsafePointer(), vʗ2.Type().Field(i).Offset));
            fmt.Printf("%T %v\n"u8, a.Interface(), a.Interface());
        });
        var fʗ3 = f;
        @try(n + " index"u8, [GoFunc("look.func5")] () => {
            fmt.Println(fʗ3.Index(1).Interface(), fʗ3.Index(1).Type(), fʗ3.Index(1).Addr().Interface());
        });
        var fʗ4 = f;
        @try(n + " index 2"u8, [GoFunc("look.func6")] () => {
            fmt.Println(fʗ4.Index(1).Index(1).Interface(), fʗ4.Index(1).Index(1).Addr().Type());
        });
        var fʗ5 = f;
        @try(n + " slice"u8, [GoFunc("look.func7")] () => {
            var s = fʗ5.Slice(0, 2);
            fmt.Println(s.Len(), s.Type(), s.Interface());
        });
        var fʗ6 = f;
        @try(n + " new"u8, [GoFunc("look.func8")] () => {
            var w = reflect.New(fʗ6.Type());
            w.Elem().Set(fʗ6);
            fmt.Println(w.Elem().Interface(), w.Type());
        });
        var fʗ7 = f;
        @try(n + " new middle"u8, [GoFunc("look.func9")] () => {
            var w = reflect.New(fʗ7.Index(0).Type());
            w.Elem().Set(fʗ7.Index(1));
            fmt.Println(w.Elem().Interface(), w.Type());
        });
        var fʗ8 = f;
        @try(n + " zero"u8, [GoFunc("look.func10")] () => {
            fmt.Println(reflect.Zero(fʗ8.Type()).Interface());
        });
        var fʗ9 = f;
        @try(n + " copy"u8, [GoFunc("look.func11")] () => {
            var w = fʗ9.Interface();
            fʗ9.SetZero();
            fmt.Println(fʗ9.Interface(), w);
            fʗ9.Set(reflect.ValueOf(w));
            fmt.Println(fʗ9.Interface());
        });
        var fʗ10 = f;
        @try(n + " equal"u8, [GoFunc("look.func12")] () => {
            fmt.Println(reflect.DeepEqual(fʗ10.Interface(), fʗ10.Interface()), fʗ10.Comparable(), fʗ10.Equal(fʗ10));
        });
    }
}

internal static void converted(@string name, ж<onlyNamed> x, bool over) {
    ref var a = ref heap<reflect.Value>(reflect.ValueOf(x.OrTypedNil()).Elem().Field(1).Addr(), out var Ꮡa);
    var g = a.Interface()._<ж<sheet>>();
    var aʗ1 = a;
    var gʗ1 = g;
    @try(name + " conv"u8, [GoFunc("converted.func1")] () => {
        var r = gʗ1.Reinterpret<sheet, array<strip>>();
        var r2 = aʗ1.Interface()._<ж<sheet>>().Reinterpret<sheet, array<strip>>();
        fmt.Println(r == r2, r.Value, gʗ1.Value, r.Reinterpret<array<strip>, sheet>() == gʗ1, @unsafe.Pointer.FromPinnedBox(r) == @unsafe.Pointer.FromPinnedBox(gʗ1), GoReflect.WithMapKeyDims(new map<ж<array<strip>>, nint>{[r] = 1}, 2, 3)[r2], GoReflect.WithMapKeyDims(new map<ж<sheet>, nint>{[gʗ1] = 1}, 2, 3)[r2.Reinterpret<array<strip>, sheet>()]);
        r.Value[1][1] = 9F;
        gʗ1.Value[0].Assign(new strip(new float32[]{5F, 6F, 7F}.array()));
        fmt.Println(x.Value, r.Value, gʗ1.Value, r.Value[1], r.at<strip>(1) == gʗ1.at<strip>(1), gʗ1.at<strip>(1) == r2.at<strip>(1), gʗ1.at<strip>(1).at<float32>(2) == r.at<strip>(1).at<float32>(2));
    });
    if (over) {
        var gʗ2 = g;
        @try(name + " moved"u8, [GoFunc("converted.func2")] () => {
            var q = @unsafe.Pointer.To<sheet>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), 8));
            fmt.Println(q == gʗ2, @unsafe.Pointer.FromPinnedBox(q) == @unsafe.Pointer.FromPinnedBox(gʗ2), q.Value, GoReflect.WithMapKeyDims(new map<ж<sheet>, nint>{[gʗ2] = 1}, 2, 3)[q]);
            q.Value[1][0] = 3F;
            fmt.Println(gʗ2.Value, x.Value.N);
        });
    }
    var gʗ3 = g;
    @try(name + " row"u8, [GoFunc("converted.func3")] () => {
        var w = @unsafe.Pointer.To<strip>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), 20));
        fmt.Println(w == gʗ3.at<strip>(1), @unsafe.Pointer.FromPinnedBox(w) == @unsafe.Pointer.FromPinnedBox(gʗ3.at<strip>(1)), w.Value.Clone(), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(gʗ3), 12) == @unsafe.Pointer.FromPinnedBox(w));
        var s = GoReflect.WithElemDims(gʗ3.Value[..], 3);
        fmt.Println(len(s), Ꮡ(s, 1) == w, s);
        fmt.Println(Ꮡ(s, 1) == gʗ3.at<strip>(1), Ꮡ(GoReflect.WithElemDims(gʗ3.Value[..], 3), 1) == gʗ3.at<strip>(1), Ꮡ(s, 1).at<float32>(0) == w.at<float32>(0), @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)) == @unsafe.Pointer.FromPinnedBox(w), Ꮡ(GoReflect.WithElemDims(s[1..], 3), 0) == w, AreEqual(((any)(Ꮡ(s, 1))), ((any)w.OrTypedNil(3L))), Ꮡ(s, 0) == w);
        var t = GoReflect.WithElemDims(s[1..], 3);
        t[0][2] = 8F;
        var e = Ꮡ(t, 0);
        e.Value[1] = 7F;
        fmt.Println(w.Value.Clone(), x.Value, Ꮡelem(t, 0) == Ꮡelem(s, 1), (uintptr)e - (uintptr)x, ~@unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(e), 4)));
    });
    var gʗ4 = g;
    @try(name + " first"u8, [GoFunc("converted.func4")] () => {
        var f = gʗ4.Reinterpret<sheet, float32>();
        fmt.Println(f.Value, f == gʗ4.at<strip>(0).at<float32>(0), (uintptr)gʗ4 - (uintptr)x);
    });
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct plain {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] [GoInlineArrayNamed<array<array<float32>>>] public array2<array3<float32>> G;
}

internal static void unnamed(@string name, ж<plain> x) {
    var a = reflect.ValueOf(x.OrTypedNil()).Elem().Field(1).Addr();
    var g = a.Interface()._<ж<array<array<float32>>>>(2, 3);
    var gʗ1 = g;
    @try(name + " moved"u8, [GoFunc("unnamed.func1")] () => {
        var q = @unsafe.Pointer.ToArrayOf<array<float32>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), 8), 2, 3);
        fmt.Println(q == gʗ1, @unsafe.Pointer.FromPinnedBox(q) == @unsafe.Pointer.FromPinnedBox(gʗ1), q.Value, GoReflect.WithMapKeyDims(new map<ж<array<array<float32>>>, nint>{[gʗ1] = 1}, 2, 3)[q]);
        q.Value[1][0] = 3F;
        fmt.Println(gʗ1.Value, x.Value.N);
    });
    var gʗ2 = g;
    @try(name + " row"u8, [GoFunc("unnamed.func2")] () => {
        var w = @unsafe.Pointer.ToArray<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), 20), 3);
        fmt.Println(w == gʗ2.at<array<float32>>(1), @unsafe.Pointer.FromPinnedBox(w) == @unsafe.Pointer.FromPinnedBox(gʗ2.at<array<float32>>(1)), w.Value.Clone(), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(gʗ2), 12) == @unsafe.Pointer.FromPinnedBox(w));
        var s = GoReflect.WithElemDims(gʗ2.slice(), 3);
        fmt.Println(len(s), Ꮡ(s, 1) == w, s.OrTypedNil(3L));
        fmt.Println(Ꮡelem(s, 1) == gʗ2.Ꮡelem<array<float32>>(1), Ꮡelem(GoReflect.WithElemDims(gʗ2.slice(), 3), 1) == gʗ2.Ꮡelem<array<float32>>(1), Ꮡ(s, 1).at<float32>(0) == w.at<float32>(0), @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)) == @unsafe.Pointer.FromPinnedBox(w), Ꮡ(GoReflect.WithElemDims(s[1..], 3), 0) == w, AreEqual(((any)(Ꮡ(s, 1))), ((any)w.OrTypedNil(3L))), Ꮡ(s, 0) == w);
        var t = GoReflect.WithElemDims(s[1..], 3);
        t[0][2] = 8F;
        var e = Ꮡ(t, 0);
        e.Value[1] = 7F;
        fmt.Println(w.Value.Clone(), x.Value, Ꮡelem(t, 0) == Ꮡelem(s, 1), (uintptr)e - (uintptr)x, ~@unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(e), 4)));
    });
    var gʗ3 = g;
    @try(name + " first"u8, [GoFunc("unnamed.func3")] () => {
        var f = gʗ3.Reinterpret<array<array<float32>>, float32>();
        fmt.Println(f.Value, f == gʗ3.at<array<float32>>(0).at<float32>(0), (uintptr)gʗ3 - (uintptr)x);
    });
}

internal static void named() {
    var b = new slice<float32>(16);
    foreach (var i in range(len(b))) {
        b[i] = (float32)i / 2F;
    }
    look("over floats", Ꮡ(b, 0).Reinterpret<float32, onlyNamed>().OrTypedNil());
    look("own", @new<onlyNamed>());
    converted("over floats", Ꮡ(b, 0).Reinterpret<float32, onlyNamed>(), true);
    converted("own", @new<onlyNamed>(), false);
    var c = new slice<float32>(16);
    unnamed("plain over floats", Ꮡ(c, 0).Reinterpret<float32, plain>());
    unnamed("plain own", @new<plain>());
    var w = new slice<uint32>(64);
    foreach (var i in range(len(w))) {
        w[i] = (uint32)i;
    }
    look("three", Ꮡ(w, 0).Reinterpret<uint32, three>().OrTypedNil());
}

} // end main_package
