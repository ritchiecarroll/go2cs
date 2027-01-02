namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using encoding;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 72, Align = 8), StructLayout(LayoutKind.Explicit, Size = 72)] partial struct packet {
    [FieldOffset(0)] public int64 Kind;
    [FieldOffset(8)] [GoInlineArrayNamed<array<array<float64>>>] public array4<array2<float64>> Rows;
}

public partial struct row /*[2]int32*/;
public partial struct grid /*[3]row*/;

[global::go.golib.GoInlineLayout(Size = 64, Align = 4), StructLayout(LayoutKind.Explicit, Size = 64)] public partial struct board {
    [FieldOffset(0)] [GoInlineArrayNamed<array<array<array<int16>>>>] public array2<array3<array2<int16>>> Cube;
    [FieldOffset(24)] [GoInlineArrayNamed<grid>] public array3<array2<int32>> Grid;
    [FieldOffset(48)] [GoInlineArrayNamed<array<row>>] public array2<array2<int32>> Pair;
}

partial struct owner {
    public @string Name;
    public board B;
}

internal static void rows() {
    var f = new slice<float64>(9);
    var p = Ꮡ(f, 0).Reinterpret<float64, packet>();
    var v = reflect.ValueOf(p.OrTypedNil()).Elem().Field(1);
    fmt.Println(v.Type(), v.Len(), v.Index(3).Len(), v.CanSet(), v.IsZero());
    foreach (var i in range(v.Len())) {
        foreach (var j in range(v.Index(i).Len())) {
            v.Index(i).Index(j).SetFloat((float64)(10 * i + j));
        }
    }
    fmt.Println(f[1..], p.Rows[3][1]);
    f[3] = 7D;
    fmt.Printf("%v %+v\n"u8, v.Interface(), p.OrTypedNil());
    v.Index(0).Set(v.Index(3));
    var q = v.Index(2).Index(1).Addr().Interface()._<ж<float64>>();
    q.Value = 5D;
    var r = v.Index(2).Addr().Interface()._<ж<array<float64>>>(2);
    r.Value[0] = 6D;
    fmt.Println(f[1..], q == Ꮡ(f, 6), reflect.ValueOf(p.Value).Field(1).Index(2));
    fmt.Println(reflect.DeepEqual(p.OrTypedNil(), Ꮡ(new packet(Rows: new array4<array2<float64>>(new array2<float64>(30D, 31D), new array2<float64>(7D, 11D), new array2<float64>(6D, 5D), new array2<float64>(30D, 31D))))), v.Equal(v), v.Addr().Type(), v.Addr().Elem().Len());

    ref var o = ref heap<owner>(new owner(Name: "o"), out var Ꮡo);
    var w = Ꮡ(new slice<int32>(16), 0).Reinterpret<int32, board>();
    foreach (var (_, b) in range(slice<ж<board>>([w, @new<board>(), Ꮡo.ᏑB]))) {
        var e = reflect.ValueOf(b.OrTypedNil()).Elem();
        var n = (int64)0;
        count(e, ref n);
        var old = e.Field(1).Interface();
        e.Field(1).Index(2).Index(0).SetZero();
        var evalᴛ1 = e.Field(1);
        var evalᴛ2 = evalᴛ1.Type();
        var evalᴛ3 = e.Field(1);
        var evalᴛ4 = evalᴛ3.Index(1);
        var evalᴛ5 = evalᴛ4.Addr();
        var evalᴛ6 = evalᴛ5.Type();
        var evalᴛ7 = e.Field(0);
        var evalᴛ8 = evalᴛ7.Index(1);
        var evalᴛ9 = evalᴛ8.Type();
        fmt.Println(b.Value, old, evalᴛ2, evalᴛ6, evalᴛ9);
        e.Field(0).Index(0).Set(e.Field(0).Index(1));
        e.Field(2).Set(reflect.ValueOf(new row[]{new int32[]{1, 2}.array(), new int32[]{3, 4}.array()}.array()));
        var (text, err) = json.Marshal(b.OrTypedNil());
        fmt.Println((@string)text, err);
        var c = @new<board>();
        fmt.Println(json.Unmarshal(text, c.OrTypedNil()), c.Value == b.Value, reflect.DeepEqual(b.OrTypedNil(), c.OrTypedNil()));
        e.Field(0).SetZero();
        fmt.Println(json.Unmarshal(slice<byte>(@"{""Grid"":[[7,8],[9]],""Cube"":[[[1]]]}"u8), b.OrTypedNil()), b.Value);
    }
    fmt.Printf("%+v\n"u8, o);
}

internal static void count(reflect.Value v, ref int64 n) {
    if (v.CanInt()) {
        n++;
        v.SetInt(n);
        return;
    }
    if (v.Kind() == reflect.Struct) {
        foreach (var i in range(v.NumField())) {
            count(v.Field(i), ref n);
        }
        return;
    }
    foreach (var i in range(v.Len())) {
        count(v.Index(i), ref n);
    }
}

internal static void longer() {
    ref var a = ref heap(new array<int32>(8), out var Ꮡa);
    foreach (var i in range(len(a))) {
        a[i] = (int32)i;
    }
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡa);
    fmt.Println(reflect.ValueOf(@unsafe.Pointer.ToArray<int32>(p, 2).OrTypedNil(2L)).Elem().Interface());
    fmt.Println(@unsafe.Pointer.LoadArray<int32>(p, 8), @unsafe.Pointer.LoadArray<int32>(p, 5));
    fmt.Println(reflect.ValueOf(@unsafe.Pointer.ToArray<int32>(p, 2).OrTypedNil(2L)).Elem().Interface());
    var b = @unsafe.Pointer.ToArray<int32>(p, 8);
    b.ElementRef(7) = 70;
    var c = @unsafe.Pointer.View<int32>(p, 0, 8, 8, 1048576);
    c[6] = 60;
    fmt.Println(a.Clone(), /* len(b) */ (nint)8, len(c), @unsafe.Slice(@unsafe.Pointer.To<int32>(p), 8));
}

} // end main_package
