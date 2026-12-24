namespace go.StructTypeParamConversion;

using time = time_package;

partial class stclib_package {

partial struct PlainDate /*global::go.time_package.Time*/;

partial struct Seconds /*global::go.time_package.Time*/;

internal static (slice<byte>, error) MarshalText⁔(/*this*/ PlainDate p) {
    return (slice<byte>(((time.Time)p).Format("2006-01-02")), default);
}

internal static (slice<byte>, error) MarshalText⁔(/*this*/ Seconds s) { return (slice<byte>(((time.Time)s).Format("05")), default); }

internal static error UnmarshalText⁔(/*this*/ ref PlainDate p, slice<byte> b) {
    var (t, err) = time.Parse("2006-01-02", (@string)b);
    p = (PlainDate)t;

    return err;
}

internal static error UnmarshalText⁔(/*this*/ ref Seconds s, slice<byte> b) {
    var (t, err) = time.Parse("05", (@string)b);
    s = (Seconds)t;

    return err;
}

partial struct Pt {
    public nint X, Y;
}

partial struct Grid {
    public array<nint> Cells = new(3);
    public Pt In;
    public @string Name;
}

} // end stclib_package
