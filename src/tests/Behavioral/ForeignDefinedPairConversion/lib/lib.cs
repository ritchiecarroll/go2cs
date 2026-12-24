namespace go.ForeignDefinedPairConversion;

using third = go.ForeignDefinedPairConversion.third_package;
using go.ForeignDefinedPairConversion;

partial class lib_package {

partial struct Key {
    public nint Code;
    public @string Text;
}

internal static @string String⁔(/*this*/ Key k) { return "key "u8 + k.Text; }

partial struct Press /*Key*/;

internal static @string String⁔(/*this*/ Press p) { return "press "u8 + p.Text; }

partial struct Release /*Key*/;

internal static @string String⁔(/*this*/ Release r) { return "release "u8 + r.Text; }

partial struct Long /*Release*/;

internal static @string String⁔(/*this*/ Long l) { return "long "u8 + l.Text; }

partial struct A /*global::go.ForeignDefinedPairConversion.third_package.Base*/;

partial struct B /*global::go.ForeignDefinedPairConversion.third_package.Base*/;

internal static nint First⁔(/*this*/ B b) {
    b = b.ΔClone();

    return b.Cells[0];
}

internal static @string Note⁔(/*this*/ B b) {
    b = b.ΔClone();

    return ((third.Base)b).Note();
}

internal static nint calls;

public static Press Next() {
    calls++;
    return new Press(new Key(Code: calls, Text: "next"));
}

} // end lib_package
