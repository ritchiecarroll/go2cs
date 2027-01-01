namespace go;

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using fs = io.fs_package;
using time = time_package;
using io;

partial class main_package {

partial interface lener {
    nint Len();
}

partial struct counted {
    internal nint n;
}

internal static nint Len(this ref counted c) { return c.n; }

partial struct boxed<T> {
    internal slice<T> held;
}

internal static nint Len<T>(this ref boxed<T> b) { return len(b.held); }

partial struct other {
}

internal static nint Len(this ref other _) { return -7; }

internal static (T, bool) find<T>(any v) {
    var (found, ok) = v._<T>(ᐧ);
    return (found.ΔCopy(), ok);
}

internal static partial (nint, bool) lenOf<T>(any v)
    where T : lener
{
    var (found, ok) = find<T>(v); if (ok) {
        return (found.Len(), true);
    }
    return (0, false);
}

internal static partial (nint n, @string text) must<T, TΔlener>(any v)
    where TΔlener : struct, lenerΔshape<T> { nint n = default; @string text = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("must[...].func1")] () => {
        var r = recover(); if (r != nil) {
            text = fmt.Sprint(r);
        }
    }, ref ᒐ);
    (n, text) = (TΔlener.Len(v._<T>()), "found");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, text); }

partial interface sized<T> {
    T Len();
}

partial interface seconds<T> {
    T Seconds();
}

internal static partial void generic(any v) {
    var (_, lenInt) = v._<sized<nint>>(ᐧ);
    var (_, lenText) = v._<sized<@string>>(ᐧ);
    var (s, secFloat) = v._<seconds<float64>>(ᐧ);
    var (_, secInt) = v._<seconds<nint>>(ᐧ);
    fmt.Println(lenInt, lenText, secFloat, secInt);

    if (secFloat) {
        fmt.Println(s.Seconds());
    }
}

internal partial interface literal_type /*dyn*/ {
    (byte, error) ReadByte();
}

internal partial interface literal_typeᴛ1 /*dyn*/ {
    time.Duration Round(time.Duration _Δp0);
}

internal partial interface literal_typeᴛ2 /*dyn*/ {
    @string Launch(nint _Δp0);
}

internal static void literal(any v) {
    var (_, reads) = v._<literal_type>(ᐧ);
    var (_, rounds) = v._<literal_typeᴛ1>(ᐧ);
    var (_, neither) = v._<literal_typeᴛ2>(ᐧ);
    fmt.Println(reads, rounds, neither);
}

internal partial interface kind_type /*dyn*/ {
    float64 Seconds();
}

internal partial struct kind_typeᴛ1 /*dyn*/ {
    public nint A;
}

internal static partial @string kind(any v) {
    switch (v.type()) {
    case null: {
        return "nil";
    }
    case {} ΔvΔ1 when ΔvΔ1._<literal_typeᴛ2>(out var vΔ1): {
        return "launcher";
    }
    case {} ΔvΔ1 when ΔvΔ1._<kind_type>(out var vΔ1): {
        return fmt.Sprint("seconds ", vΔ1.Seconds());
    }
    case ж<counted> vΔ1: {
        return fmt.Sprint("counted ", vΔ1.n);
    }
    case {} ΔvΔ1 when ΔvΔ1._<kind_typeᴛ1>(out var vΔ1): {
        return fmt.Sprint("struct ", vΔ1.A);
    }
    case {} ΔvΔ1 when ΔvΔ1._<error>(out var vΔ1): {
        return "error "u8 + vΔ1.Error();
    }}
    return "other";
}

internal partial struct main_type /*dyn*/ {
    public nint A;
}

internal static void main() {
    var (ᴛ1, ᴛ2) = lenOf<countedжlenerᴾ>(Ꮡ(new counted(3)));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = lenOf<countedжlenerᴾ>(Ꮡ(new other()));
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = lenOf<countedжlenerᴾ>(default);
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = lenOf<boxedжlenerᴾ<@string>>(Ꮡ(new boxed<@string>(["a", "b"])));
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = lenOf<boxedжlenerᴾ<@string>>(Ꮡ(new boxed<nint>([1])));
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = must<ж<counted>, countedжlenerΔshape>(Ꮡ(new counted(4)));
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14) = must<ж<counted>, countedжlenerΔshape>((nint)5);
    fmt.Println(ᴛ13, ᴛ14);

    var buffer = bytes.NewBufferString("four");
    generic(buffer.OrTypedNil());
    generic((time.Duration)(90000000000L));
    generic((nint)3);

    literal(buffer.OrTypedNil());
    literal(time.Minute);
    literal("text");

    foreach (var (_, v) in range(slice<any>([default, time.Minute, Ꮡ(new counted(6)), new main_type(7), errors.New("eight"), Ꮡ(new fs.PathError(Op: "open", Path: "nine", Err: fs.ErrNotExist)), (nint)10]))) {
        fmt.Println(kind(v));
    }
}

} // end main_package
