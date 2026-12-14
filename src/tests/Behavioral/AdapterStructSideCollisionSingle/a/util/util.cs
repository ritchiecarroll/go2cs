namespace go.AdapterStructSideCollisionSingle.a;

using fmt = fmt_package;

partial class util_package {

partial struct Kind /*num:uint8*/;

internal static @string Show⁔(/*this*/ Kind k) { return fmt.Sprintf("a:%d"u8, (uint8)k); }

partial struct Clock {
    public nint Ticks;
}

internal static @string Name⁔(/*this*/ ref Clock c) { return fmt.Sprintf("a clock %d"u8, c.Ticks); }

} // end util_package
