namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ask = SealedInterfaceBesideOwnMethod.ask_package;
using emb = SealedInterfaceBesideOwnMethod.emb_package;
using trace = SealedInterfaceBesideOwnMethod.trace_package;
using SealedInterfaceBesideOwnMethod;

partial class main_package {

partial struct Wrap {
    /*embed*/ public SealedInterfaceBesideOwnMethod.trace_package.Span Span;
}

partial struct Over {
    /*embed*/ public Wrap Wrap;
}

internal static nint span(this Over _) { return 1; }
public static nint Count(this Over _) { return 7; }

partial struct OverPointer {
    /*embed*/ public Wrap Wrap;
}

internal static nint span(this ref OverPointer _) { return 2; }
public static nint Count(this ref OverPointer _) { return 8; }

partial struct Same {
    /*embed*/ public Wrap Wrap;
}

internal static @string span(this Same _) { return "main's"; }

partial struct Field {
    /*embed*/ public Wrap Wrap;
    internal nint span;
}

partial struct Direct {
    /*embed*/ public SealedInterfaceBesideOwnMethod.trace_package.Span Span;
}

internal static @string span(this Direct _) { return "main's"; }

partial struct Span {
    /*embed*/ public SealedInterfaceBesideOwnMethod.trace_package.Span ΔSpan;
}

partial struct OverSpan {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of OverSpan; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverSpan recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.Name()' - selected through an interface embedded
// below a struct embed of OverSpan; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this OverSpan recvᴛ) => recvᴛ.Span.Name();

internal static void span(this OverSpan _) { }

partial struct OverSpanPointer {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of OverSpanPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverSpanPointer recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.Name()' - selected through an interface embedded
// below a struct embed of OverSpanPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this OverSpanPointer recvᴛ) => recvᴛ.Span.Name();

internal static void span(this ref OverSpanPointer _) { }

partial struct own {
}

internal static @string span(this own _) { return "main's"; }

partial struct Two {
    /*embed*/ public Wrap Wrap;
    /*embed*/ internal own own;
}

partial struct Has {
    /*embed*/ public SealedInterfaceBesideOwnMethod.emb_package.Base Base;
}

public static @string Name(this Has _) { return "has"; }
public static void End(this Has _) { }
public static nint Count(this ref Has _) { return 9; }

partial struct Generic<T> {
    /*embed*/ public Wrap Wrap;
    internal T value;
}

internal static T span<T>(this Generic<T> _) {
    T zero = builtin.GoZero<T>();
    return zero;
}

internal static partial void @is(@string name, any v) {
    var (s, ok) = v._<trace.Span>(ᐧ);
    fmt.Print(name, ": ", ok);

    if (ok) {
        fmt.Print(" ", s.Name(), " ", emb.Call(s));
    }

    fmt.Print(", ", emb.CallAny(v));

    var (count, isCounter) = ask.Count(v);
    fmt.Print(", ", count, " ", isCounter, " ", ask.IsOther(v), " ", ask.CallCounter(v));
    fmt.Print(", ", reflect.TypeOf(v).Implements(reflect.TypeFor<trace.Span>()));

    switch (v.type()) {
    case {} Δt when Δt._<trace.Span>(out var t): {
        fmt.Println(", case", t.Name());
        break;
    }
    default: {
        var t = v;
        fmt.Println(", default");
        break;
    }}
}

internal static void main() {
    ref var w = ref heap<Wrap>(new Wrap(trace.New("in")), out var Ꮡw);
    @is("Wrap", w);
    @is("*Wrap", Ꮡw);
    @is("Over", new Over(w));
    @is("*Over", Ꮡ(new Over(w)));
    @is("OverPointer", new OverPointer(w));
    @is("*OverPointer", Ꮡ(new OverPointer(w)));
    @is("Same", new Same(w));
    @is("*Same", Ꮡ(new Same(w)));
    @is("Field", new Field(Wrap: w));
    @is("*Field", Ꮡ(new Field(Wrap: w)));
    @is("Direct", new Direct(w.Span));
    @is("*Direct", Ꮡ(new Direct(w.Span)));
    @is("OverSpan", new OverSpan(new Span(w.Span)));
    @is("*OverSpan", Ꮡ(new OverSpan(new Span(w.Span))));
    @is("OverSpanPointer", new OverSpanPointer(new Span(w.Span)));
    @is("*OverSpanPointer", Ꮡ(new OverSpanPointer(new Span(w.Span))));
    @is("Two", new Two(Wrap: w));
    @is("*Two", Ꮡ(new Two(Wrap: w)));
    @is("Has", new Has());
    @is("*Has", Ꮡ(new Has()));
    @is("Generic[int]", new Generic<nint>(Wrap: w));
    @is("*Generic[int]", Ꮡ(new Generic<nint>(Wrap: w)));

    fmt.Println(new Over().span(), (Ꮡ(new OverPointer())).span(), new Same().span(), new Direct().span(), new Two().span(), new Generic<@string>().span() == ""u8);
}

} // end main_package
