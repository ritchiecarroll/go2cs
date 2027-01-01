namespace go;

using fmt = fmt_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static slice<@string> trace;

internal static void note(@string s) { trace = append(trace, s); }

internal static void flush(@string label) {
    fmt.Printf("%s: %s\n"u8, label, strings.Join(trace, ","));
    trace = default;
}

internal static (nint, nint) g() {
    note("g");
    return (1, 2);
}

internal static (nint, nint, nint) g3() {
    note("g3");
    return (1, 2, 3);
}

internal static nint one() {
    note("one");
    return 7;
}

internal static Func<nint, nint, nint> pick() {
    note("pick");
    return [GoFunc("pick.func1")] (nint a, nint b) => a + b;
}

internal static Func<nint, nint, nint, nint> pick3() {
    note("pick3");
    return [GoFunc("pick3.func1")] (nint a, nint b, nint c) => a + b + c;
}

internal static Func<nint, nint> pickOne() {
    note("pickOne");
    return [GoFunc("pickOne.func1")] (nint a) => a;
}

internal static Funcꓸꓸꓸ<nint, nint> pickVariadic() {
    note("pickVariadic");
    return [GoFunc("pickVariadic.func1")] (params ꓸꓸꓸnint xsʗp) => {
        var xs = xsʗp.sslice();
        return len(xs);
    };
}

internal static slice<nint> gs() {
    note("gs");
    return [1, 2];
}

internal static Func<T, T, T> pickGeneric<T>() {
    note("pickGeneric");
    return [GoFunc("pickGeneric[...].func1")] (T a, T b) => {
        b = b.ΔCopy();
        return b;
    };
}

partial struct acc {
    internal nint n;
}

internal static nint add(this acc a, nint x, nint y) { return a.n + x + y; }

internal static nint addPtr(this ref acc a, nint x, nint y) { return a.n + x + y; }

internal static acc mk() {
    note("mk");
    return new acc(n: 10);
}

internal static ж<acc> mkPtr() {
    note("mkPtr");
    return Ꮡ(new acc(n: 20));
}

partial struct holder {
    internal acc a;
}

internal static acc get(this holder h) {
    note("get");
    return h.a;
}

internal static holder newHolder() {
    note("newHolder");
    return new holder(a: new acc(n: 30));
}

internal static Action<nint, nint> pickNote() {
    note("pickNote");
    return [GoFunc("pickNote.func1")] (nint a, nint b) => {
        note(fmt.Sprintf("call %d"u8, a + b));
    };
}

internal static Action<nint, nint> sendTo(channel<nint> ch) {
    note("sendTo");
    var chʗ1 = ch;
    return [GoFunc("sendTo.func1")] (nint a, nint b) => {
        chʗ1.ᐸꟷ(a + b);
    };
}

internal static Func<nint, nint, nint> fv = [GoFunc("init.func1")] (nint a, nint b) => a * b;

internal static acc global;

internal static partial void main() {
    var evalᴛ1 = pick();
    var (ᴛ1, ᴛ2) = g();
    fmt.Println(evalᴛ1(ᴛ1, ᴛ2));
    flush("callee call");

    var evalᴛ2 = mk();
    var (ᴛ3, ᴛ4) = g();
    fmt.Println(evalᴛ2.add(ᴛ3, ᴛ4));
    flush("receiver call");

    var evalᴛ3 = mkPtr();
    var (ᴛ5, ᴛ6) = g();
    fmt.Println(evalᴛ3.addPtr(ᴛ5, ᴛ6));
    flush("pointer receiver call");

    var evalᴛ4 = newHolder().get();
    var (ᴛ7, ᴛ8) = g();
    fmt.Println(evalᴛ4.add(ᴛ7, ᴛ8));
    flush("chained receiver calls");

    var evalᴛ5 = pick3();
    var (ᴛ9, ᴛ10, ᴛ11) = g3();
    fmt.Println(evalᴛ5(ᴛ9, ᴛ10, ᴛ11));
    flush("three-value spread");

    var evalᴛ6 = pick();
    var (ᴛ12, ᴛ13) = g();
    fmt.Println(evalᴛ6(ᴛ12, ᴛ13));
    flush("parenthesized callee");

    var evalᴛ7 = pickGeneric<nint>();
    var (ᴛ14, ᴛ15) = g();
    fmt.Println(evalᴛ7(ᴛ14, ᴛ15));
    flush("generic callee call");

    var evalᴛ8 = pick();
    var (ᴛ16, ᴛ17) = g();
    nint r = evalᴛ8(ᴛ16, ᴛ17);
    flush(fmt.Sprintf("declaration %d"u8, r));

    var evalᴛ9 = mk();
    var (ᴛ18, ᴛ19) = g();
    r = evalᴛ9.add(ᴛ18, ᴛ19);
    flush(fmt.Sprintf("assignment %d"u8, r));

    var (ᴛ20, ᴛ21) = g();
    fmt.Println(fv(ᴛ20, ᴛ21));
    flush("func variable callee");

    var (ᴛ22, ᴛ23) = g();
    fmt.Println(global.add(ᴛ22, ᴛ23));
    flush("plain receiver");

    fmt.Println(pickOne()(one()));
    flush("one-value argument");

    fmt.Println(pickVariadic()(gs().ꓸꓸꓸ));
    flush("ellipsis");

    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
        var evalᴛ10 = pick();
        var (ᴛ24, ᴛ25) = g();
        doneʗ1.ᐸꟷ(evalᴛ10(ᴛ24, ᴛ25));
    });
    flush(fmt.Sprintf("go %d"u8, ᐸꟷ(done)));

    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func2.1")] () => {
            flush("deferred ran");
        }, ref ᒐ);
        var evalᴛ11 = pick();
        var (ᴛ26, ᴛ27) = g();
        defer(ᴛ1 => fmt.Println(ᴛ1), evalᴛ11(ᴛ26, ᴛ27), ref ᒐ);
        flush("defer");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var ch = new channel<nint>(0);
    var evalᴛ12 = sendTo(ch);
    var chʗ1 = ch;
    goǃ(ᴛ1 => evalᴛ12(ᴛ1.Item1, ᴛ1.Item2), g());
    nint v = ᐸꟷ(ch);
    flush(fmt.Sprintf("go spread %d"u8, v));

    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func3.1")] () => {
            flush("deferred spread ran");
        }, ref ᒐ);
        var evalᴛ13 = pickNote();
        defer(ᴛ1 => evalᴛ13(ᴛ1.Item1, ᴛ1.Item2), g(), ref ᒐ);
        flush("defer spread");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    printPackageLevel();
    printShortCircuit();
    printLeftCalls();
    printTwoSpreads();
    printDeferredReceivers();
    printStoresByBytes();
    printThunkSpreads();
    varDeclarations(4);
}

} // end main_package
