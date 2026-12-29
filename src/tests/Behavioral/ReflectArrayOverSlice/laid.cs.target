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
    var q = @unsafe.Pointer.ToArray<uint64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(r), 88), 2);
    fmt.Println(AreEqual(p, ((any)q.OrTypedNil(2L))), new map<any, nint>{[p] = 1}[((any)q.OrTypedNil(2L))]);
    var w = p._<ж<array<uint64>>>(2);
    fmt.Println(w == q, GoReflect.WithMapKeyDims(new map<ж<array<uint64>>, nint>{[w] = 1}, 2)[q], @unsafe.Pointer.FromPinnedBox(w) == @unsafe.Pointer.FromPinnedBox(q));
    reflect.ValueOf(p).Elem().Index(1).SetUint(5);
    fmt.Println(b[12], r.Steps[3].Words[1]);
}

} // end main_package
