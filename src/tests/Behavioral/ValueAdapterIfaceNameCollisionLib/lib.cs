namespace go;

partial class ValueAdapterIfaceNameCollisionLib_package {

partial interface PassiveClock {
    nint Now();
    nint Since(nint ts);
}

partial interface Clock :
    PassiveClock
{
    void Sleep(nint d);
}

partial interface WithTicker :
    Clock
{
    nint Tick(nint d);
}

partial struct RealClock {
    public nint Base;
}

internal static nint Now⁔(/*this*/ RealClock c) { return c.Base; }
internal static nint Since⁔(/*this*/ RealClock c, nint ts) { return c.Base - ts; }
internal static void Sleep⁔(/*this*/ RealClock _, nint d) { }
internal static nint Tick⁔(/*this*/ RealClock _, nint d) { return d * 2; }

internal static nint Record⁔(/*this*/ RealClock c) { return c.Base + 1; }

internal static WithTicker _ᴛ1ʗ = ((WithTicker)new RealClock());

} // end ValueAdapterIfaceNameCollisionLib_package
