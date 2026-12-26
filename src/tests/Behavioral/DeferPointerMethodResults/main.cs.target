namespace go;

using bytes = bytes_package;
using fmt = fmt_package;

partial class main_package {

partial struct acc {
    internal nint n;
}

internal static (nint, error) Add(this ref acc a, nint x) {
    a.n += x;
    return (a.n, default);
}

internal static nint One(this ref acc a, nint x) {
    a.n += x;
    return a.n;
}

internal static nint Peek(this acc a, nint x) {
    fmt.Println("peek", a.n, x);
    return a.n;
}

internal static (nint, error) Send(this ref acc a, nint x, channel<bool> done) {
    a.n += x;
    done.ᐸꟷ(true);
    return (a.n, default);
}

partial struct box<T> {
    internal slice<T> items;
}

internal static (nint, error) Put<T>(this ref box<T> b, T x) {
    b.items = append(b.items, x.ΔCopy());
    return (len(b.items), default);
}

internal static void Twice(this ж<acc> Ꮡa, nint x) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Add, x, ref ᒐ);
    a.n += x;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct holder {
    internal bytes.Buffer buf;
    internal acc a;
}

internal static void paramStd(ж<bytes.Buffer> Ꮡout) { GoFrame ᒐ = default; try {
    ref var @out = ref Ꮡout.DerefOrNull();

    @out.Write([(byte)'[']);
    defer(Ꮡout.Write, slice<byte>([(byte)']']), ref ᒐ);
    @out.WriteString("param");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void paramTwo(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Add, (nint)10, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void paramOne(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.One, (nint)100, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void fieldStd(ж<holder> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    defer(Ꮡh.Ꮡbuf.Write, slice<byte>([(byte)')']), ref ᒐ);
    h.buf.WriteString("(field");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void fieldLocal(ж<holder> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    defer(Ꮡh.Ꮡa.Add, (nint)1000, ref ᒐ);
    h.a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint escapingLocal() {
    ref var a = ref heap(new acc(), out var Ꮡa);
    var p = Ꮡa;
    func([GoFunc("escapingLocal.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡa.Add, (nint)5, ref ᒐ);
        Ꮡa.Value.n++;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return p.n;
}

internal static void valueLocal() { GoFrame ᒐ = default; try {
    ref var a = ref heap(new acc(), out var Ꮡa);
    defer([GoFunc("valueLocal.func1")] () => {
        fmt.Println("value local:", Ꮡa.Value.n);
    }, ref ᒐ);
    defer(Ꮡa.Add, (nint)5, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void parenthesized(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Add, (nint)11, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void generic(ж<box<nint>> Ꮡb) { GoFrame ᒐ = default; try {
    ref var b = ref Ꮡb.DerefOrNull();

    defer(Ꮡb.Put, (nint)3, ref ᒐ);
    b.items = append(b.items, (nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<acc> rebound(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    var first = Ꮡa;
    defer(Ꮡa.Add, (nint)7, ref ᒐ);
    Ꮡa = Ꮡ(new acc(n: 50)); a = ref Ꮡa.DerefOrNull();
    _ = Ꮡa;
    return first;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void valueControl(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer((ᴛ0, ᴛ1) => ᴛ0.Peek(ᴛ1), Ꮡa.Value, 3, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goControl(ж<acc> a, channel<bool> done) {
    goǃ(ᴛ1 => a.Value.Send(2, ᴛ1), done);
}

internal static void main() {
    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    paramStd(Ꮡb);
    fmt.Println("std param:", Ꮡb.String());

    var a = Ꮡ(new acc());
    paramTwo(a);
    fmt.Println("two results:", a.n);
    paramOne(a);
    fmt.Println("one result:", a.n);

    var h = Ꮡ(new holder());
    fieldStd(h);
    fieldLocal(h);
    fmt.Println("field:", h.Ꮡbuf.String(), h.a.n);

    fmt.Println("escaping local:", escapingLocal());
    valueLocal();

    var p = Ꮡ(new acc());
    parenthesized(p);
    fmt.Println("parenthesized:", p.n);

    var g = Ꮡ(new box<nint>());
    generic(g);
    fmt.Println("generic:", g.items);

    var r = Ꮡ(new acc(n: 1));
    var first = rebound(r);
    fmt.Println("rebound:", first.n, r.n);

    a.Twice(20);
    fmt.Println("own receiver:", a.n);

    valueControl(a);
    fmt.Println("value control:", a.n);

    var done = new channel<bool>(0);
    goControl(a, done);
    ᐸꟷ(done);
    fmt.Println("go control:", a.n);
    promoted();
}

} // end main_package
