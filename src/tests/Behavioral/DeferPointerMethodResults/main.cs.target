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

internal static void Twice(this ж<acc> Ꮡa, nint x) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Value.Add, x, ref ᒐ);
    a.n += x;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct holder {
    internal bytes.Buffer buf;
    internal acc a;
}

internal static void paramStd(ж<bytes.Buffer> Ꮡout) { GoFrame ᒐ = default; try {
    ref var @out = ref Ꮡout.DerefOrNull();

    @out.Write([(byte)'[']);
    defer(Ꮡout.Value.Write, slice<byte>([(byte)']']), ref ᒐ);
    @out.WriteString("param");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void paramTwo(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Value.Add, (nint)10, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void paramOne(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Value.One, (nint)100, ref ᒐ);
    a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void fieldStd(ж<holder> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    defer(Ꮡh.Value.buf.Write, slice<byte>([(byte)')']), ref ᒐ);
    h.buf.WriteString("(field");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void fieldLocal(ж<holder> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    defer(Ꮡh.Value.a.Add, (nint)1000, ref ᒐ);
    h.a.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint escapingLocal() {
    ref var a = ref heap(new acc(), out var Ꮡa);
    var p = Ꮡa;
    func([GoFunc("escapingLocal.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡa.Value.Add, (nint)5, ref ᒐ);
        Ꮡa.Value.n++;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return p.n;
}

internal static ж<acc> rebound(ж<acc> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    var first = Ꮡa;
    defer(Ꮡa.Value.Add, (nint)7, ref ᒐ);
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
    var doneʗ1 = done;
    goǃ([GoFunc("goControl.func1")] () => {
        a.Value.Add(2);
        doneʗ1.ᐸꟷ(true);
    });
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
}

} // end main_package
