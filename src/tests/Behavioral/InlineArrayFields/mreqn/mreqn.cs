namespace go.InlineArrayFields;

using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class mreqn_package {

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct Mreqn {
    [FieldOffset(0)] public array4<byte> Multiaddr;
    [FieldOffset(4)] public array4<byte> Address;
    [FieldOffset(8)] public int32 Ifindex;
}

public static slice<byte> Bytes(ж<Mreqn> m) {
    return @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(m), 0, 12);
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Rows {
    [FieldOffset(0)] [GoInlineArrayNamed<array<array<uint16>>>] public array2<array3<uint16>> Cells;
    [FieldOffset(12)] public uint32 N;
}

public static ж<Rows> ViewRows(@unsafe.Pointer p) { return @unsafe.Pointer.To<Rows>(p); }

partial struct Prop {
    public Mreqn Req;
    public uint32 PID;
}

} // end mreqn_package
