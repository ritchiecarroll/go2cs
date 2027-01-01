namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Handler {
    @string Serve();
}

partial struct canonical {
    internal Handler next;
    internal @string host;
}

internal static partial @string Serve(this canonical c) {
    if (c.next == nil) {
        return "canonical "u8 + c.host;
    }

    return "canonical "u8 + c.host + " -> "u8 + c.next.Serve();
}

partial struct wrap<T> {
    internal T v;
}

internal static @string Serve<T>(this wrap<T> w) {
    w = w.ΔClone();

    return fmt.Sprint("wrap ", (w.v.ΔCopy()).OrTypedNilOf());
}

partial struct code /*num:nint*/;

internal static @string Serve(this code c) { return fmt.Sprint("code ", (nint)c); }

partial struct ptrOnly {
    internal @string s;
}

internal static @string Serve(this ref ptrOnly p) { return "ptr "u8 + p.s; }

partial struct leaf /*@string*/;

internal static @string Serve(this leaf l) { return "leaf "u8 + ((@string)l); }

public static Func<Handler, Handler> Struct(@string host) {
    var fn = [GoFunc("Struct.func1")] Handler (Handler h) => new canonical(h, host);

    return fn;
}

public static Func<Handler, Handler> Generic<T>(T v) {
    v = v.ΔCopy();

    var fn = [GoFunc("Generic[...].func1")] Handler (Handler h) => new wrap<T>(v.ΔCopy());

    return fn;
}

public static Func<Handler, Handler> Named(nint n) {
    var fn = [GoFunc("Named.func1")] Handler (Handler h) => ((code)n);

    return fn;
}

public static partial @string Called() {
    [GoFunc("Called.func1")] Handler fn(@string host) => new canonical(default, host);
    return fn("called").Serve();
}

public static Func<Handler, Handler> Pointer(@string s) {
    var fn = [GoFunc("Pointer.func1")] Handler (Handler h) => new ptrOnlyжHandler(Ꮡ(new ptrOnly(s)));

    return fn;
}

public static Func<Handler, Handler> Same() {
    var fn = [GoFunc("Same.func1")] (Handler h) => h;

    return fn;
}

public static Func<Handler, Handler> VarForm(@string host) {
    Func<Handler, Handler> fn = [GoFunc("VarForm.func1")] (Handler h) => new canonical(h, host);
    return fn;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string nextˢ = "next"u8;
private static readonly @string endˢ = "end"u8;

internal static partial void main() {
    var middleware = slice<Func<Handler, Handler>>([Struct("example.org"), Generic<nint>(42), Generic((@string)"x"), Named(7), Pointer("p"), Same(), VarForm("var.example.org")]);

    foreach (var (_, m) in range(middleware)) {
        fmt.Println(m((leaf)(@string)nextˢ).Serve());
    }

    fmt.Println(Called());
    fmt.Println(Struct("outer")(Struct("inner")((leaf)(@string)endˢ)).Serve());
}

} // end main_package
