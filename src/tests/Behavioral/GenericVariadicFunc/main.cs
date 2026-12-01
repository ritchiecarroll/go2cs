namespace go;

using fmt = fmt_package;

partial class main_package {

public static T First<T>(params variadic<T> valsʗp) {
    var vals = valsʗp.sslice();

    return vals[0].ΔCopy();
}

public static nint Count<T>(params variadic<T> valsʗp) {
    var vals = valsʗp.sslice();

    return len(vals);
}

public static nint DeferredCount<T>(params variadic<T> valsʗp) {
    GoFrame ᒐ = default;
    try {
        var vals = valsʗp.sslice();

        defer([GoFunc("DeferredCount[...].func1")] () => {
        }, ref ᒐ);
        return len(vals);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
    finally { ᒐ.Run(); }
}

public static T Or<T>(params variadic<T> valsʗp) {
    var vals = valsʗp.sslice();

    T zero = builtin.GoZero<T>();
    foreach (var (_, vᴛ1) in range(vals)) {
        var v = vᴛ1.ΔCopy();

        if (!AreEqual(v, zero)) {
            return v;
        }
    }
    return zero;
}

internal static void main() {
    fmt.Println(First<nint>(10, 20, 30));
    fmt.Println(First(1.5D, 2.5D));
    fmt.Println(Count<nint>(1, 2, 3, 4));
    fmt.Println(DeferredCount((@string)"x", (@string)"y"));

    @string s1 = "go";
    @string s2 = "2cs";
    fmt.Println(First(s1, s2));

    fmt.Println(First((@string)"A", (@string)"B", (@string)"C"));
}

} // end main_package
