namespace go.ForeignInterfaceFieldPromotion;

using strconv = strconv_package;

partial class lib_package {

partial interface decoder {
    @string Decode();
}
partial interface Decoder {
    @string Decode();
}
partial interface Writer {
    @string Write();
}

partial struct Hidden {
    /*embed*/ internal decoder decoder;
}
partial struct Outer {
    /*embed*/ public Hidden Hidden;
}
partial struct ToHidden {
    /*embed*/ public ж<Hidden> Hidden;
}

public static Hidden NewHidden(Decoder d) { return new Hidden(Decoderᴠdecoder.ᐧFrom(d)); }

partial struct Text {
    /*embed*/ internal stringer stringer;
}
public partial interface stringer {
    @string String();
}

public static Text NewText(stringer s) { return new Text(s); }

partial struct Near {
    /*embed*/ public Decoder Decoder;
}
partial struct Far {
    /*embed*/ public Near Near;
}

partial struct V {
    public nint N;
}

internal static @string Decode⁔(/*this*/ V v) { return "V's "u8 + strconv.Itoa(v.N); }

partial struct Counter {
    internal nint n;
}

internal static @string Write⁔(/*this*/ ref Counter c) {
    c.n++;
    return "written "u8 + strconv.Itoa(c.n);
}

partial struct ByPointer {
    /*embed*/ public ж<Counter> Counter;
}
partial struct ByPointer2 {
    /*embed*/ public ByPointer ByPointer;
}
partial struct ByValue {
    /*embed*/ public Counter Counter;
}

} // end lib_package
