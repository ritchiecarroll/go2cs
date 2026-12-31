namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static void sharesWith(@string name, reflect.Value v, ref byte at) {
    v.Slice(2, 5).Index(0).SetUint(7);
    fmt.Print(name, " slice ", at);
    v.Slice3(2, 4, 6).Index(0).SetUint(8);
    fmt.Print(" slice3 ", at);
    v.Slice(0, v.Len()).Slice(1, 4).Bytes()[1] = 9;
    fmt.Print(" bytes of a slice ", at);
    v.Bytes()[2] = 10;
    fmt.Print(" bytes ", at);
    v.Index(2).SetUint(11);
    fmt.Print(" index ", at);
    var (s, t) = (v.Slice(2, 5), v.Slice3(2, 4, 6));
    at = 12;
    fmt.Println(" read", s.Index(0), t.Index(0), s.Len(), s.Cap(), t.Len(), t.Cap());
}

partial struct wide /*[8]byte*/;

internal static void reflected() {
    var buf = new slice<byte>(64);
    sharesWith("conversion", reflect.ValueOf(Ꮡ(array<byte>.Alias(buf[40..], 8)).OrTypedNil(8L)).Elem(), ref buf[42]);
    sharesWith("unsafe", reflect.ValueOf(array<byte>.AliasPointer(Ꮡ(buf, 40), 8).OrTypedNil(8L)).Elem(), ref buf[42]);
    sharesWith("first", reflect.ValueOf(Ꮡ(array<byte>.Alias(buf, 8)).OrTypedNil(8L)).Elem(), ref buf[2]);
    sharesWith("whole", reflect.ValueOf(Ꮡ(array<byte>.Alias(buf.slice(8, 16, 16), 8)).OrTypedNil(8L)).Elem(), ref buf[10]);
    sharesWith("defined", reflect.ValueOf(Ꮡ((wide)array<byte>.Alias(buf[20..], 8)).OrTypedNil(8L)).Elem(), ref buf[22]);
    ref var arr = ref heap(new array<byte>(64), out var Ꮡarr);
    sharesWith("array", reflect.ValueOf(array<byte>.AliasPointer(Ꮡarr.at<byte>(40), 8).OrTypedNil(8L)).Elem(), ref arr[42]);
    ref var rows = ref heap(new array<array<byte>>(4, () => new(8)), out var Ꮡrows);
    sharesWith("row", reflect.ValueOf(Ꮡrows.at<array<byte>>(1)).Elem(), ref rows[1][2]);
    var own = Ꮡ(new array<byte>(8));
    sharesWith("own", reflect.ValueOf(own.OrTypedNil(8L)).Elem(), ref (own.at<byte>(2)).DerefOrNull());

    var words = slice<@string>(["a", "b", "c", "d", "e"]);
    var w = reflect.ValueOf(Ꮡ(array<@string>.Alias(words[1..], 3)).OrTypedNil(3L)).Elem();
    w.Slice(1, 3).Index(0).SetString("C");
    reflect.Copy(w.Slice(2, 3), reflect.ValueOf(slice<@string>(["D", "E"])));
    fmt.Println(words, w.Slice(0, 2), w.Slice(1, 1).Len());

    var grown = reflect.Append(w.Slice(0, 3), reflect.ValueOf("x"));
    grown.Index(0).SetString("other");
    fmt.Println(words, grown);

    var cells = slice<cell>([new(id: 1), new(id: 2), new(id: 3)]);
    var c = reflect.ValueOf(Ꮡ(array<cell>.Alias(cells[1..], 2)).OrTypedNil(2L)).Elem().Slice(1, 2);
    c.Interface()._<slice<cell>>()[0].bump();
    c.Index(0).Addr().Interface()._<ж<cell>>().Ꮡtag.set(5);
    fmt.Println(cells);

    var bufʗ1 = buf;
    recovered("reflect slice", [GoFunc("reflected.func1")] () => {
        reflect.ValueOf(Ꮡ(array<byte>.Alias(bufʗ1[40..], 8)).OrTypedNil(8L)).Elem().Slice(2, 9);
    });
    var bufʗ2 = buf;
    recovered("reflect slice3", [GoFunc("reflected.func2")] () => {
        reflect.ValueOf(Ꮡ(array<byte>.Alias(bufʗ2[40..], 8)).OrTypedNil(8L)).Elem().Slice3(2, 4, 9);
    });
}

} // end main_package
