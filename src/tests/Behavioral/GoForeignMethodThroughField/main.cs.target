namespace go;

using fmt = fmt_package;
using pumplib = GoForeignMethodThroughField.pumplib_package;
using GoForeignMethodThroughField;

partial class main_package {

partial struct station {
    internal pumplib.Pump p;
}

partial struct line {
    /*embed*/ public GoForeignMethodThroughField.pumplib_package.Pump Pump;
}

partial struct deep_i /*dyn*/ {
    internal pumplib.Pump p;
}

partial struct deep {
    internal pumplib.Outer o;
    internal array<pumplib.Pump> a = new(3);
    internal deep_i i;
    internal pumplib.Box<@string> b;
}

internal static readonly ж<station> Ꮡglobal = new StaticBox<station>(default(station));
internal static ref station global => ref ((StaticBox<station>)Ꮡglobal).ValueSlot;

internal static partial void run(this ж<station> Ꮡs) { goǃ(Ꮡs.Ꮡp.Stop); }

partial struct own {
    internal nint n;
}

internal static bool Stop(this ref own o) {
    o.n++;
    return true;
}

internal static bool StopN(this ref own o, nint n) {
    o.n += n;
    return true;
}

internal static void HaltN(this ref own o, nint n) { o.n -= n; }

internal static partial void main() {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    [GoFunc("main.func1")] void show(@string what) {
        fmt.Println(what, ᐸꟷ(cʗ1));
    }
    var cʗ2 = c;
    [GoFunc("main.func2")] pumplib.Pump pump(nint n) => new pumplib.Pump(N: n, Done: cʗ2);

    var s = Ꮡ(new station(pump(0)));
    s.run();
    show("receiver");
    var sʗ1 = s;
    goǃ(sʗ1.Ꮡp.Stop);
    show("field");
    var sʗ2 = s;
    goǃ(sʗ2.Ꮡp.StopN, (nint)5);
    show("argument");
    var sʗ3 = s;
    goǃ(ᴛ0 => ᴛ0.Halt(), sʗ3.Ꮡp);
    show("result");
    var sʗ4 = s;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.HaltN(ᴛ1), sʗ4.Ꮡp, 2);
    show("argument and result");
    goǃ(((Action<ж<pumplib.Pump>>)(global::go.GoForeignMethodThroughField.pumplibᴛPump.Stop)), s.Ꮡp);
    show("method expression");
    var p = s.Ꮡp;
    var pʗ1 = p;
    goǃ(pʗ1.StopN, (nint)3);
    show("pointer to the field");

    ref var l = ref heap<line>(new line(pump(10)), out var Ꮡl);
    goǃ(Ꮡl.of(line.ᏑPump).Stop);
    show("embedded");
    goǃ(Ꮡl.ᏑPump.StopN, (nint)7);
    show("embedded by name");

    var d = Ꮡ(new deep(o: new pumplib.Outer(In: pump(20)), b: new pumplib.Box<@string>(Done: new channel<@string>(0))));
    (d.a[1], d.i.p, global.p) = (pump(30), pump(40), pump(50));
    var dʗ1 = d;
    goǃ(dʗ1.Ꮡo.ᏑIn.Stop);
    show("field of a field");
    var dʗ2 = d;
    goǃ(dʗ2.at(deep.Ꮡa, 1).StopN, (nint)2);
    show("array element");
    var dʗ3 = d;
    goǃ(dʗ3.Ꮡi.of(deep_i.Ꮡp).Stop);
    show("unnamed struct");
    goǃ(Ꮡglobal.Ꮡp.Stop);
    show("package variable");
    var dʗ4 = d;
    goǃ(dʗ4.Ꮡb.Put, (@string)"v");
    fmt.Println("generic", ᐸꟷ(d.b.Done));

    fmt.Println(s.p.N, l.N, d.o.In.N, d.a[1].N, d.i.p.N, global.p.N, d.b.V);

    var o = Ꮡ(new own());
    fmt.Println(o.Stop(), o.StopN(2), o.n);
    o.HaltN(1);
    fmt.Println(o.n);
}

} // end main_package
