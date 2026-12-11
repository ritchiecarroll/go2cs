namespace go.ForeignNamedPointerFieldIface;

using innerlib = go.ForeignNamedPointerFieldIface.innerlib_package;
using go.ForeignNamedPointerFieldIface;

partial class plib_package {

partial struct P1 {
    public ж<innerlib.Writer> Writer;
    /*embed*/ public go.ForeignNamedPointerFieldIface.innerlib_package.WI WI;
}

partial struct P2 {
    public ж<innerlib.Writer> Writer;
    /*embed*/ public ж<go.ForeignNamedPointerFieldIface.innerlib_package.Inner> Inner;
}

partial struct P3 {
    public ж<innerlib.Writer> Writer;
    /*embed*/ public go.ForeignNamedPointerFieldIface.innerlib_package.Inner Inner;
}

partial struct P4 {
    public ж<innerlib.Writer> Writer;
    internal innerlib.Inner @in;
}

internal static (nint, error) Write⁔(/*this*/ ref P4 p, slice<byte> b) { return p.@in.Write(b); }

internal static (nint, nint) Counts⁔(/*this*/ ref P4 p) { return (p.@in.N(), p.Writer.N()); }

public static (ж<P1>, ж<innerlib.Inner>) NewP1() {
    var @in = @new<innerlib.Inner>();
    return (Ꮡ(new P1(Writer: @new<innerlib.Writer>(), WI: new innerlib.InnerжWI(@in))), @in);
}

public static ж<P2> NewP2() { return Ꮡ(new P2(Writer: @new<innerlib.Writer>(), Inner: @new<innerlib.Inner>())); }

public static ж<P3> NewP3() { return Ꮡ(new P3(Writer: @new<innerlib.Writer>())); }

public static ж<P4> NewP4() { return Ꮡ(new P4(Writer: @new<innerlib.Writer>())); }

} // end plib_package
