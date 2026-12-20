namespace go;

using fmt = fmt_package;
using clock = RootPackageNameLib.clock_package;
using RootPackageNameLib;

partial class main_package {

partial interface Nower {
    nint Now();
    nint Since(nint t);
}

partial interface Ticker {
    nint Tick();
}

partial struct @event {
    internal clock.Zone at;
    internal nint when;
}

internal static partial @string describe(Nower n) {
    return fmt.Sprintf("%d %d"u8, n.Now(), n.Since(2));
}

internal static partial void main() {
    var c = new clock.RealClock(Base: 42);

    Nower n = new clock_RealClockᴠNower(c);
    c.Base = 7;
    fmt.Println("value:", describe(n), c.Now());

    var t = Ꮡ(new clock.Ticker());
    Ticker tk = new clock_TickerжTicker(t);
    tk.Tick();
    fmt.Println("pointer:", tk.Tick(), t.Tick());

    var e = new @event(at: new clock.Zone(Name: "UTC", Offset: 0), when: 3);
    fmt.Println("zone:", e.at.Name, e.at.Offset, e.when);

    var (back, ok) = n._<clock.RealClock>(ᐧ);
    fmt.Println("back:", back.Base, ok);
}

} // end main_package
