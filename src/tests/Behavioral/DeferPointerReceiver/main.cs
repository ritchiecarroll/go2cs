namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Count /*num:nint*/;

public static void Inc(this ref Count c) { c += 10; }

partial struct S {
    internal nint n;
}

public static void Bump(this ref S s, nint k) { s.n += k; }

partial struct Inner {
    internal nint hits;
}

public static void Add(this ref Inner i, nint k) { i.hits += k; }

partial struct SA {
    internal array<Inner> arr = new(2);
}

internal static void param(S sʗp) {
    GoFrame ᒐ = default;
    try {
        ref var s = ref heap(sʗp, out var Ꮡs);

        defer([GoFunc("param.func1")] () => {
            fmt.Println("param end", Ꮡs.Value.n);
        }, ref ᒐ);
        defer(Ꮡs.Bump, (nint)3, ref ᒐ);
        fmt.Println("param body", s.n);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static S /*s*/ result() {
    heap<S>(out var Ꮡs);
    GoFrame ᒐ = default;
    try {
        ref var s = ref Ꮡs.Value;

        s = new S(n: 1);
        defer(Ꮡs.Bump, (nint)3, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return Ꮡs.Value;
}

internal static void local() {
    GoFrame ᒐ = default;
    try {
        ref var c = ref heap(new Count(), out var Ꮡc);
        c = 1;
        defer([GoFunc("local.func1")] () => {
            fmt.Println("local end", (nint)Ꮡc.Value);
        }, ref ᒐ);
        defer(Ꮡc.Inc, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void structLocal() {
    GoFrame ᒐ = default;
    try {
        ref var s = ref heap<S>(new S(n: 1), out var Ꮡs);
        defer([GoFunc("structLocal.func1")] () => {
            fmt.Println("struct local end", Ꮡs.Value.n);
        }, ref ᒐ);
        defer(Ꮡs.Bump, (nint)3, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void recv(this S sʗp) {
    GoFrame ᒐ = default;
    try {
        ref var s = ref heap(sʗp, out var Ꮡs);

        defer([GoFunc("S.recv.func1")] () => {
            fmt.Println("receiver end", Ꮡs.Value.n);
        }, ref ᒐ);
        defer(Ꮡs.Bump, (nint)3, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void elemParam(SA vʗp) {
    GoFrame ᒐ = default;
    try {
        ref var v = ref heap(vʗp.ΔClone(), out var Ꮡv);

        defer([GoFunc("elemParam.func1")] () => {
            fmt.Println("element param end", Ꮡv.Value.arr[0].hits);
        }, ref ᒐ);
        defer(Ꮡv.at(SA.Ꮡarr, 0).Add, (nint)3, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static SA /*v*/ elemResult() {
    heap<SA>(out var Ꮡv);
    GoFrame ᒐ = default;
    try {
        ref var v = ref Ꮡv.Value;

        defer(Ꮡv.at(SA.Ꮡarr, 1).Add, (nint)5, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return Ꮡv.Value;
}

internal static void elemRecv(this SA vʗp) {
    GoFrame ᒐ = default;
    try {
        ref var v = ref heap(vʗp.ΔClone(), out var Ꮡv);

        defer([GoFunc("SA.elemRecv.func1")] () => {
            fmt.Println("element receiver end", Ꮡv.Value.arr[0].hits);
        }, ref ᒐ);
        defer(Ꮡv.at(SA.Ꮡarr, 0).Add, (nint)7, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void bumpDone(this ref S s, nint k, channel<bool> done) {
    s.n += k;
    done.ᐸꟷ(true);
}

internal static partial void goParam(S sʗp) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    var done = new channel<bool>(0);
    goǃ(Ꮡs.bumpDone, (nint)4, done);
    ᐸꟷ(done);
    fmt.Println("go param", s.n);
}

internal static partial void goLocal() {
    ref var c = ref heap(new Count(), out var Ꮡc);
    c = 1;
    var done = new channel<bool>(0);
    goǃ(Ꮡc.incDone, done);
    ᐸꟷ(done);
    fmt.Println("go local", (nint)c);
}

internal static void incDone(this ref Count c, channel<bool> done) {
    c += 10;
    done.ᐸꟷ(true);
}

internal static void main() {
    param(new S(n: 1));
    fmt.Println("result", result().n);
    local();
    structLocal();
    new S(n: 1).recv();
    elemParam(new SA());
    fmt.Println("element result", elemResult().arr[1].hits);
    new SA().elemRecv();
    goParam(new S(n: 1));
    goLocal();
    unionRows();
}

} // end main_package
