namespace go;

using fmt = fmt_package;
using clock = ValueAdapterNameCollision.clock_package;
using ValueAdapterNameCollision;

partial class main_package {

partial interface Clock :
    clock.Clock
{
    nint Sleep(nint _);
}

internal static partial nint viaForeign(clock.Clock c) {
    return c.Now();
}

internal static partial @string viaLocal(Clock c) {
    return fmt.Sprintf("%d|%d"u8, c.Now(), c.Sleep(5));
}

internal static partial void main() {
    var r = new clock.Real(Base: 10);
    fmt.Println(viaLocal(new clock_RealᴠClock(r)));
    fmt.Println(viaForeign(new clock_Realᴠclock_Clock(r)));

    Clock local = new clock_RealᴠClock(new clock.Real(Base: 20));
    clock.Clock foreign = new clock_Realᴠclock_Clock(new clock.Real(Base: 30));
    fmt.Println(local.Now(), local.Sleep(2), foreign.Now());

    fmt.Println(viaForeign(local));
}

} // end main_package
