namespace go;

using fmt = fmt_package;
using Δio = io_package;
using innerlib = ForeignNamedPointerFieldIface.innerlib_package;
using plib = ForeignNamedPointerFieldIface.plib_package;
using ForeignNamedPointerFieldIface;

partial class main_package {

partial struct L1 {
    public ж<innerlib.Writer> Writer;
    /*embed*/ public ForeignNamedPointerFieldIface.innerlib_package.WI WI;
}

partial struct L2 {
    public ж<innerlib.Writer> Writer;
    /*embed*/ public ж<ForeignNamedPointerFieldIface.innerlib_package.Inner> Inner;
}

partial struct L3 {
    public ж<innerlib.Writer> Writer;
    /*embed*/ public ForeignNamedPointerFieldIface.innerlib_package.Inner Inner;
}

internal static partial void write(Δio.Writer w, @string s) { w.Write(slice<byte>(s)); }

internal static void main() {
    var (p1, in1) = plib.NewP1();
    write(new plib_P1жWriter(p1), "abc");
    fmt.Println("P1 inner", in1.N(), "named", p1.Writer.N());

    var p2 = plib.NewP2();
    write(new plib_P2жWriter(p2), "abcd");
    fmt.Println("P2 inner", p2.Inner.N(), "named", p2.Writer.N());

    var p3 = plib.NewP3();
    write(new plib_P3жWriter(p3), "abcde");
    fmt.Println("P3 inner", p3.ᏑInner.N(), "named", p3.Writer.N());

    var p4 = plib.NewP4();
    write(new plib_P4жWriter(p4), "ab");
    var (i, k) = p4.Counts();
    fmt.Println("P4 inner", i, "named", k);

    var lin = @new<innerlib.Inner>();
    var l1 = Ꮡ(new L1(Writer: @new<innerlib.Writer>(), WI: new innerlib.InnerжWI(lin)));
    write(new L1жWriter(l1), "abc");
    fmt.Println("L1 inner", lin.N(), "named", l1.Writer.N());

    var l2 = Ꮡ(new L2(Writer: @new<innerlib.Writer>(), Inner: @new<innerlib.Inner>()));
    write(new L2жWriter(l2), "abcd");
    fmt.Println("L2 inner", l2.Inner.N(), "named", l2.Writer.N());

    var l3 = Ꮡ(new L3(Writer: @new<innerlib.Writer>()));
    write(new L3жWriter(l3), "abcde");
    fmt.Println("L3 inner", l3.ᏑInner.N(), "named", l3.Writer.N());
}

} // end main_package
