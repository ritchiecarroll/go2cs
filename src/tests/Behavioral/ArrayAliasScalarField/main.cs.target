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

public partial struct inner {
    public uint32 U, V;
}

partial struct outer {
    public inner In;
    public nint W;
}

internal static readonly ж<P> Ꮡshared = new StaticBox<P>(default(P));
internal static ref P shared => ref ((StaticBox<P>)Ꮡshared).ValueSlot;

partial struct j {
    public nint Ifindex;
    public uint64 Name;
    public uint32 PGN;
    public uint8 Addr;
}

internal static void main() {
    var p = Ꮡ(new P(1, 2));
    var ar = @unsafe.ArrayPointer<nint>.Of(p.ᏑA, 2);
    fmt.Println("1 first field as [2]int:", ar.ElementRef(0), ar.ElementRef(1), /* len(ar) */ (nint)2);

    ar.ElementRef(1) = 9;
    fmt.Println("2 write through to the next field:", p.B, @unsafe.ArrayPointer<nint>.Load(ar));

    fmt.Println("3 same address as the struct read as [2]int:", ar == @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.FromPinnedBox(p), 2));

    var q = Ꮡ(new Q(1, 2, 3, 4, 5));
    var y = @unsafe.ArrayPointer<uint16>.Of(q.ᏑY, 1);
    var yz = @unsafe.ArrayPointer<uint16>.Of(q.ᏑY, 2);
    fmt.Println("4 later field as [1]uint16 and [2]uint16:", y.ElementRef(0), yz.ElementRef(0), yz.ElementRef(1));

    yz.ElementRef(1) = 30;
    y.ElementRef(0) = 20;
    fmt.Println("5 writes from a later field:", q.Y, q.Z, q.X);

    var s = Ꮡ(new j());
    var addr = @unsafe.ArrayPointer<byte>.Of(s.ᏑAddr, 1);
    addr.ElementRef(0) = 7;
    fmt.Println("6 one-element view of a byte field:", s.Addr);

    ref var v = ref heap(new P(), out var Ꮡv);
    var va = @unsafe.ArrayPointer<nint>.Of(Ꮡv.ᏑA, 2);
    va.ElementRef(1) = 5;
    fmt.Println("7 a struct variable:", v.B, @unsafe.ArrayPointer<nint>.Load(va));

    nint sum = 0;
    foreach (var (i, x) in range(ar.slice())) {
        sum += (i + 1) * x;
    }
    fmt.Println("8 range over the view:", sum);

    var deep = Ꮡ(new outer(In: new inner(U: 1, V: 2)));
    var uv = @unsafe.ArrayPointer<uint32>.Of(deep.ᏑIn.ᏑU, 2);
    uv.ElementRef(1) = 8;
    fmt.Println("9 two selections deep:", uv.ElementRef(0), deep.In.V);

    shared.B = 3;
    var sh = @unsafe.ArrayPointer<nint>.Of(Ꮡshared.ᏑA, 2);
    sh.ElementRef(0) = 4;
    fmt.Println("10 a package variable:", shared.A, sh.ElementRef(1));
}

} // end main_package
