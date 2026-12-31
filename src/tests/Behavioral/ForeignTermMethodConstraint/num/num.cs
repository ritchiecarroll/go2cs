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

partial struct Week {
    public nint Days, Weeks;
}

internal static @string Text⁔(/*this*/ Week w) { return "week "u8 + strconv.Itoa(w.Weeks) + "+"u8 + strconv.Itoa(w.Days); }
internal static Week Next⁔(/*this*/ Week w, nint n) { return new Week(w.Days, w.Weeks + n); }
internal static Day Next⁔(/*this*/ Day d, nint n) { return d + ((Day)(int32)n); }

partial interface Steps<ΔT> {
    //  Type constraints: Day | Week
    // Derived operators: none
}

partial interface Stepper<T> 
    /* where T : Steps = Day | Week (not a C# clause) */{
    T Next(nint _);
    @string Text();
}

} // end num_package
