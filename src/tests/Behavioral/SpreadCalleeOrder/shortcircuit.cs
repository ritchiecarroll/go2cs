namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static slice<@string> strace;

internal static void snote(@string s) { strace = append(strace, s); }

internal static void sflush(@string label, bool ok) {
    fmt.Printf("%s %v: %s\n"u8, label, ok, strings.Join(strace, ","));
    strace = default;
}

internal static (nint, nint) sg() {
    snote("sg");
    return (1, 2);
}

internal static bool sf(nint a, nint b) {
    snote("sf");
    return a + b == 3;
}

internal static Func<nint, nint, bool> spick() {
    snote("spick");
    return sf;
}

partial struct sacc {
    internal nint n;
}

internal static bool add(this sacc a, nint x, nint y) {
    snote("add");
    return a.n + x + y == 3;
}

internal static sacc smk() {
    snote("smk");
    return new sacc();
}

internal static (T, T) spair<T>(T v) {
    v = v.ΔCopy();

    snote("spair");
    return (v.ΔCopy(), v);
}

internal static bool ssame<T>(T a, T b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    snote("ssame");
    return AreEqual(a, b);
}

internal static bool sarg(bool b) {
    snote("sarg");
    return b;
}

internal static bool sret(bool ok) { return ok && (sg() is var (ᴛ1, ᴛ2) && sf(ᴛ1, ᴛ2)); }

internal static bool sT = true;
internal static bool pkgAndCallee;
internal static void initᴛpkgAndCallee() { pkgAndCallee = sT && ((spick()) is var evalᴛ6 && sg() is var (ᴛ3, ᴛ4) && evalᴛ6(ᴛ3, ᴛ4)); }
internal static bool pkgOrReceiver;
internal static void initᴛpkgOrReceiver() { pkgOrReceiver = !sT || ((smk()) is var evalᴛ7 && sg() is var (ᴛ5, ᴛ6) && evalᴛ7.add(ᴛ5, ᴛ6)); }

internal static partial void printShortCircuit() {
    var evalᴛ1 = strings.Join(strace, ",");
    fmt.Printf("short-circuit package level %v %v: %s\n"u8, pkgAndCallee, pkgOrReceiver, evalᴛ1);
    strace = default;

    foreach (var (_, ok) in range(slice<bool>([false, true]))) {
        if (ok && (sg() is var (ᴛ7, ᴛ8) && sf(ᴛ7, ᴛ8))) {
            snote("then");
        }
        sflush("and", ok);

        if (ok && ((spick()) is var evalᴛ2 && sg() is var (ᴛ9, ᴛ10) && evalᴛ2(ᴛ9, ᴛ10))) {
            snote("then");
        }
        sflush("and callee", ok);

        var x = ok || ((smk()) is var evalᴛ3 && sg() is var (ᴛ11, ᴛ12) && evalᴛ3.add(ᴛ11, ᴛ12));
        sflush(fmt.Sprintf("or receiver %v"u8, x), ok);

        var y = !ok || (sg() is var (ᴛ13, ᴛ14) && sf(ᴛ13, ᴛ14));
        sflush(fmt.Sprintf("or %v"u8, y), ok);

        if (ok && (true || (sg() is var (ᴛ15, ᴛ16) && sf(ᴛ15, ᴛ16))) && (sg() is var (ᴛ17, ᴛ18) && sf(ᴛ17, ᴛ18))) {
            snote("then");
        }
        sflush("nested", ok);

        if (ok && (sg() is var (ᴛ19, ᴛ20) && sf(ᴛ19, ᴛ20)) || ((spick()) is var evalᴛ4 && sg() is var (ᴛ21, ᴛ22) && evalᴛ4(ᴛ21, ᴛ22))) {
            snote("then");
        }
        sflush("mixed", ok);

        sret(ok);
        sflush("return", ok);

        sarg(ok && (sg() is var (ᴛ23, ᴛ24) && sf(ᴛ23, ᴛ24)));
        sflush("argument", ok);

        var z = ok && (spair((@string)"s") is var (ᴛ25, ᴛ26) && ssame(ᴛ25, ᴛ26));
        sflush(fmt.Sprintf("generic %v"u8, z), ok);

        var (ᴛ27, ᴛ28) = sg();
        var w = sf(ᴛ27, ᴛ28) && ok;
        sflush(fmt.Sprintf("left operand %v"u8, w), ok);

        nint n = 0;
        while (n < 2 && (ok || (sg() is var (ᴛ29, ᴛ30) && sf(ᴛ29, ᴛ30)))) {
            n++;
        }
        sflush("for", ok);

        switch (ᐧ) {
        case {} when ok && (sg() is var (ᴛ31, ᴛ32) && sf(ᴛ31, ᴛ32)): {
            snote("case 1");
            break;
        }
        case {} when ((spick()) is var evalᴛ5 && sg() is var (ᴛ33, ᴛ34) && evalᴛ5(ᴛ33, ᴛ34)): {
            snote("case 2");
            break;
        }}

        sflush("case", ok);

        switch (ok) {
        case var ᴛ when (sg() is var (ᴛ35, ᴛ36) && ᴛ == sf(ᴛ35, ᴛ36)): {
            snote("tag 1");
            break;
        }
        case var ᴛ when ((smk()) is var evalᴛ6 && sg() is var (ᴛ37, ᴛ38) && ᴛ == evalᴛ6.add(ᴛ37, ᴛ38)): {
            snote("tag 2");
            break;
        }}

        sflush("tagged case", ok);

        func([GoFunc("printShortCircuit.func1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("printShortCircuit.func1.1")] (bool b) => {
                snote(fmt.Sprint("deferred ", b));
            }, ok && (sg() is var (ᴛ39, ᴛ40) && sf(ᴛ39, ᴛ40)), ref ᒐ);
            snote("body");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        sflush("defer argument", ok);
    }
}

} // end main_package
