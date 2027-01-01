namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using iter = iter_package;

partial class main_package {

public partial struct hash /*[4]byte*/;
partial struct octet /*num:byte*/;
partial struct octets /*[4]octet*/;
/*[2][3]*/ partial struct matrix /*[2]array<nint>*/;
partial struct hashes /*[2]hash*/;
partial struct words /*[3]@string*/;
partial struct none /*[0]nint*/;
partial struct raw /*[]byte*/;

partial struct header {
    public nint Number;
    public hash Parent;
    public array<byte> Plain = new(4);
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panics:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static reflect.Value at(any p) { return reflect.ValueOf(p).Elem(); }

internal static partial void main() {
    ref var h = ref heap<hash>(new hash(new byte[]{1, 2, 3, 4}.array()), out var Ꮡh);
    var s = at(Ꮡh).Slice(1, 3);
    s.Index(0).SetUint(20);
    var evalᴛ1 = s.Len();
    var evalᴛ2 = s.Cap();
    var evalᴛ3 = s.Type();
    fmt.Println("slice", h.Clone(), s, evalᴛ1, evalᴛ2, evalᴛ3);

    ref var zero = ref heap(new hash(), out var Ꮡzero);
    var z = at(Ꮡzero).Slice(0, 2);
    z.Index(1).SetUint(7);
    fmt.Println("slice of a zero variable", zero.Clone(), z);

    ref var full = ref heap(new hash(), out var Ꮡfull);
    var f = at(Ꮡfull).Slice3(1, 2, 3);
    f.Index(0).SetUint(9);
    f = reflect.Append(f, reflect.ValueOf((byte)8));
    var evalᴛ4 = f.Len();
    var evalᴛ5 = f.Cap();
    fmt.Println("slice3", full.Clone(), f, evalᴛ4, evalᴛ5);

    ref var viaBytes = ref heap(new hash(), out var ᏑviaBytes);
    nint n = copy(at(ᏑviaBytes).Bytes(), "abcd"u8);
    fmt.Println("bytes", n, viaBytes);
    var b = at(ᏑviaBytes).Bytes();
    viaBytes[0] = (byte)'z';
    fmt.Println("bytes sees the variable", (@string)b, len(b), cap(b));

    ref var filled = ref heap(new hash(), out var Ꮡfilled);
    copy(at(Ꮡfilled).Slice(0, 4).Interface()._<slice<byte>>(), "wxyz"u8);
    fmt.Println("interface", (@string)(filled[..]));

    ref var hd = ref heap(new header(), out var Ꮡhd);
    copy(at(Ꮡhd).Field(1).Bytes(), "pare"u8);
    at(Ꮡhd).Field(1).Slice(2, 4).Index(0).SetUint('R');
    copy(at(Ꮡhd).Field(2).Bytes(), "plai"u8);
    fmt.Println("field", hd);

    var list = GoReflect.WithElemDims(new slice<hash>(3), 4);
    var lv = reflect.ValueOf(list);
    copy(lv.Index(1).Bytes(), "elem"u8);
    lv.Index(2).Slice3(1, 3, 4).Index(1).SetUint(5);
    fmt.Println("element", list);
    ref var pair = ref heap(new hashes(), out var Ꮡpair);
    copy(at(Ꮡpair).Index(1).Bytes(), "pair"u8);
    var inner = at(Ꮡpair).Slice(0, 1);
    copy(inner.Index(0).Bytes(), "zero"u8);
    var evalᴛ6 = inner.Type();
    fmt.Println("element of an array", pair.Clone(), evalᴛ6);

    var p = reflect.New(reflect.TypeOf(new hash(new byte[4].array())));
    copy(p.Elem().Bytes(), "newh"u8);
    fmt.Println("new", p.Elem().Interface()._<hash>(), p.Interface()._<ж<hash>>().Value.Clone());

    var before = viaBytes.Clone();
    copy(at(ᏑviaBytes).Bytes(), "ABCD"u8);
    fmt.Println("copy", before, viaBytes);

    ref var os = ref heap(new octets(), out var Ꮡos);
    copy(at(Ꮡos).Bytes(), "octe"u8);
    at(Ꮡos).Slice(0, 1).Index(0).SetUint(1);
    var evalᴛ7 = at(Ꮡos);
    var evalᴛ8 = evalᴛ7.Slice(0, 1);
    var evalᴛ9 = evalᴛ8.Type();
    fmt.Println("defined element", os.Clone(), evalᴛ9);
    ref var ws = ref heap(new words(), out var Ꮡws);
    at(Ꮡws).Slice(1, 3).Index(1).SetString("last");
    fmt.Printf("strings %q\n"u8, ws);
    ref var m = ref heap(new matrix(), out var Ꮡm);
    var row = at(Ꮡm).Slice(1, 2);
    row.Index(0).Index(2).SetInt(6);
    row.Index(0).Slice(0, 1).Index(0).SetInt(4);
    var evalᴛ10 = row.Type();
    fmt.Println("nested", m.Clone(), evalᴛ10, row);
    ref var e = ref heap(new none(), out var Ꮡe);
    fmt.Println("empty", at(Ꮡe).Slice(0, 0).Len(), at(Ꮡe).Slice3(0, 0, 0).Cap(), at(Ꮡe).Slice(0, 0).Type());

    ref var l = ref heap(new hash(), out var Ꮡl);
    at(Ꮡl).Index(3).SetUint(3);
    var evalᴛ11 = at(Ꮡl);
    var evalᴛ12 = evalᴛ11.Len();
    var evalᴛ13 = at(Ꮡl);
    var evalᴛ14 = evalᴛ13.Cap();
    var evalᴛ15 = at(Ꮡl);
    var evalᴛ16 = evalᴛ15.Index(3);
    var evalᴛ17 = reflect.ValueOf(l.Clone());
    var evalᴛ18 = evalᴛ17.Len();
    fmt.Println("len", evalᴛ12, evalᴛ14, evalᴛ16, l.Clone(), evalᴛ18);
    nint count = 0;
    // for i, v := range at(&l).Seq2()
    var seqᴛ1 = at(Ꮡl).Seq2();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range1")] (reflect.Value i, reflect.Value v) => {
        rangeᴛ1.Enter();
        var evalᴛ19 = i.Int();
        var evalᴛ20 = v.Uint();
        count += (nint)evalᴛ19 * (nint)evalᴛ20;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println("seq2", count);

    ref var r = ref heap<raw>(out var Ꮡr);
    at(Ꮡr).SetBytes(slice<byte>("raw"u8));
    at(Ꮡr).Slice(1, 2).Index(0).SetUint('A');
    fmt.Println("setbytes", (@string)(slice<byte>)r);

    @try("setbytes", [GoFunc("main.func1")] () => {
        at(Ꮡh).SetBytes(slice<byte>("x"u8));
    });
    @try("slice past the end", [GoFunc("main.func2")] () => {
        at(Ꮡh).Slice(1, 5);
    });
    @try("slice backwards", [GoFunc("main.func3")] () => {
        at(Ꮡh).Slice(3, 2);
    });
    @try("slice3 past the end", [GoFunc("main.func4")] () => {
        at(Ꮡh).Slice3(0, 1, 5);
    });
    @try("slice not addressable", [GoFunc("main.func5")] () => {
        reflect.ValueOf(Ꮡh.Value.Clone()).Slice(0, 1);
    });
    @try("slice3 not addressable", [GoFunc("main.func6")] () => {
        reflect.ValueOf(Ꮡh.Value.Clone()).Slice3(0, 1, 1);
    });
    @try("bytes not addressable", [GoFunc("main.func7")] () => {
        reflect.ValueOf(Ꮡh.Value.Clone()).Bytes();
    });
    @try("bytes of strings", [GoFunc("main.func8")] () => {
        at(Ꮡws).Bytes();
    });
    @try("index past the end", [GoFunc("main.func9")] () => {
        at(Ꮡh).Index(4);
    });
    fmt.Println("after", h);
}

} // end main_package
