namespace go.RootPackageNameLib;

partial class clock_package {

partial struct RealClock {
    public nint Base;
}

internal static nint Now⁔(/*this*/ RealClock c) { return c.Base; }

internal static nint Since⁔(/*this*/ RealClock c, nint t) { return c.Base - t; }

partial struct Ticker {
    internal nint n;
}

internal static nint Tick⁔(/*this*/ ref Ticker t) {
    t.n++;
    return t.n;
}

partial struct Zone {
    public @string Name;
    public nint Offset;
}

} // end clock_package
