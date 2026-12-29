namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] public partial struct step {
    [FieldOffset(0)] public float64 At;
    [FieldOffset(8)] public array2<uint64> Words;
}

public partial struct steps /*[4]step*/;

[global::go.golib.GoInlineLayout(Size = 104, Align = 8), StructLayout(LayoutKind.Explicit, Size = 104)] partial struct Δrecord {
    [FieldOffset(0)] public int16 Kind;
    [FieldOffset(8)] [GoInlineArrayNamed<steps>] public array4<step> Steps;
}

internal static void laid() {
    var b = new slice<uint64>(20);
    var r = Ꮡ(b, 0).Reinterpret<uint64, Δrecord>();
    var p = reflect.ValueOf(r.OrTypedNil()).Elem().FieldByName("Steps").Index(3).FieldByName("Words").Addr().Interface();
    var q = (any)@unsafe.Pointer.ToArray<uint64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(r), 88), 2).OrTypedNil(2L);
    fmt.Println(AreEqual(p, q), new map<any, nint>{[p] = 1}[q], new map<any, nint>{[q] = 1}[p]);
    var (v, w) = (p._<ж<array<uint64>>>(2), q._<ж<array<uint64>>>(2));
    fmt.Println(v == w, GoReflect.WithMapKeyDims(new map<ж<array<uint64>>, nint>{[v] = 1}, 2)[w], @unsafe.Pointer.FromPinnedBox(v) == @unsafe.Pointer.FromPinnedBox(w));
    switch (q.type()) {
    case {} ᴛ0 when ᴛ0._<ж<array<uint64>>>(out var _, 3): {
        fmt.Println("three");
        break;
    }
    case {} ᴛ0 when ᴛ0._<ж<array<uint64>>>(out var _, 2): {
        fmt.Println("two");
        break;
    }}

    reflect.ValueOf(p).Elem().Index(1).SetUint(5);
    w.Value[0] = 6;
    fmt.Println(b[11..13], r.Steps[3].Words[1], v.Value, w.Value);
}

} // end main_package
