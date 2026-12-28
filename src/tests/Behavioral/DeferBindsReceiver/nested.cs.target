namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct tally {
    internal nint n;
}

internal static nint add(this ref tally t, nint x) {
    t.n += x;
    return t.n;
}

internal static nint twice(this tally t) { return 2 * t.n; }

partial struct chain {
    internal tally inner;
    internal nint last;
}

partial struct row {
    internal tally at;
    internal slice<chain> list;
}

internal static ж<chain> next(this ж<chain> Ꮡc, nint x) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.last = x;
    return Ꮡc;
}

internal static void done(this ref chain c) { fmt.Print("done ", c.last, "; "); }

internal static partial nint use(Func<nint, nint> f, nint x) { return f(x); }

internal static nint bump(ref array<nint> a) {
    a[0]++;
    return a[0];
}

internal static partial void nestedReceiverCalls() {
    var c = Ꮡ(new chain());

    var cʗ1 = c;
    func([GoFunc("nestedReceiverCalls.func1")] () => { GoFrame ᒐ = default; try {
        tally loΔ1 = default;
        defer(cʗ1.next(loΔ1.add(1)).done, ref ᒐ);
        loΔ1.n++;
        fmt.Println("method", loΔ1.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ2 = c;
    func([GoFunc("nestedReceiverCalls.func2")] () => { GoFrame ᒐ = default; try {
        tally loΔ2 = default;
        var evalᴛ1 = loΔ2.add(1);
        var evalᴛ2 = cʗ2.next(evalᴛ1);
        var evalᴛ3 = loΔ2.add(1);
        defer(evalᴛ2.Ꮡinner.add, evalᴛ3, ref ᒐ);
        loΔ2.n++;
        fmt.Println("receiver and argument", loΔ2.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ3 = c;
    func([GoFunc("nestedReceiverCalls.func3")] () => { GoFrame ᒐ = default; try {
        ref var loΔ3 = ref heap(new tally(), out var ᏑloΔ3);
        defer(cʗ3.next(use(ᏑloΔ3.add, 3)).done, ref ᒐ);
        loΔ3.n++;
        fmt.Println("method value", loΔ3.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ4 = c;
    func([GoFunc("nestedReceiverCalls.func4")] () => { GoFrame ᒐ = default; try {
        ref var arr = ref heap(new array<nint>(2), out var Ꮡarr);
        defer(cʗ4.next(bump(ref (Ꮡarr).DerefOrNull())).done, ref ᒐ);
        Ꮡarr.Value[0]++;
        fmt.Println("address", Ꮡarr.Value);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ5 = c;
    func([GoFunc("nestedReceiverCalls.func5")] () => { GoFrame ᒐ = default; try {
        var loΔ4 = new tally(n: 1);
        defer(cʗ5.next(loΔ4.add(1)).next(loΔ4.add(1)).done, ref ᒐ);
        fmt.Println("twice", loΔ4.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ6 = c;
    func([GoFunc("nestedReceiverCalls.func6")] () => { GoFrame ᒐ = default; try {
        ref var loΔ5 = ref heap<tally>(new tally(n: 1), out var ᏑloΔ5);
        defer(cʗ6.next(loΔ5.twice()).done, ref ᒐ);
        loΔ5.n = 9;
        fmt.Println("value method", loΔ5.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([GoFunc("nestedReceiverCalls.func7")] () => { GoFrame ᒐ = default; try {
        ref var loΔ6 = ref heap<chain>(new chain(), out var ᏑloΔ6);
        defer(ᏑloΔ6.next(ᏑloΔ6.Value.inner.add(4)).done, ref ᒐ);
        ᏑloΔ6.Value.inner.n++;
        ᏑloΔ6.Value.last++;
        fmt.Println("the receiver itself", ᏑloΔ6.Value.inner.n, ᏑloΔ6.Value.last);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ7 = c;
    func([GoFunc("nestedReceiverCalls.func8")] () => { GoFrame ᒐ = default; try {
        tally loΔ7 = default;
        for (nint iᴛ1 = 0; iᴛ1 < 2; iᴛ1++) {
            var i = iᴛ1;
            defer(cʗ7.next(loΔ7.add(i + 1)).done, ref ᒐ);
        }
        fmt.Println("loop", loΔ7.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    func([GoFunc("nestedReceiverCalls.func9")] () => { GoFrame ᒐ = default; try {
        ref var w = ref heap<row>(new row(list: new slice<chain>(3)), out var Ꮡw);
        var evalᴛ4 = Ꮡw.Value.at.add(1);
        defer(Ꮡ(Ꮡw.Value.list, evalᴛ4).done, ref ᒐ);
        Ꮡw.Value.list[1].last = 7;
        fmt.Println("index", Ꮡw.Value.at.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var cʗ8 = c;
    func([GoFunc("nestedReceiverCalls.func10")] (tally loΔ8) => { GoFrame ᒐ = default; try {
        defer(cʗ8.next(loΔ8.add(1)).done, ref ᒐ);
        fmt.Println("parameter", loΔ8.n);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })(new tally(5));
    var cʗ9 = c;
    func([GoFunc("nestedReceiverCalls.func11")] () => { GoFrame ᒐ = default; try {
        tally loΔ9 = default;
        [GoFunc("nestedReceiverCalls.func11.1")] nint f() => loΔ9.n;
        defer(cʗ9.next(loΔ9.add(1)).done, ref ᒐ);
        fmt.Println("captured", f());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    tally lo = default;
    var ran = new channel<bool>(0);
    goǃ(c.next(lo.add(1)).finish, ran);
    ᐸꟷ(ran);
    fmt.Println("go", lo.n);
}

internal static void finish(this ref chain c, channel<bool> ran) {
    c.done();
    ran.ᐸꟷ(true);
}

} // end main_package
