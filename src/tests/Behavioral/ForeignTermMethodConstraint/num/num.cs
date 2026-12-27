namespace go.ForeignTermMethodConstraint;

using strconv = strconv_package;

partial class num_package {

partial struct Num {
    internal int64 hi, lo;
}

public static Num New(int64 v) { return new Num(0, v); }
internal static Num Add⁔(/*this*/ Num n, Num o) { return new Num(n.hi + o.hi, n.lo + o.lo); }
internal static bool Less⁔(/*this*/ Num n, Num o) { return n.lo < o.lo; }
internal static @string ΔToString⁔(/*this*/ Num n, int32 s) {
    return strconv.FormatInt(n.lo, 10) + "e-"u8 + strconv.Itoa((nint)s);
}

partial struct Day /*num:int32*/;

internal static @string Text⁔(/*this*/ Day d) { return "day "u8 + strconv.Itoa((nint)d); }

} // end num_package
