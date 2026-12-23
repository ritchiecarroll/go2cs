namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = SameNameDeepGen.lib_package;
using shapes = SameNameDeepGen.shapes_package;
using SameNameDeepGen;

partial class main_package {

internal static partial void main() {
    var p = lib.NewPacketConn(shapes.NewPacketConn("127.0.0.1:1"));
    shapes.PacketConn pv = new lib_PacketConnᴠPacketConn(p.Value);
    shapes.PacketConn pp = new lib_PacketConnжPacketConn(p);
    fmt.Println("deep same-name:", pv.LocalAddr(), pp.Network(), p.ΔPacketConn.LocalAddr(), p.LocalAddr(), p.Network());
    fmt.Println("deep same-name methods:", reflect.TypeOf(p.OrTypedNil()).NumMethod(), reflect.TypeOf(p.Value).NumMethod());

    var w = lib.NewWrapper(shapes.NewAddrer("w"));
    shapes.Addrer wi = new lib_WrapperжAddrer(w);
    fmt.Println("deep:", w.LocalAddr(), w.Name(), lib.LocalOf(w), wi.Name());
    fmt.Println("deep methods:", reflect.TypeOf(w.OrTypedNil()).NumMethod(), reflect.TypeOf(w.Value).NumMethod());

    var d = lib.NewDual(shapes.NewAddrer("d"));
    shapes.Addrer dv = d.Value;
    shapes.Addrer dp = new lib_DualжAddrer(d);
    fmt.Println("dual:", d.LocalAddr(), d.Name(), dv.LocalAddr(), dp.Name(), lib.AsAddrer(d).Name());
    fmt.Println("dual methods:", reflect.TypeOf(d.OrTypedNil()).NumMethod(), reflect.TypeOf(d.Value).NumMethod());

    var s = Ꮡ(new lib.Shallow(Addrer: shapes.NewAddrer("s")));
    fmt.Println("shallow:", (~s).Addrer.LocalAddr(), (~s).Addrer.Name());
}

} // end main_package
