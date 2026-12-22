namespace go;

using fmt = fmt_package;
using lib = SameNameDeepInterfaceEmbed.lib_package;
using shapes = SameNameDeepInterfaceEmbed.shapes_package;
using SameNameDeepInterfaceEmbed;

partial class main_package {

internal static partial void main() {
    var p = lib.NewPacketConn(shapes.NewPacketConn("127.0.0.1:1"));
    var buf = new slice<byte>(16);
    var (n, from, err) = p.ReadFrom(buf);
    fmt.Println("deep:", p.LocalAddr(), p.Network(), p.TTL(), n, (@string)(buf.slice(0, n)), from, err);
    fmt.Println("deep close:", p.Close());

    lib.PacketConn v = p.Value;
    fmt.Println("deep value:", v.LocalAddr());

    var c = lib.NewConn(shapes.NewConn("127.0.0.1:2", "127.0.0.1:3"));
    shapes.Conn ci = new lib_ConnжConn(c);
    fmt.Println("dual:", (~c).ΔConn.LocalAddr(), ci.RemoteAddr(), c.Value.Extra.Value.Tag(), ci.Close());

    var w = lib.NewWrapper(shapes.NewPacketConn("127.0.0.1:4"));
    shapes.PacketConn wi = new lib_WrapperжPacketConn(w);
    var wv = w.Value;
    fmt.Println("control:", wv.LocalAddr(), wi.LocalAddr());
}

} // end main_package
