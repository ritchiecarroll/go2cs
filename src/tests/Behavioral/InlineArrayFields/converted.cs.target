namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

public partial struct key /*[8]int32*/;

[global::go.golib.GoInlineLayout(Size = 132, Align = 4), StructLayout(LayoutKind.Explicit, Size = 132)] partial struct slot {
    [FieldOffset(0)] [GoInlineArrayNamed<key>] public array8<int32> First;
    [FieldOffset(32)] internal uint16 mark;
    [FieldOffset(36)] [GoInlineArrayNamed<key>] public array8<int32> Last;
    [FieldOffset(68)] [GoInlineArrayNamed<array<key>>] public array2<array8<int32>> Keys;
}

internal static void converted() {
    var s = @new<slot>();
    (@unsafe.Pointer.To<uint16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(s), 32))).Value = 7;
    var v = reflect.ValueOf(s.OrTypedNil()).Elem();

    same("First", v.Field(0), @unsafe.Pointer.FromPinnedBox(s));
    same("Last", v.Field(2), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(s), 36));
    same("Keys", v.Field(3).Index(1), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(s), 100));

    ref var k = ref heap(new key(), out var Ꮡk);
    same("variable", reflect.ValueOf(Ꮡk).Elem(), @unsafe.Pointer.FromPinnedBox(Ꮡk));
    fmt.Println(s.mark, s.Last[1], s.Keys[1][1], k[1]);
}

internal static void same(@string name, reflect.Value field, @unsafe.Pointer at) {
    var of = reflect.TypeOf(ж<ж<array<int32>>>.NilBoxOfDims(8L)).Elem();
    var (named, plain) = (@unsafe.Pointer.To<key>(at), @unsafe.Pointer.ToArray<int32>(at, 8));
    var p = field.Addr().Convert(of).Interface()._<ж<array<int32>>>(8);
    p.Value[1]++;

    fmt.Println(name, p == plain, p.Reinterpret<array<int32>, key>() == named, AreEqual(((any)p.OrTypedNil(8L)), ((any)plain.OrTypedNil(8L))));
    fmt.Println(name, GoReflect.WithMapKeyDims(new map<ж<array<int32>>, nint>{[p] = 1}, 8)[plain], p == field.Addr().Convert(of).Interface()._<ж<array<int32>>>(8), plain.ElementRef(1));
}

} // end main_package
