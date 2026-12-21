namespace go;

using fmt = fmt_package;
using lib = ForeignUnexportedPtrEmbed.lib_package;
using ForeignUnexportedPtrEmbed;

partial class main_package {

partial interface Incer {
    void IncO();
}

partial interface Ner {
    void IncN();
    nint N();
}

internal static partial void main() {
    ref var o = ref heap<lib.Outer>(lib.New(), out var Ꮡo);
    o.IncB();
    o.IncO();
    o.IncO();

    var p = Ꮡo;
    p.IncO();
    fmt.Println(o.B(), o.O());

    var c = o;
    Incer i = new lib_OuterᴠIncer(c);
    i.IncO();
    fmt.Println(o.O(), c.O());

    var w = lib.NewWrap();
    w.Obj.Value.IncN();

    Ner n = new lib_WrapᴠNer(w);
    n.IncN();
    fmt.Println(w.Obj.Value.N(), n.N());
}

} // end main_package
