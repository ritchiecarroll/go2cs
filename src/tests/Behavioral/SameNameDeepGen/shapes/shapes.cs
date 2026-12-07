namespace go.SameNameDeepGen;

partial class shapes_package {

partial interface PacketConn {
    @string LocalAddr();
    @string Network();
}

partial struct fakePacket {
    internal @string addr;
}

internal static @string LocalAddr⁔(/*this*/ ref fakePacket f) { return "udp:"u8 + f.addr; }
internal static @string Network⁔(/*this*/ ref fakePacket f) { return "udp"; }

public static PacketConn NewPacketConn(@string addr) { return new fakePacketжPacketConn(Ꮡ(new fakePacket(addr))); }

partial interface Addrer {
    @string LocalAddr();
    @string Name();
}

partial struct mem {
    internal @string a;
}

internal static @string LocalAddr⁔(/*this*/ ref mem m) { return "mem:"u8 + m.a; }
internal static @string Name⁔(/*this*/ ref mem m) { return "name:"u8 + m.a; }

public static Addrer NewAddrer(@string a) { return new memжAddrer(Ꮡ(new mem(a))); }

} // end shapes_package
