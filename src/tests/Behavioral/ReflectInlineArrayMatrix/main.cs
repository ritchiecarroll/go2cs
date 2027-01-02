namespace go;

using bytes = bytes_package;
using binary = encoding.binary_package;
using gob = encoding.gob_package;
using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using encoding;
using go.arrays;
using go.golib;
using Δio = io_package;

partial class main_package {

public partial struct row /*[3]uint8*/;

public static @string String(this row r) {
    r = r.Clone();

    return fmt.Sprint("row", r[0], r[1], r[2]);
}

public partial struct grid /*[2]row*/;

[global::go.golib.GoInlineLayout(Size = 6, Align = 2), StructLayout(LayoutKind.Explicit, Size = 6)] public partial struct cell {
    [FieldOffset(0)] public uint8 A;
    [FieldOffset(2)] public array2<uint16> B;
}

[global::go.golib.GoInlineLayout(Size = 76, Align = 4), StructLayout(LayoutKind.Explicit, Size = 76)] partial struct rec {
    [FieldOffset(0)] public uint16 N;
    [FieldOffset(2)] [GoInlineArrayNamed<array<array<uint8>>>] public array2<array3<uint8>> M;
    [FieldOffset(8)] [GoInlineArrayNamed<grid>] public array2<array3<uint8>> G;
    [FieldOffset(14)] [GoInlineArrayNamed<array<array<cell>>>] public array2<array2<cell>> C;
    [FieldOffset(40)] [GoInlineArrayNamed<array<array<array<int32>>>>] public array2<array2<array2<int32>>> D;
    [FieldOffset(72)] public float32 F;
}

internal static slice<byte> raw(this ж<rec> Ꮡr) { return @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡr), 0, 76); }

internal static ж<rec> fill() {
    var r = Ꮡ(new rec(N: 7, M: new array2<array3<uint8>>(new array3<uint8>(1, 2, 3), new array3<uint8>(4, 5, 6)), G: new array2<array3<uint8>>(new array3<uint8>(7), new array3<uint8>(8, 9)), F: 1.5F));
    r.C[1][0] = new cell(3, new array2<uint16>(4, 5));
    r.D[1][0][1] = -6;
    return r;
}

internal static partial void main() {
    var r = fill();
    var whole = r.M.ΔSelect(static Δe1 => Δe1.ΔCopy());
    var evalᴛ1 = r.raw();
    fmt.Println(r.OrTypedNil(), r.Value, len(evalᴛ1));
    fmt.Printf("%v %+v %T\n"u8, r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), new grid(r.G.ΔSelect(static Δe1 => new row(Δe1.ΔCopy()))), r.D.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy())));

    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    fmt.Println(binary.Write(new bytes_BufferжWriter(Ꮡb), binary.LittleEndian, r.OrTypedNil()), b.Len(), b.Bytes()[..14]);
    ref var s = ref heap(new rec(), out var Ꮡs);
    fmt.Println(binary.Read(new bytes_BufferжReader(Ꮡb), binary.LittleEndian, Ꮡs), s == r.Value, Ꮡs.raw()[3]);

    var (j, err) = json.Marshal(r.OrTypedNil());
    fmt.Println((@string)j, err);
    s = new rec();
    fmt.Println(json.Unmarshal(j, Ꮡs), s == r.Value, s.D.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy())));
    fmt.Println(json.Unmarshal(slice<byte>(@"{""M"":[[9],[8,7,6]],""C"":[[{""A"":1}]]}"u8), Ꮡs), s.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), s.C.ΔSelect(static Δe1 => Δe1.ΔCopy()));

    b.Reset();
    ref var o2 = ref heap(new rec(), out var Ꮡo2);
    fmt.Println(gob.NewEncoder(new bytes_BufferжWriter(Ꮡb)).Encode(r.OrTypedNil()), gob.NewDecoder(new bytes_BufferжReader(Ꮡb)).Decode(Ꮡo2), o2 == r.Value);
    fmt.Println(reflect.DeepEqual(r.OrTypedNil(), Ꮡo2), reflect.DeepEqual(r.OrTypedNil(), Ꮡs));

    var v = reflect.ValueOf(r.OrTypedNil()).Elem();
    var m = v.FieldByName("M");
    var first = r.ᏑM.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(0).ΔInlineSlice<uint8>()[..];
    m.Index(0).Index(1).SetUint(20);
    m.Index(1).Set(reflect.ValueOf(array<uint8>([30, 31, 32])));
    var evalᴛ2 = r.raw();
    var evalᴛ3 = evalᴛ2[2..8];
    var evalᴛ4 = m.Interface();
    fmt.Println(r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), first, evalᴛ3, AreEqual(evalᴛ4, ((any)r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()))));
    m.Set(reflect.ValueOf(whole.Clone()));
    var evalᴛ5 = m.Index(1);
    var evalᴛ6 = evalᴛ5.Len();
    fmt.Println(r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), first, evalᴛ6);
    r.M[1][2] = 99;
    fmt.Println(m.Index(1).Index(2).Uint(), m);
    reflect.Copy(m.Index(0), m.Index(1));
    var evalᴛ7 = m.Index(0);
    var evalᴛ8 = evalᴛ7.Slice(1, 3);
    fmt.Println(r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), evalᴛ8);
    m.SetZero();
    fmt.Println(r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), first);

    var p = v.FieldByName("M").Addr().Interface()._<ж<array<array<uint8>>>>(2, 3);
    p.Value[1][0] = 5;
    var q = p.at<array<uint8>>(0);
    q.Value[2] = 6;
    fmt.Println(r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), /* len(p) */ (nint)2, p.Value);
    p.Assign(whole);
    fmt.Println(r.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), q.Value, p.Value == whole);

    [GoFunc("main.func1")] any addr(reflect.Value vΔ1) => vΔ1.Addr().Interface();
    fmt.Println(AreEqual(addr(m), addr(m)), AreEqual(addr(m), ((any)p.OrTypedNil(2L, 3L))), AreEqual(addr(m.Index(1)), ((any)(r.ᏑM.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineArray<uint8>()))), AreEqual(addr(m.Index(0)), ((any)(r.ᏑM.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineArray<uint8>()))), AreEqual(addr(m.Index(1).Index(2)), ((any)(r.ᏑM.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineArray<uint8>().at<uint8>(2)))));
    var seen = new map<any, nint>{[addr(m)] = 1, [addr(m.Index(1))] = 2};
    seen[addr(v.Field(1))]++;
    seen[r.ᏑM.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineArray<uint8>()]++;
    fmt.Println(len(seen), seen[p.OrTypedNil(2L, 3L)], seen[p.at<array<uint8>>(1)]);
    var g = v.FieldByName("G");
    fmt.Println(AreEqual(addr(g), addr(g)), new map<any, nint>{[addr(g)] = 1}[addr(v.Field(2))], AreEqual(addr(g.Index(1)), ((any)(r.ᏑG.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineArray<uint8>().Reinterpret<array<uint8>, row>()))));

    var n = g;
    n.Index(1).Set(reflect.ValueOf(new row(new uint8[]{1, 1, 1}.array())));
    n.Addr().Interface()._<ж<grid>>().Value[0][1] = 2;
    var evalᴛ9 = n.Interface();
    var evalᴛ10 = evalᴛ9._<grid>();
    var evalᴛ11 = evalᴛ10[1].Clone();
    var evalᴛ12 = n.Index(0);
    var evalᴛ13 = evalᴛ12.Interface();
    fmt.Println(new grid(r.G.ΔSelect(static Δe1 => new row(Δe1.ΔCopy()))), evalᴛ11.Clone(), evalᴛ13);

    var c = v.FieldByName("C").Index(1).Index(1);
    c.Field(0).SetUint(77);
    c.Field(1).Index(1).SetUint(78);
    var evalᴛ14 = c.Addr();
    var evalᴛ15 = evalᴛ14.Interface();
    fmt.Println(r.C.ΔSelect(static Δe1 => Δe1.ΔCopy()), evalᴛ15._<ж<cell>>().B.ΔCopy());
    var d = v.FieldByName("D").Index(0).Index(1);
    d.Index(0).SetInt(-1);
    v.FieldByName("D").Index(1).Set(v.FieldByName("D").Index(0));
    var evalᴛ16 = v.NumField();
    var evalᴛ17 = v.Field(4);
    var evalᴛ18 = evalᴛ17.Type();
    fmt.Println(r.D.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy())), evalᴛ16, evalᴛ18);

    var evalᴛ19 = fill();
    var evalᴛ20 = fill();
    var rs = slice<rec>([evalᴛ19.Value, evalᴛ20.Value]);
    var e = reflect.ValueOf(rs).Index(1);
    e.Field(1).Index(1).Index(1).SetUint(50);
    var evalᴛ21 = Ꮡ(rs, 1).raw();
    fmt.Println(rs[1].M.ΔSelect(static Δe1 => Δe1.ΔCopy()), rs[0].M.ΔSelect(static Δe1 => Δe1.ΔCopy()), evalᴛ21[6]);
    var raw = new slice<byte>((nint)(/* unsafe.Sizeof(rec{}) */ (uintptr)76));
    var o = Ꮡ(raw, 0).Reinterpret<byte, rec>();
    reflect.ValueOf(o.OrTypedNil()).Elem().Field(1).Index(1).Index(0).SetUint(60);
    reflect.ValueOf(o.OrTypedNil()).Elem().Field(0).SetUint(258);
    fmt.Println(raw[..9], o.M.ΔSelect(static Δe1 => Δe1.ΔCopy()));
}

} // end main_package
