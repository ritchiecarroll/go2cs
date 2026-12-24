namespace go.ForeignTwinNameConversion;

using fmt = fmt_package;

partial class uv_package {

partial struct Key {
    public @string Text;
    public rune Code;
}

internal static @string Keystroke⁔(/*this*/ Key k) { return fmt.Sprintf("uv %q %c"u8, k.Text, k.Code); }

partial struct Mouse {
    public nint X, Y;
}

internal static @string Where⁔(/*this*/ Mouse m) { return fmt.Sprint("uv.Mouse ", m.X, m.Y); }

partial struct Wheel /*Mouse*/;

internal static @string Where⁔(/*this*/ Wheel m) { return fmt.Sprint("uv.Wheel ", m.X, m.Y); }

partial struct Mod /*num:float64*/;

partial struct Pair<T> {
    public T A, B;
}

internal static @string Sum⁔<T>(/*this*/ Pair<T> p) {
    p = p.ΔClone();

    return fmt.Sprint("uv.Pair ", (p.A.ΔCopy()).OrTypedNilOf(), (p.B.ΔCopy()).OrTypedNilOf());
}

} // end uv_package
