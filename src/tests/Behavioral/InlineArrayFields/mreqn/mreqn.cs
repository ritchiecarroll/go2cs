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

} // end mreqn_package
