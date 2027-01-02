namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct C {
    internal nint n;
}

partial struct E {
    internal @string msg;
}

public static @string Error(this E e) { return e.msg; }

internal static partial nint id(Func<nint> f) { return f(); }

internal static void guard() {
    nint i = 1;
    switch (func([GoFunc("guard.func1")] any () => {
        i = 2;
        return new C(i);
    })().type()) {
    case C v: {
        fmt.Println("guard", v.n, i);
        break;
    }}
}

internal static void guardExpr() {
    nint i = 1;
    switch (func([GoFunc("guardExpr.func1")] any () => {
        i = 2;
        nint j = i;
        nint iΔ1 = 7;
        j += iΔ1;
        return j;
    })().type()) {
    case nint: {
        fmt.Println("guardExpr", i);
        break;
    }}

}

internal static void guardInit() {
    nint i = 1;
    {
        nint k = id([GoFunc("guardInit.func1")] () => {
            i = 3;
            return i;
        });
        switch (((any)k).type()) {
        case nint v: {
            fmt.Println("guardInit", v, i);
            break;
        }}
    }
}

internal static void guardInitCall() {
    nint i = 1;
    {
        id([GoFunc("guardInitCall.func1")] () => {
            i = 3;
            return i;
        });
        switch (((any)i).type()) {
        case nint v: {
            fmt.Println("guardInitCall", v, i);
            break;
        }}
    }
}

internal static void switchTag() {
    nint i = 1;
    switch (id([GoFunc("switchTag.func1")] () => {
        i = 4;
        return i;
    })) {
    case 4: {
        fmt.Println("switchTag", i);
        break;
    }}

}

internal static void switchInitCall() {
    nint i = 1;
    {
        id([GoFunc("switchInitCall.func1")] () => {
            i = 4;
            return i;
        });
        switch (i) {
        case 4: {
            fmt.Println("switchInitCall", i);
            break;
        }}
    }

}

internal static void switchCase() {
    nint i = 1;
    switch (5) {
    case var ᴛ when ᴛ == id([GoFunc("switchCase.func1")] () => {
        i = 5;
        return i;
    }): {
        fmt.Println("switchCase", i);
        break;
    }}

}

internal static void ifInit() {
    nint i = 1;
    {
        id([GoFunc("ifInit.func1")] () => {
            i = 6;
            return i;
        }); if (i == 6) {
            fmt.Println("ifInit", i);
        }
    }
    {
        nint k = id([GoFunc("ifInit.func2")] () => {
            i = 7;
            return i;
        }); if (k == 7) {
            fmt.Println("ifInit2", i);
        }
    }
    if (id([GoFunc("ifInit.func3")] () => {
        i = 8;
        return i;
    }) == 8) {
        fmt.Println("ifCond", i);
    }
}

internal static void forParts() {
    nint i = 1;
    for (nint k = id([GoFunc("forParts.func1")] () => {
        i = 9;
        return 0;
    }); k < id([GoFunc("forParts.func2")] () => {
        i = 10;
        return 1;
    }); k += id([GoFunc("forParts.func3")] () => {
        i++;
        return 1;
    })) {
        fmt.Println("for", i);
    }
    fmt.Println("for", i);
}

internal static void rangeX() {
    nint i = 1;
    foreach (var _ᴛ1 in range(len(func([GoFunc("rangeX.func1")] slice<nint> () => {
        i = 11;
        return slice<nint>([1]);
    })()))) {
        fmt.Println("range", i);
    }
}

internal static void sel() {
    nint i = 1;
    var ch = new channel<nint>(1);
    var chᴛ1 = ch.ᐸꟷ(id([GoFunc("sel.func1")] () => {
        i = 12;
        return i;
    }), ꓸꓸꓸ);
    switch (select(chᴛ1)) {
    case 0: {
        fmt.Println("send", i);
        break;
    }}
    var chʗ1 = ch;
    var selᴛ2 = func([GoFunc("sel.func2")] channel<nint> () => {
        i = 13;
        return chʗ1;
    })();
    switch (select(ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when selᴛ2.ꟷᐳ(out var v): {
        fmt.Println("recv", v, i);
        break;
    }}
    var a = slice<nint>([0]);
    ch.ᐸꟷ(1);
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out var valueᴛ1): {
        a[id([GoFunc("sel.func3")] () => {
            i = 14;
            return 0;
        })] = valueᴛ1;
        fmt.Println("recvassign", a, i);
        break;
    }}
}

internal static partial void others() {
    nint i = 1;
    var a = slice<nint>([0, 0]);
    a[id([GoFunc("others.func1")] () => {
        i = 15;
        return 1;
    })]++;
    fmt.Println("incdec", a, i);
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(id([GoFunc("others.func2")] () => {
        i = 16;
        return 1;
    }));
    fmt.Println("chansend", i);
    a[id([GoFunc("others.func3")] () => {
        i = 17;
        return 0;
    })] += 3;
    fmt.Println("opassign", a, i);
    a[id([GoFunc("others.func4")] () => {
        i = 18;
        return 0;
    })] = 3;
    fmt.Println("assign", a, i);
    nint z = id([GoFunc("others.func5")] () => {
        i = 19;
        return 0;
    });
    fmt.Println("var", z, i);
    func([GoFunc("others.func6")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => fmt.Println("defer", ᴛ1), id([GoFunc("others.func6.1")] () => {
            i = 20;
            return i;
        }), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(i);
    var done = new channel<nint>(0);
    var doneʗ1 = done;

    goǃ([GoFunc("others.func7")] (nint n) => {
        doneʗ1.ᐸꟷ(n);
    }, id([GoFunc("others.func8")] () => {
        i = 21;
        return i;
    }));
    fmt.Println(ᐸꟷ(done), i);
    error err = new E("x");
    var errʗ1 = err;
    var switchᴛ1 = func([GoFunc("others.func9")] error () => {
        i = 22;
        return errʗ1;
    })();
    switch (switchᴛ1.type()) {
    case null: {
        break;
    }
    case E e: {
        fmt.Println(e.msg, i);
        break;
    }
    default: {
        var e = switchᴛ1;
        fmt.Println(e, i);
        break;
    }}
    var errʗ2 = err;
    switch (func([GoFunc("others.func10")] error () => {
        i = 23;
        return errʗ2;
    })()) {
    case var ᴛ when AreEqual(ᴛ, default): {
        fmt.Println("nil", i);
        break;
    }
    case var ᴛ when AreEqual(ᴛ, err): {
        fmt.Println("same", i);
        break;
    }}

    var errʗ3 = err;
    switch (func([GoFunc("others.func11")] error () => {
        i = 24;
        return errʗ3;
    })().type()) {
    case E: {
        fmt.Println("E", i);
        break;
    }}

    {
        var errʗ4 = err;
        nint n = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("others.func12")] nint () => {
            i = 25;
            return len(errʗ4.Error());
        })();
        switch (n) {
        case 1: {
            fmt.Println("one", n, i);
            break;
        }
        default: {
            fmt.Println("other", n, i);
            break;
        }}
    }

}

internal static void main() {
    guard();
    guardExpr();
    guardInit();
    guardInitCall();
    switchTag();
    switchInitCall();
    switchCase();
    ifInit();
    forParts();
    rangeX();
    sel();
    others();
    forClauses();
}

} // end main_package
