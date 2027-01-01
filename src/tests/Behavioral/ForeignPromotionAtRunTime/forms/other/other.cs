namespace go.ForeignPromotionAtRunTime.forms;

using fmt = fmt_package;

partial class other_package {

partial struct T {
    public nint N;
}

internal static @string m⁔(/*this*/ T t) { return fmt.Sprint("other.T.m ", t.N); }

partial interface hasM {
    @string m();
}

public static partial @string Name(any v) {
    var (x, ok) = v._<hasM>(ᐧ); if (ok) {
        return x.m();
    }
    return "no";
}

} // end other_package
