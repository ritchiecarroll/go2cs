namespace go;

using fmt = fmt_package;
using clk = ValueAdapterIfaceNameCollisionLib_package;
using @event = ValueAdapterIfaceNameCollision.event_package;
using ValueAdapterIfaceNameCollision;
using ValueAdapterIfaceNameCollisionLib = ValueAdapterIfaceNameCollisionLib_package;

partial class main_package {

partial interface Clock :
    clk.PassiveClock
{
    void Sleep(nint d);
}

internal static Clock _ᴛ1ʗ = new ValueAdapterIfaceNameCollisionLib_RealClockжClock(((ж<clk.RealClock>)nil));

partial interface Recorder {
    nint Record();
}

partial struct Backoff {
    public clk.Clock Clock;
}

internal static ж<Backoff> newBackoff(clk.Clock c) { return Ꮡ(new Backoff(Clock: c)); }

internal static partial void main() {
    var real = new clk.RealClock(Base: 42);

    Clock local = new ValueAdapterIfaceNameCollisionLib_RealClockᴠClock(real);
    var b = newBackoff(new ValueAdapterIfaceNameCollisionLib_RealClockᴠValueAdapterIfaceNameCollisionLib_Clock(real));
    clk.PassiveClock passive = new ValueAdapterIfaceNameCollisionLib_RealClockᴠPassiveClock(real);

    local.Sleep(1);
    b.Clock.Sleep(1);

    real.Base = 7;

    fmt.Println("local:", local.Now(), local.Since(40));
    fmt.Println("foreign:", b.Clock.Now(), b.Clock.Since(2));
    fmt.Println("passive:", passive.Now(), real.Now());

    var (_, localIsForeign) = local._<clk.Clock>(ᐧ);
    var (_, foreignIsLocal) = b.Clock._<Clock>(ᐧ);
    fmt.Println("cross-asserts:", localIsForeign, foreignIsLocal);

    var (back, ok) = local._<clk.RealClock>(ᐧ);
    fmt.Println("back:", back.Base, ok);

    Recorder mine = new ValueAdapterIfaceNameCollisionLib_RealClockᴠRecorder(real);
    @event.Recorder theirs = new ValueAdapterIfaceNameCollisionLib_RealClockᴠevent_Recorder(real);
    real.Base = 1;
    fmt.Println("recorders:", mine.Record(), theirs.Record(), @event.Twice(theirs));
}

} // end main_package
