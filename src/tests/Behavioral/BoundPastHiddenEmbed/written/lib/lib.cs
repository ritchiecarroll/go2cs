namespace go.BoundPastHiddenEmbed.written;

partial class lib_package {

partial interface writer {
    @string Write(@string s);
}
partial struct impl {
    internal nint n;
}

internal static @string Write⁔(/*this*/ ref impl i, @string s) {
    i.n++;
    return s + ((@string)(rune)('0' + i.n));
}

partial struct Write {
    /*embed*/ internal writer writer;
}

// Go method set entry for the promoted 'writer.Write()'
internal static @string Write⁔(/*this*/ Write recvᴛ, @string s) => recvᴛ.writer.Write(s);

public static Write New() { return new Write(new implжwriter(Ꮡ(new impl()))); }

partial struct reader {
    internal nint n;
}

internal static nint Read⁔(/*this*/ ref reader r) {
    r.n++;
    return r.n;
}

internal static nint Peek⁔(/*this*/ reader r) { return r.n; }

partial struct Read {
    /*embed*/ internal reader reader;
}
partial struct Peek {
    /*embed*/ internal ж<reader> reader;
}

public static Peek NewPeek() { return new Peek(Ꮡ(new reader(4))); }

} // end lib_package
