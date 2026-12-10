namespace go.ValueAdapterNameCollision;

partial class clock_package {

partial interface Clock {
    nint Now();
}

partial struct Real {
    public nint Base;
}

internal static nint Now⁔(/*this*/ Real r) { return r.Base + 1; }

internal static nint Sleep⁔(/*this*/ Real r, nint d) { return r.Base + d; }

partial interface WithSleep :
    Clock
{
    nint Sleep(nint d);
}

internal static WithSleep _ᴛ1ʗ = ((WithSleep)new Real());

} // end clock_package
