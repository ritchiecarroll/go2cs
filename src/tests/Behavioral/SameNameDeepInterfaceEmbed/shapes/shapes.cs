namespace go.SameNameDeepInterfaceEmbed;

partial class shapes_package {

partial interface PacketConn {
    @string LocalAddr();
    (nint, @string, error) ReadFrom(slice<byte> b);
    error Close();
}

partial interface Conn {
    @string LocalAddr();
    @string RemoteAddr();
    error Close();
}

partial struct memPacketConn {
    internal @string addr;
    internal bool closed;
}

internal static @string LocalAddr⁔(/*this*/ ref memPacketConn c) { return "udp:"u8 + c.addr; }

internal static (nint, @string, error) ReadFrom⁔(/*this*/ ref memPacketConn c, slice<byte> b) {
    return (copy(b, "payload"u8), "peer:" + c.addr, default);
}

internal static error Close⁔(/*this*/ ref memPacketConn c) {
    c.closed = true;
    return default;
}

public static PacketConn NewPacketConn(@string addr) { return new memPacketConnжPacketConn(Ꮡ(new memPacketConn(addr: addr))); }

partial struct memConn {
    internal @string local, remote;
}

internal static @string LocalAddr⁔(/*this*/ memConn c) { return "tcp:"u8 + c.local; }
internal static @string RemoteAddr⁔(/*this*/ memConn c) { return "tcp:"u8 + c.remote; }
internal static error Close⁔(/*this*/ memConn c) { return default; }

public static Conn NewConn(@string local, @string remote) { return new memConn(local, remote); }

} // end shapes_package
