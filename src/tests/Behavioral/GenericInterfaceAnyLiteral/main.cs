namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface TypedLimiter<T> {
    nint When(T item);
    void Forget(T item);
}

partial interface Limiter :
    TypedLimiter<any>
{
}

partial struct counter {
    internal slice<@string> seen;
}

internal static nint When(this ref counter c, any item) {
    var (s, ok) = item._<@string>(ᐧ);
    var evalᴛ1 = fmt.Sprintf("%T:%v"u8, item, item);
    c.seen = append(c.seen, evalᴛ1);
    if (ok) {
        return len(s);
    }
    return -1;
}

internal static void Forget(this ref counter c, any item) {
    var evalᴛ1 = fmt.Sprintf("forget %T:%v"u8, item, item);
    c.seen = append(c.seen, evalᴛ1);
}

partial interface Plain {
    nint When(any item);
}

partial struct Box<T> {
    internal slice<any> notes;
}

public static void Set<T>(this ref Box<T> b, any v) { b.notes = append(b.notes, v); }

public static @string Put<T>(T t, any label) {
    t = t.ΔCopy();

    return fmt.Sprintf("%v=%T:%v"u8, (t).OrTypedNilOf(), label, label);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object xyzˢ = (@string)"xyz"u8;
private static readonly object abcˢ = (@string)"abc"u8;
private static readonly object embeddedˢ = (@string)"embedded"u8;
private static readonly object goneˢ = (@string)"gone"u8;
private static readonly object boxedˢ = (@string)"boxed"u8;

internal static partial void main() {
    var c = Ꮡ(new counter());

    TypedLimiter<any> l = new counterжTypedLimiter(c);
    fmt.Println(l.When(xyzˢ));
    l.Forget(abcˢ);

    Limiter e = new counterжLimiter(c);
    fmt.Println(e.When(embeddedˢ));
    e.Forget(goneˢ);

    Plain p = new counterжPlain(c);
    fmt.Println(p.When("plain"));

    var b = Ꮡ(new Box<nint>());
    b.Set(boxedˢ);
    fmt.Printf("%T:%v\n"u8, b.notes[0], b.notes[0]);

    fmt.Println(Put<nint>(1, (@string)"w"));

    foreach (var (_, s) in range(c.seen)) {
        fmt.Println(s);
    }
}

} // end main_package
