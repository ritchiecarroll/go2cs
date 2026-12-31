namespace go.BoundPastHiddenEmbed.flushed;

using ꓸꓸꓸnint = variadic<nint>;

partial class lib_package {

partial interface flusher {
    (nint, error) Flush(params ꓸꓸꓸnint nʗp);
    nint Size();
}
partial struct impl {
    internal nint n;
}

internal static (nint, error) Flush⁔(/*this*/ ref impl i, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.sslice();

    i.n += len(n);
    return (i.n, default);
}

internal static nint Size⁔(/*this*/ ref impl i) { return i.n; }

partial struct mid {
    /*embed*/ internal flusher flusher;
}
partial struct Flush {
    /*embed*/ internal mid mid;
}

// Go method set entry for the promoted 'mid.Flush()'
internal static (nint, error) Flush⁔(/*this*/ Flush recvᴛ, params ꓸꓸꓸnint nʗp) => recvᴛ.mid.Flush(nʗp);
partial struct Size {
    /*embed*/ internal ж<mid> mid;
}

// Go method set entry for the promoted 'mid.Value.Size()'
internal static nint Size⁔(/*this*/ Size recvᴛ) => recvᴛ.mid.Value.Size();

public static Flush NewFlush() { return new Flush(new mid(new implжflusher(Ꮡ(new impl(1))))); }
public static ж<Size> NewSize() { return Ꮡ(new Size(Ꮡ(new mid(new implжflusher(Ꮡ(new impl(5))))))); }

partial interface getter<T> {
    T Get();
}
partial struct val<T> {
    internal T v;
}

internal static T Get⁔<T>(/*this*/ val<T> v) { return v.v.ΔCopy(); }

partial struct Get<T> {
    /*embed*/ internal getter<T> getter;
}

// Go method set entry for the promoted 'getter.Get()' - provided ONLY by the embedded
// interface field in *Get's method set; see the pointer-only satisfaction record.
internal static T Get⁔<T>(/*this*/ Get<T> recvᴛ) => recvᴛ.getter.Get();

public static Get<T> NewGet<T>(T v) { return new Get<T>(new val<T>(v.ΔCopy())); }

partial struct Two {
    /*embed*/ internal flusher flusher;
    internal nint n;
}

internal static nint Size⁔(/*this*/ Two t) { return -t.n; }

partial interface closer {
    @string Close();
}
partial struct cl /*@string*/;

internal static @string Close⁔(/*this*/ cl c) { return "closed "u8 + ((@string)c); }

partial struct Close {
    /*embed*/ internal closer closer;
    public @string Tag;
}

// Go method set entry for the promoted 'closer.Close()'
internal static @string Close⁔(/*this*/ Close recvᴛ) => recvᴛ.closer.Close();

public static ж<Close> NewClose(@string s) { return Ꮡ(new Close((cl)s, "t")); }
internal static partial @string Twice⁔(/*this*/ ref Close c) { return c.closer.Close() + c.closer.Close(); }
public partial interface Use_c /*dyn*/ {
    @string Close();
}

public static partial @string Use(Use_c c) { return c.Close(); }

} // end lib_package
