namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using mreqn = InlineArrayFields.mreqn_package;
using InlineArrayFields;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 4, Align = 4), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct Plain {
    [FieldOffset(0)] public int32 N;
}

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct Holder {
    [FieldOffset(0)] public Plain P;
    [FieldOffset(4)] public array8<byte> Buf;
}

[global::go.golib.GoInlineLayout(Size = 6, Align = 2), StructLayout(LayoutKind.Explicit, Size = 6)] partial struct S22 {
    [FieldOffset(0)] [GoAlignmentCarrier(typeof(array<int16>))] public readonly short FforceAlignment;
    [FieldOffset(0)] public array5<int8> Fa;
    [FieldOffset(5)] public array1<byte> Fpad;
}

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct Named {
    [FieldOffset(0)] public uint8 FnName;
    [FieldOffset(1)] public array7<int8> FzName;
    [FieldOffset(8)] public float32 FrLimit;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 2), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Grid {
    [FieldOffset(0)] public array2<array3<int16>> Cells;
    [FieldOffset(12)] public array4<uint8> Off;
}

internal static ж<Holder> view(@unsafe.Pointer p) { return @unsafe.Pointer.To<Holder>(p); }

internal static ж<S22> s22(@unsafe.Pointer p) { return @unsafe.Pointer.To<S22>(p); }

internal static ж<Named> named(@unsafe.Pointer p) { return @unsafe.Pointer.To<Named>(p); }

internal static ж<Grid> grid(@unsafe.Pointer p) { return @unsafe.Pointer.To<Grid>(p); }

internal static any box(any v) { return v; }

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct PairHolder {
    [FieldOffset(0)] public Pair P;
    [FieldOffset(8)] public array4<byte> B;
}

internal static ж<PairHolder> pairView(@unsafe.Pointer p) { return @unsafe.Pointer.To<PairHolder>(p); }

internal static void main() {
    ref var raw = ref heap(new array<byte>(16), out var Ꮡraw);
    foreach (var i in range(len(raw))) {
        raw[i] = (byte)(i + 1);
    }
    var h = view(@unsafe.Pointer.FromPinnedBox(Ꮡraw.at<byte>(0)));
    nint n = /* len(h.Buf) */ 8 + /* cap(h.Buf) */ 8;
    foreach (var i in range(/* h.Buf */ 8)) {
        h.Buf[i] += (byte)i;
    }
    foreach (var (i, bΔ1) in range(h.Buf.ΔRangeSnapshot())) {
        n += i * (nint)bΔ1;
    }
    h.Buf[2] += 3;
    fmt.Println(n, h.P.N, h.Buf[0], h.Buf[7], raw[6], raw[11]);
    fmt.Println(h.Buf.ΔCopy());
    fmt.Printf("%v %d\n"u8, h.Buf.ΔCopy(), /* unsafe.Sizeof(*h) */ (uintptr)12);

    var s = s22(@unsafe.Pointer.FromPinnedBox(Ꮡraw.at<byte>(0)));
    s.Fa[1] = (int8)(-2);
    fmt.Println(/* unsafe.Sizeof(*s) */ (uintptr)6, /* unsafe.Alignof(*s) */ (uintptr)2, s.Fa[0], s.Fa[1], raw[1]);

    var x = new Named(FnName: 6, FzName: new array7<int8>((int8)'s', (int8)'e', (int8)'c', (int8)'o', (int8)'n', (int8)'d'), FrLimit: 4.5F);
    fmt.Println(x.FnName, x.FzName[0], x.FzName[5], x.FzName[6], x.FrLimit, /* unsafe.Sizeof(x) */ (uintptr)12);
    _ = (Func<@unsafe.Pointer, ж<Named>>)(named);

    var g = new Grid(Cells: new array2<array3<int16>>(new array3<int16>(1, 2, 3), new array3<int16>(4, 5, 6)), Off: new array4<uint8>(default, 7, 9));
    var b = box(g.Off.ΔCopy());
    g.Off[1] = 0;
    fmt.Println(b, g.Off.ΔCopy(), AreEqual(box(g.Cells.ΔSelect(static Δe1 => Δe1.ΔCopy())), box(new array<int16>[]{array<int16>([1, 2, 3]), array<int16>([4, 5, 6])}.array())));
    var switchᴛ1 = box(g.Cells[1].ΔCopy());
    switch (switchᴛ1.type()) {
    case array<int16> v when v.Length == 3: {
        v = v.Clone();
        fmt.Println("[3]int16", v[0], v[2]);
        break;
    }
    default: {
        var v = switchᴛ1;
        fmt.Println("other", v);
        break;
    }}
    var m = new map<any, nint>{[box(g.Cells[0].ΔCopy())] = 1};
    var evalᴛ1 = reflect.ValueOf(g.Off.ΔCopy());
    var evalᴛ2 = evalᴛ1.Cap();
    var evalᴛ3 = reflect.ValueOf(g.Cells.ΔSelect(static Δe1 => Δe1.ΔCopy()));
    var evalᴛ4 = evalᴛ3.Index(1);
    var evalᴛ5 = evalᴛ4.Len();
    fmt.Println(m[array<int16>([1, 2, 3])], evalᴛ2, evalᴛ5);
    fmt.Printf("%T %v\n"u8, g.Cells.ΔSelect(static Δe1 => Δe1.ΔCopy()), g.Cells[1].ΔCopy());
    _ = (Func<@unsafe.Pointer, ж<Grid>>)(grid);

    ref var pr = ref heap<array<byte>>(array<byte>([1, 0, 0, 0, 2, 0, 0, 0, 9, 8, 7, 6]), out var Ꮡpr);
    var ph = pairView(@unsafe.Pointer.FromPinnedBox(Ꮡpr.at<byte>(0)));
    fmt.Println(ph.P.X, ph.P.Y, ph.B[0], ph.B[3], /* unsafe.Sizeof(*ph) */ (uintptr)12);

    ref var mq = ref heap(new mreqn.Mreqn(), out var Ꮡmq);
    var grp = slice<byte>([224, 0, 0, 1]);
    mq.Multiaddr = new array4<byte>(grp[0], grp[1], grp[2], grp[3]);
    mq.Address = new array4<byte>(default, default, default, 9);
    mq.Ifindex = 2;
    var mb = mreqn.Bytes(Ꮡmq);
    fmt.Println(mq.Multiaddr[0], mq.Multiaddr[3], mq.Address[3], mb[0], mb[7], mb[8], len(mb));
    fmt.Println(mq.Multiaddr == new array4<byte>(224, 0, 0, 1), new array4<byte>() != mq.Address, mq.Address == new array4<byte>(default, default, default, 8));
    switch (mq.Multiaddr) {
    case var ᴛ when ᴛ == new array4<byte>(224, 0, 0, 2): {
        fmt.Println("all routers");
        break;
    }
    case var ᴛ when ᴛ == new array4<byte>(224, 0, 0, 1): {
        fmt.Println("all hosts");
        break;
    }
    default: {
        fmt.Println("other group");
        break;
    }}

    foreignReads();

    throughUnnamed();
    intoGrid();
    afterPrint();
    throughReflect();
}

[global::go.golib.GoInlineLayout(Size = 20, Align = 2), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct Frame_T /*dyn*/ {
    [FieldOffset(0)] public array2<uint16> A;
    [FieldOffset(4)] public array2<Point> B;
    [FieldOffset(12)] public array2<array2<uint16>> C;
}

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct Frame_R /*dyn*/ {
    [FieldOffset(0)] public array3<int32> K;
}

[global::go.golib.GoInlineLayout(Size = 36, Align = 4), StructLayout(LayoutKind.Explicit, Size = 36)] partial struct Frame {
    [FieldOffset(0)] public int16 N;
    [FieldOffset(2)] public Frame_T T;
    [FieldOffset(24)] public Frame_R R;
}

[global::go.golib.GoInlineLayout(Size = 4, Align = 2), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct Point {
    [FieldOffset(0)] public uint16 X;
    [FieldOffset(2)] public uint16 Y;
}

internal static void throughUnnamed() {
    var f = Ꮡ(new Frame());
    fmt.Print(~f.Reinterpret<Frame, int16>(), " ");
    var (u, r) = (f.ᏑT, f.ᏑR);
    u.Value.A[1] = 2;
    u.Value.A[1]++;
    u.Value.B[1].Y = 5;
    u.Value.B[1].Y++;
    u.Value.B[0].X = 7;
    u.Value.C[1][0] = 8;
    u.Value.C[1][0] <<= 1;
    foreach (var i in range(/* r.K */ 3)) {
        r.Value.K[i] = (int32)i + 1;
    }
    fmt.Println(f.T.A[0], f.T.A[1], f.T.B[0].X, f.T.B[1].Y, f.T.C[1][0], f.R.K[2], u.Value.B[1].Y, u.Value.C[1][0]);
}

[global::go.golib.GoInlineLayout(Size = 28, Align = 4), StructLayout(LayoutKind.Explicit, Size = 28)] partial struct Raster {
    [FieldOffset(0)] public int16 N;
    [FieldOffset(4)] public array3<array2<float32>> Rows;
}

internal partial struct intoGrid_s /*dyn*/ {
    public ж<nint> P;
    public Raster R;
}

internal static void intoGrid() {
    var r = Ꮡ(new Raster());
    fmt.Print(~@unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(r), 8)), " ");
    ref var s = ref heap<intoGrid_s>(new intoGrid_s(), out var Ꮡs);
    (@unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs), 16))).Value = 3F;
    var row = @unsafe.Pointer.ToArray<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs), 28), 2);
    row.ElementRef(1) = 4F;
    fmt.Println(s.R.Rows[0][1], s.R.Rows[2][1], row.Value);
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 8), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Cell {
    [FieldOffset(0)] public array2<int64> V;
}

[global::go.golib.GoInlineLayout(Size = 104, Align = 8), StructLayout(LayoutKind.Explicit, Size = 104)] partial struct Board {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] public array2<array3<Cell>> Cells;
}

[global::go.golib.GoInlineLayout(Size = 56, Align = 8), StructLayout(LayoutKind.Explicit, Size = 56)] partial struct Shelf {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] public array3<Cell> Cells;
}

internal static void afterPrint() {
    ref var words = ref heap(new array<int64>(13), out var Ꮡwords);
    words[0] = 1;
    var (b, h) = (@new<Board>(), @new<Shelf>());
    var (board, shelf) = (Ꮡwords.at<int64>(0).Reinterpret<int64, Board>(), Ꮡwords.at<int64>(0).Reinterpret<int64, Shelf>());
    (b.Value, h.Value) = (board.Value, shelf.Value);
    fmt.Print(len(fmt.Sprintf("%+v"u8, b.OrTypedNil())), len(fmt.Sprintf("%+v"u8, h.OrTypedNil())), " ");
    var p = @unsafe.Pointer.ToArray<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), 24), 2);
    var q = @unsafe.Pointer.ToArray<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h), 24), 2);
    var (x, y) = (p.at<int64>(1), q.at<int64>(1));
    (x.Value, y.Value) = (7, 8);
    fmt.Println(b.Cells[0][1].V.ΔCopy(), h.Cells[1].V.ΔCopy(), p.ElementRef(1), q.ElementRef(1));
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct Sample {
    [FieldOffset(0)] public int64 N;
    [FieldOffset(8)] public array6<int32> K;
}

internal static void throughReflect() {
    ref var words = ref heap(new array<int64>(4), out var Ꮡwords);
    words[1] = 8589934593L;
    var s = @new<Sample>();
    s.Value = ~Ꮡwords.at<int64>(0).Reinterpret<int64, Sample>();
    var k = reflect.ValueOf(s.OrTypedNil()).Elem().Field(1);
    @unsafe.Pointer at = k.UnsafeAddrPointer();
    var p = @unsafe.Pointer.ToArray<int32>(at, 2);
    p.ElementRef(1)++;
    var (a, sum) = (p.Value.Clone(), (int32)0);
    foreach (var (_, v) in range(p.Value.ΔRangeSnapshot())) {
        sum += v;
    }
    fmt.Println(a.Clone(), len(p.slice()), cap(p.slice()), sum, p.OrTypedNil(2L), reflect.ValueOf(p.OrTypedNil(2L)).Elem().Len(), @unsafe.Pointer.LoadArray<int32>(at, 2) == array<int32>([1, 3]));
    @unsafe.Pointer.StoreArray<int32>(k.Addr().UnsafePointer(), 2, array<int32>([8, 9]));
    var evalᴛ1 = k.Interface();
    fmt.Println(@unsafe.Pointer.LoadArray<int32>(at, 3), evalᴛ1, @unsafe.Pointer.ElementRef<int64>(at, 0, 3));
}

} // end main_package
