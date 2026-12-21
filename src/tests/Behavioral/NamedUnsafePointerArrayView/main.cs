namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct P /*global::go.unsafe_package.Pointer*/;

partial struct words /*[4]uint16*/;

/*[8]*/ partial struct BP /*ж<array<byte>>*/;

partial struct A8 /*[8]byte*/;

/*[8]*/ partial struct BPA /*ж<A8>*/;

internal static void main() {
    ref var x = ref heap(new array<byte>(8), out var Ꮡx);
    P p = (P)@unsafe.Pointer.FromPinnedBox(Ꮡx);

    var s = @unsafe.Pointer.View<byte>(p, 0, 4, 8);
    s[0] = 1;
    @unsafe.Pointer.View<byte>(p, 2, 6, 8)[1] = 3;
    @unsafe.Pointer.ElementRef<byte>(p, 5, 8) = 5;
    @unsafe.Pointer.StoreArray<byte>(p, 2, array<byte>([1, 2]));
    @unsafe.Pointer.CopyInto<byte>(p, 6, 8, slice<byte>([6, 7]));
    fmt.Println("writes:", x, s[1]);

    var w = @unsafe.Pointer.View<uint16>(p, 0, 4);
    w[3] = 0x0909;
    fmt.Println("named array:", x[6], x[7], len(w));

    var three = @unsafe.Pointer.View<byte>(p, 1, 3, 5, 8);
    three = append(three, (byte)8);
    fmt.Println("three-index:", len(three), cap(three), x[3]);

    var f = @unsafe.Pointer.ToArray<byte>(p, 8);
    f.ElementRef(4) = 4;
    fmt.Println("kept:", x[4], @unsafe.Pointer.ElementRef<byte>(p, 4, 8));

    var b = new slice<byte>(8);
    Ꮡ(array<byte>.Alias(b, 8)).slice(2, 6)[0] = 99;
    var v = Ꮡ(array<byte>.Alias(b, 8)).slice(0, 4);
    v[1] = 7;
    fmt.Println("slice operand:", b[1], b[2], len(v), cap(v));

    ref var y = ref heap(new array<byte>(8), out var Ꮡy);
    BP bp = Ꮡy;
    var q = ((ж<array<byte>>)(bp)).slice(1, 3, 6);
    q[1] = 8;
    fmt.Println("defined pointer:", y[2], len(q), cap(q));

    ref var z = ref heap(new A8(), out var Ꮡz);
    BPA bpa = Ꮡz;
    var r = ((ж<A8>)(bpa)).Value[1..4];
    r[1] = 2;
    var o = ((ж<A8>)(bpa)).Value[..];
    o[3] = 4;
    fmt.Println("bpa:", z[2], len(r), cap(r));
    fmt.Println("bpa open:", z[3], len(o), cap(o));
}

} // end main_package
