namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct P {
    public nint A, B;
}

partial struct Q {
    public uint8 H;
    public uint16 X, Y;
    public uint16 Z;
    public uint32 Tail;
}

partial struct j {
    public nint Ifindex;
    public uint64 Name;
    public uint32 PGN;
    public uint8 Addr;
}

internal static void main() {
    var p = Ꮡ(new P(1, 2));
    var ar = array<nint>.AliasPointer(p.ᏑA, 2);
    fmt.Println("1 first field as [2]int:", ar.Value[0], ar.Value[1], 2);

    ar.Value[1] = 9;
    fmt.Println("2 write through to the next field:", p.B, ar.Value);

    fmt.Println("3 same address as the struct read as [2]int:", ar == @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.FromPinnedBox(p), 2));

    var q = Ꮡ(new Q(1, 2, 3, 4, 5));
    var y = array<uint16>.AliasPointer(q.ᏑY, 1);
    var yz = array<uint16>.AliasPointer(q.ᏑY, 2);
    fmt.Println("4 later field as [1]uint16 and [2]uint16:", y.Value[0], yz.Value[0], yz.Value[1]);

    yz.Value[1] = 30;
    y.Value[0] = 20;
    fmt.Println("5 writes from a later field:", q.Y, q.Z, q.X);

    var s = Ꮡ(new j());
    var addr = array<byte>.AliasPointer(s.ᏑAddr, 1);
    addr.Value[0] = 7;
    fmt.Println("6 one-element view of a byte field:", s.Addr);

    ref var v = ref heap(new P(), out var Ꮡv);
    var va = array<nint>.AliasPointer(Ꮡv.ᏑA, 2);
    va.Value[1] = 5;
    fmt.Println("7 a struct variable:", v.B, va.Value);

    nint sum = 0;
    foreach (var (i, x) in range(ar.Value)) {
        sum += (i + 1) * x;
    }
    fmt.Println("8 range over the view:", sum);
}

} // end main_package
