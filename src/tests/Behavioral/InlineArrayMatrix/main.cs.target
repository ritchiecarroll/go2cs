namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 52, Align = 4), StructLayout(LayoutKind.Explicit, Size = 52)] partial struct mesh {
    [FieldOffset(0)] [GoInlineArrayNamed<array<array<int32>>>] public array3<array4<int32>> M;
    [FieldOffset(48)] public int32 N;
}

internal static (slice<byte>, ж<mesh>) over() {
    var b = new slice<byte>((nint)(/* unsafe.Sizeof(mesh{}) */ (uintptr)52));
    var f = @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, int32>(), 13);
    foreach (var i in range(len(f))) {
        f[i] = (int32)i + 1;
    }
    var ᴛ1 = Ꮡ(b, 0).Reinterpret<byte, mesh>();
    return (b, ᴛ1);
}

internal static int32 trace(/*[3][4]*/ array<array<int32>> m) {
    m = m.Clone();

    m[0][0]++;
    return m[0][0] + m[1][1] + m[2][2];
}

internal static /*[3][4]*/ array<array<int32>> get(this ref mesh h) { return h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()); }

internal static void set(this ref mesh h, /*[3][4]*/ array<array<int32>> m) {
    m = m.Clone();

    h.M = m.ΔSelect(static Δe1 => (array4<int32>)Δe1);
}

internal static (/*[3][4]*/ array<array<int32>>, /*[4]*/ array<int32>, error) both() {
    return (new array<array<int32>>(3, () => new(4)){[1] = array<int32>([1, 1, 1, 1])}, array<int32>(4, [8, 8]), default);
}
internal static int32 /*n*/ rows(params variadic<array<int32>> rsʗp) {
    int32 n = default;
    var rs = rsʗp.sslice();

    foreach (var (_, vᴛ1) in range(rs)) {
        var r = vᴛ1.Clone();

        n += r[3];
    }
    return n;
}
internal static void bump(ref array<int32> r) { r[0] += 100; }

public partial struct vec /*[2]int16*/;

internal static nint dot(this vec v, vec o) {
    v = v.Clone();
    o = o.Clone();

    return (nint)v[0] * (nint)o[0] + (nint)v[1] * (nint)o[1];
}

internal static void neg(this ref vec v) { (v.Value[0], v.Value[1]) = ((int16)(-v.Value[0]), (int16)(-v.Value[1])); }

public partial struct mat /*[2]vec*/;

public static @string String(this mat m) {
    m = m.Clone();

    return fmt.Sprint("|", m[0], m[1], "|");
}

internal static (mat, vec) two(this mat m) {
    m = m.Clone();

    return (m.t(), m[1].Clone());
}

internal static mat t(this mat m) {
    m = m.Clone();

    return new mat(new vec[]{new int16[]{m[0][0], m[1][0]}.array(), new int16[]{m[0][1], m[1][1]}.array()}.array());
}

[global::go.golib.GoInlineLayout(Size = 6, Align = 2), StructLayout(LayoutKind.Explicit, Size = 6)] public partial struct cell {
    [FieldOffset(0)] internal uint8 id;
    [FieldOffset(2)] [GoInlineArrayNamed<vec>] internal array2<int16> v;
}

internal static nint hit(this ж<cell> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.id++;
    Ꮡc.Ꮡv.ΔInlineArray<int16>().Reinterpret<array<int16>, vec>().neg();
    return (nint)c.id;
}

[global::go.golib.GoInlineLayout(Size = 42, Align = 2), StructLayout(LayoutKind.Explicit, Size = 42)] partial struct block {
    [FieldOffset(0)] [GoInlineArrayNamed<mat>] public array2<array2<int16>> A;
    [FieldOffset(8)] [GoInlineArrayNamed<array<array<array<uint8>>>>] public array2<array2<array2<uint8>>> Cube;
    [FieldOffset(16)] [GoInlineArrayNamed<array<array<cell>>>] public array2<array2<cell>> Cs;
    [FieldOffset(40)] public uint16 Tail;
}

internal static void whole() {
    var (b, h) = over();
    fmt.Println(h.N, h.M[2][1], /* len(h.M) */ (nint)3, /* len(h.M[0]) */ (nint)4, h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()));
    var m = h.M.ΔSelect(static Δe1 => Δe1.ΔCopy());
    m[0][0] = 99;
    fmt.Println(m, h.M[0][0], h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()) == m, m != h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), h.M == new array3<array4<int32>>(new array4<int32>(1, 2, 3, 4), new array4<int32>(5, 6, 7, 8), new array4<int32>(9, 10, 11, 12)));
    fmt.Println(trace(h.M.ΔSelect(static Δe1 => Δe1.ΔCopy())), h.get()[2].Clone(), rows(h.M[0].ΔCopy(), h.M[2].ΔCopy(), m[1].Clone()), h.M[0][0]);
    h.set(m);
    h.M[1] = new array4<int32>(default, 7);
    (h.M[2], h.M[0]) = (h.M[0], h.M[2]);
    fmt.Println(b);
    ref var hᴛ1 = ref h.M;
    (var mᴛ1, array3<array4<int32>> hᴛ2) = (h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), m.ΔSelect(static Δe1 => (array4<int32>)Δe1));
    m.Assign(mᴛ1);
    hᴛ1 = hᴛ2;
    fmt.Println(m, h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()));
    var g = h.Value;
    g.M[1][1] = -1;
    fmt.Println(g, h.M[1].ΔCopy(), g == h.Value, new mesh(M: m.ΔSelect(static Δe1 => (array4<int32>)Δe1).Clone(), N: 5), new mesh(M: new array3<array4<int32>>(default, default, m[0].Clone())));
    var keys = GoReflect.WithMapKeyDims(new map<array<array<int32>>, @string>{[h.M.ΔSelect(static Δe1 => Δe1.ΔCopy())] = "h", [m.Clone()] = "m"}, 3, 4);
    fmt.Println(keys[h.M.ΔSelect(static Δe1 => Δe1.ΔCopy())], keys[g.M.ΔSelect(static Δe1 => Δe1.ΔCopy())] == "", len(keys));
    any x = h.M.ΔSelect(static Δe1 => Δe1.ΔCopy());
    var (_, ok) = x._<array<array<int32>>>(ᐧ, 3, 4);
    fmt.Println(ok, AreEqual(x, ((any)h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()))), reflect.TypeOf(h.M.ΔSelect(static Δe1 => Δe1.ΔCopy())), reflect.ValueOf(h.Value).Field(0).Index(2).Index(3).Int());
    nint i = 1;
    var err = ((error)default);
    var (ᴛ2, ᴛ3, ᴛ4) = both();
    ref var mᴛ2 = ref m[i];
    (h.M, var mᴛ3, err) = (ᴛ2.ΔSelect(static Δe1 => (array4<int32>)Δe1), ᴛ3, ᴛ4);
    mᴛ2.Assign(mᴛ3);
    fmt.Println(h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), m[1].Clone(), err);
    ref var hᴛ3 = ref h.M[i];
    (var mᴛ4, array4<int32> hᴛ4, err) = both();
    m.Assign(mᴛ4);
    hᴛ3 = hᴛ4;
    fmt.Println(h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), m);
    h.M = new array3<array4<int32>>();
    fmt.Println(b[..52], h.N);
}

internal static void row() {
    var (b, h) = over();
    var r = h.M[1].ΔCopy();
    r[0] = 50;
    var p = h.ᏑM.ΔInlineArray<array4<int32>>().at<array4<int32>>(1).ΔInlineArray<int32>();
    p.Value[2] = 70;
    var q = h.ᏑM.ΔInlineArray<array4<int32>>().at<array4<int32>>(1).ΔInlineArray<int32>().at<int32>(3);
    q.Value++;
    bump(ref (p).DerefOrNull());
    bump(ref (h.ᏑM.ΔInlineArray<array4<int32>>().at<array4<int32>>(2).ΔInlineArray<int32>()).DerefOrNull());
    fmt.Println(r, h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), p.Value, p == h.ᏑM.ΔInlineArray<array4<int32>>().at<array4<int32>>(1).ΔInlineArray<int32>());
    var s = h.ᏑM.ΔInlineArray<array4<int32>>().at<array4<int32>>(0).ΔInlineSlice<int32>()[1..];
    s[0] = -1;
    copy(ref h.M[2], 2, 4, s);
    fmt.Println(s, h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), len(s), cap(s), b[4..8]);
    p.Assign(r);
    foreach (var (i, vᴛ1) in range(h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()))) {
        var rΔ1 = vᴛ1.Clone();

        rΔ1[0] = 0;
        foreach (var (j, x) in range(rΔ1.ΔRangeSnapshot())) {
            h.M[i][j] = x * 2;
        }
    }
    foreach (var i in range(/* h.M */ 3)) {
        h.M[i][i]--;
    }
    fmt.Println(h.M.ΔSelect(static Δe1 => Δe1.ΔCopy()));
    switch (h.M[0]) {
    case var ᴛ when ᴛ == new array4<int32>(): {
        fmt.Println("zero");
        break;
    }
    case var ᴛ when ᴛ == h.M[0]: {
        fmt.Println("same");
        break;
    }}

}

internal static void named() {
    var b = new slice<byte>((nint)(/* unsafe.Sizeof(block{}) */ (uintptr)42));
    foreach (var i in range(len(b))) {
        b[i] = (byte)(i % 5);
    }
    var h = Ꮡ(b, 0).Reinterpret<byte, block>();
    var evalᴛ1 = new mat(h.A.ΔSelect(static Δe1 => new vec(Δe1.ΔCopy()))).t();
    var evalᴛ2 = new vec(h.A[1].ΔCopy()).dot(new vec(h.A[0].ΔCopy()));
    fmt.Println(new mat(h.A.ΔSelect(static Δe1 => new vec(Δe1.ΔCopy()))), evalᴛ1, evalᴛ2, h.Cube.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy())), h.Cube[1].ΔSelect(static Δe1 => Δe1.ΔCopy()), h.Cube[1][0][1], h.Tail);
    h.ᏑA.ΔInlineArray<array2<int16>>().at<array2<int16>>(1).ΔInlineArray<int16>().Reinterpret<array<int16>, vec>().neg();
    var (ᴛ5, ᴛ6) = new mat(h.A.ΔSelect(static Δe1 => new vec(Δe1.ΔCopy()))).two();
    (h.A, h.Cs[0][0].v) = (((array<vec>)ᴛ5).ΔSelect(static Δe1 => (array2<int16>)(array<int16>)Δe1), (array<int16>)ᴛ6);
    var a = new mat(h.A.ΔSelect(static Δe1 => new vec(Δe1.ΔCopy()))).t();
    h.A = ((array<vec>)a.t()).ΔSelect(static Δe1 => (array2<int16>)(array<int16>)Δe1);
    h.Cube[0] = h.Cube[1];
    var c = h.Cube.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy()));
    c[0][0][0] = 200;
    h.Cube[1][1] = c[0][0];
    var evalᴛ3 = a.t();
    fmt.Println(new mat(h.A.ΔSelect(static Δe1 => new vec(Δe1.ΔCopy()))), a.Clone(), c.Clone(), h.Cube.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy())), new mat(h.A.ΔSelect(static Δe1 => new vec(Δe1.ΔCopy()))) == evalᴛ3);
    var evalᴛ4 = h.ᏑCs.ΔInlineArray<array2<cell>>().at<array2<cell>>(1).ΔInlineArray<cell>().at<cell>(0).hit();
    var evalᴛ5 = h.ᏑCs.ΔInlineArray<array2<cell>>().at<array2<cell>>(1).ΔInlineArray<cell>().at<cell>(0).hit();
    var evalᴛ6 = new vec(h.Cs[0][1].v.ΔCopy()).dot(new vec(new int16[]{1, 2}.array()));
    fmt.Println(evalᴛ4, evalᴛ5, h.Cs[1][0], evalᴛ6);
    h.ᏑCs.ΔInlineArray<array2<cell>>().at<array2<cell>>(0).ΔInlineArray<cell>().at<cell>(1).Ꮡv.ΔInlineArray<int16>().Reinterpret<array<int16>, vec>().neg();
    var pc = h.ᏑCs.ΔInlineArray<array2<cell>>().at<array2<cell>>(0).ΔInlineArray<cell>().at<cell>(1);
    pc.v[0] = 9;
    var pv = h.ᏑCs.ΔInlineArray<array2<cell>>().at<array2<cell>>(0).ΔInlineArray<cell>().at<cell>(1).Ꮡv.ΔInlineArray<int16>().Reinterpret<array<int16>, vec>();
    pv.neg();
    fmt.Println(h.Cs.ΔSelect(static Δe1 => Δe1.ΔCopy()), pc.Value, /* len(h.Cs[0]) */ (nint)2);
    var k = h.Value;
    k.Cs[1][1].id = 77;
    k.A[0][0] = 5;
    fmt.Println(k, k == h.Value, h.Cs[1][1].id);
}

internal static void main() {
    whole();
    row();
    named();
}

} // end main_package
