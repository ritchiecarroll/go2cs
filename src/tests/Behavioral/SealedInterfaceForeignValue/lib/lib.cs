namespace go.SealedInterfaceForeignValue;

using strings = strings_package;
using ꓸꓸꓸOption = variadic<lib_package.Option>;
using ꓸꓸꓸoption = variadic<lib_package.option>;

partial class lib_package {

partial struct Settings {
    public @string Name;
    public nint Calls;
}

public partial interface option {
    void apply(ж<Settings> s);
}

public delegate void OptionFunc(ж<Settings> _);

internal static partial void apply⁔(/*this*/ OptionFunc f, ж<Settings> s) { f(s); }

partial struct WithName {
    public @string Name;
}

internal static void apply⁔(/*this*/ WithName w, ж<Settings> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.Name = w.Name;
}

public static partial Settings New(params ꓸꓸꓸoption optionsʗp) {
    var options = optionsʗp.sslice();

    ref var settings = ref heap<Settings>(new Settings(Name: "none"), out var Ꮡsettings);

    foreach (var (_, o) in range(options)) {
        o.apply(Ꮡsettings);
        settings.Calls++;
    }

    return settings;
}

partial interface Option {
    void apply(ж<Settings> s);
}

public static partial Settings NewExported(params ꓸꓸꓸOption optionsʗp) {
    var options = optionsʗp.sslice();

    ref var settings = ref heap<Settings>(new Settings(Name: "none"), out var Ꮡsettings);

    foreach (var (_, o) in range(options)) {
        o.apply(Ꮡsettings);
    }

    return settings;
}

public partial interface describer {
    (@string, error) describe(nint indent);
}

public static partial @string Describe(describer d) {
    var (text, err) = d.describe(2);

    if (err != nil) {
        return "error: "u8 + err.Error();
    }

    return text;
}

partial interface Describer {
    (@string, error) describe(nint indent);
}

public static partial @string DescribeExported(Describer d) {
    var (text, _) = d.describe(1);
    return text;
}

partial struct Named {
    public @string Name;
}

internal static (@string, error) describe⁔(/*this*/ Named n, nint indent) {
    return (strings.Repeat(" ", indent) + "named " + n.Name, default);
}

partial struct Counter {
    public nint Count;
}

internal static (@string, error) describe⁔(/*this*/ ref Counter c, nint indent) {
    c.Count += indent;
    return ("counter " + strings.Repeat("+", c.Count), default);
}

partial struct Wrapped {
    /*embed*/ public Named Named;
}
partial struct Twice {
    /*embed*/ public Wrapped Wrapped;
}

partial struct secret {
    internal @string word;
}

internal static (@string, error) describe⁔(/*this*/ secret s, nint _) { return ("secret " + s.word, default); }

public partial struct hits {
    internal nint count;
}

internal static (@string, error) describe⁔(/*this*/ ref hits h, nint indent) {
    h.count += indent;
    return (strings.Repeat("h", h.count), default);
}

partial struct Holder {
    /*embed*/ internal secret secret;
}
partial struct Hits {
    /*embed*/ internal hits hits;
}
partial struct SharedHits {
    /*embed*/ internal ж<hits> hits;
}
partial struct DeepHolder {
    /*embed*/ public Holder Holder;
}

partial struct Renamed /*Holder*/;

// Go method set entry for 'Renamed.describe()', which Holder promotes from an embedded field; Renamed is defined over it.
internal static (@string, error) describe⁔(/*this*/ Renamed recvᴛ, nint arg1ᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Renamed, Holder>(ref recvᴛ).secret.describe(arg1ᴛ);

public static Holder NewHolder(@string word) { return new Holder(new secret(word)); }
public static SharedHits NewSharedHits(nint n) { return new SharedHits(Ꮡ(new hits(n))); }
public static ж<hits> NewHidden(nint n) { return Ꮡ(new hits(n)); }

partial struct Path /*[]@string*/;

internal static (@string, error) describe⁔(/*this*/ Path p, nint _) { return (strings.Join(p, "/"), default); }

partial struct Box<T> {
    public T Value;
}

internal static (@string, error) describe⁔<T>(/*this*/ Box<T> b, nint _) { return ("box", default); }

partial struct BoxHolder<T> {
    /*embed*/ public Box<T> Box;
}

public static partial @string Own(Named n) { return Describe(n); }

public static @string Asks(any value) {
    var (d, ok) = value._<describer>(ᐧ); if (ok) {
        return "yes,"u8 + Describe(d);
    }

    return "no";
}

} // end lib_package
