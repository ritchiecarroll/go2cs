namespace go;

using fmt = fmt_package;
using slices = slices_package;
using Δsync = sync_package;
using iter = iter_package;

partial class main_package {

partial struct T {
    internal nint n;
}

partial struct Counter {
    internal nint n;
}

internal static void inc(this ref Counter c) { c.n++; }

internal static void structWrite() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        fs = append(fs, [GoFunc("structWrite.func1")] () => Ꮡt.Value.n);
        t.n += 10;
    }
    fmt.Println("struct written after capture:", fs[0](), fs[1]());
}

internal static void sliceAppend() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<slice<nint>>([[1], [2]]))) {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        s = vᴛ1;

        fs = append(fs, [GoFunc("sliceAppend.func1")] () => len(Ꮡs.ValueSlot));
        s = append(s, (nint)9);
    }
    fmt.Println("slice appended after capture:", fs[0](), fs[1]());
}

internal static void mapReassign() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<map<@string, nint>>([new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 2}]))) {
        ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
        m = vᴛ1;

        fs = append(fs, [GoFunc("mapReassign.func1")] () => Ꮡm.ValueSlot["a"]);
        m = new map<@string, nint>{["a"] = m["a"] + 100};
    }
    fmt.Println("map reassigned after capture:", fs[0](), fs[1]());
}

internal static void pointerReassign() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<ж<T>>([Ꮡ(new T(1)), Ꮡ(new T(2))]))) {
        ref var p = ref heap<ж<T>>(out var Ꮡp);
        p = vᴛ1;

        fs = append(fs, [GoFunc("pointerReassign.func1")] () => Ꮡp.ValueSlot.n);
        p = Ꮡ(new T(p.n + 20));
    }
    fmt.Println("pointer reassigned after capture:", fs[0](), fs[1]());
}

internal static void interfaceReassign() {
    slice<Func<any>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<any>([(nint)1, (@string)"b"]))) {
        ref var x = ref heap<any>(out var Ꮡx);
        x = vᴛ1;

        fs = append(fs, [GoFunc("interfaceReassign.func1")] () => Ꮡx.ValueSlot);
        x = fmt.Sprint(x, "!");
    }
    fmt.Println("interface reassigned after capture:", fs[0](), fs[1]());
}

internal static void methodAfter() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<Counter>([new(1), new(5)]))) {
        var c = vᴛ1;

        fs = append(fs, [GoFunc("methodAfter.func1")] () => c.n);
        c.inc();
    }
    fmt.Println("pointer method after capture:", fs[0](), fs[1]());
}

internal static void addressStored() {
    slice<Func<nint>> fs = default;
    slice<ж<T>> ps = default;
    foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        ps = append(ps, Ꮡt);
        fs = append(fs, [GoFunc("addressStored.func1")] () => Ꮡt.Value.n);
    }
    ps[0].n = 9;
    ps[1].Value = new T(8);
    fmt.Println("address stored, written through:", fs[0](), fs[1]());
}

internal static void keyWrite() {
    slice<Func<@string>> fs = default;
    foreach (var iᴛ1 in range(len(slice<T>([new(1), new(2)])))) {
        var k = iᴛ1;
        fs = append(fs, [GoFunc("keyWrite.func1")] () => fmt.Sprint(k));
        k *= 10;
    }
    fmt.Println("index written after capture:", fs[0](), fs[1]());
}

internal static void deferred() {
    GoFrame ᒐ = default;
    try {
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            ref var t = ref heap(new T(), out var Ꮡt);
            t = vᴛ1;

            defer([GoFunc("deferred.func1")] () => {
                fmt.Print(Ꮡt.Value.n, " ");
            }, ref ᒐ);
            t.n += 100;
        }
        fmt.Print("deferred closures: ");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goroutine() {
    var @out = new slice<nint>(2);
    foreach (var (i, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
        var start = new channel<EmptyStruct>(0);
        Ꮡwg.Add(1);
        var outʗ1 = @out;
        var startʗ1 = start;
        goǃ([GoFunc("goroutine.func1")] () => {
            ᐸꟷ(startʗ1);
            outʗ1[i] = Ꮡt.Value.n;
            Ꮡwg.Done();
        });
        t.n += 30;
        close(start);
        Ꮡwg.Wait();
    }
    fmt.Println("goroutine:", @out[0], @out[1]);
}

internal static void closureWrites() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        [GoFunc("closureWrites.func1")] void bump() {
            Ꮡt.Value.n += 5;
        }
        fs = append(fs, [GoFunc("closureWrites.func2")] () => Ꮡt.Value.n);
        bump();
    }
    fmt.Println("another closure writes:", fs[0](), fs[1]());
}

internal static void rangeFunc() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    // for _, t := range slices.All([]T{…})
    var seqᴛ1 = slices.All<slice<T>, T>(slice<T>([new(1), new(2)]));
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("rangeFunc-range1")] (nint _, T t) => {
        rangeᴛ1.Enter();
        Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("rangeFunc.func1")] () => t.n);
        t.n += 40;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println("range over func:", fs[0](), fs[1]());
}

internal static void Δchannel() {
    var ch = new channel<T>(2);
    ch.ᐸꟷ(new T(1));
    ch.ᐸꟷ(new T(2));
    close(ch);
    slice<Func<nint>> fs = default;
    foreach (var iᴛ1 in ch) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = iᴛ1;

        fs = append(fs, [GoFunc("channel.func1")] () => Ꮡt.Value.n);
        t.n += 50;
    }
    fmt.Println("range over channel:", fs[0](), fs[1]());
}

internal static void clauseWrite() {
    slice<Func<nint>> fs = default;
    for (var tᴛ1 = (new T(0)); tᴛ1.n < 30; tᴛ1.n++) {
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        fs = append(fs, [GoFunc("clauseWrite.func1")] () => Ꮡt.Value.n);
        t.n += 10;
        tᴛ1 = t;
    }
    fmt.Println("for clause written after capture:", fs[0](), fs[1](), fs[2]());
}

internal static void clauseSlice() {
    slice<Func<nint>> fs = default;
    for (var sᴛ1 = slice<nint>([1]); len(sᴛ1) < 4; sᴛ1 = append(sᴛ1, (nint)0)) {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        s = sᴛ1;
        fs = append(fs, [GoFunc("clauseSlice.func1")] () => len(Ꮡs.ValueSlot));
        s = append(s, (nint)7);
        sᴛ1 = s;
    }
    fmt.Println("for clause slice appended after capture:", fs[0](), fs[1]());
}

internal static void writeBefore() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        t.n += 10;
        var tʗ1 = t;
        fs = append(fs, [GoFunc("writeBefore.func1")] () => tʗ1.n);
    }
    fmt.Println("written before capture:", fs[0](), fs[1]());
}

internal static void readOnly() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        var tʗ1 = t;
        fs = append(fs, [GoFunc("readOnly.func1")] () => tʗ1.n);
    }
    fmt.Println("read only:", fs[0](), fs[1]());
}

internal static void inLiteral() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    func([GoFunc("inLiteral.func1")] () => {
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            ref var t = ref heap(new T(), out var Ꮡt);
            Ꮡt.Value = vᴛ1;

            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("inLiteral.func1.1")] () => Ꮡt.Value.n);
            Ꮡt.Value.n += 10;
        }
    })();
    fmt.Println("in a literal:", fs[0](), fs[1]());
}

internal static partial void inGoroutine() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([GoFunc("inGoroutine.func1")] () => {
        GoFrame ᒐ = default;
        try {
            defer(Ꮡwg.Done, ref ᒐ);
            foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
                ref var t = ref heap(new T(), out var Ꮡt);
                Ꮡt.Value = vᴛ1;

                Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("inGoroutine.func1.1")] () => Ꮡt.Value.n);
                Ꮡt.Value.n += 10;
            }
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    });
    Ꮡwg.Wait();
    fmt.Println("in a goroutine:", fs[0](), fs[1]());
}

internal static void inLiteralClosureWrites() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    func([GoFunc("inLiteralClosureWrites.func1")] () => {
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            ref var t = ref heap(new T(), out var Ꮡt);
            Ꮡt.Value = vᴛ1;

            [GoFunc("inLiteralClosureWrites.func1.1")] void add() {
                Ꮡt.Value.n += 10;
            }
            add();
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("inLiteralClosureWrites.func1.2")] () => Ꮡt.Value.n);
        }
    })();
    fmt.Println("in a literal, another closure writes:", fs[0](), fs[1]());
}

internal static void inLiteralDeferred() {
    func([GoFunc("inLiteralDeferred.func1")] () => {
        GoFrame ᒐ = default;
        try {
            foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
                ref var t = ref heap(new T(), out var Ꮡt);
                Ꮡt.Value = vᴛ1;

                defer([GoFunc("inLiteralDeferred.func1.1")] () => {
                    fmt.Print(Ꮡt.Value.n, " ");
                }, ref ᒐ);
                Ꮡt.Value.n += 10;
            }
            fmt.Print("in a literal, deferred closures: ");
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    fmt.Println();
}

internal static void inLiteralControls() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    ref var gs = ref heap<slice<Func<nint>>>(out var Ꮡgs);
    ref var h = ref heap<Func<nint>>(out var Ꮡh);
    func([GoFunc("inLiteralControls.func1")] () => {
        for ((nint i, var tᴛ1) = (0, (new T(1))); i < 2; i++) {
            ref var t = ref heap<T>(out var Ꮡt);
            t = tᴛ1;
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("inLiteralControls.func1.1")] () => Ꮡt.Value.n);
            Ꮡt.Value.n += 10;
            tᴛ1 = t;
        }
        for (var tᴛ2 = (new T(0)); tᴛ2.n < 30; tᴛ2.n++) {
            ref var t = ref heap<T>(out var Ꮡt);
            t = tᴛ2;
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("inLiteralControls.func1.2")] () => Ꮡt.Value.n);
            Ꮡt.Value.n += 10;
            tᴛ2 = t;
        }
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            ref var t = ref heap(new T(), out var Ꮡt);
            t = vᴛ1;

            t.n += 10;
            var tʗ1 = t;
            Ꮡgs.ValueSlot = append(Ꮡgs.ValueSlot, [GoFunc("inLiteralControls.func1.3")] () => tʗ1.n);
        }
        ref var x = ref heap<T>(new T(1), out var Ꮡx);
        Ꮡh.ValueSlot = [GoFunc("inLiteralControls.func1.4")] () => Ꮡx.Value.n;
        Ꮡx.Value.n = 5;
    })();
    fmt.Println("in a literal, controls:", fs[0](), fs[1](), fs[2](), fs[3](), fs[4](), gs[0](), gs[1](), h());
}

internal static nint get(this Counter c) { return c.n; }

internal static void clauseMethodWrite() {
    slice<Func<nint>> fs = default;
    for (var cᴛ1 = (new Counter(0)); cᴛ1.n < 3; ) {
        var c = cᴛ1;
        fs = append(fs, [GoFunc("clauseMethodWrite.func1")] () => c.n);
        c.inc();
        cᴛ1 = c;
    }
    fmt.Println("for clause written by a method:", len(fs), fs[0](), fs[1](), fs[2]());
}

internal static void clauseMethodPost() {
    slice<Func<nint>> fs = default;
    for (var cᴛ1 = (new Counter(0)); cᴛ1.get() < 30; cᴛ1.inc()) {
        var c = cᴛ1;
        fs = append(fs, [GoFunc("clauseMethodPost.func1")] () => c.n);
        c.n += 10;
        cᴛ1 = c;
    }
    fmt.Println("for clause field write, method post:", len(fs), fs[0](), fs[1](), fs[2]());
}

internal static void clauseMethodDefer() {
    func([GoFunc("clauseMethodDefer.func1")] () => {
        GoFrame ᒐ = default;
        try {
            for (var cᴛ1 = (new Counter(0)); cᴛ1.n < 2; ) {
                var c = cᴛ1;
                defer([GoFunc("clauseMethodDefer.func1.1")] () => {
                    fmt.Print(c.n, " ");
                }, ref ᒐ);
                c.inc();
                cᴛ1 = c;
            }
            fmt.Print("for clause written by a method, deferred: ");
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    fmt.Println();
}

partial struct counterPair {
    internal Counter @in;
}

partial struct nested {
    internal counterPair mid;
}

internal static void clauseDeepMethod() {
    slice<Func<nint>> fs = default;
    for (var tᴛ1 = (new nested()); tᴛ1.mid.@in.n < 3; ) {
        var t = tᴛ1;
        fs = append(fs, [GoFunc("clauseDeepMethod.func1")] () => t.mid.@in.n);
        t.mid.@in.inc();
        (t.mid).@in.inc();
        tᴛ1 = t;
    }
    fmt.Println("for clause written by a deep method:", len(fs), fs[0](), fs[1]());
}

internal static void clauseParenMethod() {
    slice<Func<nint>> fs = default;
    for (var cᴛ1 = (new Counter(0)); cᴛ1.n < 2; ) {
        var c = cᴛ1;
        fs = append(fs, [GoFunc("clauseParenMethod.func1")] () => c.n);
        (c).inc();
        cᴛ1 = c;
    }
    fmt.Println("for clause written through parentheses:", len(fs), fs[0](), fs[1]());
}

internal static void main() {
    structWrite();
    sliceAppend();
    mapReassign();
    pointerReassign();
    interfaceReassign();
    methodAfter();
    addressStored();
    keyWrite();
    deferred();
    fmt.Println();
    goroutine();
    closureWrites();
    rangeFunc();
    Δchannel();
    clauseWrite();
    clauseSlice();
    writeBefore();
    readOnly();
    inLiteral();
    inGoroutine();
    inLiteralClosureWrites();
    inLiteralDeferred();
    inLiteralControls();
    clauseMethodWrite();
    clauseMethodPost();
    clauseMethodDefer();
    clauseDeepMethod();
    clauseParenMethod();
}

} // end main_package
