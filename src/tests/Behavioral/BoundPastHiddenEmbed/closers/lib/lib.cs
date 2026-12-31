namespace go.BoundPastHiddenEmbed.closers;

using fmt = fmt_package;

partial class lib_package {

partial interface closer {
    error Close();
    @string Say(@string s);
}
partial struct c {
    internal @string s;
}

internal static error Close⁔(/*this*/ c c) {
    fmt.Println("close", c.s);
    return default;
}

internal static @string Say⁔(/*this*/ c c, @string s) {
    fmt.Println("say", c.s, s);
    return c.s + s;
}

partial struct hold {
    /*embed*/ internal closer closer;
}
partial struct H {
    /*embed*/ internal hold hold;
}
partial struct PH {
    /*embed*/ internal ж<hold> hold;
}
partial struct D {
    /*embed*/ internal closer closer;
}

public static H NewH(@string s) { return new H(new hold(new c(s))); }
public static PH NewPH(@string s) { return new PH(Ꮡ(new hold(new c(s)))); }
public static ж<D> NewD(@string s) { return Ꮡ(new D(new c(s))); }
internal static void Set⁔(/*this*/ ref H h, @string s) { h.hold.closer = new c(s); }
internal static void Set⁔(/*this*/ PH h, @string s) { h.hold.closer = new c(s); }
internal static void Set⁔(/*this*/ ref D h, @string s) { h.closer = new c(s); }

partial struct Say {
    /*embed*/ internal closer closer;
}

// Go method set entry for the promoted 'closer.Say()'
internal static @string Say⁔(/*this*/ Say recvᴛ, @string s) => recvᴛ.closer.Say(s);

public static ж<Say> NewSay(@string s) { return Ꮡ(new Say(new c(s))); }
internal static void Set⁔(/*this*/ ref Say h, @string s) { h.closer = new c(s); }

} // end lib_package
