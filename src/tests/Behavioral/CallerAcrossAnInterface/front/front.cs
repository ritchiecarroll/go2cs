namespace go.CallerAcrossAnInterface;

partial class front_package {

partial interface Sink {
    @string Info(@string msg);
}

public static partial @string Plain(Sink s, @string msg) {
    @string r = s.Info(msg);
    return r;
}

public static partial @string Loop(slice<Sink> sinks, @string msg) {
    @string r = "";
    foreach (var (_, s) in range(sinks)) {
        r = s.Info(msg);
    }
    return r;
}

public static partial @string Switch(Sink s, nint level, @string msg) {
    switch (level) {
    case 0: {
        return s.Info(msg);
    }}

    return "";
}

public static partial @string /*r*/ Deferred(Sink s, @string msg) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Deferred.func1")] () => {
        r += ""u8;
    }, ref ᒐ);
    r = s.Info(msg);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

public static partial void Each(nint n, Action<nint> f) {
    for (nint i = 0; i < n; i++) {
        f(i);
    }
}

public static partial @string Expression(Sink s, @string msg) {
    @string r = ((Func<Sink, @string, @string>)([GoWrapper("Sink.Info")] (p0, p1) => builtin.wrapperRecv(p0).Info(p1)))(s, msg);
    return r;
}

partial struct Wrap {
    /*embed*/ public Sink Sink;
}

public static partial @string Embedded(Wrap w, @string msg) {
    @string r = w.Sink.Info(msg);
    return r;
}

} // end front_package
